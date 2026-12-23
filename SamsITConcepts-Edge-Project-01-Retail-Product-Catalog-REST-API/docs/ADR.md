# Architecture Decision Records

| ID | Decision | Alternatives | Rationale and consequences |
|---|---|---|---|
| ADR-001 | Go + Gin | net/http, Echo | Hands-on Go routing, middleware and interfaces; third-party dependency needs lifecycle review. |
| ADR-002 | Real PostgreSQL + pgxpool | SQLite, document database | Constraints/transactions and native DB learning; additional runtime and backup needs. |
| ADR-003 | Integer INR paise | float64, DECIMAL | Exact arithmetic; explicitly one currency. Extend schema before multi-currency. |
| ADR-004 | Optimistic version check | Last-write-wins, pessimistic lock | Avoid silent lost updates; clients handle conflicts by reload and reapply. |
| ADR-005 | HTTP JSON /api/v1 | gRPC first, GraphQL | Browser-friendly and easy curl/debug; future internal services may need gRPC. |
| ADR-006 | Same-origin Nginx proxy | Cross-origin direct browser API | No permissive CORS; proxy service added. Local direct API only for training. |
| ADR-007 | Docker Compose local | Kubernetes, cloud deployment | Rapid reproducibility/cost control; Kubernetes and cloud later projects, no HA. |
| ADR-008 | Database hard deletion for disposable lab | Soft delete, event source | Simple CRUD learning; production must resolve references, audit, retention. |
| ADR-009 | Bounded page + repeatable-read snapshot | Cursor page, unbounded list | Clear count/page agreement; offset shifts across separate requests and large offset cost. |
| ADR-010 | Explicit seed and migration | ORM auto migration | Reviewable SQL; first boot entrypoint plus explicit reseed; future real migration tooling. |

**Status:** Accepted for reference lab only. Re-evaluate before production, tenant expansion, multi-store synchronization or regulatory scope.
