# Troubleshooting runbook
| Symptom | Diagnose | Fix |
|---|---|---|
| Docker unavailable | docker info | Start Docker Desktop and wait |
| Port conflict | lsof -nP -iTCP:3006 -sTCP:LISTEN; check 8087/54335 | Stop conflicting local stack or update mapping and scripts |
| App startup unhealthy | docker compose ps; logs api db | Check DB creds/schema, make up |
| API 401 | token vs .env | Enter API bearer; restart if env changed |
| API readiness 503, liveness UP | logs db; getent hosts db; nc db 5432 | Start DB; poll readiness; investigate schema/DB creds |
| Catalog 503 | DB query may time out even if TCP works | Check SQL count, pg pool, DB service availability |
| Browser 502 | API stopped/stale resolved address | start api; docker compose restart web after API recreation |
| No cgroup values | cat /proc/self/cgroup; ls /sys/fs/cgroup | cgroup v1/unavailable in environment; show unavailable, use docker stats |
| Memory bigger than expected | ps RSS vs Go heap vs cgroup memory | Scope differs, page cache/runtime overhead; compare deltas |
| Load average high but low process CPU | uptime and ps state | inspect VM load, blocked tasks, quota; load average != percentage |
| strace/ip/ss permission denied | nonroot/capabilities/seccomp | Use non-invasive ps/procfs/getent/nc; don't elevate |
| FD count differs | /proc/PID/fd changes during read | observe repeated snapshots; avoid hard-coded counts |
| Disk workload missing | duration completed; find tmp files during run | run one 20s workload and observe concurrently |
| Disk leftover after hard kill | find /tmp -maxdepth 2 -path '/tmp/samsit-p07-load-*/bounded.bin' | stop lab workloads; inspect exact file path, remove only verified lab file or recreate API container |
| SQL table missing | docker compose logs db; psql count | SQL init executes only on new volume; purge only disposable data then up |
| New password with old PG volume | auth logs | restore original password or intentionally purge data |
| Outage interrupted | docker compose ps | docker compose start db api; make validate |

## Incident procedure
Check user impact, compare health vs readiness, inspect logs and curl status; inspect process and resource constraints, network DNS/TCP, then SQL. Restore only failing dependency. Verify same 12 product rows and unchanged stock. Communicate measured facts, scope, mitigation and next steps. Avoid restart storms, disabling limits, deleting logs, changing host firewall, force-killing unknown processes or global prune.
