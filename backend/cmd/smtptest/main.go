// Одноразовая проверка SMTP из backend/.env (go run ./cmd/smtptest)
package main

import (
	"fmt"
	"os"

	"legal-agency/backend/internal/config"
	"legal-agency/backend/internal/mailutil"
)

func main() {
	cfg := config.Load()
	if cfg.SMTPHost == "" {
		fmt.Println("SMTP_HOST не задан")
		os.Exit(1)
	}
	to := cfg.SMTPUser
	if len(os.Args) > 1 {
		to = os.Args[1]
	}
	err := mailutil.SendPlainText(cfg, to, "ЮрАгент: тест SMTP", "Если вы видите это письмо, отправка работает.")
	if err != nil {
		fmt.Printf("ОШИБКА: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("OK: письмо отправлено на %s\n", to)
}
