package http

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"legal-agency/backend/internal/rbac"

	"github.com/gin-gonic/gin"
)

func (a *API) NotificationsList(c *gin.Context) {
	u, ok := rbac.CurrentUser(c)
	if !ok {
		jsonErr(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	isRead := c.Query("is_read")
	notifType := strings.TrimSpace(c.Query("type"))
	limit, offset := limitOffset(c, 50, 200)
	orderSQL := orderClause(c, map[string]string{
		"id":         "id",
		"created_at": "created_at",
		"type":       "type",
	}, "created_at")

	q := `SELECT id, type, payload, is_read, created_at FROM notifications WHERE user_id = $1`
	args := []any{u.ID}
	n := 2
	if isRead == "true" {
		q += ` AND is_read = true`
	} else if isRead == "false" {
		q += ` AND is_read = false`
	}
	if notifType != "" {
		q += ` AND type = $` + strconv.Itoa(n)
		args = append(args, notifType)
		n++
	}
	q += ` ORDER BY ` + orderSQL + ` LIMIT $` + strconv.Itoa(n) + ` OFFSET $` + strconv.Itoa(n+1)
	args = append(args, limit, offset)

	rows, err := a.DB.Pool.Query(ctx, q, args...)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	defer rows.Close()
	list := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var typ string
		var payload []byte
		var read bool
		var ts time.Time
		if err := rows.Scan(&id, &typ, &payload, &read, &ts); err != nil {
			jsonErr(c, http.StatusInternalServerError, "db_error")
			return
		}
		list = append(list, map[string]any{
			"id": id, "type": typ, "payload": json.RawMessage(payload), "is_read": read,
			"created_at": ts.Format(time.RFC3339),
		})
	}
	c.JSON(http.StatusOK, gin.H{"notifications": list, "has_more": len(list) >= limit})
}

func (a *API) NotificationsRead(c *gin.Context) {
	u, ok := rbac.CurrentUser(c)
	if !ok {
		jsonErr(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		jsonErr(c, http.StatusBadRequest, "bad_id")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	ct, err := a.DB.Pool.Exec(ctx, `UPDATE notifications SET is_read=true WHERE id=$1 AND user_id=$2`, id, u.ID)
	if err != nil || ct.RowsAffected() == 0 {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	c.JSON(http.StatusOK, gin.H{"is_read": true})
}

func (a *API) NotificationsReadAll(c *gin.Context) {
	u, ok := rbac.CurrentUser(c)
	if !ok {
		jsonErr(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	_, _ = a.DB.Pool.Exec(ctx, `UPDATE notifications SET is_read=true WHERE user_id=$1`, u.ID)
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}
