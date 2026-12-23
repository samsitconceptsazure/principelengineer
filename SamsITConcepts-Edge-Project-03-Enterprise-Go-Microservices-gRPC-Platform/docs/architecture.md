# Architecture and engineering guide

## Business scenario
A store's point-of-sale client searches products and submits a single-SKU transaction while the catalog, inventory and order components evolve independently. Inventory cannot go negative even under concurrent requests. A dropped network response must not cause a repeated decrement. Money is INR minor units (paise) represented by integer values in Go/PostgreSQL and decimal strings in protobuf JSON. No real payments or refund workflows.

## Component views
![Business](diagrams/01-business.svg)
![Architecture](diagrams/02-architecture.svg)
![Contracts](diagrams/03-contracts.svg)
![Gateway](diagrams/04-gateway.svg)
![Sequence](diagrams/05-sequence.svg)
![Data model](diagrams/06-data.svg)
![Networking](diagrams/07-network.svg)
![Security](diagrams/08-security.svg)
![Deployment](diagrams/09-deployment.svg)
![Recovery](diagrams/10-recovery.svg)

Each diagram has a Mermaid source (.mmd) and a rendered SVG; flow diagrams also include Graphviz source (.dot). The Mermaid equivalents can be pasted into a Mermaid editor or fenced in GitHub Markdown.

| Boundary | Owns | Calls |
|---|---|---|
| ProductService | catalog.products | only its DB |
| InventoryService | inventory.stock + reservations | only its DB |
| OrderService | orders.orders | Product and Inventory via gRPC |
| REST gateway | HTTP mapping, API bearer token, correlation | all three gRPC services |
| React / Nginx | browser UI, same-origin proxy | REST gateway |
| PostgreSQL | separate logical databases | no cross-database joins |

One PostgreSQL instance with one lab owner minimizes local resources; actual production needs separately scoped roles/databases and independent failure domains. All four Go roles use same image, separate processes. Stateless service replicas would share the respective datastore; Compose container names and published host ports are single-instance here.

## Order protocol
1. Normalize SKU; validate key and quantity. Insert one durable pending order by primary key. Duplicate key with changed normalized payload returns AlreadyExists.
2. Read/return terminal state if present. If pending and no quote, call ProductService.GetProduct; freeze the price by a conditional UPDATE. Missing/inactive product -> terminal rejected.
3. Call InventoryService.Reserve with original stable key. The inventory transaction inserts unique reservation, locks stock row, checks availability, updates stock, writes terminal reservation and commits together. Duplicate key returns its terminal result. Missing row/insufficient stock -> rejected.
4. Order service conditionally writes completed (total = quoted paise × quantity) or rejected. No locks are held across RPC.
5. If a dependency times out or response is lost, return 503/504 and preserve pending. The client GETs order state and retries the same key/payload until terminal. This is at-least-once invocation with idempotent effects, not exactly-once network delivery or distributed ACID. No automatic sweeper; a permanently abandoned pending intent may retain a reservation. Production needs reconciliation, compensation policy, and retention.

## API contract
All current RPCs are unary. Use proto/retail/v1/retail.proto as source of truth. Service package retail.v1. The old product client uses the identical fully qualified RPC path and fields 1–4 only; new fields use fresh numbers 5–6. Never reuse removed field numbers; reserve them. Keep old and current generated descriptors in separate binaries to avoid protobuf registry collisions.
Gateway is intentionally an explicit Go REST adapter (not grpc-gateway code generator). JSON is snake_case; int64 fields are quoted. Limits 1–100 (default 50). Input: key 8–64 ASCII letters, digits, dash/underscore, SKU 3–32 normalized uppercase, quantity 1–1000. HTTP 200 includes terminal business rejection; inspect status/reason. HTTP 400 validation, 401 auth, 404 missing lookup, 409 changed key, 503 unavailable, 504 deadline, 500 internal. No REST reserve endpoint.

## Runtime
Gateway timeout 5s; server unary deadline 6s (incoming earlier deadline preserved); dependent RPC budget 2s each; DB connection timeout 3s, max 12 connections per service. Readiness checks all three service DB schemas, not all business paths; health is shallow and not authentication-sensitive. HTTP and gRPC logs include request ID, method, status/code and milliseconds; not a metrics/tracing backend. No retry storm: callers explicitly retry existing key. Auth uses separate gateway and shared internal local tokens; no TLS, production auth, internet listeners, cross-tenant controls or Kubernetes deployment in this scope.

## Source guide
Backend cmd/retail configures transport/servers; internal/platform provides interceptor, token validation, error conversion, health and signal shutdown. internal/services contains SQL and domain invariants; internal/gateway maps protobuf responses and codes. Frontend src/api.ts provides typed client, src/main.tsx operation view. Database checks and unique keys are the final invariant defense.
