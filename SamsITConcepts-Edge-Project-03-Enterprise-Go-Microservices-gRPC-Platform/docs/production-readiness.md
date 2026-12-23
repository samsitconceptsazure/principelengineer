# Production readiness: principal engineer checklist
POC evidence vs proposed acceptance targets (not production certification):

| Area | Target / gate | How to measure |
|---|---|---|
| Correctness | zero oversells and duplicate stock decrements | SQL invariants, randomized concurrent and lost-response tests |
| Availability | 99.5% gateway over 30-minute load test | probes and success ratio, distinguish business rejections |
| Performance | p95 order < 500 ms at 20 RPS warm laptop (illustrative) | k6/Vegeta or real harness, report hardware and p50/p95/p99 |
| Recovery | same-key convergence < 10 s after dependency healthy; active client | outage experiment, timestamps, verify stock delta |
| Pending age | alert age > 60 s (proposed) | pending table timestamp, reconciliation dashboard |
| Integrity | 100% completed orders matched to reserved rows | cross-DB reconciliation job, not cross-DB write |
| Security | scoped identity, TLS, no critical vulnerabilities | security review, token rotation, negative policy tests |
| Compatibility | old RPC consumers work for supported window | contract script and version matrix |
| Capacity | bounded CPU, memory, pools, no saturation | DB wait and connection metrics; capacity/cost testing |
| Durability | RPO ≤ 5 min, RTO ≤ 30 min (proposed) | backup/restore drill; no POC HA or measured RPO |
## Before production
- Workload identity (Kubernetes/GKE/AWS equivalents), secrets rotation and method authorization. Store/tenant isolation, separate DB roles and network policies.
- Readiness should be role-specific; liveness only process; inspect transitive dependency semantics. Configure pod termination, graceful shutdown, disruption budgets, CPU/memory requests and HPA; avoid relying on single local database.
- Outbox + reconciling worker, dead-letter process, compensation and reservation expiry policy; design edge disconnected mode with explicit inventory reconciliation, not blind offline acceptance.
- OpenTelemetry interceptors, request spans, metrics by status and latency, gateway and downstream traces; dashboards and alert runbooks. Existing slog JSON correlation is not distributed tracing. Instrument database and saturation.
- Release via additive migrations, image signing, automated tests, canary, rollback and schema verification.
- Load test a range of concurrency and hot SKU distributions; avoid copying POC thresholds as SLA.
- Document ownership: Product, Inventory, Order, Platform/SRE, Security; RFC review, threat-model signoff and on-call escalation. Include costs and capacity estimates after measurement.
