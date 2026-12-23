# RFC-004 | Event-driven retail order processing
Status: accepted for local proof of concept; production approval pending.
Date: 2026-12-23
Owner: SamsITConcepts learner / principal engineer architecture review

## Problem
Synchronous retail ingestion couples checkout availability to inventory processing. Temporary broker/consumer outages must not lose accepted sales intent. Consumers must tolerate duplicate deliveries and concurrent stock competition; operators must be able to diagnose terminal failures and replay only after correction. Target is a local learning platform with synthetic data, not real-money settlement.

## Requirements
- Go API accepts validated single-SKU order; atomically persists order/outbox; HTTP 202 means accepted.
- Separate Go publisher and durable pull consumer; broker acknowledgement before marking publication; consumer database commit before ACK.
- Stable intent key, unique generation event ID, inbox dedup and SQL inventory transaction.
- Retry transient faults, terminal business rejection for invalid catalog/stock, durable DLQ for exhausted injected failure and malformed envelopes.
- Explicit corrected replay of failed order under new generation; no double stock decrement. DLQ history retained.
- Event schema version, correlation IDs, bounded deadlines, local security and health, automated integration/race/contract validation.
- NFR targets subject to load test and DR exercise; byte retention and failure mode documented.

## Alternatives and trade-offs
| Approach | Benefits | Costs |
|---|---|---|
| Synchronous REST/gRPC | Simpler request/result contract, immediate feedback | dependency outage blocks acceptance; tighter coupling |
| Database queue only | Local ACID, fewer dependencies | polling and coupled consumers; no broker learning |
| Kafka/Redpanda | partition ordering, throughput and replay ecosystem | heavier local resource/operational setup, offset/rebalance semantics |
| GCP Pub/Sub | managed broker, acknowledgement and redelivery | cloud credentials and cost, subscription semantics, external service |
| Chosen: NATS JetStream | lightweight, real durable streams and pull consumer, explicit ACK, simple local deploy | finite retention, single replica, no Kafka-specific partition semantics |
| Distributed saga/outbox per microservice | independent domain ownership and compensations | more states, broker events, reconciliation; outside this single-store increment |

## Proposal and guarantees
See architecture.md. API is stateless, DB is authority for order and inventory. Intent and outbox commit together. Publisher locks one outbox row across a bounded publish call; broker ACK and DB mark cannot be atomic. Stable Nats-Msg-Id reduces transport duplicates; consumer inbox enforces effect idempotency independently. Consumer checks envelope/order generation, locks product, writes stock/order/inbox/output event atomically; only ACKs after commit. Rejection is business terminal; retry budget on deliberate application fault uses broker delivery counter and writes durable failure/DLQ after 3 deliveries. Infrastructure errors retry indefinitely within broker retention; do not ACK unresolved DB errors. Corrected replay creates a new event/generation after verifying order failed. No exactly-once message semantics, no multi-SKU reservation, no cancellation/refund and no automatic retention recovery.

## Verification and proposed acceptance
- Real eight-order burst against five units: five completed, three rejected, stock 0.
- Duplicate transport delivery: stock unchanged, one inbox/business effect.
- Broker stopped: API returns queued and outbox persists; after restart drain.
- Worker stopped: broker keeps durable consumer backlog; restart completes.
- Transient fault delivered thrice; permanent fault failed/DLQ without decrement; corrected replay generation 2 completes.
- Unknown schema quarantined; token missing 401. All verified on native DB + NATS stack; Compose and browser to verify on macOS.
- Proposed targets (not measured): 99.5% acceptance availability during 30 min, p95 acceptance <200ms at 20 RPS on target laptop, p95 completion <2s excluding injected failures, no negative stock/duplicate effects, all copied events delivered within 30s of healthy broker. See NFR doc.

## Review and rollout
Product agrees accepted vs completed UX and retry policy; Security approves TLS/workload identity and replay ACL; SRE owns publish lag, consumer age and incident runbooks; database owners review migrations and retention; teams approve additive event changes. Local POC -> staging scoped identities and reconciliation -> throughput/chaos/security tests -> canary using additive schema -> controlled rollout. Roll back compatible binaries; never reverse inventory blindly or wipe streams. Rollback must preserve events until reconciliation and consumer compatibility verified.
