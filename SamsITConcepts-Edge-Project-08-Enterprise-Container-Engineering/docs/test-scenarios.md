# Test catalogue
Expected results are not claimed container measurements. See validation report for actual native evidence and remaining client-only Compose checks.

| ID | Scenario | Expected | Method |
|---|---|---|---|
| T01 | Liveness unauthenticated | 200 UP | native/smoke |
| T02 | Ready seeded DB | 200 reachable | native |
| T03 | Catalog unauthenticated | 401 | native |
| T04 | Build without token | 401 | unit |
| T05 | Valid catalog | 15 unique SKUs | native |
| T06 | Valid build version | 1.0.0 | native |
| T07 | Embedded revision | build metadata | native |
| T08 | Stock edit | 200, stock assigned, version +1 | native |
| T09 | Two simultaneous writes | exactly one 200 one 409 | native/race |
| T10 | Invalid negative stock | 400 | native |
| T11 | Stock >1000000 | 400 | unit |
| T12 | Missing stock/version | 400 | unit |
| T13 | Expected version zero | 400 | unit |
| T14 | Extra JSON field | 400 | unit |
| T15 | Trailing JSON value | 400 | unit |
| T16 | Unknown SKU | 404 | native |
| T17 | Rejected writes | unchanged current row | native |
| T18 | SQL seed/products | 15 | native |
| T19 | Race integration on isolated DB | PASS | native, CI |
| T20 | Static Go binary | file reports statically linked | native |
| T21 | Alternate native binary | 1.1.0 metadata | native |
| T22 | Rollback native binary | 1.0.0 and same row/version | native |
| T23 | DB process stopped | liveness 200 | native |
| T24 | DB process stopped | readiness 503 | native |
| T25 | DB process stopped | catalog 503 | native |
| T26 | Actual DB restart | stock/version persisted | native |
| T27 | SIGTERM | graceful_shutdown log | native |
| T28 | Client API test | 5 tests | Vitest |
| T29 | React build | TypeScript + Vite success | native |
| T30 | Vite proxy | actual HTTP catalog/stock | native |
| T31 | Image runtime size/layers | measure actual ID/history | learner |
| T32 | Build cache | observe repeat build steps | learner |
| T33 | Scratch lacks shell | exec fails expected | verify |
| T34 | API/Web UID and immutable root | 10001/101, read-only | verify |
| T35 | Capabilities/no-new-privileges | inspected settings | verify |
| T36 | Limits | positive memory/CPU/PIDs | verify |
| T37 | Port scope | web loopback only | verify |
| T38 | Networks | data internal; no web/DB overlap | verify |
| T39 | DB volume | named volume at PGDATA | verify |
| T40 | API/db recreated | same row revision | persistence |
| T41 | Compose outage and recover | same actual catalog | outage |
| T42 | Release image rollback | version + data preserved | rollback |
| T43 | Nginx same-origin and proxy | UI loaded + API success | validate |
| T44 | UI edit two stale tabs | 409 and refresh | learner |
| T45 | GitHub CI and cleanup | all steps green | learner |
