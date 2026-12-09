package handler_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ali-samuel/ally/internal/handler"
	"github.com/ali-samuel/ally/internal/middleware"
	repodb "github.com/ali-samuel/ally/internal/repository/db"
	"github.com/ali-samuel/ally/internal/service"
	"github.com/ali-samuel/ally/internal/testutil"
)

func setupWorkspaceHandlerRouter(t *testing.T) http.Handler {
	t.Helper()

	db := testutil.SetupTestDB(t)
	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})

	queries := repodb.New(db)

	authService := service.NewAuthService(
		queries,
		testutil.TestJWTSecret,
	)
	workspaceService := service.NewWorkspaceService(db, queries)

	authHandler := handler.NewAuthHandler(authService)
	workspaceHandler := handler.NewWorkspaceHandler(workspaceService)

	router := chi.NewRouter()

	router.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/register", authHandler.Register)

		r.Group(func(r chi.Router) {
			r.Use(middleware.Authenticate(testutil.TestJWTSecret))

			r.Post("/workspaces", workspaceHandler.Create)
			r.Get("/workspaces", workspaceHandler.ListMyWorkspaces)
			r.Get("/workspaces/{workspaceID}", workspaceHandler.GetByID)
			r.Put("/workspaces/{workspaceID}", workspaceHandler.Rename)
			r.Get("/workspaces/{workspaceID}/members", workspaceHandler.ListMembers)
			r.Put("/workspaces/{workspaceID}/members/{userID}", workspaceHandler.UpdateMemberRole)
			r.Delete("/workspaces/{workspaceID}/members/{userID}", workspaceHandler.RemoveMember)
			r.Post("/workspaces/{workspaceID}/leave", workspaceHandler.Leave)
			r.Delete("/workspaces/{workspaceID}", workspaceHandler.Delete)
			r.Post("/workspaces/{workspaceID}/members", workspaceHandler.InviteMember)
		})
	})

	return router
}

func registerWorkspaceHandlerTestUserDetails(
	t *testing.T,
	router http.Handler,
) (token, userID, email string) {
	t.Helper()

	email = testutil.UniqueEmail("workspace-handler")

	response := testutil.MakeRequest(
		t,
		router,
		http.MethodPost,
		"/api/v1/auth/register",
		map[string]any{
			"name":     "Workspace Handler Test User",
			"email":    email,
			"password": "securepass123",
		},
		nil,
	)

	require.Equal(t, http.StatusCreated, response.Code)

	var body map[string]any
	testutil.ParseBody(t, response, &body)

	data, ok := body["data"].(map[string]any)
	require.True(t, ok)

	token, ok = data["access_token"].(string)
	require.True(t, ok)
	require.NotEmpty(t, token)

	user, ok := data["user"].(map[string]any)
	require.True(t, ok)

	userID, ok = user["id"].(string)
	require.True(t, ok)
	require.NotEmpty(t, userID)

	return token, userID, email
}

func registerWorkspaceHandlerTestUser(t *testing.T, router http.Handler) string {
	t.Helper()

	token, _, _ := registerWorkspaceHandlerTestUserDetails(t, router)
	return token
}

func uniqueWorkspaceSlug() string {
	return fmt.Sprintf("workspace%d", time.Now().UnixNano())
}

func TestWorkspaceHandlerCreateAndList(t *testing.T) {
	router := setupWorkspaceHandlerRouter(t)
	token := registerWorkspaceHandlerTestUser(t, router)
	headers := testutil.AuthHeader(token)

	slug := uniqueWorkspaceSlug()

	t.Run("creates workspace successfully", func(t *testing.T) {
		response := testutil.MakeRequest(
			t,
			router,
			http.MethodPost,
			"/api/v1/workspaces",
			map[string]any{
				"name": "Handler Test Workspace",
				"slug": slug,
			},
			headers,
		)

		require.Equal(t, http.StatusCreated, response.Code)

		var body map[string]any
		testutil.ParseBody(t, response, &body)

		assert.Equal(t, true, body["success"])

		data, ok := body["data"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, "Handler Test Workspace", data["name"])
		assert.Equal(t, slug, data["slug"])
		assert.NotEmpty(t, data["id"])
	})

	t.Run("lists user's workspaces", func(t *testing.T) {
		response := testutil.MakeRequest(
			t,
			router,
			http.MethodGet,
			"/api/v1/workspaces",
			nil,
			headers,
		)

		require.Equal(t, http.StatusOK, response.Code)

		var body map[string]any
		testutil.ParseBody(t, response, &body)

		assert.Equal(t, true, body["success"])

		workspaces, ok := body["data"].([]any)
		require.True(t, ok)
		require.Len(t, workspaces, 1)

		workspace, ok := workspaces[0].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, slug, workspace["slug"])
	})
}

func TestWorkspaceHandlerDuplicateSlug(t *testing.T) {
	router := setupWorkspaceHandlerRouter(t)
	token := registerWorkspaceHandlerTestUser(t, router)
	headers := testutil.AuthHeader(token)
	slug := uniqueWorkspaceSlug()

	payload := map[string]any{
		"name": "Duplicate Slug Workspace",
		"slug": slug,
	}

	first := testutil.MakeRequest(
		t,
		router,
		http.MethodPost,
		"/api/v1/workspaces",
		payload,
		headers,
	)
	require.Equal(t, http.StatusCreated, first.Code)

	second := testutil.MakeRequest(
		t,
		router,
		http.MethodPost,
		"/api/v1/workspaces",
		payload,
		headers,
	)

	assert.Equal(t, http.StatusConflict, second.Code)
}

func TestWorkspaceHandlerCreateValidation(t *testing.T) {
	router := setupWorkspaceHandlerRouter(t)
	token := registerWorkspaceHandlerTestUser(t, router)

	response := testutil.MakeRequest(
		t,
		router,
		http.MethodPost,
		"/api/v1/workspaces",
		map[string]any{
			"name": "X",
			"slug": "invalid-slug",
		},
		testutil.AuthHeader(token),
	)

	assert.Equal(t, http.StatusBadRequest, response.Code)
}

func TestWorkspaceHandlerRequiresAuthentication(t *testing.T) {
	router := setupWorkspaceHandlerRouter(t)

	response := testutil.MakeRequest(
		t,
		router,
		http.MethodGet,
		"/api/v1/workspaces",
		nil,
		nil,
	)

	assert.Equal(t, http.StatusUnauthorized, response.Code)
}

func createWorkspaceForHandlerTest(t *testing.T, router http.Handler, token string) string {
	t.Helper()

	response := testutil.MakeRequest(
		t,
		router,
		http.MethodPost,
		"/api/v1/workspaces",
		map[string]any{
			"name": "Workspace Access Test",
			"slug": uniqueWorkspaceSlug(),
		},
		testutil.AuthHeader(token),
	)

	require.Equal(t, http.StatusCreated, response.Code)

	var body map[string]any
	testutil.ParseBody(t, response, &body)

	data, ok := body["data"].(map[string]any)
	require.True(t, ok)

	workspaceID, ok := data["id"].(string)
	require.True(t, ok)
	require.NotEmpty(t, workspaceID)

	return workspaceID
}

func TestWorkspaceHandlerAccessAndRename(t *testing.T) {
	router := setupWorkspaceHandlerRouter(t)

	ownerToken := registerWorkspaceHandlerTestUser(t, router)
	outsiderToken := registerWorkspaceHandlerTestUser(t, router)

	workspaceID := createWorkspaceForHandlerTest(t, router, ownerToken)
	workspacePath := "/api/v1/workspaces/" + workspaceID

	t.Run("owner can retrieve workspace", func(t *testing.T) {
		response := testutil.MakeRequest(
			t,
			router,
			http.MethodGet,
			workspacePath,
			nil,
			testutil.AuthHeader(ownerToken),
		)

		require.Equal(t, http.StatusOK, response.Code)

		var body map[string]any
		testutil.ParseBody(t, response, &body)

		data, ok := body["data"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, "Workspace Access Test", data["name"])
	})

	t.Run("non-member cannot retrieve workspace", func(t *testing.T) {
		response := testutil.MakeRequest(
			t,
			router,
			http.MethodGet,
			workspacePath,
			nil,
			testutil.AuthHeader(outsiderToken),
		)

		assert.Equal(t, http.StatusForbidden, response.Code)
	})

	t.Run("owner can rename workspace", func(t *testing.T) {
		response := testutil.MakeRequest(
			t,
			router,
			http.MethodPut,
			workspacePath,
			map[string]any{"name": "Renamed Workspace"},
			testutil.AuthHeader(ownerToken),
		)

		require.Equal(t, http.StatusOK, response.Code)

		var body map[string]any
		testutil.ParseBody(t, response, &body)

		data, ok := body["data"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, "Renamed Workspace", data["name"])
	})

	t.Run("non-member cannot rename workspace", func(t *testing.T) {
		response := testutil.MakeRequest(
			t,
			router,
			http.MethodPut,
			workspacePath,
			map[string]any{"name": "Unauthorized Rename"},
			testutil.AuthHeader(outsiderToken),
		)

		assert.Equal(t, http.StatusForbidden, response.Code)
	})
}

func TestWorkspaceHandlerListMembersAccess(t *testing.T) {
	router := setupWorkspaceHandlerRouter(t)

	ownerToken := registerWorkspaceHandlerTestUser(t, router)
	outsiderToken := registerWorkspaceHandlerTestUser(t, router)

	workspaceID := createWorkspaceForHandlerTest(t, router, ownerToken)
	membersPath := fmt.Sprintf("/api/v1/workspaces/%s/members", workspaceID)

	t.Run("owner can list workspace members", func(t *testing.T) {
		response := testutil.MakeRequest(
			t,
			router,
			http.MethodGet,
			membersPath,
			nil,
			testutil.AuthHeader(ownerToken),
		)

		require.Equal(t, http.StatusOK, response.Code)

		var body map[string]any
		testutil.ParseBody(t, response, &body)

		members, ok := body["data"].([]any)
		require.True(t, ok)
		require.Len(t, members, 1)

		member, ok := members[0].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, "admin", member["role"])
	})

	t.Run("non-member cannot list workspace members", func(t *testing.T) {
		response := testutil.MakeRequest(
			t,
			router,
			http.MethodGet,
			membersPath,
			nil,
			testutil.AuthHeader(outsiderToken),
		)

		assert.Equal(t, http.StatusForbidden, response.Code)
	})

	t.Run("nonexistent workspace returns not found", func(t *testing.T) {
		nonexistentWorkspacePath := "/api/v1/workspaces/00000000-0000-0000-0000-000000000000/members"

		response := testutil.MakeRequest(
			t,
			router,
			http.MethodGet,
			nonexistentWorkspacePath,
			nil,
			testutil.AuthHeader(ownerToken),
		)

		assert.Equal(t, http.StatusNotFound, response.Code)
	})

}

func TestWorkspaceHandlerAddMember(t *testing.T) {
	router := setupWorkspaceHandlerRouter(t)

	ownerToken, _, _ := registerWorkspaceHandlerTestUserDetails(t, router)
	adminToken, _, adminEmail := registerWorkspaceHandlerTestUserDetails(t, router)

	workspaceID := createWorkspaceForHandlerTest(t, router, ownerToken)
	membersPath := fmt.Sprintf("/api/v1/workspaces/%s/members", workspaceID)

	// The owner first adds an administrator so we can test admin permissions.
	adminResponse := testutil.MakeRequest(
		t,
		router,
		http.MethodPost,
		membersPath,
		map[string]any{
			"email": adminEmail,
			"role":  "admin",
		},
		testutil.AuthHeader(ownerToken),
	)
	require.Equal(t, http.StatusCreated, adminResponse.Code)

	t.Run("owner adds an existing user successfully", func(t *testing.T) {
		_, targetID, targetEmail := registerWorkspaceHandlerTestUserDetails(t, router)

		response := testutil.MakeRequest(
			t,
			router,
			http.MethodPost,
			membersPath,
			map[string]any{
				"email": targetEmail,
				"role":  "member",
			},
			testutil.AuthHeader(ownerToken),
		)

		require.Equal(t, http.StatusCreated, response.Code)

		var body map[string]any
		testutil.ParseBody(t, response, &body)

		assert.Equal(t, true, body["success"])

		data, ok := body["data"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, targetID, data["user_id"])
		assert.Equal(t, targetEmail, data["email"])
		assert.Equal(t, "Workspace Handler Test User", data["name"])
		assert.Equal(t, "member", data["role"])
	})

	t.Run("rejects duplicate membership", func(t *testing.T) {
		_, _, targetEmail := registerWorkspaceHandlerTestUserDetails(t, router)

		payload := map[string]any{
			"email": targetEmail,
			"role":  "member",
		}

		first := testutil.MakeRequest(
			t,
			router,
			http.MethodPost,
			membersPath,
			payload,
			testutil.AuthHeader(ownerToken),
		)
		require.Equal(t, http.StatusCreated, first.Code)

		second := testutil.MakeRequest(
			t,
			router,
			http.MethodPost,
			membersPath,
			payload,
			testutil.AuthHeader(ownerToken),
		)

		assert.Equal(t, http.StatusConflict, second.Code)
	})

	t.Run("rejects an email with no registered account", func(t *testing.T) {
		response := testutil.MakeRequest(
			t,
			router,
			http.MethodPost,
			membersPath,
			map[string]any{
				"email": testutil.UniqueEmail("unknown-workspace-member"),
				"role":  "member",
			},
			testutil.AuthHeader(ownerToken),
		)

		assert.Equal(t, http.StatusNotFound, response.Code)
	})

	t.Run("rejects an invalid role", func(t *testing.T) {
		_, _, targetEmail := registerWorkspaceHandlerTestUserDetails(t, router)

		response := testutil.MakeRequest(
			t,
			router,
			http.MethodPost,
			membersPath,
			map[string]any{
				"email": targetEmail,
				"role":  "superadmin",
			},
			testutil.AuthHeader(ownerToken),
		)

		assert.Equal(t, http.StatusBadRequest, response.Code)
	})

	t.Run("rejects an invalid email", func(t *testing.T) {
		response := testutil.MakeRequest(
			t,
			router,
			http.MethodPost,
			membersPath,
			map[string]any{
				"email": "not-an-email",
				"role":  "member",
			},
			testutil.AuthHeader(ownerToken),
		)

		assert.Equal(t, http.StatusBadRequest, response.Code)
	})

	t.Run("admin cannot grant another user admin role", func(t *testing.T) {
		_, _, targetEmail := registerWorkspaceHandlerTestUserDetails(t, router)

		response := testutil.MakeRequest(
			t,
			router,
			http.MethodPost,
			membersPath,
			map[string]any{
				"email": targetEmail,
				"role":  "admin",
			},
			testutil.AuthHeader(adminToken),
		)

		assert.Equal(t, http.StatusForbidden, response.Code)
	})
}

func TestWorkspaceHandlerUpdateMemberRole(t *testing.T) {
	router := setupWorkspaceHandlerRouter(t)

	ownerToken, ownerID, _ := registerWorkspaceHandlerTestUserDetails(t, router)
	adminToken, _, adminEmail := registerWorkspaceHandlerTestUserDetails(t, router)
	_, targetID, targetEmail := registerWorkspaceHandlerTestUserDetails(t, router)
	_, secondAdminID, secondAdminEmail := registerWorkspaceHandlerTestUserDetails(t, router)
	outsiderToken, _, _ := registerWorkspaceHandlerTestUserDetails(t, router)

	workspaceID := createWorkspaceForHandlerTest(t, router, ownerToken)
	membersPath := fmt.Sprintf("/api/v1/workspaces/%s/members", workspaceID)

	addMember := func(email, role string) {
		t.Helper()

		response := testutil.MakeRequest(
			t,
			router,
			http.MethodPost,
			membersPath,
			map[string]any{
				"email": email,
				"role":  role,
			},
			testutil.AuthHeader(ownerToken),
		)

		require.Equal(t, http.StatusCreated, response.Code)
	}

	addMember(adminEmail, "admin")
	addMember(targetEmail, "member")
	addMember(secondAdminEmail, "admin")

	updateRole := func(token, userID, role string) *httptest.ResponseRecorder {
		t.Helper()

		return testutil.MakeRequest(
			t,
			router,
			http.MethodPut,
			fmt.Sprintf("%s/%s", membersPath, userID),
			map[string]any{
				"role": role,
			},
			testutil.AuthHeader(token),
		)
	}

	t.Run("owner updates member role successfully", func(t *testing.T) {
		response := updateRole(ownerToken, targetID, "viewer")

		require.Equal(t, http.StatusOK, response.Code)

		var body map[string]any
		testutil.ParseBody(t, response, &body)

		data, ok := body["data"].(map[string]any)
		require.True(t, ok)

		assert.Equal(t, targetID, data["user_id"])
		assert.Equal(t, targetEmail, data["email"])
		assert.Equal(t, "Workspace Handler Test User", data["name"])
		assert.Equal(t, "viewer", data["role"])
	})

	t.Run("admin updates regular member role successfully", func(t *testing.T) {
		response := updateRole(adminToken, targetID, "member")

		assert.Equal(t, http.StatusOK, response.Code)
	})

	t.Run("admin cannot change another admin role", func(t *testing.T) {
		response := updateRole(adminToken, secondAdminID, "viewer")

		assert.Equal(t, http.StatusForbidden, response.Code)
	})

	t.Run("cannot change workspace owner role", func(t *testing.T) {
		response := updateRole(ownerToken, ownerID, "member")

		assert.Equal(t, http.StatusBadRequest, response.Code)
	})

	t.Run("rejects invalid role", func(t *testing.T) {
		response := updateRole(ownerToken, targetID, "superadmin")

		assert.Equal(t, http.StatusBadRequest, response.Code)
	})

	t.Run("outsider cannot update member role", func(t *testing.T) {
		response := updateRole(outsiderToken, targetID, "viewer")

		assert.Equal(t, http.StatusForbidden, response.Code)
	})
}

func TestWorkspaceHandlerRemoveMember(t *testing.T) {
	router := setupWorkspaceHandlerRouter(t)

	ownerToken, ownerID, _ := registerWorkspaceHandlerTestUserDetails(t, router)
	adminToken, _, adminEmail := registerWorkspaceHandlerTestUserDetails(t, router)
	_, memberID, memberEmail := registerWorkspaceHandlerTestUserDetails(t, router)
	_, secondAdminID, secondAdminEmail := registerWorkspaceHandlerTestUserDetails(t, router)
	outsiderToken, _, _ := registerWorkspaceHandlerTestUserDetails(t, router)

	workspaceID := createWorkspaceForHandlerTest(t, router, ownerToken)
	membersPath := fmt.Sprintf("/api/v1/workspaces/%s/members", workspaceID)

	addMember := func(email, role string) {
		t.Helper()

		response := testutil.MakeRequest(
			t,
			router,
			http.MethodPost,
			membersPath,
			map[string]any{
				"email": email,
				"role":  role,
			},
			testutil.AuthHeader(ownerToken),
		)

		require.Equal(t, http.StatusCreated, response.Code)
	}

	addMember(adminEmail, "admin")
	addMember(memberEmail, "member")
	addMember(secondAdminEmail, "admin")

	removeMember := func(token, userID string) *httptest.ResponseRecorder {
		t.Helper()

		return testutil.MakeRequest(
			t,
			router,
			http.MethodDelete,
			fmt.Sprintf("%s/%s", membersPath, userID),
			nil,
			testutil.AuthHeader(token),
		)
	}

	t.Run("admin removes regular member successfully", func(t *testing.T) {
		response := removeMember(adminToken, memberID)

		require.Equal(t, http.StatusOK, response.Code)

		var body map[string]any
		testutil.ParseBody(t, response, &body)

		assert.Equal(t, true, body["success"])
	})

	t.Run("admin cannot remove another admin", func(t *testing.T) {
		response := removeMember(adminToken, secondAdminID)

		assert.Equal(t, http.StatusForbidden, response.Code)
	})

	t.Run("cannot remove workspace owner", func(t *testing.T) {
		response := removeMember(ownerToken, ownerID)

		assert.Equal(t, http.StatusBadRequest, response.Code)
	})

	t.Run("outsider cannot remove a member", func(t *testing.T) {
		response := removeMember(outsiderToken, secondAdminID)

		assert.Equal(t, http.StatusForbidden, response.Code)
	})

	t.Run("removing an already removed member returns not found", func(t *testing.T) {
		response := removeMember(ownerToken, memberID)

		assert.Equal(t, http.StatusNotFound, response.Code)
	})

	t.Run("owner removes another admin successfully", func(t *testing.T) {
		response := removeMember(ownerToken, secondAdminID)

		require.Equal(t, http.StatusOK, response.Code)

		var body map[string]any
		testutil.ParseBody(t, response, &body)

		assert.Equal(t, true, body["success"])
	})
}

func TestWorkspaceHandlerLeave(t *testing.T) {
	router := setupWorkspaceHandlerRouter(t)

	ownerToken, _, _ := registerWorkspaceHandlerTestUserDetails(t, router)
	adminToken, _, adminEmail := registerWorkspaceHandlerTestUserDetails(t, router)
	memberToken, _, memberEmail := registerWorkspaceHandlerTestUserDetails(t, router)
	outsiderToken, _, _ := registerWorkspaceHandlerTestUserDetails(t, router)

	workspaceID := createWorkspaceForHandlerTest(t, router, ownerToken)
	membersPath := fmt.Sprintf("/api/v1/workspaces/%s/members", workspaceID)
	leavePath := fmt.Sprintf("/api/v1/workspaces/%s/leave", workspaceID)

	addMember := func(email, role string) {
		t.Helper()

		response := testutil.MakeRequest(
			t,
			router,
			http.MethodPost,
			membersPath,
			map[string]any{
				"email": email,
				"role":  role,
			},
			testutil.AuthHeader(ownerToken),
		)

		require.Equal(t, http.StatusCreated, response.Code)
	}

	addMember(adminEmail, "admin")
	addMember(memberEmail, "member")

	leave := func(token string) *httptest.ResponseRecorder {
		t.Helper()

		return testutil.MakeRequest(
			t,
			router,
			http.MethodPost,
			leavePath,
			nil,
			testutil.AuthHeader(token),
		)
	}

	t.Run("regular member leaves successfully", func(t *testing.T) {
		response := leave(memberToken)

		require.Equal(t, http.StatusOK, response.Code)

		var body map[string]any
		testutil.ParseBody(t, response, &body)

		assert.Equal(t, true, body["success"])
	})

	t.Run("admin leaves successfully", func(t *testing.T) {
		response := leave(adminToken)

		assert.Equal(t, http.StatusOK, response.Code)
	})

	t.Run("owner cannot leave workspace", func(t *testing.T) {
		response := leave(ownerToken)

		assert.Equal(t, http.StatusForbidden, response.Code)
	})

	t.Run("outsider cannot leave workspace", func(t *testing.T) {
		response := leave(outsiderToken)

		assert.Equal(t, http.StatusNotFound, response.Code)
	})

	t.Run("member cannot leave the same workspace twice", func(t *testing.T) {
		response := leave(memberToken)

		assert.Equal(t, http.StatusNotFound, response.Code)
	})
}

func TestWorkspaceHandlerDelete(t *testing.T) {
	router := setupWorkspaceHandlerRouter(t)

	ownerToken, _, _ := registerWorkspaceHandlerTestUserDetails(t, router)
	memberToken, _, memberEmail := registerWorkspaceHandlerTestUserDetails(t, router)
	outsiderToken, _, _ := registerWorkspaceHandlerTestUserDetails(t, router)

	workspaceID := createWorkspaceForHandlerTest(t, router, ownerToken)
	workspacePath := fmt.Sprintf("/api/v1/workspaces/%s", workspaceID)
	membersPath := fmt.Sprintf("%s/members", workspacePath)

	addMemberResponse := testutil.MakeRequest(
		t,
		router,
		http.MethodPost,
		membersPath,
		map[string]any{
			"email": memberEmail,
			"role":  "member",
		},
		testutil.AuthHeader(ownerToken),
	)
	require.Equal(t, http.StatusCreated, addMemberResponse.Code)

	deleteWorkspace := func(token string) *httptest.ResponseRecorder {
		t.Helper()

		return testutil.MakeRequest(
			t,
			router,
			http.MethodDelete,
			workspacePath,
			nil,
			testutil.AuthHeader(token),
		)
	}

	t.Run("member cannot delete workspace", func(t *testing.T) {
		response := deleteWorkspace(memberToken)

		assert.Equal(t, http.StatusForbidden, response.Code)
	})

	t.Run("outsider cannot delete workspace", func(t *testing.T) {
		response := deleteWorkspace(outsiderToken)

		assert.Equal(t, http.StatusForbidden, response.Code)
	})

	t.Run("owner deletes workspace successfully", func(t *testing.T) {
		response := deleteWorkspace(ownerToken)

		require.Equal(t, http.StatusOK, response.Code)

		var body map[string]any
		testutil.ParseBody(t, response, &body)

		assert.Equal(t, true, body["success"])
	})

	t.Run("deleted workspace is no longer accessible", func(t *testing.T) {
		response := testutil.MakeRequest(
			t,
			router,
			http.MethodGet,
			workspacePath,
			nil,
			testutil.AuthHeader(ownerToken),
		)

		assert.Equal(t, http.StatusNotFound, response.Code)
	})
}
