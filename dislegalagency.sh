#!/bin/sh
# Остановка процессов, запущенных openlegalagency.sh
# Использование: sh dislegalagency.sh

set -e
case "$0" in
  */*) _script_dir="$(CDPATH= cd "$(dirname "$0")" && pwd)" ;;
  *) _script_dir="$(pwd)" ;;
esac
LEGAL_AGENCY_ROOT="$_script_dir"
export LEGAL_AGENCY_ROOT
. "$LEGAL_AGENCY_ROOT/scripts/legal-agency-lib.sh"

require_user_not_root

log "Останавливаю ЮрАгент ($ROOT)..."

stop_legal_agency_stack

log "Готово. PostgreSQL и RabbitMQ скрипт не останавливает (системные сервисы)."
