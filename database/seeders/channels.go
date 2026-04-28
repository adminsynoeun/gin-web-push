package seeders

import (
	"log"
	"time"

	"gin-web-push/app/Models"

	"github.com/brianvoe/gofakeit/v6"
	"gorm.io/gorm"
)

func SeedChannels(db *gorm.DB) {
	log.Println("Seeding channels...")

	var count int64
	db.Model(&models.Channel{}).Count(&count)
	if count >= 10 {
		return
	}

	channels := []models.Channel{
		{Name: "General", Description: "General system notifications", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{Name: "Updates", Description: "App updates and changelogs", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{Name: "Alerts", Description: "Critical system alerts", CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}

	for i := 0; i < 7; i++ {
		channels = append(channels, models.Channel{
			Name:        gofakeit.Word(),
			Description: gofakeit.Sentence(5),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		})
	}

	if err := db.Create(&channels).Error; err != nil {
		log.Fatalf("Failed to seed channels: %v", err)
	}
	log.Println("Channels seeded successfully!")
}
