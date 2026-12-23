#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a;source .env;set +a
export BASE_URL="http://127.0.0.1:${API_PORT:-8084}"
tmp=$(mktemp -d)
cleanup(){ docker compose start nats worker >/dev/null 2>&1||true;rm -rf "$tmp"; }
trap cleanup EXIT
docker compose stop nats
PYTHONPATH=scripts python3 - "$tmp" <<'PY'
from smoke import order,req
import json,sys,pathlib,time
x,o=order("QA-LOAD",1,"broker-outage");time.sleep(2)
assert req("/api/v1/orders/"+x["order_key"])["status"]=="queued"
assert req("/api/v1/overview")["outbox_pending"]>0
(pathlib.Path(sys.argv[1])/"intent.json").write_text(json.dumps(x))
print("PASS: broker unavailable; durable queued order and pending outbox")
PY
docker compose start nats
PYTHONPATH=scripts python3 - "$tmp" <<'PY'
from smoke import wait,req,until
import json,sys,pathlib
x=json.loads((pathlib.Path(sys.argv[1])/"intent.json").read_text())
assert wait(x["order_key"],["completed"],timeout=45)["status"]=="completed"
until(lambda:req("/api/v1/overview")["outbox_pending"]==0,timeout=45)
print("PASS: broker restarted; outbox drained and accepted order completed")
PY
docker compose stop worker
PYTHONPATH=scripts python3 - "$tmp" <<'PY'
from smoke import order,req,until
import json,sys,pathlib
x,o=order("QA-LOAD",1,"worker-outage")
until(lambda:any(e["order_key"]==x["order_key"] and e["event_type"]=="retail.order.created" and e["published_at"] for e in req("/api/v1/events")))
assert req("/api/v1/orders/"+x["order_key"])["status"]=="queued"
(pathlib.Path(sys.argv[1])/"intent.json").write_text(json.dumps(x))
print("PASS: worker stopped; published event remains queued")
PY
docker compose start worker
PYTHONPATH=scripts python3 - "$tmp" <<'PY'
from smoke import wait
import json,sys,pathlib
x=json.loads((pathlib.Path(sys.argv[1])/"intent.json").read_text())
assert wait(x["order_key"],["completed"],timeout=45)["status"]=="completed"
print("PASS: restarted durable worker drained its backlog")
PY
