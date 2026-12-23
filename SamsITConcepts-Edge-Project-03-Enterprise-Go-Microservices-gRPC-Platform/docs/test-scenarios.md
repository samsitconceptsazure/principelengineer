# Validation scenarios and learner worksheet
Execute in local sandbox; automated where identified. See validation-report.md for measured evidence. Create uniquely named intents; do not reuse a key across scenarios. Sample data is synthetic.

| ID | Test | Steps/input | Expected | Evidence mechanism |
|---|---|---|---|---|
| T01 | API readiness | GET /readyz | 200 all UP | smoke |
| T02 | Catalog list | GET /products | 11 starter products | smoke |
| T03 | v1 Product RPC | QA-RACE | price 250, category Lab | native + integration |
| T04 | Missing HTTP auth | GET /products w/o header | 401 | smoke/unit |
| T05 | Missing internal auth | native connection no metadata | Unauthenticated | integration |
| T06 | External token at internal RPC | use API_TOKEN | Unauthenticated | Lab14 |
| T07 | Bad SKU/key/qty | quantity 0, invalid format | 400 / InvalidArgument | smoke/unit |
| T08 | Unknown product lookup | GET /products/BAD | 404 | gateway unit |
| T09 | Complete order | QA-LOAD qty2 | 200 completed and total "200" | smoke |
| T10 | Replay | same key/payload | same order, no extra deduction | smoke |
| T11 | Key conflict | same key/different qty | 409 | smoke |
| T12 | Unknown SKU order | NO-SUCH-SKU | 200 rejected unknown_product | smoke/integration |
| T13 | Inactive SKU order | PER-002 | rejected inactive_product | smoke/integration |
| T14 | Missing stock row | QA-NOSTOCK | rejected unknown_inventory | smoke/integration |
| T15 | Concurrent scarce stock | 8×1 on 5 units | 5 complete, 3 reject, stock 0 | integration |
| T16 | Commit response lost | test wrapper after real Reserve | pending then completed, delta2, one row | integration |
| T17 | Dependency stopped | stop inventory, POST QA-LOAD | 503/504 and durable pending | Lab14, native evidence |
| T18 | Restore dependency | restart then same key | completed, delta1 | Lab14, native evidence |
| T19 | HTTP JSON format | GET product | quoted int64, snake_case | smoke/unit |
| T20 | Invalid/extra JSON field | POST unknown property | 400 | gateway unit |
| T21 | Legacy client | contract.sh | original 4 fields and new category | actual native contract |
| T22 | UI auth/session | copy token, refresh | catalog/status loaded | manual browser |
| T23 | UI order / refresh | submit and replay | same key/ledger | manual browser |
| T24 | UI API helper | npm test | five tests pass | Vitest |
| T25 | Persistence | down/up without purge | existing orders and stock preserved | manual Compose |
| T26 | Order filter | status=completed | only completed | manual API |
| T27 | Cleanup | cleanup normal | project stopped/volume retained | manual Compose |
| T28 | Destructive reset | --purge | seed restored after deploy | manual only with consent |
| T29 | Frontend build | npm run build | dist output | actual build |
| T30 | CI pipeline | push to GitHub | checks, integration and teardown | GitHub CI (not run here) |

Record per case: date, git commit, CPU/RAM, test command, actual status, request ID, baseline stock, final stock, pass/fail, corrective action. Never conflate sample expectations with executed output.
