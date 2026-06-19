/** Начальная заметка при первом открытии (хранится только в браузере). */
export const projectNotesSeed = [
  {
    id: 'seed-project-guide',
    title: 'Шпаргалка по проекту',
    content: `Заметки по проекту «ЮрАгент»

ЗАПУСК И ОСТАНОВКА (из корня ~/legal-agency-automation, без sudo):
  sh openlegalagency.sh   — API :8080, фронт :5173
  sh dislegalagency.sh    — остановить приложение

PostgreSQL:
  export POSTGRES_DSN='postgres://postgres:postgres@127.0.0.1:5432/legal?sslmode=disable'
  psql "$POSTGRES_DSN" -f db/006_user_deactivation.sql

CORS: в backend/.env нужны оба origin:
  http://localhost:5173 и http://127.0.0.1:5173

PDF: скачивать только через интерфейс (cookie на фронте), не прямой URL :8080.

SMTP (Яндекс): пароль приложения «Почта», включить IMAP в настройках почты.
  Письма клиентам — при событиях в хронологии дела (email в карточке клиента).
  Тест: cd backend && go run ./cmd/smtptest/ ваш@email.ru

Логи API: .run/logs/api.log

Типичные ошибки:
  • role "zwil" does not exist — не задан POSTGRES_DSN
  • Логин не пускает — другой host (127.0.0.1 vs localhost) или CORS
  • SMTP 535 — не пароль приложения или выключен IMAP`,
    updatedAt: Date.now(),
  },
]
