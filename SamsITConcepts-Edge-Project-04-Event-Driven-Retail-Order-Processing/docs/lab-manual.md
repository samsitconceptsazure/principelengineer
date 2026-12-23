# Five hands-on labs (16–20)
Run commands from extracted project directory. Start with README installation steps. Commands use bash/zsh, curl and Python 3. Default demo faults QA-RETRY and QA-DLQ are intentional; all data synthetic. Use isolated environment, don't run other QA-LOAD traffic during exact-delta checks. Expected outputs are examples; record actual IDs, times and values.

## Lab 16 — Event-driven retail API and transactional outbox (75 min)
**Goal:** accept order durably without a synchronous worker/broker dependency.
1. Start Docker Desktop, copy .env.example and deploy:

       cp .env.example .env
       bash scripts/deploy.sh
       docker compose ps
       set -a; source .env; set +a
       API="http://127.0.0.1:$API_PORT"
       curl -i "$API/readyz"
       curl -s -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/products"

   Expected: 6 services; API 200 {"database":"UP","acceptance":"ready"}. Catalog has 12 rows; QA-RACE stock 5 and QA-LOAD 1000000 initially. Open localhost:3003; paste API_TOKEN, refresh.
2. Stop the publisher, leave API/worker/broker running. Create a durable intent via REST:

       docker compose stop publisher
       KEY="lab16-$(date +%s)"
       BODY="{\"order_key\":\"$KEY\",\"sku\":\"QA-LOAD\",\"quantity\":2}"
       curl -i -H "Authorization: Bearer $API_TOKEN" -H 'Content-Type: application/json' -d "$BODY" "$API/api/v1/orders"
       curl -s -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/orders/$KEY"
       docker compose exec -T db psql -U retail -d retail -c "SELECT order_key,status,current_event_id FROM orders WHERE order_key='$KEY';"
       docker compose exec -T db psql -U retail -d retail -c "SELECT event_id,event_type,published_at FROM outbox WHERE order_key='$KEY';"

   Expected: HTTP 202, Location and X-Request-ID; status queued, one outbox row created with published_at NULL. Refresh UI: queued and unpublished counters increase. Replay identical BODY, same event_id; different quantity returns 409. No stock decrement yet.
3. Resume publisher, poll status:

       docker compose start publisher
       curl -s -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/orders/$KEY"
       docker compose logs --tail 20 publisher worker

   Wait until completed, total_minor 200; stock decremented 2 once; created and completed outbox events eventually published. Compare same key, different event IDs for different event types and matching request IDs.
4. Read database/01-schema.sql and store.go Create/PublishOne. Explain the two-transaction failure window if you published from API first instead of atomically writing order + outbox.
**Practice:** Add an optional field to output event schema (no removal/type change), update eventFor and unit test on a feature branch. Explain additive compatibility. Revert experiment before later labs.

## Lab 17 — JetStream contracts, subjects and durable consumers (90 min)
**Goal:** inspect actual message broker, event contracts and delivery.
1. Run from root:

       bash scripts/eventctl.sh -mode info
       curl -s "http://127.0.0.1:$NATS_MONITOR_PORT/jsz?consumers=true"
       cat docs/order-created.schema.json

   Expected stream RETAIL_EVENTS and durable consumer RETAIL_ORDER_WORKER; consumer pending/ack_pending typically 0 after idle. The stream retains published messages until cap/age. Note that pending and stored count are different.
2. Stop worker, create order in UI or terminal:

       docker compose stop worker
       KEY="lab17-$(date +%s)"
       curl -i -H "Authorization: Bearer $API_TOKEN" -H 'Content-Type: application/json' -d "{\"order_key\":\"$KEY\",\"sku\":\"QA-LOAD\",\"quantity\":1}" "$API/api/v1/orders"
       bash scripts/eventctl.sh -mode info
       docker compose exec -T db psql -U retail -d retail -c "SELECT event_type,payload,published_at FROM outbox WHERE order_key='$KEY';"

   Poll publisher until published_at set; order remains queued, broker consumer_pending ≥1. Inspect event_id, version, occurred_at, request_id and generation. API event list is a DB ledger, not a live broker subscription.
3. Resume worker:

       docker compose start worker
       bash scripts/eventctl.sh -mode info
       curl -s -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/orders/$KEY"
       docker compose logs --tail 30 worker

   Expected completed, consumer_pending and ack_pending return 0 once drained. Worker commits then ACKs. Read broker.go: file storage, filter subject, explicit ACK, 15s ack wait, max ack pending 64, 7-day retention, 256 MiB cap.
4. Send an invalid event (intentional lab-only injection):

       bash scripts/eventctl.sh -mode poison
       curl -s -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/dead-letters"
       docker compose logs --tail 12 worker

   Wait until quarantine reason invalid_event appears; no order mutation; raw payload not stored. Repeat same poison: transport ID changes, same hash means no new quarantine record.
**Practice:** Draw a Kafka mapping (topic/partition/consumer group/offset) and GCP Pub/Sub mapping (topic/subscription/ACK deadline). Compare guarantees; neither is deployed here.

## Lab 18 — Idempotency, concurrent order processing and transaction integrity (90 min)
**Goal:** prevent oversell and duplicate effects under real redelivery.
1. Verify stock:

       docker compose exec -T db psql -U retail -d retail -c "SELECT sku,available FROM products WHERE sku='QA-RACE';"
       set -a;source .env;set +a
       export BASE_URL="http://127.0.0.1:$API_PORT"
       python3 scripts/concurrency.py

   Requires fresh stock exactly 5. Expect 8 simultaneous HTTP submissions, 5 completed, 3 rejected, 0 stock. If QA-RACE already consumed, skip application experiment and run isolated integration below.
2. Demonstrate forced broker duplicate:

       bash scripts/duplicate.sh

   Creates QA-LOAD order quantity 2, waits completed, extracts exact created JSON, injects same payload with a new NATS transport ID (bypasses broker dedup) and asserts stock unchanged. Worker log outcome duplicate. This is not simply repeated API submission; same payload ID is delivered twice by the broker.
3. Inspect DB:

       docker compose exec -T db psql -U retail -d retail -c "SELECT order_key,outcome,processed_at FROM inbox ORDER BY processed_at DESC LIMIT 10;"
       docker compose exec -T db psql -U retail -d retail -c "SELECT status,count(*) FROM orders GROUP BY status;"
       docker compose exec -T db psql -U retail -d retail -c "SELECT count(*) FROM products WHERE available<0;"

   Expected no negative stock. Explain unique inbox + order row lock + product row lock, and ACK after transaction commit.
4. Run backend real isolated DB integration with race detector:

       bash scripts/integration.sh

   Expected 8 concurrent consumers: 5 completed, 3 rejected, stock 0; concurrent duplicate one effect, malformed and corrupted events quarantined, publisher rollback on simulated broker error. Integration test DB removed afterward. Go race detector only detects Go memory races, not SQL isolation anomalies.
**Practice:** Start a second worker replica (no host port conflict): docker compose up -d --scale worker=2 worker. Run new QA-LOAD orders, observe two logs. Use docker compose up -d --scale worker=1 worker to return. Scale exercise is manual; verify durable shared pull consumer and no double stock effect.

## Lab 19 — Retry, dead-letter and replay (90 min)
**Goal:** distinguish transient, permanent, business and infrastructure failures.
1. Default .env uses LAB_TRANSIENT_SKU=QA-RETRY, LAB_TRANSIENT_ATTEMPTS=2, LAB_PERMANENT_SKU=QA-DLQ, LAB_MAX_ATTEMPTS=3. Verify without printing tokens:

       grep '^LAB_' .env
       bash scripts/validate.sh --faults
       docker compose logs --tail 60 worker

   Expected transient event delivery 1 and 2 NAK, delivery 3 completes; QA-DLQ hits 3 deliveries, status failed reason retry_budget_exhausted; no stock decrement. DLQ record persisted plus failed and dlq output events. Business rejection (PER-002) does not enter DLQ.
2. Select failed QA-DLQ order in UI or command; capture stable key and generation:

       curl -s -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/orders?status=failed"
       curl -s -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/dead-letters"

   Set KEY to actual failed order key:
   
       KEY="paste-failed-order-key"
       curl -s -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/orders/$KEY"

   Expect generation 1 and failed. Capture stock QA-DLQ from products endpoint.
3. Repair root cause: edit .env with a text editor and set LAB_PERMANENT_SKU= (empty value), then recreate worker:

       docker compose up -d --force-recreate worker
       docker compose logs --tail 10 worker
       curl -i -H "Authorization: Bearer $API_TOKEN" -H 'Content-Type: application/json' -d '{}' "$API/api/v1/orders/$KEY/replay"

   Expected 202 queued, generation 2, new current_event_id. Poll GET order until completed; stock QA-DLQ drops by exactly one, old DLQ record remains for audit. POST replay against completed order returns 409. UI replay button works for failed orders; correct root cause before clicking.
4. Restore default fault settings for future exercises by setting LAB_PERMANENT_SKU=QA-DLQ then docker compose up -d --force-recreate worker. Do not alter completed orders.
Optional automation on default faults: bash scripts/replay.sh (creates a separate failed order, temporarily disables the permanent fault, validates generation 2 and restores original worker settings).

**Practice:** Design an operator-only replay permission and per-order retry/replay budget. Explain why DB failure must not ACK a message or insert a fake DLQ record.

## Lab 20 — Real outage, backlog recovery, observability and CI (120 min)
**Goal:** validate asynchronous decoupling and prepare production-readiness review.
1. Baseline:

       curl -i "$API/readyz"
       bash scripts/eventctl.sh -mode info
       curl -s -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/overview"
       docker compose ps

2. Execute outage automation (actual Docker stop/start, no data reset):

       bash scripts/outage.sh

   Script stops NATS (publisher loses connection), submits an order; HTTP 202 and outbox pending >0, order queued. Restarts NATS with same volume and polls until order completed/outbox drained. Then stops worker, submits new order; created event published, order queued. Restarts worker; durable consumer drains backlog. Script tries to restore stopped services on exit.
3. Manual diagnosis: use docker compose logs --tail 100 api publisher worker nats; match request_id and event_id across API log and worker log; publisher logs event_id. Check NATS /jsz consumer pending/ack_pending; compare SQL overview outbox_pending and queued age.
4. Run all checks:

       cd backend && go vet ./... && go test -race ./... && cd ..
       bash scripts/integration.sh
       cd frontend && npm ci && npm test && npm run build && cd ..

   Push to empty GitHub repo using README. Inspect Actions; workflow builds, starts Compose, tests, and tears down. Record test run status; CI supplied but not remotely executed during project creation.
5. Review docs/RFC.md, ADR.md, production-readiness.md; write a new ADR for migrating to GCP Pub/Sub or MSK/Kafka. State trade-offs around ordering, ACK/offset, replay, dedup, tenant isolation, retention, capacity and operational cost.
**Exit checklist:** screenshot live UI, capture queued, published, completed, duplicate, failed and replayed states. Capture SQL invariant, consumer info and before/failure/after outputs. Explain what happens if worker crashes before commit, after commit/before ACK, broker is down, or stream retention deletes unprocessed event.

## Cleanup
bash scripts/cleanup.sh preserves PostgreSQL and NATS volumes. bash scripts/cleanup.sh --purge deletes both only after typing PURGE. Re-deploy restores seed data; don't delete one persistence layer independently. No cloud billing.
