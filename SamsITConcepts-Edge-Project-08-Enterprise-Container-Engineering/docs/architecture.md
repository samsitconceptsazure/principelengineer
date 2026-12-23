# Architecture and technical design
![Architecture](diagrams/02-architecture.svg)

React served by Nginx uses same-origin HTTP. Web listens 8080 in container, published 127.0.0.1:3007 only. API listens internal 8080 on frontend/data networks, raw binary in scratch. DB reachable only across internal data network at db:5432 and persists to named pgdata. API uses pgx pool max 10, connect timeout 1s, read/write SQL context 2s and readiness 1s. The API independently reports liveness; DB loss yields 503 for readiness/read/write. Nginx resolves API service name via Docker's embedded DNS with short validity so IP replacement doesn't permanently strand proxy. 
## Runtime
- API: source/test/build/runtime stages; static Go binary built with CGO_ENABLED=0, -trimpath and linker version/revision metadata. Scratch non-root numeric UID 10001, no shell, read-only filesystem, capability drop, no-new-privileges, 256MiB, one CPU, 100 PIDs. API binary is PID 1; SIGTERM handled by Go graceful shutdown with 5s drain and Compose 10s grace.
- Web: multi-stage Node build and Nginx image, non-root UID 101, custom Nginx config and tmpfs /tmp for PID/cache temporary directories (32MiB), read-only root, 128MiB, half CPU, 100 PIDs. No host Docker socket or host filesystem mounts.
- PostgreSQL: stock/control data on named volume; SQL init mount read-only, runs on first initialization. PostgreSQL base image entrypoint needs its normal writable operational state; not represented as scratch/non-root hardened API.
- Lab-only builder integration profile runs Go race tests on isolated DB then removes test DB. Optional network debug profiles on one network each. No privileged debug.

## Data and API
Product SKU PK, name/category, positive price_minor INR, stock 0–1000000, version positive bigint, updated_at. 15 deterministic synthetic rows.
PATCH /api/v1/products/{sku}/stock is absolute stock assignment with expected version. SQL update atomically changes stock and increments version where SKU and version match. If zero affected check existence => 404 or 409. Concurrent writes to same version allow one winner. On network/DB ambiguity return 503 and refresh before retrying. Not a full inventory reservation, authorization-by-role or order transaction. All business and build info endpoints bearer-protected. 
Build version/revision from linker flags; OS, target arch, UID, PID, hostname, uptime and DB pool counters reflect current process. Source revision provided by caller; it is not cryptographic provenance. 
OpenAPI contract covers all methods. Structured logs include request ID, route, HTTP status, duration. No centralized metrics or traces; request ID correlates request log. 
## Release
Image tags chosen by API_VERSION. Build 1.1.0 from same source then recreate one API container, verify version and exact same persisted data, return to original tag. Tags mutable locally; a real pipeline should pin digests, compatibility-test schema and promote signed artifact. Single replica, availability gap tolerated.
