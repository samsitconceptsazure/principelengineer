# Architecture and event processing
## Business problem
A retail store accepts purchases under variable connectivity and load. Submission must not require the broker or worker to be online. A later consumer must reserve stock at most once per order generation even when messages arrive more than once. This POC represents one online store with one SKU per order, not multi-line baskets, payments, edge-to-cloud sync or offline POS acceptance.

![Business journey](diagrams/01-business.svg)
![High-level architecture](diagrams/02-architecture.svg)
![Event topology](diagrams/03-topology.svg)
![Outbox transaction](diagrams/04-outbox.svg)
![Processing sequence](diagrams/05-sequence.svg)
![Data model](diagrams/06-data.svg)
![Delivery and retry](diagrams/07-retry.svg)
![Security boundary](diagrams/08-security.svg)
![Container topology](diagrams/09-deployment.svg)
![Recovery and replay](diagrams/10-recovery.svg)

All visuals include .mmd source; flowcharts have .dot source and Graphviz-rendered SVG; sequence has Mermaid source and directly rendered SVG.

## Service ownership and guarantees
| Component | Role |
|---|---|
| API | validate HTTP input, authenticate, create and replay stable order intent; read SQL state |
| PostgreSQL | products, orders, transactional outbox, inbox and dead_letters |
| Publisher | select pending row with FOR UPDATE SKIP LOCKED; publish with broker acknowledgement; mark published |
| JetStream | durable file stream RETAIL_EVENTS, subject retail.order.*, explicit ACK pull consumer RETAIL_ORDER_WORKER filtering created only |
| Worker | validate envelope, lock order, enforce idempotency, lock products, commit stock/order/inbox/results, then ACK |
| Nginx / React | same-origin local UI; HTTP 202 then poll state |

One PostgreSQL database owned by the mini platform is deliberate (atomic stock and order state, small sandbox). Three Go roles run independently from one image. Broker has one replica and named persistent disk. API readiness checks the schema only; broker outage is not API unready. Publisher and worker retry connection; monitor backlog separately. All published ports bind localhost. Current prototype uses plaintext local NATS without broker credentials, a demo HTTP bearer token, and same DB owner. This is not security isolation or production HA.

## Event contract
Version 1 JSON. Subject retail.order.created: event_id (32 hex), event_type, version, occurred_at (UTC timestamp), order_key, sku, quantity, generation, request_id (32 hex), status queued. Output subjects completed/rejected/failed/dlq and source_event_id, status, reason, total_minor (where nonzero). Unknown/mismatched/malformed events are quarantined in SQL and produce a DLQ event with hash-derived source identity; raw payload is not retained. The API returns integer paise (safe numeric range), quote captured when processed; no price guarantee at HTTP acceptance. Created schema: order-created.schema.json. No exactly-once broker semantics: delivery at least once within retention/capacity. JetStream Nats-Msg-Id stable dedup window 2 minutes; DB inbox persists beyond window and is correctness boundary. Consumer only subscribes to created; terminal messages are retained for future analytics, not currently consumed.

## Timeline
1. HTTP POST validates 8–64 ASCII stable key, SKU uppercase 3–32, quantity 1–1000. One local transaction inserts queued order and created outbox. If key exists and payload matches, returns original state; conflict returns 409. 202 queued, 200 if terminal replay of same intent. GET by key polls.
2. Publisher claims pending event with SKIP LOCKED. Broker pub ack -> SQL published_at; if ack lost or publisher crashes before DB commit, republish same event ID. Lock held across bounded publish call (2 s); trade-off versus lease-based publisher.
3. Durable pull worker fetches 1, reads broker delivery count, verifies version, matches order generation/key/request ID, locks order and checks inbox. Already processed returns duplicate even if replay generation now exists. Invalid/unrelated envelopes -> quarantine with hash identity and DLQ output.
4. Worker locks product row, checks active/available, decrements conditionally, writes order status and inbox plus terminal outbox in one SQL transaction. DB commit before ACK; if worker crashes after commit, same event is harmless. Unknown/inactive/insufficient stock are terminal business rejections, never retried.
5. Fault injection demonstrates retryable application failure: NAK delay 1 then 2 seconds; at delivery 3 configured maximum, record failed state, inbox, durable dead letter and failed/DLQ outbox. Infrastructure or DB error cannot safely be terminalized; NAK 3s, retry until recovered or broker retention expires. Broker NumDelivered includes infrastructure redelivery, so actual business retry count is approximate; production track attempts durably by error class.
6. Correct root cause (clear configured QA-DLQ fault); POST failed order replay locks order, creates new generation and new event ID + outbox atomically. Failed attempt never deducted stock; old event inbox remains immutable. Replay is explicit and only allowed failed, not rejected/completed. Prior DLQ history retained.

## Important limitations
No automatic replay, compensation, payments, cross-store inventory, lossless infinite queue or strong guarantee beyond JetStream retention. Stream max age 7 days, capacity 256 MiB (DiscardNew when full) and 2-minute dedup. Unconsumed created event older than max age may expire while DB remains queued/published; production reconciliation needs replay strategy and alerting. SQL order lock is serialization per order; stock hot row may contend. API lists latest 100 events/orders/dead letters and all 12 products; no cursor pagination. DB counts are not broker consumer lag; eventctl reads native broker state. Correlated logs show IDs, delivery and outcome, not distributed tracing. Full security/availability scope in threat-model.md and production-readiness.md.
