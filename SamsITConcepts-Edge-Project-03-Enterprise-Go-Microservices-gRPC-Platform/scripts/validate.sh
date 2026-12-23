#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; source .env;set +a
export BASE_URL="http://127.0.0.1:${API_PORT:-8083}"
python3 scripts/smoke.py
curl -fsS "http://127.0.0.1:${WEB_PORT:-3002}/" >/dev/null
echo 'PASS: frontend HTML served by nginx'
