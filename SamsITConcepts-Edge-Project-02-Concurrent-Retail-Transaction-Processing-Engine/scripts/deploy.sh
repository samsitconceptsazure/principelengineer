#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
./scripts/preflight.sh
docker compose up --build -d --wait --wait-timeout 180
docker compose ps
echo 'Open http://localhost:3001 (or WEB_PORT). Run make validate.'
