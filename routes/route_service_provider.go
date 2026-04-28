package routes

import (
	"gin-web-push/app/Http/Controllers"
	"gin-web-push/app/Http/Middleware"
	"gin-web-push/app/Providers"
	"gin-web-push/app/Providers/cache"
	"gin-web-push/app/Repositories"
	"gin-web-push/app/Services"
	appconfig "gin-web-push/config"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RouteServiceProvider mirrors Laravel's RouteServiceProvider.
// It owns the full dependency graph (repo → service → controller) and
// delegates route registration to focused, per-domain methods.
type RouteServiceProvider struct {
	router    *gin.Engine
	jwtSecret string

	// controllers (resolved once at boot, reused across all registrars)
	authCtrl      *controllers.AuthController
	oauthCtrl     *controllers.OAuthController
	appCtrl       *controllers.AppController
	healthCtrl    *controllers.HealthController
	legacyAppCtrl *controllers.LegacyAppController
	channelCtrl   *controllers.ChannelController
}

// newRouteServiceProvider wires every layer (repo → service → controller)
// and returns a provider ready to register routes.
func newRouteServiceProvider(
	router *gin.Engine,
	db *gorm.DB,
	redisClient *cache.Client,
	cfg *appconfig.Config,
) *RouteServiceProvider {
	// ── Repositories ──────────────────────────────────────────────────────────
	userRepo := repositories.NewUserRepository(db)
	appRepo := repositories.NewAppRepository(db)

	mailer := providers.NewMailer(cfg)

	authSvc := services.NewAuthService(userRepo, cfg.JWTSecret, mailer, cfg.FrontendURL)
	appSvc := services.NewAppService(appRepo, redisClient)
	
	channelRepo := repositories.NewChannelRepository(db)
	channelSvc := services.NewChannelService(channelRepo)

	// ── Controllers ───────────────────────────────────────────────────────────
	return &RouteServiceProvider{
		router:        router,
		jwtSecret:     cfg.JWTSecret,
		authCtrl:      controllers.NewAuthController(authSvc),
		oauthCtrl:     controllers.NewOAuthController(authSvc),
		appCtrl:       controllers.NewAppController(appSvc),
		healthCtrl:    controllers.NewHealthController(),
		legacyAppCtrl: controllers.NewLegacyAppController(db),
		channelCtrl:   controllers.NewChannelController(channelSvc),
	}
}

// Boot registers all route groups — called once from SetupRoutes.
func (p *RouteServiceProvider) Boot() {
	p.registerHealthRoutes()
	p.registerApiRoutes()
}

// ── Route groups ───────────────────────────────────────────────────────────────

func (p *RouteServiceProvider) registerHealthRoutes() {
	p.router.GET("/health", p.healthCtrl.Health)
}

// registerApiRoutes mounts /api/v1 with global rate limiting.
func (p *RouteServiceProvider) registerApiRoutes() {
	api := p.router.Group("/api/v1")
	api.Use(middleware.RateLimit())

	p.registerAuthRoutes(api)
	p.registerProtectedRoutes(api)
}

// registerAuthRoutes — public endpoints, no JWT required.
func (p *RouteServiceProvider) registerAuthRoutes(api *gin.RouterGroup) {
	auth := api.Group("/auth")
	{
		auth.POST("/register", p.authCtrl.Register)
		auth.POST("/login", p.authCtrl.Login)
		auth.POST("/refresh", p.authCtrl.RefreshToken)
		auth.POST("/forgot-password", p.authCtrl.ForgotPassword)
		auth.POST("/reset-password", p.authCtrl.ResetPassword)

		// Social OAuth: client sends provider token → server returns internal JWTs
		oauth := auth.Group("/oauth")
		{
			oauth.POST("/google", p.oauthCtrl.GoogleOAuth)
			oauth.POST("/github", p.oauthCtrl.GitHubOAuth)
		}
	}
}

// registerProtectedRoutes — all endpoints under this group require a valid JWT.
func (p *RouteServiceProvider) registerProtectedRoutes(api *gin.RouterGroup) {
	protected := api.Group("")
	protected.Use(middleware.JWTAuth(p.jwtSecret))
	{
		p.registerSessionRoutes(protected)
		p.registerAppRoutes(protected)
		p.registerChannelRoutes(protected)
	}
}

// registerSessionRoutes — logout / session management.
func (p *RouteServiceProvider) registerSessionRoutes(r *gin.RouterGroup) {
	auth := r.Group("/auth")
	{
		auth.POST("/logout", p.authCtrl.Logout)
		auth.POST("/logout-all", p.authCtrl.LogoutAll)
	}
}

// registerAppRoutes — apps resource (paginated + cached).
// Legacy routes (keys, stats) remain until fully migrated to clean architecture.
func (p *RouteServiceProvider) registerAppRoutes(r *gin.RouterGroup) {
	apps := r.Group("/apps")
	{
		apps.GET("", p.appCtrl.ListApps)
		apps.GET("/:id", p.appCtrl.GetApp)

		// TODO: migrate to AppController once clean architecture is complete
		apps.GET("/:id/keys", p.legacyAppCtrl.GetAppKeys)
		apps.GET("/:id/stats", p.legacyAppCtrl.GetAppStats)
	}
}


// create /api/v1/channels route
func (p *RouteServiceProvider) registerChannelRoutes(api *gin.RouterGroup) {
	channels := api.Group("/channels")
	{
		channels.GET("", p.channelCtrl.ListChannels)
		channels.GET("/:id", p.channelCtrl.GetChannel)
		channels.POST("", p.channelCtrl.CreateChannel)
	}
}