# Principal Software Engineer – Edge Platform interview preparation
Use this as actual POC evidence. Avoid presenting it as a production customer deployment. Connect your AWS DevOps and payments background to Go implementation and distributed correctness.

## 10 technical questions
1. **Why event-driven vs synchronous gRPC?** Acceptance decouples worker and broker, supports buffering/backpressure and independent scaling. Eventual completion and operational complexity trade off immediate response.
2. **What does HTTP 202 mean?** Durable acceptance/queued, not payment or fulfillment. Poll stable key or later notification. API independent of broker because of transactional outbox.
3. **Explain transactional outbox.** One DB transaction creates intent and event; publisher sends with broker confirmation then marks published. A crash between confirmation and mark produces duplicate event, not missing intent.
4. **Does broker dedup guarantee exactly once?** No. JetStream duplicate window is limited; new transport ID bypasses dedup. Transactional inbox and order locks prevent duplicated effects within retained key history.
5. **How prevent oversell across replicas?** PostgreSQL row lock and conditional decrement, nonnegative CHECK, immutable order, inbox and terminal update atomic. Go mutex alone cannot coordinate service replicas.
6. **When ACK and NAK?** Commit all durable side effects first, then ACK; on transient error NAK delayed. If commit succeeds but ACK fails, duplicate returns existing result. If DB fails, cannot safely mark DLQ or ACK.
7. **Retry vs DLQ vs business rejection?** Temporary injected errors delay and retry; exhausted budget writes failed/DLQ. Invalid/unknown/inactive/insufficient stock is terminal rejection; no automatic retry. Infra DB error retains retry path.
8. **Why replay generation?** New event ID after failed status only, prior inbox unaffected, immutable order key maintained. Correct fault first; no replay completed/rejected order.
9. **How version events?** Explicit version, stable fields and meanings, additive optional fields, known unknown-field handling, contract and old client tests, schema registry. Incompatible version quarantined; no silent fallback.
10. **What operational signals matter?** API acceptance vs completion latency, pending outbox, oldest queued age, consumer lag/ack pending, redelivery/DLQ, hot-row lock waits and storage cap. Correlation ID links stages; extend with OpenTelemetry.

## 5 scenario questions
1. **Broker unavailable while stores submit.** API continues if DB healthy, persists outbox, publisher retries; restore broker with persistence, backlog drains, verify stock and counts. Alert based on oldest unpublished age.
2. **Worker commits stock then loses connectivity before ACK.** On broker redelivery, verify inbox and row lock, ACK duplicate without additional effect. Explain commit-before-ACK failure window; show forced actual duplicate lab.
3. **Poison message blocks queue.** Strict envelope version and immutable intent match; durable quarantine via hash, acknowledge only after record and DLQ output commit. Root cause producer/schemas, no raw PII; safe replay only valid failed orders.
4. **Long offline store and stream expiry.** POC doesn't guarantee processing beyond seven-day cap; reconcile DB queued with inbox, alert on age, retention tuning and explicit re-publish strategy. Define local inventory authority, store-scoped IDs, conflict resolution and offline sync.
5. **Team proposes Kafka or Pub/Sub migration.** Compare throughput, key ordering, retention, ACK/offset, replay, operational cost/skills, schema compatibility and exactly-once boundaries. Keep durable DB invariants; prototype, RFC, ADR and updated failure scenarios; no blanket claims.

## Portfolio demonstration
Show six processes (or Compose services) and UI. Submit while publisher stopped; query outbox; resume and watch status. Explain native measured 8 concurrent orders and duplicate delivery; show broker/worker outage recovery, transient retry log, DLQ followed by replay generation 2. Draw commit-before-ACK sequence. Explain limits: one DB, one broker replica, no production identity, no reconciliation, no cloud deployment. Discuss how to run GKE/EKS with GitOps and managed messaging.

## Self assessment
Score 0–3 each: explain / implement / debug and defend. Go contexts, HTTP/JSON, pgx transactions, NATS pull/ACK, outbox/inbox, idempotency, retries/DLQ, event contracts, concurrency, monitoring, security, data restore and architecture trade-offs. Pick lowest three and implement a regression test or RFC.
