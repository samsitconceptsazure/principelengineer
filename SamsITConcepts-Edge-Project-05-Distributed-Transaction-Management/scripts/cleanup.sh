#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
if [[ "${1:-}" == --purge ]];then
 echo 'WARNING: permanently deletes all three project databases in the named volume.'
 read -r -p "Type PURGE to continue: " confirm
 [[ "$confirm" == PURGE ]]||exit 1
 docker compose down --volumes --remove-orphans
else
 docker compose down --remove-orphans
 echo 'Persistent PostgreSQL volume retained.'
fi
