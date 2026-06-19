#!/bin/sh
# Запуск стека для разработки: API + фронт + PDF-воркер (если есть RabbitMQ).
# Использование: sh openlegalagency.sh
# Не используйте sudo — см. проверку в скрипте.

set -e
# При «sh openlegalagency.sh» в $0 нет пути — тогда корень = текущая папка (нужно cd в репозиторий).
case "$0" in
  */*) _script_dir="$(CDPATH= cd "$(dirname "$0")" && pwd)" ;;
  *) _script_dir="$(pwd)" ;;
esac
LEGAL_AGENCY_ROOT="$_script_dir"
export LEGAL_AGENCY_ROOT
. "$LEGAL_AGENCY_ROOT/scripts/legal-agency-lib.sh"

require_user_not_root

log "Корень проекта: $ROOT"
log ""

_ok=0
check_postgres || _ok=1
check_backend_env || _ok=1
if [ "$_ok" -ne 0 ]; then
  exit 1
fi

check_rabbit || true

start_api
start_frontend
start_worker

print_urls
