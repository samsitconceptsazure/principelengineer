# Individual skill-to-lab mapping (Project 02)
Relevant IDs from the previously defined 500-topic inventory. Practiced means source/exercise/test exists; introduced means limited scope or documented design; no claim of mastery/100% overall coverage.

| ID | Skill | Global lab | Evidence |
|---|---|---|---|
| 011 | Concurrent programming | 06–08 | Goroutines, worker pool |
| 012 | Parallel programming | 06–07 | Multiple workers, benchmark |
| 013 | Multithreading | 06 | Introduced Go scheduler / concurrency |
| 014 | Asynchronous programming | 07 | Durable admission + asynchronous processing |
| 015 | Memory management | 10 | Heap profiling, allocations |
| 016 | Error handling | 09 | Deadline, 409/429/503, retry |
| 017 | Dependency injection | 07 | Processor and Store interfaces |
| 018 | Code refactoring | 06/08 | Learner exercises |
| 019 | Code review | 10 | Readiness/CI review |
| 020 | Maintainability | 07 | Modular engine |
| 021 | Go fundamentals | 06 | Demo |
| 022 | Variables/types/constants | 06 | Config, model |
| 023 | Structs/methods | 07 | Pool, API, repository |
| 024 | Interfaces | 07 | Processor/Store |
| 026 | Arrays/slices/maps | 06/07 | Batch slices, maps |
| 027 | Goroutines | 06–09 | Producer, workers |
| 028 | Channels | 06–09 | jobs/wake/results |
| 029 | Buffered/unbuffered channels | 06 | Demo |
| 030 | Select statements | 06–09 | Poll/wake/cancel |
| 031 | Mutexes/synchronization | 08 | scheduled, metrics |
| 032 | WaitGroups | 08/09 | Worker join |
| 033 | Context/cancellation | 09 | deadlines and rollback |
| 034 | Go error handling | 09 | errors.Is, HTTP mapping |
| 035 | Go modules/packages | 06 | go.mod/sum |
| 037 | REST API | 07 | POST/GET |
| 039 | Go HTTP servers | 07/09 | stdlib, timeouts |
| 040 | JSON serialization | 07 | typed request/status |
| 041 | Go DB connectivity | 08 | pgxpool |
| 042 | Go unit testing | 10 | handler/model/pool |
| 043 | Go benchmarking | 10 | -bench/-benchmem |
| 044 | Race detector | 08/10 | repeated -race |
| 045 | Go profiling with pprof | 10 | CPU and heap |
| 046 | Garbage collection | 10 | Introduced profiling |
| 047 | Memory optimization | 10 | Bounded buffer, allocations |
| 048 | Worker pool pattern | 07–09 | fixed workers |
| 049 | Graceful shutdown | 09 | signal/context/WG |
| 065 | Idempotency | 07/08 | immutable unique keys |
| 066 | Retry mechanisms | 09 | Periodic retry, bounded client retry |
| 067 | Backoff/jitter | 09 | Introduced retry delay; jitter future |
| 070 | Timeout management | 09 | HTTP/job timeout |
| 071 | Failure isolation | 09 | Introduced independent transaction |
| 077 | Message ordering | 07 | No FIFO guarantee |
| 078 | Message deduplication | 08 | Unique request key, scheduled dedup |
| 079 | Delivery guarantees | 08/09 | Introduced multiple attempts, one committed effect |
| 080 | Backpressure/flow control | 07/09 | bounded channel, 429 |
| 082 | API design | 07 | versioned REST |
| 087 | API versioning | 07 | /api/v1 |
| 091 | Rate limiting | 09 | Introduced admission cap, not rate limiter |
| 093 | OpenAPI | 07 | YAML contract |
| 096 | Asynchronous communication | 07 | durable 202 |
| 101 | Docker architecture | 10 | Compose services |
| 102 | Dockerfile development | 10 | Dockerfiles |
| 103 | Multi-stage builds | 10 | Go and React builds |
| 104 | Docker Compose | 10 | local orchestration |
| 105 | Container networking | 10 | service DNS |
| 106 | Container storage | 10 | named DB volume |
| 286 | Relational databases | 08 | inventory, transactions, ledger |
| 287 | PostgreSQL | 08 | Real DB |
| 295 | Indexing | 08 | Partial pending index |
| 297 | ACID | 08 | Atomic inventory/ledger/status |
| 298 | Transaction isolation | 08 | Read committed + row locking |
| 300 | Connection pooling | 07/10 | workers+8 |
| 311 | Git | 10 | repo setup |
| 312 | GitHub | 10 | repo/CI |
| 316 | GitHub Actions | 10 | config; execution pending |
| 347 | RCA | 09 | deliberate outage |
| 349 | Production readiness | 10 | gate checklist |
| 351 | Failure injection | 09 | lock/DB stop |
| 357 | Runbooks | 09 | docs |
| 376 | Structured logging | 09 | JSON slog |
| 377 | Correlation IDs | 07/09 | HTTP request ID |
| 414 | Threat model | 09 | docs |
| 416 | Performance engineering | 10 | real load, benchmark |
| 419 | Capacity modeling | 10 | introduced queue/worker/pool budgets |
| 420 | Load testing | 10 | load.py |
| 426 | CPU profiling | 10 | pprof |
| 427 | Memory profiling | 10 | pprof |
| 428 | Bottleneck identification | 10 | SQL locks, profile |
| 430 | Unit testing | 10 | Go/Vitest |
| 431 | Integration testing | 08/10 | real PG |
| 432 | E2E testing | 10 | HTTP + learner browser |
| 437 | Automated test frameworks | 10 | Go testing, Vitest |
| 438 | Test coverage | 10 | coverprofile |
| 441 | System design | 06–10 | RFC/diagrams |
| 445 | ADR | 10 | docs |
| 446 | RFC | 10 | docs |
| 449 | Architecture validation | 08/10 | integration evidence |
| 451 | Engineering trade-offs | 07/10 | admission and locks |
| 452 | NFRs | 10 | readiness |
| 470 | Evidence-based decisions | 08/10 | metrics |
| 477 | Inventory management | 08 | single stock pool |
| 479 | Transaction processing | 07–09 | durable journal |
| 483 | Transaction reconciliation | 08/09 | SQL ledger checks |

Advanced distributed transactions, actual Kafka/NATS, full retail checkout payments, multi-store offline sync, Kubernetes, GCP and production observability remain subsequent projects.
