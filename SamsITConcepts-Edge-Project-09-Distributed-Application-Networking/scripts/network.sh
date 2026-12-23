#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
dc(){ docker compose --profile debug run --rm --no-deps -T "$@"; }
docker compose --profile debug build debug-front debug-services debug-data
dc debug-front nslookup gateway
dc debug-front curl -fsS http://gateway:8080/healthz
dc debug-services nslookup catalog-a
dc debug-services nslookup catalog-b
dc debug-services nc -vz -w 3 catalog-a 8443
dc debug-services curl --cacert /run/ca.crt -fsS https://catalog-a:8443/readyz
dc debug-services curl --cacert /run/ca.crt -fsS https://catalog-b:8443/readyz
dc debug-data nslookup db
dc debug-data nc -vz -w 3 db 5432
python3 scripts/verify-networks.py
echo 'PASS: actual DNS, TCP, TLS, readiness and inspected network segregation'
