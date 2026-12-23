#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a;source .env;set +a
[[ "${LAB_PERMANENT_SKU:-}" == QA-DLQ ]] || { echo 'Requires default QA-DLQ permanent lab fault in .env';exit 1; }
export BASE_URL="http://127.0.0.1:${API_PORT:-8084}"
tmp=$(mktemp -d);changed=0
cleanup(){ if [[ "$changed" == 1 ]];then docker compose up -d --no-deps --force-recreate worker >/dev/null 2>&1||true;fi;rm -rf "$tmp"; }
trap cleanup EXIT
PYTHONPATH=scripts python3 - "$tmp" <<'PY'
from smoke import order,wait,stock,req
import pathlib,json,sys
before=stock("QA-DLQ");x,o=order("QA-DLQ",1,"replay")
v=wait(x["order_key"],["failed"],timeout=40);assert stock("QA-DLQ")==before
assert any(d["order_key"]==x["order_key"] and d["event_id"]==v["current_event_id"] for d in req("/api/v1/dead-letters"))
(pathlib.Path(sys.argv[1])/"failed.json").write_text(json.dumps({"order":v,"stock":before}))
print("PASS: failed generation 1 and durable DLQ, unchanged stock")
PY
changed=1
# Temporary environment override; .env unchanged. "-" (not ":-") in compose preserves empty SKU.
LAB_PERMANENT_SKU= docker compose up -d --no-deps --force-recreate worker
PYTHONPATH=scripts python3 - "$tmp" <<'PY'
from smoke import req,wait,stock
import pathlib,json,sys
b=json.loads((pathlib.Path(sys.argv[1])/"failed.json").read_text());old=b["order"];key=old["order_key"]
new=req("/api/v1/orders/"+key+"/replay",{},expected=202)
assert new["generation"]==old["generation"]+1 and new["current_event_id"]!=old["current_event_id"]
v=wait(key,["completed"],timeout=45);assert v["generation"]==2 and stock("QA-DLQ")==b["stock"]-1
assert any(d["event_id"]==old["current_event_id"] for d in req("/api/v1/dead-letters"))
req("/api/v1/orders/"+key+"/replay",{},expected=409)
print("PASS: corrected replay produced generation 2, exact stock delta, retained DLQ history; completed replay refused")
PY
# Restore original default fault settings, so subsequent labs remain reproducible.
docker compose up -d --no-deps --force-recreate worker
changed=0
