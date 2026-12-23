# System design
One gateway fans out concurrently over HTTP to three Go domain services. Each reads its own PostgreSQL logical database. No cross-DB SQL or shared application tables. The demo uses a shared host and DB owner, so the databases are logical boundaries, not independent infrastructure failure domains.

![Architecture](diagrams/02-architecture.svg)

## Dependency contract
| Consumer operation | Catalog | Inventory | Pricing |
|---|---|---|---|
| Browse | Mandatory live | Live or bounded in-memory cache or unknown | Live or bounded cache or unknown |
| Eligibility quote | Mandatory live | Mandatory live | Mandatory live |
A live quote is not a reservation and does not give an atomic snapshot across services. Price is an integer in paise; quantity is 1–1000. Unknown stock/price is null; no cached fallback for quote. Each optional snapshot is cached only from validated successful data; its age is returned in milliseconds. Unknown individual records remain null.

## Default policy
Per dependency: 4 concurrent logical calls, 0 queued; each slot covers retries and backoff. 400ms attempt, 1600ms logical budget, maximum 3 attempts, 70 and 140ms backoff plus 0–30ms jitter. Retries only eligible transient categories. Threshold 3 consecutive failed logical calls; open 5000ms then a single half-open request with one attempt. Successful/reachable non-retryable probe closes; failure reopens. Cancelled caller and rejected calls do not count as downstream breaker failures. Generation fencing ignores stale observations for breaker decisions. Gateway request context is 5s and Go server has separate read/write limits. Optional cache age <=60000ms. Health endpoints intentionally separate process capability from data dependency availability.

![Breaker](diagrams/04-circuit.svg)

## API and observability
OpenAPI describes status codes and request fields. Authenticated /api/v1/resilience exposes counters and state; /metrics provides scrape-compatible text. Request IDs are validated 32 lowercase hex characters or regenerated, passed downstream and logged. Counters/cache are process-local and reset on restart. No central collector or persistent history. Concurrent fan-out uses goroutines and request contexts; service handlers bound database pool to 12 connections.

## Failure semantics
- Catalog unavailable: HTTP 503, no fabricated product list.
- Inventory/Pricing unavailable: browse HTTP 200 if catalog live, degraded true; snapshot age and source returned.
- Any required quote dependency unavailable: HTTP 503, no total. Business invalidity: 200 with eligible false and reason, syntax/validation invalid: 400.
- Fault endpoint uses independent bounded control client and both API and lab token, bypasses breaker intentionally so faults can be removed while it is open.

## Data
Catalog products: SKU PK, name, category, active. Inventory stock: SKU PK, nonnegative integer available. Pricing prices: SKU PK, positive integer price_minor, INR. Synthetic deterministic rows, no personal or payment data. Read-only runtime operations.
