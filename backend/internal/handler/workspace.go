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

// WorkspaceHandler handles HTTP requests for workspaces.
type WorkspaceHandler struct {
	workspaceService *service.WorkspaceService
	validate         *validator.Validate
}

// NewWorkspaceHandler creates a new WorkspaceHandler.
func NewWorkspaceHandler(workspaceService *service.WorkspaceService) *WorkspaceHandler {
	return &WorkspaceHandler{
		workspaceService: workspaceService,
		validate:         validator.New(),
	}
}

// Create handles POST /api/v1/workspaces
func (h *WorkspaceHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)

	var req model.CreateWorkspaceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.Error(w, http.StatusBadRequest, formatValidationErrors(err))
		return
	}

	result, err := h.workspaceService.Create(r.Context(), req, claims.UserID)
	if err != nil {
		if errors.Is(err, service.ErrSlugTaken) {
			response.Error(w, http.StatusConflict, "slug already in use")
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to create workspace")
		return
	}

	response.JSON(w, http.StatusCreated, map[string]any{
		"success": true,
		"data":    result,
	})
}

// Rename handles PUT /api/v1/workspaces/:workspaceID
func (h *WorkspaceHandler) Rename(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	workspaceID := chi.URLParam(r, "workspaceID")

	var req model.UpdateWorkspaceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.Error(w, http.StatusBadRequest, formatValidationErrors(err))
		return
	}

	result, err := h.workspaceService.Rename(r.Context(), workspaceID, claims.UserID, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrWorkspaceNotFound):
			response.Error(w, http.StatusNotFound, "workspace not found")
		case errors.Is(err, service.ErrForbidden):
			response.Error(w, http.StatusForbidden, "only workspace admins can rename the workspace")
		default:
			response.Error(w, http.StatusInternalServerError, "failed to rename workspace")
		}
		return
	}

	response.Success(w, result)
}

// GetByID handles GET /api/v1/workspaces/:workspaceID
func (h *WorkspaceHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	workspaceID := chi.URLParam(r, "workspaceID")

	result, err := h.workspaceService.GetByID(r.Context(), workspaceID, claims.UserID)
	if err != nil {
		if errors.Is(err, service.ErrWorkspaceNotFound) {
			response.Error(w, http.StatusNotFound, "workspace not found")
			return
		}
		if errors.Is(err, service.ErrForbidden) {
			response.Error(w, http.StatusForbidden, "access denied")
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to get workspace")
		return
	}

	response.Success(w, result)
}

// ListMyWorkspaces handles GET /api/v1/workspaces
func (h *WorkspaceHandler) ListMyWorkspaces(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)

	result, err := h.workspaceService.ListUserWorkspaces(r.Context(), claims.UserID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to list workspaces")
		return
	}

	response.Success(w, result)
}

// ListMembers handles GET /api/v1/workspaces/:workspaceID/members
func (h *WorkspaceHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	workspaceID := chi.URLParam(r, "workspaceID")

	result, err := h.workspaceService.ListMembers(r.Context(), workspaceID, claims.UserID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrWorkspaceNotFound):
			response.Error(w, http.StatusNotFound, "workspace not found")
		case errors.Is(err, service.ErrForbidden):
			response.Error(w, http.StatusForbidden, "access denied")
		default:
			response.Error(w, http.StatusInternalServerError, "failed to list members")
		}
		return
	}

	response.Success(w, result)
}

// InviteMember handles POST /api/v1/workspaces/:workspaceID/members
func (h *WorkspaceHandler) InviteMember(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	workspaceID := chi.URLParam(r, "workspaceID")

	var req model.InviteMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.Error(w, http.StatusBadRequest, formatValidationErrors(err))
		return
	}

	result, err := h.workspaceService.InviteMember(r.Context(), workspaceID, claims.UserID, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrForbidden):
			response.Error(w, http.StatusForbidden, "only workspace admins can add members, and only the owner can grant admin")
		case errors.Is(err, service.ErrUserNotFound):
			response.Error(w, http.StatusNotFound, "no account exists with that email address")
		case errors.Is(err, service.ErrAlreadyMember):
			response.Error(w, http.StatusConflict, "user is already a member")
		case errors.Is(err, service.ErrInvalidMemberRole):
			response.Error(w, http.StatusBadRequest, "invalid workspace member role")
		default:
			response.Error(w, http.StatusInternalServerError, "failed to add member")
		}
		return
	}

	response.JSON(w, http.StatusCreated, map[string]any{
		"success": true,
		"data":    result,
	})
}

// RemoveMember handles DELETE /api/v1/workspaces/:workspaceID/members/:userID
func (h *WorkspaceHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	workspaceID := chi.URLParam(r, "workspaceID")
	targetUserID := chi.URLParam(r, "userID")

	err := h.workspaceService.RemoveMember(r.Context(), workspaceID, claims.UserID, targetUserID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrForbidden):
			response.Error(w, http.StatusForbidden, "only admins can remove members")
		case errors.Is(err, service.ErrCannotRemoveOwner):
			response.Error(w, http.StatusBadRequest, "cannot remove the workspace owner")
		case errors.Is(err, service.ErrWorkspaceNotFound):
			response.Error(w, http.StatusNotFound, "workspace not found")
		case errors.Is(err, service.ErrNotMember):
			response.Error(w, http.StatusNotFound, "user is not a member of this workspace")
		default:
			response.Error(w, http.StatusInternalServerError, "failed to remove member")
		}
		return
	}

	response.Success(w, map[string]string{"message": "member removed"})
}

// Delete handles DELETE /api/v1/workspaces/:workspaceID
func (h *WorkspaceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	workspaceID := chi.URLParam(r, "workspaceID")

	err := h.workspaceService.Delete(r.Context(), workspaceID, claims.UserID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrWorkspaceNotFound):
			response.Error(w, http.StatusNotFound, "workspace not found")
		case errors.Is(err, service.ErrCannotDeleteWorkspace),
			errors.Is(err, service.ErrForbidden):
			response.Error(w, http.StatusForbidden, "only the workspace owner can delete the workspace")
		default:
			response.Error(w, http.StatusInternalServerError, "failed to delete workspace")
		}
		return
	}

	response.Success(w, map[string]string{
		"message": "workspace deleted successfully",
	})
}

// Leave handles POST /api/v1/workspaces/:workspaceID/leave
func (h *WorkspaceHandler) Leave(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	workspaceID := chi.URLParam(r, "workspaceID")

	err := h.workspaceService.Leave(r.Context(), workspaceID, claims.UserID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrWorkspaceNotFound):
			response.Error(w, http.StatusNotFound, "workspace not found")
		case errors.Is(err, service.ErrCannotLeaveWorkspace):
			response.Error(w, http.StatusForbidden, "workspace owner cannot leave without transferring ownership")
		case errors.Is(err, service.ErrForbidden):
			response.Error(w, http.StatusForbidden, "access denied")
		case errors.Is(err, service.ErrNotMember):
			response.Error(w, http.StatusNotFound, "you are not a member of this workspace")
		default:
			response.Error(w, http.StatusInternalServerError, "failed to leave workspace")
		}
		return
	}

	response.Success(w, map[string]string{
		"message": "you have left the workspace successfully",
	})
}

// UpdateMemberRole handles PUT /api/v1/workspaces/:workspaceID/members/:userID
func (h *WorkspaceHandler) UpdateMemberRole(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	workspaceID := chi.URLParam(r, "workspaceID")
	targetUserID := chi.URLParam(r, "userID")

	var req model.UpdateMemberRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.Error(w, http.StatusBadRequest, formatValidationErrors(err))
		return
	}

	result, err := h.workspaceService.UpdateMemberRole(
		r.Context(),
		workspaceID,
		claims.UserID,
		targetUserID,
		req,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrWorkspaceNotFound):
			response.Error(w, http.StatusNotFound, "workspace not found")
		case errors.Is(err, service.ErrNotMember):
			response.Error(w, http.StatusNotFound, "user is not a member of this workspace")
		case errors.Is(err, service.ErrCannotChangeOwnerRole):
			response.Error(w, http.StatusBadRequest, "cannot change the workspace owner's role")
		case errors.Is(err, service.ErrForbidden):
			response.Error(w, http.StatusForbidden, "insufficient permissions to change this member's role")
		default:
			response.Error(w, http.StatusInternalServerError, "failed to update member role")
		}
		return
	}

	response.Success(w, result)
}
