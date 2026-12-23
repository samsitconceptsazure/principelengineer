# SamsITConcepts Edge Platform | Project 03
## Enterprise Go Microservices and gRPC Platform

Build a real retail platform with three Go domain services, gRPC/Protocol Buffers, a REST adapter, React and PostgreSQL. The project is independent of Projects 01 and 02. This is a local learning platform with synthetic data; no paid cloud services, real customer data or payment processing.

![Architecture](docs/diagrams/02-architecture.svg)

### Quick start on macOS (Apple Silicon or Intel)

1. Install and launch Docker Desktop (https://www.docker.com/products/docker-desktop/). Install Homebrew if needed (https://brew.sh).
2. In Terminal, check the prerequisites:

       docker version
       docker compose version
       brew install go node python protobuf
       go version
       node --version
       python3 --version

   Docker Compose v2 with up --wait is needed. Go 1.24+ and Node 22 recommended for host tests; protobuf only needed to regenerate code. Docker runs the application without local Go or Node.

3. Extract ZIP, enter its project directory, then:

       cp .env.example .env
       bash scripts/deploy.sh

4. Open http://127.0.0.1:3002. Copy API_TOKEN (not INTERNAL_TOKEN) from .env into the token field and click Connect / refresh. Select a product and submit an order, then refresh the ledger.
5. Verify real flows:

       bash scripts/validate.sh
       bash scripts/integration.sh
       bash scripts/contract.sh
       cd frontend && npm ci && npm test && npm run build && cd ..

   Integration uses three temporary databases and removes them afterwards; smoke creates durable test orders in the application database. Run in the extracted directory, not inside another project's Compose directory.

| Interface | Host URL / port | Purpose |
|---|---|---|
| React / Nginx | http://127.0.0.1:3002 | Same-origin REST gateway |
| Go REST gateway | http://127.0.0.1:8083 | REST v1 |
| Product gRPC | 127.0.0.1:50051 | Catalog |
| Inventory gRPC | 127.0.0.1:50052 | Stock and internal reservations |
| Order gRPC | 127.0.0.1:50053 | Durable order orchestration |
| PostgreSQL | 127.0.0.1:54331 | Three logical DBs |
| Optional Vite dev | http://127.0.0.1:5175 | Host frontend development |

All published ports bind loopback. Change host ports in .env if necessary (Vite proxy by default targets 8083; update vite.config.ts if API_PORT changes). Passwords for PostgreSQL use URL-safe characters; local-only example values.

### Lab path (approximately 7–10 hours)
| Lab | Skills | Outcome |
|---|---|---|
| 11 | Go microservices, PostgreSQL, Docker | Independent domain services and data ownership |
| 12 | Protobuf and gRPC | Generate stubs; exercise real RPCs |
| 13 | Gateway and REST | Submit/replay and trace order through both transports |
| 14 | Middleware, credentials, deadlines, failure | Auth checks and service outage/recovery |
| 15 | Contract tests, compatibility and concurrency | Old client, race detector, no oversell, recovery |

Start with the [five hands-on lab walkthroughs](docs/lab-manual.md). Use [test scenarios](docs/test-scenarios.md), [troubleshooting](docs/troubleshooting.md) and [validation report](docs/validation-report.md).

### Repository map
- backend/ — shared Go module, 3 domain services + REST gateway, compiled protobuf stubs, current and legacy native clients, automated tests.
- frontend/ — React/TypeScript dashboard, Vitest, Nginx.
- database/ — separate PostgreSQL catalogs, seed scripts, integrity checks.
- compose.yaml — 6 services (one database instance, 3 gRPC services, gateway and web), healthchecks and persistence.
- scripts/ — deploy, validate, integration, contract, protobuf generation, cleanup.
- docs/ — diagrams, RFC, ADRs, security, production-readiness, OpenAPI, interview questions and measured evidence.
- .github/workflows/ci.yml — reproducible test + build + Compose + compatibility workflow.

### Documentation
[Architecture](docs/architecture.md) · [REST/OpenAPI](docs/openapi.yaml) · [RFC](docs/RFC.md) · [ADR](docs/ADR.md) · [Threat model](docs/threat-model.md) · [Production readiness](docs/production-readiness.md) · [Interview prep](docs/interview-questions.md) · [Skill coverage](docs/skill-coverage.md)

### Stop / reset
    bash scripts/cleanup.sh

This retains the named database volume. To erase only this project's stored data (confirmation required):

    bash scripts/cleanup.sh --purge

Then deploy again to restore synthetic stock. Do not run global Docker prune. No AWS/GCP/Azure resources are created. Project uses plaintext gRPC and demo bearer tokens on loopback only; not a production platform. Docker execution and visual browser interaction remain local verification steps; see the validation report for actual test status.

### Push to GitHub
Create an empty repository (no initial README). From extracted project root:

    git init
    git add .
    git status --short
    git commit -m "Project 03: retail gRPC microservices"
    git branch -M main
    git remote add origin <your-repository-url>
    git push -u origin main

Never commit .env, node_modules, secrets, build outputs or real retail data.
