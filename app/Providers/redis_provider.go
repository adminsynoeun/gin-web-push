package providers

import (
	"context"
	"log"

	appconfig "gin-web-push/config"

	"github.com/redis/go-redis/v9"
)

// RedisClient is the package-level Redis handle.
// Set by InitRedis; available to legacy packages that need a global client.
var RedisClient *redis.Client

// InitRedis connects to Redis and stores the client in the package-level
// RedisClient variable.
func InitRedis(cfg *appconfig.Config) {
	RedisClient = redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       0,
	})

	if _, err := RedisClient.Ping(context.Background()).Result(); err != nil {
		log.Fatalf("[redis] Failed to connect: %v", err)
	}

	log.Println("[redis] Connection established")
}
