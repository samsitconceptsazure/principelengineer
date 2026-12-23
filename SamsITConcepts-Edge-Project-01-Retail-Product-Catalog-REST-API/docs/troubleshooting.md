# Troubleshooting and console verification

| Symptom | Diagnose | Corrective action |
|---|---|---|
| Cannot connect to Docker | docker info | Start Docker Desktop/Engine; check resources |
| Config reports missing password | cp .env.example .env; inspect file without sharing secret | URL-safe 12–64 alphanumeric password |
| Port already allocated | lsof -nP -iTCP:8080 -sTCP:LISTEN; docker compose ps | Stop native API or change Compose .env ports; avoid unrelated containers |
| Build cannot pull image/modules | docker compose build --progress=plain; go mod download; npm ci | Network registry/proxy, available disk, architecture; never put tokens in source |
| DB unhealthy | docker compose logs db; docker compose exec db pg_isready -U catalog -d catalog | Check init exceptions; preserve data; reset disposable volume only with explicit purge |
| API readiness 503 | curl /healthz and /readyz; docker compose logs api db | DB/schema unreachable; restore DB; use make reseed only for starter schema |
| Password authentication failed | old volume reused with changed .env | restore original lab password/change DB credential; purge only disposable data |
| No seed products | psql count; inspect entrypoint logs | make reseed; init SQL runs only on empty volume |
| 400/415 | inspect response error code + request ID | Set JSON header, valid SKU, required price/stock and active boolean; use integer paise |
| 409 duplicate SKU | search by SKU | Choose fresh SKU or edit existing product |
| 409 version conflict | GET latest version | Reload and reapply intended changes; do not automatically overwrite |
| UI loads but list unavailable | DevTools Network; curl /readyz and compose logs | Check API/DB; ensure Vite proxy uses 8080 or Nginx uses internal api:8080 |
| Web port unreachable | docker compose ps, docker compose logs web | Wait for build and API readiness; confirm WEB_PORT |
| Native go test skips DB test | inspect TEST_DATABASE_URL | make integration; real schema first |
| npm build fails | npm ci; npm run build | Node 22 LTS, lockfile, dependency/network; inspect actual errors |
| MAC ARM image issue | uname -m; docker compose images | Prefer multi-arch images. Update verified tag rather than force emulation |
| Disk low | docker system df; df -h . | Remove only identified project images/volumes when safe; no global cleanup |
| Stopping stack loses expected rows | docker volume ls | down retains named volume; --purge-data removes it intentionally |

## Operational console steps
- Docker Desktop Containers → sams-edge-catalog → inspect db/api/web statuses, ports, logs; view container configuration only locally. Use `docker compose ps` as CLI equivalent.
- Docker Desktop Volumes → project catalog_data → data persistence; do not delete it unless intentionally resetting.
- Browser DevTools Network → select a product request, verify response status, JSON, X-Request-ID and version. Open Console for JS errors. Verify /readyz in URL separately.
- PostgreSQL via CLI: `docker compose exec db psql -U catalog -d catalog`; `\d products`, `SELECT count(*) FROM products;`, `\q`.

No cloud console steps are required in this local lab. Labels may vary by installed Docker/Desktop/browser version.

If the API container is recreated with a new IP and Nginx continues returning 502, inspect API readiness first and restart the web service (`docker compose restart web`) so its service name resolves again.
