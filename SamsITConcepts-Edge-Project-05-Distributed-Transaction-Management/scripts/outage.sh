#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a;source .env;set +a
export BASE_URL="http://127.0.0.1:${API_PORT:-8085}"
tmp=$(mktemp -d)
cleanup(){ docker compose start payment >/dev/null 2>&1||true;rm -rf "$tmp"; }
trap cleanup EXIT
docker compose stop payment
PYTHONPATH=scripts python3 - "$tmp" <<'PY'
from smoke import submit,wait,details
import json,pathlib,sys,time
x,o=submit(prefix="outage")
wait(x["order_key"],["charge_pending"],timeout=40)
end=time.monotonic()+15
while time.monotonic()<end:
 d=details(x["order_key"])
 if d["order"]["last_error"]:break
 time.sleep(.25)
assert d["order"]["state"]=="charge_pending" and d["reservation"]["status"]=="reserved" and d["payment_status"]=="unavailable" and d["order"]["last_error"],d
(pathlib.Path(sys.argv[1])/"intent.json").write_text(json.dumps(x))
print("PASS: payment unavailable, reserved stock, retry recorded")
PY
docker compose start payment
PYTHONPATH=scripts python3 - "$tmp" <<'PY'
from smoke import wait,details
import json,pathlib,sys
x=json.loads((pathlib.Path(sys.argv[1])/"intent.json").read_text());wait(x["order_key"],["completed"],timeout=45)
d=details(x["order_key"]);assert d["payment"]["status"]=="charged" and d["reservation"]["status"]=="confirmed"
print("PASS: payment recovered; durable saga completed")
PY
