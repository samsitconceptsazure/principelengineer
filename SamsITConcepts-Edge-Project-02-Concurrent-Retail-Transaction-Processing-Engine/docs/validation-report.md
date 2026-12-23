# Project 02 validation report

**Executed environment:** Linux amd64, Go 1.24.11, Node 24.24.0/npm 11.21.3, actual PostgreSQL 16.16 native disposable instance. Intended learner environment macOS/Linux with Go 1.24.11+, Node 22 LTS, Docker Compose. Native DB was initialized with real schema and seed SQL, not a mocked database or cloud simulation.

| Check | Result | Evidence |
|---|---|---|
| Go modules and build, vet | PASS | Compiled engine and demo |
| Concurrency demo | PASS | 12/12 with four workers; 8/40 completed in one 100ms cancellation trial (timing variable) |
| Go race tests and repeated pool tests | PASS | Ten repeated race runs for bounded pool/cancellation; handler tests and real DB test |
| DB schema and seed | PASS | 12 synthetic SKUs |
| Concurrent replay / conflict / atomic admission | PASS | Real PG integration; eight concurrent same-key requests; conflict and backlog rejected atomically |
| Cancellation rollback | PASS | Real PostgreSQL row lock, deadline, pending + stock unchanged |
| Oversell test | PASS | 20 competing for 5 units: 5 completed, 15 insufficient-stock rejected; 2 extra invalid-SKU rejects; exactly 5 ledger rows |
| Engine package coverage | 78.7% | Cataloged run with real DB and -race; main wiring not covered |
| Direct real HTTP acceptance | PASS | 8 contenders for 5 units: 5 completed/3 rejected, 0 remaining stock; concurrent replay, conflict, invalid input/business rejects |
| Vite proxy HTTP acceptance | PASS | Repeated after scarce SKU consumed: 0 completed/8 rejected, expected; no negative stock |
| Frontend unit tests and build | PASS | 6 tests / TypeScript + Vite build |
| Real HTTP load | PASS | 100/100 completed, no pending/rejected, peak 4 workers |
| Go benchmark | PASS | 1/4/8 workers simulated I/O benchmark and validation benchmark |
| CPU/heap profiling | PASS | Go benchmark CPU and allocation profiles analyzed with go tool pprof; native goroutine endpoint also reachable |
| DB outage/recovery | PASS | health 200; ready and summary 503; readiness 200 on restart |
| Graceful process restart + durable pending replay | PASS | Stopped API; deliberately inserted pending fixture in actual DB while stopped, restarted same engine, completed fixture |
| Ledger reconciliation | PASS | 0 discrepancies after recovery fixture |
| Browser interaction | NOT COMPLETED | Headless Chromium verification did not complete in environment; portable learner test supplied; no claim of UI E2E execution |
| Exact Compose lock/admission/restart walkthrough | NOT RUN | Native lock cancellation and cap tested separately; Docker absent |
| Full Docker build, Nginx and Compose | NOT RUN | Docker CLI/daemon absent; prepared configuration and CI |
| macOS ARM64 / specific workstation | NOT RUN | Learner tests required |
| GitHub Actions | NOT RUN | Requires repo/push; workflow included |
| Security scans/production hardening | NOT RUN | Local training scope; no vulnerability/production claim |

## Observed local measurements
Actual native HTTP test (100 QA-LOAD transactions, 20/job batch, 4 clients, 4 workers): 100 completed, 0 rejected/pending; observed 70.25 tx/s over 1.42s (including admission and polling), batch admission P50 194.90 ms and P95 318.78 ms, peak active 4, engine errors 0. Workload is tiny and targets one SKU; no enterprise SLA.

Go worker benchmark (simulated 1ms I/O, 32 jobs/operation; not real PostgreSQL):
| Workers | Mean operation |
|---:|---:|
| 1 | 66.82 ms |
| 4 | 13.15 ms |
| 8 | 8.10 ms |

Validation microbenchmark 100 items: ~121.84 μs/op, 6701 B/op, 9 allocs/op. CPU profile showed regex matching among hottest functions; allocation profile pointed to ValidateBatch map allocation. These are one run; do not infer production capacity or extrapolate linearly. Compare same-host tests.

## Evidence files
- [Real DB/race tests](evidence/go-real-test.txt)
- [Direct HTTP](evidence/direct-http-smoke.txt)
- [Vite proxy](evidence/vite-proxy-smoke.txt)
- [HTTP load](evidence/real-http-load.txt)
- [Go benchmarks](evidence/go-benchmark.txt)
- [pprof](evidence/pprof-analysis.txt)
- [Failure/recovery](evidence/failure-recovery.txt)
- [Frontend tests/build](evidence/frontend-tests-build.txt)

To reproduce optional browser: install Python virtualenv and Playwright (not in default package dependencies):
```bash
python3 -m venv .venv
source .venv/bin/activate
pip install playwright
python -m playwright install chromium
python scripts/browser-acceptance.py
# native: BASE_URL=http://127.0.0.1:5174 python scripts/browser-acceptance.py
```
It submits synthetic QA-LOAD transactions, waits for completion, replays the same keys and filters status. Results remain in the journal. Actual browser test is pending; frontend functionality was compiled/unit tested and API through Vite proxy verified. No fabricated screenshots. User should run full Docker/native browser verification and record evidence.
