# Individual master curriculum skill-to-lab map

Only Project 01 relevant items from the earlier 500-item inventory are listed. “Practiced” means an exercise/source/test exists, not mastery or a claim that every local procedure was executed in the authoring environment. “Introduced” means documented or limited demonstration; later projects deepen it. Other inventory IDs are deferred, not silently claimed covered.

| ID | Skill | Lab | Evidence / depth |
|---|---|---|---|
| 003 | SOLID principles | 01 | Introduced: repository interface and dependency inversion |
| 005 | Clean architecture | 01 | Introduced: package boundaries, not a full layered architecture |
| 016 | Error handling | 04 | Practiced error mapping and failure tests |
| 017 | Dependency injection | 01 | Router(repo Repository) |
| 018 | Refactoring | 01/02 | Reimplementation exercises |
| 019 | Code review | 05 | Review source and CI; learner exercise |
| 020 | Maintainability | 01 | Typed boundaries, modular source |
| 021 | Go fundamentals | 01 | Compile and test |
| 022 | Variables/types/constants | 01 | Product/input, route fields |
| 023 | Structs/methods | 01 | Product, API, Postgres |
| 024 | Interfaces | 01 | Repository, scanner |
| 025 | Pointers | 04 | Required optional JSON fields via pointers |
| 026 | Arrays/slices/maps | 01/02 | Slice page, map tests, arrays not deep |
| 027 | Goroutines | 03/05 | Concurrent write test and HTTP server |
| 028 | Channels | 03/05 | Concurrent integration test results and shutdown |
| 033 | Context/cancellation | 04 | Timeout and shutdown |
| 034 | Go error handling | 04 | Sentinel errors and errors.Is/As |
| 035 | Modules/packages | 01 | go.mod/go.sum and packages |
| 037 | REST API development | 02 | CRUD |
| 039 | HTTP servers | 01/04 | HTTP timeouts, lifecycle |
| 040 | JSON serialization | 02/04 | Typed JSON and errors |
| 041 | Database connectivity | 03 | pgxpool |
| 042 | Unit testing | 05 | Table-driven tests and httptest |
| 044 | Race detector | 05 | go test -race |
| 049 | Graceful shutdown | 01 | signal-aware shutdown |
| 065 | Idempotency | 04 | Introduced: duplicate SKU vs true idempotency |
| 070 | Timeout management | 04 | Request and HTTP timeouts |
| 082 | REST API design | 02 | OpenAPI CRUD contract |
| 087 | API versioning | 02 | /api/v1 |
| 088 | API backward compatibility | 02 | Introduced: contract and proposed evolution |
| 093 | OpenAPI | 02 | docs/openapi.yaml |
| 095 | Synchronous communication | 02 | Browser → API → DB |
| 101 | Docker architecture | 05 | containers, network |
| 102 | Dockerfile development | 05 | two Dockerfiles |
| 103 | Multi-stage builds | 05 | Go and React |
| 104 | Docker Compose | 05 | full stack |
| 105 | Container networking | 05 | internal service DNS |
| 106 | Container storage | 03 | named DB volume |
| 108 | Container security | 05 | non-root API, read-only, capability drop |
| 272 | HTTP/HTTPS | 02 | HTTP; HTTPS explicitly deferred |
| 277 | Reverse proxies | 05 | Nginx proxy |
| 286 | Relational databases | 03 | PostgreSQL schema |
| 287 | PostgreSQL | 03 | actual SQL and queries |
| 295 | Database indexing | 03 | category index and EXPLAIN |
| 296 | Query optimization | 03/05 | Introduced: plans and baseline |
| 297 | ACID | 03 | Atomic mutation and transaction |
| 298 | Transaction isolation | 03 | repeatable-read page |
| 300 | Connection pooling | 03 | pgxpool max 10 |
| 310 | Backup/recovery | 03/04 | backup procedure and restart; restore learner exercise |
| 311 | Git | 05 | commit/push procedure |
| 312 | GitHub | 05 | repo/Actions setup |
| 316 | GitHub Actions | 05 | CI configured; execution on push pending |
| 334 | Release engineering | 05 | build/test/packaging basics |
| 337 | SLI | 04/05 | Introduced: proposed metrics |
| 338 | SLO | 04/05 | Introduced: target and benchmark |
| 347 | Root cause analysis | 04 | outage RCA exercise |
| 349 | Production readiness review | 05 | readiness checklist |
| 351 | Failure injection | 04 | stop DB |
| 357 | Runbooks | 04 | documented |
| 376 | Structured logging | 04 | JSON slog |
| 377 | Correlation IDs | 04 | X-Request-ID |
| 405 | Container security | 05 | non-root/read-only API |
| 414 | Threat modeling | 04 | threat-model.md |
| 416 | Performance engineering | 05 | benchmark procedure |
| 420 | Load testing | 05 | small bounded HTTP read benchmark |
| 430 | Unit testing | 05 | Go, Vitest |
| 431 | Integration testing | 05 | actual DB; HTTP smoke |
| 432 | End-to-end testing | 05 | browser and Compose acceptance procedures |
| 433 | Regression testing | 05 | reproducible test scripts |
| 437 | Automated test frameworks | 05 | Go testing, Vitest |
| 438 | Test coverage analysis | 05 | coverprofile |
| 441 | System design | 01 | diagrams |
| 442 | Solution architecture | 01 | HLD |
| 443 | HLD | 01 | diagrams |
| 444 | LLD | 01 | backend data flow |
| 445 | ADR | 01 | decision records |
| 446 | RFC | 01 | proposal |
| 447 | Technical documentation | All | lab manual/contract |
| 449 | Architecture validation | 03/05 | test evidence |
| 450 | Architecture review | 05 | reviewer checklist |
| 451 | Trade-off analysis | 01 | RFC/ADR |
| 452 | NFRs | 01/05 | design goals |
| 454 | Risk management | 04 | threat/risk model |
| 458 | Reusable patterns | 01 | repository and DTO |
| 470 | Evidence-based decisions | 03/05 | concurrency test, benchmark |
| 471 | Retail technology | 02 | synthetic catalog |
| 475 | Product catalog management | 02 | full CRUD |
| 477 | Inventory management | 02 | Introduced: static stock only, no inventory ledger |

More advanced Go concurrency, distributed event systems, Kubernetes/GKE, actual edge offline synchronization, advanced security, full observability, real retail transactions and AI are intentionally deferred.
