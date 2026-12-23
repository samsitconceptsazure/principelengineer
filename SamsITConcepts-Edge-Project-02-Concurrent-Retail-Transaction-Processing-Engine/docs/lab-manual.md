# Five hands-on labs — Project 02 (global labs 06–10)

Estimated 7–10 hours. Source is fully provided; implement, alter and test each layer yourself. Output snippets are expected/illustrative unless marked measured in validation-report.md. Use only disposable synthetic data.

## macOS installation and native workflow

1. Install Docker Desktop from its installer or `brew install --cask docker`; launch application. Verify `docker info`, `docker compose version`. Linux: Docker engine/Compose v2. 4+ cores, 8 GB RAM, 10–20 GB disk recommended.
2. Install developer tools when absent: `xcode-select --install` (macOS); Go 1.24.11 or compatible newer, Node 22 LTS and Python 3. Homebrew: `brew install go node@22 python3`; then `export PATH="$(brew --prefix node@22)/bin:$PATH"`.
3. Check `go version; node -v; npm -v; python3 --version; git --version; uname -m`. Apple Silicon uses ARM64 images where supported. Avoid forced x86 emulation unless necessary.
4. Extract ZIP, enter project root, `cp .env.example .env`; use a disposable 12–64-character alphanumeric password (URI safe). Changing password does not update existing PostgreSQL volume; use matching credentials or intentionally reset disposable data.
5. Check ports (default 3001, 8082, 54330, 5174, optional pprof 6062): `lsof -nP -iTCP:8082 -sTCP:LISTEN`. Adjust Compose .env ports if needed; native Vite expects 8082.

### Native development (DB container only)

Terminal A:
```bash
docker compose up -d --wait db
docker compose ps db
```

Terminal B (project root):
```bash
set -a; source .env; set +a
export DATABASE_URL="postgresql://engine:${POSTGRES_PASSWORD}@127.0.0.1:${DB_PORT:-54330}/retail?sslmode=disable"
export HTTP_ADDR=127.0.0.1:8082
export PROFILE_ADDR=127.0.0.1:6062
cd backend
go mod download
go run ./cmd/engine
```

Terminal C:
```bash
cd frontend
npm ci
npm run dev
```

Browse http://localhost:5174. Native API directly http://localhost:8082. Vite proxy avoids CORS. Ctrl+C in B and C before full Compose to avoid ports/duplicate workers. Optional pprof is loopback-only and not proxied.

## Lab 06 — Goroutines and channels (60–90 min)

**Business objective:** process multiple POS transactions concurrently.
**Technical objective:** fan-out/fan-in, channel ownership, buffered/unbuffered channels, blocking and cancellation.

From backend:
```bash
go build ./...
go run ./cmd/concurrency-demo -jobs 12 -workers 1 -buffer 0
go run ./cmd/concurrency-demo -jobs 12 -workers 4 -buffer 4
go run ./cmd/concurrency-demo -jobs 40 -workers 2 -buffer 2 -cancel-after 100ms
```
First two complete 12/12 (order may differ); last cancels before 40 completions. Measure with time go run; compilation overhead makes short runs noisy, so build binary to /tmp/concurrency-demo for comparison. Demo uses synthetic sleep to emulate I/O, not actual transaction processing.

**Code exercise:** open cmd/concurrency-demo/main.go; change buffer between 0 and 16; trace producer closing input and WaitGroup closing results; add a worker identifier to each result; explain why the consumer must not close input. Restore valid code. Trace real pool.go: jobs channel carries durable IDs; wake channel coalesces hints; select handles context, ticker and wake. Channel is a scheduler, not the source of truth.

Acceptance: both configurations complete, cancellation exits promptly, explanation of happens-before and channel ownership. Save terminal outputs; clean /tmp binary.

## Lab 07 — Develop a concurrent worker pool (90–120 min)

**Business objective:** handle bursts without unbounded goroutines.
**Technical objective:** worker cap, queue capacity, dispatcher and durable admission.

Start native or Compose stack. QA-LOAD starts with 1,000,000 units. In another terminal:
```bash
export API=http://127.0.0.1:8082/api/v1
PREFIX="POOL-$(date +%s)"
python3 scripts/generate-batch.py --prefix "$PREFIX" --sku QA-LOAD --count 20 |
 curl -si -X POST "$API/transactions/batch" -H 'Content-Type: application/json' --data-binary @-
curl -s "$API/summary"
curl -s "$API/transactions/$PREFIX-001"
```
Expected HTTP 202; rows may initially be pending. Poll until completed; total_minor=100 for one QA-LOAD unit. Peak_active ≤ workers and queued ≤ queue_capacity. Fast jobs may finish before UI refresh; peak count captures activity.

Open dashboard, select QA-LOAD, 20 jobs, qty 1, STORE-001; Submit. Verify journal/inventory. Submit again with same prefix (idempotent replay). Select New keys for a new transaction.

**Code exercise:** inspect NewPool, dispatch and worker. Explain scheduled map deduplication, queue capacity and non-blocking wake. Adjust WORKERS=1, then 4, then 8 and QUEUE_CAPACITY=2/16 in .env. Recreate API and web:
```bash
docker compose up -d --force-recreate --wait api web
python3 scripts/load.py --count 100 --batch 20 --clients 4
```
If native, restart API with env overrides; use --url http://127.0.0.1:8082. Compare measured throughput, errors, peak workers. Use QA-LOAD; same-SKU SQL row contention may reduce scaling. Run `cd backend && go test -race -v ./internal/engine -run TestBoundedWorkersAndRetry`. Harmless no-claim attempts occur when a scan observes a row before another worker commits. Attempts are not unique sales.

Acceptance: bounded concurrency, all accepted jobs reach terminal state, replay no extra deduction, measured configs. Lab 09 shows full queue under blocked DB lock.

## Lab 08 — Mutexes, WaitGroups and synchronization (90–120 min)

**Business objective:** prevent overselling and duplicate sales.
**Technical objective:** local mutex vs SQL transaction/row lock, idempotency, race detection, WaitGroup.

On clean seed (QA-RACE has 5), dashboard select QA-RACE, batch size 8, qty 1. Submit and wait. Expected 5 completed, 3 rejected, stock=0. If already used, successes=min(starting stock,8); don't reset stock alone because accounting will be wrong.

```bash
docker compose exec db psql -U engine -d retail
```
```sql
SELECT sku,stock FROM inventory WHERE sku='QA-RACE';
SELECT status,count(*) FROM retail_transactions WHERE sku='QA-RACE' GROUP BY status;
SELECT count(*) AS sales,sum(quantity) AS units,sum(total_minor) AS revenue_paise FROM sales_ledger WHERE sku='QA-RACE';
SELECT count(*) AS ledger_inconsistencies
FROM retail_transactions t LEFT JOIN sales_ledger l ON l.transaction_id=t.id
WHERE (t.status='completed' AND (l.transaction_id IS NULL OR l.total_minor<>t.total_minor)) OR (t.status<>'completed' AND l.transaction_id IS NOT NULL);
\q
```
Clean expected 5 ledger rows, 5 units, revenue 1250 paise, inconsistency count 0. All prices integer INR minor units.

Run integration using isolated disposable DB:
```bash
./scripts/integration.sh
cd backend
go test -race -count=10 ./internal/engine -run 'TestBoundedWorkersAndRetry|TestCancellation'
cd ..
```
Tests concurrent duplicate keys, atomic batch rollback, 20 contenders for 5 units, one ledger per completion, rollback while lock blocks worker.

**Code exercise:** identify mutex-protected metrics/map, WaitGroup.Add before worker launch, channel closure by dispatcher, SQL lock around inventory read. In temporary branch, remove mutex from metrics (expect race detector report, never deploy unsafe version); revert and retest. Explain local mutex (one process) vs DB lock (all clients/processes). Try same key with modified quantity: 409; identical key: 202 original row; unknown/inactive SKU: terminal rejected.

Acceptance: no negative stock, one ledger record per completed job, reconciliation=0, restored race test passes.

## Lab 09 — Context cancellation, backpressure and graceful shutdown (90–120 min)

**Business objective:** protect service during overload/shutdown; accepted work must survive.
**Technical objective:** request deadline, job context, database rollback, bounded backlog, recover interrupted work.

Full Compose, no native API. Stop other traffic. Set .env WORKERS=2, QUEUE_CAPACITY=2, MAX_PENDING=10, JOB_TIMEOUT_MS=15000, POLL_MS=500. Recreate:
```bash
docker compose up -d --force-recreate --wait api web
curl -s http://localhost:8082/api/v1/summary
```
Ensure pending=0. Terminal A holds a row lock:
```bash
docker compose exec db psql -U engine -d retail
```
```sql
BEGIN;
SELECT sku,stock FROM inventory WHERE sku='QA-LOAD' FOR UPDATE;
-- Keep transaction open while running terminal B.
```
Terminal B:
```bash
API=http://127.0.0.1:8082/api/v1
PREFIX="HOLD-$(date +%s)"
python3 scripts/generate-batch.py --prefix "$PREFIX" --sku QA-LOAD --count 10 |
 curl -si -X POST "$API/transactions/batch" -H 'Content-Type: application/json' --data-binary @-
python3 scripts/generate-batch.py --prefix "$PREFIX-EXTRA" --sku QA-LOAD --count 1 |
 curl -si -X POST "$API/transactions/batch" -H 'Content-Type: application/json' --data-binary @-
curl -s "$API/summary"
```
Expected 202, then 429 Retry-After: 2, pending=10, active≤2, queued≤2. Replay first batch with same keys still 202. Status pending even while worker waits; if pending occupied by prior work, wait until zero first.

While lock remains:
```bash
docker compose stop api
docker compose exec -T db psql -U engine -d retail -c "SELECT status,count(*) FROM retail_transactions WHERE request_key LIKE '$PREFIX-%' GROUP BY status;"
```
Expected 10 pending, no bookings because stock lock held. API stops admitting HTTP, cancels workers, WaitGroup joins. Terminal A: ROLLBACK; then quit. Terminal B:
```bash
docker compose start api
docker compose restart web
curl -s "$API/summary"
curl -s "$API/transactions/$PREFIX-001"
```
Poll until all 10 completed; verify stock deduction exactly ten. Resubmit extra with identical key after drain; now accepted. Re-run reconciliation SQL. Restore default WORKERS=4, QUEUE_CAPACITY=16, MAX_PENDING=1000, POLL_MS=200, JOB_TIMEOUT_MS=5000; recreate API/web.

DB outage and recovery:
```bash
docker compose stop db
curl -si http://127.0.0.1:8082/healthz  # 200
curl -si http://127.0.0.1:8082/readyz   # 503
curl -si http://127.0.0.1:8082/api/v1/summary # 503
docker compose start db
# retry readiness until 200; refresh dashboard
```
**Code exercise:** TestCancellation, inspect context.WithTimeout and defer rollback. Explain why shutdown need not drain in-memory queue, timeout after commit may be ambiguous, and same-key retries. Write RCA for intentional outage. This exact Compose lock/stop sequence is a learner test; native integration proves cancellation rollback and restart test proves pending replay.

Acceptance: 429 cap, durable pending and no partial stock change, recovery, correlated 503/health evidence.

## Lab 10 — Benchmarking, race detector and pprof (90–120 min)

**Business objective:** find bottlenecks using evidence.
**Technical objective:** test, Go benchmark, CPU/memory profile, real HTTP load, build/release.

```bash
make unit
make integration
make validate
cd backend
go test -race -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go test ./internal/engine -run '^$' -bench . -benchmem -benchtime=1s
go test ./internal/engine -run '^$' -bench BenchmarkValidateBatch -benchtime=2s -cpuprofile=cpu.prof -memprofile=mem.prof
go tool pprof -top cpu.prof
go tool pprof -top -alloc_space mem.prof
cd ..
```
Worker benchmark uses synthetic 1ms I/O, not DB. Compare 1/4/8 workers. Real HTTP:
```bash
python3 scripts/load.py --count 100 --batch 20 --clients 4
```
Records terminal throughput including polling, admission P50/P95 and peak workers. Record hardware, worker count, duration and errors. Use QA-LOAD; these synthetic committed sales remain in journal.

For native pprof, stop Compose API/web; leave DB and start native API with PROFILE_ADDR=127.0.0.1:6062 (see native setup). While load runs:
```bash
curl -s 'http://localhost:6062/debug/pprof/goroutine?debug=1'
go tool pprof -top 'http://localhost:6062/debug/pprof/profile?seconds=10'
go tool pprof -top 'http://localhost:6062/debug/pprof/heap'
```
Idle profile isn't representative. Keep profiler loopback only. Discuss CPU versus row-lock waiting, race overhead, GC, pool sizing and backpressure.

Full packaging: stop native processes; run make up, docker compose ps, docker compose exec api id (non-root), make validate. Review GitHub workflow when pushed. Record test evidence, then make down or destructive make purge for clean lab. No global prune.

Acceptance: race detector, DB integration, six frontend tests/build, benchmark, pprof analysis, deployment and cleanup proof; disclose unexecuted checks.
