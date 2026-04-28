package seeders

import (
	"gin-web-push/app/Models"
	"log"
	"time"

	"gin-web-push/app/Providers/auth"

	"github.com/brianvoe/gofakeit/v6"
	"gorm.io/gorm"
)

func SeedUsers(db *gorm.DB) {
	log.Println("Seeding users...")

	var count int64
	db.Model(&models.User{}).Count(&count)
	if count >= 20 {
		log.Printf("Already have %d users, skipping seeding.\n", count)
		return
	}

	totalToSeed := 20 - int(count)
	batchSize := 100

	// We can use a default password for all seeded users to make it faster,
	// or generate random ones. Let's generate a default one for simplicity
	// unless unique ones are strictly required.
	// The user said "generate auto", which could mean unique.
	// To be safe and helpful, I'll use a unique password but maybe optimize by reusing hashes?
	// No, let's just do it properly. 1000 hashes isn't THAT bad.

	rawPassword := "Admin2026"
	hashedPassword, _ := auth.HashPassword(rawPassword)

	for i := 0; i < totalToSeed; i += batchSize {
		size := batchSize
		if i+batchSize > totalToSeed {
			size = totalToSeed - i
		}

		users := make([]models.User, size)
		for j := 0; j < size; j++ {
			users[j] = models.User{
				Email:     gofakeit.Email(),
				Password:  &hashedPassword,
				APIKey:    gofakeit.UUID(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
		}

		if err := db.Create(&users).Error; err != nil {
			log.Fatalf("Failed to seed users: %v", err)
		}
		log.Printf("Seeded %d/%d users...", i+size, totalToSeed)
	}

	log.Println("Users seeded successfully!")
}
