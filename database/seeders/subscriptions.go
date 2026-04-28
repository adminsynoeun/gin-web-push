package seeders

import (
	"log"
	"time"

	"gin-web-push/app/Models"

	"github.com/brianvoe/gofakeit/v6"
	"gorm.io/gorm"
)

func SeedSubscriptions(db *gorm.DB) {
	log.Println("Seeding subscriptions...")

	var users []models.User
	var channels []models.Channel

	db.Find(&users)
	db.Find(&channels)

	if len(users) == 0 || len(channels) == 0 {
		log.Println("Missing users or channels, skipping subscriptions seed.")
		return
	}

	var count int64
	db.Model(&models.Subscription{}).Count(&count)
	if count > 0 {
		return
	}

	var subs []models.Subscription

	for _, u := range users {
		numSubs := gofakeit.Number(1, 3)
		subscribedChannels := make(map[string]bool)

		for i := 0; i < numSubs; i++ {
			ch := channels[gofakeit.Number(0, len(channels)-1)]
			if !subscribedChannels[ch.Name] {
				subscribedChannels[ch.Name] = true
				subs = append(subs, models.Subscription{
					UserID:    u.ID,
					Channel:   ch.Name,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				})
			}
		}
	}

	if len(subs) > 0 {
		if err := db.Create(&subs).Error; err != nil {
			log.Fatalf("Failed to seed subscriptions: %v", err)
		}
		log.Println("Subscriptions seeded successfully!")
	} else {
		log.Println("No subscriptions to seed.")
	}
}
