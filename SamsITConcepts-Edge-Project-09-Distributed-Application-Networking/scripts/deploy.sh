#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
[[ -f .env ]] || cp .env.example .env
./scripts/certs.sh
docker compose config --quiet
docker compose up -d --build --wait --wait-timeout 180
docker compose ps
echo 'HTTP: http://localhost:3008 | HTTPS: https://localhost:3449 (local CA)'
