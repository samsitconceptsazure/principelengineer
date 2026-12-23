# Test scenarios and evidence worksheet
Expected values assume fresh seeds or unique keys. See validation-report.md for executed/native results versus manual tests.

| ID | Test | Expected | Method |
|---|---|---|---|
| T01 | GET /readyz | 200 database UP | smoke |
| T02 | Catalog seed | 12 products | smoke |
| T03 | No bearer | 401 | unit/smoke |
| T04 | Invalid body/qty/key | 400 | unit/smoke |
| T05 | POST valid intent | 202 queued, stable ID | smoke |
| T06 | Order + outbox atomic | one durable row each | DB integration/Lab16 |
| T07 | Identical POST | same event ID, no duplicate outbox | integration/smoke |
| T08 | Changed qty same key | 409 | smoke/integration |
| T09 | Publish fails before DB mark | pending retained | integration |
| T10 | Publisher resumes | queued -> completed | Lab16 |
| T11 | Broker outage | 202, outbox pending | native outage |
| T12 | Broker restart | original order completes | native outage |
| T13 | Worker outage | published event queued | native outage |
| T14 | Worker restart | backlog drains | native outage |
| T15 | 8 parallel orders / 5 stock | 5 completed, 3 rejected, stock 0 | integration/native HTTP |
| T16 | Concurrent same event | one effect, duplicate | integration |
| T17 | Forced broker duplicate | unchanged stock | native real broker |
| T18 | Unknown product | rejected unknown_product | smoke |
| T19 | Inactive product | rejected inactive_product | smoke |
| T20 | Insufficient stock | rejected insufficient_stock | concurrency |
| T21 | Total paise | QA-LOAD qty2=200 | smoke |
| T22 | Transient retry | delivery 3 completed | native smoke |
| T23 | Permanent retry | failed, 3 deliveries, DLQ | native smoke |
| T24 | Failed order stock unchanged | zero decrement | native smoke |
| T25 | Corrected replay | generation 2, new event, completed | native replay |
| T26 | Old event after replay | duplicate no effect | integration |
| T27 | Malformed/unknown version | quarantine and DLQ | native poison |
| T28 | Same poison twice | one quarantine row | integration |
| T29 | Corrupted valid ID/payload | quarantine, legitimate event works | integration |
| T30 | Input helper API | 6 frontend tests pass | Vitest |
| T31 | React build | dist generated | Vite |
| T32 | UI poll, filter, select and replay | live status visible | manual GUI |
| T33 | Volumes down/up | orders and stream retained | manual Compose |
| T34 | CI pipeline | tests + Compose cleanup | GitHub workflow |
| T35 | Purge both volumes | fresh seeds after redeploy | manual deliberate reset |

For each test record environment, git commit, request/event IDs, order key, baseline & final stock, status/code, publication/consumer counts, pass/fail, evidence and action. Never claim sample output is measured unless verified.
