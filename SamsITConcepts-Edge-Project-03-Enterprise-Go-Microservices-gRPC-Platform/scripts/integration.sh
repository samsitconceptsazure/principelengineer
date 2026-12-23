#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
ROOT=$PWD
set -a;source .env;set +a
# Unique isolated databases; never TRUNCATE application data.
suffix="test_$(date +%s)_$$"
cleanup(){ cd "$ROOT"; for db in catalog inventory orders;do docker compose exec -T db dropdb --if-exists -U retail "${db}_$suffix" >/dev/null 2>&1||true;done; }
trap cleanup EXIT
for db in catalog inventory orders;do
  docker compose exec -T db createdb -U retail "${db}_$suffix"
  docker compose exec -T db psql -U retail -d "${db}_$suffix" -v ON_ERROR_STOP=1 < "database/$db.sql"
done
export TEST_CATALOG_URL="postgres://retail:$POSTGRES_PASSWORD@127.0.0.1:${DB_PORT:-54331}/catalog_$suffix?sslmode=disable"
export TEST_INVENTORY_URL="postgres://retail:$POSTGRES_PASSWORD@127.0.0.1:${DB_PORT:-54331}/inventory_$suffix?sslmode=disable"
export TEST_ORDERS_URL="postgres://retail:$POSTGRES_PASSWORD@127.0.0.1:${DB_PORT:-54331}/orders_$suffix?sslmode=disable"
cd backend
go test -race -v -count=1 ./...
