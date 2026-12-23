# NCR Voyix Principal Edge Platform skill coverage
| Role competency | Project 04 evidence | Next project/extension |
|---|---|---|
| Hands-on Go | API/publisher/worker roles, context, SQL, typed event model | profiling, goroutine pools, streaming |
| Distributed systems | at-least-once, partial failure, eventual state, idempotency | cross-service sagas and reconciliation |
| Messaging | real JetStream stream, durable pull, ACK/NAK/lag | Kafka partitions/offsets, GCP Pub/Sub |
| Data/storage | SQL transactions, locks, unique outbox/inbox, constraints | replication, partitioning, backup/PITR |
| Platform automation | Compose, health, GitHub Actions, repeatable labs and cleanup | EKS/GKE, Helm, GitOps |
| Reliability | broker and worker outage, durable retry, DLQ replay | SLO metrics, chaos, DR |
| Networking/Linux | loopback ports, bridge DNS, process shutdown | TLS, network policy, socket debugging |
| Security | input bounds, bearer token, threat model | workload identity, broker ACL, per-tenant data |
| Observability | correlated IDs/logs, overview and native consumer info | OpenTelemetry, Grafana, dashboards |
| Leadership | RFC, ADR, NFR review, trade-offs and interview scenarios | global review, coaching, operational ownership |
| Retail edge | synthetic POS order/stock and offline dependency buffering | per-store authority, multi-SKU, disconnected sync |
| AI-assisted engineering | verify generated source using actual invariants and tests | track delivery time, review and risk; no AI service invoked |

This project is independent of previous projects. It complements your AWS/DevOps and payments experience; it does not deploy Kubernetes or cloud services, implement settlement or guarantee full offline operation.
