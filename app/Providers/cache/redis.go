package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gin-web-push/config"

	"github.com/redis/go-redis/v9"
)

// Client wraps a Redis client with helpers for JSON caching.
type Client struct {
	rdb *redis.Client
}

// New creates and pings a new Redis Client.
func New(cfg *config.Config) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:         cfg.RedisAddr,
		Password:     cfg.RedisPassword,
		DB:           0,
		PoolSize:     20,
		MinIdleConns: 5,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis: ping failed: %w", err)
	}

	return &Client{rdb: rdb}, nil
}

// Set serialises val as JSON and stores it with the given TTL.
func (c *Client) Set(ctx context.Context, key string, val interface{}, ttl time.Duration) error {
	data, err := json.Marshal(val)
	if err != nil {
		return fmt.Errorf("cache: marshal: %w", err)
	}
	return c.rdb.Set(ctx, key, data, ttl).Err()
}

// Get retrieves a cached value and unmarshals it into dest.
// Returns ErrCacheMiss if the key does not exist.
func (c *Client) Get(ctx context.Context, key string, dest interface{}) error {
	data, err := c.rdb.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return ErrCacheMiss
		}
		return fmt.Errorf("cache: get: %w", err)
	}
	return json.Unmarshal(data, dest)
}

// Del removes one or more keys.
func (c *Client) Del(ctx context.Context, keys ...string) error {
	return c.rdb.Del(ctx, keys...).Err()
}

// Invalidate removes all keys matching the given pattern (SCAN + DEL).
// Use sparingly on large data sets; prefer targeted Del in hot paths.
func (c *Client) Invalidate(ctx context.Context, pattern string) error {
	var cursor uint64
	for {
		keys, nextCursor, err := c.rdb.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			if err := c.rdb.Del(ctx, keys...).Err(); err != nil {
				return err
			}
		}
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
	return nil
}

// Underlying returns the raw *redis.Client for advanced operations.
func (c *Client) Underlying() *redis.Client {
	return c.rdb
}
