#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; source .env; set +a
export BASE_URL=http://127.0.0.1:8088
[[ "$LAB_ENABLED" == true ]] || { echo "Lab disabled"; exit 1; }
python3 scripts/fault-labs.py
