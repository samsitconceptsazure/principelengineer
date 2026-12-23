#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; source .env; set +a
restore(){ docker compose start db api web || true; }
trap restore EXIT
docker compose stop db
PYTHONPATH=scripts python3 - <<'PY'
from smoke import req
assert req('/healthz',auth=False)[1]['status']=='UP'
req('/readyz',expected=503,auth=False);req('/api/v1/catalog',expected=503)
print('PASS: actual database outage; API lives, readiness/catalog 503')
PY
docker compose start db
PYTHONPATH=scripts python3 - <<'PY'
from smoke import recover,catalog
recover();assert len(catalog())==15
print('PASS: PostgreSQL recovered without API recreation')
PY
docker compose stop api
code=$(curl -sS -o /dev/null -w '%{http_code}' http://127.0.0.1:3007/healthz)
case "$code" in 502|503|504) echo "PASS: API stopped through proxy: HTTP $code" ;; *) echo "Unexpected status $code"; exit 1 ;; esac
docker compose logs --tail=20 api
docker compose start api
PYTHONPATH=scripts python3 - <<'PY'
from smoke import recover,catalog
recover();assert len(catalog())==15
print('PASS: API restarted; proxy recovered and catalog restored')
PY
