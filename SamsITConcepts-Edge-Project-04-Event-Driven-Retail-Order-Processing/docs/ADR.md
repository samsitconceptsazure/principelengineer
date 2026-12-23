# Architecture decision records
Accepted for local POC, subject to production review.

## ADR-004-01 | Choose JetStream over Kafka for local event lab
Context: user needs real durable broker on macOS without cloud bills. Decision: NATS JetStream 2.10.26, file storage, explicit-ack durable pull. Alternatives Kafka/Redpanda, RabbitMQ, Pub/Sub. Consequences: lower setup footprint; JetStream semantics differ, no partition ordering guarantee; broker single replica and no TLS. Benchmark target platforms before migrating.

## ADR-004-02 | Transactional outbox
Decision: write queued order and outbox in one DB transaction. Publisher claims row using SKIP LOCKED, bounded broker publish, marks only after acknowledgement. Alternatives direct publish in HTTP, CDC/Debezium, lease poller. Consequences: at-least-once and crash/ack gap; lock duration bounded, stable ID. Scale with polling/lease/CDC when measured lag requires. Retain unpublished events and alert.
## ADR-004-03 | Commit-before-ACK and inbox
Decision: local same-DB transaction locks order and product, dedups via inbox and immutable current event, writes terminal state + outbox. Alternatives distributed transaction, broker-only dedup. Consequences: no cross-service ACID, one logical database, hot product locks. Inbox protects even after 2-minute broker dedup window. Keep dedup records for replay horizon. If transaction fails, NAK; never ACK first.
## ADR-004-04 | Explicit failure and generation replay
Decision: business errors reject; deliberate transient fault retries via NAK; configured retry budget exhausted produces failed/DLQ rows and events; infra failures retry rather than terminalize. Replay requires failed state, new generation and ID; old inbox retained. Alternatives infinite application retry or replay raw DLQ messages. Consequences: operator intervention and root-cause confirmation; broker delivery count approximates app attempts (production persist per-class attempt). Retention may expire backlog; production reconciler.
## ADR-004-05 | Versioned JSON event contract
Decision: named fields, event_id, event_type, version, time, key, quantity, generation, request ID. Version 1 accepts additive unknown fields but incompatible version quarantines. Alternatives protobuf, Avro/schema registry. Consequences: easy debugging, bigger payload, manual schema tests. Reserve meanings; schema registry and old consumer tests before evolution.
## ADR-004-06 | Local-only security and single ownership
Decision: loopback host binds, one demo API bearer token, plaintext local NATS, single DB owner. Alternative TLS and workload-specific credentials, per-tenant topics and DB roles. Consequences: sandbox only, broker can be accessed by any local client, shared token can replay. Real deployments require authN/authZ by role, encryption, rotation, ACLs, provenance, cost/capacity planning and HA.
