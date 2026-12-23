#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
command -v docker >/dev/null || { echo 'Install and start Docker Desktop or Docker Engine with Compose v2'; exit 1; }
docker info >/dev/null 2>&1 || { echo 'Docker daemon unavailable; start Docker Desktop'; exit 1; }
docker compose version
[ -f .env ] || { echo 'Copy .env.example to .env and edit the local-only password'; exit 1; }
# Password in the database URL must be URL-safe.
password=$(sed -n 's/^POSTGRES_PASSWORD=//p' .env)
[[ "$password" =~ ^[a-zA-Z0-9]{12,64}$ ]] || { echo 'Set POSTGRES_PASSWORD in .env to 12–64 alphanumeric characters (no quotes)'; exit 1; }
docker compose config --quiet
printf 'Docker and Compose ready. Host architecture: ';uname -m
printf 'Check host ports 3000, 8080, 54329 (or .env overrides) are not used by other projects.\n'
