# Production readiness, NFRs and runbooks

## Gate checklist

| Control | Lab status | Production work |
|---|---|---|
| Reproducible application, database and tests | Implemented | Verify Docker on real target and CI |
| Backward-compatible versioned API | /api/v1 and OpenAPI | Contract tests with consumer teams, deprecation policy |
| Concurrent writes | Atomic version check; integration test | Extend idempotency and audit |
| Health and timeouts | Implemented | Orchestrator probes and dependency monitoring |
| Security | Local training controls | OIDC/RBAC, TLS, secrets manager, least privilege, scanning and policy |
| Availability | Single local DB and API | Multi-zone HA, load balancer, replicas, DR |
| Data governance | Synthetic data only | Retention, immutable audit, soft-delete strategy |
| Performance | Benchmark procedure | Profile with representative cardinality/concurrency, capacity model |
| Observability | Structured logs + request ID | Metrics, traces, RED alerts, SLO dashboard |
| Release | CI configuration, Compose | Promotion, GitOps, signed digests, rollback strategy |
| Operational ownership | Runbooks below | On-call, escalation, escalation contacts, incident training |

## Proposed indicators and targets (not measured/contractual)
- Availability SLI = successful eligible catalog GET/PUT requests / eligible catalog requests; distinguish client errors and expected conflicts; target 99.9% for future production only. A 30-day 99.9% service time budget is 43.2 minutes if defined as uptime, not request-based error budget.
- Latency SLI: successful request P95, target ≤200 ms for local lightweight reads as a learning objective; benchmark actual environment.
- Correctness: zero accepted stale updates; data constraints must always hold.
- Example alerts in future metrics stack: high 5xx, increased P95, pool saturation, DB availability.
- SLA: none for lab. RPO/RTO: no guaranteed target; backup/restore demonstration only.

## Capacity and benchmark procedure
Run scripts/benchmark.py on the isolated localhost stack. Record hardware, DB row count, worker count, duration, RPS, p50/p95 and errors. Compare before/after changes with identical dataset/config. One Go API pool allows max 10 DB connections; N replicas may require N×10 max plus other clients. Measure DB connection wait; do not increase pool or replicas blindly. Large catalogs may need cursor pagination, indexed normalized searches (or pg_trgm), read replicas only when consistency permits and bounded caching.

## Runbook: API unhealthy
1. curl /healthz and /readyz separately; locate request ID.
2. docker compose ps and logs api, db; inspect DB health, disk and configuration (avoid revealing secrets).
3. If DB stopped, start db and poll /readyz; API pool reconnects on demand.
4. Retry list and smoke test. Do not restart everything first without evidence.
5. If missing schema, make reseed (lab only). If password mismatch, verify .env and existing database volume credential.
6. Record incident timeline and prevention. Escalate unresolved errors.

## Runbook: 409 version conflict
Reload current product, compare fields, ask user to reapply intended change. No blind retry. 409 duplicate SKU means find existing product and reconcile intent.

## Runbook: backup
`docker compose exec -T db pg_dump -U catalog -d catalog > artifacts/catalog-backup.sql` after mkdir. Test restore to a separate disposable database; verify schema and row count. Never purge an existing volume to restore without explicit user decision.

## RCA practice
Event: intentional DB outage during Lab 04. Impact: catalog data operations return 503; process remains alive. Detection: readiness, 503 logs with request IDs. Mitigation: start DB, verify readiness. Root cause: deliberate local failure injection. Prevent: monitoring, HA for future and recovery runbook. Attach measurements and owner/target date; do not invent outage history.

## Non-production boundary
No external cloud resources, Kubernetes, payment, production auth, multi-store sync or guaranteed SLA. No public exposure. Local pseudonymous synthetic data only.
