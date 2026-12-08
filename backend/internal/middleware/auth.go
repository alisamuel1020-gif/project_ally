package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/ali-samuel/ally/internal/auth"
	"github.com/ali-samuel/ally/pkg/response"
)

// contextKey is an unexported type for context keys in this package.
// Using a custom type prevents collisions with other packages' context keys.
type contextKey string

const UserClaimsKey contextKey = "user_claims"

// Authenticate is a middleware that validates the JWT Bearer token.
// If valid, it stores the claims in the request context for handlers to read.
// If invalid or missing, it responds with 401 and stops the chain.
func Authenticate(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 1. Extract the token from the Authorization header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				response.Error(w, http.StatusUnauthorized, "missing authorization header")
				return
			}

			// 2. Header must be "Bearer <token>"
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
				response.Error(w, http.StatusUnauthorized, "invalid authorization format")
				return
			}

			tokenStr := parts[1]

			// 3. Validate the token
			claims, err := auth.ValidateToken(tokenStr, jwtSecret)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}

			// 4. Store claims in context — handlers retrieve them with GetUserClaims()
			ctx := context.WithValue(r.Context(), UserClaimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetUserClaims retrieves the authenticated user's claims from the context.
// Returns nil if no claims are present (should not happen on protected routes).
func GetUserClaims(r *http.Request) *auth.Claims {
	claims, _ := r.Context().Value(UserClaimsKey).(*auth.Claims)
	return claims
}
