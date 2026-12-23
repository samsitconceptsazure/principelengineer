#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
docker compose exec -T db psql -v ON_ERROR_STOP=1 -U engine -d retail < database/migrations/001_engine.sql
docker compose exec -T db psql -v ON_ERROR_STOP=1 -U engine -d retail < database/seed-data/002_seed.sql
echo 'Missing seed SKUs inserted. Existing stock, ledger and transactions are preserved.'
