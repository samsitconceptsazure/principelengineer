#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; source .env; set +a
mkdir -p artifacts
for image in "samsit-edge-p08-api:$API_VERSION" "samsit-edge-p08-web:1.0.0";do
 echo "== $image =="
 docker image inspect --format 'ID={{.Id}} platform={{.Os}}/{{.Architecture}} size={{.Size}} user={{.Config.User}} labels={{json .Config.Labels}}' "$image"
 docker history "$image"
done | tee artifacts/image-report.txt
