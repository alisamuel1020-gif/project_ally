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

type SprintHandler struct {
	sprintService *service.SprintService
	validate      *validator.Validate
}

func NewSprintHandler(sprintService *service.SprintService) *SprintHandler {
	return &SprintHandler{
		sprintService: sprintService,
		validate:      validator.New(),
	}
}

func writeSprintServiceError(w http.ResponseWriter, err error, action string) {
	switch {
	case errors.Is(err, service.ErrForbidden):
		response.Error(w, http.StatusForbidden, "you do not have permission to access this sprint")
	case errors.Is(err, service.ErrProjectNotFound):
		response.Error(w, http.StatusNotFound, "project not found")
	case errors.Is(err, service.ErrSprintNotFound):
		response.Error(w, http.StatusNotFound, "sprint not found")
	case errors.Is(err, service.ErrIssueNotFound):
		response.Error(w, http.StatusNotFound, "issue not found")
	case errors.Is(err, service.ErrIssueNotInSprint):
		response.Error(w, http.StatusNotFound, "issue is not assigned to this sprint")
	case errors.Is(err, service.ErrInvalidSprintRequest):
		response.Error(w, http.StatusBadRequest, "invalid sprint request")
	case errors.Is(err, service.ErrActiveSprintExists):
		response.Error(w, http.StatusConflict, "project already has an active sprint")
	default:
		response.Error(w, http.StatusInternalServerError, action)
	}
}

// Create handles POST /api/v1/projects/:projectID/sprints
func (h *SprintHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	projectID := chi.URLParam(r, "projectID")

	var req model.CreateSprintRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.Error(w, http.StatusBadRequest, formatValidationErrors(err))
		return
	}

	result, err := h.sprintService.Create(
		r.Context(),
		projectID,
		claims.UserID,
		req,
	)
	if err != nil {
		writeSprintServiceError(w, err, "failed to create sprint")
		return
	}

	response.JSON(w, http.StatusCreated, map[string]any{
		"success": true,
		"data":    result,
	})
}

// List handles GET /api/v1/projects/:projectID/sprints
func (h *SprintHandler) List(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	projectID := chi.URLParam(r, "projectID")

	result, err := h.sprintService.ListByProject(
		r.Context(),
		projectID,
		claims.UserID,
	)
	if err != nil {
		writeSprintServiceError(w, err, "failed to list sprints")
		return
	}

	response.Success(w, result)
}

// Update handles PUT /api/v1/sprints/:sprintID
func (h *SprintHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	sprintID := chi.URLParam(r, "sprintID")

	var req model.UpdateSprintRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.Error(w, http.StatusBadRequest, formatValidationErrors(err))
		return
	}

	result, err := h.sprintService.Update(
		r.Context(),
		sprintID,
		claims.UserID,
		req,
	)
	if err != nil {
		writeSprintServiceError(w, err, "failed to update sprint")
		return
	}

	response.Success(w, result)
}

// AddIssue handles POST /api/v1/sprints/:sprintID/issues
func (h *SprintHandler) AddIssue(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	sprintID := chi.URLParam(r, "sprintID")

	var body struct {
		IssueID string `json:"issue_id" validate:"required,uuid4"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.validate.Struct(body); err != nil {
		response.Error(w, http.StatusBadRequest, formatValidationErrors(err))
		return
	}

	if err := h.sprintService.AddIssue(
		r.Context(),
		sprintID,
		body.IssueID,
		claims.UserID,
	); err != nil {
		writeSprintServiceError(w, err, "failed to add issue to sprint")
		return
	}

	response.Success(w, map[string]string{
		"message": "issue added to sprint",
	})
}

// RemoveIssue handles DELETE /api/v1/sprints/:sprintID/issues/:issueID
func (h *SprintHandler) RemoveIssue(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	sprintID := chi.URLParam(r, "sprintID")
	issueID := chi.URLParam(r, "issueID")

	if err := h.sprintService.RemoveIssue(
		r.Context(),
		sprintID,
		issueID,
		claims.UserID,
	); err != nil {
		writeSprintServiceError(w, err, "failed to remove issue from sprint")
		return
	}

	response.Success(w, map[string]string{
		"message": "issue removed from sprint",
	})
}
