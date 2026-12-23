#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
command -v docker >/dev/null || { echo 'Install and launch Docker Desktop first';exit 1; }
docker info >/dev/null
[[ -f .env ]] || cp .env.example .env
docker compose config --quiet
docker compose up -d --build --wait --wait-timeout 180
docker compose ps
set -a;source .env;set +a
echo "Dashboard http://127.0.0.1:${WEB_PORT:-3004}; API http://127.0.0.1:${API_PORT:-8085}; copy API_TOKEN from .env"
