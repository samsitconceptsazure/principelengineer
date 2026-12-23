# Production readiness and runbooks
## Design targets — not SLA or production guarantees

| Indicator | Target / measurement |
|---|---|
| Admission success | accepted eligible requests / eligible requests; classify 409/429 separately; local target all valid batches under cap |
| Processing completion | terminal jobs / accepted jobs over observation window; measure oldest pending age in SQL |
| Correctness | zero negative stock or ledger inconsistencies |
| Admission P95 | record actual batch latency; proposed local <500ms for batch of 20 |
| End-to-end latency | record terminal time; target local 100 jobs within 30s |
| Worker cap | peak active ≤ configured workers; queued ≤ queue_capacity |
| Reliability | liveness independent, ready 503 on DB outage, pending recovered on restart |
| SLO/SLA | lab only; no contractual SLA, no HA or RPO/RTO guarantee |
| Cost | local workstation; no cloud resources; compare worker count and DB resource utilization |

Queue age SQL:
```sql
SELECT count(*) AS backlog, max(now()-created_at) AS oldest_pending_age
FROM retail_transactions WHERE status='pending';
```
Reconciliation:
```sql
SELECT count(*) AS bad
FROM retail_transactions t LEFT JOIN sales_ledger l ON l.transaction_id=t.id
WHERE (t.status='completed' AND (l.transaction_id IS NULL OR l.total_minor<>t.total_minor)) OR (t.status<>'completed' AND l.transaction_id IS NOT NULL);
SELECT sku,stock FROM inventory WHERE stock<0;
```
Future SRE metrics: queue age histogram, submission rate/429, completion latency histogram, DB wait events, pool saturation, rejection reason, retry/no-claim, per-tenant throughput and error budget. Process counters reset on restart, and samples do not provide exact live DB counts. No Prometheus in this lab; Project 25 adds OTel.

## Runbook: stuck queue / overload
Check /readyz, summary, logs, DB pg_stat_activity:
```sql
SELECT pid,wait_event_type,wait_event,state FROM pg_stat_activity WHERE datname='retail';
```
Inspect oldest age and lock wait. Do not increase workers blindly for hot row contention. 429 means cap; backoff, retry same keys. Resolve known lab lock via ROLLBACK in owner session; never terminate unrelated DB sessions. For persistent errors, investigate code/config; no automatic DLQ, so production must add retry policy and escalation. Confirm terminal and reconciliation.

## Runbook: DB outage
Check healthz/readyz separately (200/503); inspect compose ps/logs; restart DB, poll readyz then summary. Pending jobs replay. HTTP timeout/503 may be ambiguous; fetch key or resubmit same payload. Verify ledger and stock.

## Runbook: graceful restart
Stop accepting HTTP, worker context canceled, WaitGroup joins; docker compose stop api. Check pending durable rows, start api, poll; restart web only if proxy stale after API recreation. Test no partial writes and duplicate entries. Volume survives normal down.

## Backup
mkdir -p artifacts; docker compose exec -T db pg_dump -U engine -d retail > artifacts/retail-backup.sql
Restore to a separate disposable database; validate counts/invariants before any real restore. Do not purge data for application rollback.

## Readiness gates
Implemented: source, schema, typed API, pool bounds, atomic booking, idempotent keys, real DB tests, graceful cancellation, loopback profile, docs and CI config. Pending before production: authentication, tenant isolation, external payment safeguards, multi-region HA, robust migration tooling, least privilege, telemetry/alerts, automated DLQ, security scans, immutable digests, disaster recovery exercise, real platform load and external contract tests.

RCA exercise: deliberately stopped database. Impact: service data operations 503; liveness 200; accepted pending durable. Detection: readiness, logs and request ID. Mitigation: start DB, verify recovery and ledger; prevention: HA, DB alerts, dependency budget and recovery runbook. Attach measured timeline from learner experiment.
