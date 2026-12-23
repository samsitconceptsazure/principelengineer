#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
if [ -z "${TEST_DATABASE_URL:-}" ]; then
  ./scripts/preflight.sh
  docker compose up -d --wait db
  password=$(sed -n 's/^POSTGRES_PASSWORD=//p' .env)
  port=$(sed -n 's/^DB_PORT=//p' .env)
  export TEST_DATABASE_URL="postgresql://catalog:$password@127.0.0.1:${port:-54329}/catalog?sslmode=disable"
fi
cd backend
go test -race -count=1 -v ./internal/catalog -run TestPostgresIntegration
