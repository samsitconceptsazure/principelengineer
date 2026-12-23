# Test catalogue
Executed evidence applies to native Go/PostgreSQL and HTTP, not Compose. Manual items are learner checks. Run only on this disposable lab.

| ID | Operation | Expected | Coverage |
|---|---|---|---|
| T01 | GET readyz | UP, gateway scope | smoke |
| T02 | Catalog without token | 401 | smoke |
| T03 | Healthy catalog | 11 rows | smoke |
| T04 | QA-LOAD inventory | 1000000 | smoke |
| T05 | QA-LOAD price | 100 paise | smoke |
| T06 | Quote QA-LOAD x2 | eligible, total 200 INR minor | smoke |
| T07 | QA-LOW x3 | insufficient_stock | smoke |
| T08 | PER-002 | inactive_product | smoke |
| T09 | QA-NOSTOCK | inventory_record_missing | smoke |
| T10 | NO-SUCH | unknown_product | smoke |
| T11 | Zero quantity | 400 | smoke |
| T12 | Quote repeated | stock unchanged | smoke |
| T13 | Fault without control token | 403 | fault script |
| T14 | Two transient 503s | third attempt succeeds | fault script |
| T15 | Retry count | delta 2 | fault script |
| T16 | HTTP 400 | one attempt only | fault script |
| T17 | Nonretryable reachable | closed | fault script |
| T18 | Delay 1300ms | 3 timeouts | fault script |
| T19 | Logical deadline | elapsed <2.5s lab tolerance | fault script |
| T20 | Healthy domain unaffected | catalog/pricing live during inventory delay | fault script |
| T21 | Optional snapshot | stale marked | fault script |
| T22 | Live quote during outage | 503 null total | fault script |
| T23 | Concurrent 16 calls | inventory peak <=4 | fault script |
| T24 | Saturation | rejects increase | fault script |
| T25 | Circuit 3 failed calls | open, 9 attempts | fault script |
| T26 | Open reject | zero attempts added | fault script |
| T27 | Cooldown and normal | half-open then closed | fault script |
| T28 | Malformed JSON | invalid response, no retry | fault script |
| T29 | Real inventory stopped | degraded browse, quote 503 | native outage / Compose script |
| T30 | Cache expires | null, not zero | native outage / Compose script |
| T31 | Inventory restarts | healthy quote | native outage / Compose script |
| T32 | Real catalog stopped | 503 no list; pricing live | native outage / Compose script |
| T33 | Catalog restores | eligible quote | native outage / Compose script |
| T34 | Auth metrics | state 0 after recovery | native HTTP |
| T35 | React client and build | five tests and TypeScript build | Vitest/Vite |
| T36 | UI proxy catalog | actual gateway data | native Vite HTTP |
| T37 | Disabled lab controls | denied | Go unit |
| T38 | UI token/fault cards | expected controls and values | manual browser |
| T39 | Docker down/purge | lab resources removed | manual Compose |
| T40 | GitHub workflow | all steps green | hosted CI (not run) |

Go unit/race tests cover retry classification, probe admission, bulkhead, timeout/malformed, cache/quote, authentication and DB integration. Exact test names and pass results in evidence directory.
