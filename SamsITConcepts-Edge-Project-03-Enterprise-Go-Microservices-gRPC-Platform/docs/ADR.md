# Architecture decision records
All decisions accepted for local POC, subject to production review.

## ADR-003-01 | gRPC and explicit REST adapter
Context: browsers need simple JSON; Go service clients need typed contracts. Decision: protobuf retail.v1, generated stubs, unary RPC and explicit net/http mapping. Alternatives REST-only, GraphQL, grpc-gateway library. Consequences: manual mapping must be tested; generated clients offer compile-time contract. Measure latency and developer effort. Revisit generated gateway when API grows.

## ADR-003-02 | Domain-owned logical databases
Decision: three databases on one local PostgreSQL instance, no cross-DB joins. Alternatives one schema or three instances. Consequence: single local failure domain and common lab owner; no claim of security isolation. Production separate roles, independent instances when justified, migrations/PITR/restore drills.

## ADR-003-03 | Local ACID + idempotent orchestration
Decision: stable order key, durable pending, saved quote, atomic inventory row lock and unique reservation, conditional final update. Alternatives distributed 2PC, saga with broker, synchronous stock check then write. Consequences: network outcome uncertain; same-key retry converges; no auto-recovery or cancellation. Production introduce outbox/reconciler, TTL with explicit compensation and reconciliation, never blindly unlock a reservation.

## ADR-003-04 | Additive wire evolution
Decision: same service path and field numbers 1–4; category/description 5–6; test independently built legacy client over live network. Alternatives rename service per release or break existing tags. Consequences: additive changes tolerate old binaries, semantic changes still require explicit compatibility review. Reserve deleted tags, use v2 package for breaking change, define tested rollout matrix.

## ADR-003-05 | Local-only shared secret and deadline
Decision: external bearer separated from internal token; validate on each unary RPC; loopback host ports; upstream budgets and correlation IDs. Alternatives production mTLS/OIDC, service mesh; too much infrastructure for POC. Consequences: shared token authorizes all internal RPCs; plaintext not safe across untrusted networks; production must replace with identity-based least privilege. Do not expose to public networks.

## ADR-003-06 | One codebase with independent runtime roles
Decision: single Go module, common container image and role argument; independently start each service. Alternative distinct repositories/images. Consequences: shared build artifact may increase release coupling; production split module ownership/release workflows where teams diverge. Keep boundaries in interfaces and DB ownership.
