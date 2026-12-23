#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a;source .env;set +a
export BASE_URL="http://127.0.0.1:${API_PORT:-8085}"
tmp=$(mktemp -d)
cleanup(){ LAB_PAUSE_AFTER_CHARGE=false docker compose up -d --no-deps --force-recreate --scale worker=1 worker >/dev/null 2>&1||true;rm -rf "$tmp"; }
trap cleanup EXIT
# This sandbox fault affects crash-* keys only. Recreate a single pausing worker.
LAB_PAUSE_AFTER_CHARGE=true docker compose up -d --no-deps --force-recreate --scale worker=1 worker
PYTHONPATH=scripts python3 - "$tmp" <<'PY'
from smoke import submit,details
import json,pathlib,sys,time
x,o=submit(prefix="crash");end=time.monotonic()+20
while time.monotonic()<end:
 d=details(x["order_key"])
 if d["order"]["state"]=="charge_pending" and d["payment"] and d["payment"]["status"]=="charged":break
 time.sleep(.25)
else:raise AssertionError(d)
assert d["reservation"]["status"]=="reserved";(pathlib.Path(sys.argv[1])/"intent.json").write_text(json.dumps(x))
print("PASS: charge committed before saga checkpoint")
PY
docker compose logs --tail 30 worker | grep lab_pause_after_charge
docker compose kill -s SIGKILL worker
LAB_PAUSE_AFTER_CHARGE=false docker compose up -d --no-deps --force-recreate --scale worker=1 worker
PYTHONPATH=scripts python3 - "$tmp" <<'PY'
from smoke import wait,details
import json,pathlib,sys
x=json.loads((pathlib.Path(sys.argv[1])/"intent.json").read_text());wait(x["order_key"],["completed"],timeout=45)
d=details(x["order_key"]);assert d["payment"]["status"]=="charged" and d["reservation"]["status"]=="confirmed"
assert sum(h["action"]=="claimed" and h["from_state"]=="charge_pending" for h in d["history"])>=2
print("PASS: crash recovery completed after expired lease")
PY
key=$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["order_key"])' "$tmp/intent.json")
count=$(docker compose exec -T db psql -U retail -d payments -At -c "SELECT count(*) FROM ledger WHERE order_key='$key' AND operation='charge';")
[[ "$count" == 1 ]]
echo 'PASS: exactly one synthetic charge ledger entry'
