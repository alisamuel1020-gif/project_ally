package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"

	"github.com/ali-samuel/ally/internal/model"
	"github.com/ali-samuel/ally/internal/service"
	"github.com/ali-samuel/ally/pkg/response"
)

type LabelHandler struct {
	labelService *service.LabelService
	validate     *validator.Validate
}

func NewLabelHandler(labelService *service.LabelService) *LabelHandler {
	return &LabelHandler{labelService: labelService, validate: validator.New()}
}

func (h *LabelHandler) Create(w http.ResponseWriter, r *http.Request) {
	workspaceID := chi.URLParam(r, "workspaceID")

	var req model.CreateLabelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, http.StatusBadRequest, formatValidationErrors(err))
		return
	}

	result, err := h.labelService.Create(r.Context(), workspaceID, req)
	if err != nil {
		if errors.Is(err, service.ErrLabelNameTaken) {
			response.Error(w, http.StatusConflict, "label name already exists in this workspace")
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to create label")
		return
	}

	response.JSON(w, http.StatusCreated, map[string]any{"success": true, "data": result})
}

func (h *LabelHandler) List(w http.ResponseWriter, r *http.Request) {
	workspaceID := chi.URLParam(r, "workspaceID")
	result, err := h.labelService.ListByWorkspace(r.Context(), workspaceID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to list labels")
		return
	}
	response.Success(w, result)
}

func (h *LabelHandler) AddToIssue(w http.ResponseWriter, r *http.Request) {
	issueID := chi.URLParam(r, "issueID")
	var req model.AddLabelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, http.StatusBadRequest, formatValidationErrors(err))
		return
	}
	if err := h.labelService.AddToIssue(r.Context(), issueID, req.LabelID); err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to add label")
		return
	}
	response.Success(w, map[string]string{"message": "label added"})
}

func (h *LabelHandler) RemoveFromIssue(w http.ResponseWriter, r *http.Request) {
	issueID := chi.URLParam(r, "issueID")
	labelID := chi.URLParam(r, "labelID")
	if err := h.labelService.RemoveFromIssue(r.Context(), issueID, labelID); err != nil {
		if errors.Is(err, service.ErrIssueNotFound) {
			response.Error(w, http.StatusNotFound, "issue not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to remove label")
		return
	}
	response.Success(w, map[string]string{"message": "label removed"})
}

func (h *LabelHandler) ListForIssue(w http.ResponseWriter, r *http.Request) {
	issueID := chi.URLParam(r, "issueID")
	result, err := h.labelService.ListForIssue(r.Context(), issueID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to list labels")
		return
	}
	response.Success(w, result)
}
