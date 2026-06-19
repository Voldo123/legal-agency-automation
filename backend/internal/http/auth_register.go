package http

import (
	"context"
	"crypto/rand"
	"math/big"
	"net/http"
	"strings"
	"time"

	"legal-agency/backend/internal/auth"
	"legal-agency/backend/internal/mailutil"

	"github.com/gin-gonic/gin"
)

type registerReq struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required,min=8"`
	FullName string `json:"full_name" binding:"required"`
	Phone    string `json:"phone"`
}

type verifyEmailReq struct {
	Email string `json:"email" binding:"required"`
	Code  string `json:"code" binding:"required"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonErr(c, http.StatusUnprocessableEntity, "validation_error")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if len(req.Password) < 8 {
		jsonValidation(c, "Пароль не короче 8 символов")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()

	var exists int
	_ = h.db.Pool.QueryRow(ctx, `SELECT COUNT(*)::int FROM users WHERE LOWER(email)=$1`, email).Scan(&exists)
	if exists > 0 {
		jsonValidation(c, "Пользователь с такой почтой уже зарегистрирован")
		return
	}
	_ = h.db.Pool.QueryRow(ctx, `
		SELECT COUNT(*)::int FROM staff_registrations
		WHERE LOWER(email)=$1 AND hr_approved_at IS NULL
	`, email).Scan(&exists)
	if exists > 0 {
		jsonValidation(c, "Заявка на регистрацию уже отправлена. Подтвердите почту или дождитесь решения администратора.")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "password_hash_failed")
		return
	}
	code, err := randomDigits(6)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "code_gen_failed")
		return
	}

	_, err = h.db.Pool.Exec(ctx, `
		INSERT INTO staff_registrations (email, password_hash, full_name, phone, verification_code, verification_sent_at)
		VALUES ($1, $2, $3, NULLIF($4,''), $5, NOW())
		ON CONFLICT (email) DO UPDATE SET
		  password_hash = EXCLUDED.password_hash,
		  full_name = EXCLUDED.full_name,
		  phone = EXCLUDED.phone,
		  verification_code = EXCLUDED.verification_code,
		  verification_sent_at = NOW(),
		  email_verified_at = NULL,
		  hr_approved_at = NULL,
		  user_id = NULL
	`, email, hash, strings.TrimSpace(req.FullName), strings.TrimSpace(req.Phone), code)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}

	if err := mailutil.SendVerificationCode(h.cfg, email, code); err != nil {
		if h.cfg.ShowTempPasswordInAPI {
			c.JSON(http.StatusCreated, gin.H{
				"message":           "registration_created",
				"email_sent":        false,
				"verification_code": code,
			})
			return
		}
		jsonErr(c, http.StatusServiceUnavailable, "smtp_unavailable")
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "registration_created", "email_sent": true})
}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	var req verifyEmailReq
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonErr(c, http.StatusUnprocessableEntity, "validation_error")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	code := strings.TrimSpace(req.Code)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var id int64
	var storedCode string
	var verified *time.Time
	err := h.db.Pool.QueryRow(ctx, `
		SELECT id, verification_code, email_verified_at
		FROM staff_registrations
		WHERE LOWER(email)=$1 AND hr_approved_at IS NULL
	`, email).Scan(&id, &storedCode, &verified)
	if err != nil {
		jsonValidation(c, "Заявка не найдена")
		return
	}
	if verified != nil {
		c.JSON(http.StatusOK, gin.H{"message": "already_verified"})
		return
	}
	if storedCode != code {
		jsonValidation(c, "Неверный код подтверждения")
		return
	}

	_, err = h.db.Pool.Exec(ctx, `
		UPDATE staff_registrations SET email_verified_at = NOW() WHERE id = $1
	`, id)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "email_verified", "next_step": "wait_hr_approval"})
}

func randomDigits(n int) (string, error) {
	var s strings.Builder
	for i := 0; i < n; i++ {
		v, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		s.WriteByte(byte('0' + v.Int64()))
	}
	return s.String(), nil
}
