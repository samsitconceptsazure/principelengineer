#!/usr/bin/env bash
set -euo pipefail
# Init-only script executed by the official PostgreSQL image on empty volume.
for db in catalog inventory orders; do
  createdb -U "$POSTGRES_USER" "$db"
  psql -U "$POSTGRES_USER" -d "$db" -v ON_ERROR_STOP=1 -f "/retail-schema/$db.sql"
done
