#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
if [[ "${1:-}" == "--purge" ]];then
  echo "WARNING: removes this project's PostgreSQL volume and all orders."
  read -r -p "Type PURGE to continue: " confirm
  [[ "$confirm" == PURGE ]] || exit 1
  docker compose down --volumes --remove-orphans
else
  docker compose down --remove-orphans
  echo "Database volume preserved; use --purge only for intentional reset."
fi
