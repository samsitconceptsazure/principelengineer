# Validation report
Actual Linux amd64, Go 1.24.11, PostgreSQL 16.16, independent Go API/inventory/payment/worker processes (two workers during concurrent test), TCP HTTP, real SQL. No actual payment provider or money. Logs in evidence/.

| Component | Result |
|---|---|
| Go compile + unit | PASS |
| Real isolated DB/race integration | PASS: 3 scenario outcomes, lease fencing and concurrent reservations |
| Normal success | PASS: confirmed & charged, stock delta 2 in actual HTTP smoke |
| Payment decline | PASS: released & declined, stock delta 0, zero ledger (integration) |
| Fulfillment failure | PASS: refunded & released, stock delta 0; charge+refund ledger |
| Eight actual concurrent orders | PASS: 5 completed, 3 rejected, stock 0 |
| Repeat release | PASS: one unit restored only |
| Stable-key replay/conflict, auth, invalid/unknown/inactive | PASS |
| Actual payment process stopped/restarted | PASS: charge_pending with retry, reserved stock, then completed |
| Actual worker SIGKILL after charge | PASS: payment charged, saga charge_pending; lease expiry, same-key retry, completed |
| Native payment DB after crash | PASS: exactly one charge ledger row |
| Native two-phase prepare/commit/rollback | PASS: 2 prepared entries, 100/100 before commit, 90/110 after, abort preserves 90/110 |
| Frontend Vitest | PASS 5 tests |
| TypeScript/Vite build and actual dev proxy | PASS |
| Docker Compose / Nginx runtime and Compose-specific scripts | NOT EXECUTED: Docker engine unavailable; validate on Mac |
| Interactive browser | NOT EXECUTED; GUI manual |
| Hosted GitHub Actions | NOT EXECUTED; supplied workflow |
| Production HA, performance, security and cloud | Out of scope / not tested |

Initial integration exposed SQL parameter type ambiguity; fixed explicit bigint cast and reran successfully. Fault after charge is deliberate, but charge/DB commit and process SIGKILL are real. 2PC uses isolated logical DBs on one PG instance and manual coordinator, not production 2PC recovery. No production SLO measured. Native services use same source/SQL as container stack.

Static final checks: Go vet and unit checks, YAML parse (Compose, CI, OpenAPI), Bash syntax, Python AST parsing, all ten SVG files valid XML. Mermaid source generated alongside rendered Graphviz (sequence diagram directly rendered), Mermaid CLI rendering not separately executed. Docker-specific health/start/mount behavior remains unverified here.
