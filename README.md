# ЮрАгент

Веб-система для юридического агентства: учёт клиентов и дел, хронология событий, генерация документов (PDF / RTF / DOCX), роли и аудит действий сотрудников.

| Компонент | Стек |
|-----------|------|
| API | Go 1.22, Gin, JWT (HttpOnly cookies), WebSocket |
| Frontend | Vue 3, Vite |
| PDF-воркер | Python 3, Django, ReportLab, RabbitMQ |
| БД | PostgreSQL 14+ |

---

## Требования

- **PostgreSQL 14+**
- **Go 1.22+**
- **Node.js 18+** и npm
- **Python 3.10+**
- **RabbitMQ** — только для очереди генерации документов (без него всё остальное работает)

Проверка PostgreSQL на Linux:

```bash
sudo pg_lsclusters
sudo systemctl start postgresql@14-main   # номер версии может отличаться
```

---

## Быстрый старт

```bash
git clone https://github.com/Voldo123/legal-agency-automation.git
cd legal-agency-automation

# 1. База данных
sudo -u postgres psql -c "CREATE DATABASE legal;"
sudo -u postgres psql -c "ALTER USER postgres PASSWORD 'postgres';"

export POSTGRES_DSN='postgres://postgres:postgres@127.0.0.1:5432/legal?sslmode=disable'
for f in db/001_init.sql db/002_seed.sql db/003_settings_and_event_fields.sql \
         db/004_files_client_case.sql db/005_seed_templates.sql db/006_user_deactivation.sql \
         db/008_seed_demo_irkutsk.sql db/009_registration_3nf.sql db/010_full_3nf.sql; do
  psql "$POSTGRES_DSN" -f "$f"
done

# 2. Конфиг API
cp backend/.env.example backend/.env
# Отредактируй backend/.env: JWT_*_SECRET, BOOTSTRAP_ADMIN_PASSWORD

# 3. Зависимости фронта (один раз)
cd frontend && npm install && cd ..

# 4. Запуск всего стека
sh openlegalagency.sh
```

Открой в браузере: **http://127.0.0.1:5173**

Остановка:

```bash
sh dislegalagency.sh
```

Логи: `.run/logs/` · PID-файлы: `.run/*.pid`

---

## Демо-доступ

После миграции `db/008_seed_demo_irkutsk.sql`:

| Поле | Значение |
|------|----------|
| Email | `zwi@local.ru` |
| Пароль | `Demo2026!` |
| Роль | admin |

Либо создай админа через `BOOTSTRAP_ADMIN_PASSWORD` в `backend/.env` при первом запуске API (логин по умолчанию: `admin@local`).

---

## Переменные окружения

Файл: `backend/.env` (шаблон — `backend/.env.example`).

| Переменная | Обязательно | Описание |
|------------|:-----------:|----------|
| `JWT_ACCESS_SECRET` | ✓ | Случайная строка для access-токена |
| `JWT_REFRESH_SECRET` | ✓ | Случайная строка для refresh-токена |
| `POSTGRES_DSN` | ✓ | `postgres://user:pass@127.0.0.1:5432/legal?sslmode=disable` |
| `BOOTSTRAP_ADMIN_PASSWORD` | | Пароль первого администратора |
| `HTTP_ADDR` | | `:8080` по умолчанию |
| `CORS_ALLOWED_ORIGINS` | | `http://localhost:5173,http://127.0.0.1:5173` |
| `STORAGE_ROOT` | | Каталог загруженных файлов (по умолчанию `./storage`) |
| `RABBIT_URL` | | `amqp://guest:guest@localhost:5672/` |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASSWORD` | | Почта (уведомления клиентам, сброс пароля) |

Без SMTP письма не отправляются — это нормально для локальной разработки.

---

## Запуск по отдельности

**API**

```bash
cd backend
go run ./cmd/api
```

**Frontend**

```bash
cd frontend
npm run dev
```

**PDF-воркер** (нужен RabbitMQ)

```bash
sudo systemctl start rabbitmq-server

cd worker
python3 -m venv .venv && source .venv/bin/activate
pip install -r requirements.txt
export RABBIT_URL=amqp://guest:guest@localhost:5672/
export STORAGE_ROOT="$(cd .. && pwd)/storage"
export DJANGO_SETTINGS_MODULE=pdf_project.settings
python manage.py run_pdf_worker
```

---

## Структура репозитория

```
├── backend/          # REST API, WebSocket, RBAC
├── frontend/         # Vue SPA
├── worker/           # Генерация PDF/RTF/DOCX из очереди
├── db/               # SQL-миграции PostgreSQL
├── scripts/          # Общие функции для open/dislegalagency.sh
├── openlegalagency.sh    # Запуск API + фронт + воркер
└── dislegalagency.sh     # Остановка процессов приложения
```

---

## Роли

| Роль | Доступ |
|------|--------|
| **admin** | Полный доступ, пользователи, аудит, шаблоны, настройки |
| **lawyer** | Свои дела и связанные с ними клиенты |
| **observer** | Все дела и клиенты, только чтение |

---

## Частые проблемы

**PostgreSQL не принимает подключение**

```bash
sudo systemctl status postgresql@14-main
sudo -u postgres psql -c '\l'   # база legal должна существовать
```

**Фронт не видит API**

Убедись, что API слушает `:8080`, а в `CORS_ALLOWED_ORIGINS` указан адрес, с которого открываешь фронт.

**PDF / DOCX / RTF не генерируются**

1. Запущен RabbitMQ: `sudo systemctl start rabbitmq-server`
2. Запущен воркер (через `openlegalagency.sh` или вручную)
3. В логах: `.run/logs/worker.log`

**DOCX: `No module named 'docx'`**

```bash
cd worker && source .venv/bin/activate && pip install -r requirements.txt
```

---

## Лицензия

Учебный / дипломный проект. Используй и дорабатывай свободно.
