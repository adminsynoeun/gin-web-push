package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// HealthController handles system health check endpoints.
type HealthController struct{}

// NewHealthController returns a new HealthController.
func NewHealthController() *HealthController {
	return &HealthController{}
}

// Health responds with the current service status.
//
//	GET /health
func (ct *HealthController) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"service":   "gin-web-push",
	})
}
