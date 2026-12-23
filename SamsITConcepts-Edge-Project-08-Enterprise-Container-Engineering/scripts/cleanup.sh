#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
[[ -f .env ]] || { echo 'No .env; project not initialized.'; exit 1; }
case "${1:-}" in
 "") docker compose --profile test --profile debug down --remove-orphans ;;
 --purge) echo 'Deleting only this lab PostgreSQL volume'; docker compose --profile test --profile debug down -v --remove-orphans ;;
 *) echo "Usage: $0 [--purge]"; exit 2 ;;
esac
