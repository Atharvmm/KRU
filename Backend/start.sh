#!/usr/bin/env sh
# Production entrypoint for Railway / any PaaS.
# Maps platform-injected env vars onto the names this app already reads,
# then execs the API so SIGTERM reaches the process for graceful shutdown.
set -eu

cd "$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"

# Railway, Render, Fly, and Heroku assign a dynamic listen port via PORT.
if [ -n "${PORT:-}" ] && [ -z "${APP_PORT:-}" ]; then
  export APP_PORT="$PORT"
fi
export APP_PORT="${APP_PORT:-8080}"
export APP_ENV="${APP_ENV:-production}"

# Railway MySQL plugin (MYSQLHOST / MYSQLUSER / …). Explicit DB_* always wins.
export DB_HOST="${DB_HOST:-${MYSQLHOST:-127.0.0.1}}"
export DB_PORT="${DB_PORT:-${MYSQLPORT:-3306}}"
export DB_USER="${DB_USER:-${MYSQLUSER:-root}}"
export DB_PASSWORD="${DB_PASSWORD:-${MYSQLPASSWORD:-}}"
export DB_NAME="${DB_NAME:-${MYSQLDATABASE:-kru}}"

# Railway Redis plugin (REDISHOST / REDISPORT / REDISPASSWORD).
if [ -z "${REDIS_ADDR:-}" ] && [ -n "${REDISHOST:-}" ]; then
  export REDIS_ADDR="${REDISHOST}:${REDISPORT:-6379}"
fi
if [ -z "${REDIS_PASSWORD:-}" ] && [ -n "${REDISPASSWORD:-}" ]; then
  export REDIS_PASSWORD="$REDISPASSWORD"
fi

mkdir -p "${UPLOAD_DIR:-./uploads}"

if [ "${RUN_MIGRATIONS:-true}" = "true" ]; then
  if [ -x ./bin/kru-migrate ]; then
    ./bin/kru-migrate up
  elif command -v go >/dev/null 2>&1; then
    go run ./cmd/migrate up
  else
    echo "start.sh: migrator not found; set RUN_MIGRATIONS=false to skip" >&2
    exit 1
  fi
fi

if [ -x ./bin/kru-api ]; then
  exec ./bin/kru-api
fi
if command -v go >/dev/null 2>&1; then
  exec go run ./cmd/api
fi

echo "start.sh: kru-api binary not found and go is not on PATH" >&2
exit 1
