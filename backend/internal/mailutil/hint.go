package mailutil

import (
	"log"
	"strings"
)

// LogSMTPAuthHint пишет подсказку в лог при типичной ошибке Яндекса 535.
func LogSMTPAuthHint(err error) {
	if err == nil {
		return
	}
	s := err.Error()
	if strings.Contains(s, "535") || strings.Contains(strings.ToLower(s), "authentication") {
		log.Printf("smtp hint: проверьте пароль приложения «Почта» на id.yandex.ru и доступ по IMAP/SMTP в настройках ящика")
	}
}
