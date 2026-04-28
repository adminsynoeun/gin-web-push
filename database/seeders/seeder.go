package seeders

import (
	"log"

	"gorm.io/gorm"
)

func SeedAll(db *gorm.DB) {
	log.Println("Starting to seed database...")

	SeedUsers(db)
	SeedChannels(db)
	SeedDevices(db)
	SeedSubscriptions(db)

	log.Println("Database seeded completely!")
}
