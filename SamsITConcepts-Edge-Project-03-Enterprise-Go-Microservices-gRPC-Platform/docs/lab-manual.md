# Five hands-on labs (11–15)
Work in the extracted project root. Read README for macOS prerequisites. Each exercise uses actual services; outputs shown are expected, not screenshots. Open a second Terminal for logs. The sample token is a local-only demo secret. Shell commands assume bash/zsh. Do not run against a shared/production DB.

## Lab 11 — Develop and run microservices (90 min)
**Objective:** Understand service boundaries, Docker networking, data ownership, horizontal scaling constraints.
1. Copy .env.example to .env and start:

       bash scripts/deploy.sh
       docker compose ps
       curl -s http://127.0.0.1:8083/readyz

   Expected product, inventory, order UP; six running containers. In UI http://127.0.0.1:3002 paste API_TOKEN, connect. Observe 11 products; QA-RACE has 5 initial units, QA-NOSTOCK shows no stock row.
2. Inspect schema, ownership and counts from actual database:

       docker compose exec -T db psql -U retail -d catalog -c 'SELECT sku,name,price_minor,active FROM products ORDER BY sku;'
       docker compose exec -T db psql -U retail -d inventory -c "SELECT * FROM stock WHERE sku IN ('QA-RACE','QA-LOAD');"
       docker compose exec -T db psql -U retail -d orders -c 'SELECT count(*) FROM orders;'
       docker compose exec -T db psql -U retail -d inventory -c '\d reservations'

   Expected 11 catalog rows; initial stock QA-RACE=5, QA-LOAD=1000000, initial orders=0 (unless previously run). No FK across databases. Inspect backend/internal/services/product.go, inventory.go and order.go.
3. Implement a tiny additive catalog change: insert a new synthetic product plus a stock row independently in each database (use a SKU other than existing 11):

       docker compose exec -T db psql -U retail -d catalog -c "INSERT INTO products(sku,name,price_minor,active,category) VALUES('DEMO-001','Demo cereal',12000,true,'Grocery') ON CONFLICT DO NOTHING;"
       docker compose exec -T db psql -U retail -d inventory -c "INSERT INTO stock VALUES('DEMO-001',12) ON CONFLICT DO NOTHING;"

   Refresh UI, search DEMO-001; expected ₹120 and 12 units. Do not order it, so you can remove the demonstration:

       docker compose exec -T db psql -U retail -d inventory -c "DELETE FROM stock WHERE sku='DEMO-001';"
       docker compose exec -T db psql -U retail -d catalog -c "DELETE FROM products WHERE sku='DEMO-001';"

4. Stop and start the product container (not the whole stack):

       docker compose stop product
       curl -i http://127.0.0.1:8083/readyz
       docker compose start product
       docker compose ps

   While down, 503 readyz (product DOWN); after restart poll readiness. Stock/order DBs still exist. Refresh UI. Capture screenshots of service statuses and command output as evidence.
**Challenge:** Describe why one DB server remains a shared failure domain, even with three logical databases. Propose independent migration ownership.

## Lab 12 — Protobuf and native gRPC (75 min)
**Objective:** Define contract, compile real stubs, invoke unary RPCs. 
1. Install local Go and protobuf compiler (README). Inspect:

       cat backend/proto/retail/v1/retail.proto
       bash scripts/generate-proto.sh
       cd backend
       go test ./...
       cd ..

   Generated code under backend/gen/retail/v1 and backend/gen/legacyv0; protoc header may differ by installed compiler version. Generated files are committed in ZIP; no regeneration needed to run Compose.
2. Export demo environment and invoke Product and Inventory directly:

       set -a; source .env; set +a
       cd backend
       go run ./cmd/rpc-client -target "127.0.0.1:$PRODUCT_PORT" -sku QA-RACE
       go run ./cmd/rpc-client -target "127.0.0.1:$INVENTORY_PORT" -operation stock -sku QA-RACE
       cd ..

   Expected product with sku QA-RACE, price_minor "250", active true, category Lab; stock with available 5 on fresh seed.
3. Optional install grpcurl (brew install grpcurl). No server reflection enabled; pass the contract:

       grpcurl -plaintext -import-path backend/proto -proto retail/v1/retail.proto -H "authorization: Bearer $INTERNAL_TOKEN" -d '{"sku":"QA-RACE"}' "127.0.0.1:$PRODUCT_PORT" retail.v1.ProductService/GetProduct

   Expected JSON with camelCase names in grpcurl (unlike gateway's snake_case). If well-known import resolution fails, use generated Go client above.
4. Direct order RPC using a fresh stable key:

       cd backend
       go run ./cmd/rpc-client -target "127.0.0.1:$ORDER_PORT" -operation order -sku QA-LOAD -key "rpc-$(date +%s)-001" -quantity 2
       cd ..

   Expected completed, quoted unit price 100, total_minor "200". Look in UI ledger after refresh.
**Challenge:** Add a new optional Product field on a feature branch (fresh number 7), regenerate; set it in product service and verify both clients still work. Revert or commit on a branch. Explain why changing field 3 type is unsafe. Do not modify legacy contract.

## Lab 13 — REST-to-gRPC gateway (90 min)
**Objective:** Exercise HTTP/JSON mapping to typed RPC, idempotency and correlation.
1. Load token and base:

       set -a; source .env; set +a
       API="http://127.0.0.1:$API_PORT"
       curl -i -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/products/QA-RACE"
       curl -s -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/inventory/QA-LOAD"

   Expect 200, X-Request-ID (24 hex chars), quoted price_minor "250". In browser select QA-LOAD, submit quantity 1. Refresh ledger. Compare request IDs from curl and logs.
2. Submit a second, separate order via curl:

       KEY="lab13-$(date +%s)"
       BODY="{\"order_key\":\"$KEY\",\"sku\":\"QA-LOAD\",\"quantity\":2}"
       curl -i -H "Authorization: Bearer $API_TOKEN" -H 'Content-Type: application/json' -d "$BODY" "$API/api/v1/orders"
       curl -i -H "Authorization: Bearer $API_TOKEN" -H 'Content-Type: application/json' -d "$BODY" "$API/api/v1/orders"
       curl -s -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/orders/$KEY"

   Expected 200 completed, total_minor "200" each time; exact same order and one inventory decrement. Do not issue a new key for an uncertain result.
3. Changed payload with same key:

       curl -i -H "Authorization: Bearer $API_TOKEN" -H 'Content-Type: application/json' -d "{\"order_key\":\"$KEY\",\"sku\":\"QA-LOAD\",\"quantity\":3}" "$API/api/v1/orders"

   Expect HTTP 409 AlreadyExists. Query reservation and order:

       docker compose exec -T db psql -U retail -d inventory -c "SELECT order_key,sku,quantity,status FROM reservations WHERE order_key='$KEY';"
       docker compose exec -T db psql -U retail -d orders -c "SELECT order_key,status,total_minor FROM orders WHERE order_key='$KEY';"
       docker compose logs --tail 40 gateway order inventory product

   One reserved row, completed order, same request_id across the RPC chain when filtering by ID. Compare HTTP status with gRPC code.
4. Run bash scripts/validate.sh. Expected PASS and frontend HTML served. Test unknown/inactive/catalog-only products; a business rejection has HTTP 200 and status rejected. Compare contract docs.
**Challenge:** Implement a purely additive REST route in gateway.go (e.g. GET /api/v1/catalog-summary returning count from ListProducts); add tests before exposing it. Keep response compatible.

## Lab 14 — Authentication, interceptors and failure recovery (90 min)
**Objective:** Separate external/internal credentials, trace and recover from real dependency failure.
1. Without bearer, expect HTTP 401. With internal token at gateway, expect 401; with API token, expect 200. Do not print tokens in logs.

       set -a; source .env; set +a
       API="http://127.0.0.1:$API_PORT"
       curl -i "$API/api/v1/products"
       curl -i -H "Authorization: Bearer $INTERNAL_TOKEN" "$API/api/v1/products"
       curl -i -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/products"
       (cd backend && INTERNAL_TOKEN="$API_TOKEN" go run ./cmd/rpc-client -target "127.0.0.1:$PRODUCT_PORT" -sku QA-RACE)

   Last command fails Unauthenticated (exit nonzero). Gateway cannot bypass interceptor with external token. Both credentials are demo-only; transport plaintext.
2. Real dependency outage: use QA-LOAD, store baseline:

       curl -s -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/inventory/QA-LOAD"
       docker compose stop inventory
       curl -i "$API/readyz"
       KEY="outage-$(date +%s)"
       BODY="{\"order_key\":\"$KEY\",\"sku\":\"QA-LOAD\",\"quantity\":1}"
       curl -i -H "Authorization: Bearer $API_TOKEN" -H 'Content-Type: application/json' -d "$BODY" "$API/api/v1/orders"
       curl -s -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/orders/$KEY"

   Expect readyz 503, POST 503 or 504 depending on connection state, GET 200 pending with has_quote true. Check order logs:

       docker compose logs --tail 30 gateway order inventory

3. Recover, preserve key and body:

       docker compose start inventory
       docker compose ps
       curl -i "$API/readyz"
       curl -i -H "Authorization: Bearer $API_TOKEN" -H 'Content-Type: application/json' -d "$BODY" "$API/api/v1/orders"
       curl -s -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/inventory/QA-LOAD"

   Poll readiness until 200 before retry. Expected completed and stock exactly baseline − 1 in isolated lab. Repeat the same POST; no further decrement. Browser refresh shows recovered order. Document request IDs, diagnosis, time to restore.
4. Add a unit case in backend/internal/platform/platform_test.go for an invalid token/quantity. Run go test ./... in backend. Read platform.go and identify interceptor auth, 6s deadline, correlation header, recovery and logs.
**Challenge:** Design per-service workload identity and mTLS rotation. Explain why TLS without authorization does not prevent a compromised internal service from reserving stock.

## Lab 15 — Contract testing, backward compatibility, concurrency (120 min)
**Objective:** Demonstrate older wire consumer, race detector, real DB invariant and response loss recovery.
1. With stack running, execute:

       bash scripts/contract.sh

   Expected PASS old client reads exactly four original fields, new client sees category and description. Source is backend/proto/compat/product_v0.proto. Never link old and current descriptors in one process; both define retail.v1.ProductService.
2. Run automated tests:

       bash scripts/integration.sh
       cd frontend
       npm ci
       npm test
       npm run build
       cd ..

   Integration creates isolated databases, uses real PostgreSQL + native gRPC network and race detector. Expected 8 orders / 5 units -> 5 completed, 3 insufficient_stock, remaining 0. Injected response loss after actual reservation commit -> pending -> completed on same-key replay; stock delta 2, one reservation row. No application data truncated.
3. Optional fresh application stack concurrency experiment (consumes QA-RACE stock; run only if baseline exactly 5):

       set -a; source .env; set +a
       export BASE_URL="http://127.0.0.1:$API_PORT"
       python3 scripts/concurrency.py

   Expected 5 completed, 3 rejected, stock 0; refuses other baseline. Use temporary DB tests to repeat without reset.
4. Open file backend/internal/services/integration_test.go. Add test case for simultaneous replay of identical key; assert single stock decrement. Compare before/after results. Test repository in GitHub Actions via push.
5. Simulate incompatible schema **only on a throwaway branch**: reason about reusing field 3; do not deploy. Instead introduce a new additive field (as in Lab12); run contract.sh against rebuilt stack, demonstrate old unchanged. Revert experiment.
**Exit assessment:** Present architecture in 3 minutes; answer why a local inventory transaction prevents oversell, why the order is pending on timeout and how to evolve protobuf safely. Submit command logs, evidence of before/failure/after, SQL invariants and one ADR proposal.

## Cleanup
Run bash scripts/cleanup.sh to preserve the volume; bash scripts/cleanup.sh --purge requires confirmation and destroys this project's data. No cloud costs or global cleanup.
