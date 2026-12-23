# Five hands-on labs (21–25)
Run from extracted project root. Docker Desktop, Go 1.24+, Python 3, Node 22. Use local synthetic data, no production/shared resources. Record actual command output and IDs. Example stock values assume fresh data.

## Lab 21 — Distributed transactions, local ACID and 2PC (90 min)
**Objective:** distinguish local transactions, distributed atomic commit, saga.
1. Deploy:

       cp .env.example .env
       bash scripts/deploy.sh
       docker compose ps
       set -a;source .env;set +a
       API="http://127.0.0.1:$API_PORT"
       curl -i "$API/readyz"

   Expected 6 services, readiness UP. Open localhost:3004, copy API_TOKEN and Connect/refresh. 11 products (QA-RACE stock 5, QA-SAGA 1000 fresh). Inspect domain tables:

       docker compose exec -T db psql -U retail -d inventory -c '\dt'
       docker compose exec -T db psql -U retail -d payments -c '\dt'
       docker compose exec -T db psql -U retail -d orders -c '\dt'

2. Actual prepared-transaction experiment on isolated non-app DBs:

       bash scripts/two-phase-demo.sh

   Two prepared xacts in pg_prepared_xacts; values 100/100 before commit, 90/110 after. Failed vote rolls back prepared participant, preserves 90/110. Script cleans GIDs and temp DBs. Prepare holds locks while decision pending; manual demo not production coordinator. Do not leave prepared transactions.
3. Read inventory.go and payments.go. Identify ACID boundaries and unique keys; distinguish 2PC in-doubt recovery from saga compensation.
**Challenge:** Draft an ADR for 2PC if strict atomicity across compatible resource managers required; list lock/availability costs. Do not deploy without durable decision/recovery.

## Lab 22 — Durable saga orchestration and success path (90 min)
**Objective:** exercise state transitions using real participant services.
1. UI choose QA-SAGA quantity 2, normal. Submit; reserve_pending to completed. Alternatively:

       set -a;source .env;set +a
       API="http://127.0.0.1:$API_PORT"
       KEY="lab22-$(date +%s)"
       BODY="{\"order_key\":\"$KEY\",\"sku\":\"QA-SAGA\",\"quantity\":2,\"scenario\":\"normal\"}"
       curl -i -H "Authorization: Bearer $API_TOKEN" -H 'Content-Type: application/json' -d "$BODY" "$API/api/v1/orders"
       curl -s -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/orders/$KEY/details"

   Expect 202 Location, X-Request-ID, reserve_pending. Poll completed, amount_minor 900; reservation confirmed, payment charged. Inspect:

       docker compose exec -T db psql -U retail -d orders -c "SELECT order_key,state,amount_minor,attempts FROM sagas WHERE order_key='$KEY';"
       docker compose exec -T db psql -U retail -d inventory -c "SELECT order_key,sku,quantity,status FROM reservations WHERE order_key='$KEY';"
       docker compose exec -T db psql -U retail -d payments -c "SELECT * FROM ledger WHERE order_key='$KEY';"

   One charge ledger entry. History claimed + transitions reserve_pending -> charge_pending -> confirm_pending -> completed.
2. Stop worker and submit fresh order:

       docker compose stop worker
       KEY="paused-$(date +%s)"
       curl -i -H "Authorization: Bearer $API_TOKEN" -H 'Content-Type: application/json' -d "{\"order_key\":\"$KEY\",\"sku\":\"QA-LOAD\",\"quantity\":1,\"scenario\":\"normal\"}" "$API/api/v1/orders"
       curl -s -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/orders/$KEY"
       docker compose start worker

   While down reserve_pending persisted, no participant effects; after restart completes.
3. Read orders.go Claim/Advance/Retry, worker.go Step. Explain lease 8s, remote call 3s, SQL commit before RPC, conditional fencing.
**Challenge:** Add an illegal transition unit test and run go test in backend.

## Lab 23 — Compensating operations (90 min)
**Objective:** distinguish decline from failure after charge.
1. Baseline inventory:

       docker compose exec -T db psql -U retail -d inventory -c "SELECT sku,available FROM products WHERE sku='QA-SAGA';"

   In UI choose QA-SAGA, Payment declined, submit new key qty 2. Observe reserve -> charge_pending -> release_pending -> compensated. Payment declined, reservation released, net stock unchanged; zero ledger entries.
2. New key and fulfillment_failure:

       KEY="refund-$(date +%s)"
       BODY="{\"order_key\":\"$KEY\",\"sku\":\"QA-SAGA\",\"quantity\":2,\"scenario\":\"fulfillment_failure\"}"
       curl -i -H "Authorization: Bearer $API_TOKEN" -H 'Content-Type: application/json' -d "$BODY" "$API/api/v1/orders"
       curl -s -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/orders/$KEY/details"

   Expect reserve, charge, known fulfillment fault (deliberate), refund_pending, release_pending, compensated. Real synthetic ledger records charge/refund, net stock unchanged:

       docker compose exec -T db psql -U retail -d payments -c "SELECT operation,amount_minor FROM ledger WHERE order_key='$KEY' ORDER BY operation;"
       docker compose exec -T db psql -U retail -d inventory -c "SELECT * FROM reservations WHERE order_key='$KEY';"
       docker compose exec -T db psql -U retail -d orders -c "SELECT from_state,to_state,action,detail FROM saga_history WHERE order_key='$KEY' ORDER BY id;"

   Charge 900/refund 900, released, compensated. Repeat same payload: no extra effect.
3. Run smoke:

       bash scripts/validate.sh

   PASS all three scenarios, unknown/inactive and key conflict. Business rejection doesn't charge.
**Challenge:** Explain why compensation after unknown timeout unsafe; design compensation failure alert and audited repair.

## Lab 24 — Idempotency, concurrency and fencing (90 min)
**Objective:** prove invariants when requests race or steps repeat.
1. Repeat original BODY, returns same Saga. Change quantity/scenario with same key, 409. Check unique rows in three DBs. Missing API token -> 401, API token not INTERNAL_TOKEN.
2. Fresh QA-RACE stock five required. Parallel workers:

       docker compose up -d --scale worker=2 worker
       set -a;source .env;set +a
       export BASE_URL="http://127.0.0.1:$API_PORT"
       python3 scripts/concurrency.py
       docker compose up -d --scale worker=1 worker

   Eight simultaneous HTTP requests -> five completed, three rejected, stock 0. If already used, isolated integration.
3. Real temp DB integration:

       bash scripts/integration.sh

   PASS normal/decline/refund, expired lease and stale fence rejected, repeat remote charge one ledger row, eight parallel reservations five reserved/three rejected, double release restores one unit only. Real PostgreSQL, HTTP participants and race detector. Go race detector not proof of SQL isolation.
4. Query invariants:

       docker compose exec -T db psql -U retail -d inventory -c "SELECT count(*) FROM products WHERE available<0;"
       docker compose exec -T db psql -U retail -d payments -c "SELECT order_key,operation,count(*) FROM ledger GROUP BY order_key,operation HAVING count(*)>1;"

   Expected count 0, no duplicates. Discuss Go mutex vs cross-process SQL lock.
**Challenge:** Add concurrent same-key submission regression test; discuss tenant-scoped key and retention.

## Lab 25 — Real outage and orchestrator hard crash (120 min)
**Objective:** handle uncertain remote commit without duplicate.
1. Actual payment outage:

       bash scripts/outage.sh

   Stops payment, submits QA-SAGA, polls charge_pending and retry. Inventory reserved, payment unavailable (not declined). Restart and wait completed. Capture logs:

       docker compose logs --tail 80 worker inventory payment
       curl -s -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/overview"

   Unknown outcome retried with same key, no premature compensation.
2. Crash after synthetic charge commit before checkpoint:

       bash scripts/crash-recovery.sh

   Enables LAB_PAUSE_AFTER_CHARGE only for crash-* keys, single worker, submits order. Wait for payment charged while saga charge_pending, then SIGKILL worker. Restart normal worker; existing lease expires (up to 8s), same key replay, confirm and complete. Verify two charge_pending claims, exactly one charge ledger row. Script restores normal worker. No actual money.
3. Review history and correlation IDs. Explain before remote commit, after commit/before checkpoint, lease expiry, final confirm/response lost. Lease fencing prevents stale coordinator update; terminal idempotency prevents duplicate effects.
4. Run all checks and CI via push; propose OpenTelemetry spans, pending-age alert, retry/compensation dashboard, reconciler. Document actual outputs.
**Exit:** Present state machine, local ACID vs distributed saga, compensation, concurrency and crash evidence; write RFC amendment for production.

## Cleanup
bash scripts/cleanup.sh preserves volume. bash scripts/cleanup.sh --purge requires confirmation and deletes this project volume. No cloud billing.
