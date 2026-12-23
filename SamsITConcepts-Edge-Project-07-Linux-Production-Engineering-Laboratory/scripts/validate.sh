#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; source .env; set +a
export BASE_URL=http://127.0.0.1:3006
python3 scripts/smoke.py
curl -fsS "$BASE_URL/" | grep -q 'id="root"'
echo "PASS: frontend HTTP and proxied API"
