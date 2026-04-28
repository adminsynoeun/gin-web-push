package controllers

import (
	"net/http"

	"gin-web-push/app/Models"
	"gin-web-push/app/Support/pagination"

	"github.com/gin-gonic/gin"
)

// ── Response envelope ─────────────────────────────────────────────────────────

// Response is the global JSON envelope for all API responses.
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
}

// APIError provides structured error information.
type APIError struct {
	Code    int    `json:"code"`
	Details string `json:"details"`
}

// SendSuccess sends a 2xx JSON response.
func SendSuccess(c *gin.Context, status int, data interface{}, message string) {
	c.JSON(status, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// SendError sends a structured error JSON response.
func SendError(c *gin.Context, status, code int, details string) {
	c.JSON(status, Response{
		Success: false,
		Error:   &APIError{Code: code, Details: details},
	})
}

// SendPaginated sends a 200 response with data + pagination meta.
func SendPaginated(c *gin.Context, data interface{}, meta pagination.Meta) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    data,
		Meta:    meta,
	})
}

// ── DTO helpers ───────────────────────────────────────────────────────────────

// userProfileDTO maps a User model to a safe public representation.
func userProfileDTO(u *models.User) gin.H {
	return gin.H{
		"id":         u.ID,
		"email":      u.Email,
		"api_key":    u.APIKey,
		"created_at": u.CreatedAt,
	}
}
