# Test scenarios and evidence worksheet
Expected values assume synthetic fresh stock or unique keys. Validation report differentiates executed native tests from manual Compose/UI checks.

| ID | Test | Expected | Method |
|---|---|---|---|
| T01 | readyz | 200 DB UP | smoke |
| T02 | catalog count | 11 seed products | smoke |
| T03 | missing token | 401 | unit/smoke |
| T04 | malformed JSON/extra fields | 400 | unit |
| T05 | invalid key/quantity/scenario | 400 | unit/smoke |
| T06 | new order | 202 reserve_pending | smoke |
| T07 | original stable key | original request ID | integration/smoke |
| T08 | same key changed qty/scenario | 409 | integration/smoke |
| T09 | reserve transaction | one row, stock delta | integration |
| T10 | successful charge | exactly one charge ledger | integration |
| T11 | confirm | completed + confirmed | actual smoke |
| T12 | decline | compensated, declined, released | actual smoke |
| T13 | decline ledger | 0 ledger rows | integration |
| T14 | post-charge fulfillment fault | compensated/refunded/released | actual smoke |
| T15 | refund ledger | one charge and one refund | integration |
| T16 | decline and refund stock | net delta 0 | integration/smoke |
| T17 | concurrent 8 orders/5 units | 5 complete, 3 reject, stock 0 | actual HTTP |
| T18 | concurrent reserve race | 5 reserved, 3 rejected | integration |
| T19 | repeated release | restores only one unit | integration |
| T20 | unknown product | rejected, no payment | smoke |
| T21 | inactive product | rejected, no payment | smoke |
| T22 | insufficient stock | rejected, stock 0 | concurrency |
| T23 | payment process stopped | charge_pending, reserved, unavailable | native outage |
| T24 | payment restarted | automatic completion | native outage |
| T25 | crash after charge | charged participant, charge_pending saga | native crash |
| T26 | worker SIGKILL recovery | completed after lease expiry | native crash |
| T27 | duplicate charge after crash | ledger count exactly 1 | actual DB |
| T28 | expired lease stale advance | ErrLeaseLost | integration |
| T29 | 2PC prepare both | 2 pg_prepared_xacts, 100/100 visible | native |
| T30 | 2PC commit | 90/110 | native |
| T31 | prepared rollback | remains 90/110 | native |
| T32 | frontend tests | 5 passed | Vitest |
| T33 | frontend build/proxy | HTML and 11 products | Vite/native |
| T34 | GUI incident inspection | history/participant states visible | manual browser |
| T35 | Compose down/up / CI | persistent state, CI checks | manual |
Record environment, commit, IDs, state, participant rows, stock before/after, ledger counts, HTTP code, pass/fail and corrective action. Never claim expected outputs measured unless tested.
