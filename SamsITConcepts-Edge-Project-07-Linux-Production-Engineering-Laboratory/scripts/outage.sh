#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; source .env; set +a
export BASE_URL=http://127.0.0.1:8087
restore(){ docker compose start db api || true; }
trap restore EXIT
python3 scripts/smoke.py
docker compose stop db
PYTHONPATH=scripts python3 - <<'PY'
from smoke import get
assert get('/healthz',auth=False)['status']=='UP'
get('/readyz',503,False);get('/api/v1/catalog',503)
print('PASS: real database container outage; process liveness stays UP, readiness/catalog 503')
PY
docker compose start db
PYTHONPATH=scripts python3 - <<'PY'
from smoke import recover,get
recover();assert len(get('/api/v1/catalog'))==12
print('PASS: real database restart and recovered catalog')
PY
docker compose stop api
docker compose logs --tail=20 api
docker compose start api
python3 scripts/smoke.py
echo 'PASS: API container restarted and live catalog recovered'
