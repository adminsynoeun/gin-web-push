package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// bucket holds the token-bucket state per client key.
type bucket struct {
	tokens   float64
	lastSeen time.Time
	mu       sync.Mutex
}

// rateLimiter manages per-key token buckets.
type rateLimiter struct {
	buckets  map[string]*bucket
	mu       sync.RWMutex
	rate     float64 // tokens added per second
	capacity float64 // max burst
}

var limiter *rateLimiter

func init() {
	limiter = &rateLimiter{
		buckets:  make(map[string]*bucket),
		rate:     10,  // 10 requests/second sustained
		capacity: 30,  // burst of 30
	}
	// Background goroutine cleans up stale buckets every minute.
	go limiter.cleanup()
}

// RateLimit is a token-bucket rate limiting middleware keyed by client IP.
// Use RateLimitWith to customise rate/capacity for specific route groups.
func RateLimit() gin.HandlerFunc {
	return rateLimitWith(limiter.rate, limiter.capacity)
}

// RateLimitWith creates a limiter with custom rate (req/s) and burst capacity.
func RateLimitWith(rate, capacity float64) gin.HandlerFunc {
	rl := &rateLimiter{
		buckets:  make(map[string]*bucket),
		rate:     rate,
		capacity: capacity,
	}
	go rl.cleanup()
	return rateLimitWith(rl.rate, rl.capacity)
}

func rateLimitWith(rate, capacity float64) gin.HandlerFunc {
	rl := &rateLimiter{
		buckets:  make(map[string]*bucket),
		rate:     rate,
		capacity: capacity,
	}
	go rl.cleanup()

	return func(c *gin.Context) {
		key := c.ClientIP()

		rl.mu.Lock()
		b, exists := rl.buckets[key]
		if !exists {
			b = &bucket{tokens: rl.capacity, lastSeen: time.Now()}
			rl.buckets[key] = b
		}
		rl.mu.Unlock()

		b.mu.Lock()
		defer b.mu.Unlock()

		now := time.Now()
		elapsed := now.Sub(b.lastSeen).Seconds()
		b.lastSeen = now

		// Refill tokens
		b.tokens += elapsed * rl.rate
		if b.tokens > rl.capacity {
			b.tokens = rl.capacity
		}

		if b.tokens < 1 {
			c.Header("Retry-After", "1")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"error": gin.H{
					"code":    4029,
					"details": "Rate limit exceeded — slow down",
				},
			})
			return
		}

		b.tokens--
		c.Next()
	}
}

// cleanup removes buckets that haven't been seen in 5 minutes.
func (rl *rateLimiter) cleanup() {
	ticker := time.NewTicker(time.Minute)
	for range ticker.C {
		rl.mu.Lock()
		for key, b := range rl.buckets {
			b.mu.Lock()
			if time.Since(b.lastSeen) > 5*time.Minute {
				delete(rl.buckets, key)
			}
			b.mu.Unlock()
		}
		rl.mu.Unlock()
	}
}
