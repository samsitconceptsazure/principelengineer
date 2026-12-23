#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a;source .env;set +a
export BASE_URL="http://127.0.0.1:${API_PORT:-8084}"
tmp=$(mktemp -d);trap 'rm -rf "$tmp"' EXIT
PYTHONPATH=scripts python3 - "$tmp" <<'PY'
from smoke import order,wait,req,stock,until
import json,sys,pathlib
p=pathlib.Path(sys.argv[1]);x,o=order("QA-LOAD",2,"duplicate")
wait(x["order_key"],["completed"])
until(lambda:any(e["order_key"]==x["order_key"] and e["event_type"]=="retail.order.created" and e["published_at"] for e in req("/api/v1/events")))
e=next(e for e in req("/api/v1/events") if e["order_key"]==x["order_key"] and e["event_type"]=="retail.order.created")
(p/"event.json").write_text(json.dumps(e["payload"]));(p/"before.txt").write_text(str(stock("QA-LOAD")))
PY
# Absolute temp file for the host Go client.
bash scripts/eventctl.sh -mode duplicate -file "$tmp/event.json"
# Wait for the actual duplicate consumer ACK outcome, not merely a fixed delay.
python3 - "$tmp/event.json" <<'WAITPY'
import json,sys,subprocess,time
event_id=json.load(open(sys.argv[1]))["event_id"]
deadline=time.monotonic()+30
while time.monotonic()<deadline:
    out=subprocess.check_output(["docker","compose","logs","--no-color","worker"],text=True)
    if any(event_id in line and '"outcome":"duplicate"' in line and '"acknowledged":true' in line for line in out.splitlines()):
        print("PASS: worker logged acknowledged duplicate for event",event_id);break
    time.sleep(.5)
else:raise AssertionError("duplicate consumption not confirmed")
WAITPY
PYTHONPATH=scripts python3 - "$tmp" <<'PY'
from smoke import stock
import pathlib,sys
assert stock("QA-LOAD")==int((pathlib.Path(sys.argv[1])/"before.txt").read_text())
print("PASS: forced duplicate message; stock unchanged (run without other QA-LOAD traffic)")
PY
docker compose logs --tail 12 worker
