# SamsITConcepts | Enterprise Retail Edge Platform Engineering
## Project 02 — Concurrent Retail Transaction Processing Engine

Build and operate a real concurrent retail transaction service with Go, React, PostgreSQL and Docker Compose. A synthetic POS administrator submits batches of orders for a single SKU per transaction. A bounded Go worker pool processes durable requests; PostgreSQL protects inventory and books each successful sale atomically. Independent of Project 01, but aligned with its product SKU and INR minor-unit conventions.

![High-level architecture](docs/diagrams/02-high-level.svg)

**Training scope:** synthetic single-SKU transactions, no card data, no external payment provider, no actual NCR Voyix software, no cloud resources, no public deployment. The stock pool is shared across store labels, not production multi-store inventory. No auth/TLS in this loopback-only lab.

## Quick start — Mac or Linux

Prerequisites: Docker Desktop (Mac) or Docker Engine + Compose v2 (Linux), Python 3 for tests. Native Go exercises require Go 1.24.11 or compatible newer release, Node 22 LTS/npm and Xcode Command Line Tools on macOS for race detection. See [lab manual](docs/lab-manual.md).

```bash
cd SamsITConcepts-Edge-Project-02-Concurrent-Retail-Transaction-Processing-Engine
cp .env.example .env
# Set a disposable alphanumeric password in .env, never a real password.
./scripts/preflight.sh
./scripts/deploy.sh
```

Open **http://localhost:3001** (web); direct API http://localhost:8082; PostgreSQL localhost:54330. Defaults intentionally differ from Project 01 to avoid port conflicts. The smoke test consumes synthetic stock (sales remain in the journal); use a fresh disposable volume for the five-unit contention result.

```bash
docker compose ps
curl -i http://localhost:8082/healthz
curl -i http://localhost:8082/readyz
curl -s http://localhost:8082/api/v1/summary
curl -s http://localhost:8082/api/v1/inventory
```

## Submit a reproducible batch

```bash
PREFIX="LAB-$(date +%s)"
python3 scripts/generate-batch.py --prefix "$PREFIX" --sku QA-RACE --count 8 |
  curl -sS -X POST http://localhost:8082/api/v1/transactions/batch -H 'Content-Type: application/json' --data-binary @-
curl -sS "http://localhost:8082/api/v1/transactions/$PREFIX-001"
```

HTTP 202 acknowledges a durable row, **not** completed sale. Poll its status. On a fresh database QA-RACE has five units; eight contenders for one unit yield exactly five completions and three rejections (order not guaranteed). Repeat identical command to replay without extra deduction. Change payload with same key and receive 409. QA-LOAD has large synthetic stock for throughput experiments.

## Repository guide
| Component | Location |
|---|---|
| Go API, worker pool, models, pgx repository | backend/internal/engine |
| Main server, config and optional pprof | backend/cmd/engine |
| Intro goroutine/channel demonstration | backend/cmd/concurrency-demo |
| React dashboard | frontend/src |
| Real schema and 12 test product SKUs | database/ |
| Five assigned labs 06–10 | docs/lab-manual.md |
| API contract, architecture and 10 diagrams | docs/openapi.yaml, docs/architecture.md, docs/diagrams |
| RFC, ADR, threat model, NFRs and runbooks | docs/ |
| Tests, load generator, cleanup | scripts/, backend/, frontend/ |
| GitHub CI | .github/workflows/ci.yml |
| Executed checks and limits | docs/validation-report.md |

## API contract

| Method | Path | Success |
|---|---|---|
| GET | /healthz | 200 process |
| GET | /readyz | 200 DB/schema + running workers |
| GET | /api/v1/inventory | 200 inventory |
| GET | /api/v1/summary | 200 persisted totals + process-local pool counters |
| POST | /api/v1/transactions | 202 single input |
| POST | /api/v1/transactions/batch | 202 {items: [...]} (1–100 inputs) |
| GET | /api/v1/transactions/{key} | 200 transaction |
| GET | /api/v1/transactions?status=completed&limit=20&offset=0 | 200 page |

Errors: 400 invalid input, 404 missing key, 409 mismatched replay key, 429 backlog cap (Retry-After), 503 DB unavailable. For timeout/503/429, retry **same keys and same payload**; never assume an HTTP timeout means DB rollback. Business rejects are terminal status, not HTTP 4xx.

## Config
WORKERS=4 (1–32), QUEUE_CAPACITY=16 (1–256), MAX_PENDING=1000 (1–100000), POLL_MS=200 (50–5000), JOB_TIMEOUT_MS=5000 (100–30000). Changes require API restart/recreate. Queue capacity caps local scheduled memory, while MAX_PENDING bounds admitted pending rows through the submission API. Counters reset at API restart; PostgreSQL totals persist. Database owner is a local lab user, not least-privilege production identity.

## GitHub
```bash
git init
git add .
git commit -m "Implement concurrent retail transaction engine"
git branch -M main
# Create an empty repository in your own GitHub account.
git remote add origin https://github.com/YOUR-ACCOUNT/YOUR-REPOSITORY.git
git push -u origin main
```
CI is configured for Go race tests against a real PostgreSQL service, frontend build/tests and full Compose smoke. Review workflow results in your own repository.

## Cleanup
```bash
./scripts/cleanup.sh              # containers/network removed; durable data retained
./scripts/cleanup.sh --purge-data # IRREVERSIBLE: only this project volume removed
```

No global Docker prune. Re-deploy after purge for clean synthetic stock. make reseed only inserts missing inventory; it does not reset stock or delete sales.
