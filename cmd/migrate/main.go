package main

import (
	"flag"
	"log"

	"gin-web-push/config"
	"gin-web-push/app/Models"
	"gin-web-push/database/seeders"
	"gin-web-push/app/Providers"
)

func main() {
	refresh := flag.Bool("refresh", false, "Drop tables before migrating")
	seed := flag.Bool("seed", false, "Seed database with dummy data after migrating")
	flag.Parse()

	// Load config
	cfg := config.Load()

	// Init Storage
	providers.OpenDB(cfg)

	if *refresh {
		log.Println("Refreshing tables...")
		// Drop all models' tables
		err := providers.DB.Migrator().DropTable(
			&models.Device{},
			&models.Subscription{},
			&models.Channel{},
			&models.User{},
			&models.App{},
			&models.AppKey{},
			&models.AppStat{},
		)
		if err != nil {
			log.Fatalf("Failed to drop tables: %v", err)
		}
	}

	log.Println("Migrating database...")
	// Auto migrate columns
	err := providers.DB.AutoMigrate(
		&models.User{},
		&models.Channel{},
		&models.Device{},
		&models.Subscription{},
		&models.App{},
		&models.AppKey{},
		&models.AppStat{},
	)
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	if *seed {
		log.Println("Seeding database...")
		seeders.SeedAll(providers.DB)
	}

	log.Println("Database migration completed successfully!")
}
