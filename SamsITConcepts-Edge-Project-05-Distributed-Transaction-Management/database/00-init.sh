#!/usr/bin/env bash
set -euo pipefail
for db in inventory payments orders;do
 createdb -U "$POSTGRES_USER" "$db"
 psql -U "$POSTGRES_USER" -d "$db" -v ON_ERROR_STOP=1 -f "/retail-schema/$db.sql"
done
