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

type LabelHandler struct {
	labelService *service.LabelService
	validate     *validator.Validate
}

func NewLabelHandler(labelService *service.LabelService) *LabelHandler {
	return &LabelHandler{
		labelService: labelService,
		validate:     validator.New(),
	}
}

func labelRequesterID(w http.ResponseWriter, r *http.Request) (string, bool) {
	claims := middleware.GetUserClaims(r)
	if claims == nil || claims.UserID == "" {
		response.Error(w, http.StatusUnauthorized, "authentication required")
		return "", false
	}

	return claims.UserID, true
}

func writeLabelServiceError(w http.ResponseWriter, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrForbidden):
		response.Error(w, http.StatusForbidden, "you do not have permission to perform this action")
	case errors.Is(err, service.ErrWorkspaceNotFound):
		response.Error(w, http.StatusNotFound, "workspace not found")
	case errors.Is(err, service.ErrProjectNotFound):
		response.Error(w, http.StatusNotFound, "project not found")
	case errors.Is(err, service.ErrIssueNotFound):
		response.Error(w, http.StatusNotFound, "issue not found")
	case errors.Is(err, service.ErrLabelNotFound):
		response.Error(w, http.StatusNotFound, "label not found")
	case errors.Is(err, service.ErrLabelNameTaken):
		response.Error(w, http.StatusConflict, "label name already exists in this workspace")
	default:
		response.Error(w, http.StatusInternalServerError, fallback)
	}
}

func (h *LabelHandler) Create(w http.ResponseWriter, r *http.Request) {
	requesterID, ok := labelRequesterID(w, r)
	if !ok {
		return
	}

	var req model.CreateLabelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, http.StatusBadRequest, formatValidationErrors(err))
		return
	}

	result, err := h.labelService.Create(
		r.Context(),
		chi.URLParam(r, "workspaceID"),
		requesterID,
		req,
	)
	if err != nil {
		writeLabelServiceError(w, err, "failed to create label")
		return
	}

	response.JSON(w, http.StatusCreated, map[string]any{
		"success": true,
		"data":    result,
	})
}

func (h *LabelHandler) List(w http.ResponseWriter, r *http.Request) {
	requesterID, ok := labelRequesterID(w, r)
	if !ok {
		return
	}

	result, err := h.labelService.ListByWorkspace(
		r.Context(),
		chi.URLParam(r, "workspaceID"),
		requesterID,
	)
	if err != nil {
		writeLabelServiceError(w, err, "failed to list labels")
		return
	}

	response.Success(w, result)
}

func (h *LabelHandler) AddToIssue(w http.ResponseWriter, r *http.Request) {
	requesterID, ok := labelRequesterID(w, r)
	if !ok {
		return
	}

	var req model.AddLabelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, http.StatusBadRequest, formatValidationErrors(err))
		return
	}

	err := h.labelService.AddToIssue(
		r.Context(),
		chi.URLParam(r, "issueID"),
		req.LabelID,
		requesterID,
	)
	if err != nil {
		writeLabelServiceError(w, err, "failed to add label")
		return
	}

	response.Success(w, map[string]string{"message": "label added"})
}

func (h *LabelHandler) RemoveFromIssue(w http.ResponseWriter, r *http.Request) {
	requesterID, ok := labelRequesterID(w, r)
	if !ok {
		return
	}

	err := h.labelService.RemoveFromIssue(
		r.Context(),
		chi.URLParam(r, "issueID"),
		chi.URLParam(r, "labelID"),
		requesterID,
	)
	if err != nil {
		writeLabelServiceError(w, err, "failed to remove label")
		return
	}

	response.Success(w, map[string]string{"message": "label removed"})
}

func (h *LabelHandler) ListForIssue(w http.ResponseWriter, r *http.Request) {
	requesterID, ok := labelRequesterID(w, r)
	if !ok {
		return
	}

	result, err := h.labelService.ListForIssue(
		r.Context(),
		chi.URLParam(r, "issueID"),
		requesterID,
	)
	if err != nil {
		writeLabelServiceError(w, err, "failed to list issue labels")
		return
	}

	response.Success(w, result)
}
