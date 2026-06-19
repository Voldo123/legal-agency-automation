package http

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type ipBucket struct {
	mu        sync.Mutex
	windowEnd time.Time
	count     int
}

// LoginRateLimit limits login attempts per IP to reduce brute-force.
// Default: maxAttempts per window duration.
func LoginRateLimit(maxAttempts int, window time.Duration) gin.HandlerFunc {
	var buckets sync.Map // map[string]*ipBucket

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		v, _ := buckets.LoadOrStore(ip, &ipBucket{windowEnd: now.Add(window), count: 0})
		b := v.(*ipBucket)

		b.mu.Lock()
		if now.After(b.windowEnd) {
			b.windowEnd = now.Add(window)
			b.count = 0
		}
		b.count++
		n := b.count
		resetIn := time.Until(b.windowEnd)
		b.mu.Unlock()

		if n > maxAttempts {
			c.Header("Retry-After", formatRetryAfter(resetIn))
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "rate_limited"})
			c.Abort()
			return
		}

		c.Next()
	}
}

func formatRetryAfter(d time.Duration) string {
	sec := int(d.Seconds())
	if sec < 1 {
		sec = 1
	}
	return strconv.Itoa(sec)
}

