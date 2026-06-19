package http

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"legal-agency/backend/internal/audit"
	"legal-agency/backend/internal/rbac"

	"github.com/gin-gonic/gin"
)

func (a *API) StaffRegistrationsPending(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	rows, err := a.DB.Pool.Query(ctx, `
		SELECT id, email, full_name, COALESCE(phone,''), verification_sent_at, email_verified_at, created_at
		FROM staff_registrations
		WHERE hr_approved_at IS NULL
		ORDER BY email_verified_at NULLS LAST, created_at ASC
	`)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	defer rows.Close()

	list := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var email, fullName, phone string
		var sent, created time.Time
		var verifiedPtr *time.Time
		if err := rows.Scan(&id, &email, &fullName, &phone, &sent, &verifiedPtr, &created); err != nil {
			jsonErr(c, http.StatusInternalServerError, "db_error")
			return
		}
		item := map[string]any{
			"id": id, "email": email, "full_name": fullName, "phone": phone,
			"verification_sent_at": sent.Format(time.RFC3339),
			"created_at":        created.Format(time.RFC3339),
			"email_verified":    verifiedPtr != nil,
		}
		if verifiedPtr != nil {
			item["email_verified_at"] = verifiedPtr.Format(time.RFC3339)
		}
		list = append(list, item)
	}
	c.JSON(http.StatusOK, gin.H{"registrations": list})
}

func (a *API) StaffRegistrationApprove(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		jsonErr(c, http.StatusBadRequest, "bad_id")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	var email, hash, fullName, phone string
	var verified *time.Time
	err = a.DB.Pool.QueryRow(ctx, `
		SELECT email, password_hash, full_name, COALESCE(phone,''), email_verified_at
		FROM staff_registrations WHERE id = $1 AND hr_approved_at IS NULL
	`, id).Scan(&email, &hash, &fullName, &phone, &verified)
	if err != nil {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	if verified == nil {
		jsonValidation(c, "Сначала сотрудник должен подтвердить почту по коду")
		return
	}

	var observerRoleID int64
	err = a.DB.Pool.QueryRow(ctx, `SELECT id FROM roles WHERE name = 'observer'`).Scan(&observerRoleID)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "role_missing")
		return
	}

	tx, err := a.DB.Pool.Begin(ctx)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	defer tx.Rollback(ctx)

	var userID int64
	err = tx.QueryRow(ctx, `
		INSERT INTO users (email, password, full_name, phone, is_active, role_id)
		VALUES ($1, $2, $3, NULLIF($4,''), true, $5)
		ON CONFLICT (email) DO NOTHING
		RETURNING id
	`, email, hash, fullName, phone, observerRoleID).Scan(&userID)
	if err != nil {
		_ = tx.QueryRow(ctx, `SELECT id FROM users WHERE LOWER(email)=LOWER($1)`, email).Scan(&userID)
		if userID == 0 {
			jsonErr(c, http.StatusConflict, "conflict")
			return
		}
	}

	_, err = tx.Exec(ctx, `
		UPDATE staff_registrations
		SET hr_approved_at = NOW(), user_id = $1
		WHERE id = $2
	`, userID, id)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	if err := tx.Commit(ctx); err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}

	cur, _ := rbac.CurrentUser(c)
	uid := cur.ID
	audit.Log(ctx, a.DB.Pool, &uid, clientIP(c), "staff_registration_approve", "user", fmt.Sprintf("%d", userID))

	c.JSON(http.StatusOK, gin.H{
		"user_id": userID,
		"role":    "observer",
		"message": "Сотрудник допущен с ролью «Наблюдатель». Для работы с делами назначьте роль «Юрист».",
	})
}

func (a *API) StaffRegistrationReject(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		jsonErr(c, http.StatusBadRequest, "bad_id")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	ct, err := a.DB.Pool.Exec(ctx, `DELETE FROM staff_registrations WHERE id = $1 AND hr_approved_at IS NULL`, id)
	if err != nil || ct.RowsAffected() == 0 {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	cur, _ := rbac.CurrentUser(c)
	uid := cur.ID
	audit.Log(ctx, a.DB.Pool, &uid, clientIP(c), "staff_registration_reject", "registration", fmt.Sprintf("%d", id))
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}
