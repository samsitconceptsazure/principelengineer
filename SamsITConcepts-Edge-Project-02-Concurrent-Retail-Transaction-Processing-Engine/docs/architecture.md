# Transaction engine architecture

## Business scope
Retail terminals submit single-SKU synthetic transactions. A batch is atomic only for admission (all new requests persist or none). Each accepted transaction independently succeeds or rejects; a batch is not one business sale. Store IDs label transactions but do not partition stock. Product catalog Project 01 has compatible SKU/price conventions but its separate database is not accessed; integration/sync occurs in later projects. No real payment processing or POS data.

| View | Rendered SVG | Editable Mermaid |
|---|---|---|
| Business context | [SVG](diagrams/01-business.svg) | [MMD](diagrams/01-business.mmd) |
| High-level architecture | [SVG](diagrams/02-high-level.svg) | [MMD](diagrams/02-high-level.mmd) |
| Goroutines/channel worker pool | [SVG](diagrams/03-worker-pool.svg) | [MMD](diagrams/03-worker-pool.mmd) |
| Admission/backpressure | [SVG](diagrams/04-admission.svg) | [MMD](diagrams/04-admission.mmd) |
| Transaction sequence | [SVG](diagrams/05-sequence.svg) | [MMD](diagrams/05-sequence.mmd) |
| Data model | [SVG](diagrams/06-data-model.svg) | [MMD](diagrams/06-data-model.mmd) |
| Network topology | [SVG](diagrams/07-network.svg) | [MMD](diagrams/07-network.mmd) |
| Security | [SVG](diagrams/08-security.svg) | [MMD](diagrams/08-security.mmd) |
| Build/deployment | [SVG](diagrams/09-deployment.svg) | [MMD](diagrams/09-deployment.mmd) |
| Failure and recovery | [SVG](diagrams/10-recovery.svg) | [MMD](diagrams/10-recovery.mmd) |

SVGs and Mermaid are corresponding diagram definitions (Graphviz-rendered graphs and dedicated sequence diagram). Regenerate using Python and Graphviz: python3 scripts/generate-diagrams.py.

## Implementation
- React submits stable keys and polls summary, inventory and journal. Nginx serves assets and proxies same origin /api or /readyz. Native Vite uses equivalent proxy.
- Go standard net/http uses route patterns, bounded body, strict decoder, structured logs and deadlines. Repository interface permits handler and pool unit tests with fakes; actual app uses PostgreSQL. Separate optional loopback pprof.
- Submit transaction validates 1–100 unique inputs then obtains transaction-scoped advisory lock. It counts pending rows, inserts missing keys with ON CONFLICT DO NOTHING, compares existing immutable key payloads, enforces admission cap and commits. Concurrent worker completions can reduce actual pending during admission, so cap check is conservative. Existing same-key replay is allowed even if cap full. No public enqueue bypass.
- Dispatcher periodically reads pending IDs and fills bounded buffered channel non-blockingly. Wake is a buffered single-slot hint. Mutex protects scheduled map and counters; IDs scheduled per process at most queue + workers. Scan races can enqueue already-terminal IDs; SQL claim makes that harmless, counted as no_claim.
- Fixed worker goroutines (default four); each receives ID, sets timeout and attempts transaction. SELECT pending row FOR UPDATE SKIP LOCKED; if no row, no effect. Lock inventory SKU FOR UPDATE, read price and stock, decide. Success: decrement stock, insert unique ledger transaction_id, mark completed, commit atomically. Rejected: reason, finished timestamp, no stock or ledger. No external side effects. Locking per SKU serializes conflicting inventory writes. Processing order is not guaranteed.
- PostgreSQL lock is durable authority **while the SQL transaction exists**. A worker crash/timeout rolls back uncommitted changes so pending remains. On commit-ack ambiguity, retry SQL claim finds terminal state or pending; replay keys resolve client uncertainty. Queued memory is never authoritative.
- Shutdown stops accepting HTTP, waits bounded 12s for HTTP handlers, cancels worker contexts, closes channel once (dispatcher owns it), waits for worker WaitGroup, then closes DB pool. No unbounded drain. On next process restart poll resumes pending.
- Inventory list limited to 1000; transaction pages max 100, offset max 1M; summary uses aggregate over lab-sized table.

## Data invariants and state machine
pending → completed or rejected, terminal immutable through API. Unique request key maps to original SKU, qty, store. Successful total = quantity × price snapshot in integer INR paise; ledger unique by transaction ID. No negative quantity/stock. Unknown SKU is intentionally permitted in accepted transaction row to allow a business rejection. Inventory has no write API; seed insert only. There is no general ledger tamper-proof mechanism; direct privileged SQL is out of application guarantee.

## Concurrency, failure, operational trade-offs
The mutex only protects Go memory. DB transaction and row lock protect stock across process boundaries. No claim of distributed exactly-once execution: there can be multiple attempts, but one committed DB effect per request key under application contract. Distinct keys represent distinct purchases. Multiple API replicas with same config would share admission lock and DB claim; Compose exposes one API, multi-replica behavior not validated. Different cap settings across replicas would weaken cap interpretation. DB polling and oldest-first LIMIT can cause contention/starvation under long locks; retry cadence is configurable and no dead-letter queue exists. Poison jobs may stay pending indefinitely; production needs bounded attempts, jitter, DLQ, alerting and operation-specific retry. Batch admission global lock limits throughput and DB aggregate costs grow; consider partitioned admission and metrics after evidence.

## Non-functional objectives
Correctness: zero negative stock, one ledger per completed row, no ledger for rejected, replay doesn't duplicate. Availability: /healthz independent, /readyz DB/schema + running worker, single node not HA. Performance target: local 100 jobs reach terminal within 30s; benchmark actual. Scalability: 1–32 workers, local queue 1–256, pool workers+8 connections, durable cap configurable. Security: loopback, validation, parameterized SQL, no auth/TLS in lab. Observability: structured JSON request logs with correlation IDs, process-local counters, SQL journal; later OpenTelemetry metrics/traces. RPO/RTO not guaranteed; volume survives container removal, backup/restore before production. No cost SLA, local hardware only.
