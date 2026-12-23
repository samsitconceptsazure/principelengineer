# Troubleshooting and console verification
| Symptom | Diagnose | Fix |
|---|---|---|
| Docker unavailable | docker info | Start Docker Desktop/daemon |
| Required .env missing | test -f .env | Copy example, local URI-safe password |
| Port occupied | lsof -nP -iTCP:8082 -sTCP:LISTEN | Stop native process or change Compose port; Vite proxy still assumes 8082 |
| Build/network error | docker compose build --progress=plain | Verify network, image tags, disk, CPU architecture; avoid real token in source |
| DB password mismatch | docker compose logs db | Existing data volume retains prior password; use matching credential or intentionally purge only lab |
| API 503 | /healthz vs /readyz and logs | Restore DB/schema; make reseed (inserts missing rows only) |
| Proxy 502 after API recreate | curl direct API; logs web | Restart web to re-resolve api service DNS |
| POST 202 but no completion | get by key, summary, queue age, DB locks | 202 is acceptance; wait/poll; resolve lab lock; check workers/poll/timeouts |
| 409 conflict | compare stable key and immutable payload | Same key only for same SKU/store/qty; New keys intentionally create new sales |
| 429 backlog | summary max_pending; check pending and DB lock | Retry same keys after backoff; do not blindly increase cap |
| Rejected insufficient_stock | inventory + transaction reason | Expected business outcome; no duplicate retry with new key to bypass rejection |
| Unknown/inactive SKU | inventory records | Correct product selection; new intent needs new key |
| No-claim attempts > 0 | pool counters | Expected scan races; distinguish terminal decisions and attempts |
| DB tests skipped | TEST_DATABASE_URL | run scripts/integration.sh; isolated DB automatically created |
| Go benchmark noisy | rerun identical dataset/config | Separate simulated I/O benchmark and real HTTP experiment |
| pprof unavailable | native PROFILE_ADDR / curl | opt-in native loopback; do not expose via web |
| React load unavailable | DevTools Network, curl /readyz | verify same-origin proxy, DB availability; stale data marked |
| Race test fails after experiment | git diff | revert unsafe mutex/channel change, rerun go test -race |
| QA-RACE stock=0 | psql inventory | Expected prior sales; use fresh disposable volume only with explicit purge |
| Disk low | docker system df, df -h . | Remove identified lab data/images only; no global prune |
| Go/Node version or ARM | go version, node -v, uname -m | install compatible version, use multi-arch images |

## Console verification
Docker Desktop → Containers → sams-edge-transactions → db/api/web status and logs, Images → built images, Volumes → sams-edge-transactions_retail_data. CLI is docker compose ps/logs. Browser DevTools → Network (POST batch, GET summary/journal) → inspect 202, request ID, terminal status; 429 Retry-After. PostgreSQL CLI via docker compose exec db psql -U engine -d retail; inspect \d inventory, \d retail_transactions, \d sales_ledger. No cloud console required. Labels may differ by version.

Evidence: capture before/after summary, row counts, queue/worker settings, status results, lock and timeout, recovery, race/benchmark outputs. No simulated screenshots presented as real.
