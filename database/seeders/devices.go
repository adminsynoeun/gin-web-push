package seeders

import (
	"log"
	"time"

	"gin-web-push/app/Models"

	"github.com/brianvoe/gofakeit/v6"
	"gorm.io/gorm"
)

func SeedDevices(db *gorm.DB) {
	log.Println("Seeding devices...")

	var users []models.User
	db.Find(&users)
	if len(users) == 0 {
		log.Println("No users found, skipping devices seed.")
		return
	}

	var count int64
	db.Model(&models.Device{}).Count(&count)
	if count > 0 {
		return
	}

	platforms := []string{"ios", "android", "web"}
	var devices []models.Device

	for _, u := range users {
		numDevices := gofakeit.Number(1, 2)
		for i := 0; i < numDevices; i++ {
			devices = append(devices, models.Device{
				UserID:    u.ID,
				Token:     gofakeit.UUID(), // Mock push token
				Platform:  platforms[gofakeit.Number(0, len(platforms)-1)],
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			})
		}
	}

	if len(devices) > 0 {
		if err := db.Create(&devices).Error; err != nil {
			log.Fatalf("Failed to seed devices: %v", err)
		}
		log.Println("Devices seeded successfully!")
	} else {
		log.Println("No devices to seed.")
	}
}
