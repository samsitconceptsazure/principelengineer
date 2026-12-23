# Labs 26–30 | Practical workbook
Complete from the repository root on macOS. Start with make up and make validate. Keep auto refresh off and run sequentially. Open a second terminal for logs. Every terminal needing variables must source .env.

~~~bash
set -a; source .env; set +a
API=http://127.0.0.1:8088
catalog() { curl -sS -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/catalog" | python3 -m json.tool; }
stats() { curl -fsS -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/resilience" | python3 -m json.tool; }
fault() { curl -fsS -H "Authorization: Bearer $API_TOKEN" -H "X-Lab-Token: $LAB_TOKEN" -H "Content-Type: application/json" -d "$2" "$API/api/v1/lab/fault/$1"; echo; }
quote() { curl -sS -w '\nHTTP %{http_code}\n' -H "Authorization: Bearer $API_TOKEN" -H "Content-Type: application/json" -d '{"sku":"QA-LOAD","quantity":2}' "$API/api/v1/quote"; }
~~~
Read 'before' and 'after' counter deltas, not absolute counts. If any previous fault left state open, clear all three, wait at least 5s, and call catalog until all sources live. Scripts automate recovery polling.

## Lab 26 — deadlines and healthy baseline (60 min)
**Objective:** distinguish caller deadline, attempt timeout, total logical budget and server readiness. 
1. Run make validate and catalog; confirm 11 rows, QA-LOAD available=1000000, price_minor=100, dependencies live. QA-NOSTOCK has null available; PER-002 inactive. quote returns HTTP 200, eligible true, total_minor 200. 
2. Inspect backend/internal/resilience/policy.go and gateway.go. Find the 400ms attempt timeout, 1600ms logical budget, three attempts, 5s gateway handler context. Find the context passed to downstream I/O, backoff and SQL.
3. Record stats, then run:
   ~~~bash
   fault inventory '{"mode":"delay","delay_ms":1300}'
   time catalog
   stats
   quote
   ~~~
   Inventory source stale and others live; three timeout attempts; expected ~1.4–1.6s on quiet host (<2.5s lab tolerance), not 3 × 1.3s. Quote HTTP 503, eligible false, null total. Domain readyz may still report UP.
4. Restore: fault inventory '{"mode":"normal"}'; wait and catalog until live; quote succeeds.
**Challenge:** compare 100ms and 1300ms delay. Explain why a client deadline is not a dependency readiness check. Evidence: baseline and degraded JSON, measured time and counters.

## Lab 27 — retry transient failure only (60 min)
1. Recover all domains. Capture stats.
2. fault inventory '{"mode":"flaky","failures":2}'; catalog; stats. Expected one admitted logical call, 3 attempts, 2 retries, successful live inventory; backoffs 70ms then 140ms plus 0–30ms jitter.
3. fault pricing '{"mode":"bad_request"}'; catalog; stats. One attempt, no retry, price stale, circuit remains closed. Restore pricing normal and catalog.
4. fault pricing '{"mode":"malformed"}'; catalog; stats. One attempt, invalid_dependency_response, stale price, breaker counts a failed logical call. Restore and recover.
5. Run make faults for automated validation of these and remaining policy features.
**Challenge:** inspect retry classifications (502/503/504 and network/timeouts; not 400/429/other 5xx). Explain why read-only requests are safe to retry and writes require idempotency. Calculate worst-case retry amplification across layers.

## Lab 28 — circuit breaker (60–75 min)
1. Ensure all domains live and stats inventory state closed.
2. fault inventory '{"mode":"unavailable"}'; for i in 1 2 3; do catalog >/dev/null; done; stats.
   Expected inventory open, 9 actual application-level attempts for three failed logical calls, consecutive_failures=3, open transition +1.
3. Immediately catalog and stats: inventory error circuit_open, open_rejected increases, attempts unchanged. If cooldown elapsed, repeat from recovered baseline.
4. fault inventory '{"mode":"normal"}'; sleep 5; catalog; stats. One half-open probe, then closed, transition counters increment; inspect logs for circuit transitions. 
   ~~~bash
   docker compose logs --tail=100 gateway
   ~~~
5. Try leaving unavailable past cooldown and make a probe request; one attempt, circuit reopens. Set normal then wait and recover.
**Challenge:** explain generation fencing (in-flight calls admitted in an old state cannot falsely close a newly opened circuit). Compare per-dependency breaker against a single global breaker.

## Lab 29 — bulkheads and cache semantics (75–90 min)
1. Warm live catalog. In the UI inspect sources and ages, then close or stop refresh.
2. fault inventory '{"mode":"delay","delay_ms":1300}'; launch burst:
   ~~~bash
   python3 - <<'PY'
   import sys
   sys.path.insert(0,'scripts')
   from smoke import snapshot
   from concurrent.futures import ThreadPoolExecutor
   with ThreadPoolExecutor(max_workers=16) as p:
       rows=list(p.map(lambda _: snapshot(),range(16)))
   print([r['dependencies'] for r in rows])
   PY
   stats
   ~~~
   Inventory peak <=4; bulkhead_rejected increases; no waiting queue. Catalog and pricing have independent slots, but a large burst can also saturate their own bulkheads. Catalog may return 503; do not assume every request succeeds. At least some healthy domains should remain live.
3. Warm optional cache followed by outage: stale data marked with age, never sold as confirmed. quote returns 503 until all dependencies live. QA-NOSTOCK always has unknown stock, not zero.
4. fault inventory '{"mode":"normal"}'; wait for recovery. Run make outage (Lab 30) to prove expiry and null values after age exceeds 4.5s in accelerated profile.
**Challenge:** calculate memory and downstream connection bounds for 10 gateway replicas. Compare bounded cache with a durable offline edge snapshot and explain consistency risks.

## Lab 30 — real outage, recovery and observability (75–90 min)
1. Ensure all faults normal. Run make outage. It temporarily recreates gateway with 2500ms cooldown and 4500ms TTL. It actually stops Inventory: HTTP 200 degraded, stale inventory; live quote 503; after 5s, unknown null values. Starts Inventory and waits for recovery. Then actually stops essential Catalog: HTTP 503, no catalog items, pricing live. Starts Catalog, verifies live quote. Exit trap restores normal config, recreates gateway and restarts web.
2. Verify docker compose ps; make validate. If restoration failed, docker compose start catalog inventory pricing; make up; docker compose restart web.
3. Compare docker compose logs --tail=100 gateway inventory catalog with metrics:
   ~~~bash
   curl -fsS -H "Authorization: Bearer $API_TOKEN" "$API/metrics"
   curl -fsS "$API/readyz"
   curl -fsS http://127.0.0.1:8090/readyz
   ~~~
   Metrics include attempts, retries, timeouts, rejects, cache hits, state (closed=0/open=1/half-open=2), peak and latency. Counters reset on process restart. Use response X-Request-ID to correlate logs across gateway and dependency. No Prometheus server is deployed; this is scrape-compatible text.
4. Run make test; make integration; inspect the GitHub Actions workflow. Push to your own repo and check all steps. Record actual results in your own lab notes; not all hosted/container tests ran during artifact generation.
5. Run make down; check containers removed; optionally make purge for full data reset.
**Challenge:** write a 10-minute incident review with detection, containment, recovery, prevention, SLO proposal and owner. Explain why an UP readiness check alone cannot measure success.

## Completion checklist
- [ ] Five lab evidence sets captured with before/after counters and errors.
- [ ] Explain timeout budget, retry amplification, circuit generations, bulkhead isolation.
- [ ] Demonstrate cache stale vs unavailable, live quote refusal, recover after process stop.
- [ ] Compare actual data-plane failures and readiness, inspect request logs/metrics.
- [ ] Write one ADR revision and discuss production gaps.
