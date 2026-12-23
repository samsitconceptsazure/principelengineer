#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; source .env;set +a
tmp=$(mktemp -d);trap 'rm -rf "$tmp"' EXIT
cd backend
go run ./cmd/rpc-client -target "127.0.0.1:${PRODUCT_PORT:-50051}" -sku QA-RACE >"$tmp/new.json"
go run ./cmd/legacy-client -target "127.0.0.1:${PRODUCT_PORT:-50051}" -sku QA-RACE >"$tmp/old.json"
python3 - "$tmp" <<'PY'
import pathlib,json,sys
p=pathlib.Path(sys.argv[1]);a=json.loads((p/'old.json').read_text());b=json.loads((p/'new.json').read_text())
assert set(a)=={'sku','name','price_minor','active'}
assert all(b[k]==v for k,v in a.items()) and b['category']=='Lab'
print('PASS: original four fields read by old client against new live server; v1 additive fields present')
PY
