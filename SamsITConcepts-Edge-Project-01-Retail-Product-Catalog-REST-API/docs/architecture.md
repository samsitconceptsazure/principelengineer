# Architecture overview

## Business and scope

Retail catalog administrators maintain centralized product information. A future platform can reuse this versioned API from POS/inventory services, but Project 01 implements only product master data. There are no payments, orders, distributed data sync, tenant isolation, live store data or external customer integrations. The stock field is a sample value, not a transactional inventory system.

| View | Rendered diagram | Mermaid source |
|---|---|---|
| Business context | [SVG](diagrams/01-business.svg) | [Mermaid](diagrams/01-business.mmd) |
| High-level architecture | [SVG](diagrams/02-high-level.svg) | [Mermaid](diagrams/02-high-level.mmd) |
| Low-level backend design | [SVG](diagrams/03-low-level.svg) | [Mermaid](diagrams/03-low-level.mmd) |
| Application flow | [SVG](diagrams/04-application-flow.svg) | [Mermaid](diagrams/04-application-flow.mmd) |
| Write sequence | [SVG](diagrams/05-sequence.svg) | [Mermaid](diagrams/05-sequence.mmd) |
| Data model | [SVG](diagrams/06-data-flow.svg) | [Mermaid](diagrams/06-data-flow.mmd) |
| Network topology | [SVG](diagrams/07-network.svg) | [Mermaid](diagrams/07-network.mmd) |
| Security controls | [SVG](diagrams/08-security.svg) | [Mermaid](diagrams/08-security.mmd) |
| CI/CD deployment flow | [SVG](diagrams/09-deployment.svg) | [Mermaid](diagrams/09-deployment.mmd) |
| Failure/recovery | [SVG](diagrams/10-recovery.svg) | [Mermaid](diagrams/10-recovery.mmd) |

SVGs are authored/rendered from corresponding diagram definitions (Graphviz for graph views, a dedicated sequence drawing for time-ordered calls). Mermaid files are editable source expressing the same relationships.

## Deployment topology

React/Vite builds static assets, served by Nginx in Compose. Nginx proxies /api and /readyz to api:8080 on the Compose bridge. Go API exposes JSON with versioned product paths and pgxpool to db:5432. PostgreSQL data resides in a named volume. Host mapping binds loopback only (3000, 8080, 54329 defaults). No cloud infrastructure or managed identity in this project.

## Layer responsibilities

| Layer | Responsibility |
|---|---|
| React | Catalog rows, filtered pagination, add/edit forms, decimal-to-integer price conversion, explicit deletion confirmation, error reporting |
| Nginx | Static hosting, same-origin proxy, body-size limit |
| Gin | HTTP routing, correlation IDs, validation and consistent errors |
| Domain model | Typed product/input, required fields and numeric boundaries |
| Repository interface | Dependency boundary supporting test fake and real implementation |
| PostgreSQL repository | Parameterized queries, snapshots, atomic version compare, constraint mapping |
| PostgreSQL | Unique SKU, persistence, schema and numeric constraints |

### Lifecycle and consistency
Create is a single insert; a duplicate SKU is rejected. Update atomically compares the submitted version with the persisted version and increments it. Delete likewise checks version. List count and rows share a read-only repeatable-read snapshot. Reads are stable within a request, not across pages; offset pagination can shift under concurrent inserts/deletes. SKU is canonical uppercase. Money is integer paise (INR), avoiding floating-point rounding. Hard delete is acceptable for a disposable product catalog lab, but production retail would require history, soft deletion/immutable event contracts and referential lifecycle rules.

### Failure semantics
Application liveness does not depend on DB. Readiness verifies schema presence. DB query timeouts and pooled connections avoid hanging indefinitely; errors return 503 without private database details. Retrying POST without idempotency key may duplicate intent: a client receiving a timeout should query the SKU before retry; explicit idempotency is Project 04. 409 means reload latest version, not auto-retry. 404 indicates missing object. 503 on unexpected database errors is intentionally conservative for this small lab; production should classify transient/permanent/internal errors separately.

### NFRs (design targets, not measured SLA)
- Correctness: unique SKU, non-negative price/stock, integer paise, one accepted concurrent write per version.
- Availability: local readiness checks and restart policy; no HA claim.
- Performance: target P95 read <200 ms for 15 rows on a warm local stack; measure via benchmark script, no promised results.
- Scalability: 1–100 rows per request; 10 connections per API process; offsets up to 1,000,000. Profile large search before adding trigram index or cursor pagination.
- Security: loopback-only ports, body limit, input validation and SQL parameters, non-root API, no real credentials; no TLS/auth in lab.
- Reliability: context timeout, graceful server shutdown; named-volume persistence; back up and test restore.
- Observability: JSON logs, correlation ID, liveness/readiness. Metrics/traces and alerting are later projects.
- Compatibility: /api/v1, schema and JSON contract; changes should be additive or versioned.
- Supportability: reproducible lockfiles, scripts, docs, automated tests.
- Cost: no cloud needed; workstation resources and image bandwidth only.

## API and data contract
See [OpenAPI](openapi.yaml). The API supports create/read/update/delete with HTTP statuses and consistent error envelope. Backend returns RFC3339 timestamps using PostgreSQL timestamptz. JSON numbers for IDs/versions are safe for this small lab; production systems exceeding JS safe integers should return string identifiers.

Regenerate graph diagrams with Python 3 and Graphviz installed: from the repository root, `python3 scripts/generate-diagrams.py`. Edit the Mermaid sources in your diagram tools as needed; DOT mirrors are provided for graph renderings.
