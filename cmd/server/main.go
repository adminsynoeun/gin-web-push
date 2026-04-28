package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/net/http2"

	"gin-web-push/app/Http/Middleware"
	"gin-web-push/app/Providers"
	"gin-web-push/app/Providers/cache"
	"gin-web-push/app/Providers/logger"
	"gin-web-push/app/utils"
	appconfig "gin-web-push/config"
	"gin-web-push/database/migrations"
	"gin-web-push/routes"
)

func main() {
	// ── 1. Configuration ──────────────────────────────────────────────────────
	cfg := appconfig.Load()

	// ── 2. Logger ─────────────────────────────────────────────────────────────
	// GIN_MODE must be one of: debug | release | test
	ginMode := os.Getenv("GIN_MODE")
	switch ginMode {
	case gin.ReleaseMode, gin.TestMode:
		// keep as-is
	default:
		ginMode = gin.DebugMode
	}

	// zapEnv controls log format: "release" → JSON, anything else → console
	zapEnv := ginMode
	logger.Init(zapEnv)
	defer logger.Sync()

	sugar := logger.Sugar()

	utils.PrintStartupBanner()
	utils.LogDivider()

	// ── 3. Database — via DatabaseProvider ────────────────────────────────────
	utils.LogStep("Database", "connecting to PostgreSQL...")
	db := providers.InitDB(cfg)
	utils.LogOK("Database", "PostgreSQL connected")

	// ── 4. Migrations — via database/migrations ───────────────────────────────
	utils.LogStep("Migrations", "running pending migrations...")
	migrations.Run(db)
	utils.LogOK("Migrations", "all migrations applied")

	// ── 5. Seeders ────────────────────────────────────────────────────────────
	// Note: seeders still live at cmd/seeder — run separately in dev.
	// To run on boot uncomment: seeders.SeedDB(db)

	// ── 6. Redis cache ────────────────────────────────────────────────────────
	utils.LogStep("Redis", "connecting to cache...")
	redisClient, err := cache.New(cfg)
	if err != nil {
		utils.LogWarn("Redis", "unavailable — caching disabled")
		sugar.Warnw("Redis unavailable — caching disabled", "error", err)
		redisClient = nil
	} else {
		utils.LogOK("Redis", "cache connected")
	}

	// ── 7. Gin router ─────────────────────────────────────────────────────────
	gin.SetMode(ginMode)
	router := gin.New() // gin.New() — we add our own middlewares

	// Global middlewares
	router.Use(gin.Recovery())                                     // panic recovery
	router.Use(middleware.ZapLogger())                             // structured request logging
	router.Use(middleware.CORSMiddleware("http://localhost:3000")) // CORS

	// ── 8. Routes ─────────────────────────────────────────────────────────────
	utils.LogStep("Router", "registering routes...")
	routes.SetupRoutes(router, db, redisClient, cfg)
	utils.LogOK("Router", "all routes registered")

	utils.LogDivider()

	// ── 9. Resolve ports ──────────────────────────────────────────────────────
	// Plain-HTTP port (APP_PORT / HTTP_PORT, fallback 8001 if busy)
	httpPort := cfg.HTTPPort
	if httpPort == "" {
		httpPort = cfg.AppPort
	}
	if httpPort == "" {
		httpPort = "8000"
	}
	if ln, err := net.Listen("tcp", ":"+httpPort); err != nil {
		utils.LogWarn("Port", fmt.Sprintf("%s in use — switching to 8001", httpPort))
		sugar.Warnw(fmt.Sprintf("Port %s is already in use — switching to fallback port", httpPort), "fallback", "8001")
		httpPort = "8001"
	} else {
		_ = ln.Close()
	}

	// ── 10. Server setup — HTTP always runs; HTTPS also runs when SSL_ENABLED ──
	var servers []*http.Server

	// ── Plain HTTP (always on) ─────────────────────────────────────────────────
	httpSrv := &http.Server{
		Addr:         ":" + httpPort,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	servers = append(servers, httpSrv)

	utils.LogInfo("Mode", ginMode)
	utils.LogInfo("HTTP", ":"+httpPort)

	go func() {
		sugar.Infow("HTTP server listening", "addr", httpSrv.Addr)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server listen error: %v", err)
		}
	}()

	// ── HTTPS / HTTP2 (when SSL_ENABLED=true) ──────────────────────────────────
	if cfg.SSLEnabled {
		utils.LogStep("TLS", fmt.Sprintf("loading cert: %s | key: %s", cfg.SSLCert, cfg.SSLKey))

		tlsCert, err := tls.LoadX509KeyPair(cfg.SSLCert, cfg.SSLKey)
		if err != nil {
			log.Fatalf("[TLS] failed to load key pair: %v", err)
		}

		// Modern TLS config: TLS 1.2 minimum, prefer HTTP/2-friendly cipher suites.
		tlsCfg := &tls.Config{
			Certificates: []tls.Certificate{tlsCert},
			MinVersion:   tls.VersionTLS12,
			CipherSuites: []uint16{
				tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
				tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
				tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256,
				tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256,
				tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
				tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
			},
			NextProtos: []string{"h2", "http/1.1"}, // advertise HTTP/2 via ALPN
		}

		httpsPort := cfg.HTTPSPort
		if httpsPort == "" {
			httpsPort = "8443"
		}

		httpsSrv := &http.Server{
			Addr:         ":" + httpsPort,
			Handler:      router,
			TLSConfig:    tlsCfg,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		}

		// Enable HTTP/2 on the server (must be called before Serve).
		if err := http2.ConfigureServer(httpsSrv, &http2.Server{
			MaxHandlers:                  0, // unlimited
			MaxConcurrentStreams:         250,
			PermitProhibitedCipherSuites: false,
		}); err != nil {
			log.Fatalf("[HTTP2] failed to configure HTTP/2: %v", err)
		}

		servers = append(servers, httpsSrv)

		utils.LogInfo("HTTPS (HTTP/2)", ":"+httpsPort)
		utils.LogInfo("TLS Cert", cfg.SSLCert)

		// Start HTTPS server.
		// We use tls.NewListener + Serve() because the certificate is already
		// loaded into httpsSrv.TLSConfig; ListenAndServeTLS("","") would fail
		// trying to open an empty file path.
		go func() {
			sugar.Infow("HTTPS/2 server listening", "addr", httpsSrv.Addr)
			ln, err := net.Listen("tcp", httpsSrv.Addr)
			if err != nil {
				log.Fatalf("[TLS] failed to bind %s: %v", httpsSrv.Addr, err)
			}
			tlsLn := tls.NewListener(ln, httpsSrv.TLSConfig)
			if err := httpsSrv.Serve(tlsLn); err != nil && err != http.ErrServerClosed {
				log.Fatalf("HTTPS server listen error: %v", err)
			}
		}()

		utils.LogReady("https://localhost:" + httpsPort)
	}

	utils.LogInfo("Started", time.Now().Format("2006-01-02  15:04:05"))
	utils.LogReady("http://localhost:" + httpPort)

	// ── 11. Graceful shutdown ─────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	utils.LogShutdown()
	sugar.Info("Shutdown signal received — draining connections...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var lastErr error
	for _, srv := range servers {
		if err := srv.Shutdown(ctx); err != nil {
			sugar.Errorw("Graceful shutdown failed", "addr", srv.Addr, "error", err)
			lastErr = err
		}
	}

	utils.LogStopped(lastErr)
	if lastErr != nil {
		sugar.Errorw("Graceful shutdown had errors", "error", lastErr)
	} else {
		sugar.Info("Server stopped cleanly")
	}
}
