package handler_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ali-samuel/ally/internal/handler"
	"github.com/ali-samuel/ally/internal/service"
	"github.com/ali-samuel/ally/internal/testutil"
	repodb "github.com/ali-samuel/ally/internal/repository/db"
)

func setupAuthRouter(t *testing.T) http.Handler {
	t.Helper()
	db          := testutil.SetupTestDB(t)
	queries     := repodb.New(db)
	authSvc     := service.NewAuthService(queries, testutil.TestJWTSecret)
	authHandler := handler.NewAuthHandler(authSvc)
	return handler.NewTestRouter(authHandler)
}

func TestRegister(t *testing.T) {
	router := setupAuthRouter(t)

	t.Run("successful registration", func(t *testing.T) {
		w := testutil.MakeRequest(t, router, http.MethodPost, "/api/v1/auth/register",
			map[string]any{
				"name":     "Test User",
				"email":    testutil.UniqueEmail("register"),
				"password": "securepass123",
			}, nil)

		assert.Equal(t, http.StatusCreated, w.Code)
		var body map[string]any
		testutil.ParseBody(t, w, &body)
		assert.Equal(t, true, body["success"])
		data := body["data"].(map[string]any)
		assert.NotEmpty(t, data["access_token"])
		assert.NotEmpty(t, data["refresh_token"])
	})

	t.Run("duplicate email returns 409", func(t *testing.T) {
		email := testutil.UniqueEmail("duplicate")
		payload := map[string]any{
			"name":     "Test User",
			"email":    email,
			"password": "securepass123",
		}
		testutil.MakeRequest(t, router, http.MethodPost, "/api/v1/auth/register", payload, nil)
		w := testutil.MakeRequest(t, router, http.MethodPost, "/api/v1/auth/register", payload, nil)
		assert.Equal(t, http.StatusConflict, w.Code)
	})

	t.Run("short password returns 400", func(t *testing.T) {
		w := testutil.MakeRequest(t, router, http.MethodPost, "/api/v1/auth/register",
			map[string]any{
				"name":     "Test User",
				"email":    testutil.UniqueEmail("shortpw"),
				"password": "short",
			}, nil)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("missing email returns 400", func(t *testing.T) {
		w := testutil.MakeRequest(t, router, http.MethodPost, "/api/v1/auth/register",
			map[string]any{
				"name":     "Test User",
				"password": "securepass123",
			}, nil)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestLogin(t *testing.T) {
	router := setupAuthRouter(t)
	email  := testutil.UniqueEmail("login")

	testutil.MakeRequest(t, router, http.MethodPost, "/api/v1/auth/register",
		map[string]any{
			"name":     "Login Test User",
			"email":    email,
			"password": "securepass123",
		}, nil)

	t.Run("valid credentials return tokens", func(t *testing.T) {
		w := testutil.MakeRequest(t, router, http.MethodPost, "/api/v1/auth/login",
			map[string]any{"email": email, "password": "securepass123"}, nil)
		assert.Equal(t, http.StatusOK, w.Code)
		var body map[string]any
		testutil.ParseBody(t, w, &body)
		assert.NotEmpty(t, body["data"].(map[string]any)["access_token"])
	})

	t.Run("wrong password returns 401", func(t *testing.T) {
		w := testutil.MakeRequest(t, router, http.MethodPost, "/api/v1/auth/login",
			map[string]any{"email": email, "password": "wrongpassword"}, nil)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("unknown email returns 401", func(t *testing.T) {
		w := testutil.MakeRequest(t, router, http.MethodPost, "/api/v1/auth/login",
			map[string]any{"email": "nobody@example.com", "password": "securepass123"}, nil)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestGetMe(t *testing.T) {
	router := setupAuthRouter(t)
	email  := testutil.UniqueEmail("getme")

	w := testutil.MakeRequest(t, router, http.MethodPost, "/api/v1/auth/register",
		map[string]any{
			"name":     "Me Test User",
			"email":    email,
			"password": "securepass123",
		}, nil)
	require.Equal(t, http.StatusCreated, w.Code)

	var regBody map[string]any
	testutil.ParseBody(t, w, &regBody)
	token := regBody["data"].(map[string]any)["access_token"].(string)

	t.Run("valid token returns user info", func(t *testing.T) {
		w := testutil.MakeRequest(t, router, http.MethodGet, "/api/v1/auth/me",
			nil, testutil.AuthHeader(token))
		assert.Equal(t, http.StatusOK, w.Code)
		var body map[string]any
		testutil.ParseBody(t, w, &body)
		assert.Equal(t, email, body["data"].(map[string]any)["email"])
	})

	t.Run("no token returns 401", func(t *testing.T) {
		w := testutil.MakeRequest(t, router, http.MethodGet, "/api/v1/auth/me", nil, nil)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}
