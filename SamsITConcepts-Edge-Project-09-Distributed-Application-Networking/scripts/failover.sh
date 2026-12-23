#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; source .env; set +a
restore(){ docker compose start db catalog-a catalog-b gateway web || true; }
trap restore EXIT
python3 scripts/smoke.py
docker compose stop catalog-a
PYTHONPATH=scripts python3 - <<'PY'
from smoke import catalog,probes,req
s=[catalog() for _ in range(4)]
assert all(x['served_by']=='catalog-b' and len(x['items'])==15 for x in s)
assert any(len(x['attempts'])==2 and x['attempts'][0]['target']=='catalog-a' for x in s)
p=probes();assert p[0]['stage']!='ready' and p[1]['stage']=='ready',p
assert req('/readyz',auth=False)['status']=='UP'
print('PASS: stopped A; B serves all reads; actual failover attempt recorded')
PY
docker compose stop catalog-b
PYTHONPATH=scripts python3 - <<'PY'
from smoke import catalog,req
assert req('/healthz',auth=False)['status']=='UP'
req('/readyz',503,False);s=catalog(503);assert not s['items'] and len(s['attempts'])==2
print('PASS: both replicas stopped; bounded 503 with two attempts, liveness UP')
PY
docker compose start catalog-a catalog-b
PYTHONPATH=scripts python3 - <<'PY'
from smoke import probes,recover
import time
recover()
for _ in range(30):
 if all(p['stage']=='ready' for p in probes()):break
 time.sleep(.5)
else:raise AssertionError('both replicas not ready')
PY
python3 scripts/smoke.py
docker compose stop db
PYTHONPATH=scripts python3 - <<'PY'
from smoke import catalog,req,probes
assert req('/healthz',auth=False)['status']=='UP'
req('/readyz',503,False);assert len(catalog(503)['attempts'])==2
p=probes();assert all(x['stage']=='http' and x['http_status']==503 for x in p),p
print('PASS: database stopped; DNS/TCP/TLS succeed, HTTP readiness 503')
PY
docker compose start db
PYTHONPATH=scripts python3 - <<'PY'
from smoke import recover,probes
import time
recover()
for _ in range(30):
 if all(x['stage']=='ready' for x in probes()):break
 time.sleep(.5)
else:raise AssertionError('both replicas not ready')
PY
python3 scripts/smoke.py
echo 'PASS: database recovery and both replicas resumed'
