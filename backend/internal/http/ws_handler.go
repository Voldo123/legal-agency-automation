package http

import (
	"context"
	"net/http"
	"time"

	"legal-agency/backend/internal/auth"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var wsUp = websocket.Upgrader{
	HandshakeTimeout: 10 * time.Second,
	ReadBufferSize:   1024,
	WriteBufferSize:  1024,
}

func (a *API) ServeWS(c *gin.Context) {
	origin := c.Request.Header.Get("Origin")
	if origin != "" {
		allowed := false
		for _, o := range a.Cfg.CORSAllowedOrigins {
			if o == origin {
				allowed = true
				break
			}
		}
		if !allowed {
			c.Status(http.StatusForbidden)
			return
		}
	}

	token, err := c.Cookie("access_token")
	if err != nil || token == "" {
		c.Status(http.StatusUnauthorized)
		return
	}
	claims, err := auth.ParseAccess(a.Cfg.JWTAccessSecret, token)
	if err != nil {
		c.Status(http.StatusUnauthorized)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	var active bool
	if err := a.DB.Pool.QueryRow(ctx, `SELECT is_active FROM users WHERE id=$1`, claims.UserID).Scan(&active); err != nil || !active {
		c.Status(http.StatusUnauthorized)
		return
	}

	wsUp.CheckOrigin = func(r *http.Request) bool { return true }
	conn, err := wsUp.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	a.Hub.Register(claims.UserID, conn)
	defer func() {
		a.Hub.Unregister(claims.UserID, conn)
		_ = conn.Close()
	}()

	// Без таймаута чтения: клиент (уведомления) не шлёт кадры, иначе ReadMessage
	// падает по deadline → обрыв WS и в dev у Vite «ws proxy error: ECONNRESET».
	_ = conn.SetReadDeadline(time.Time{})

	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}
}
