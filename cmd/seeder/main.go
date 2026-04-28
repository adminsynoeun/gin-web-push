package main

import (
	"log"

	"gin-web-push/config"
	"gin-web-push/app/Models"
	"gin-web-push/database/seeders"
	"gin-web-push/app/Providers"

	"gorm.io/gorm"
)

func main() {
	// Load config
	cfg := config.Load()

	// Init Storage
	providers.OpenDB(cfg)

	// Run Seeders
	log.Println("Resetting users table for testing...")
	providers.DB.Session(&gorm.Session{AllowGlobalUpdate: true}).Unscoped().Delete(&models.User{})

	seeders.SeedUsers(providers.DB)

	log.Println("Seeding completed!")
}
