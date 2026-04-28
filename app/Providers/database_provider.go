package providers

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	appconfig "gin-web-push/config"
	"gin-web-push/app/Models"
)

// DB is the package-level database handle.
// It is set by OpenDB and can be used by legacy packages that need a global *gorm.DB.
var DB *gorm.DB

// OpenDB initialises the database connection, stores it in the package-level DB
// variable, and returns it. Use this when you need the global for legacy callers.
// New code should prefer the returned value from InitDB directly.
func OpenDB(cfg *appconfig.Config) *gorm.DB {
	DB = InitDB(cfg)
	return DB
}

// InitDB connects to PostgreSQL with a tuned connection pool.
func InitDB(cfg *appconfig.Config) *gorm.DB {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=%s",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort, cfg.AppTimezone,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Warn),
		// Disable automatic transactions per-query for speed (use explicit tx when needed)
		PrepareStmt: true,
	})
	if err != nil {
		log.Fatalf("[db] Failed to connect: %v", err)
	}

	// ── Connection pool tuning ────────────────────────────────────────────────
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("[db] Failed to get sql.DB: %v", err)
	}

	sqlDB.SetMaxOpenConns(25)                 // max simultaneous connections
	sqlDB.SetMaxIdleConns(10)                 // connections kept alive when idle
	sqlDB.SetConnMaxLifetime(30 * time.Minute) // recycle connections after 30 min
	sqlDB.SetConnMaxIdleTime(10 * time.Minute) // close idle connections after 10 min

	log.Println("[db] Connection pool established")
	return db
}

// MigrateAll runs auto-migrations for all registered models.
func MigrateAll(db *gorm.DB) {
	err := db.AutoMigrate(
		&models.User{},
		&models.App{},
		&models.AppKey{},
		&models.AppStat{},
		&models.RefreshToken{},
		&models.PasswordReset{},
		&models.Channel{},
	)
	if err != nil {
		log.Fatalf("[db] Migration failed: %v", err)
	}
	log.Println("[db] Migrations applied")
}
