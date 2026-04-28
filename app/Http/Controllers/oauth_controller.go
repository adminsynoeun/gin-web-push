package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

	"gin-web-push/app/Providers/logger"
	services "gin-web-push/app/Services"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// OAuthController handles social login endpoints.
type OAuthController struct {
	authSvc services.AuthService
}

// NewOAuthController constructs an OAuthController.
func NewOAuthController(authSvc services.AuthService) *OAuthController {
	return &OAuthController{authSvc: authSvc}
}

// GoogleOAuth authenticates via a Google ID token.
//
//	POST /api/v1/auth/oauth/google  { "id_token": "..." }
func (ct *OAuthController) GoogleOAuth(c *gin.Context) {
	var req struct {
		IDToken string `json:"id_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		SendError(c, http.StatusBadRequest, 4000, "id_token is required")
		return
	}

	info, err := verifyGoogleIDToken(req.IDToken)
	if err != nil {
		SendError(c, http.StatusUnauthorized, 4002, "Invalid Google token: "+err.Error())
		return
	}

	user, isNew, err := ct.authSvc.UpsertOAuthUser(c.Request.Context(), info.Email, nil, &info.Sub)
	if err != nil {
		logger.Log.Error("google oauth upsert failed", zap.Error(err))
		SendError(c, http.StatusInternalServerError, 5000, "Authentication failed")
		return
	}

	pair, err := ct.authSvc.GenerateTokenPair(user.ID, user.Email)
	if err != nil {
		SendError(c, http.StatusInternalServerError, 5000, "Failed to generate token")
		return
	}

	status, msg := http.StatusOK, "Authenticated with Google"
	if isNew {
		status, msg = http.StatusCreated, "Registered with Google"
	}
	SendSuccess(c, status, gin.H{
		"user":          userProfileDTO(user),
		"access_token":  pair.AccessToken,
		"refresh_token": pair.RefreshToken,
		"expires_at":    pair.ExpiresAt,
	}, msg)
}

// GitHubOAuth authenticates via a GitHub access token or authorization code.
//
//	POST /api/v1/auth/oauth/github  { "access_token": "..." } OR { "code": "..." }
func (ct *OAuthController) GitHubOAuth(c *gin.Context) {
	var req struct {
		AccessToken string `json:"access_token"`
		Code        string `json:"code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		SendError(c, http.StatusBadRequest, 4000, "access_token or code is required")
		return
	}

	accessToken := req.AccessToken
	if accessToken == "" {
		if req.Code == "" {
			SendError(c, http.StatusBadRequest, 4000, "Provide either access_token or code")
			return
		}
		var err error
		accessToken, err = exchangeGitHubCode(req.Code)
		if err != nil {
			SendError(c, http.StatusUnauthorized, 4002, "Failed to exchange GitHub code: "+err.Error())
			return
		}
	}

	ghUser, err := fetchGitHubUser(accessToken)
	if err != nil {
		SendError(c, http.StatusUnauthorized, 4002, "Invalid GitHub token: "+err.Error())
		return
	}

	ghID := fmt.Sprintf("%d", ghUser.ID)
	user, isNew, err := ct.authSvc.UpsertOAuthUser(c.Request.Context(), ghUser.Email, &ghID, nil)
	if err != nil {
		logger.Log.Error("github oauth upsert failed", zap.Error(err))
		SendError(c, http.StatusInternalServerError, 5000, "Authentication failed")
		return
	}

	pair, err := ct.authSvc.GenerateTokenPair(user.ID, user.Email)
	if err != nil {
		SendError(c, http.StatusInternalServerError, 5000, "Failed to generate token")
		return
	}

	status, msg := http.StatusOK, "Authenticated with GitHub"
	if isNew {
		status, msg = http.StatusCreated, "Registered with GitHub"
	}
	SendSuccess(c, status, gin.H{
		"user":          userProfileDTO(user),
		"access_token":  pair.AccessToken,
		"refresh_token": pair.RefreshToken,
		"expires_at":    pair.ExpiresAt,
	}, msg)
}

// ── Google helpers ────────────────────────────────────────────────────────────

type googleTokenInfo struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified string `json:"email_verified"`
	Aud           string `json:"aud"`
	Error         string `json:"error,omitempty"`
	ErrorDesc     string `json:"error_description,omitempty"`
}

func verifyGoogleIDToken(idToken string) (*googleTokenInfo, error) {
	resp, err := http.Get("https://oauth2.googleapis.com/tokeninfo?id_token=" + idToken) //nolint:gosec
	if err != nil {
		return nil, fmt.Errorf("google: HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var info googleTokenInfo
	if err := json.Unmarshal(body, &info); err != nil {
		return nil, fmt.Errorf("google: parse response: %w", err)
	}
	if info.Error != "" {
		return nil, fmt.Errorf("google: invalid token: %s", info.ErrorDesc)
	}
	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	if clientID != "" && info.Aud != clientID {
		return nil, errors.New("google: token audience mismatch")
	}
	if info.EmailVerified != "true" {
		return nil, errors.New("google: email not verified")
	}
	return &info, nil
}

// ── GitHub helpers ────────────────────────────────────────────────────────────

type gitHubUser struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Login string `json:"login"`
}

func exchangeGitHubCode(code string) (string, error) {
	clientID := os.Getenv("GITHUB_CLIENT_ID")
	clientSecret := os.Getenv("GITHUB_CLIENT_SECRET")
	if clientID == "" || clientSecret == "" {
		return "", errors.New("github: GITHUB_CLIENT_ID / GITHUB_CLIENT_SECRET not configured")
	}

	url := fmt.Sprintf(
		"https://github.com/login/oauth/access_token?client_id=%s&client_secret=%s&code=%s",
		clientID, clientSecret, code,
	)
	req, _ := http.NewRequest(http.MethodPost, url, nil)
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("github: code exchange failed: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
		ErrorDesc   string `json:"error_description"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("github: parse token response: %w", err)
	}
	if result.Error != "" {
		return "", fmt.Errorf("github: %s: %s", result.Error, result.ErrorDesc)
	}
	return result.AccessToken, nil
}

func fetchGitHubUser(accessToken string) (*gitHubUser, error) {
	req, _ := http.NewRequest(http.MethodGet, "https://api.github.com/user", nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("github: user API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github: user API returned %d", resp.StatusCode)
	}

	var user gitHubUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("github: parse user response: %w", err)
	}
	if user.Email == "" {
		user.Email = fmt.Sprintf("%s@users.noreply.github.com", user.Login)
	}
	return &user, nil
}
