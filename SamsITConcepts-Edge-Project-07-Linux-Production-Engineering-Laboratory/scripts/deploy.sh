#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
[[ -f .env ]] || cp .env.example .env
docker compose config --quiet
docker compose up -d --build --wait --wait-timeout 180
docker compose ps
echo "UI: http://localhost:3006 | API: http://localhost:8087"
