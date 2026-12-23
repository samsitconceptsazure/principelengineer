# RFC 002 — Concurrent durable transaction engine
Status: accepted for reference lab only | Reviewers: Principal Engineer, platform, SRE, security and retail application teams

## Problem
Simultaneous synthetic POS checkout requests must not oversell scarce product stock or create duplicate ledger entries when clients retry. A per-request goroutine with unlimited concurrency and ephemeral queue can exhaust resources and lose accepted work on restart.

## Goals and non-goals
Accept 1–100 validated requests per batch; persist prior to 202; ensure stock correctness and stable replay keys; cap worker concurrency and pending backlog; support cancellation, restart, real database tests and measurable performance. Non-goals: multi-SKU atomic shopping cart, card payments, multi-tenant/store stock partitioning, distributed event broker, true offline-first sync, cloud orchestration, production security.

## Options
| Alternative | Benefit | Risk |
|---|---|---|
| Unbounded goroutines | Simple concurrency | Uncontrolled resource use, no durability |
| Channel-only worker pool | Bounded memory | Accepted work lost on crash |
| Database pending queue + bounded pool | Durability and atomic stock/ledger, modest components | Polling latency, SQL contention, admission lock |
| Kafka/NATS with transactional outbox | Scalable event-driven platform | Operational complexity and cross-system atomicity |
Chosen: database pending queue and fixed worker pool for this learning stage. Kafka/NATS and saga/outbox addressed in later projects.

## Proposed technical design
202 after admission DB transaction commits. Compare stable idempotency key payload, batch atomic insert, 429 for new requests beyond cap. Non-blocking wake and periodic scan schedule pending IDs through buffered channel. Fixed workers claim rows inside SQL transaction, lock inventory row, update stock/ledger/terminal state atomically. No in-memory authoritative status. HTTP context bounds submission; worker context independent of HTTP request. Shutdown cancels after HTTP shutdown. Status GET permits client reconciliation.

## Validation
- Eight concurrent calls with identical input return one ID.
- Twenty contenders for five units yield five completed and fifteen insufficient-stock; invalid SKU/ inactive rejected.
- Actual PostgreSQL blocked-row cancellation leaves pending and unchanged stock.
- Admission cap rollback rejects batch and key conflicts.
- Worker count/queue cap under parallel activity, race detector and Go benchmarks.
- Real HTTP smoke, UI tests, DB outage, restart recovery, reconciliation.
- Compare single SKU vs different SKUs as later capacity exercise; measure locks, P95, throughput rather than assume scaling.

## Risks and rollout
Global admission lock can bottleneck, no retry jitter/DLQ, pending rows can stick, no authentication or production HA. Mitigate via cap, deadline, documented alerting, staged local → CI → approved hardened future environment. Revert code/images to valid revision; preserve DB volume and backward-compatible schema. Do not purge as app rollback. Data correction must reconcile ledger. Reviewer signoff required for real external deployment. Proposed controls are not a compliance attestation.
