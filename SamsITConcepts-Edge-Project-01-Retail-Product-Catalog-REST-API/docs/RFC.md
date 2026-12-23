# RFC 001 — Versioned Product Catalog Service
**Status:** Proposed reference design / implemented in lab | Owner: learner | Review: Platform, application and security reviewers

## Problem
A future retail platform needs a standardized, reusable product API. Updating spreadsheets or separate POS-specific product lists causes inconsistent attributes, lost updates and duplicated implementation. The service should support CRUD, filtered paging, a single authoritative schema, local deployment, testability and clear error semantics.

## Goals / non-goals
Goals: real PostgreSQL store; Go REST service; React administration; reusable versioned contract; atomic concurrency checks; bounded HTTP request handling; native and container workflows.
Non-goals: inventory movement ledger, payments, promotions, discount rules, multi-tenant isolation, offline sync, cloud provisioning, real POS integration, production authentication/HA.

## Requirements
- R1 create SKU with name, category, price in paise, stock and active state.
- R2 get and filter products, bounded pagination, case-insensitive search.
- R3 update/delete only with current version; no silent lost updates.
- R4 persist across local restarts and enforce constraints at DB.
- R5 standardized HTTP codes and correlation ID.
- R6 boot locally and in Compose; automated unit, integration and smoke tests.
- R7 isolate host bindings to loopback; use synthetic data only.

## Options
| Option | Pros | Cons |
|---|---|---|
| Go/Gin + PostgreSQL | Strong typing, lightweight service, constraints, transactions | Additional DB dependency |
| Go net/http + PostgreSQL | Fewer framework dependencies | More router/validation plumbing |
| Embedded SQLite | Low operational footprint, useful at edge | Different concurrency/central service semantics |
| Non-relational document store | Flexible schema | SKU uniqueness and transaction design require care |

Chosen: Go/Gin and PostgreSQL, matching job preparation emphasis, explicit transactional behavior and future portability.

## Design
Use repository abstraction and pgxpool. Product version begins at one; update/delete atomically compare version. Strict JSON validation and bounded page sizes. Serve UI via Nginx same origin. Schema and seed split. Go server handles SIGTERM gracefully. Use request context with bounded timeout.

## Risks and mitigation
Untrusted public access: prohibit public exposure until auth and TLS implemented. Concurrent update: version guard with 409. DB unavailable: readiness and 503; explicit recovery. Secrets: local only, .env ignored. Schema evolution: starter migration idempotent, future use ordered migration tool and rollback/forward plan. Pagination drift: document snapshot scope; cursor pagination in future. Hard deletion: add audit trail and soft delete before production. Price in integer INR paise; multi-currency future contract.

## Validation plan
Demonstrate CRUD, validation, exact money conversion, DB uniqueness/check constraints, race test, real simultaneous version conflict, outage readiness, restart persistence, smoke via Nginx and CI. Capture latency baseline and error ratio under safe local load.
Reviewers should question: service ownership, idempotency, authorization, deleted products, migration compatibility, data lifecycle, rate limits and operational SLOs.

## Rollout / rollback
Local, then CI and repeatable Compose. No production release. Revert application code/images to known good tags; migration is additive initial schema only. Never delete the database volume as an application rollback. Backup/restore disposable data deliberately. Roll forward DB schema safely when future migrations introduced.

## Decision evidence
See ADR.md and validation-report.md. Approval is a training decision, not organizational approval.
