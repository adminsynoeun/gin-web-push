package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	models "gin-web-push/app/Models"
	providers "gin-web-push/app/Providers"
	repositories "gin-web-push/app/Repositories"

	"github.com/golang-jwt/jwt/v5"
)

// AuthService errors exposed to the handler layer.
var (
	ErrEmailTaken      = errors.New("email already registered")
	ErrInvalidCreds    = errors.New("invalid email or password")
	ErrOAuthOnly       = errors.New("account uses OAuth; no password set")
	ErrInvalidToken    = errors.New("invalid or expired token")
	ErrTokenRevoked    = errors.New("refresh token has been revoked")
	ErrResetExpired    = errors.New("password reset token has expired")
)

const (
	accessTokenTTL  = 15 * time.Minute
	refreshTokenTTL = 14 * 24 * time.Hour // 14 days
	resetTokenTTL   = 30 * time.Minute    // password reset link lifetime
)

// TokenPair bundles an access + refresh token for auth responses.
type TokenPair struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// AuthService defines the business logic contract for authentication.
type AuthService interface {
	Register(ctx context.Context, email, password string) (*models.User, *TokenPair, error)
	Login(ctx context.Context, email, password string) (*models.User, *TokenPair, error)
	Refresh(ctx context.Context, rawRefreshToken string) (*TokenPair, error)
	Logout(ctx context.Context, rawRefreshToken string) error
	LogoutAll(ctx context.Context, userID uint) error
	UpsertOAuthUser(ctx context.Context, email string, githubID, googleID *string) (*models.User, bool, error)
	GenerateTokenPair(userID uint, email string) (*TokenPair, error)
	ForgotPassword(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, email, rawToken, newPassword string) error
}

type authService struct {
	userRepo    repositories.UserRepository
	jwtSecret   []byte
	mailer      *providers.Mailer
	frontendURL string
}

// NewAuthService constructs an AuthService with its dependencies.
func NewAuthService(userRepo repositories.UserRepository, jwtSecret string, mailer *providers.Mailer, frontendURL string) AuthService {
	return &authService{
		userRepo:    userRepo,
		jwtSecret:   []byte(jwtSecret),
		mailer:      mailer,
		frontendURL: frontendURL,
	}
}

// Register creates a new user and returns a token pair.
func (s *authService) Register(ctx context.Context, email, password string) (*models.User, *TokenPair, error) {
	exists, err := s.userRepo.ExistsByEmail(ctx, email)
	if err != nil {
		return nil, nil, err
	}
	if exists {
		return nil, nil, ErrEmailTaken
	}

	hashed, err := providers.HashPassword(password)
	if err != nil {
		return nil, nil, err
	}

	user := &models.User{Email: email, Password: &hashed}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, nil, err
	}

	pair, err := s.GenerateTokenPair(user.ID, user.Email)
	if err != nil {
		return nil, nil, err
	}
	if err := s.persistRefreshToken(ctx, user.ID, pair.RefreshToken, pair.ExpiresAt); err != nil {
		return nil, nil, err
	}

	return user, pair, nil
}

// Login authenticates a user by email/password and returns a token pair.
func (s *authService) Login(ctx context.Context, email, password string) (*models.User, *TokenPair, error) {
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, nil, ErrInvalidCreds
		}
		return nil, nil, err
	}

	if user.Password == nil {
		return nil, nil, ErrOAuthOnly
	}

	match, err := providers.VerifyPassword(password, *user.Password)
	if err != nil || !match {
		return nil, nil, ErrInvalidCreds
	}

	pair, err := s.GenerateTokenPair(user.ID, user.Email)
	if err != nil {
		return nil, nil, err
	}
	if err := s.persistRefreshToken(ctx, user.ID, pair.RefreshToken, pair.ExpiresAt); err != nil {
		return nil, nil, err
	}

	return user, pair, nil
}

// Refresh validates a refresh token and issues a new token pair (rotation).
func (s *authService) Refresh(ctx context.Context, rawRefreshToken string) (*TokenPair, error) {
	rt, err := s.userRepo.FindRefreshToken(ctx, rawRefreshToken)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, ErrInvalidToken
		}
		return nil, err
	}

	if !rt.IsValid() {
		return nil, ErrTokenRevoked
	}

	// Revoke old token (rotation — single-use refresh tokens)
	if err := s.userRepo.RevokeRefreshToken(ctx, rawRefreshToken); err != nil {
		return nil, err
	}

	// Look up user to get latest email
	user, err := s.userRepo.FindByID(ctx, rt.UserID)
	if err != nil {
		return nil, err
	}

	pair, err := s.GenerateTokenPair(user.ID, user.Email)
	if err != nil {
		return nil, err
	}
	if err := s.persistRefreshToken(ctx, user.ID, pair.RefreshToken, pair.ExpiresAt); err != nil {
		return nil, err
	}

	return pair, nil
}

// Logout revokes a single refresh token.
func (s *authService) Logout(ctx context.Context, rawRefreshToken string) error {
	return s.userRepo.RevokeRefreshToken(ctx, rawRefreshToken)
}

// LogoutAll revokes all refresh tokens for a user (e.g. "sign out everywhere").
func (s *authService) LogoutAll(ctx context.Context, userID uint) error {
	return s.userRepo.RevokeAllUserTokens(ctx, userID)
}

// UpsertOAuthUser finds or creates a user for an OAuth provider.
func (s *authService) UpsertOAuthUser(ctx context.Context, email string, githubID, googleID *string) (*models.User, bool, error) {
	// 1. Find by provider-specific ID
	if githubID != nil {
		if user, err := s.userRepo.FindByGitHubID(ctx, *githubID); err == nil {
			return user, false, nil
		}
	}
	if googleID != nil {
		if user, err := s.userRepo.FindByGoogleID(ctx, *googleID); err == nil {
			return user, false, nil
		}
	}

	// 2. Find by email (account linking)
	if user, err := s.userRepo.FindByEmail(ctx, email); err == nil {
		updates := map[string]interface{}{}
		if githubID != nil && user.GitHubID == nil {
			updates["github_id"] = githubID
		}
		if googleID != nil && user.GoogleID == nil {
			updates["google_id"] = googleID
		}
		if len(updates) > 0 {
			_ = s.userRepo.Update(ctx, user, updates)
		}
		return user, false, nil
	}

	// 3. Create new OAuth-only user
	user := &models.User{
		Email:    email,
		GitHubID: githubID,
		GoogleID: googleID,
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, false, err
	}
	return user, true, nil
}

// GenerateTokenPair mints a signed access JWT + random refresh token.
func (s *authService) GenerateTokenPair(userID uint, email string) (*TokenPair, error) {
	// Access token
	accessExp := time.Now().Add(accessTokenTTL)
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"exp":     accessExp.Unix(),
		"iat":     time.Now().Unix(),
	})
	accessStr, err := accessToken.SignedString(s.jwtSecret)
	if err != nil {
		return nil, err
	}

	// Refresh token — cryptographically random opaque token (not a JWT)
	refreshBytes := make([]byte, 40)
	if _, err := rand.Read(refreshBytes); err != nil {
		return nil, err
	}
	refreshStr := hex.EncodeToString(refreshBytes)
	refreshExp := time.Now().Add(refreshTokenTTL)

	return &TokenPair{
		AccessToken:  accessStr,
		RefreshToken: refreshStr,
		ExpiresAt:    refreshExp,
	}, nil
}

// persistRefreshToken stores the refresh token in the database.
func (s *authService) persistRefreshToken(ctx context.Context, userID uint, token string, expiresAt time.Time) error {
	rt := &models.RefreshToken{
		UserID:    userID,
		Token:     token,
		ExpiresAt: expiresAt,
	}
	return s.userRepo.CreateRefreshToken(ctx, rt)
}

// ForgotPassword generates a secure reset token and emails it to the user.
//
// Security invariant: this method ALWAYS returns nil (success) when the email
// is not found — callers must never expose whether the address exists.
// Internal errors (DB, mailer) are returned so the handler can log them, but
// the handler should still respond 200 to the client.
func (s *authService) ForgotPassword(ctx context.Context, email string) error {
	// 1. Look up the user — silently succeed if not found (anti-enumeration).
	if _, err := s.userRepo.FindByEmail(ctx, email); err != nil {
		return nil // treat "not found" as success; don't leak existence
	}

	// 2. Generate a 32-byte cryptographically-random token (URL-safe hex).
	rawBytes := make([]byte, 32)
	if _, err := rand.Read(rawBytes); err != nil {
		return fmt.Errorf("forgot-password: generate token: %w", err)
	}
	rawToken := hex.EncodeToString(rawBytes) // 64-char hex string sent in the email

	// 3. Hash the token for storage — only the hash goes into the DB.
	sum := sha256.Sum256([]byte(rawToken))
	tokenHash := hex.EncodeToString(sum[:])

	// 4. Remove any existing reset rows for this email (one active reset at a time).
	if err := s.userRepo.DeletePasswordResetsByEmail(ctx, email); err != nil {
		return fmt.Errorf("forgot-password: purge old resets: %w", err)
	}

	// 5. Persist the hashed token with an expiry.
	pr := &models.PasswordReset{
		Email:     email,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().Add(resetTokenTTL),
	}
	if err := s.userRepo.CreatePasswordReset(ctx, pr); err != nil {
		return fmt.Errorf("forgot-password: save reset: %w", err)
	}

	// 6. Send the raw token by email (never stored in DB).
	if err := s.mailer.SendPasswordReset(email, rawToken, s.frontendURL); err != nil {
		return fmt.Errorf("forgot-password: send email: %w", err)
	}

	return nil
}

// ResetPassword validates a token and updates the user's password.
func (s *authService) ResetPassword(ctx context.Context, email, rawToken, newPassword string) error {
	sum := sha256.Sum256([]byte(rawToken))
	tokenHash := hex.EncodeToString(sum[:])

	pr, err := s.userRepo.FindPasswordResetByTokenHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return ErrInvalidToken
		}
		return err
	}

	if pr.Email != email {
		return ErrInvalidToken
	}

	if time.Now().After(pr.ExpiresAt) {
		return ErrResetExpired
	}

	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return err // Should exist if PR exists
	}

	hashedPwd, err := providers.HashPassword(newPassword)
	if err != nil {
		return err
	}

	if err := s.userRepo.Update(ctx, user, map[string]interface{}{"password": &hashedPwd}); err != nil {
		return err
	}

	// Invalidate the reset token and all active sessions for security
	_ = s.userRepo.DeletePasswordResetsByEmail(ctx, email)
	_ = s.userRepo.RevokeAllUserTokens(ctx, user.ID)

	return nil
}

