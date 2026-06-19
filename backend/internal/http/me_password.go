package http

import (
	"context"
	"net/http"
	"time"

	"legal-agency/backend/internal/audit"
	"legal-agency/backend/internal/auth"
	"legal-agency/backend/internal/rbac"

	"github.com/gin-gonic/gin"
)

type mePasswordReq struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8,max=128"`
}

func (a *API) MeChangePassword(c *gin.Context) {
	u, ok := rbac.CurrentUser(c)
	if !ok {
		jsonErr(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req mePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonErr(c, http.StatusUnprocessableEntity, "validation_error")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var hash string
	err := a.DB.Pool.QueryRow(ctx, `SELECT password FROM users WHERE id=$1`, u.ID).Scan(&hash)
	if err != nil {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	if !auth.CheckPassword(hash, req.OldPassword) {
		jsonErr(c, http.StatusBadRequest, "wrong_password")
		return
	}
	newHash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "hash_failed")
		return
	}
	_, err = a.DB.Pool.Exec(ctx, `UPDATE users SET password=$1 WHERE id=$2`, newHash, u.ID)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	uid := u.ID
	audit.Log(ctx, a.DB.Pool, &uid, clientIP(c), "password_change_self", "user", "")
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}
