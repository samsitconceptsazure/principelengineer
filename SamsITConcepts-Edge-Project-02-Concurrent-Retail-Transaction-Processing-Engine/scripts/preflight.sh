#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
command -v docker >/dev/null || { echo 'Install Docker Desktop or Engine with Compose v2'; exit 1; }
docker info >/dev/null 2>&1 || { echo 'Start Docker Desktop or the Docker daemon'; exit 1; }
docker compose version
[ -f .env ] || { echo 'Copy .env.example to .env first'; exit 1; }
pw=$(sed -n 's/^POSTGRES_PASSWORD=//p' .env)
[[ "$pw" =~ ^[a-zA-Z0-9]{12,64}$ ]] || { echo 'Use a local-only alphanumeric POSTGRES_PASSWORD (12–64 chars)'; exit 1; }
docker compose config --quiet
echo "Preflight passed. Host: $(uname -m). Check default ports 3001, 8082, 54330."
