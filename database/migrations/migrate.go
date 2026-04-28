// Package migrations provides the database migration entry point.
// It delegates to the providers.MigrateAll function which runs GORM AutoMigrate
// for all registered models. For production workloads, consider replacing
// AutoMigrate with versioned SQL migration files (e.g., golang-migrate).
package migrations

import (
	"gin-web-push/app/Providers"

	"gorm.io/gorm"
)

// Run executes all pending GORM auto-migrations.
func Run(db *gorm.DB) {
	providers.MigrateAll(db)
}
