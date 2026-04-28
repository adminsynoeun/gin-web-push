package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"gin-web-push/app/Providers/logger"
	repositories "gin-web-push/app/Repositories"
	services "gin-web-push/app/Services"
	"gin-web-push/app/Support/pagination"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AppController handles app management endpoints.
type AppController struct {
	appSvc services.AppService
}

// NewAppController constructs an AppController.
func NewAppController(appSvc services.AppService) *AppController {
	return &AppController{appSvc: appSvc}
}

// ListApps returns all apps for the authenticated user (paginated).
//
//	GET /api/v1/apps?page=1&page_size=15
func (ct *AppController) ListApps(c *gin.Context) {
	userID := c.GetUint("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "15"))

	apps, meta, err := ct.appSvc.PaginateApps(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		logger.Log.Error("list apps failed", zap.Uint("user_id", userID), zap.Error(err))
		SendError(c, http.StatusInternalServerError, 5000, "Failed to fetch apps")
		return
	}

	SendPaginated(c, apps, meta)
}

// GetApp returns a single app by ID.
//
//	GET /api/v1/apps/:id
func (ct *AppController) GetApp(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, err := parseUintParam(c, "id")
	if err != nil {
		SendError(c, http.StatusBadRequest, 4000, "Invalid app ID")
		return
	}

	app, err := ct.appSvc.GetAppByID(c.Request.Context(), id, userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			SendError(c, http.StatusNotFound, 4004, "App not found")
			return
		}
		logger.Log.Error("get app failed", zap.Uint("app_id", id), zap.Error(err))
		SendError(c, http.StatusInternalServerError, 5000, "Failed to fetch app")
		return
	}

	SendSuccess(c, http.StatusOK, app, "")
}

// ── helpers ───────────────────────────────────────────────────────────────────

func parseUintParam(c *gin.Context, param string) (uint, error) {
	val, err := strconv.ParseUint(c.Param(param), 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(val), nil
}

// PaginationQuery reads ?page and ?page_size query params with defaults.
func PaginationQuery(c *gin.Context) (page, pageSize int) {
	page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ = strconv.Atoi(c.DefaultQuery("page_size", strconv.Itoa(pagination.DefaultPageSize)))
	return
}
