# Labs 41–45 — Distributed Application Networking
Start in repo root with make up and make validate. Use a second terminal. All drills run only in the isolated synthetic local stack. Disable UI auto-refresh while collecting routing samples. Load variables in every new terminal:
~~~bash
set -a; source .env; set +a
API=http://localhost:3008
catalog() { curl -fsS -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/catalog" | python3 -m json.tool; }
probes() { curl -fsS -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/network" | python3 -m json.tool; }
~~~

## Lab 41 — TCP/IP, DNS, container service discovery (60 min)
**Objective:** distinguish host port from container port, namespace, service DNS lookup and TCP connection. 
1. make network (builds scoped toolbox images, executes real probes, Docker inspect). docker compose ps; docker compose port web 8080; docker compose port web 8443. Expected only localhost:3008 and :3449 published; gateway/catalog/DB private.
2. From frontend debug network:
   ~~~bash
   docker compose --profile debug run --rm --no-deps debug-front nslookup gateway
   docker compose --profile debug run --rm --no-deps debug-front curl -fsS http://gateway:8080/healthz
   docker compose --profile debug run --rm --no-deps debug-front nslookup catalog-a || echo 'Expected service name not on frontend network'
   ~~~
   Expected gateway resolved, UP. Catalog A not a member of front; lookup should fail. Network inspection is authoritative; DNS failure alone doesn't prove IP-level isolation.
3. From services network:
   ~~~bash
   docker compose --profile debug run --rm --no-deps debug-services nslookup catalog-a
   docker compose --profile debug run --rm --no-deps debug-services nc -vz -w 3 catalog-a 8443
   docker compose --profile debug run --rm --no-deps debug-services nc -vz -w 2 catalog-a 15443 || echo 'Expected incorrect port failure'
   docker compose --profile debug run --rm --no-deps debug-services ip route
   ~~~
   Expected service DNS returns container IP (dynamic), correct TCP connects, wrong port refused/times out, IP route shows namespace routes. Use ss/ip only on permitted debug container; do not weaken permissions if restricted.
4. From data network:
   ~~~bash
   docker compose --profile debug run --rm --no-deps debug-data nslookup db
   docker compose --profile debug run --rm --no-deps debug-data nc -vz -w 3 db 5432
   docker compose exec db psql -U retail -d retail_lab -c 'SELECT count(*) FROM products;'
   ~~~
   Expected TCP 5432 and SQL count 15. TCP reachability doesn't prove SQL credentials/query success. 
5. UI Connect and probes: two ready, each DNS addresses, TCP/TLS/HTTP times, TLS version and HTTP 200. Timings are local observations; HTTP readiness separate connection may reuse pool. 
**Challenge:** draw namespace, bridge, DNS and NAT path. Explain why host 3449 != service 8443 and why name-to-IP discovery should not hardcode container IP.

## Lab 42 — HTTP routing, L4 vs L7 and balancing (60–75 min)
**Goal:** prove actual alternate service routing, HTTP auth, request ID and shared data.
1. curl -i "$API/healthz" → 200; curl -i "$API/api/v1/catalog" → 401. 
2. Run six requests and record actual served-by:
   ~~~bash
   for i in 1 2 3 4 5 6; do
     curl -fsS -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/catalog" | python3 -c 'import sys,json;x=json.load(sys.stdin);print(x["served_by"],len(x["items"]),x["attempts"])'
   done
   ~~~
   Expected three A, three B; each 15 same rows, one attempt. Starts at either replica depending previous calls. Only catalog reads increment round-robin; probes/readiness do not. 
3. curl -i -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/catalog". Observe X-Served-By and X-Request-ID. 
   ~~~bash
   docker compose logs --tail=40 gateway catalog-a catalog-b
   ~~~
   Locate same request ID across gateway and selected replica. Distinguish HTTP status, proxy vs downstream failure, connection reuse. 
4. make validate runs both HTTP and verified HTTPS smoke. UI request attempts and recent replica sequence show actual read routing. 
**Challenge:** why L4 TCP forwarding can't use semantic HTTP status to retry, whereas app-level L7 routing can. Discuss consistent hashing, least connections, active vs passive checks, keepalive, read retries and idempotency. Project read-only; no retry on upstream 401 or other noneligible HTTP statuses. 

## Lab 43 — TLS trust, certificate chain, SAN/SNI (60–75 min)
**Goal:** verify TLS between gateway/catalog and optional browser ingress without weakening security.
1. Inspect locally generated certificate, not private key:
   ~~~bash
   openssl x509 -in certs/catalog-a.crt -noout -subject -issuer -dates -ext subjectAltName
   openssl verify -CAfile certs/ca.crt certs/catalog-a.crt certs/catalog-b.crt certs/web.crt
   curl --cacert certs/ca.crt -fsS https://localhost:3449/healthz
   ~~~
   Expected SAN catalog-a and localhost, CA verification OK, HTTPS health UP. Ingress supports localhost DNS, not 127.0.0.1 IP SAN.
2. Actual hostname mismatch:
   ~~~bash
   curl --cacert certs/ca.crt -fsS https://127.0.0.1:3449/healthz || echo 'Expected name mismatch'
   docker compose --profile debug run --rm --no-deps debug-services openssl s_client -connect catalog-a:8443 -servername catalog-a -verify_hostname catalog-a -CAfile /run/ca.crt -verify_return_error </dev/null
   docker compose --profile debug run --rm --no-deps debug-services openssl s_client -connect catalog-a:8443 -servername wrong.local -verify_hostname wrong.local -CAfile /run/ca.crt -verify_return_error </dev/null || echo 'Expected hostname mismatch'
   ~~~
   Expected correct chain/hostname, wrong.local fails. make tls automates these. Do not use insecure curl flags or skip verification. TLS server-auth only, not mTLS; internal token is service authorization. Browser CA not globally trusted; use loopback HTTP UI or verified curl for HTTPS.
3. To observe expiry metadata use openssl x509 -checkend 3600 -noout -in certs/web.crt. To rotate (stopped lab only): make down; ./scripts/certs.sh --rotate; make up; make validate. Rotation replaces local CA and leaves; all peers restart, not a zero-downtime strategy.
**Challenge:** explain CA vs leaf, SAN vs CN, SNI vs certificate validation, TLS handshake encryption vs authorization, PKI rotation overlap for edge sites.

## Lab 44 — Segmentation, network partition and graceful failover (75–90 min)
1. Inspect actual three networks:
   ~~~bash
   docker network inspect samsit-edge-p09_frontend
   docker network inspect samsit-edge-p09_services
   docker network inspect samsit-edge-p09_data
   python3 scripts/verify-networks.py
   ~~~
   Expected web frontend only, gateway frontend/services, catalogs services/data, DB data only; services/data internal, no direct published API/DB ports.
2. Actual network isolation:
   ~~~bash
   make partition
   ~~~
   Script disconnects catalog-a only from project services network, leaving its DB network. Gateway sees DNS or TCP failure, possibly cached DNS or connection briefly; B returns 15 rows. Script recreates A with Compose configuration and network aliases, polls both and validates alternating traffic. If interrupted, recover with docker compose up -d --no-deps --force-recreate --wait catalog-a.
3. Actual process stop:
   ~~~bash
   docker compose stop catalog-a
   probes
   for i in 1 2 3 4; do catalog; done
   docker compose start catalog-a
   ~~~
   Expected B serves all, A stage DNS/TCP (or temporary TLS/transport); on requests initially routed A, attempt list shows failure then B. No retry for writes ever because this endpoint read-only. After restart wait both probes ready. 
4. Stop both catalogs; curl -i healthz → 200, readiness → 503, authorized catalog → 503 with attempts and empty items. Restore both and make validate. make failover automates both and DB failure.
**Challenge:** failure domains not independent physical hosts; shared DB is common cause. Estimate worst-case 2 × 900ms attempt cap and overall 2100ms context; discuss circuit breaker, health-aware load balancing and retry amplification at scale.

## Lab 45 — End-to-end diagnosis, incident recovery, CI (75–90 min)
1. Baseline make validate; record API health/readiness and 15 items.
2. Actual database outage:
   ~~~bash
   docker compose stop db
   curl -i "$API/healthz"
   curl -i "$API/readyz"
   curl -i -H "Authorization: Bearer $API_TOKEN" "$API/api/v1/catalog"
   probes
   docker compose logs --tail=50 gateway catalog-a catalog-b db
   ~~~
   Expected gateway UP, readiness/catalog 503, DNS/TCP/TLS successful to each catalog but HTTP readiness 503; distinguish app dependency failure from network-level failure. 
3. Restore docker compose start db. Wait both probes ready then make validate; check count 15. 
4. Run make failover, make network, make tls. Go/test builder integration: make integration, make test. Review .github/workflows/ci.yml which runs actual deploy, inspect, TLS, partition, failure/recovery and cleanup on hosted runner. Hosted execution only verified after push.
5. Record RCA: impact, timeline, symptom, DNS/TCP/TLS/HTTP evidence, root cause, containment and restoration. Review RFC/ADR with another engineer. Propose NFR tests for latency, retry bounds, saturation, certificate expiry and edge disconnection, not fake SLAs.
6. make down to retain volume, optionally make purge to delete only project volume. Remove generated certs only after stop. 
**Evidence:** before/during/after dashboard and CLI, request ID, logs, exact status, probe stage and restored products. 
