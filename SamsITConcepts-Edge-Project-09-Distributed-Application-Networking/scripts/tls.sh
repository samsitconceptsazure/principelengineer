#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
curl --cacert certs/ca.crt -fsS https://localhost:3449/healthz
# Deliberate name mismatch. No disabling verification.
if curl --cacert certs/ca.crt -fsS https://127.0.0.1:3449/healthz;then echo 'Unexpected certificate-name success';exit 1;fi
docker compose --profile debug build debug-services
docker compose --profile debug run --rm --no-deps -T debug-services openssl s_client -connect catalog-a:8443 -servername catalog-a -verify_hostname catalog-a -CAfile /run/ca.crt -verify_return_error </dev/null
if docker compose --profile debug run --rm --no-deps -T debug-services openssl s_client -connect catalog-a:8443 -servername wrong.local -verify_hostname wrong.local -CAfile /run/ca.crt -verify_return_error </dev/null;then echo 'Expected hostname verification failure';exit 1;fi
echo 'PASS: trusted TLS and hostname mismatch rejected'
