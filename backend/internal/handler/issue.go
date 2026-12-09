package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"

	"github.com/ali-samuel/ally/internal/middleware"
	"github.com/ali-samuel/ally/internal/model"
	"github.com/ali-samuel/ally/internal/service"
	"github.com/ali-samuel/ally/pkg/response"
)

type IssueHandler struct {
	issueService *service.IssueService
	validate     *validator.Validate
}

func NewIssueHandler(issueService *service.IssueService, _ *service.ActivityService) *IssueHandler {
	return &IssueHandler{
		issueService: issueService,
		validate:     validator.New(),
	}
}

func (h *IssueHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	projectID := chi.URLParam(r, "projectID")

	var req model.CreateIssueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, http.StatusBadRequest, formatValidationErrors(err))
		return
	}

	result, err := h.issueService.Create(r.Context(), projectID, claims.UserID, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrProjectNotFound):
			response.Error(w, http.StatusNotFound, "project not found")
		case errors.Is(err, service.ErrForbidden):
			response.Error(w, http.StatusForbidden, "you do not have permission to create issues in this project")
		case errors.Is(err, service.ErrInvalidIssueRequest):
			response.Error(w, http.StatusBadRequest, "invalid issue request")
		default:
			response.Error(w, http.StatusInternalServerError, "failed to create issue")
		}
		return
	}

	response.JSON(w, http.StatusCreated, map[string]any{"success": true, "data": result})
}

func (h *IssueHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	issueID := chi.URLParam(r, "issueID")

	result, err := h.issueService.GetByID(r.Context(), issueID, claims.UserID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrIssueNotFound):
			response.Error(w, http.StatusNotFound, "issue not found")
		case errors.Is(err, service.ErrForbidden):
			response.Error(w, http.StatusForbidden, "you do not have permission to view this issue")
		default:
			response.Error(w, http.StatusInternalServerError, "failed to get issue")
		}
		return
	}

	response.Success(w, result)
}

func (h *IssueHandler) List(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	projectID := chi.URLParam(r, "projectID")

	filter := model.IssueFilter{
		Page:     parseIntParam(r, "page", 1),
		PageSize: parseIntParam(r, "page_size", 20),
	}
	if s := r.URL.Query().Get("status"); s != "" {
		filter.Status = &s
	}
	if p := r.URL.Query().Get("priority"); p != "" {
		filter.Priority = &p
	}

	result, err := h.issueService.List(r.Context(), projectID, claims.UserID, filter)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrProjectNotFound):
			response.Error(w, http.StatusNotFound, "project not found")
		case errors.Is(err, service.ErrForbidden):
			response.Error(w, http.StatusForbidden, "you do not have permission to view issues in this project")
		default:
			response.Error(w, http.StatusInternalServerError, "failed to list issues")
		}
		return
	}

	response.Success(w, result)
}

func (h *IssueHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	issueID := chi.URLParam(r, "issueID")

	var req model.UpdateIssueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, http.StatusBadRequest, formatValidationErrors(err))
		return
	}

	result, err := h.issueService.Update(r.Context(), issueID, claims.UserID, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrIssueNotFound):
			response.Error(w, http.StatusNotFound, "issue not found")
		case errors.Is(err, service.ErrForbidden):
			response.Error(w, http.StatusForbidden, "you do not have permission to update this issue")
		case errors.Is(err, service.ErrInvalidIssueRequest):
			response.Error(w, http.StatusBadRequest, "invalid issue request")
		default:
			response.Error(w, http.StatusInternalServerError, "failed to update issue")
		}
		return
	}

	response.Success(w, result)
}

func (h *IssueHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	issueID := chi.URLParam(r, "issueID")

	if err := h.issueService.Delete(r.Context(), issueID, claims.UserID); err != nil {
		switch {
		case errors.Is(err, service.ErrIssueNotFound):
			response.Error(w, http.StatusNotFound, "issue not found")
		case errors.Is(err, service.ErrForbidden):
			response.Error(w, http.StatusForbidden, "you do not have permission to delete this issue")
		default:
			response.Error(w, http.StatusInternalServerError, "failed to delete issue")
		}
		return
	}

	response.Success(w, map[string]string{"message": "issue deleted"})
}

// GetActivity handles GET /api/v1/issues/:issueID/activity.
func (h *IssueHandler) GetActivity(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	issueID := chi.URLParam(r, "issueID")
	limit := parseIntParam(r, "limit", 20)
	offset := parseIntParam(r, "offset", 0)

	result, err := h.issueService.ListActivity(
		r.Context(),
		issueID,
		claims.UserID,
		limit,
		offset,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrIssueNotFound):
			response.Error(w, http.StatusNotFound, "issue not found")
		case errors.Is(err, service.ErrForbidden):
			response.Error(w, http.StatusForbidden, "you do not have permission to view this issue activity")
		default:
			response.Error(w, http.StatusInternalServerError, "failed to get activity")
		}
		return
	}

	response.Success(w, result)
}

func parseIntParam(r *http.Request, key string, defaultVal int) int {
	val := r.URL.Query().Get(key)
	if val == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(val)
	if err != nil || n < 0 {
		return defaultVal
	}
	return n
}
