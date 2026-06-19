package http

import (
	"context"
	"net/http"
	"time"

	"legal-agency/backend/internal/rbac"

	"github.com/gin-gonic/gin"
)

type meResp struct {
	ID       int64  `json:"id"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	Phone    string `json:"phone,omitempty"`
	Role     string `json:"role"`
	IsActive bool   `json:"is_active"`
}

func (a *API) Me(c *gin.Context) {
	u, ok := rbac.CurrentUser(c)
	if !ok {
		jsonErr(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	var email, fullName, phone, role string
	var active bool
	err := a.DB.Pool.QueryRow(ctx, `
		SELECT u.email, u.full_name, COALESCE(u.phone,''), r.name, u.is_active
		FROM users u JOIN roles r ON r.id = u.role_id
		WHERE u.id = $1
	`, u.ID).Scan(&email, &fullName, &phone, &role, &active)
	if err != nil {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	c.JSON(http.StatusOK, meResp{
		ID: u.ID, Email: email, FullName: fullName, Phone: phone, Role: role, IsActive: active,
	})
}
