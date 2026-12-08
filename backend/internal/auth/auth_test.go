package auth_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ali-samuel/ally/internal/auth"
)

const testSecret = "test-secret-key-for-testing-only"

func TestHashPassword(t *testing.T) {
	t.Run("hashes password successfully", func(t *testing.T) {
		hash, err := auth.HashPassword("securepassword123")
		require.NoError(t, err)
		assert.NotEmpty(t, hash)
		assert.NotEqual(t, "securepassword123", hash)
	})

	t.Run("same password produces different hashes", func(t *testing.T) {
		hash1, err := auth.HashPassword("securepassword123")
		require.NoError(t, err)
		hash2, err := auth.HashPassword("securepassword123")
		require.NoError(t, err)
		// bcrypt uses a random salt — same input, different output
		assert.NotEqual(t, hash1, hash2)
	})
}

func TestCheckPassword(t *testing.T) {
	hash, err := auth.HashPassword("correctpassword")
	require.NoError(t, err)

	t.Run("correct password passes", func(t *testing.T) {
		err := auth.CheckPassword("correctpassword", hash)
		assert.NoError(t, err)
	})

	t.Run("wrong password fails", func(t *testing.T) {
		err := auth.CheckPassword("wrongpassword", hash)
		assert.Error(t, err)
	})

	t.Run("empty password fails", func(t *testing.T) {
		err := auth.CheckPassword("", hash)
		assert.Error(t, err)
	})
}

func TestGenerateAccessToken(t *testing.T) {
	t.Run("generates valid token", func(t *testing.T) {
		token, err := auth.GenerateAccessToken("user-123", "ali@example.com", testSecret)
		require.NoError(t, err)
		assert.NotEmpty(t, token)
	})

	t.Run("token contains correct claims", func(t *testing.T) {
		token, err := auth.GenerateAccessToken("user-123", "ali@example.com", testSecret)
		require.NoError(t, err)

		claims, err := auth.ValidateToken(token, testSecret)
		require.NoError(t, err)
		assert.Equal(t, "user-123", claims.UserID)
		assert.Equal(t, "ali@example.com", claims.Email)
	})
}

func TestValidateToken(t *testing.T) {
	t.Run("valid token passes", func(t *testing.T) {
		token, err := auth.GenerateAccessToken("user-123", "ali@example.com", testSecret)
		require.NoError(t, err)

		claims, err := auth.ValidateToken(token, testSecret)
		require.NoError(t, err)
		assert.Equal(t, "user-123", claims.UserID)
	})

	t.Run("wrong secret fails", func(t *testing.T) {
		token, err := auth.GenerateAccessToken("user-123", "ali@example.com", testSecret)
		require.NoError(t, err)

		_, err = auth.ValidateToken(token, "wrong-secret")
		assert.Error(t, err)
	})

	t.Run("tampered token fails", func(t *testing.T) {
		_, err := auth.ValidateToken("eyJhbGciOiJIUzI1NiJ9.eyJ1c2VyX2lkIjoiZmFrZSJ9.fakesig", testSecret)
		assert.Error(t, err)
	})

	t.Run("empty token fails", func(t *testing.T) {
		_, err := auth.ValidateToken("", testSecret)
		assert.Error(t, err)
	})

	t.Run("token expiry is set correctly", func(t *testing.T) {
		token, err := auth.GenerateAccessToken("user-123", "ali@example.com", testSecret)
		require.NoError(t, err)

		claims, err := auth.ValidateToken(token, testSecret)
		require.NoError(t, err)

		// Should expire roughly 15 minutes from now
		expiresAt := claims.ExpiresAt.Time
		expectedExpiry := time.Now().Add(auth.AccessTokenDuration)
		diff := expiresAt.Sub(expectedExpiry)
		if diff < 0 {
			diff = -diff
		}
		// Allow 5 second tolerance
		assert.Less(t, diff.Seconds(), 5.0)
	})
}

func TestGenerateRefreshToken(t *testing.T) {
	token, err := auth.GenerateRefreshToken("user-123", testSecret)
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	claims, err := auth.ValidateRefreshToken(token, testSecret)
	require.NoError(t, err)

	assert.Equal(t, "user-123", claims.UserID)
	assert.Equal(t, auth.RefreshTokenType, claims.TokenType)

	// Refresh tokens should expire after approximately 7 days.
	expectedExpiry := time.Now().Add(auth.RefreshTokenDuration)
	diff := claims.ExpiresAt.Time.Sub(expectedExpiry)

	if diff < 0 {
		diff = -diff
	}

	assert.Less(t, diff.Seconds(), 5.0)
}

func TestTokenTypeSeparation(t *testing.T) {
	accessToken, err := auth.GenerateAccessToken(
		"user-123", "ali@example.com", testSecret,
	)
	require.NoError(t, err)

	refreshToken, err := auth.GenerateRefreshToken(
		"user-123", testSecret,
	)
	require.NoError(t, err)

	t.Run("access token rejected by refresh validator", func(t *testing.T) {
		_, err := auth.ValidateRefreshToken(accessToken, testSecret)
		assert.Error(t, err)
	})

	t.Run("refresh token rejected by access validator", func(t *testing.T) {
		_, err := auth.ValidateToken(refreshToken, testSecret)
		assert.Error(t, err)
	})

	t.Run("wrong secret rejected by refresh validator", func(t *testing.T) {
		_, err := auth.ValidateRefreshToken(refreshToken, "wrong-secret")
		assert.Error(t, err)
	})
}
