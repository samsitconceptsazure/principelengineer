#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; source .env; set +a
testdb="p07_test_$(date +%s)_$$"
cleanup(){ docker compose exec -T db dropdb --if-exists -U retail "$testdb" || true; }
trap cleanup EXIT
docker compose exec -T db createdb -U retail "$testdb"
docker compose exec -T db psql -U retail -d "$testdb" -v ON_ERROR_STOP=1 <database/01-schema.sql
export TEST_DATABASE_URL="postgres://retail:$POSTGRES_PASSWORD@127.0.0.1:54335/$testdb?sslmode=disable"
(cd backend; go test -race -count=1 -v ./...)
