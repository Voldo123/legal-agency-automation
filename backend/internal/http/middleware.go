package http

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"time"

	"legal-agency/backend/internal/rbac"

	"github.com/gin-gonic/gin"
)

const requestIDKey = "request_id"

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := c.GetHeader("X-Request-ID")
		if rid == "" {
			rid = newRequestID()
		}
		c.Set(requestIDKey, rid)
		c.Writer.Header().Set("X-Request-ID", rid)
		c.Next()
	}
}

func AccessLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		lat := time.Since(start)
		if raw != "" {
			path = path + "?" + raw
		}

		rid, _ := c.Get(requestIDKey)
		uid := int64(0)
		if u, ok := rbac.CurrentUser(c); ok {
			uid = u.ID
		}

		// JSON-ish single-line log for easy grep/parsing
		log.Printf(
			`{"ts":%q,"request_id":%q,"method":%q,"path":%q,"status":%d,"latency_ms":%d,"ip":%q,"user_id":%d}`,
			time.Now().UTC().Format(time.RFC3339Nano),
			toString(rid),
			c.Request.Method,
			path,
			c.Writer.Status(),
			lat.Milliseconds(),
			c.ClientIP(),
			uid,
		)
	}
}

func newRequestID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func toString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

