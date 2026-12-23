#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
if [ -z "${BASE_URL:-}" ]; then
  port=$(sed -n 's/^WEB_PORT=//p' .env 2>/dev/null || true)
  export BASE_URL="http://127.0.0.1:${port:-3000}"
fi
python3 scripts/smoke.py
