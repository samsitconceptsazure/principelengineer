# RFC-006 | Resilience policy for retail edge browsing
**Status:** proposed reference design; prototype implemented. **Reviewers:** Platform, application, SRE, security, product. **Decision scope:** retrieval and read-only quote, not write orchestration.

## Problem
At a retail edge installation one slow or disconnected product dependency can consume request workers and induce cascading failure. Users need honest browsing during intermittent upstream loss while never treating uncertain stock/price as a confirmed quote.

## Requirements and acceptance
Bound tail latency under a 1.3s delay (lab threshold 2.5s), prevent unbounded work, stop repeated requests after 3 logical transient failures, recover automatically after cooldown and one probe, mark stale snapshots with age, expire them into unknown, return 503 for missing essential catalog or unavailable live quote. Enforce separate fault authorization, structured logs and per-domain metrics. Demonstrate with real process stops and concurrency; evidence in validation-report.md. Production SLOs require distinct load and field trials.

## Alternatives
1. No retry, fail fast: simple, lower load, poor transient recovery.
2. Retries without breaker: transient recovery, retry amplification during sustained outage.
3. Chosen: bounded retry + independent breaker and bulkhead + explicit cache semantics. Complexity and in-process state are accepted for this lab.
4. Mesh-managed transport policy: standardization, but application still owns business fallback; avoid duplicate retries.
5. Offline local durable snapshot: improves restarts/offline access, requires versioning and freshness contract; future RFC.

## Rollout
Ship prototype to local test; review policies with client teams; deploy in a non-production edge ring with fault controls disabled; canary traffic with telemetry; tune thresholds from observed p95/p99 under failure; progressively expand. Verify real quote eligibility and stale age. Roll back by reverting image/config if latency/error budgets or correctness degrade; do not remove live quote guard.

## Open questions
Service identity/mTLS, store-specific cache partitioning, signed snapshot persistence, multi-replica breakers and fleet-wide retry coordination, versioned APIs, independent DB failure domains, explicit SLO and error budgets.
