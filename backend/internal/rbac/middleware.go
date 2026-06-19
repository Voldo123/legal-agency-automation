package rbac

import (
	"context"
	"net/http"
	"time"

	"legal-agency/backend/internal/auth"
	"legal-agency/backend/internal/config"
	"legal-agency/backend/internal/db"

	"github.com/gin-gonic/gin"
)

const (
	accessCookie  = "access_token"
	refreshCookie = "refresh_token"
)

type ContextUser struct {
	ID   int64
	Role auth.Role
}

func RequireAuth(cfg config.Config, database *db.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(accessCookie)
		if err != nil || token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		claims, err := auth.ParseAccess(cfg.JWTAccessSecret, token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		var active bool
		err = database.Pool.QueryRow(ctx, `SELECT is_active FROM users WHERE id = $1`, claims.UserID).Scan(&active)
		if err != nil || !active {
			ClearAuthCookies(c)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		c.Set("user", ContextUser{ID: claims.UserID, Role: claims.Role})
		c.Next()
	}
}

func RequireRole(roles ...auth.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		v, ok := c.Get("user")
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		u := v.(ContextUser)
		for _, r := range roles {
			if u.Role == r {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
	}
}

func ClearAuthCookies(c *gin.Context) {
	c.SetCookie(accessCookie, "", -1, "/", "", false, true)
	c.SetCookie(refreshCookie, "", -1, "/", "", false, true)
}

func SetAuthCookies(c *gin.Context, access, refresh string, accessTTLSeconds, refreshTTLSeconds int) {
	// HttpOnly cookies; Secure flag can be enabled behind HTTPS proxy.
	c.SetCookie(accessCookie, access, accessTTLSeconds, "/", "", false, true)
	c.SetCookie(refreshCookie, refresh, refreshTTLSeconds, "/", "", false, true)
}

// CurrentUser returns user from gin context (after RequireAuth).
func CurrentUser(c *gin.Context) (ContextUser, bool) {
	v, ok := c.Get("user")
	if !ok {
		return ContextUser{}, false
	}
	u, ok := v.(ContextUser)
	return u, ok
}

