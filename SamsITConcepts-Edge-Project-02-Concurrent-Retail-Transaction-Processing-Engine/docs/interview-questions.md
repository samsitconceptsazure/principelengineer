# Principal Software Engineer – Edge Platform interview preparation

## 10 technical questions with answers
1. **What is a goroutine, and why not start one per request?** Lightweight execution managed by Go runtime. Unbounded work still consumes memory, CPU and DB connections. Fixed worker count and bounded channel make pressure visible; database stores backlog.
2. **Buffered vs unbuffered channels?** Unbuffered send synchronizes with a receiver; buffered send can proceed until capacity fills. Choose bounded buffer to absorb small bursts, not as durability. The demo compares 0 vs 4 and cancellation.
3. **How does select work?** Select chooses a ready channel operation; default allows non-blocking enqueue/wake, context channel signals cancellation, ticker ensures recovery even if hint coalesces.
4. **Why both mutex and WaitGroup?** Mutex serializes shared map/metrics access. WaitGroup joins worker goroutines at shutdown; Add before launching. Dispatcher owns channel close; no worker closes it.
5. **What prevents overselling across process boundaries?** PostgreSQL locks inventory row FOR UPDATE inside transaction, checks stock and atomically deducts with ledger and terminal decision. Local mutex alone does not protect multiple processes.
6. **How does idempotency work?** Unique immutable request key plus payload comparison; same payload returns stored row ID/status, mismatch 409. Claim uses pending status and ledger unique PK, so repeated attempt cannot book twice. Not global exactly-once or payment idempotency.
7. **Why 202 instead of 200 successful sale?** Acceptance occurs when queue row is committed, independent of eventual business decision. Client polls by key. Unknown/inactive/insufficient become terminal rejected.
8. **What happens when a job times out?** Context cancels DB operation, rollback uncommitted work; pending row recovered by scan. Commit acknowledgment may be ambiguous; query terminal state and retry same key. Do not drop accepted work.
9. **How is overload handled?** Fixed workers/queue, pending admission cap with serialized advisory lock, 429 Retry-After; retry same keys after backoff. Global cap is conservative and local lab choice. Poison jobs need bounded retry/DLQ in production.
10. **What do Go race detector and pprof show?** Race detector reports unsynchronized memory access on exercised paths, not SQL transaction correctness. CPU/heap pprof shows hotspots/allocation profiles. Compare real throughput, lock waits and latency before tuning.

## 5 scenario-based questions and answers
1. **20 POS terminals compete for 5 units.** Use test with exact 20 keys and real DB. Only 5 successes, 15 insufficient_stock, stock 0, 5 ledger rows. Show row-lock implementation and invariants, not simulated output. A multi-line cart needs ordered locking and transactional reservation.
2. **API timed out after submit. What should client do?** Query by key or replay same key and same payload. If commit succeeded existing row returns; if rollback, insert once. New keys create new business intent and can duplicate.
3. **Worker process killed during stock update.** PostgreSQL transaction rollback unless committed; ledger/inventory/status atomic. Restart polls pending; committed transactions stay terminal. No strict FIFO. If external payment was involved use idempotency/outbox/saga, not assume DB transaction extends externally.
4. **Adding 8 workers slows throughput.** Inspect DB pool waits and pg_stat_activity lock events, hot SKUs, CPU pprof, admission lock and queue age. Benchmark same workload/config; consider per-SKU partitioning, avoid overprovisioning, test correctness and latency.
5. **Platform needs 1,000 disconnected stores.** Keep stable transaction IDs and local durable store queue; add outbox and sync, per-store inventory ownership, conflict/reconciliation, partitioned broker, security/mTLS, observability and controlled fleet deployment. Project 02 intentionally has shared DB and online local scope; explain what needs redesign.

Answer framework: problem → architecture alternatives → concurrency semantics → failure evidence → measured trade-offs → production controls. Show actual Go tests, PostgreSQL invariants and pprof, not only deployment.
