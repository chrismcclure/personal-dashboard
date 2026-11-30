# Compose startup and shutdown helpers for start.sh and stop.sh.
# Implements: CORE-016, CORE-017, CORE-018, CORE-011, UI-015
# Spec: docs/specs/0001-dashboard-foundation.md

# ensure_env copies the example on first run and leaves an existing file unchanged.
ensure_env() {
  local root=$1
  local dest="$root/.env"
  local example="$root/.env.example"
  if [[ -f "$dest" ]]; then
    return 0
  fi
  if [[ ! -f "$example" ]]; then
    echo "Missing .env.example. Cannot create local configuration." >&2
    exit 2
  fi
  cp "$example" "$dest"
  chmod 600 "$dest"
}

# require_docker exits 1 when Docker, Compose, or the engine is unavailable.
require_docker() {
  if ! command -v docker >/dev/null 2>&1; then
    echo "Docker is not on PATH. Install Docker Engine or Docker Desktop, then run ./start.sh again." >&2
    exit 1
  fi
  if ! docker compose version >/dev/null 2>&1; then
    echo "Docker Compose is not available. Install the Docker Compose plugin, then run ./start.sh again." >&2
    exit 1
  fi
  if ! docker info >/dev/null 2>&1; then
    echo "Docker is installed, but the engine is not running. Start Docker, then run ./start.sh again." >&2
    exit 1
  fi
}

# read_port uses DASHBOARD_PORT from the environment, then .env, then 8080.
read_port() {
  local root=$1
  if [[ -n "${DASHBOARD_PORT:-}" ]]; then
    printf '%s\n' "$DASHBOARD_PORT"
    return 0
  fi
  local file="$root/.env"
  if [[ -f "$file" ]]; then
    local line=""
    line="$(grep -E '^[[:space:]]*DASHBOARD_PORT=' "$file" | tail -n 1 || true)"
    if [[ -n "$line" ]]; then
      local value="${line#*=}"
      value="${value#\"}"
      value="${value%\"}"
      value="${value#\'}"
      value="${value%\'}"
      value="${value#"${value%%[![:space:]]*}"}"
      value="${value%"${value##*[![:space:]]}"}"
      if [[ -n "$value" ]]; then
        printf '%s\n' "$value"
        return 0
      fi
    fi
  fi
  printf '8080\n'
}

# port_is_open reports whether 127.0.0.1 is accepting connections on the port.
port_is_open() {
  local port=$1
  bash -c 'echo >/dev/tcp/127.0.0.1/"$1"' _ "$port" >/dev/null 2>&1
}

# assert_port_available exits 5 when another process holds the published port.
assert_port_available() {
  local root=$1
  local port=$2
  if ! port_is_open "$port"; then
    return 0
  fi
  local published=""
  published="$(docker compose --project-directory "$root" port app 8080 2>/dev/null || true)"
  if [[ "$published" == "127.0.0.1:${port}" ]]; then
    return 0
  fi
  echo "Port ${port} is already in use on 127.0.0.1." >&2
  echo "This script does not stop other processes." >&2
  echo "Set DASHBOARD_PORT in .env to a free port, then run ./start.sh again." >&2
  echo "Example: DASHBOARD_PORT=8081" >&2
  exit 5
}

# health_ok reads the HTTP status line from GET /healthz.
health_ok() {
  local port=$1
  local status=""
  status="$(bash -c '
    exec 3<>"/dev/tcp/127.0.0.1/$1" || exit 1
    printf "GET /healthz HTTP/1.0\r\nHost: 127.0.0.1\r\n\r\n" >&3
    IFS= read -r -t 2 status <&3 || exit 1
    printf "%s\n" "$status"
  ' _ "$port" 2>/dev/null)" || return 1
  [[ "$status" == *" 200 "* ]]
}

# report_app_exit distinguishes a migration failure from other container exits.
report_app_exit() {
  local root=$1
  local logs=""
  logs="$(docker compose --project-directory "$root" logs app --no-color --tail 80 2>/dev/null || true)"
  if printf '%s\n' "$logs" | grep -q "migrations failed"; then
    echo "Migrations failed. The database volume was not deleted." >&2
    local line=""
    line="$(printf '%s\n' "$logs" | grep "migrations failed" | tail -n 1 || true)"
    if [[ -n "$line" && "$line" != *"://"* && "$line" != *"password"* && "$line" != *"@"* ]]; then
      echo "$line" >&2
    fi
    echo "Diagnostics, from the repository directory: docker compose logs app" >&2
    exit 3
  fi
  echo "The application container exited during startup. Containers were left in place." >&2
  echo "Diagnostics, from the repository directory: docker compose logs app" >&2
  echo "Diagnostics, from the repository directory: docker compose logs postgres" >&2
  exit 2
}

# wait_for_ready polls health until the deadline, then exits 4.
wait_for_ready() {
  local root=$1
  local port=$2
  local timeout="${DASHBOARD_START_TIMEOUT:-180}"
  local deadline=$((SECONDS + timeout))
  while (( SECONDS < deadline )); do
    local cid=""
    local status=""
    cid="$(docker compose --project-directory "$root" ps -aq app 2>/dev/null || true)"
    cid="${cid%%$'\n'*}"
    if [[ -n "$cid" ]]; then
      status="$(docker inspect -f '{{.State.Status}}' "$cid" 2>/dev/null || true)"
      if [[ "$status" == "exited" || "$status" == "dead" ]]; then
        report_app_exit "$root"
      fi
    fi
    if health_ok "$port"; then
      return 0
    fi
    sleep 2
  done
  echo "The application did not become ready within ${timeout}s. Containers were left in place." >&2
  echo "Diagnostics, from the repository directory: docker compose logs app" >&2
  echo "Diagnostics, from the repository directory: docker compose logs postgres" >&2
  exit 4
}

# start_main is the ./start.sh entry point.
start_main() {
  local root="${ROOT:?}"
  require_docker
  ensure_env "$root"
  local port=""
  port="$(read_port "$root")"
  if [[ ! "$port" =~ ^[0-9]+$ ]] || (( port < 1 || port > 65535 )); then
    echo "DASHBOARD_PORT must be a number from 1 to 65535." >&2
    exit 2
  fi
  export DASHBOARD_PORT="$port"
  assert_port_available "$root" "$port"
  if ! docker compose --project-directory "$root" up --build -d; then
    echo "The image build or Compose start failed. Containers were left in place." >&2
    echo "Diagnostics, from the repository directory: docker compose logs app" >&2
    echo "Diagnostics, from the repository directory: docker compose logs postgres" >&2
    exit 2
  fi
  wait_for_ready "$root" "$port"
  echo "Eventually™ is ready: http://127.0.0.1:${port}/"
  echo "Logs, from the repository directory: docker compose logs app"
  echo "Stop: ./stop.sh"
}

# stop_main is the ./stop.sh entry point. It does not remove named volumes.
stop_main() {
  local root="${ROOT:?}"
  require_docker
  docker compose --project-directory "$root" down
  echo "Stopped. The database volume was kept."
  echo "Start again: ./start.sh"
}
