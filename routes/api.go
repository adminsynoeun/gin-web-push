package routes

import (
	"gin-web-push/app/Providers/cache"
	appconfig "gin-web-push/config"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRoutes is the single entry point called from main.go.
// It delegates all wiring and registration to RouteServiceProvider (Laravel-style).
func SetupRoutes(router *gin.Engine, db *gorm.DB, redisClient *cache.Client, cfg *appconfig.Config) {
	newRouteServiceProvider(router, db, redisClient, cfg).Boot()
}
