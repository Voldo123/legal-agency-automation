# Общие функции для openlegalagency.sh / dislegalagency.sh
# ROOT задаётся в openlegalagency.sh / dislegalagency.sh через LEGAL_AGENCY_ROOT.

if [ -z "${LEGAL_AGENCY_ROOT:-}" ]; then
  printf '%s\n' "Внутренняя ошибка: LEGAL_AGENCY_ROOT не задан. Запускайте: sh openlegalagency.sh" >&2
  exit 1
fi
ROOT="$LEGAL_AGENCY_ROOT"
RUN_DIR="$ROOT/.run"
LOG_DIR="$RUN_DIR/logs"

API_PID="$RUN_DIR/api.pid"
FRONT_PID="$RUN_DIR/frontend.pid"
WORKER_PID="$RUN_DIR/worker.pid"

API_PORT=8080
FRONT_PORT=5173

mkdir -p "$RUN_DIR" "$LOG_DIR" "$ROOT/storage"

ensure_run_dir_writable() {
  if [ ! -w "$RUN_DIR" ]; then
    die ".run недоступна для записи (часто после sudo). Выполните: sudo chown -R \"\$(whoami):\$(whoami)\" \"$RUN_DIR\""
  fi
}

log() {
  printf '%s\n' "$*"
}

die() {
  log "Ошибка: $*"
  exit 1
}

require_user_not_root() {
  if [ "$(id -u)" -eq 0 ]; then
    log ""
    log "Не запускайте этот скрипт через sudo."
    log "Приложение (API, фронт, воркер) должно работать от вашего пользователя."
    log ""
    log "Если нужны только системные сервисы:"
    log "  sudo systemctl start postgresql@14-main"
    log "  sudo systemctl start rabbitmq-server"
    log ""
    log "Затем снова: sh openlegalagency.sh"
    exit 1
  fi
}

port_busy() {
  _port="$1"
  if command -v ss >/dev/null 2>&1; then
    ss -ltn 2>/dev/null | grep -q ":${_port} "
    return $?
  fi
  if command -v nc >/dev/null 2>&1; then
    nc -z 127.0.0.1 "$_port" 2>/dev/null
    return $?
  fi
  return 1
}

pid_alive() {
  _pid="$1"
  [ -n "$_pid" ] && kill -0 "$_pid" 2>/dev/null
}

kill_pid_gracefully() {
  _pid="$1"
  if ! pid_alive "$_pid"; then
    return 0
  fi
  kill "$_pid" 2>/dev/null || true
  _i=0
  while pid_alive "$_pid" && [ "$_i" -lt 20 ]; do
    sleep 0.3
    _i=$((_i + 1))
  done
  if pid_alive "$_pid"; then
    kill -9 "$_pid" 2>/dev/null || true
  fi
}

# PID процессов, слушающих TCP-порт (ss -ltnp).
pids_on_port() {
  _port="$1"
  if ! command -v ss >/dev/null 2>&1; then
    return 0
  fi
  ss -ltnp 2>/dev/null | grep ":${_port} " | grep -o 'pid=[0-9]*' | cut -d= -f2 | sort -u
}

stop_pidfile() {
  _name="$1"
  _file="$2"
  if [ -f "$_file" ]; then
    _pid=$(cat "$_file" 2>/dev/null || true)
    if pid_alive "$_pid"; then
      log "Останавливаю $_name (pid $_pid)..."
      kill_pid_gracefully "$_pid"
    fi
    rm -f "$_file"
  fi
}

stop_listeners_on_port() {
  _name="$1"
  _port="$2"
  for _pid in $(pids_on_port "$_port"); do
    if pid_alive "$_pid"; then
      log "Останавливаю $_name на порту $_port (pid $_pid)..."
      kill_pid_gracefully "$_pid"
    fi
  done
}

write_pid_from_port() {
  _file="$1"
  _port="$2"
  _pid=$(pids_on_port "$_port" | head -n 1)
  if [ -n "$_pid" ]; then
    echo "$_pid" >"$_file"
  fi
}

wait_for_port() {
  _port="$1"
  _timeout="${2:-45}"
  _i=0
  while [ "$_i" -lt "$_timeout" ]; do
    if port_busy "$_port"; then
      return 0
    fi
    sleep 1
    _i=$((_i + 1))
  done
  return 1
}

stop_worker_processes() {
  if ! command -v pgrep >/dev/null 2>&1; then
    return 0
  fi
  for _pid in $(pgrep -f "$ROOT/worker/.*manage.py run_pdf_worker" 2>/dev/null || true); do
    if pid_alive "$_pid"; then
      log "Останавливаю PDF-воркер (pid $_pid)..."
      kill_pid_gracefully "$_pid"
    fi
  done
}

stop_legal_agency_stack() {
  stop_pidfile "фронтенд" "$FRONT_PID"
  stop_pidfile "API" "$API_PID"
  stop_pidfile "PDF-воркер" "$WORKER_PID"
  stop_listeners_on_port "API" "$API_PORT"
  stop_listeners_on_port "фронтенд" "$FRONT_PORT"
  stop_worker_processes
  rm -f "$API_PID" "$FRONT_PID" "$WORKER_PID"
}

free_port_for_start() {
  _name="$1"
  _port="$2"
  _pidfile="$3"
  if ! port_busy "$_port"; then
    return 0
  fi
  if [ -f "$_pidfile" ] && pid_alive "$(cat "$_pidfile" 2>/dev/null)"; then
    return 0
  fi
  log "Порт $_port занят — освобождаю для $_name..."
  stop_listeners_on_port "$_name" "$_port"
  sleep 0.5
  if port_busy "$_port"; then
    die "Порт $_port всё ещё занят другим процессом"
  fi
}

check_postgres() {
  if command -v pg_isready >/dev/null 2>&1; then
    if pg_isready -h 127.0.0.1 -p 5432 -q 2>/dev/null; then
      return 0
    fi
  elif port_busy 5432; then
    return 0
  fi
  log "PostgreSQL не отвечает на 127.0.0.1:5432."
  log "Запустите: sudo systemctl start postgresql@14-main   (или свой кластер из pg_lsclusters)"
  return 1
}

check_rabbit() {
  if port_busy 5672; then
    return 0
  fi
  log "RabbitMQ не запущен (порт 5672) — PDF-очередь не будет работать."
  log "Запустите: sudo systemctl start rabbitmq-server"
  return 1
}

check_backend_env() {
  if [ ! -f "$ROOT/backend/.env" ]; then
    log "Нет backend/.env — скопируйте: cp backend/.env.example backend/.env"
    return 1
  fi
  return 0
}

ensure_frontend_deps() {
  if [ ! -d "$ROOT/frontend/node_modules" ]; then
    log "Устанавливаю зависимости фронтенда (npm install)..."
    (cd "$ROOT/frontend" && npm install) || die "npm install не удался"
  fi
}

ensure_worker_venv() {
  if [ ! -x "$ROOT/worker/.venv/bin/python" ]; then
    log "Создаю venv воркера..."
    python3 -m venv "$ROOT/worker/.venv" || die "python3 -m venv не удался"
  fi
  log "Проверка зависимостей воркера (pip install -r requirements.txt)..."
  "$ROOT/worker/.venv/bin/pip" install -q -r "$ROOT/worker/requirements.txt" || die "pip install не удался"
}

start_api() {
  ensure_run_dir_writable
  if [ -f "$API_PID" ] && pid_alive "$(cat "$API_PID")"; then
    log "API уже запущен (pid $(cat "$API_PID"))"
    return 0
  fi
  free_port_for_start "API" "$API_PORT" "$API_PID"
  log "Запуск API (лог: $LOG_DIR/api.log)..."
  (
    cd "$ROOT/backend" || exit 1
    export STORAGE_ROOT="$ROOT/storage"
    nohup go run ./cmd/api >>"$LOG_DIR/api.log" 2>&1 &
  )
  if ! wait_for_port "$API_PORT" 90; then
    die "API не стартовал — смотрите $LOG_DIR/api.log"
  fi
  write_pid_from_port "$API_PID" "$API_PORT"
}

start_frontend() {
  ensure_run_dir_writable
  if [ -f "$FRONT_PID" ] && pid_alive "$(cat "$FRONT_PID")"; then
    log "Фронтенд уже запущен (pid $(cat "$FRONT_PID"))"
    return 0
  fi
  free_port_for_start "фронтенд" "$FRONT_PORT" "$FRONT_PID"
  ensure_frontend_deps
  log "Запуск фронтенда (лог: $LOG_DIR/frontend.log)..."
  (
    cd "$ROOT/frontend" || exit 1
    nohup npm run dev -- --host 127.0.0.1 --port "$FRONT_PORT" >>"$LOG_DIR/frontend.log" 2>&1 &
  )
  if ! wait_for_port "$FRONT_PORT" 30; then
    die "Фронтенд не стартовал — смотрите $LOG_DIR/frontend.log"
  fi
  write_pid_from_port "$FRONT_PID" "$FRONT_PORT"
}

start_worker() {
  if [ -f "$WORKER_PID" ] && pid_alive "$(cat "$WORKER_PID")"; then
    log "PDF-воркер уже запущен (pid $(cat "$WORKER_PID"))"
    return 0
  fi
  stop_worker_processes
  if ! port_busy 5672; then
    log "PDF-воркер пропущен (нет RabbitMQ)."
    return 0
  fi
  ensure_worker_venv
  log "Запуск PDF-воркера (лог: $LOG_DIR/worker.log)..."
  (
    cd "$ROOT/worker" || exit 1
    export RABBIT_URL="${RABBIT_URL:-amqp://guest:guest@localhost:5672/}"
    export STORAGE_ROOT="$ROOT/storage"
    export DJANGO_SETTINGS_MODULE=pdf_project.settings
    nohup "$ROOT/worker/.venv/bin/python" manage.py run_pdf_worker >>"$LOG_DIR/worker.log" 2>&1 &
    echo $! >"$WORKER_PID"
  )
  sleep 1
  if ! pid_alive "$(cat "$WORKER_PID" 2>/dev/null)"; then
    log "Воркер не стартовал — смотрите $LOG_DIR/worker.log"
  fi
}

print_urls() {
  log ""
  log "Готово."
  log "  Интерфейс:  http://127.0.0.1:$FRONT_PORT"
  log "  API:        http://127.0.0.1:$API_PORT"
  log "  Логи:       $LOG_DIR/"
  log "  Остановка:  sh dislegalagency.sh"
  log ""
}
