package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"

	"github.com/ali-samuel/ally/internal/middleware"
	"github.com/ali-samuel/ally/internal/model"
	"github.com/ali-samuel/ally/internal/service"
	"github.com/ali-samuel/ally/pkg/response"
)

// ProjectHandler handles HTTP requests for projects.
type ProjectHandler struct {
	projectService *service.ProjectService
	validate       *validator.Validate
}

// NewProjectHandler creates a new ProjectHandler.
func NewProjectHandler(projectService *service.ProjectService) *ProjectHandler {
	return &ProjectHandler{
		projectService: projectService,
		validate:       validator.New(),
	}
}

// Create handles POST /api/v1/workspaces/:workspaceID/projects
func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	workspaceID := chi.URLParam(r, "workspaceID")

	var req model.CreateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.Error(w, http.StatusBadRequest, formatValidationErrors(err))
		return
	}

	result, err := h.projectService.Create(r.Context(), workspaceID, claims.UserID, req)
	if err != nil {
		if errors.Is(err, service.ErrWorkspaceNotFound) {
			response.Error(w, http.StatusNotFound, "workspace not found")
			return
		}

		if errors.Is(err, service.ErrForbidden) {
			response.Error(w, http.StatusForbidden, "you are not a member of this workspace")
			return
		}

		response.Error(w, http.StatusInternalServerError, "failed to create project")
		return
	}

	response.JSON(w, http.StatusCreated, map[string]any{
		"success": true,
		"data":    result,
	})
}

// List handles GET /api/v1/workspaces/:workspaceID/projects
func (h *ProjectHandler) List(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	workspaceID := chi.URLParam(r, "workspaceID")

	result, err := h.projectService.ListByWorkspace(r.Context(), workspaceID, claims.UserID)
	if err != nil {
		if errors.Is(err, service.ErrWorkspaceNotFound) {
			response.Error(w, http.StatusNotFound, "workspace not found")
			return
		}

		if errors.Is(err, service.ErrForbidden) {
			response.Error(w, http.StatusForbidden, "you are not a member of this workspace")
			return
		}

		response.Error(w, http.StatusInternalServerError, "failed to list projects")
		return
	}

	response.Success(w, result)
}

// Update handles PATCH /api/v1/projects/:projectID
func (h *ProjectHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	projectID := chi.URLParam(r, "projectID")

	var req model.UpdateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.Error(w, http.StatusBadRequest, formatValidationErrors(err))
		return
	}

	result, err := h.projectService.Update(r.Context(), projectID, claims.UserID, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrProjectNotFound):
			response.Error(w, http.StatusNotFound, "project not found")
		case errors.Is(err, service.ErrForbidden):
			response.Error(w, http.StatusForbidden, "only workspace admins can update projects")
		case errors.Is(err, service.ErrInvalidProjectRequest):
			response.Error(w, http.StatusBadRequest, "invalid project update request")
		case errors.Is(err, service.ErrInvalidProjectStatus):
			response.Error(w, http.StatusBadRequest, "project status must be active or archived")
		default:
			response.Error(w, http.StatusInternalServerError, "failed to update project")
		}
		return
	}

	response.Success(w, result)
}

// Delete handles DELETE /api/v1/projects/:projectID
func (h *ProjectHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	projectID := chi.URLParam(r, "projectID")

	err := h.projectService.Delete(r.Context(), projectID, claims.UserID)
	if err != nil {
		if errors.Is(err, service.ErrProjectNotFound) {
			response.Error(w, http.StatusNotFound, "project not found")
			return
		}

		if errors.Is(err, service.ErrForbidden) {
			response.Error(w, http.StatusForbidden, "only workspace admins can delete projects")
			return
		}

		response.Error(w, http.StatusInternalServerError, "failed to delete project")
		return
	}

	response.Success(w, map[string]string{
		"message": "project deleted successfully",
	})
}
