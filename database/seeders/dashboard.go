package seeders

import (
	"log"
	"math/rand"
	"time"

	"gorm.io/gorm"

	"gin-web-push/app/Models"
)

// SeedDB populates the database with initial dummy data
func SeedDB(db *gorm.DB) {
	var userCount int64
	db.Model(&models.User{}).Count(&userCount)

	if userCount > 0 {
		log.Println("Database already seeded, skipping")
		return
	}

	log.Println("Seeding database with mock data...")

	// 1. Create a dummy user
	seedPwd := "8d969eef6ecad3c29a3a629280e686cf0c3f5d5a86aff3ca12020c923adc6c92" // SHA256 of "123456"
	user := models.User{
		Email:     "dummy@example.com",
		Password:  &seedPwd,
		CreatedAt: time.Now().Add(-48 * time.Hour),
	}
	if err := db.Create(&user).Error; err != nil {
		log.Printf("Failed to seed user: %v\n", err)
		return
	}

	// 2. Create 2 Apps (1 Channel, 1 Beam)
	appChannel := models.App{
		UserID:    user.ID,
		Name:      "dummy-channel-app",
		Type:      "channel",
		Plan:      "sandbox",
		Status:    "active",
		CreatedAt: time.Now().Add(-24 * time.Hour),
	}
	db.Create(&appChannel)

	appBeam := models.App{
		UserID:    user.ID,
		Name:      "dummy-beams-app",
		Type:      "beam",
		Plan:      "sandbox",
		Status:    "active",
		CreatedAt: time.Now().Add(-24 * time.Hour),
	}
	db.Create(&appBeam)

	// 3. Create Keys for Channel app
	keyChannel := models.AppKey{
		AppID:       appChannel.ID,
		AppIDString: "123456",
		Key:         "dummy_key_channel",
		Secret:      "dummy_secret_channel",
		Cluster:     "mt1",
	}
	db.Create(&keyChannel)

	// 4. Create Historical Stats for 5s graph representations
	now := time.Now()
	// Let's seed the last 60 seconds (12 data points of 5 seconds each)
	for i := 11; i >= 0; i-- {
		statTimestamp := now.Add(time.Duration(-i*5) * time.Second)
		db.Create(&models.AppStat{
			AppID:           appChannel.ID,
			Timestamp:       statTimestamp,
			PeakConnections: rand.Intn(100),
			TotalMessages:   rand.Intn(500),
		})
	}

	log.Println("Database seeded successfully")
}
