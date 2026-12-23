# Troubleshooting and incident runbook
Use root directory, Docker Desktop running, set -a; source .env; set +a, API=http://127.0.0.1:$API_PORT. Preserve evidence before destructive changes.

| Symptom | Diagnosis | Fix / verify |
|---|---|---|
| Docker missing | docker version / docker info | launch Docker Desktop; rerun deploy |
| Port collision | lsof -nP -iTCP:3003 -sTCP:LISTEN (repeat relevant ports) | change .env host port, not container ports |
| API readyz 503 | docker compose logs db api; inspect pg_isready and schema | restore DB, verify init file; do not purge live data |
| NATS health DOWN | curl -i localhost:8222/healthz; docker compose logs nats | start NATS, check disk/volume; verify JetStream |
| HTTP 401 | check API_TOKEN in .env and browser field | paste demo token; do not log token |
| HTTP 202 then stuck queued, outbox pending | GET overview, SQL published_at NULL, publisher logs | check publisher and NATS; restart dependency, wait for drain |
| 202 then queued, created event published | eventctl info (consumer pending/ack_pending), worker logs | start/repair worker; verify durable state; monitor retention expiry |
| NATS publish retry | broker storage cap/connection; /jsz, logs | restore broker or capacity; do not delete stream to force success |
| Fetch retry or no consumer | eventctl info; docker compose logs worker nats | restart worker; verify stream/consumer, same persistent volume. If broker state lost, escalate reconciliation |
| Completed but client uncertain | GET by original key; inspect inbox | identical POST returns original state; don't use new key unless truly new order |
| HTTP 409 | existing order key payload mismatch / replay not failed | use original normalized payload; replay only failed |
| Rejected 200 | inspect reason | business invalid, inactive, insufficient stock; don't replay terminal rejection |
| QA-RETRY stays queued | grep LAB_ .env; worker retry logs | check retry config and NATS worker, wait >3s |
| QA-DLQ fails | expected if permanent fault set; check DLQ reason | edit .env LAB_PERMANENT_SKU=; force-recreate worker; replay same failed key |
| Replayed order fails again | fault still set or error persists | repair before replay; old DLQ kept, new generation may fail again |
| Malformed event | worker log quarantined, dead_letters reason invalid_event | fix producer schema, never blindly re-publish raw poison |
| Negative stock / mismatch | SQL product check and inbox integrity | stop mutation, investigate; never invent inventory recovery |
| NATS healthy but no data after reset | compare volumes; DB and broker must be restored consistently | reconcile published but unprocessed; purge BOTH only if disposable |
| UI not updating | check API token and refresh, DevTools /api/v1/overview | same-origin proxy; reconnect and enable auto-refresh |
| Go integration skipped | TEST_DATABASE_URL missing | use scripts/integration.sh, seeded temp DB |
| npm build failure | node --version; npm ci; npm run build | Node 22, lockfile; do not delete lock to hide failures |
| Disk fill | docker compose exec nats df -h; host Docker disk | capacity review, preserve DB/events; no global prune |

## Break/fix ticket template
Baseline: readyz, overview, eventctl info, stock, order state. Incident: dependency stopped, command and X-Request-ID, queue/lag before/after. Diagnose: distinguish unavailable publisher vs durable consumer lag vs failed business state. Fix: start service, wait and verify existing order completes; on DLQ correct fault then replay. RCA: outage isolated from acceptance by outbox; post-commit duplicate protected by inbox. Prevention: pending age/lag alerts, capacity and retention review, reconciliation, recovery drill. Capture timestamps and measured restoration, do not imply SLA from one experiment.
