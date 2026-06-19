package http

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"legal-agency/backend/internal/mailutil"
)

var eventTimelineHeadlines = map[string]string{
	"lawyer_comment":      "Комментарий в хронологии",
	"claim_filed":         "Иск подан",
	"response_received":   "Получен ответ",
	"hearing_scheduled":   "Заседание",
	"decision_made":       "Решение по делу",
	"appeal_filed":        "Апелляция",
	"writ_received":       "Исполнительный лист",
	"payment":             "Оплата",
	"incoming_document":   "Входящий документ",
	"outgoing_document":   "Исходящий документ",
}

func eventTimelineHeadline(typ string) string {
	if h, ok := eventTimelineHeadlines[typ]; ok {
		return h
	}
	return "Новая запись в хронологии дела"
}

func truncateRunes(s string, max int) string {
	if max <= 0 || utf8.RuneCountInString(s) <= max {
		return s
	}
	var b strings.Builder
	n := 0
	for _, r := range s {
		if n >= max {
			break
		}
		b.WriteRune(r)
		n++
	}
	return b.String() + "…"
}

func looksLikeEmail(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) < 5 || len(s) > 254 {
		return false
	}
	if !strings.Contains(s, "@") {
		return false
	}
	at := strings.LastIndex(s, "@")
	if at <= 0 || at == len(s)-1 {
		return false
	}
	return true
}

func (a *API) loadDistinctClientEmailsForCase(ctx context.Context, caseID int64) ([]string, error) {
	rows, err := a.DB.Pool.Query(ctx, `
		SELECT DISTINCT TRIM(c.email)
		FROM case_clients cc
		JOIN clients c ON c.id = cc.client_id AND c.is_deleted = false
		WHERE cc.case_id = $1
		  AND c.email IS NOT NULL
		  AND TRIM(c.email) <> ''
	`, caseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	seen := map[string]struct{}{}
	for rows.Next() {
		var em string
		if err := rows.Scan(&em); err != nil {
			return nil, err
		}
		em = strings.TrimSpace(em)
		if !looksLikeEmail(em) {
			continue
		}
		key := strings.ToLower(em)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, em)
	}
	return out, rows.Err()
}

func (a *API) loadCaseNotifyMeta(ctx context.Context, caseID int64) (number, title, agencyLine string) {
	_ = a.DB.Pool.QueryRow(ctx, `
		SELECT COALESCE(number::text, ''), COALESCE(title, '')
		FROM cases WHERE id = $1 AND is_deleted = false
	`, caseID).Scan(&number, &title)
	var nm, ph, em *string
	_ = a.DB.Pool.QueryRow(ctx, `
		SELECT agency_name, agency_phone, agency_email FROM app_settings WHERE id = 1
	`).Scan(&nm, &ph, &em)
	parts := make([]string, 0, 3)
	if nm != nil && strings.TrimSpace(*nm) != "" {
		parts = append(parts, strings.TrimSpace(*nm))
	}
	if ph != nil && strings.TrimSpace(*ph) != "" {
		parts = append(parts, "тел. "+strings.TrimSpace(*ph))
	}
	if em != nil && strings.TrimSpace(*em) != "" {
		parts = append(parts, strings.TrimSpace(*em))
	}
	agencyLine = strings.Join(parts, " · ")
	return
}

// notifyCaseClientsAboutTimeline шлёт письма всем клиентам дела с непустым email (асинхронно).
func (a *API) notifyCaseClientsAboutTimeline(caseID int64, headline, detail string) {
	headline = strings.TrimSpace(headline)
	detail = strings.TrimSpace(detail)
	if headline == "" {
		headline = "Обновление по делу"
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		if strings.TrimSpace(a.Cfg.SMTPHost) == "" {
			return
		}
		emails, err := a.loadDistinctClientEmailsForCase(ctx, caseID)
		if err != nil {
			log.Printf("case client emails: %v", err)
			return
		}
		if len(emails) == 0 {
			return
		}
		num, ttl, agency := a.loadCaseNotifyMeta(ctx, caseID)
		if num == "" {
			num = fmt.Sprintf("id %d", caseID)
		}
		subject := fmt.Sprintf("Дело № %s: обновление", num)
		footer := "Контактные данные организации можно уточнить у вашего юриста."
		if agency != "" {
			footer = agency
		}
		body := fmt.Sprintf(`Здравствуйте!

По вашему делу № %s «%s» в хронологию добавлена запись.

%s

Текст записи:
%s

%s

Это автоматическое уведомление; отвечать на письмо не обязательно.`,
			num,
			ttl,
			headline,
			truncateRunes(detail, 1200),
			footer,
		)
		for _, to := range emails {
			if err := mailutil.SendPlainText(a.Cfg, to, subject, body); err != nil {
				log.Printf("case timeline email failed case_id=%d to=%s: %v", caseID, to, err)
				mailutil.LogSMTPAuthHint(err)
			}
		}
	}()
}
