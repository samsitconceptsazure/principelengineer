#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; source .env; set +a
export EXPECTED_VERSION="$API_VERSION" EXPECT_CONTAINER=true BASE_URL=http://127.0.0.1:3007
python3 scripts/smoke.py
curl -fsS "$BASE_URL/" | grep -q 'id="root"'
echo 'PASS: same-origin UI and API'
