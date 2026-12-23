#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
case "${1:-}" in
  "") docker compose down --remove-orphans; echo 'Containers and network removed; catalog data preserved.';;
  --purge-data) echo 'Deleting ONLY this Compose project and its catalog data volume.'; docker compose down --volumes --remove-orphans; echo 'Catalog data deleted.';;
  *) echo 'Usage: cleanup.sh [--purge-data]'; exit 2;;
esac
