#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
ROOT=$PWD
set -a;source .env;set +a
db="retail_test_$(date +%s)_$$"
cleanup(){ cd "$ROOT";docker compose exec -T db dropdb --if-exists -U retail "$db" >/dev/null 2>&1 || true; }
trap cleanup EXIT
docker compose exec -T db createdb -U retail "$db"
docker compose exec -T db psql -U retail -d "$db" -v ON_ERROR_STOP=1 <database/01-schema.sql
export TEST_DATABASE_URL="postgres://retail:$POSTGRES_PASSWORD@127.0.0.1:${DB_PORT:-54332}/$db?sslmode=disable"
cd backend
go test -race -count=1 -v ./...
