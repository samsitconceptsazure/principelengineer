# SamsITConcepts Edge Platform | Project 06
## Fault-Tolerant Distributed Microservices

Principal Software Engineer – Edge Platform interview and hands-on portfolio series. This is an original, local retail training application, not an NCR Voyix product.

Build a retail browsing surface with independent Go Catalog, Inventory and Pricing services, PostgreSQL service-owned logical databases, a resilient Go gateway, and a React operator console. Deliberately break dependencies, measure bounded degradation, and restore service. The checkout endpoint is a **read-only eligibility quote**, not a purchase, stock reservation or payment. Project 05 covers distributed transaction management.

![Architecture](docs/diagrams/02-architecture.svg)

### Labs 26–30 (approximately 5–7 hours)
| Lab | Skill | Evidence |
|---|---|---|
| 26 | Deadline propagation and baseline | Healthy quote; delayed response bounded |
| 27 | Retry and exponential backoff | Two transient errors, third attempt succeeds; no retry for 400 |
| 28 | Circuit breaker | Closed → open → half-open → closed |
| 29 | Bulkhead, cache, graceful degradation | 16 concurrent requests; bounded concurrency; unknown stock |
| 30 | Outage, recovery and observability | Actual stop/start; expiry; essential outage; logs and CI |

[Full five-lab manual](docs/lab-manual.md) · [Test scenarios](docs/test-scenarios.md) · [Architecture](docs/architecture.md) · [RFC](docs/RFC.md) · [ADR](docs/ADR.md) · [Interview preparation](docs/interview-questions.md)

## Run on macOS (Apple Silicon or Intel)
1. Install Docker Desktop for Mac, launch it and wait for the engine. Install Homebrew if needed from https://brew.sh. Install CLI tools:
   ~~~bash
   brew install go node python
   docker version
   docker compose version
   go version
   node --version
   python3 --version
   ~~~
   Use Go 1.24.11 or compatible newer toolchain, Node 22, Python 3.9+, Docker Compose v2 supporting --wait. Allow about 4 GB Docker memory and 5 GB free disk. Image pulls/npm/Go downloads require internet. No cloud account or paid API.
2. Extract the ZIP, open Terminal and enter the extracted project root (the folder with compose.yaml):
   ~~~bash
   cp .env.example .env
   chmod +x scripts/*.sh scripts/*.py database/00-init.sh
   make up
   make validate
   ~~~
   These are development-only tokens; use an isolated machine. If changing the password use URL-safe characters and initialize a fresh lab volume.
3. Visit http://localhost:3005. Enter the API token from .env into the dashboard. To inject faults also enter the Lab token from .env. The default example token values are edge-p06-api-local-demo and edge-p06-lab-local-demo. Do not enable auto refresh during exact counter tests.
4. View the catalog; choose QA-LOAD, quantity 2, and submit a live quote (INR 2.00). Select inventory, delay 1300 ms, apply fault and refresh; stale inventory is labelled. Run a live quote, see unavailable; restore normal and retry after the circuit cools down.

| Endpoint | Host |
|---|---|
| React UI / Nginx | http://localhost:3005 |
| Gateway | http://localhost:8088 |
| Catalog | http://localhost:8089 |
| Inventory | http://localhost:8090 |
| Pricing | http://localhost:8091 |
| PostgreSQL | localhost:54334 |

All host ports are loopback-bound. Data services require internal bearer token; gateway requires API bearer token except health. The UI never needs the internal token. Do not expose these ports externally.

## Run automated checks
~~~bash
make test          # Go vet + race-enabled tests; React Vitest + build
make integration   # real seeded disposable DBs in PostgreSQL, then drop them
make validate      # real API/UI server smoke
make faults        # actual HTTP fault injection and concurrent load
make outage        # actually stop/restart containers and test cache expiry
~~~
All fault testing is serial except the intentional burst; close browser/auto refresh and do not run other tests concurrently. Outage test temporarily recreates gateway (resets metrics/cache) with shortened windows, then attempts restoration. Verify docker compose ps afterwards; run make up if needed. Source .env before using curl directly.

## Repository layout
- backend/: Go entrypoint, independent domain services, gateway policies, integration/unit tests.
- frontend/: React TypeScript operator dashboard, Vitest client tests, Nginx reverse proxy.
- database/: 3 SQL schemas and deterministic synthetic inventory/price/catalog seed data.
- scripts/: deployment, smoke, fault injection, integration, actual outage, cleanup.
- docs/: labs and expected values, Markdown design artifacts, 10 Mermaid/SVG diagrams, OpenAPI, evidence.
- .github/workflows/ci.yml: build, real Compose integration and cleanup.

## Cleanup
~~~bash
make down          # stop containers/network; retain practice data
make purge         # intentionally delete only this project's volume
~~~
Do not use docker system prune. After down, make up retains SQL contents; after purge, first startup reseeds. Docker images remain cached. Lab container fault state resets on domain restart; breaker/cache reset on gateway restart.

## GitHub
~~~bash
git init
git add .
git commit -m "Project 06: fault-tolerant retail microservices"
git branch -M main
# Create an empty private or public repository in GitHub first.
git remote add origin YOUR_GITHUB_REPOSITORY_URL
git push -u origin main
~~~
Never commit .env. A public repo must not contain personal data or real credentials. The example tokens are deliberately public lab defaults.

## Validation scope
See [validation-report.md](docs/validation-report.md). Native Go and real PostgreSQL/HTTP fault and outage tests ran, plus frontend unit tests, build and Vite proxy. Docker Compose, Nginx container, browser interactions and GitHub-hosted workflow were not executed here. The deployment is single-host and intentionally not HA; one PostgreSQL instance hosts three logical databases. Do not claim production SLA or a real checkout implementation.
