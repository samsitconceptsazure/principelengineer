#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; source .env;set +a
cd backend
go run ./cmd/eventctl -url "nats://127.0.0.1:${NATS_PORT:-4222}" "$@"
