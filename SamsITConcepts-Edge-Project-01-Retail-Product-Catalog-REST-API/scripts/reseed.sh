#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
docker compose exec -T db psql -v ON_ERROR_STOP=1 -U catalog -d catalog < database/migrations/001_products.sql
docker compose exec -T db psql -v ON_ERROR_STOP=1 -U catalog -d catalog < database/seed-data/002_seed.sql
echo 'Schema ensured; missing seed SKUs restored. Existing products not overwritten.'
