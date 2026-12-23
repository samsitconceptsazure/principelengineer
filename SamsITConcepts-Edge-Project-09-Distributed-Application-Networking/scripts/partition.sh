#!/usr/bin/env bash
# Disconnect only the disposable catalog-a service network; recreate to restore aliases.
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; source .env; set +a
cid=$(docker compose ps -q catalog-a)
[[ -n "$cid" ]] || { echo 'catalog-a not running';exit 1; }
network=$(docker inspect "$cid" --format '{{range $name, $v := .NetworkSettings.Networks}}{{println $name}}{{end}}' | grep '_services$')
[[ "$network" == "${COMPOSE_PROJECT_NAME}_services" ]] || { echo 'Unexpected network; abort';exit 1; }
restore(){ docker compose up -d --no-deps --force-recreate --wait --wait-timeout 90 catalog-a || true; }
trap restore EXIT
docker network disconnect "$network" "$cid"
PYTHONPATH=scripts python3 - <<'PY'
from smoke import probes,catalog
import time
for _ in range(20):
 p=probes()
 if p[0]['stage']!='ready' and p[1]['stage']=='ready':break
 time.sleep(.5)
else:raise AssertionError(p)
for _ in range(4):assert catalog()['served_by']=='catalog-b'
print('PASS: network disconnect isolates A from gateway, B retains real catalog; failure stage:',p[0]['stage'])
PY
docker compose up -d --no-deps --force-recreate --wait --wait-timeout 90 catalog-a
trap - EXIT
PYTHONPATH=scripts python3 - <<'PY'
from smoke import probes
import time
for _ in range(30):
 if all(p['stage']=='ready' for p in probes()):break
 time.sleep(.5)
else:raise AssertionError('restored catalog did not recover')
PY
python3 scripts/smoke.py
echo 'PASS: restored network via catalog recreation'
