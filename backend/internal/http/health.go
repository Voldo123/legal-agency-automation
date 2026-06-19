package http

import (
	"context"
	"net"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rabbitmq/amqp091-go"
)

type depStatus struct {
	OK      bool   `json:"ok"`
	Message string `json:"message,omitempty"`
}

// Health is a cheap liveness endpoint (no external dependency checks).
func (a *API) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// Ready checks critical dependencies (DB; RabbitMQ if configured).
func (a *API) Ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	dbOK := depStatus{OK: true}
	if err := a.DB.Pool.Ping(ctx); err != nil {
		dbOK = depStatus{OK: false, Message: err.Error()}
	}

	rabbit := depStatus{OK: true}
	// RabbitMQ is optional in dev; if publisher wasn't created we treat it as "not configured".
	if a.Pub == nil {
		rabbit = depStatus{OK: true, Message: "not_configured"}
	} else {
		if err := pingRabbit(ctx, a.Cfg.RabbitURL); err != nil {
			rabbit = depStatus{OK: false, Message: err.Error()}
		}
	}

	ok := dbOK.OK && rabbit.OK
	code := http.StatusOK
	if !ok {
		code = http.StatusServiceUnavailable
	}
	c.JSON(code, gin.H{
		"ok":     ok,
		"db":     dbOK,
		"rabbit": rabbit,
		"time":   time.Now().UTC().Format(time.RFC3339Nano),
	})
}

func pingRabbit(ctx context.Context, url string) error {
	// amqp091-go Dial can block for a while; use a net.Dialer with timeout.
	dialer := net.Dialer{Timeout: 2 * time.Second}
	conn, err := amqp091.DialConfig(url, amqp091.Config{
		Dial: func(network, addr string) (net.Conn, error) {
			return dialer.DialContext(ctx, network, addr)
		},
		Properties: amqp091.Table{
			"connection_name": "legal-agency-readiness",
		},
	})
	if err != nil {
		return err
	}
	_ = conn.Close()
	return nil
}

