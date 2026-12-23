#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a;source .env;set +a
export BASE_URL="http://127.0.0.1:${API_PORT:-8084}"
python3 scripts/smoke.py "$@"
curl -fsS "http://127.0.0.1:${WEB_PORT:-3003}/" >/dev/null
docker compose exec -T publisher eventctl -url nats://nats:4222 -mode info
echo "PASS: frontend HTML and JetStream consumer info"
