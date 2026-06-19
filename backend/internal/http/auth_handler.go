package http

import (
	"context"
	"net/http"
	"strings"
	"time"

	"legal-agency/backend/internal/audit"
	"legal-agency/backend/internal/auth"
	"legal-agency/backend/internal/config"
	"legal-agency/backend/internal/db"
	"legal-agency/backend/internal/rbac"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	cfg config.Config
	db  *db.DB
}

func NewAuthHandler(cfg config.Config, database *db.DB) *AuthHandler {
	return &AuthHandler{cfg: cfg, db: database}
}

type loginReq struct {
	// Без tag `email`: дефолтный validator не принимает адреса вроде admin@local (нет точки в домене).
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "validation_error"})
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))

	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	var (
		userID   int64
		pwHash   string
		roleName string
		isActive bool
	)

	err := h.db.Pool.QueryRow(ctx, `
		SELECT u.id, u.password, r.name, u.is_active
		FROM users u
		JOIN roles r ON r.id = u.role_id
		WHERE LOWER(TRIM(u.email)) = $1
	`, email).Scan(&userID, &pwHash, &roleName, &isActive)
	if err != nil {
		var verified *time.Time
		var hrApproved *time.Time
		_ = h.db.Pool.QueryRow(ctx, `
			SELECT email_verified_at, hr_approved_at FROM staff_registrations
			WHERE LOWER(email)=$1 ORDER BY id DESC LIMIT 1
		`, email).Scan(&verified, &hrApproved)
		if verified == nil && hrApproved == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Подтвердите почту по коду из письма или завершите регистрацию"})
			return
		}
		if verified != nil && hrApproved == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Ожидается подтверждение администратором. Войти можно после одобрения заявки."})
			return
		}
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Неверный email или пароль"})
		return
	}
	if !isActive || !auth.CheckPassword(pwHash, req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Неверный email или пароль"})
		return
	}

	access, err := auth.SignAccess(h.cfg.JWTAccessSecret, userID, auth.Role(roleName), h.cfg.AccessTTL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token_sign_failed"})
		return
	}
	refresh, err := auth.SignRefresh(h.cfg.JWTRefreshSecret, userID, h.cfg.RefreshTTL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token_sign_failed"})
		return
	}

	rbac.SetAuthCookies(c, access, refresh, int(h.cfg.AccessTTL.Seconds()), int(h.cfg.RefreshTTL.Seconds()))
	audit.Log(ctx, h.db.Pool, &userID, clientIP(c), "auth_login", "auth", "")

	c.JSON(http.StatusOK, gin.H{"access_token": access})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	u, ok := rbac.CurrentUser(c)
	if ok {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		uid := u.ID
		audit.Log(ctx, h.db.Pool, &uid, clientIP(c), "auth_logout", "auth", "")
	}
	rbac.ClearAuthCookies(c)
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

type refreshReq struct {
	// kept for compatibility with the spec table; not used in cookie-mode
	RefreshToken string `json:"refresh_token"`
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	_ = c.ShouldBindJSON(&refreshReq{})
	rt, err := c.Cookie("refresh_token")
	if err != nil || rt == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	claims, err := auth.ParseRefresh(h.cfg.JWTRefreshSecret, rt)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	var (
		roleName string
		isActive bool
	)
	err = h.db.Pool.QueryRow(ctx, `
		SELECT r.name, u.is_active
		FROM users u
		JOIN roles r ON r.id = u.role_id
		WHERE u.id = $1
	`, claims.UserID).Scan(&roleName, &isActive)
	if err != nil || !isActive {
		rbac.ClearAuthCookies(c)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	access, err := auth.SignAccess(h.cfg.JWTAccessSecret, claims.UserID, auth.Role(roleName), h.cfg.AccessTTL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token_sign_failed"})
		return
	}

	// keep refresh as-is (no rotation in v1)
	rbac.SetAuthCookies(c, access, rt, int(h.cfg.AccessTTL.Seconds()), int(h.cfg.RefreshTTL.Seconds()))
	c.JSON(http.StatusOK, gin.H{"access_token": access})
}

