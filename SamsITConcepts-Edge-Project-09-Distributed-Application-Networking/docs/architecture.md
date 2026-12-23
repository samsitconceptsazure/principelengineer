# Distributed application networking architecture
![Architecture](diagrams/02-architecture.svg)

## Data plane
React via non-root Nginx on localhost:3008 or CA-verified TLS localhost:3449. Nginx uses Docker DNS to route to Go gateway on frontend network port 8080. Gateway is dual-homed frontend/services; catalog replicas dual-homed services/data; PostgreSQL only data. Two internal networks restrict direct external paths; no direct host publish for gateway/catalog/DB. Compose network membership provides coarse segmentation; production needs policy/workload identity.

Gateway authenticates API bearer; internal TLS uses private CA and hostname verification with min TLS 1.2, distinct internal bearer for catalog data. Catalog certificates have DNS SAN catalog-a or catalog-b and localhost (self healthcheck). Browser ingress leaf SAN localhost. Leaf keys protected by private host directory and mounted individually read-only; CA private key never mounted. No globally trusted CA. No mTLS; web-to-gateway and catalog-to-DB plaintext inside scoped lab networks.

## Routing policy
- GET /api/v1/catalog alternates starting target atomically; per request max two attempts, HTTP client 900ms cap (includes DNS/connect/TLS/response body), dial 350ms, TLS handshake 450ms, response header 650ms, overall context 2100ms. The timers overlap and are not additive. 
- Fail over on transport errors, invalid upstream payload, upstream 502/503/504. Other HTTP failures return 502 without retry; no cross-layer retry on writes. No circuit breaker in this networking lab; Project 06 covers it. Strongly bounded read traffic but no fleet-wide quota.
- Successful response includes actual served_by (must match requested logical replica), items and attempts; X-Served-By response header. Failed both -> 503 and empty items, never stale or invented stock.
- /healthz gateway process liveness; /readyz gateway can reach at least one catalog with DB readiness. Each catalog TLS /readyz queries DB, deadline 500ms. Catalog SQL 550ms and bounded pool max 6. DB shared: catalog replica redundancy doesn't protect shared DB failure. No order mutation.

## Diagnostic path
/api/v1/network probes fixed configured targets in parallel: DNS lookup; separate TCP dial (which may resolve again); hostname-verified TLS handshake; HTTP readiness using gateway client (may reuse pooled connection). Each phase records milliseconds, error category, addresses, TLS version and HTTP status. Unreached phase -1, HTTP zero means no response. API reports failure stage honestly; phase timings are not an end-to-end sum. Scope is gateway namespace. No user host input, arbitrary URL, command execution or network scan. Logs request IDs, roles, routes, HTTP statuses and duration; token values never logged.

## Runtime
Go roles share code/image, independent processes. Both catalogs read deterministic PostgreSQL products, 15 rows, INR minor units. Nginx same-origin static UI and proxy, scratch Go runtime nonroot/read-only/drop capabilities, optional toolbox runs only on selected network. No Docker socket, privileged mode or host networking. 
