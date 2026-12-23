# Job description skill coverage – NCR Voyix Principal / Edge Platform
This project is one independent module of the SamsITConcepts Edge Platform roadmap. It focuses on distributed Go systems rather than every job skill.

| Role skill | Demonstrated evidence | Next extension |
|---|---|---|
| Go software engineering | interfaces/contexts/errors, compiled services, generated clients, tests | profiling, generics, advanced concurrency |
| Distributed systems | bounded RPC, partial failure, idempotency, local ACID | outbox, eventing, reconciliation |
| API design | protobuf schema, gRPC status, REST adapter, backward contract | streaming, gateway generator, v2 contract |
| Linux/networking | process roles, health, Compose DNS, ports | packet capture, Linux sockets, NAT |
| Storage/concurrency | PG multi-DB, row locks, constraints, race detector | replicated PG, latency, query tuning |
| Cloud native | containers, health checks, CI | Kubernetes, GKE/EKS, Helm, GitOps |
| Reliability | actual outage/recovery, durable pending, request IDs | OTel, Grafana, SLO alerts, capacity tests |
| Security | token boundary, input validation, threat model | mTLS, workload identity, IAM, per-tenant authorization |
| Technical leadership | RFC, ADR, NFR, trade-offs, review checklist | ARB facilitation and design review across sites |
| Retail edge | POS single SKU, product stock, synthetic data | distributed store sync, SKU partition, intermittently connected edge |
| Automation | Compose, scripts, GitHub Actions, reproducible seeds | environment promotion, progressive rollout |
| AI-assisted engineering | review generated code against tests and invariants | track time, defect rates, review security; no AI service is invoked |

GCP/GKE, Kubernetes lifecycle, service mesh, multi-region, real payment processing and full edge offline behavior are outside this project. Use experience in AWS/DevOps as a bridge to these later labs.
