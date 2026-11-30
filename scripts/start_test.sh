#!/usr/bin/env bash
# Verifies: CORE-016, CORE-017, CORE-018, CORE-011, UI-015
# Spec: docs/specs/0001-dashboard-foundation.md
# This script starts an isolated Compose project. Its cleanup removes only that
# project's volume. start.sh and stop.sh never delete volumes.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PROJECT="personal-dashboard-scripttest"
# shellcheck source=runtime.sh
source "$ROOT/scripts/runtime.sh"

fail() {
  echo "start_test: $*" >&2
  exit 1
}

perm_of() {
  stat -f '%OLp' "$1" 2>/dev/null || stat -c '%a' "$1"
}

expect_exit() {
  local want=$1
  shift
  set +e
  "$@"
  local got=$?
  set -e
  if [[ "$got" -ne "$want" ]]; then
    fail "expected exit ${want}, got ${got}: $*"
  fi
}

echo "start_test: static checks"
[[ -x "$ROOT/start.sh" && -x "$ROOT/stop.sh" ]] || fail "start.sh and stop.sh must be executable"
if grep -nE 'compose[[:space:]]+down[[:space:]]+.*-v|volume[[:space:]]+rm|system[[:space:]]+prune|container[[:space:]]+prune' \
  "$ROOT/start.sh" "$ROOT/stop.sh" "$ROOT/scripts/runtime.sh"; then
  fail "startup scripts contain a destructive command"
fi

echo "start_test: first-run configuration"
tmp="$(mktemp -d)"
cp "$ROOT/.env.example" "$tmp/.env.example"
ensure_env "$tmp"
[[ "$(perm_of "$tmp/.env")" == "600" ]] || fail "created .env mode is $(perm_of "$tmp/.env")"
cmp -s "$tmp/.env.example" "$tmp/.env" || fail "created .env does not match the example"
printf '\n# kept\n' >>"$tmp/.env"
kept="$(cksum "$tmp/.env")"
ensure_env "$tmp"
[[ "$(cksum "$tmp/.env")" == "$kept" ]] || fail "existing .env was changed"
rm -rf "$tmp"

echo "start_test: missing example"
tmp="$(mktemp -d)"
expect_exit 2 bash -c 'source "$1"; ensure_env "$2"' _ "$ROOT/scripts/runtime.sh" "$tmp"
rm -rf "$tmp"

echo "start_test: missing prerequisites"
fake="$(mktemp -d)"
cat >"$fake/docker" <<'EOF'
#!/bin/sh
if [ "$1" = "compose" ]; then
  exit 1
fi
exit 0
EOF
chmod 700 "$fake/docker"
expect_exit 1 bash -c 'export PATH="$1"; source "$2"; require_docker' _ "$fake" "$ROOT/scripts/runtime.sh"

cat >"$fake/docker" <<'EOF'
#!/bin/sh
if [ "$1" = "info" ]; then
  exit 1
fi
exit 0
EOF
expect_exit 1 bash -c 'export PATH="$1"; source "$2"; require_docker' _ "$fake" "$ROOT/scripts/runtime.sh"
rm -rf "$fake"
empty="$(mktemp -d)"
expect_exit 1 bash -c 'export PATH="$1"; source "$2"; require_docker' _ "$empty" "$ROOT/scripts/runtime.sh"
rm -rf "$empty"

echo "start_test: health deadline"
require_docker
closed=19991
while port_is_open "$closed"; do
  closed=$((closed + 1))
done
expect_exit 4 env ROOT="$ROOT" COMPOSE_PROJECT_NAME="personal-dashboard-noready" DASHBOARD_START_TIMEOUT=3 \
  bash -c 'source "$1"; wait_for_ready "$2" "$3"' _ "$ROOT/scripts/runtime.sh" "$ROOT" "$closed"

echo "start_test: isolated startup"
port=18095
while port_is_open "$port"; do
  port=$((port + 1))
  if (( port > 18150 )); then
    fail "no free port for the isolated stack"
  fi
done

env_before=""
if [[ -f "$ROOT/.env" ]]; then
  env_before="$(cksum "$ROOT/.env")"
fi
volumes_before="$(docker volume ls -q | sort)"

cleanup() {
  docker compose --project-directory "$ROOT" --project-name "$PROJECT" down -v >/dev/null 2>&1 || true
}
trap cleanup EXIT

run_start() {
  (
    cd /tmp
    env COMPOSE_PROJECT_NAME="$PROJECT" DASHBOARD_PORT="$port" "$ROOT/start.sh"
  )
}

echo "start_test: first start from /tmp on port ${port}"
output="$(run_start)"
printf '%s\n' "$output"
printf '%s\n' "$output" | grep -q "Eventually™ is ready: http://127.0.0.1:${port}/" || fail "success URL was not printed"
printf '%s\n' "$output" | grep -q 'postgres://' && fail "startup output included a database URL"
if [[ -n "$env_before" ]]; then
  [[ "$(cksum "$ROOT/.env")" == "$env_before" ]] || fail "repository .env changed"
fi

echo "start_test: occupied port"
expect_exit 5 env ROOT="$ROOT" COMPOSE_PROJECT_NAME="personal-dashboard-portcheck" \
  bash -c 'source "$1"; assert_port_available "$2" "$3"' _ "$ROOT/scripts/runtime.sh" "$ROOT" "$port"
port_is_open "$port" || fail "port check stopped the running stack"

echo "start_test: repeated start"
output="$(run_start)"
printf '%s\n' "$output" | grep -q "Eventually™ is ready: http://127.0.0.1:${port}/" || fail "repeated start did not report ready"

echo "start_test: synthetic row"
docker compose --project-directory "$ROOT" --project-name "$PROJECT" exec -T postgres \
  psql -U dashboard -d dashboard -v ON_ERROR_STOP=1 <<'SQL'
INSERT INTO widgets (id, type, title, data, created_at, updated_at)
VALUES (
  '11111111-1111-4111-8111-111111111111',
  'burndown',
  'script-test-synthetic',
  '{"unit":"item","scale":0,"start_amount":"10","start_date":"2026-01-01","target_amount":"0","schedules":[],"actuals":[],"observations":[]}',
  '2026-01-01T00:00:00Z',
  '2026-01-01T00:00:00Z'
);
SQL

echo "start_test: stop and start keep the row"
(
  cd /tmp
  env COMPOSE_PROJECT_NAME="$PROJECT" DASHBOARD_PORT="$port" "$ROOT/stop.sh"
)
docker volume inspect "${PROJECT}_postgres_data" >/dev/null || fail "stop removed the test volume"
output="$(run_start)"
printf '%s\n' "$output" | grep -q "Eventually™ is ready: http://127.0.0.1:${port}/" || fail "restart was not ready"
count="$(docker compose --project-directory "$ROOT" --project-name "$PROJECT" exec -T postgres \
  psql -U dashboard -d dashboard -tA -c "SELECT count(*) FROM widgets WHERE title = 'script-test-synthetic';")"
[[ "$count" == "1" ]] || fail "synthetic row count is ${count}"

if command -v curl >/dev/null 2>&1; then
  page="$(curl -fsS "http://127.0.0.1:${port}/")"
elif command -v python3 >/dev/null 2>&1; then
  page="$(python3 -c 'import sys, urllib.request; print(urllib.request.urlopen(sys.argv[1], timeout=5).read().decode())' "http://127.0.0.1:${port}/")"
else
  fail "homepage check needs curl or python3"
fi
if ! printf '%s\n' "$page" | grep -q "script-test-synthetic"; then
  if printf '%s\n' "$page" | grep -q "Something went wrong"; then
    fail "homepage returned an error after restart"
  fi
  fail "homepage did not show the synthetic title"
fi

echo "start_test: migration failure"
docker compose --project-directory "$ROOT" --project-name "$PROJECT" exec -T postgres \
  psql -U dashboard -d dashboard -v ON_ERROR_STOP=1 \
  -c "UPDATE schema_migrations SET checksum = 'wrong' WHERE version = 1;"
docker compose --project-directory "$ROOT" --project-name "$PROJECT" stop app >/dev/null
set +e
migration_out="$(
  cd /tmp
  env COMPOSE_PROJECT_NAME="$PROJECT" DASHBOARD_PORT="$port" "$ROOT/start.sh" 2>&1
)"
migration_code=$?
set -e
if [[ "$migration_code" -ne 3 ]]; then
  echo "$migration_out" | grep -v '://' >&2 || true
  fail "expected migration exit 3, got ${migration_code}"
fi
printf '%s\n' "$migration_out" | grep -q "Migrations failed" || fail "migration failure was not reported"
printf '%s\n' "$migration_out" | grep -q 'postgres://' && fail "migration output included a database URL"
docker volume inspect "${PROJECT}_postgres_data" >/dev/null || fail "migration failure removed the volume"

echo "start_test: isolated volume cleanup"
docker compose --project-directory "$ROOT" --project-name "$PROJECT" down -v >/dev/null
if docker volume inspect "${PROJECT}_postgres_data" >/dev/null 2>&1; then
  fail "test volume remained after the test cleanup"
fi
trap - EXIT

volumes_after="$(docker volume ls -q | sort)"
while IFS= read -r name; do
  [[ -z "$name" ]] && continue
  printf '%s\n' "$volumes_after" | grep -qx "$name" || fail "unrelated volume disappeared: ${name}"
done <<<"$volumes_before"

if [[ -n "$env_before" ]]; then
  [[ "$(cksum "$ROOT/.env")" == "$env_before" ]] || fail "repository .env changed"
fi

echo "start_test: ok"
