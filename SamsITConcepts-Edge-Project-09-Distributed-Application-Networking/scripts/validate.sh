#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; source .env; set +a
python3 scripts/smoke.py
curl -fsS http://127.0.0.1:3008/ | grep -q 'id="root"'
BASE_URL=https://localhost:3449 TEST_CA="$PWD/certs/ca.crt" python3 scripts/smoke.py
echo 'PASS: UI and verified HTTPS API'
