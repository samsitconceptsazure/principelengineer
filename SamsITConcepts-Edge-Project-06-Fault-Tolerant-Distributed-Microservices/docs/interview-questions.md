# Principal Engineer interview preparation

## Technical questions and model answers
1. **Why is the timeout shorter than the request deadline?** An attempt has a 400ms cap to preserve time for retries. A 1600ms budget covers the entire dependency call; the parent 5s context and cancellation bound fan-out. Measure actual end-to-end latency, not timeout alone.
2. **When do you retry?** Only safe/idempotent operations for classified transient transport/timeouts and 502/503/504; maximum three with jitter. Nonretryable 400/429 and malformed responses don't retry under this specific policy. Writes need idempotency and outcome reconciliation.
3. **How do circuit breakers prevent amplification?** Three logical failures open the circuit, fast reject subsequent calls, and after cooldown admit a single half-open probe. Count logical requests, not attempts. One successful or reachable non-breaker-failing probe closes.
4. **Why use a bulkhead as well?** Circuit detection is reactive; concurrency slots protect capacity from the first slow call. Separate four-slot pools contain each domain, rejecting rather than queueing.
5. **What if old concurrent results arrive after open?** A generation token fences state changes, so an old success cannot close an already-open circuit. Metrics can still reflect completed work.
6. **Explain graceful degradation.** Optional validated cache with bounded age, explicit stale labels, null unknown. Essential catalog failure returns 503. Quote requires live sources and does not promise reserved inventory.
7. **What is the cost of fan-out?** Latency roughly max of concurrent children plus aggregation, but the probability of all-live success falls with more dependencies. Bound concurrency across requests; avoid repeated fan-out on hot paths.
8. **How are readiness and capability different?** Gateway readiness means it can answer; domain readiness checks DB/table. Faulty calls may still occur. Measure live/degraded results and synthetic transactions separately.
9. **How would you operate at 10,000 stores?** Use store-specific identity, local durable snapshot/versioning, fleet config and staged rollout, bounded upstream communication, observability buffering, capacity model and security review. Treat offline order writes separately with saga/idempotency.
10. **Why not simply install a service mesh?** A mesh standardizes transport timeout/retry/metrics, but business fallback and consistency still live in the application. Avoid layered retry storms.
11. **How do you handle PostgreSQL failure?** Bound pool acquisition/query with context; distinguish DB readiness from network failure. This instance is shared, a common fate. Production isolate service DB ownership and failure domains, prove restore.
12. **What would you change for Kubernetes?** Resource requests/limits and HPA based on measured saturation, probes scoped to own ability, PDB/rolling upgrades, network policies, workload identity, workload-level + service telemetry, topology and per-replica policy analysis.
13. **How do you measure reliability?** Define success by business capability. Separate full/live, degraded and rejected traffic, record p50/p95/p99 and errors; use SLO burn alerts. Last-latency gauge alone is not a histogram.
14. **Why not cache the catalog too?** Product policy treats catalog essential; cached products may be withdrawn. A future signed/versioned catalog with explicit offline rules could change that decision through RFC.
15. **What happens when all dependencies are stale?** Catalog essential means no list if not live. If optional only fail, cached values expire to unknown; quote refuses any missing live dependency.

## Scenario exercises
- Inventory latency suddenly rises to seconds: show Lab 26 evidence, inspect timeout and retry counters, confirm healthy domains still serve; fix upstream and verify half-open. Propose capacity plan.
- Black Friday burst: isolate saturated domain via in-flight/reject metrics. Scale only after DB limits and retry amplification analysis; apply ingress backpressure, tune pool and SLO.
- Store loses WAN for hours: identify current 60-second cache as insufficient. Define durable snapshots, sync version and expiry, conflict policies; don't sell with unconfirmed stock under current rules.
- Pricing service deploy serves invalid JSON: fail validation, don't poison cache, rollback and add contract tests, schema versioning and compatibility canary.
- Two gateway replicas show different circuit states: expected per-process observations; aggregate counters and monitor distribution. Decide whether shared state adds more risk than value.
- Security team rejects lab token endpoint: remove/disable for production, prove controls inaccessible, replace drills with environment-scoped chaos tooling using RBAC.

## STAR outline for Sam
Situation: dependency failures in an edge retail read path. Task: protect responsiveness without pretending stale inventory is valid. Action: separate required/optional contracts, implement bounded retry/deadline, independent bulkhead/circuit, cache policy and evidence-based fault drills. Result: use only your measured lab evidence (native test ~1.48s, peak 4 in-flight, 12 rejections, recovered actual processes), not invented production impact. Relate incident leadership and AWS/DevOps background to platform design and SRE collaboration.
