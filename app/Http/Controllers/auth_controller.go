package controllers

import (
	"errors"
	"net/http"

	"gin-web-push/app/Providers/logger"
	services "gin-web-push/app/Services"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AuthController handles all authentication endpoints.
type AuthController struct {
	authSvc services.AuthService
}

// NewAuthController constructs an AuthController.
func NewAuthController(authSvc services.AuthService) *AuthController {
	return &AuthController{authSvc: authSvc}
}

// Register godoc
//
//	@Summary		Register a new user
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			body	body		registerRequest	true	"Registration payload"
//	@Success		201		{object}	Response
//	@Failure		400,409	{object}	Response
//	@Router			/auth/register [post]
func (ct *AuthController) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		SendError(c, http.StatusBadRequest, 4000, "Invalid input: "+err.Error())
		return
	}

	user, pair, err := ct.authSvc.Register(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrEmailTaken) {
			SendError(c, http.StatusConflict, 4001, "Email already registered")
			return
		}
		logger.Log.Error("register failed", zap.Error(err))
		SendError(c, http.StatusInternalServerError, 5000, "Registration failed")
		return
	}

	SendSuccess(c, http.StatusCreated, gin.H{
		"user":          userProfileDTO(user),
		"access_token":  pair.AccessToken,
		"refresh_token": pair.RefreshToken,
		"expires_at":    pair.ExpiresAt,
	}, "User registered successfully")
}

// Login godoc
//
//	@Summary		Authenticate user
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			body	body		loginRequest	true	"Login payload"
//	@Success		200		{object}	Response
//	@Failure		400,401	{object}	Response
//	@Router			/auth/login [post]
func (ct *AuthController) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		SendError(c, http.StatusBadRequest, 4000, "Invalid input")
		return
	}

	user, pair, err := ct.authSvc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCreds) || errors.Is(err, services.ErrOAuthOnly) {
			SendError(c, http.StatusUnauthorized, 4002, "Invalid credentials")
			return
		}
		logger.Log.Error("login failed", zap.Error(err))
		SendError(c, http.StatusInternalServerError, 5000, "Login failed")
		return
	}

	SendSuccess(c, http.StatusOK, gin.H{
		"user":          userProfileDTO(user),
		"access_token":  pair.AccessToken,
		"refresh_token": pair.RefreshToken,
		"expires_at":    pair.ExpiresAt,
	}, "Login successful")
}

// RefreshToken godoc
//
//	@Summary		Refresh access token
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			body	body		refreshRequest	true	"Refresh payload"
//	@Success		200		{object}	Response
//	@Failure		401		{object}	Response
//	@Router			/auth/refresh [post]
func (ct *AuthController) RefreshToken(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		SendError(c, http.StatusBadRequest, 4000, "refresh_token is required")
		return
	}

	pair, err := ct.authSvc.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		if errors.Is(err, services.ErrInvalidToken) || errors.Is(err, services.ErrTokenRevoked) {
			SendError(c, http.StatusUnauthorized, 4002, "Invalid or expired refresh token")
			return
		}
		logger.Log.Error("token refresh failed", zap.Error(err))
		SendError(c, http.StatusInternalServerError, 5000, "Token refresh failed")
		return
	}

	SendSuccess(c, http.StatusOK, gin.H{
		"access_token":  pair.AccessToken,
		"refresh_token": pair.RefreshToken,
		"expires_at":    pair.ExpiresAt,
	}, "Token refreshed")
}

// Logout godoc
//
//	@Summary		Revoke refresh token (logout)
//	@Tags			auth
//	@Security		BearerAuth
//	@Accept			json
//	@Produce		json
//	@Param			body	body		refreshRequest	true	"Logout payload"
//	@Success		200		{object}	Response
//	@Router			/auth/logout [post]
func (ct *AuthController) Logout(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		SendError(c, http.StatusBadRequest, 4000, "refresh_token is required")
		return
	}

	if err := ct.authSvc.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		logger.Log.Error("logout failed", zap.Error(err))
	}

	SendSuccess(c, http.StatusOK, nil, "Logged out successfully")
}

// LogoutAll revokes all refresh tokens for the authenticated user.
func (ct *AuthController) LogoutAll(c *gin.Context) {
	userID := c.GetUint("user_id")
	if err := ct.authSvc.LogoutAll(c.Request.Context(), userID); err != nil {
		logger.Log.Error("logout-all failed", zap.Uint("user_id", userID), zap.Error(err))
		SendError(c, http.StatusInternalServerError, 5000, "Failed to logout all sessions")
		return
	}
	SendSuccess(c, http.StatusOK, nil, "All sessions terminated")
}

// ForgotPassword handles a request to reset a forgotten password.
func (ct *AuthController) ForgotPassword(c *gin.Context) {
	var req forgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		SendError(c, http.StatusBadRequest, 4000, "Invalid email format")
		return
	}

	if err := ct.authSvc.ForgotPassword(c.Request.Context(), req.Email); err != nil {
		logger.Log.Error("forgot password failed", zap.Error(err))
		SendError(c, http.StatusInternalServerError, 5000, "Failed to process password reset")
		return
	}
	
	SendSuccess(c, http.StatusOK, nil, "If that email address is in our database, we will send you an email to reset your password.")
}

// ResetPassword handles the password reset submission.
func (ct *AuthController) ResetPassword(c *gin.Context) {
	var req resetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		SendError(c, http.StatusBadRequest, 4000, "Invalid input format")
		return
	}

	if err := ct.authSvc.ResetPassword(c.Request.Context(), req.Email, req.Token, req.Password); err != nil {
		if errors.Is(err, services.ErrInvalidToken) || errors.Is(err, services.ErrResetExpired) {
			SendError(c, http.StatusBadRequest, 4002, "Invalid or expired reset token")
			return
		}
		logger.Log.Error("reset password failed", zap.Error(err))
		SendError(c, http.StatusInternalServerError, 5000, "Failed to process password reset")
		return
	}

	SendSuccess(c, http.StatusOK, nil, "Password has been successfully reset")
}

// ── Request DTOs ──────────────────────────────────────────────────────────────

type registerRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type forgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type resetPasswordRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Token    string `json:"token" binding:"required"`
	Password string `json:"password" binding:"required,min=8"`
}
