# RFC-005 | Retail distributed saga
Status: accepted for local proof of concept; production approval pending.
Date: 2026-12-23

## Problem
Retail purchase spans inventory and synthetic payment. Network failure may occur after service commit but before orchestrator response. Need durable progress, correctness under retries, explicit compensation, no oversell or duplicate charge. No real money, multi-SKU or provider integration.

## Requirements
- Go REST API stable-key intent asynchronously (202), mismatch 409, durable progress.
- Inventory and Payment separate Go processes/logical DBs; no DB TX across RPC.
- Saga worker persisted state, lease, fencing, bounded retry.
- Known decline release; known fulfillment fault after charge refund then release. Unknown outcome remains pending, retries same operation.
- Unique reservation/payment/ledger, local ACID, idempotent terminal effects.
- UI history and errors, separate local bearer credentials, health and logs, repeatable CI.
- Real DB and HTTP tests, concurrency, participant outage, kill after charge and recovery.

## Alternatives
| Option | Benefits | Trade-off |
|---|---|---|
| Single DB ACID | consistency, simplicity | tight coupling; no distinct domains |
| Distributed 2PC | atomic commit with cooperating resource managers + coordinator | blocking in-doubt locks, coordination and recovery |
| Choreographed saga | independent consumers | dispersed state, ordering/observability complexity |
| Chosen: orchestration + durable SQL queue | explicit workflow, ordered compensation, clear recovery | intermediate states, coordinator/reconciliation ownership |
| Workflow engine | built-in durability, history/timers | extra runtime and operational footprint |
| Outbox/broker | asynchronous events | covered by Project 04, extra infra |

## Proposal
Local reserve, charge, confirm; compensate only known failure. Lease fences stale writes; participant APIs ensure stable key/payload and transition rules. No automatic release/refund for uncertainty. 1–5s retry delay, 3s HTTP, 8s lease, no abandonment. One store/single SKU. 2PC contrast uses manual prepared transactions in disposable DBs.
## Acceptance
8 requests / 5 units -> 5 complete, 3 reject, stock 0; normal charged/confirmed; decline zero ledger + stock restored; fulfillment fault charge/refund + stock restored; payment outage retry; SIGKILL after charge -> one charge ledger; stale lease rejected, repeated release once.
## Rollout
Product defines compensation/expiry/cancellation; Security identity/method ACL; SRE pending age, timeouts/capacity; data owners migrations/backups. Staging scoped identities, mTLS, actual provider sandbox (not included), reconciler, load/chaos/DR, canary with compatible schema. Never reverse blindly. See NFR doc; measurements correctness not SLA.
