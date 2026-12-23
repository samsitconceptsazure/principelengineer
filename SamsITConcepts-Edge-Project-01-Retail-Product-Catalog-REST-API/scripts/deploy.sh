#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
./scripts/preflight.sh
docker compose up --build -d --wait --wait-timeout 180
docker compose ps
printf '\nOpen the web port (default http://localhost:3000). Run make validate.\n'
