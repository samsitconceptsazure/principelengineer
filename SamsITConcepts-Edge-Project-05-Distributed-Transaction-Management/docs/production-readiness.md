# Production readiness / NFR checklist
Proposed targets (NOT measured SLAs), to review with Product/SRE/Security:

| Area | Proposed target | Measurement |
|---|---|---|
| Correctness | 0 negative stock/duplicate ledger, no completed with mismatched participants | DB invariant, reconciliation and race/failure tests |
| Acceptance availability | ≥99.5% over 30-min run | HTTP acceptance ratio, separate business outcome |
| Acceptance latency | p95 <200ms at 20 RPS warm DB | load test on documented hardware |
| Completion | p95 <2s normal path excluding injected failures | created-to-updated, step latency |
| Recovery | pending resumes within 15s of participant restoration (at defined load) | actual fault drills, lease/retry history |
| Compensation | alert any refund/release >60s (proposed) | pending age, ledger, participant reconciliation |
| Durability | proposed RPO ≤5min, RTO ≤30min | backup and coordinated restore drill |
| Security | scoped identity, encrypted traffic, no critical vulnerabilities | audit/penetration/scan |

## Gates
- Isolate database roles, independent instances when justified; controlled migrations, restore all domains consistently, reconcile ledger/inventory before resuming.
- Define business compensation vs cancellation, reservation expiration, external payment provider idempotency horizon, refund rules, operator permissions and auditable reconciliation. Never force compensate unknown outcomes.
- Introduce guarded repair states/workflow engine or outbox/choreography if throughput, retry and audit requirements justify. Alert aged pending, repeated 409, unusual lease expiry, missing confirmations; bounded backoff/jitter and dependency protection.
- Kubernetes GKE/EKS: deployments, health, pod disruption budget, network policies, identity, HPA based on backlog age and DB saturation, rolling upgrade compatibility. Shared host not HA.
- OpenTelemetry traces across API/worker/participants, latency histograms, retry/lease counts, compensation age and stock/ledger reconciler. Existing slog request IDs not tracing backend.
- Capacity test SKU hot-row contention, worker count, DB pool, connection and lock wait; estimate cost from measured throughput. Test recovery under partitions, response loss, lease overlap, long worker stall. 
- Principal engineer review RFC, ADRs, stakeholder alignment, mentorship, operational ownership, security signoff, staged rollout and rollback on compatible schemas. No performance, cloud or production SLA measured here.
