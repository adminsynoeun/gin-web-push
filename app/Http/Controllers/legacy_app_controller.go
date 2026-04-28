package controllers

import (
	"net/http"
	"strconv"
	"time"

	"gin-web-push/app/Models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// LegacyAppController provides app endpoints not yet migrated to the
// Service/Repository pattern. It queries the database directly.
// TODO: migrate each method to AppService + AppRepository and remove this controller.
type LegacyAppController struct {
	db *gorm.DB
}

// NewLegacyAppController constructs a LegacyAppController.
func NewLegacyAppController(db *gorm.DB) *LegacyAppController {
	return &LegacyAppController{db: db}
}

// GetAppKeys returns the API keys for a specific app.
//
//	GET /api/v1/apps/:id/keys
func (ct *LegacyAppController) GetAppKeys(c *gin.Context) {
	appID := c.Param("id")
	userID, _ := c.Get("user_id")

	// Verify app ownership before returning keys
	var app models.App
	if err := ct.db.Where("id = ? AND user_id = ?", appID, userID).First(&app).Error; err != nil {
		SendError(c, http.StatusNotFound, 4004, "App not found or unauthorized")
		return
	}

	var keys []models.AppKey
	if err := ct.db.Where("app_id = ?", appID).Find(&keys).Error; err != nil {
		SendError(c, http.StatusInternalServerError, 5000, "Failed to fetch app keys")
		return
	}

	SendSuccess(c, http.StatusOK, keys, "App keys retrieved successfully")
}

// GetAppStats returns daily stats (peak connections, total messages, chart data)
// for a specific app.
//
//	GET /api/v1/apps/:id/stats
func (ct *LegacyAppController) GetAppStats(c *gin.Context) {
	appIDStr := c.Param("id")
	userID, _ := c.Get("user_id")

	appID, err := strconv.ParseUint(appIDStr, 10, 32)
	if err != nil {
		SendError(c, http.StatusBadRequest, 4000, "Invalid app ID")
		return
	}

	// Verify app ownership
	var app models.App
	if err := ct.db.Where("id = ? AND user_id = ?", appID, userID).First(&app).Error; err != nil {
		SendError(c, http.StatusNotFound, 4004, "App not found or unauthorized")
		return
	}

	// Fetch today's stats
	now := time.Now()
	startOfToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endOfToday := startOfToday.Add(24 * time.Hour)

	var stats []models.AppStat
	if err := ct.db.Where("app_id = ? AND timestamp >= ? AND timestamp < ?", appID, startOfToday, endOfToday).
		Order("timestamp ASC").Find(&stats).Error; err != nil {
		SendError(c, http.StatusInternalServerError, 5000, "Failed to fetch app stats")
		return
	}

	// Aggregate metrics
	peakConnectionsToday := 0
	totalMessagesToday := 0
	for _, stat := range stats {
		if stat.PeakConnections > peakConnectionsToday {
			peakConnectionsToday = stat.PeakConnections
		}
		totalMessagesToday += stat.TotalMessages
	}

	// Build chart data array (5-second interval format)
	chartData := make([]map[string]interface{}, 0, len(stats))
	for _, stat := range stats {
		chartData = append(chartData, map[string]interface{}{
			"timestamp":        stat.Timestamp,
			"peak_connections": stat.PeakConnections,
			"messages":         stat.TotalMessages,
		})
	}

	SendSuccess(c, http.StatusOK, gin.H{
		"peak_connections_today": peakConnectionsToday,
		"total_messages_today":   totalMessagesToday,
		"chart_data":             chartData,
	}, "App stats retrieved successfully")
}
