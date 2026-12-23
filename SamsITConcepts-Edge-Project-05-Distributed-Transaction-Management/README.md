# SamsITConcepts Edge Platform | Project 05
## Distributed Transaction Management

A retail saga orchestrator with durable state, independent Go inventory and synthetic payment services, compensations, idempotency and recovery from uncertain remote outcomes. A React dashboard shows participant states and saga history. All data and payment ledger entries are synthetic; no real payment processor, card data or money movement.

![Architecture](docs/diagrams/02-architecture.svg)

### Start on macOS (Apple Silicon or Intel)
Install and launch Docker Desktop (https://www.docker.com/products/docker-desktop/). Docker Compose v2 with up --wait required. Install Homebrew if needed (https://brew.sh). For development/tests:

    brew install go node python
    docker version
    docker compose version
    go version
    node --version
    python3 --version

Go 1.24+ and Node 22 recommended; only Docker needed to run app. Extract ZIP, enter directory containing compose.yaml:

    cp .env.example .env
    bash scripts/deploy.sh

Open http://127.0.0.1:3004, paste API_TOKEN from .env and Connect / refresh. Choose QA-SAGA and scenario normal, payment decline or fulfillment failure. Submit and inspect durable saga, inventory and payment state. HTTP 202 is accepted, not completed.

| Interface | Local endpoint |
|---|---|
| React / Nginx | http://127.0.0.1:3004 |
| Saga REST API | http://127.0.0.1:8085 |
| Inventory internal REST | http://127.0.0.1:8086 |
| Synthetic payment internal REST | http://127.0.0.1:8087 |
| PostgreSQL | 127.0.0.1:54333 |
| Vite development | http://127.0.0.1:5177 |

All ports bind loopback. Change host-facing port in .env if conflict (update vite.config.ts proxy if API_PORT changes); URL-safe passwords. Demo tokens local only; internal token not for browser.

### Validate
    bash scripts/validate.sh
    bash scripts/integration.sh
    bash scripts/two-phase-demo.sh
    bash scripts/outage.sh
    bash scripts/crash-recovery.sh
    cd frontend && npm ci && npm test && npm run build && cd ..

Integration creates three isolated DBs and drops afterward. 2PC demo uses two disposable DBs and explicit prepared transaction commit/rollback, not actual saga. Smoke consumes synthetic stock on normal scenario; exact-delta assertions assume no other traffic. Crash recovery recreates worker and intentionally kills it only in local lab, restores normal config on exit. Never run in shared/production environment.

### Five labs
| Lab | Topic | Time |
|---|---|---:|
| 21 | Distributed transaction boundaries and 2PC comparison | 90 min |
| 22 | Saga orchestration and durable state machine | 90 min |
| 23 | Compensation: payment decline and refund | 90 min |
| 24 | Idempotency, concurrent inventory and lease fencing | 90 min |
| 25 | Participant outage and orchestrator crash recovery | 120 min |

Start with [Lab manual](docs/lab-manual.md). [Architecture](docs/architecture.md), [OpenAPI](docs/openapi.yaml), [RFC](docs/RFC.md), [ADR](docs/ADR.md), [test scenarios](docs/test-scenarios.md), [troubleshooting](docs/troubleshooting.md), [interview prep](docs/interview-questions.md), [validation report](docs/validation-report.md).

### Repository map
- backend/ — Go API, saga worker, Inventory and Payment runtime roles; real PostgreSQL and HTTP tests.
- frontend/ — React/TypeScript Saga Control dashboard, Vite, Nginx, Vitest.
- database/ — three logical domain DB schemas with seed, constraints.
- compose.yaml — 6 services, named volume and local network.
- scripts/ — deploy, smoke, integration, concurrency, 2PC, outage, crash recovery, cleanup.
- docs/ — 10 Mermaid/SVG diagrams, RFC, ADRs, OpenAPI, NFR, threat model, evidence and interview prep.
- .github/workflows/ci.yml — build, tests and cleanup.

### Cleanup
    bash scripts/cleanup.sh

Preserves volume. Deliberate reset (type PURGE):

    bash scripts/cleanup.sh --purge

Deletes all three domain DBs in this project. No cloud resources/charges. Never use global Docker prune.

### GitHub
Create empty repo; from root:

    git init
    git add .
    git status --short
    git commit -m "Project 05: distributed saga transactions"
    git branch -M main
    git remote add origin <your-repository-url>
    git push -u origin main

Never commit .env, credentials, dependencies, build outputs. Native validation executed; Docker Compose and interactive GUI are learner verification tasks.
