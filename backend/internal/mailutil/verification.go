package mailutil

import (
	"fmt"
	"net/smtp"
	"strings"

	"legal-agency/backend/internal/config"
)

func SendVerificationCode(cfg config.Config, to, code string) error {
	if cfg.SMTPHost == "" {
		return ErrSMTPNotConfigured
	}
	addr := fmt.Sprintf("%s:%d", cfg.SMTPHost, cfg.SMTPPort)
	body := strings.Join([]string{
		"Код подтверждения регистрации в системе «ЮрАгент»: " + code,
		"",
		"Введите код на странице подтверждения почты.",
		"После подтверждения администратор проверит, что вы являетесь сотрудником организации.",
	}, "\n")
	msg := []byte(strings.Join([]string{
		fmt.Sprintf("From: %s", cfg.SMTPFrom),
		fmt.Sprintf("To: %s", to),
		"Subject: Подтверждение регистрации — ЮрАгент",
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		body,
	}, "\r\n"))
	auth := smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPassword, cfg.SMTPHost)
	return smtp.SendMail(addr, auth, envelopeAddr(cfg.SMTPFrom), []string{to}, msg)
}

func SendPasswordResetByAdmin(cfg config.Config, to string) error {
	if cfg.SMTPHost == "" {
		return ErrSMTPNotConfigured
	}
	addr := fmt.Sprintf("%s:%d", cfg.SMTPHost, cfg.SMTPPort)
	msg := []byte(strings.Join([]string{
		fmt.Sprintf("From: %s", cfg.SMTPFrom),
		fmt.Sprintf("To: %s", to),
		"Subject: Сброс пароля — ЮрАгент",
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		"Администратор инициировал сброс пароля. Используйте функцию «Забыли пароль» на странице входа или обратитесь к администратору.",
		"Новый пароль по соображениям безопасности не передаётся по почте в открытом виде.",
	}, "\r\n"))
	auth := smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPassword, cfg.SMTPHost)
	return smtp.SendMail(addr, auth, envelopeAddr(cfg.SMTPFrom), []string{to}, msg)
}
