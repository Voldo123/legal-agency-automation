package mailutil

import (
	"errors"
	"fmt"
	"net/smtp"
	"strings"

	"legal-agency/backend/internal/config"
)

var ErrSMTPNotConfigured = errors.New("smtp not configured")

func SendNewPassword(cfg config.Config, to, password string) error {
	if cfg.SMTPHost == "" {
		return ErrSMTPNotConfigured
	}
	addr := fmt.Sprintf("%s:%d", cfg.SMTPHost, cfg.SMTPPort)
	body := strings.Join([]string{
		"Администратор сбросил пароль вашей учётной записи в системе «ЮрАгент».",
		"",
		"Временный пароль для входа:",
		password,
		"",
		"После входа смените пароль в разделе «Профиль».",
		"Никому не сообщайте этот пароль.",
	}, "\n")
	msg := []byte(strings.Join([]string{
		fmt.Sprintf("From: %s", cfg.SMTPFrom),
		fmt.Sprintf("To: %s", to),
		"Subject: Новый временный пароль — ЮрАгент",
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		body,
	}, "\r\n"))
	auth := smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPassword, cfg.SMTPHost)
	return smtp.SendMail(addr, auth, envelopeAddr(cfg.SMTPFrom), []string{to}, msg)
}

