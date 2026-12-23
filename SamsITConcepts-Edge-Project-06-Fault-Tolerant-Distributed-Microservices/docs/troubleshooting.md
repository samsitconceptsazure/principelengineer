# Operator troubleshooting
| Symptom | Diagnosis | Recovery |
|---|---|---|
| Docker not running | docker info | Launch Docker Desktop; wait |
| Port in use | lsof -nP -iTCP:3005 -sTCP:LISTEN (also 8088–8091,54334) | Stop conflicting local lab or edit host ports AND scripts/docs |
| Initial DB schema absent | docker compose logs db; docker compose exec db psql -U retail -d catalog -c '\dt' | SQL init only runs on empty volume; if disposable, make purge then make up |
| 401 | Check bearer from .env; UI entry | Correct API token; internal endpoints need internal token |
| 403 fault | Missing/wrong X-Lab-Token | Enter separate Lab token; never expose internal token |
| 404 fault | LAB_ENABLED false or wrong service | Local lab only: set true then make up |
| 200 degraded | Inspect dependencies/source/error and stats | Correct fault; wait cooldown then probe |
| 503 catalog | Essential catalog down or bulkhead rejected | docker compose ps; logs catalog; stop excessive traffic; restore service |
| 503 quote but browsing works | Quote requires all live | Restore dependencies; never bypass live guard |
| UP but failing | Readiness only checks own role/schema, fault simulates data plane | Inspect data route, counters and logs |
| Open breaker stays open | Probe still fails or no new request | Restore service; wait cooldown; issue catalog |
| Cache disappeared | TTL or gateway restart | Restore dependency, issue healthy request; don't fake stock |
| Unexpected retry count | UI refresh or overlapping tests | Turn off refresh and run sequentially; compare deltas |
| Nginx 502 after gateway recreate | Proxy resolved old gateway IP | docker compose restart web |
| CI / Go version issue | go version; npm ci; docker compose version | Use documented versions/toolchain and retry |
| Changed POSTGRES_PASSWORD | Existing volume still has old user password | Revert password or purge only disposable lab data |
| Outage script interrupted | Gateway accelerated profile may remain | docker compose start catalog inventory pricing; make up; docker compose restart web; make validate |

## Incident flow
1. Check response status + dependency sources. Correlate X-Request-ID.
2. Compare /resilience, /metrics and per-service logs; identify timeouts vs 503 vs rejects vs malformed payload.
3. Correct source fault or restart only affected service. Avoid forcing circuit closure, disabling limits or extending stale TTL blindly.
4. Verify recovered live catalog and quote; confirm circuit closed, note resets if gateway recreated.
5. Record evidence, hypothesis, corrective change and preventive action in incident report.
