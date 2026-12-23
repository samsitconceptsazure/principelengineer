#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
python3 scripts/verify-containers.py
docker compose exec -T api /retail check
# Scratch has no shell. A successful shell means the lab's runtime has changed.
if docker compose exec -T api /bin/sh -c true; then echo 'Unexpected shell'; exit 1; fi
echo 'PASS: API binary health; scratch shell absent'
