#!/usr/bin/env bash
# One-command end-to-end run for 01cloud-api:
#   compose down -v -> up --wait -> go build -> boot binary -> /healthz -> go test -tags e2e
#   -> dump logs -> compose down -v (always, via trap; skipped with E2E_KEEP=1).
# Exit code is the `go test` status (or non-zero if the harness itself fails).
#
# Env:
#   E2E_KEEP=1             keep the compose stack (and print how to tear it down)
#   E2E_PG_PORT            host port for Postgres          (default 15432)
#   E2E_REDIS_PORT         host port for Redis             (default 16379)
#   E2E_AMQP_PORT          host port for RabbitMQ AMQP     (default 15672)
#   E2E_RABBIT_MGMT_PORT   host port for RabbitMQ mgmt UI  (default 25672)
#   E2E_TEST_ARGS          extra args for `go test` (e.g. "-run TestAuth")
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
ARTIFACTS="${SCRIPT_DIR}/.artifacts"
RUN_DIR="${ARTIFACTS}/run"
API_PORT=8081 # hard-coded in api/server.go (data-model.md "Known limitation")
PROJECT=cloud01e2e
COMPOSE=(docker compose -p "${PROJECT}" -f "${SCRIPT_DIR}/docker-compose.yml")

export E2E_PG_PORT="${E2E_PG_PORT:-15432}"
export E2E_REDIS_PORT="${E2E_REDIS_PORT:-16379}"
export E2E_AMQP_PORT="${E2E_AMQP_PORT:-15672}"
export E2E_RABBIT_MGMT_PORT="${E2E_RABBIT_MGMT_PORT:-25672}"

log() { printf '[e2e %s] %s\n' "$(date +%H:%M:%S)" "$*" >&2; }
die() { log "ERROR: $*"; exit 1; }

port_busy() { (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null; }

APP_PID=""
STACK_STARTED=0
START_TS=$(date +%s)

cleanup() {
  local status=$?
  set +e
  if [[ -n "${APP_PID}" ]] && kill -0 "${APP_PID}" 2>/dev/null; then
    kill "${APP_PID}" 2>/dev/null
    for _ in $(seq 1 20); do kill -0 "${APP_PID}" 2>/dev/null || break; sleep 0.25; done
    kill -9 "${APP_PID}" 2>/dev/null
  fi
  if [[ "${STACK_STARTED}" == 1 ]]; then
    "${COMPOSE[@]}" logs --no-color --timestamps >"${ARTIFACTS}/compose.log" 2>&1
    if [[ "${E2E_KEEP:-0}" == 1 ]]; then
      log "E2E_KEEP=1: stack left running. Tear down with: ${COMPOSE[*]} down -v"
    else
      "${COMPOSE[@]}" down -v --remove-orphans >/dev/null 2>&1
    fi
  fi
  log "finished in $(( $(date +%s) - START_TS ))s with exit code ${status} (artifacts: ${ARTIFACTS})"
  exit "${status}"
}
trap cleanup EXIT
trap 'exit 130' INT TERM

command -v docker >/dev/null || die "docker not found"
docker compose version >/dev/null 2>&1 || die "docker compose v2 not available"
command -v go >/dev/null || die "go not found"
command -v curl >/dev/null || die "curl not found"

# The API listen address is hard-coded, so fail fast instead of testing some other process.
if port_busy "${API_PORT}"; then
  die "port ${API_PORT} is already in use; stop whatever listens there (the API port is hard-coded)"
fi

rm -rf "${ARTIFACTS}"
mkdir -p "${RUN_DIR}"

# App + test configuration. API_SECRET is random per run and never written to disk.
set -a
# shellcheck source=/dev/null
source "${SCRIPT_DIR}/.env.e2e"
API_SECRET="$( (command -v openssl >/dev/null && openssl rand -hex 32) || od -An -N32 -tx1 /dev/urandom | tr -d ' \n')"
E2E_API_LOG="${ARTIFACTS}/api.log"
set +a

log "resetting compose stack ${PROJECT}"
"${COMPOSE[@]}" down -v --remove-orphans >/dev/null 2>&1 || true
STACK_STARTED=1
log "starting postgres, redis, rabbitmq (waiting for healthchecks)"
"${COMPOSE[@]}" up -d --wait --wait-timeout 180 || die "compose stack did not become healthy"

log "building API binary"
(cd "${REPO_ROOT}" && go build -o "${ARTIFACTS}/api" .) || die "go build failed"

# main.go fatals without a .env in the CWD; use an empty one in an isolated run dir so a
# developer's own .env at the repo root can never leak into the e2e config.
: >"${RUN_DIR}/.env"
ln -s "${REPO_ROOT}/docs" "${RUN_DIR}/docs" # served at /docs/ relative to the CWD

log "starting API on :${API_PORT} (log: ${E2E_API_LOG})"
(cd "${RUN_DIR}" && exec "${ARTIFACTS}/api") >"${E2E_API_LOG}" 2>&1 &
APP_PID=$!

deadline=$(( $(date +%s) + 60 ))
until curl -fsS "http://127.0.0.1:${API_PORT}/healthz" >/dev/null 2>&1; do
  kill -0 "${APP_PID}" 2>/dev/null || { tail -n 30 "${E2E_API_LOG}" >&2; die "API exited during startup"; }
  (( $(date +%s) < deadline )) || { tail -n 30 "${E2E_API_LOG}" >&2; die "API not healthy within 60s"; }
  sleep 0.5
done
log "API healthy after $(( $(date +%s) - START_TS ))s; running tests"

set +e
# shellcheck disable=SC2086
(cd "${REPO_ROOT}" && go test -tags e2e -count=1 -v ${E2E_TEST_ARGS:-} ./e2e/...) 2>&1 \
  | tee "${ARTIFACTS}/test.log"
test_status=$? # pipefail: this is go test's status
set -e
if [[ "${test_status}" == 0 ]]; then log "e2e PASSED"; else log "e2e FAILED (status ${test_status})"; fi
exit "${test_status}"
