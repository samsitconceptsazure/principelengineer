# Container troubleshooting runbook
| Symptom | Diagnose | Recovery |
|---|---|---|
| Docker daemon not responding | docker info / Docker Desktop | Start Desktop; wait for engine |
| Port 3007 in use | lsof -nP -iTCP:3007 -sTCP:LISTEN | Stop only conflicting local service or update mapping and scripts |
| Build fails pulling image or modules | docker compose --progress plain build | Check internet, proxies, disk, Go/npm lock; don't commit credentials to image |
| BuildKit cache unsupported | docker buildx version | Use Docker Desktop BuildKit |
| Image wrong architecture | docker image inspect --format '{{.Os}}/{{.Architecture}}' IMAGE | Build locally for target; use buildx for supported targets |
| Web unable to write PID/cache | docker compose logs web | Check custom config, /tmp writable tmpfs; do not disable read-only indiscriminately |
| scratch shell missing | docker compose exec api /bin/sh -c true | Expected. Logs/inspect/top, binary check, debug profile |
| API 401 | verify API_TOKEN in .env and UI | use correct bearer; recreate app if env changed |
| 404/409 catalog update | API response; check SKU/version | refresh product and use observed version; do not blindly retry |
| DB service unhealthy | docker compose ps; logs db; SQL test | restore data service; check auth/schema/volume |
| DB down, API health UP | curl healthz/readyz; API logs | expected; restore DB; readiness should recover |
| Proxy 502/504 | docker compose ps; logs web/api | start/recover API; allow short Docker DNS cache expiry; verify api and frontend networks |
| Stock reset unexpectedly | docker volume inspect; compose project name | same volume/project? purge intentionally deletes data; restore backup only if available |
| Password changed but DB old | inspect logs without printing secrets | use original password or recreate only disposable volume |
| Container OOM / exit 137 | docker inspect state, docker stats | identify limit vs resource usage; don't disable limits blindly |
| Cannot access DB directly from Mac | docker inspect published ports | expected; use docker compose exec db psql; avoid host publish |
| Readiness fails after replacing db | wait, logs, schema query | bounded DB connect then recover; inspect DNS/TCP, pool |
| Rollback mismatch | curl /api/v1/build; docker images | use known baseline tag and check same stock, inspect .env; do not purge DB |
| Scripts interrupted | docker compose ps | docker compose start db api web; make up; make validate |
| CI cleanup warning | read exact failed step | fix underlying error; preserve evidence; run make purge only within lab |

## RCA template
Timestamp and scope; browser symptoms and HTTP status; image version/ID, container health and logs; DNS/network and DB SQL evidence; mitigation and restore verification; root cause evidence; preventive tasks/owners. Avoid inventing production incident details. 
