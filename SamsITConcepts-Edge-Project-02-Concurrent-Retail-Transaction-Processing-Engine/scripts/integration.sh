#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
if [ -z "${TEST_DATABASE_URL:-}" ]; then
 ./scripts/preflight.sh
 docker compose up -d --wait db
 testdb="retail_test_$(date +%s)_$$"
 docker compose exec -T db createdb -U engine "$testdb"
 trap 'docker compose exec -T db dropdb -U engine "$testdb" || echo "Remove disposable test DB manually: $testdb"' EXIT
 docker compose exec -T db psql -U engine -d "$testdb" -v ON_ERROR_STOP=1 < database/migrations/001_engine.sql
 docker compose exec -T db psql -U engine -d "$testdb" -v ON_ERROR_STOP=1 < database/seed-data/002_seed.sql
 pw=$(sed -n 's/^POSTGRES_PASSWORD=//p' .env)
 port=$(sed -n 's/^DB_PORT=//p' .env)
 export TEST_DATABASE_URL="postgresql://engine:$pw@127.0.0.1:${port:-54330}/$testdb?sslmode=disable"
fi
(cd backend && go test -race -count=1 -v ./internal/engine -run TestPostgresIntegration)
