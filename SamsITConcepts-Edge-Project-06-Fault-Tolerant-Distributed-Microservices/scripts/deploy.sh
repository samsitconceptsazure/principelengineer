#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
if [[ ! -f .env ]]; then cp .env.example .env; fi
docker compose config --quiet
docker compose up -d --build --wait --wait-timeout 180
docker compose ps
echo "Web: http://localhost:3005 | API: http://localhost:8088"
