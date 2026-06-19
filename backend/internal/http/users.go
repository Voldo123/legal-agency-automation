package http

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"legal-agency/backend/internal/audit"
	"legal-agency/backend/internal/auth"
	"legal-agency/backend/internal/mailutil"
	"legal-agency/backend/internal/rbac"

	"github.com/gin-gonic/gin"
)

type userRow struct {
	ID                  int64   `json:"id"`
	Email               string  `json:"email"`
	FullName            string  `json:"full_name"`
	Phone               string  `json:"phone,omitempty"`
	Role                string  `json:"role"`
	RoleID              int64   `json:"role_id"`
	IsActive            bool    `json:"is_active"`
	DeactivationReason  *string `json:"deactivation_reason,omitempty"`
	DeactivatedAt       *string `json:"deactivated_at,omitempty"`
}

func scanUserRow(scanner interface{ Scan(...any) error }) (userRow, error) {
	var u userRow
	var reason *string
	var deactivatedAt *time.Time
	err := scanner.Scan(&u.ID, &u.Email, &u.FullName, &u.Phone, &u.Role, &u.RoleID, &u.IsActive, &reason, &deactivatedAt)
	if err != nil {
		return u, err
	}
	if reason != nil && strings.TrimSpace(*reason) != "" {
		u.DeactivationReason = reason
	}
	if deactivatedAt != nil {
		s := deactivatedAt.Format(time.RFC3339)
		u.DeactivatedAt = &s
	}
	return u, nil
}

const userSelectCols = `
		u.id, u.email, u.full_name, COALESCE(u.phone,''), r.name, r.id, u.is_active,
		u.deactivation_reason, u.deactivated_at
`

func (a *API) UsersList(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	roleName := c.Query("role")
	search := strings.TrimSpace(c.Query("search"))
	var isActive *bool
	if v := c.Query("is_active"); v != "" {
		b := v == "true" || v == "1"
		isActive = &b
	}

	limit, offset := limitOffset(c, 50, 200)
	orderSQL := orderClause(c, map[string]string{
		"id":         "u.id",
		"full_name":  "u.full_name",
		"email":      "u.email",
		"created_at": "u.created_at",
		"role":       "r.name",
	}, "id")

	where := `1=1`
	args := []any{}
	n := 1
	if roleName != "" {
		where += fmt.Sprintf(" AND r.name = $%d", n)
		args = append(args, roleName)
		n++
	}
	if isActive != nil {
		where += fmt.Sprintf(" AND u.is_active = $%d", n)
		args = append(args, *isActive)
		n++
	}
	if c.Query("active_only") == "1" {
		where += fmt.Sprintf(" AND u.is_active = $%d", n)
		args = append(args, true)
		n++
	}
	if search != "" {
		where += fmt.Sprintf(" AND (u.full_name ILIKE $%d OR u.email ILIKE $%d)", n, n)
		args = append(args, "%"+search+"%")
		n++
	}

	var total int64
	countQ := fmt.Sprintf(`
		SELECT COUNT(*)::bigint FROM users u JOIN roles r ON r.id = u.role_id WHERE %s
	`, where)
	if err := a.DB.Pool.QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}

	q := fmt.Sprintf(`
		SELECT %s
		FROM users u
		JOIN roles r ON r.id = u.role_id
		WHERE %s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, userSelectCols, where, orderSQL, n, n+1)
	args = append(args, limit, offset)

	rows, err := a.DB.Pool.Query(ctx, q, args...)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	defer rows.Close()

	var list []userRow
	for rows.Next() {
		u, err := scanUserRow(rows)
		if err != nil {
			jsonErr(c, http.StatusInternalServerError, "db_error")
			return
		}
		list = append(list, u)
	}
	c.JSON(http.StatusOK, gin.H{"users": list, "total": total})
}

type createUserReq struct {
	Email    string `json:"email" binding:"required,email"`
	FullName string `json:"full_name" binding:"required"`
	Phone    string `json:"phone"`
	RoleID   int64  `json:"role_id" binding:"required"`
}

func (a *API) UsersCreate(c *gin.Context) {
	jsonValidation(c, "Учётные записи создаются через самостоятельную регистрацию сотрудника и подтверждение администратором")
}

func (a *API) UsersGet(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		jsonErr(c, http.StatusBadRequest, "bad_id")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	q := fmt.Sprintf(`SELECT %s FROM users u JOIN roles r ON r.id = u.role_id WHERE u.id = $1`, userSelectCols)
	u, err := scanUserRow(a.DB.Pool.QueryRow(ctx, q, id))
	if err != nil {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	c.JSON(http.StatusOK, u)
}

type updateUserReq struct {
	FullName string `json:"full_name" binding:"required"`
	Phone    string `json:"phone"`
	RoleID   int64  `json:"role_id" binding:"required"`
}

func (a *API) UsersUpdate(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		jsonErr(c, http.StatusBadRequest, "bad_id")
		return
	}
	var req updateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonErr(c, http.StatusUnprocessableEntity, "validation_error")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	ct, err := a.DB.Pool.Exec(ctx, `
		UPDATE users SET full_name = $1, phone = NULLIF($2,''), role_id = $3 WHERE id = $4
	`, req.FullName, req.Phone, req.RoleID, id)
	if err != nil || ct.RowsAffected() == 0 {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	cur, _ := rbac.CurrentUser(c)
	uid := cur.ID
	audit.Log(ctx, a.DB.Pool, &uid, clientIP(c), "user_update", "user", fmt.Sprintf("%d", id))
	a.UsersGet(c)
}

type toggleUserReq struct {
	Reason string `json:"reason"`
}

func (a *API) UsersToggle(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		jsonErr(c, http.StatusBadRequest, "bad_id")
		return
	}
	var req toggleUserReq
	_ = c.ShouldBindJSON(&req)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	var active bool
	err = a.DB.Pool.QueryRow(ctx, `SELECT is_active FROM users WHERE id = $1`, id).Scan(&active)
	if err != nil {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	newVal := !active
	if !newVal {
		reason := strings.TrimSpace(req.Reason)
		if reason == "" {
			jsonValidation(c, "Укажите причину блокировки")
			return
		}
		if len([]rune(reason)) > 500 {
			jsonValidation(c, "Причина блокировки не более 500 символов")
			return
		}
		_, err = a.DB.Pool.Exec(ctx, `
			UPDATE users SET is_active = false, deactivation_reason = $1, deactivated_at = NOW()
			WHERE id = $2
		`, reason, id)
	} else {
		_, err = a.DB.Pool.Exec(ctx, `
			UPDATE users SET is_active = true, deactivation_reason = NULL, deactivated_at = NULL
			WHERE id = $1
		`, id)
	}
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	cur, _ := rbac.CurrentUser(c)
	uid := cur.ID
	auditObj := fmt.Sprintf("%d", id)
	if !newVal {
		auditObj = fmt.Sprintf("%d reason=%s", id, strings.TrimSpace(req.Reason))
	}
	audit.Log(ctx, a.DB.Pool, &uid, clientIP(c), "user_toggle", "user", auditObj)
	c.JSON(http.StatusOK, gin.H{"is_active": newVal})
}

func (a *API) UsersResetPassword(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		jsonErr(c, http.StatusBadRequest, "bad_id")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	var email string
	if err := a.DB.Pool.QueryRow(ctx, `SELECT email FROM users WHERE id = $1`, id).Scan(&email); err != nil {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}

	tempPw, err := randomPassword(12)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "password_gen_failed")
		return
	}
	hash, err := auth.HashPassword(tempPw)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "hash_failed")
		return
	}
	ct, err := a.DB.Pool.Exec(ctx, `UPDATE users SET password = $1 WHERE id = $2`, hash, id)
	if err != nil || ct.RowsAffected() == 0 {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}

	cur, _ := rbac.CurrentUser(c)
	uid := cur.ID
	audit.Log(ctx, a.DB.Pool, &uid, clientIP(c), "user_reset_password_request", "user", fmt.Sprintf("%d", id))

	mailErr := mailutil.SendNewPassword(a.Cfg, email, tempPw)
	if mailErr != nil {
		if !errors.Is(mailErr, mailutil.ErrSMTPNotConfigured) {
			log.Printf("mail send failed: %v", mailErr)
			mailutil.LogSMTPAuthHint(mailErr)
		}
		out := gin.H{
			"message":    "Пароль сброшен, но письмо не отправлено. Настройте SMTP или передайте пароль сотруднику иным способом.",
			"email_sent": false,
		}
		if a.Cfg.ShowTempPasswordInAPI {
			out["temp_password"] = tempPw
			out["message"] = "SMTP недоступен — временный пароль показан только в этом ответе (режим разработки)."
		}
		c.JSON(http.StatusOK, out)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "Новый временный пароль отправлен на почту сотрудника.",
		"email_sent": true,
	})
}

func randByte() (byte, error) {
	var b [1]byte
	_, err := rand.Read(b[:])
	return b[0], err
}

func randomPassword(n int) (string, error) {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		x, err := randByte()
		if err != nil {
			return "", err
		}
		b[i] = letters[int(x)%len(letters)]
	}
	return string(b), nil
}
