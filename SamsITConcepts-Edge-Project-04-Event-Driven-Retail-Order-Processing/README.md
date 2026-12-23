# SamsITConcepts Edge Platform | Project 04
## Event-Driven Retail Order Processing

A hands-on mini retail event platform: Go REST API accepts a purchase intent, PostgreSQL stores both intent and transactional outbox, JetStream transports durable events, a separate Go worker processes inventory and order state, and the React operations console follows the event ledger, retries and dead letters. All data is synthetic and all services run locally. No cloud account, real card details or payments.

![Architecture](docs/diagrams/02-architecture.svg)

### Start on macOS (Intel and Apple Silicon)
Install and open [Docker Desktop](https://www.docker.com/products/docker-desktop/). Install [Homebrew](https://brew.sh/) if needed. Docker Compose v2 with up --wait is required. For host development and automated tests, install Go 1.24+, Node 22 or later compatible with Vite, and Python 3:

    brew install go node python
    docker version
    docker compose version
    go version
    node --version
    python3 --version

Extract the ZIP, enter its root (directory containing compose.yaml), then:

    cp .env.example .env
    bash scripts/deploy.sh

Open **http://127.0.0.1:3003**, copy API_TOKEN from .env into the token field and click Connect / refresh. Choose QA-LOAD and submit; HTTP 202 means queued, not completed; auto-refresh shows the terminal outcome. Use tabs for outbox events and dead letters. QA-RETRY and QA-DLQ are deliberately fault-injected when default lab settings are enabled. All ports are loopback. Never expose this sandbox to untrusted networks.

| Component | Host endpoint |
|---|---|
| React / Nginx | http://127.0.0.1:3003 |
| Go REST API | http://127.0.0.1:8084 |
| NATS JetStream client | nats://127.0.0.1:4222 |
| NATS monitoring | http://127.0.0.1:8222 |
| PostgreSQL | 127.0.0.1:54332 |
| Optional Vite dev | http://127.0.0.1:5176 |

If ports conflict, set the relevant host port in .env. Internal Compose ports stay fixed. For Vite host dev, update vite.config.ts proxy if API_PORT changes. Password must be URL-safe; demo values local only.

### Validation
    bash scripts/validate.sh
    bash scripts/validate.sh --faults
    bash scripts/integration.sh
    bash scripts/duplicate.sh
    bash scripts/replay.sh
    bash scripts/outage.sh
    cd frontend && npm ci && npm test && npm run build && cd ..

Smoke tests create real synthetic order records and consume stock. The --faults run requires the default QA-RETRY and QA-DLQ settings and creates a failed order for Lab 19. Integration tests create a unique temporary database and remove it afterward. Duplicate/outage checks assume no other QA-LOAD traffic. Replay automation temporarily clears the QA-DLQ fault, confirms corrected replay, and restores the original worker configuration; run only with no other QA-DLQ traffic. Do not run against a production environment. To repeat the scarce-stock experiment without changing application stock, use integration.sh.

### Lab path
| Lab | Theme | Time |
|---|---|---:|
| 16 | Build event-driven retail API and durable outbox | 75 min |
| 17 | NATS JetStream, event contracts and consumers | 90 min |
| 18 | Idempotency, parallel processing and concurrency | 90 min |
| 19 | Retry policy, dead letters and corrected replay | 90 min |
| 20 | Broker/worker outage, backlog, observability and CI | 120 min |

Begin [Lab manual](docs/lab-manual.md). [Architecture](docs/architecture.md), [OpenAPI](docs/openapi.yaml), [event contract](docs/order-created.schema.json), [RFC](docs/RFC.md), [ADRs](docs/ADR.md), [test scenarios](docs/test-scenarios.md), [troubleshooting](docs/troubleshooting.md), [interview prep](docs/interview-questions.md), [validation report](docs/validation-report.md).

### Repository layout
- backend/ — separate Go API, outbox publisher and worker runtime roles; eventctl; unit and real PostgreSQL tests; go.mod/go.sum.
- frontend/ — React/TypeScript, automated tests and Nginx proxy.
- database/ — schema, constraints and 12 synthetic SKUs.
- compose.yaml — 6 services, two named persistent volumes, local ports.
- scripts/ — deploy, smoke, isolated DB integration, concurrency, duplicate delivery, outage, eventctl and cleanup.
- docs/ — lab guide, 10 architecture Mermaid sources, rendered SVGs, contracts, RFC/ADRs, threat model, NFR, evidence and interview preparation.
- .github/workflows/ci.yml — Go/React checks followed by real Compose validation and teardown.

### Stop or reset
    bash scripts/cleanup.sh

Preserves both PostgreSQL and JetStream volumes. To erase both volumes and start with seed data (requires explicit PURGE confirmation):

    bash scripts/cleanup.sh --purge

Never delete only one of the two volumes to reset: database and broker state can diverge. Do not use global Docker prune. No paid cloud infrastructure is provisioned.

### Push to GitHub
Create an empty repository. From project root:

    git init
    git add .
    git status --short
    git commit -m "Project 04: retail event-driven processing"
    git branch -M main
    git remote add origin <your-repository-url>
    git push -u origin main

Do not commit .env, secrets, build outputs, or actual retail data. The workflow runs after push. Actual native validation passed; Docker Desktop and interactive GUI execution remain learner verification tasks. See validation-report.md.
