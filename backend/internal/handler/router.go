package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/ali-samuel/ally/internal/middleware"
	"github.com/ali-samuel/ally/pkg/response"
)

func NewRouter(
	authHandler *AuthHandler,
	workspaceHandler *WorkspaceHandler,
	projectHandler *ProjectHandler,
	issueHandler *IssueHandler,
	sprintHandler *SprintHandler,
	labelHandler *LabelHandler,
	commentHandler *CommentHandler,
	jwtSecret string,
	limiter *middleware.RateLimiter,
) *chi.Mux {
	r := chi.NewRouter()

	// Security & observability — runs on every request
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.CleanPath)
	r.Use(chimiddleware.StripSlashes)
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS())
	r.Use(limiter.Limit())

	r.Get("/health", func(w http.ResponseWriter, req *http.Request) {
		response.Success(w, map[string]string{"status": "ok", "service": "ally"})
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", authHandler.Register)
			r.Post("/login", authHandler.Login)
			r.Post("/refresh", authHandler.Refresh)
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.Authenticate(jwtSecret))

			r.Get("/auth/me", authHandler.GetMe)

			// Workspaces
			r.Post("/workspaces", workspaceHandler.Create)
			r.Get("/workspaces", workspaceHandler.ListMyWorkspaces)
			r.Get("/workspaces/{workspaceID}", workspaceHandler.GetByID)
			r.Get("/workspaces/{workspaceID}/members", workspaceHandler.ListMembers)
			r.Post("/workspaces/{workspaceID}/members", workspaceHandler.InviteMember)
			r.Delete("/workspaces/{workspaceID}/members/{userID}", workspaceHandler.RemoveMember)
			r.Put("/workspaces/{workspaceID}/members/{userID}", workspaceHandler.UpdateMemberRole)
			r.Post("/workspaces/{workspaceID}/leave", workspaceHandler.Leave)
			r.Post("/workspaces/{workspaceID}/labels", labelHandler.Create)
			r.Get("/workspaces/{workspaceID}/labels", labelHandler.List)
			r.Put("/workspaces/{workspaceID}", workspaceHandler.Rename)
			r.Delete("/workspaces/{workspaceID}", workspaceHandler.Delete)

			// Projects
			r.Post("/workspaces/{workspaceID}/projects", projectHandler.Create)
			r.Get("/workspaces/{workspaceID}/projects", projectHandler.List)
			r.Patch("/projects/{projectID}", projectHandler.Update)
			r.Delete("/projects/{projectID}", projectHandler.Delete)

			// Issues
			r.Post("/projects/{projectID}/issues", issueHandler.Create)
			r.Get("/projects/{projectID}/issues", issueHandler.List)
			r.Get("/issues/{issueID}", issueHandler.GetByID)
			r.Put("/issues/{issueID}", issueHandler.Update)
			r.Delete("/issues/{issueID}", issueHandler.Delete)
			r.Get("/issues/{issueID}/activity", issueHandler.GetActivity)
			r.Get("/issues/{issueID}/labels", labelHandler.ListForIssue)
			r.Post("/issues/{issueID}/labels", labelHandler.AddToIssue)
			r.Delete("/issues/{issueID}/labels/{labelID}", labelHandler.RemoveFromIssue)
			r.Post("/issues/{issueID}/comments", commentHandler.Create)
			r.Get("/issues/{issueID}/comments", commentHandler.List)

			// Comments
			r.Put("/comments/{commentID}", commentHandler.Update)
			r.Delete("/comments/{commentID}", commentHandler.Delete)

			// Sprints
			r.Post("/projects/{projectID}/sprints", sprintHandler.Create)
			r.Get("/projects/{projectID}/sprints", sprintHandler.List)
			r.Put("/sprints/{sprintID}", sprintHandler.Update)
			r.Post("/sprints/{sprintID}/issues", sprintHandler.AddIssue)
			r.Delete("/sprints/{sprintID}/issues/{issueID}", sprintHandler.RemoveIssue)
		})
	})

	return r
}
