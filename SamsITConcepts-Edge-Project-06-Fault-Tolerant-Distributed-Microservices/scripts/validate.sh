#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; source .env; set +a
export BASE_URL=http://127.0.0.1:3005
python3 scripts/smoke.py
curl -fsS "$BASE_URL/" | grep -q 'id="root"'
curl -fsS -H "Authorization: Bearer $API_TOKEN" "$BASE_URL/metrics" > /tmp/samsit-p06-metrics.txt
grep 'edge_dependency_.*inventory' /tmp/samsit-p06-metrics.txt | head -5
echo "PASS: frontend HTTP, same-origin API and metrics"
