# Validation scenarios and evidence checklist
| ID | Lab | Action | Expected outcome |
|---|---:|---|---|
| T01 | 06 | Run demo with unbuffered channel | All 12 processed |
| T02 | 06 | Run buffer 4, workers 4 | All 12 processed, order not guaranteed |
| T03 | 06 | Demo cancel-after 100ms | Partial work, no goroutine hang |
| T04 | 07 | POST valid single | 202 and durable request key |
| T05 | 07 | POST 20 valid jobs | All terminal, pool bounds satisfied |
| T06 | 07 | GET summary with load | peak_active ≤ workers, queued ≤ cap |
| T07 | 07 | Replay identical batch | Same IDs, no new stock deduction |
| T08 | 08 | 8 contenders for fresh 5 stock | 5 completed, 3 rejected, stock 0 |
| T09 | 08 | 20 contenders in isolated integration | 5 completed, 15 oversell rejections |
| T10 | 08 | 8 simultaneous identical keys | One durable ID |
| T11 | 08 | Same key, different quantity | 409 |
| T12 | 08 | New input + conflicting input in batch | Entire admission rolls back; GET new key 404 |
| T13 | 08 | Unknown/inactive SKU | Terminal unknown_sku/inactive_sku; no ledger |
| T14 | 08 | Query reconciliation SQL | 0 ledger discrepancies and no negative stock |
| T15 | 08 | Go race detector repeated | PASS, no reported race |
| T16 | 09 | Hold row lock, cap 10, submit 10 then 1 | 202, then 429, Retry-After |
| T17 | 09 | Context deadline waiting on SQL lock | Rollback; pending retained, stock unchanged |
| T18 | 09 | Stop API while lock held | Accepted rows pending; no partial sale |
| T19 | 09 | Release lock, start API | Pending rows become terminal |
| T20 | 09 | Stop DB | health 200, ready 503, data 503 |
| T21 | 09 | Restart DB | Ready/data 200, worker reconnect |
| T22 | 10 | Invalid input, >100 batch, oversized JSON | 400 / 413; 415 on wrong content type |
| T23 | 10 | Frontend tests/build | Six tests and production dist |
| T24 | 10 | Go test + benchmark + pprof | Race clean; actual measurements; profiles readable |
| T25 | 10 | 100-job HTTP load | All 100 terminal, stock enough, record throughput |
| T26 | 10 | Full Docker Compose | db/api healthy, web reachable, non-root API |
| T27 | 10 | Browser form and replay | 202, journal terminal, no duplicate key effect |
| T28 | 10 | Cleanup normal then inspect volume | Project containers gone; durable data retained |
| T29 | 10 | Optional purge on disposable data | Only project volume removed |
See validation-report.md for executed tests vs learner-only procedures. The smoke script consumes synthetic stock; rerunning on QA-RACE stock 0 produces expected all rejections.

## Student evidence
1. Go toolchain and channel demo output.
2. API request/202 response and request ID.
3. Worker pool snapshot under controlled lock.
4. Scarce-stock before/after dashboard and ledger SQL.
5. Replay/conflict response with same key.
6. 429 with Retry-After and durable backlog.
7. Stop/restart API and DB; before/pending/after terminal results.
8. Go integration, race detector and frontend tests.
9. Benchmark + profiling output (environment and config identified).
10. Compose ps, browser network, GitHub Actions and cleanup evidence when executed.

These are learner evidence tasks, not fabricated console screenshots.
