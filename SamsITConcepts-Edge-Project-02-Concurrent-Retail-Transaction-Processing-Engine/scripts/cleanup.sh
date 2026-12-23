#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
case "${1:-}" in
 "") docker compose down --remove-orphans; echo 'Services removed; retail data preserved.';;
 --purge-data) echo 'Removing this project and its durable transaction/stock volume (irreversible).'; docker compose down --volumes --remove-orphans;;
 *) echo 'Usage: cleanup.sh [--purge-data]'; exit 2;;
esac
