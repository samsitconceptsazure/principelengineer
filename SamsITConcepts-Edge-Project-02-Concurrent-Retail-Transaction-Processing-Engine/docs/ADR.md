# Architecture decision records
| ID | Decision | Alternatives and consequences |
|---|---|---|
| 002-01 | Go standard net/http | Reuse framework Gin from Project 01 vs stdlib: fewer dependencies and Go route/context practice; manual validation. |
| 002-02 | PostgreSQL durable pending | Channel only loses accepted jobs; external broker adds cross-system complexity. Polling adds contention. |
| 002-03 | Bounded goroutines + buffered queue | Unlimited goroutines risk exhaustion; fixed caps require capacity tuning. |
| 002-04 | Coalesced wake + ticker | Wake only can be lost; periodic scan recovers missed hints, incurs DB scans. |
| 002-05 | Mutex for map/counters + WaitGroup | Channel-only state actor possible; mutex simpler, SQL handles cross-process correctness. |
| 002-06 | Per-job SQL transaction and SKU row lock | Local mutex inadequate across replicas; optimistic conditional UPDATE also viable. Row lock serializes hot SKU. |
| 002-07 | Unique stable request key + immutable payload | Duplicate client intent with new keys cannot be detected. Conflict 409; same key retry safe within DB. |
| 002-08 | Admission advisory lock + cap | Atomic admission across local clients; throughput bottleneck; production shard by tenant or external queue. |
| 002-09 | Integer INR paise | Avoid float rounding; one currency lab scope. |
| 002-10 | Cancel workers at shutdown, preserve durable pending | Drain could exceed termination budget; pending replay on restart. |
| 002-11 | Compose local; pprof opt-in loopback | Kubernetes later; no external exposure, no HA/auth claim. |
| 002-12 | Separate inventory from Project 01 | Same SKU conventions, independent lab; later catalog event sync and per-store inventory semantics. |
