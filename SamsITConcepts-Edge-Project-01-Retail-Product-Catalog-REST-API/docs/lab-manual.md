# Hands-on lab manual
**Project 01 • Retail Product Catalog REST API** | Five labs, approximately 6–10 hours

Use the provided code as a reference implementation; perform each exercise yourself and capture evidence. All example outputs in this guide are **expected/illustrative**, unless referenced in validation-report.md. Always work on disposable local synthetic data.

## Prerequisites and macOS setup

- macOS Intel or Apple Silicon with Docker Desktop running; Linux with Docker Engine + Compose v2 also supported. 4 cores, 8 GB+ RAM, 10–20 GB free space.
- Docker Desktop: install using your usual installer or `brew install --cask docker`. Launch Docker Desktop; verify `docker info`, `docker compose version`.
- Go/Node for native exercises: install Xcode command-line tools (`xcode-select --install` only if missing); install Go and Node 22 from official installers or `brew install go node@22`. If Homebrew node@22 isn't on PATH, `export PATH="$(brew --prefix node@22)/bin:$PATH"`. Go 1.24.11 used for project validation; newer compatible Go versions are acceptable. Use Go 1.24+.
- `go version`, `node -v`, `npm -v`, `python3 --version`, `git --version`, `uname -m`, `df -h .`.
- Unzip; run commands from project root unless indicated. Keep the repo private if desired. `cp .env.example .env` once, then set a URL-safe alphanumeric local password. Do not reuse any real password. If changing password after the first DB boot, the old volume still retains the old credential. Purge only disposable volumes or change DB credentials explicitly.
- Check port availability: `lsof -nP -iTCP:3000 -sTCP:LISTEN` (repeat for 8080, 54329 and 5173); no output normally means port is free. Adjust .env for Compose port conflicts. Native dev examples below assume defaults.
- Apple Silicon: images should be pulled for the current architecture; do not force linux/amd64 unless troubleshooting a known image compatibility issue.

## Native development

**Terminal A, database** (Docker is used only for real PostgreSQL in labs 2–4):
```bash
docker compose up -d --wait db
docker compose ps db
```

**Terminal B, backend** (start from project root):
```bash
set -a
source .env
set +a
export DATABASE_URL="postgresql://catalog:${POSTGRES_PASSWORD}@127.0.0.1:${DB_PORT:-54329}/catalog?sslmode=disable"
export HTTP_ADDR=127.0.0.1:8080
cd backend
go mod download
go run ./cmd/catalog
```

**Terminal C, React**:
```bash
cd frontend
npm ci
npm run dev
```

Use http://localhost:5173 for native frontend; Vite sends /api and /readyz to localhost:8080. Use Terminal D for curl/psql commands. Ctrl+C in B/C before Compose full-stack deployment. Don't run native API concurrently with Compose API on same port. If changing API_PORT for Compose, Vite dev still expects 8080 unless vite.config.ts is edited.

## Lab 01 — Install Go and build a modular application (60–90 minutes)

**Business objective:** create a reusable backend service foundation for multiple retail clients.
**Technical objective:** understand package boundaries, modules, interface-driven data access, context and server lifecycle.

1. Inspect `backend/go.mod`, `backend/cmd/catalog/main.go`, `backend/internal/catalog/model.go`, `http.go`, `postgres.go`.
2. From backend, run:
   ```bash
   go mod download
   go list ./...
   go build -o /tmp/catalog-lab ./cmd/catalog
   go vet ./...
   go test -v ./internal/catalog -run TestInputValidation
   ```
3. Without starting the DB yet, run an API using a non-listening local port (this tests the difference between process and dependency health):
   ```bash
   DATABASE_URL='postgresql://catalog:LabDummyPassword@127.0.0.1:59999/catalog?sslmode=disable' HTTP_ADDR=127.0.0.1:8080 /tmp/catalog-lab
   ```
   From another terminal:
   ```bash
   curl -i localhost:8080/healthz
   curl -i localhost:8080/readyz
   curl -i localhost:8080/api/v1/products
   ```
   Expect health 200, readiness 503, catalog 503. Inspect log lines (JSON, route/status/duration/request_id, no request bodies or password).
4. **Build exercise:** temporarily remove the existing health handler in Router and recreate the two-line GET handler returning { "status": "ok" }. Add a Go test for status and request ID. Run tests, restore expected behavior. Explain why the repository interface enables testing handlers without PostgreSQL while the deployed app uses pgxpool.
5. Stop the process (Ctrl+C); verify port released. Inspect shutdown and max connection settings.

**Acceptance evidence:** Go version/build success, Go test output, health 200 vs ready 503, source change and explanation. Clean /tmp/catalog-lab if desired.
**Troubleshooting:** incorrect Go binary/version, go mod download connectivity, occupied port, missing DATABASE_URL. See troubleshooting.

## Lab 02 — Build CRUD REST APIs and React integration (90–120 minutes)

**Business objective:** support product master creation, search, retrieval and maintenance.
**Technical objective:** practice routing, HTTP semantics, JSON contract, Go handler/repository boundary and React integration.

1. Start DB and native API/UI following Native development. The first DB startup automatically applies the schema and seed SQL; Lab 03 investigates the schema and migration in depth.
2. Inspect the API contract, then run from Terminal D:
   ```bash
   export API=http://127.0.0.1:8080/api/v1/products
   curl -s "$API?limit=3&offset=0"
   curl -si "$API?category=Grocery&q=rice"
   # Unique SKU each run:
   SKU="LAB-$(date +%s)"
   curl -si -X POST "$API" -H 'Content-Type: application/json' -d "{\"sku\":\"$SKU\",\"name\":\"Lab rice\",\"description\":\"Hands-on lab\",\"category\":\"Grocery\",\"price_minor\":12550,\"stock\":20,\"active\":true}"
   ```
   Expected 201, Location header and JSON containing id/version=1. Copy the ID into ID below (not literally an example ID).
   ```bash
   ID=REPLACE_WITH_CREATED_ID
   curl -si "$API/$ID"
   curl -si -X PUT "$API/$ID" -H 'Content-Type: application/json' -d "{\"sku\":\"$SKU\",\"name\":\"Lab rice updated\",\"description\":\"Changed stock\",\"category\":\"Grocery\",\"price_minor\":12550,\"stock\":12,\"active\":true,\"version\":1}"
   curl -si -X PUT "$API/$ID" -H 'Content-Type: application/json' -d "{\"sku\":\"$SKU\",\"name\":\"Stale edit\",\"category\":\"Grocery\",\"price_minor\":12550,\"stock\":99,\"active\":true,\"version\":1}"
   curl -si -X DELETE "$API/$ID?version=1"
   curl -si -X DELETE "$API/$ID?version=2"
   curl -si "$API/$ID"
   ```
   Expect GET 200, update 200 with version=2, stale update/delete 409, valid delete 204, GET 404.
3. In React UI at http://localhost:5173, create another product, search by SKU, edit price and stock, delete after explicit confirmation. Test clear filter and page navigation. Compare network requests in browser developer tools (Network → Fetch/XHR → inspect request headers/status).
4. **Build exercise:** reimplement the GET handler in http.go using positiveID, requestContext and Repo.Get. Rerun the HTTP tests. Add another test case for a missing ID; check status and response schema. Study how React uses typed inputs and same-origin requests.
5. Explain why PUT carries a version rather than blindly overwriting a row.

**Acceptance:** successful CRUD through CLI and browser, filtered result, stale write conflict, test output. Save screenshots of browser and curl outputs; remove temporary products.

## Lab 03 — PostgreSQL schema, migrations and seed data (60–90 minutes)

**Business objective:** persist product master data across restarts and enforce integrity at the database boundary.
**Technical objective:** schema, transactions, constraints, parameterized SQL, indexing, pool behavior.

1. Inspect `database/migrations/001_products.sql` and `database/seed-data/002_seed.sql`. First boot entrypoint runs mounted files in order; future boots keep the volume and do not rerun initialization. Run the explicit, idempotent starter migration/seed:
   ```bash
   make reseed
   docker compose exec db psql -U catalog -d catalog
   ```
2. Inside psql:
   ```sql
   \dt
   \d products
   SELECT count(*) FROM products;
   SELECT sku, name, price_minor / 100.0 AS price_inr, stock FROM products ORDER BY id LIMIT 5;
   SELECT category, count(*) FROM products GROUP BY category ORDER BY category;
   EXPLAIN (ANALYZE, BUFFERS) SELECT * FROM products WHERE lower(category)='grocery';
   BEGIN;
   INSERT INTO products(sku,name,category,price_minor,stock) VALUES ('NEG-TEST','Invalid price','QA',-1,0);
   ROLLBACK;
   \q
   ```
   Expected first seed count 15 on clean volume; invalid price violates CHECK constraint. On a tiny table PostgreSQL may legitimately choose sequential scan; do not claim an index improvement without larger data and evidence.
3. In postgres.go, trace parameterized inserts/updates and the repeatable-read list transaction. Inspect `UPDATE ... WHERE id=$8 AND version=$9`; why is zero rows a conflict or missing case?
4. **Build exercise:** make a new disposable SKU in psql inside a transaction, verify unique/check constraints and ROLLBACK. Then use existing Go integration test to prove exactly one of two concurrent writes wins. Reimplement List's filter query as a parameterized query; do not concatenate input into SQL.
5. Verify persistence: create a product through UI; `docker compose restart db`; wait until healthy then query via API. Delete the temporary product. Re-running seed restores missing seed rows but does not overwrite existing ones.
6. Back up synthetic DB (optional):
   ```bash
   mkdir -p artifacts
   docker compose exec -T db pg_dump -U catalog -d catalog > artifacts/catalog-backup.sql
   ```
   Do not restore onto an occupied DB; restore into a separate disposable DB if practicing restore.

**Acceptance:** schema and rows verified, constraint failure, query plan, integration test, persistence after restart. No real customer data or secrets in screenshots.

## Lab 04 — Validation, middleware, error handling and failure recovery (60–90 minutes)

**Business objective:** protect the catalog from invalid data and make problems diagnosable.
**Technical objective:** strict JSON, limits, error mapping, middleware, readiness and operational resilience.

1. Use API running from Terminal B:
   ```bash
   export API=http://127.0.0.1:8080/api/v1/products
   curl -si -X POST "$API" -H 'Content-Type: application/json' -d '{"sku":"BAD-01","name":"Invalid","category":"QA","price_minor":-10,"stock":0,"active":true}'
   curl -si -X POST "$API" -H 'Content-Type: application/json' -d '{"unknown":true}'
   curl -si -X POST "$API" -H 'Content-Type: text/plain' -d '{}'
   curl -si "$API?limit=101"
   curl -si "$API/invalid"
   curl -si "$API?q=%27%20OR%201%3D1--"
   ```
   Expected 400, 400, 415, 400, 400, 200 with literal search (not SQL execution). The request ID in response error matches header/log.
2. Trigger duplicate SKU using an existing seed SKU; expected 409. Open UI with different browser tabs, edit the same product in both; save first, save second; expected 409 conflict and Reload latest product action. Restore original seed data if edited.
3. Failure injection (local only):
   ```bash
   docker compose stop db
   curl -si http://127.0.0.1:8080/healthz
   curl -si http://127.0.0.1:8080/readyz
   curl -si "$API"
   docker compose start db
   ```
   Expected health 200, ready 503, list 503 while DB stopped. After DB is healthy, retry readiness (200) and list (200); Vite UI Retry should recover. No unbounded retries.
4. **Build exercise:** inspect NormalizeAndValidate and readJSON. Add a table-driven test for omitted active, too-long description and duplicate case normalization. Add a safe log field (e.g. HTTP method; already present) or test the existing field. Never log raw JSON, secret URI or user-controlled full query.
5. Write a short RCA: event, detection, impact, mitigation, root cause, prevention and owner. Example failure is intentional DB stop, not a discovered production incident.

**Acceptance:** validations and conflicts proved; correlated log; outage and recovery screenshots. Leave DB started.

## Lab 05 — Unit testing, real integration testing and Docker packaging (90–120 minutes)

**Business objective:** deliver a portable, repeatable and tested retail service.
**Technical objective:** reproducible build, race detector, dependency tests, Compose orchestration, automated acceptance and CI.

1. Run from root with database running:
   ```bash
   make unit
   make integration
   # Alternatively: TEST_DATABASE_URL="postgresql://catalog:LOCAL_PASSWORD@127.0.0.1:54329/catalog?sslmode=disable" ./scripts/integration.sh
   ```
   Unit run skips DB integration unless TEST_DATABASE_URL is set; integration script executes it with real PostgreSQL. It creates a unique temporary SKU and deletes it. Frontend tests validate currency conversion and API adapter.
2. Stop native API and frontend via Ctrl+C. Run `./scripts/deploy.sh` to package all layers and wait for health. Verify:
   ```bash
   docker compose ps
   docker compose images
   docker compose logs --tail=30 api
   docker compose exec api id
   curl -si http://127.0.0.1:3000/readyz
   ./scripts/validate.sh
   ```
   Expected: db/api healthy, web running, non-root API UID, successful real HTTP smoke through Nginx. Open http://localhost:3000, repeat UI CRUD.
3. **Build exercise:** run tests after deliberately changing validation logic to allow negative price (test should fail); revert change. Run `go test -race` and inspect test coverage:
   ```bash
   cd backend
   go test -race -coverprofile=coverage.out ./...
   go tool cover -func=coverage.out
   cd ..
   ```
   Coverage is not correctness. Do not claim tested UI interactions based on adapter unit tests.
4. Verify API restarts without data loss: `docker compose restart api`; retry /readyz. Inspect Nginx proxy and same-origin network. Push to your own GitHub repo, review Actions logs and investigate failures.
5. Optional local performance baseline: use `python3 scripts/benchmark.py` while the Compose stack runs. Record measured P50/P95, RPS, errors. Do not confuse single-host lab metrics with production capacity.
6. Cleanup: run `./scripts/cleanup.sh` and ensure containers gone. For destructive reset only with disposable data, `./scripts/cleanup.sh --purge-data`. Do not run docker system prune on a shared host.

**Acceptance:** Go test/race results, real DB test, frontend production build, full Compose deployment, smoke report, GitHub CI if executed, cleanup confirmation. Collect evidence as described in test-scenarios.md.
