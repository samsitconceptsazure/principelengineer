# Principal Software Engineer – Edge Platform interview prep
Connect your payments/AWS/DevOps experience with hands-on Go distributed systems. Present this as a tested POC, not a production customer deployment.

## 10 technical Q&A
1. **What is a distributed transaction?** Business operation spans resource managers; local ACID doesn't span HTTP. 2PC coordinates prepare/commit, saga uses local transactions and compensations.
2. **Saga vs 2PC?** 2PC may hold in-doubt locks and requires durable global decision. Saga allows intermediate state and recovery/compensation, improving decoupling but not global atomicity.
3. **Why orchestration?** Central persisted state, explicit sequence and audit; choreography decouples via events but state/ordering scattered. Trade off coordinator vs broker.
4. **How protect inventory?** Unique reservation stable key, product row lock, conditional decrement, nonnegative CHECK. Release only reserved restores once; confirmed no extra decrement.
5. **How ensure charge idempotency?** Unique payment order key and immutable amount/decline, ledger unique (order_key,operation), local ACID. Duplicate charge returns prior state; refund once.
6. **What if RPC timeout after commit?** Unknown outcome, do not assume failure. Retry exact same step/key; participant returns committed result. Do not refund until known business failure.
7. **Why lease fencing?** SKIP LOCKED claim, short lease, conditional state/token/expiry checkpoint. A stale worker may call remote, hence idempotency also mandatory.
8. **How compensate?** Decline releases stock, known fulfillment failure after charge refunds then releases. Compensation is new business action, not automatic rollback; may fail and need retry/reconciliation.
9. **How test distributed invariants?** Real DB & HTTP, concurrent stock competition, same-key replay, negative business fault, process outage, SIGKILL post-commit, verify ledger/stock/history. Race detector only memory races.
10. **How operate in cloud?** Workload identity/mTLS, DB scoped roles, managed replicated PG, Kubernetes health/scale, timeout/circuit protection, tracing, backlog/compensation age, CI, reconciliation and restore drills.

## Five scenario questions
1. **Last five units, eight POS requests.** Row lock/constraints and unique keys, show 5/3/0; discuss per-store stock, hot-row latency and consistency.
2. **Payment declined after inventory reserve.** Durable charge declined -> release_pending -> compensated, no charge ledger, restore exactly once.
3. **Payment committed but worker crashes.** API still charge_pending, lease expires, repeat charge returns original, confirm, one ledger. Show actual SIGKILL evidence.
4. **Refund service unavailable.** Stay refund_pending, retry bounded delay and alert; do not release prematurely or mark compensated until refund and release known. Guarded operator reconciliation.
5. **Global team pushes 2PC for all retail actions.** Define business atomicity requirements, compare resource manager support, blocking/availability, saga intermediate state, durability/reconciliation; prototype both, RFC/ADR, cross-team review.

## Portfolio demonstration
Show UI and domain SQL tables. Successful order, decline and refund scenarios; compare ledger/stock. Explain actual prepared-transaction lab and why chosen saga differs. Show 8 requests/5 stock, outage recovery and post-charge crash. Discuss local-only limits, real production security/HA/reconciliation. Score 0–3 each: Go, SQL transactions, REST, saga states, compensation, idempotency, leases, 2PC, reliability, observability, security, technical design. Improve weakest three.
