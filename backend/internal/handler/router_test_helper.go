package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/ali-samuel/ally/internal/middleware"
	"github.com/ali-samuel/ally/internal/testutil"
	"github.com/ali-samuel/ally/pkg/response"
)

// NewTestRouter builds a minimal router for integration testing.
// It wires only the handlers needed for the test, with no rate limiting.
func NewTestRouter(authHandler *AuthHandler) *chi.Mux {
	r := chi.NewRouter()
	r.Use(chimiddleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, req *http.Request) {
		response.Success(w, map[string]string{"status": "ok"})
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", authHandler.Register)
			r.Post("/login",    authHandler.Login)
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.Authenticate(testutil.TestJWTSecret))
			r.Get("/auth/me", authHandler.GetMe)
		})
	})

	return r
}
