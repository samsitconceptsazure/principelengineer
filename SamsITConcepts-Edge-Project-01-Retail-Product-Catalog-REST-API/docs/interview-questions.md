# Principal Software Engineer interview preparation

Use the actual evidence collected in this lab; describe it as a reference implementation, not a production system.

## 10 technical questions and answers

1. **Why Go and Gin for this platform capability?** Go produces compact binaries, strong typing, an effective standard library and concurrency support. Gin offers routing/middleware ergonomics. This lab deliberately keeps business models independent from HTTP and pgx. Trade-off: framework dependency and Go ecosystem learning.
2. **What makes your API maintainable?** Versioned REST paths, typed DTOs, strict decoding, a uniform error envelope, a repository interface, parameter-bound SQL and focused test suites. A new repository can be substituted without changing handlers.
3. **How do you prevent lost updates?** The client submits the previously read version. A single atomic UPDATE matches id and version and increments version. If no row matches, detect missing versus stale and return 404 or 409; reload and reconcile.
4. **Why use paise as integer?** Floating-point arithmetic can introduce rounding errors in monetary amounts. An integer minor unit is exact for INR; production multi-currency must define currency and minor-unit metadata.
5. **Why do you need DB constraints if Go validates input?** Other callers, migration scripts and concurrent writers can bypass application checks. Unique and CHECK constraints protect the invariant at the authoritative data store.
6. **What is the difference between liveness and readiness?** Liveness indicates that the process can respond, readiness verifies dependencies. During DB outage don't restart healthy API unnecessarily; return 503 for data operations and remove from serving traffic in an orchestrated environment.
7. **What does pgxpool provide and how do you size it?** Reuses DB connections, limits concurrency and manages lifecycle. Ten per process is a lab default; use workload evidence, total DB budget, query latency and pool waits before changing it.
8. **Why repeatable-read for list?** Count and items are fetched in one snapshot so their values align during concurrent changes. Offset pagination can still drift across requests; cursor pagination is efficient at scale.
9. **How do you test the service?** Table-driven validation tests, httptest with a fake repository for handler contract, integration against actual PostgreSQL including concurrent writes, frontend adapter tests, real HTTP smoke, and manual browser flow. Distinguish executed tests from unrun checks.
10. **How would you take this to production?** Establish NFRs/SLOs, OIDC/RBAC, TLS, secrets, HA DB, backup/restore, immutable container pipelines, migrations, monitoring/tracing, rate limits, audit and idempotency. Use an RFC and measured evidence; don't call the current local lab production-ready.

## 5 scenario-based questions and answers

1. **Two store users change the same product at once. How do you avoid overwrite?** Reproduce with two tabs or the integration concurrency test. Compare version atomically, return 409 to the loser, reload before retry. For cross-store offline conflicts (future), define ownership, causality and conflict policy rather than assume this version mechanism alone solves distributed sync.
2. **The UI loads but product requests fail. What is your investigation path?** Inspect Network→status and request ID; compare liveness/readiness; inspect API JSON logs, DB health, credentials, schema and pool. Restore dependency and revalidate. Document RCA. Avoid exposing raw errors to user.
3. **A create request times out and user retries. What happens?** Duplicate SKU constraint protects against duplicate SKU, but does not implement full idempotency semantics. Query by SKU to determine state; production would persist a scoped idempotency key and recorded response, with transaction boundaries.
4. **Catalog grows to a million products. How do you redesign?** Measure actual query plan, latency, offset cost, pool usage and cardinality. Use indexed search/cursor pagination; consider replicas/caching with explicit freshness and invalidation. Validate with representative load; don't claim the observed 15-row baseline extrapolates.
5. **Platform Security rejects exposing this service to stores. What do you do?** Agree requirements and threat model; add SSO/workload identity, tenant isolation, TLS, secrets rotation, roles, audit, gateway quotas and signed images. Prototype, validate in isolated environment, document trade-offs and rollout gates. The local lab is loopback-only and has no auth, so don't expose it publicly.

## Evidence to discuss
Show the version predicate, actual simultaneous update test, a failed and successful HTTP request with request ID, SQL schema, failure injection outcome, Docker build/CI logs and measured benchmark. Principal-level answer = problem → alternatives → decision → failure behavior → evidence → trade-offs, not tool names alone.
