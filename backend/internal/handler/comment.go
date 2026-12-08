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

type CommentHandler struct {
	commentService *service.CommentService
	validate       *validator.Validate
}

func NewCommentHandler(commentService *service.CommentService) *CommentHandler {
	return &CommentHandler{commentService: commentService, validate: validator.New()}
}

// Create handles POST /api/v1/issues/:issueID/comments
func (h *CommentHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims  := middleware.GetUserClaims(r)
	issueID := chi.URLParam(r, "issueID")

	var req model.CreateCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, http.StatusBadRequest, formatValidationErrors(err))
		return
	}

	result, err := h.commentService.Create(r.Context(), issueID, claims.UserID, req.Body)
	if err != nil {
		if errors.Is(err, service.ErrIssueNotFound) {
			response.Error(w, http.StatusNotFound, "issue not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to create comment")
		return
	}

	response.JSON(w, http.StatusCreated, map[string]any{"success": true, "data": result})
}

// List handles GET /api/v1/issues/:issueID/comments
func (h *CommentHandler) List(w http.ResponseWriter, r *http.Request) {
	issueID := chi.URLParam(r, "issueID")

	result, err := h.commentService.ListByIssue(r.Context(), issueID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to list comments")
		return
	}

	response.Success(w, result)
}

// Update handles PUT /api/v1/comments/:commentID
func (h *CommentHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims    := middleware.GetUserClaims(r)
	commentID := chi.URLParam(r, "commentID")

	var req model.UpdateCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, http.StatusBadRequest, formatValidationErrors(err))
		return
	}

	result, err := h.commentService.Update(r.Context(), commentID, claims.UserID, req.Body)
	if err != nil {
		if errors.Is(err, service.ErrNotCommentAuthor) {
			response.Error(w, http.StatusForbidden, "not the comment author")
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to update comment")
		return
	}

	response.Success(w, result)
}

// Delete handles DELETE /api/v1/comments/:commentID
func (h *CommentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims    := middleware.GetUserClaims(r)
	commentID := chi.URLParam(r, "commentID")

	if err := h.commentService.Delete(r.Context(), commentID, claims.UserID); err != nil {
		if errors.Is(err, service.ErrNotCommentAuthor) {
			response.Error(w, http.StatusForbidden, "not the comment author")
			return
		}
		response.Error(w, http.StatusInternalServerError, "failed to delete comment")
		return
	}

	response.Success(w, map[string]string{"message": "comment deleted"})
}
