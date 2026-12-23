# SamsITConcepts Edge Platform — Project 08
## Enterprise Container Engineering
A production-inspired local retail application and five practical container-engineering labs for Principal Software Engineer / Edge Platform preparation. An original training project, not an NCR Voyix product.

![Architecture](docs/diagrams/02-architecture.svg)

The React deployment console reads real Go build metadata, process identity, health/readiness and 15 PostgreSQL products. Update inventory stock with optimistic concurrency, then prove persistence across container replacement and deployment rollback. Docker hardening, image layers, isolated networks, volume lifecycle and incident recovery are observable and tested by included scripts.

## Lab roadmap
| Lab | Skill | Time |
|---|---|---|
| 36 | Container fundamentals, images, layers, multi-stage builds, build cache | 60 min |
| 37 | Secure minimal images, non-root, read-only root, resource constraints | 60–75 min |
| 38 | Compose DNS, network segmentation, PostgreSQL volumes and persistence | 75–90 min |
| 39 | Container lifecycle, readiness, health checks, logs and break/fix | 60–75 min |
| 40 | Release versioning, OCI packaging, tagging, rollback and CI | 75–90 min |

[Five labs](docs/lab-manual.md) · [Architecture](docs/architecture.md) · [RFC](docs/RFC.md) · [ADR](docs/ADR.md) · [Test scenarios](docs/test-scenarios.md) · [Troubleshooting](docs/troubleshooting.md) · [Interview prep](docs/interview-preparation.md) · [Validation](docs/validation-report.md)

## Install on macOS (Intel or Apple Silicon)
1. Install and launch Docker Desktop for Mac; wait for its Linux engine. Install Homebrew if needed (https://brew.sh). Use Docker Compose v2 with up --wait and BuildKit, Go 1.24.11+ (compatible Go), Node 22, Python 3.9+.
   ~~~bash
   brew install go node python
   docker version
   docker compose version
   docker buildx version
   go version
   node --version
   python3 --version
   ~~~
   Allow around 4 GB Docker memory and 8 GB free disk; initial image/module/npm downloads need internet. Go race tests on host may require Xcode Command Line Tools (xcode-select --install). No cloud account required.
2. Extract the ZIP and cd to its root (contains compose.yaml):
   ~~~bash
   cp .env.example .env
   chmod +x scripts/*.sh scripts/*.py
   make up
   make validate
   make verify
   ~~~
3. Open http://localhost:3007. API token is the API_TOKEN value in .env (default edge-p08-local-demo-token). Enter it and connect. View running version 1.0.0, UID 10001 inside the container and 15 products. Edit QA-PERSIST stock, then run make persistence and observe retained data. Use only synthetic data.

## Ports and security
| Component | Access |
|---|---|
| React / Nginx | http://127.0.0.1:3007 (only published host port) |
| API | internal api:8080, browser via /api/v1/... |
| PostgreSQL | internal db:5432, no published port |
| Native development Vite (optional) | http://127.0.0.1:5180, assumes locally running Go :8080 |

API runs scratch/non-root, read-only filesystem, no capabilities, no Docker socket, resource limits. Web has a writable bounded /tmp tmpfs for Nginx and non-root UID 101. PostgreSQL uses named pgdata plus a read-only SQL init mount. API is dual-homed, frontend and DB networks separate; data network is internal. Demo database owner and bearer are not production credentials. TLS, registry, Kubernetes and HA are follow-on work.

## Run validation
~~~bash
make test          # Go vet/race and React tests/build (host)
make integration   # disposable seeded database; Go race in builder container
make validate      # live same-origin smoke, write race (stock restored)
make verify        # actual inspect assertions; binary check, scratch has no shell
make images        # real image history, identity and size report
make persistence   # recreate API and db; verify stock/version then restore stock
make outage        # actual stop/start dependency and API
make rollback      # build alternate 1.1.0 and return to baseline 1.0.0
~~~
Run sequentially; close stock editing during automation. Versions increment on mutation/restore, never reset unless volume is purged. Rollback script uses a version change of the same source, not a schema migration. It proves switching immutable images and retaining data; no zero-downtime guarantee. 

## Local app source/development
The Docker pipeline is the recommended route. Native Go development requires an independently accessible PostgreSQL and the seed SQL. Do not publish DB to a public network just to debug. Use local PostgreSQL on a private port:
~~~bash
# after creating/seed-loading private DB with database/01-schema.sql
export API_TOKEN=edge-p08-local-demo-token
export DATABASE_URL='postgres://retail:YOUR_LOCAL_DB_PASSWORD@127.0.0.1:5432/retail_lab?sslmode=disable'
(cd backend && go run -buildvcs=false ./cmd/retail serve)
# another terminal:
cd frontend
npm ci
npm run dev
~~~
Vite http://localhost:5180 proxies localhost:8080. Native runtime UID/OS differ from container.

## Repository
backend/ Go code/test, source/test/build/scratch Dockerfile. frontend/ React TypeScript console/5 tests, multi-stage Dockerfile, non-root Nginx config. database/ synthetic schema/seed. scripts/ lifecycle/test/inspect automation. docs/ lab instructions, ten Mermaid and ten SVG diagrams (no DOT files), OpenAPI, RFC/ADR, troubleshooting and evidence. .github/workflows/ci.yml runs native checks and Compose tests.

## Cleanup
~~~bash
make down          # remove containers/network; retain PostgreSQL volume
make purge         # remove this lab's volume and data too
~~~
Images stay cached. Optional specific image removal after down: docker image rm samsit-edge-p08-api:1.0.0 samsit-edge-p08-api:1.1.0 samsit-edge-p08-web:1.0.0 (only tags that exist; do not run global prune). Generated artifacts/ are optional and ignored by Git. No cloud costs.

## GitHub
~~~bash
git init
git add .
git commit -m "Project 08: enterprise container engineering"
git branch -M main
git remote add origin YOUR_GITHUB_REPOSITORY_URL
git push -u origin main
~~~
If changing the demo DB password, use URL-safe characters because it is interpolated into a PostgreSQL URL. An existing volume retains its original password. Never commit .env, real customer data, secrets or image tarballs. Create an empty repository first. Check CI results under Actions. Read validation-report.md for actual vs planned execution.
