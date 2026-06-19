package mailutil

import (
	"encoding/base64"
	"fmt"
	"net/smtp"
	"strings"

	"legal-agency/backend/internal/config"
)

// SendPlainText отправляет одно письмо (text/plain, UTF-8).
func SendPlainText(cfg config.Config, to, subject, body string) error {
	to = strings.TrimSpace(to)
	if to == "" {
		return nil
	}
	if cfg.SMTPHost == "" {
		return ErrSMTPNotConfigured
	}
	subject = strings.TrimSpace(subject)
	if subject == "" {
		subject = "(без темы)"
	}
	addr := fmt.Sprintf("%s:%d", cfg.SMTPHost, cfg.SMTPPort)
	encSubj := encodeSubjectRFC2047(subject)
	msg := []byte(strings.Join([]string{
		fmt.Sprintf("From: %s", cfg.SMTPFrom),
		fmt.Sprintf("To: %s", to),
		fmt.Sprintf("Subject: %s", encSubj),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"Content-Transfer-Encoding: 8bit",
		"",
		strings.TrimRight(body, "\n") + "\r\n",
	}, "\r\n"))
	auth := smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPassword, cfg.SMTPHost)
	return smtp.SendMail(addr, auth, envelopeAddr(cfg.SMTPFrom), []string{to}, msg)
}

func encodeSubjectRFC2047(s string) string {
	ascii := true
	for _, r := range s {
		if r > 127 {
			ascii = false
			break
		}
	}
	if ascii {
		return s
	}
	b := base64.StdEncoding.EncodeToString([]byte(s))
	return fmt.Sprintf("=?UTF-8?B?%s?=", b)
}
