# SamsITConcepts Edge Platform — Project 07
## Linux Production Engineering Laboratory
A practical retail service operations platform for Principal Software Engineer / Edge Platform and SRE preparation. Original training project; not an NCR Voyix product.

![System architecture](docs/diagrams/01-architecture.svg)

A Go API queries a real PostgreSQL catalog and returns Linux kernel/runtime telemetry. React presents actual health, readiness, catalog, process RSS, Go heap, file descriptors, CPU and memory cgroup readings (when available), filesystem and network counters. Commands run bounded real Linux workloads and controlled outages. No simulated metrics, cloud account, real PII or payment processing.

## What you will learn
| Lab | Practical focus | Duration |
|---|---|---|
| 31 | Linux environment, process lifecycle, permissions, logs | 60 min |
| 32 | CPU, scheduling, load average, signals and graceful termination | 60–75 min |
| 33 | Memory, cgroups, filesystems, descriptors and I/O | 75–90 min |
| 34 | Networking, DNS, TCP ports, service-to-database connectivity | 60–75 min |
| 35 | Production incident diagnosis, real database outage, recovery, CI | 75–90 min |

[Five labs](docs/lab-manual.md) · [Architecture](docs/architecture.md) · [Troubleshooting](docs/troubleshooting.md) · [Test scenarios](docs/test-scenarios.md) · [RFC](docs/RFC.md) · [ADRs](docs/ADR.md) · [Interview Q&A](docs/interview-preparation.md) · [Validation evidence](docs/validation-report.md)

## macOS installation
1. Install Docker Desktop for Mac (Apple Silicon or Intel); open it and wait for its Linux engine. Install Homebrew from https://brew.sh if required, then:
   ~~~bash
   brew install go node python
   docker version
   docker compose version
   go version
   node --version
   python3 --version
   ~~~
   Use Docker Compose v2 with up --wait, Go 1.24.11 (or compatible newer), Node 22 and Python 3.9+. Allow at least 4 GB of Docker Desktop memory and 5 GB disk. Images and tool packages require internet. On macOS, the Linux commands run **inside a Linux container hosted by Docker Desktop's VM**, not the macOS kernel. Do not equate Linux /proc values with macOS measurements.
2. Extract the ZIP. In Terminal cd to the extracted folder containing compose.yaml. Run:
   ~~~bash
   cp .env.example .env
   chmod +x scripts/*.sh scripts/*.py
   make up
   make validate
   ~~~
   The database initializes with 12 synthetic products. Local example API token is edge-p07-local-demo-token; enter the value from .env in the browser. Never use these demo credentials in production.
3. Open http://localhost:3006. Connect, inspect live measurements, enable auto-refresh if desired, and read the catalog. Run lab commands in a second terminal.
4. Use a Linux shell:
   ~~~bash
   docker compose exec api bash
   id
   uname -a
   cat /etc/os-release
   exit
   ~~~
   User lab is non-root (UID 10001), with capabilities dropped; there is no privileged container, host mount, Docker socket or host PID/network namespace. API limited to 1 CPU, 384 MiB memory and 128 PIDs. No destructive OOM or host stress. Execute one bounded load at a time. If a command is unavailable due to capabilities, document the restriction; do not weaken container security.

## Ports
| Component | Local endpoint |
|---|---|
| React/Nginx | http://localhost:3006 |
| Go REST API | http://localhost:8087 |
| PostgreSQL | localhost:54335 |
| Native Vite development | http://localhost:5179 (optional) |

The browser uses same-origin Nginx proxy; all published ports bind 127.0.0.1. Health endpoints are unauthenticated; catalog/system require bearer. The application is read-only. Auth and network are lab-grade (no TLS, external users, or real data).

## Automated test commands
~~~bash
make test          # Go vet, race tests, React Vitest and production build
make integration   # isolated real PostgreSQL test DB, removed afterwards
make validate      # smoke through Nginx and the real API
make diagnostics   # inspect live Linux process, memory, filesystem, network
make load          # run three real bounded workloads sequentially
make outage        # stop/restart actual database and API containers
~~~
Run one exercise at a time. Close or disable automatic UI refresh when examining command-specific metrics. Expected measurements are directional, not rigid CPU/RSS numbers.

## Optional source development (macOS)
Start Compose DB then run Go backend locally with its database URL (stop Compose API/web first to avoid port conflict). Native macOS reports Go metrics but Linux-specific fields unavailable. Use Docker image for actual Linux labs.
~~~bash
docker compose stop api web
set -a; source .env; set +a
export DATABASE_URL="postgres://retail:$POSTGRES_PASSWORD@127.0.0.1:54335/retail_lab?sslmode=disable"
(cd backend && go run -buildvcs=false ./cmd/retail serve)
# another terminal:
cd frontend
npm ci
npm run dev
~~~
Use http://localhost:5179. CTRL-C both processes then make up.

## Repository structure
backend/ Go API, system implementation and bounded workloads, unit/integration tests, Linux diagnostics image. frontend/ React console and tests, Nginx. database/ SQL seed. scripts/ local automation. docs/ lab manual, RFC, ADR, architecture, troubleshooting, interview Q&A, evidence, diagrams. .github/workflows/ci.yml GitHub Actions real container tests.

## Cleanup and GitHub
~~~bash
make down           # containers and Compose network; retains data
make purge          # deletes only this lab's persistent PostgreSQL volume
~~~
Do not use global docker system prune. To reset seed data use make purge then make up. Images remain cached. Workload temp files removed on normal exit/SIGTERM. Hard kills can leave isolated temporary artifacts; see troubleshooting.

Push to a newly created empty GitHub repo:
~~~bash
git init
git add .
git commit -m "Project 07: Linux production engineering lab"
git branch -M main
git remote add origin YOUR_GITHUB_REPOSITORY_URL
git push -u origin main
~~~
Do not commit .env, actual customer data or production secrets.

## Validation scope
The native Linux Go service, real PostgreSQL and workloads were executed; see actual evidence. Container/Docker Desktop, interactive browser, Nginx container and hosted CI need to run on your machine. This is a compact single-host lab, not a production-grade HA system.
