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

# Railway MySQL plugin. Do not export MYSQL_URL as DB_HOST — the Go driver
# needs a DSN, which config.Load now builds from MYSQL_URL / MYSQLHOST / DB_*.
export DB_HOST="${DB_HOST:-${MYSQLHOST:-${MYSQL_HOST:-}}}"
export DB_PORT="${DB_PORT:-${MYSQLPORT:-${MYSQL_PORT:-}}}"
export DB_USER="${DB_USER:-${MYSQLUSER:-${MYSQL_USER:-}}}"
export DB_PASSWORD="${DB_PASSWORD:-${MYSQLPASSWORD:-${MYSQL_PASSWORD:-}}}"
export DB_NAME="${DB_NAME:-${MYSQLDATABASE:-${MYSQL_DATABASE:-}}}"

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
