# Actual validation report
Native Linux, real Go 1.24.11 and PostgreSQL 16.16 (local disposable databases); real HTTP, no mock cloud/container deployment.
- go vet, Go race-enabled tests including seeded isolated DB passed. Auth, invalid inputs, no silent overwrites: concurrent versioned stock write produced one 200 and one 409.
- Built two static Linux/amd64 API binaries with CGO disabled and embedded versions 1.0.0 / 1.1.0. Native process replacement verified metadata and exact stock/revision persisted; rollback to 1.0.0 retained row. This is native binary replacement, not Docker image rollback.
- Real PostgreSQL application seeded 15 products. Actual PostgreSQL stop: health 200, ready/catalog 503. Actual PostgreSQL restart: 15 rows and stock/version persisted. 
- HTTP smoke confirmed authentication, three invalid/stale/unknown scenarios, optimistic concurrency and restored original test stock. Vite frontend dev server proxied real Go and PostgreSQL HTTP. 
- Actual SIGTERM on each Go binary produced graceful_shutdown and clean exit.
- Five React/Vitest tests and TypeScript/Vite production build passed.
- Static YAML, shell, Python and SVG XML validation and ZIP integrity checked.

## Not executed in this environment
Docker engine and Compose were not available: actual image construction, Nginx container runtime, Docker inspect/security/network checks, volume recreation and Docker image rollback, Scout, multi-architecture build, macOS Desktop, browser interactions and hosted GitHub Actions are not executed. Dockerfiles, Compose, CI and runnable validation scripts provided for learner execution; do not substitute simulated results. Image sizes and performance intentionally not invented. 
No real cloud resources, registry or production data. 
