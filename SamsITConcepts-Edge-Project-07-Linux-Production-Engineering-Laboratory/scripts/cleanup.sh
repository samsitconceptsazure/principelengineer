#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
[[ -f .env ]] || { echo 'No .env; project not initialized.'; exit 1; }
case "${1:-}" in
 "") docker compose down --remove-orphans ;;
 --purge) echo 'Deleting this lab PostgreSQL volume and synthetic data'; docker compose down -v --remove-orphans ;;
 *) echo "Usage: $0 [--purge]"; exit 2 ;;
esac
