# SamsITConcepts • Edge Platform Engineering
## Project 01 — Retail Product Catalog REST API

**Business capability:** centralized product master-data management for a future distributed retail platform. Store staff can browse, filter, create, update and delete synthetic products using React, a Go/Gin API and real PostgreSQL. A version check prevents two operators from silently overwriting each other's edits.

This is an independent, local training project aligned with the supplied Principal Software Engineer — Edge Platform job description. It is **not** NCR Voyix internal software or an implementation of its production architecture. No cloud account needed; no real customer or payment data. Never expose the unauthenticated lab to the internet.

![High-level architecture](docs/diagrams/02-high-level.svg)

## Quick start (macOS/Linux)

Required: Docker Desktop (macOS) or Docker Engine + Compose v2 (Linux), Python 3 for smoke tests, 4 CPU cores / 8 GB RAM recommended. Native development additionally needs Go 1.24.11 or compatible newer release, Node 22 LTS, npm and Git. Docker images need internet access on the first build. The Go module and npm dependency lock are included. Images are version/tag pinned where practical, not digest pinned; review updates before production use.

1. Unzip the archive and open Terminal in its project directory.
2. On macOS, install Docker Desktop from the vendor or an existing Homebrew installation: `brew install --cask docker`. Start Docker Desktop from Applications and wait until its engine is ready.
3. Run:

```bash
cp .env.example .env
# Edit local password in .env (12–64 alphanumeric characters; URL-safe for the lab).
./scripts/preflight.sh
./scripts/deploy.sh
./scripts/validate.sh
```

Open **http://localhost:3000**. API: **http://localhost:8080/api/v1/products**. PostgreSQL: localhost:54329 (database/user catalog). Bindings are loopback-only; alter ports in .env if needed. Web uses same-origin /api proxy so no CORS configuration is needed.

```bash
docker compose ps
curl -i http://localhost:8080/healthz
curl -i http://localhost:8080/readyz
curl -s 'http://localhost:8080/api/v1/products?limit=5'
docker compose exec -T db psql -U catalog -d catalog -c 'SELECT sku,name,price_minor,stock,version FROM products ORDER BY id LIMIT 5;'
docker compose logs --tail=30 api
```

Expected: fresh database has 15 synthetic products; readiness HTTP 200; CRUD and validation smoke tests pass. Price is an integer in INR paise (₹123.45 = 12345). The first startup can take minutes while pulling images/building. Do not use real secrets in the demo.

## Learn by building

Start with [all five hands-on labs](docs/lab-manual.md). The source is fully provided, but don't simply run the containers: inspect, reimplement and validate each layer using the lab tasks. See [test scenarios](docs/test-scenarios.md), [macOS native development](docs/lab-manual.md#native-development), [troubleshooting](docs/troubleshooting.md), [interview preparation](docs/interview-questions.md), [architecture](docs/architecture.md), and [validation report](docs/validation-report.md).

| Component | Location |
|---|---|
| Gin HTTP API and PostgreSQL repository | backend/internal/catalog |
| Service wiring, shutdown, connection pooling | backend/cmd/catalog |
| React / TypeScript catalog | frontend/src |
| Database schema + repeatable seed | database |
| OpenAPI 3.0 contract | docs/openapi.yaml |
| 10 architecture/data/security/failure diagrams (SVG + Mermaid) | docs/diagrams |
| Compose, CI, deployment, test and cleanup | docker-compose.yml, .github/workflows, scripts |
| Principal Engineer artifacts | docs/RFC.md, docs/ADR.md, docs/threat-model.md, docs/production-readiness.md, docs/skill-coverage.md |

## API summary

| Method | Route | Success | Purpose |
|---|---|---:|---|
| GET | /healthz | 200 | Process is alive |
| GET | /readyz | 200 | Database/schema reachable |
| GET | /api/v1/products?q=&category=&limit=20&offset=0 | 200 | Paginated products |
| GET | /api/v1/products/{id} | 200 | Get product |
| POST | /api/v1/products | 201 | Create |
| PUT | /api/v1/products/{id} | 200 | Replace fields with current version |
| DELETE | /api/v1/products/{id}?version=1 | 204 | Delete at expected version |

JSON errors have error.code, error.message and error.request_id; response header X-Request-ID links to structured API logs. Query filters use literal case-insensitive substring search for SKU/name and exact case-insensitive category. The stock field is an illustrative quantity, not an inventory ledger.

## GitHub

```bash
git init
git add .
git commit -m "Implement retail catalog project 01"
git branch -M main
# Create an empty repository in your GitHub account first:
git remote add origin https://github.com/YOUR-ACCOUNT/YOUR-REPOSITORY.git
git push -u origin main
```

CI runs unit and race tests with real PostgreSQL, frontend tests/build, and a Compose smoke test. CI is configured, not claimed executed on GitHub. Avoid committing .env or local test artifacts.

## Cleanup

```bash
./scripts/cleanup.sh                 # stop/remove containers; preserve database
./scripts/cleanup.sh --purge-data    # optional: irreversible deletion of this project's volume
```

Neither command removes global Docker images or other projects. For fresh seed data after purging, run deploy again. `make reseed` restores missing seed SKUs without overwriting edits. Stop native Go/Vite sessions with Ctrl+C before migrating back to Compose.

## Actual UI screenshot

![Running native catalog application](docs/evidence/catalog-desktop.png)

See [validation report](docs/validation-report.md) for the executed native tests, benchmark limitations, actual browser evidence and unexecuted Compose checks. Optional automated browser acceptance instructions are included.
