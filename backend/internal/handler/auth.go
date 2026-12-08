package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"

	"github.com/ali-samuel/ally/internal/middleware"
	"github.com/ali-samuel/ally/internal/model"
	"github.com/ali-samuel/ally/internal/service"
	"github.com/ali-samuel/ally/pkg/response"
)

// AuthHandler handles HTTP requests for authentication.
type AuthHandler struct {
	authService *service.AuthService
	validate    *validator.Validate
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		validate:    validator.New(),
	}
}

// formatValidationErrors turns validator errors into human-readable messages.
func formatValidationErrors(err error) string {
	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		return err.Error()
	}

	msgs := make([]string, len(ve))
	for i, fe := range ve {
		switch fe.Tag() {
		case "required":
			msgs[i] = fmt.Sprintf("%s is required", strings.ToLower(fe.Field()))
		case "email":
			msgs[i] = fmt.Sprintf("%s must be a valid email", strings.ToLower(fe.Field()))
		case "min":
			msgs[i] = fmt.Sprintf("%s must be at least %s characters", strings.ToLower(fe.Field()), fe.Param())
		case "max":
			msgs[i] = fmt.Sprintf("%s must be at most %s characters", strings.ToLower(fe.Field()), fe.Param())
		default:
			msgs[i] = fmt.Sprintf("%s is invalid", strings.ToLower(fe.Field()))
		}
	}

	return strings.Join(msgs, ", ")
}

// Register handles POST /api/v1/auth/register.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req model.RegisterRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.Error(w, http.StatusBadRequest, formatValidationErrors(err))
		return
	}

	result, err := h.authService.Register(r.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrEmailTaken) {
			response.Error(w, http.StatusConflict, "email already in use")
			return
		}

		response.Error(w, http.StatusInternalServerError, "registration failed")
		return
	}

	response.JSON(w, http.StatusCreated, map[string]any{
		"success": true,
		"data":    result,
	})
}

// Login handles POST /api/v1/auth/login.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req model.LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.Error(w, http.StatusBadRequest, formatValidationErrors(err))
		return
	}

	result, err := h.authService.Login(r.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCreds) {
			response.Error(w, http.StatusUnauthorized, "invalid email or password")
			return
		}

		response.Error(w, http.StatusInternalServerError, "login failed")
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    result,
	})
}

// Refresh handles POST /api/v1/auth/refresh.
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req model.RefreshTokenRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.Error(w, http.StatusBadRequest, formatValidationErrors(err))
		return
	}

	accessToken, err := h.authService.RefreshAccessToken(
		r.Context(),
		req.RefreshToken,
	)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			response.Error(w, http.StatusUnauthorized, "user no longer exists")
			return
		}

		// Do not expose internal validation or database errors.
		// Invalid and expired refresh tokens are unauthorized.
		if strings.Contains(err.Error(), "validating refresh token") ||
			strings.Contains(err.Error(), "invalid user ID in refresh token") {
			response.Error(w, http.StatusUnauthorized, "invalid or expired refresh token")
			return
		}

		response.Error(w, http.StatusInternalServerError, "token refresh failed")
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data": map[string]string{
			"access_token": accessToken,
		},
	})
}

// GetMe handles GET /api/v1/auth/me — protected route.
func (h *AuthHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r)
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	response.Success(w, map[string]any{
		"user_id": claims.UserID,
		"email":   claims.Email,
	})
}
