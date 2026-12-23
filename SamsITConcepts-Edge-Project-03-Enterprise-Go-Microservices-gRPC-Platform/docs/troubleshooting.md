# Troubleshooting and break/fix
Use docker compose ps, docker compose logs --tail 100, curl -i /readyz. Run all commands from root; source .env for token/port. Never purge data to diagnose before capturing evidence.

| Symptom | Diagnose | Fix and validate |
|---|---|---|
| Docker command missing or daemon unavailable | docker version / docker info | Install/launch Docker Desktop; rerun deploy |
| port already allocated | lsof -nP -iTCP:3002 -sTCP:LISTEN (repeat relevant port) | change corresponding .env host port; no internal port change |
| DB unhealthy | docker compose logs db; docker compose exec db pg_isready -U retail -d orders | ensure free memory/disk; check init script. Old partially initialized volume may require intentional purge only if disposable |
| Schema missing | docker compose exec -T db psql -U retail -d catalog -c '\dt' | check init mount; named volume init is only on first startup. Apply schema manually if safe or purge disposable data |
| HTTP 401 | verify token field uses API_TOKEN, not INTERNAL_TOKEN | reload local token / restart services after .env edits |
| gRPC Unauthenticated | Go client uses INTERNAL_TOKEN; check correct target | use internal demo token; gateway token must remain separate |
| grpcurl reflection unavailable | server reflection deliberately off | use -import-path/-proto or native client |
| DNS failure from container | docker compose logs order; check PRODUCT_TARGET/INVENTORY_TARGET | use Compose service names, not 127.0.0.1 for other containers |
| gateway readiness 503 | GET /readyz; inspect each health via ps/logs | start failed service and wait; readyz is aggregate |
| POST 503/504 | GET order by same key; inspect correlation ID | restore dependency then retry exact payload; do not create another key |
| stock decremented, order pending | query inventory reservations for key; query orders | safe same-key retry; if unrecoverable escalate reconciliation; never manually increment stock blindly |
| conflicting order key 409 | inspect original order payload | retry original payload, or new key for genuinely different intent |
| 200 but rejected | check reason | unknown_product/inactive_product/unknown_inventory/insufficient_stock; no blind retries of terminal result |
| frontend empty catalog | browser DevTools Network -> /api/v1/products | connect using token, refresh; check gateway logs; use same origin |
| npm build fails | node --version; npm ci; npm run build | use Node 22; never discard lock file to hide version conflicts |
| go test skips integration | TEST_* env not set | use scripts/integration.sh, fresh databases; check output includes TestDistributedOrders PASS |
| test isolation DB cleanup failed | docker compose exec -T db psql -U retail -d postgres -c '\l' | after tests exit drop only identified test_<time> DBs; do not drop live catalog/inventory/orders |
| protoc plugin missing | go env GOPATH; protoc --version | bash scripts/generate-proto.sh; PATH includes GOPATH/bin |
| CI or Compose download fails | Docker/network/registry access | retry network, verify tags locally; do not mark failed checks as passed |

## Incident drill
1. Baseline readyz, GET QA-LOAD stock, check UI.
2. Stop inventory, POST fresh key, record HTTP 503 or 504 and X-Request-ID; read durable pending.
3. Correlate gateway/order logs; identify unavailable dependency; inventory reservation may be absent or committed depending on failure timing.
4. Start inventory, wait ready, retry same key and query order and stock. Verify exact delta and one reservation.
5. RCA: failure crossed RPC boundary after durable intent. Immediate fix was dependency restart, not bypassing integrity. Prevent recurrence: health alert, connection monitoring, bounded retry, pending reconciliation and recovery SLO.
