#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; source .env; set +a
export BASE_URL=http://127.0.0.1:8088
restore() {
 docker compose start inventory catalog || true
 docker compose up -d --no-deps --force-recreate --wait gateway || true
 docker compose restart web || true
}
trap restore EXIT
docker compose start inventory catalog pricing
BREAKER_OPEN_MS=2500 CACHE_MAX_AGE_MS=4500 docker compose up -d --no-deps --force-recreate --wait gateway
python3 scripts/outage.py
