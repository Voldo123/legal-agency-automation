#!/bin/sh
# Очистка операционных данных и загрузка демо: Иркутск, 30 дел, 17 заседаний, ~10 сотрудников.
# Использование (из корня репозитория):
#   sh scripts/seed-demo-irkutsk.sh
#   POSTGRES_DSN='postgres://...' sh scripts/seed-demo-irkutsk.sh

set -e

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DSN="${POSTGRES_DSN:-postgres://postgres:postgres@127.0.0.1:5432/legal?sslmode=disable}"

echo "==> Подключение: ${DSN%%@*}@***"
echo "==> Очистка клиентов, дел, сотрудников..."
psql "$DSN" -v ON_ERROR_STOP=1 -f "$ROOT/db/007_clear_operational_data.sql"

echo "==> Загрузка демо-данных (Иркутск)..."
psql "$DSN" -v ON_ERROR_STOP=1 -f "$ROOT/db/008_seed_demo_irkutsk.sql"

echo ""
echo "Готово."
echo "  Администратор: zwi@local.ru"
echo "  Пароль для всех учёток: Demo2026!"
echo "  Юристы: lawyer1@irk-legal.demo … lawyer8@irk-legal.demo"
echo "  Наблюдатель: observer@irk-legal.demo"
echo ""
echo "Перезапустите API при необходимости: sh dislegalagency.sh && sh openlegalagency.sh"
