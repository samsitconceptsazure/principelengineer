# Distributed transaction architecture
## Problem
A synthetic retail order reserves stock, charges synthetic payment, and confirms inventory. Partial failure must not leave duplicate charges or leaked reservations. Separate domains own logical PostgreSQL databases and distinct Go HTTP processes. API stores durable intent, worker advances asynchronously; no distributed SQL transaction spans service calls.

![Business](diagrams/01-business.svg)
![Architecture](diagrams/02-architecture.svg)
![States](diagrams/03-states.svg)
![Local ACID](diagrams/04-local-transactions.svg)
![Success sequence](diagrams/05-sequence.svg)
![Data](diagrams/06-data.svg)
![Compensation](diagrams/07-compensation.svg)
![Lease recovery](diagrams/08-recovery.svg)
![Deployment](diagrams/09-deployment.svg)
![2PC](diagrams/10-two-phase.svg)

Ten Mermaid sources and rendered SVGs; Graphviz source for flowcharts, direct SVG lifelines for sequence.

| Domain | Tables | Authority |
|---|---|---|
| Orders | sagas, saga_history | immutable stable key, scenario, quote, durable step/lease/history |
| Inventory | products, reservations | stock, price at reserve, reservation and confirmation/release |
| Payments | payments, ledger | synthetic charge/decline/refund, unique (order_key,operation) |
| API | no separate data | HTTP auth, queries, details with live participant reads |
| Worker | orders DB + HTTP | orchestration, bounded step retry, compensation |
| Web | no persistent data | same-origin React dashboard |

One PostgreSQL instance, three logical DBs, same lab owner, no cross-DB joins. Distinct processes and real HTTP boundaries; shared host is not independent failure/security domain. Participant operations protected by separate internal local token. All published ports loopback; plaintext transport; no real money.

## State machine
- reserve_pending -> charge_pending after atomic reserve, decrement stock + unique key + quote. Unknown/inactive/insufficient -> rejected (no payment).
- charge_pending -> confirm_pending after successful synthetic charge. Known decline -> release_pending. Fulfillment-failure scenario injects deterministic fault immediately after charge and before confirm -> refund_pending.
- confirm_pending -> completed after reservation confirmed. Confirmation has no second decrement. Timeout stays confirm_pending; do not refund or release an uncertain confirmation.
- refund_pending -> release_pending after refund, then release_pending -> compensated when stock restored. Charge/refund unique ledger rows; no charge for decline. No automatic release of confirmed item.
- Infrastructure failure or unexpected response/conflict stays current step: bounded HTTP timeout 3s, capped retry delay 1–5s. No automatic abandonment or terminalization of uncertainty; alert/operate on prolonged errors.
- Compensated != completed. Compensation is a business operation, not SQL rollback across domains. Amount is original quote even if refunded/declined; payment state explains it.

## Local transactions and idempotency
Stable API order key + immutable normalized SKU, quantity, scenario; replay returns same order (202 pending, 200 terminal); changed input 409. Reserve serializes on unique key and locks product row before check/decrement. Confirm/release lock reservation; release only reserved, restores exactly quantity once. Confirmed cannot release. Payment Charge unique key plus charge ledger row in one transaction, same amount/decline required. Refund locks payment and writes single refund row. Declined never charged, refunded never charged again.

## Leases and retry
Worker polls durable sagas by next_attempt_at, FOR UPDATE SKIP LOCKED claim, commits lease token + 8s expiry, records attempt. No DB lock held during 3s HTTP call. Transition/update and history same transaction conditional on state, token and unexpired lease. Stale worker cannot write coordinator state. Participant services independently rely on immutable idempotent keys and terminal-state checks (not fencing tokens). Worker crash after real remote commit before checkpoint -> new lease owner repeats same operation. Crash-* key pause after successful charge response and before transition only when explicitly enabled. Retry uses same key, history claims/retry/transition. No retry limit, repair endpoint, automatic reconciliation; production needs alerts/guarded reconciliation.

## 2PC contrast
Lab21 script enables max_prepared_transactions=8, uses two disposable DBs. Manually prepare both, inspect pg_prepared_xacts, commit decision or rollback on failed vote. Actual prepared transactions on same instance, not a durable distributed coordinator guaranteeing recovery from partial decision delivery. Saga does not use prepared transactions. Never leave prepared transactions open; exit trap cleans demo GIDs/DBs. Real 2PC requires durable decisions and in-doubt recovery; may block. Saga avoids persistent remote locks but exposes intermediate state.

## Scope and limits
No real financial settlement, multi-SKU, partial refund, expiration, exactly-once networking, broker/outbox (Project 04 covers), HA/TLS/tenant isolation. Durable DB polling is workflow queue. Quote fixed at reserve. API details not consistent cross-domain snapshot; unavailable and absent distinct. API readiness checks order schema only, not all participants. Slog correlation IDs, not distributed tracing.
