# Validation report
**Executed using native binaries and real loopback HTTP** (no simulated deployment).
- Go 1.24.11, PostgreSQL 16.16, seeded real database roles. Go vet, unit tests, build, race-enabled integration tests with separate disposable test databases.
- Real HTTP gateway + catalog/inventory/pricing processes and 3 service DBs: 11 products, valid/invalid quotes, authentication, no stock mutation.
- 503 twice then recovery, two retries; 400 and malformed no retry.
- 1300ms downstream delay, three timeouts, 1.479s observed response; pricing/catalog remained live. Live quote refused stale stock.
- 16 actual concurrent HTTP requests, Inventory peak in-flight 4 and 12 bulkhead rejections; some requests retained healthy catalog/pricing.
- Three failed logical requests with nine attempts opened circuit; next call had zero additional attempts, recovery passed via half-open probe.
- Actual Inventory process stopped, stale browse and quote 503; accelerated TTL expired and stock became null; restarted and recovered. Actual Catalog process stopped, returned 503 with no fabricated list; recovered.
- Authenticated metrics returned state 0 after recovery. React Vitest 5 tests passed; TypeScript/Vite production build passed; actual Vite dev server served root and proxied authenticated Go catalog.
- Native outage shortened breaker to 2500ms and TTL to 4500ms (defaults 5000/60000). Numbers are local observations, not production performance guarantees.

**Not executed:** Docker Compose build/start/stop/cleanup, Nginx proxy container, interactive browser GUI, remote GitHub CI, cloud or Kubernetes. Docker engine unavailable in generation environment. Provided Compose and scripts for the user's macOS Docker Desktop. Static YAML/script checks performed, not equivalent to runtime validation. This project does not assume independent physical DBs or real orders/payments.

Evidence files are actual command outputs; no user data. Repeat make test, integration, validate, faults and outage on your macOS installation, then update results.
