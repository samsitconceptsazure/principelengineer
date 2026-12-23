# Troubleshooting and break-fix
Work from project root. Start Docker Desktop, source .env; set API=http://127.0.0.1:$API_PORT. Capture evidence before changes or destructive reset.

| Symptom | Diagnose | Fix/verify |
|---|---|---|
| Docker unavailable | docker version / docker info | launch Docker Desktop, rerun deploy |
| Port collision | lsof -nP -iTCP:3004 -sTCP:LISTEN | change .env host port, keep internal |
| DB unhealthy | docker compose logs db; pg_isready | confirm disk/memory/init; no purge unless disposable |
| Schema missing | docker compose exec db psql -U retail -d orders -c '\dt' | init runs only on fresh volume, review SQL, intentional reset only |
| 401 | API_TOKEN vs INTERNAL_TOKEN | paste correct token, recreate services if changed |
| 409 creating order | stable key changed payload | reuse original key+payload or new genuine intent |
| reserve_pending stuck | worker and inventory logs, GET details | start/recover inventory/worker, same key |
| charge_pending stuck | details inventory reserved, payment absent/unavailable, last_error | repair payment, do not release until known decline |
| confirm_pending stuck | payment charged, reservation state | recover inventory, retry same confirm; never refund unknown confirm |
| refund_pending stuck | payment charged/unavailable | repair payment, allow repeat refund, alert aged compensation |
| release_pending stuck | invoice declined/refunded, inventory reserved | restore inventory, repeat release; never manually replenish blindly |
| completed vs compensated | inspect history, reservation and payment | compensated is not purchase success; amount original quote, payment refunded or declined |
| duplicate/lease expired | history claims, worker logs, ledger | expected replay; stale fence protects state; verify one charge |
| unexpected HTTP 409 internal | compare participant key, payload, terminal states | investigate inconsistent manual changes; do not bypass invariant |
| 2PC prepared transaction stuck | SELECT gid,database FROM pg_prepared_xacts | only rollback identified demo GID if failed vote/cleanup; never arbitrary prepared xact |
| UI empty | token, browser network /api/v1/orders, /products | refresh, restore dependencies, same-origin proxy |
| Go integration skipped | TEST_*_URL not set | scripts/integration.sh creates isolated seeded DBs |
| Vite build error | node --version; npm ci | use Node 22, retain lockfile |
| Crash lab remains paused | grep LAB_PAUSE_AFTER_CHARGE .env, logs | set false, recreate worker, allow lease expire |
## Incident ticket
Baseline stock, saga, payment, readyz. Stop payment; see 202 accepted/reserved and charge_pending. Correlate IDs and retry. Start payment, wait completed, compare one ledger row and stock. RCA: failure across service boundary, uncertain outcome; recovery same key not compensation. Crash drill: charge committed then worker killed before checkpoint; lease expiry and repeat safe. Prevent recurrence with dependency protection, pending-age/compensation alert, reconciliation and runbook.
