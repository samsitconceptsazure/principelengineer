# Production readiness and NFR review
This is a POC. All values below are proposed learning targets, not measured SLAs.

| Area | Proposed acceptance | Evidence / instrumentation |
|---|---|---|
| Correctness | 0 negative stock and duplicate business effects | DB invariant, race/duplicate, failure injection |
| Acceptance availability | ≥99.5% in 30-minute load run | API availability/HTTP 5xx, separate 202 acceptance vs actual completion |
| Acceptance latency | p95 < 200 ms at 20 RPS warm DB | load harness, p50/p95/p99, CPU/memory |
| Completion latency | p95 < 2s under normal load (exclude faults) | measure created_at to updated_at; track queue time separately |
| Backlog recovery | oldest queued age < 30s after healthy broker at tested workload | published_at lag, consumer NumPending, ack pending, queued age |
| DLQ | alert any new exhaustions; replay approval | dead letter reason, delivery count, operator audit |
| Retention | no event unintentionally expired | stream age/cap alerts, reconcile queued orders with consumed IDs |
| DB durability | proposed RPO ≤5min, RTO ≤30min | actual backup restore and failover drills |
| Security | no public exposure, scoped identities, no critical vulns | mTLS/OIDC, broker ACL, scanning, penetration tests |

## Production engineering checklist
- Scale API/publisher/worker independently. Worker pull concurrency should respect DB pool and hot SKU locks; autoscale on backlog age and lag rather than solely CPU. SKIP LOCKED works for multiple publishers; consider leasing/CDC to reduce lock time over broker calls.
- High availability: NATS clustered replicated stream and consumers (quorum), resilient disk, managed replicated PG, backups/PITR, verify recovery consistency between DB and broker.
- Reconciliation: queued orders with published events but no inbox older than threshold, outbox stale, DLQ counts; alert before max age/bytes. Replay policy, backoff+jitter, explicit operator roles. Event retention not proof of eternal delivery.
- Observability: OpenTelemetry context propagation, spans across HTTP/outbox/publish/consume, histograms for acceptance/completion, lag, redelivery, DLQ and DB locks. Current slog and request IDs only; no Prometheus/Grafana installed.
- Edge constraints: disconnected stores need local persistent acceptance authority and contract for sync/ordering and conflict resolution. This POC still requires local PG/API available. Store/tenant-scoped identities and event keys, global reconciliation.
- CI/CD: test older event consumers against additive contract, use schema registry compatibility, signed images, canary and rollback with migration gates; no destructive replay.
- Capacity/cost: measure storage, messages and retention under actual throughput; monitor DB IO vs broker caps; choose GCP Pub/Sub, MSK/Kafka or managed NATS by actual requirements. Kubernetes readiness/liveness/startup and PodDisruptionBudget, workload identity and network policy required.
- Principal engineer: document RFC, stakeholders, ownership, runbooks, mentoring, SRE review and cost estimate before production.
