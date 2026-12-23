#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; source .env; set +a
suffix="test_$(date +%s)_$$"
cleanup() {
 for d in catalog inventory pricing; do
  docker compose exec -T db dropdb --if-exists -U retail "${d}_$suffix" || true
 done
}
trap cleanup EXIT
for d in catalog inventory pricing; do
 docker compose exec -T db createdb -U retail "${d}_$suffix"
 docker compose exec -T db psql -U retail -d "${d}_$suffix" -v ON_ERROR_STOP=1 < "database/$d.sql"
done
export TEST_CATALOG_URL="postgres://retail:$POSTGRES_PASSWORD@127.0.0.1:54334/catalog_$suffix?sslmode=disable"
export TEST_INVENTORY_URL="postgres://retail:$POSTGRES_PASSWORD@127.0.0.1:54334/inventory_$suffix?sslmode=disable"
export TEST_PRICING_URL="postgres://retail:$POSTGRES_PASSWORD@127.0.0.1:54334/pricing_$suffix?sslmode=disable"
 (cd backend; go test -race -count=1 -v ./...)
