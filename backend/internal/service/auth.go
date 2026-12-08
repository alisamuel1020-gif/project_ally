package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/ali-samuel/ally/internal/auth"
	"github.com/ali-samuel/ally/internal/model"
	db "github.com/ali-samuel/ally/internal/repository/db"
)

// Common service errors — callers check against these with errors.Is()
var (
	ErrEmailTaken   = errors.New("email already in use")
	ErrInvalidCreds = errors.New("invalid email or password")
	ErrUserNotFound = errors.New("user not found")
)

// AuthService handles all authentication business logic.
type AuthService struct {
	queries   *db.Queries
	jwtSecret string
}

// NewAuthService creates a new AuthService.
func NewAuthService(queries *db.Queries, jwtSecret string) *AuthService {
	return &AuthService{
		queries:   queries,
		jwtSecret: jwtSecret,
	}
}

// Register creates a new user account.
func (s *AuthService) Register(ctx context.Context, req model.RegisterRequest) (*model.AuthResponse, error) {
	// 1. Check if email is already taken
	_, err := s.queries.GetUserByEmail(ctx, req.Email)
	if err == nil {
		// No error means a user was found — email is taken
		return nil, ErrEmailTaken
	}
	if !errors.Is(err, sql.ErrNoRows) {
		// A real database error (not just "no rows found")
		return nil, fmt.Errorf("checking email: %w", err)
	}

	// 2. Hash the password
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("hashing password: %w", err)
	}

	// 3. Create the user in the database
	user, err := s.queries.CreateUser(ctx, db.CreateUserParams{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: hash,
		AvatarUrl:    sql.NullString{Valid: false}, // no avatar on registration
	})
	if err != nil {
		return nil, fmt.Errorf("creating user: %w", err)
	}

	// 4. Generate tokens
	return s.generateAuthResponse(user)
}

// Login authenticates a user and returns tokens.
func (s *AuthService) Login(ctx context.Context, req model.LoginRequest) (*model.AuthResponse, error) {
	// 1. Find user by email
	user, err := s.queries.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrInvalidCreds // don't reveal "email not found"
		}
		return nil, fmt.Errorf("finding user: %w", err)
	}

	// 2. Verify password
	if err := auth.CheckPassword(req.Password, user.PasswordHash); err != nil {
		return nil, ErrInvalidCreds
	}

	// 3. Generate tokens
	return s.generateAuthResponse(user)
}

// RefreshAccessToken validates a refresh token and generates a new access token.
func (s *AuthService) RefreshAccessToken(
	ctx context.Context,
	refreshToken string,
) (string, error) {

	// 1. Validate the refresh token.
	claims, err := auth.ValidateRefreshToken(refreshToken, s.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("validating refresh token: %w", err)
	}

	// 2. Parse the user ID from the token.
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return "", fmt.Errorf("invalid user ID in refresh token: %w", err)
	}

	// 3. Retrieve the user from the database.
	user, err := s.queries.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrUserNotFound
		}

		return "", fmt.Errorf("finding user: %w", err)
	}

	// 4. Generate a new access token.
	accessToken, err := auth.GenerateAccessToken(
		user.ID.String(),
		user.Email,
		s.jwtSecret,
	)
	if err != nil {
		return "", fmt.Errorf("generating access token: %w", err)
	}

	return accessToken, nil
}

// generateAuthResponse builds the token pair and user info returned after auth.
func (s *AuthService) generateAuthResponse(user db.User) (*model.AuthResponse, error) {
	userID := user.ID.String()

	accessToken, err := auth.GenerateAccessToken(userID, user.Email, s.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("generating access token: %w", err)
	}

	refreshToken, err := auth.GenerateRefreshToken(userID, s.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("generating refresh token: %w", err)
	}

	// Map db.User → model.UserInfo (safe public shape, no password hash)
	var avatarURL *string
	if user.AvatarUrl.Valid {
		avatarURL = &user.AvatarUrl.String
	}

	return &model.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User: model.UserInfo{
			ID:        userID,
			Name:      user.Name,
			Email:     user.Email,
			AvatarURL: avatarURL,
			CreatedAt: user.CreatedAt,
		},
	}, nil
}
