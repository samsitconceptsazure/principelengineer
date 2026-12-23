# SamsITConcepts Edge Platform — Project 09
## Distributed Application Networking
Hands-on retail networking platform for Principal Software Engineer / Edge Platform interview preparation. Original training application, not an NCR Voyix product.

![Architecture](docs/diagrams/02-architecture.svg)

A React dashboard queries a Go gateway, which routes safe reads over verified TLS to two catalog replicas backed by real PostgreSQL. Observe DNS, TCP, TLS, HTTP readiness, round-robin distribution, bounded failover, actual replica/network disconnect and database outage. A three-network Compose topology isolates the database; only web publishes loopback ports.

| Lab | Skill | Approx. duration |
|---|---|---|
| 41 | TCP/IP, Docker bridge networking, DNS and service discovery | 60 min |
| 42 | L4 vs L7, REST routing and load balancing | 60–75 min |
| 43 | TLS trust, SAN/SNI, certificate failures | 60–75 min |
| 44 | Network segmentation, partition and failover | 75–90 min |
| 45 | End-to-end production troubleshooting, recovery and CI | 75–90 min |

[Five labs](docs/lab-manual.md) · [Architecture](docs/architecture.md) · [RFC](docs/RFC.md) · [ADR](docs/ADR.md) · [Test scenarios](docs/test-scenarios.md) · [Troubleshooting](docs/troubleshooting.md) · [Interview prep](docs/interview-preparation.md) · [Validation](docs/validation-report.md)

## macOS setup (Intel or Apple Silicon)
Install Docker Desktop for Mac, launch it and wait for Linux container engine. Install Homebrew if needed from https://brew.sh, then:
~~~bash
brew install go node python openssl@3
export PATH="$(brew --prefix openssl@3)/bin:$PATH"
docker version
docker compose version
docker buildx version
go version
node --version
openssl version
~~~
Use Docker Compose v2 with up --wait and BuildKit, Go 1.24.11+ compatible, Node 22, Python 3.9+, OpenSSL 3. Allow about 4–5 GB Docker RAM and 8 GB disk; first builds pull images/packages/modules. Host race test on Mac may require Xcode command line tools. Linux diagnostic commands execute inside Docker Desktop's Linux VM, not macOS host. No cloud account or production network required.

Extract ZIP and cd into folder containing compose.yaml:
~~~bash
cp .env.example .env
chmod +x scripts/*.sh scripts/*.py
make up
make validate
~~~
Certs generated locally automatically (30-day CA, 14-day leaf certificates). No private key in ZIP, no global CA trust needed. Open [http://localhost:3008](http://localhost:3008) and enter API_TOKEN from .env (default edge-p09-local-demo-token). HTTPS local test at https://localhost:3449 uses private lab CA: use curl --cacert certs/ca.crt. Browser may warn because CA not trusted; use HTTP UI on loopback for core lab. Do not disable TLS verification or install a globally trusted lab CA. Both ports intentionally exist to compare behavior. Browser → web HTTPS is separate from gateway → catalog verified TLS; web → gateway and catalog → DB are isolated plaintext in this lab.

## Endpoints
| Component | Address |
|---|---|
| React/Nginx HTTP | http://localhost:3008 |
| React/Nginx HTTPS | https://localhost:3449 |
| Gateway | internal gateway:8080 only |
| Catalog A, B | internal catalog-a:8443 and catalog-b:8443 (TLS) |
| PostgreSQL | internal db:5432 only |
| Optional Vite development | localhost:5181 (native gateway on localhost:8080) |

## Commands
~~~bash
make test          # host Go vet/race and React tests/build
make integration   # disposable seeded DB and Go race in test builder
make validate      # real HTTP + CA-verified HTTPS smoke
make network       # actual DNS, TCP, TLS and Docker inspect
make tls           # verified name success and hostname mismatch failure
make partition     # disconnect one replica from service network; restore via recreate
make failover      # real stop A, stop B, restart replicas, stop/restart DB
~~~
Run serially, no background UI polling or concurrent experiments. Catalog is read-only synthetic 15-product data; no transaction/checkout. Round robin is per gateway and starts alternate targets; each request has at most two attempts; HTTPS server identity is CA- and hostname-verified, internal bearer distinguishes API clients. Never send bearer over exposed remote HTTP. This is single-host reference lab, not HA or production security.

## Repository
backend/ Go gateway/catalog, TLS probes, tests, scratch runtime. frontend/ React TypeScript console/Nginx. toolbox/ optional diagnostic image. database/ seed SQL. scripts/ certificates, deployment, test/diagnostic/outage/partition/recovery, cleanup. docs/ lab manual, 10 .mmd + 10 .svg (no DOT), RFC, ADRs, OpenAPI, interview and validation evidence. .github/workflows/ CI.

## Cleanup and certificate rotation
~~~bash
make down          # stop containers/networks, keep pgdata and local certs
make purge         # intentionally delete this project's pgdata
~~~
After stopping stack, rotate only lab certificates via ./scripts/certs.sh --rotate then make up. To remove lab certificates entirely after down, remove local project certs/ (contains private CA and leaf keys). Do not delete unrelated certificates or volumes. .env, certs/, artifacts/, node_modules/ excluded from Git. Images remain cached; avoid global docker prune. 
If Docker reports a missing bind file, make certs first. Demo password URL-safe; existing PG volume retains original password.

## GitHub
~~~bash
git init
git add .
git commit -m "Project 09: distributed application networking"
git branch -M main
git remote add origin YOUR_GITHUB_REPOSITORY_URL
git push -u origin main
~~~
Create empty repository first, do not commit generated certs or secrets. Check Actions after push. See validation-report.md for actual native checks and unexecuted Compose-specific tests.
