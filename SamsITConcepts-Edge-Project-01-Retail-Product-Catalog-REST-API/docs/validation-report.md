# Validation report — Project 01

**Scope:** source code and running local native stack, using Go 1.24.11, Node 24.24.0/npm 11.21.0, PostgreSQL 16.16 and headless Chromium 133. All data was synthetic. PostgreSQL was a real native instance initialized in a disposable workspace and accessed over loopback, not a mock or cloud database. The browser used Vite's same-origin proxy. The intended learner stack is Go 1.24.11 / Node 22 LTS and Docker Compose on macOS/Linux.

| Check | Result | Evidence |
|---|---|---|
| Go module resolution and build | PASS | go.sum present; built cmd/catalog |
| Go vet | PASS | executed against backend packages |
| Go unit and race tests | PASS | 19 HTTP subcases, 7 invalid-input subcases plus normalization |
| PostgreSQL migration and seed | PASS | Created schema; 15 seeded products |
| Real PostgreSQL repository integration | PASS | Unique SKU, read/filter and simultaneous updates: one succeeds, other conflicts; stale delete blocked; actual deletion |
| Catalog Go statement coverage | 84.8% | [Go integration summary](evidence/go-integration-summary.txt); main wiring not unit-covered |
| React/Vitest unit tests | PASS | 6 tests: money conversion, URL encoding and API error/no-content adapters |
| TypeScript + Vite production build | PASS | dist generated successfully |
| Direct HTTP API smoke | PASS | [Output](evidence/direct-api-smoke.txt) |
| Vite same-origin proxied HTTP smoke | PASS | [Output](evidence/vite-proxy-smoke.txt) |
| Actual browser UI acceptance | PASS | Real create/search/edit/delete; [desktop](evidence/catalog-desktop.png), [mobile](evidence/catalog-mobile.png), [output](evidence/browser-acceptance.txt) |
| PostgreSQL outage and recovery | PASS | Liveness 200; readiness and list 503 when stopped; readiness/list 200 after restart using same API |
| Small local performance experiment | PASS | 100 GETs, 5 workers, no errors; [recorded output](evidence/local-benchmark.txt) |
| SVG and configuration static validation | PASS | All 10 SVG files parsed as XML; YAML files parsed; Bash syntax and Python compile checked |
| macOS exact machine execution | NOT RUN | Native execution occurred on Linux |
| Docker build/Compose health + Nginx proxy | NOT RUN | Docker daemon/CLI unavailable here; CI and learner script prepared |
| Actual GitHub workflow | NOT RUN | Requires user's GitHub repository |
| Security scanning/digest pinning | NOT RUN / NOT IMPLEMENTED | Later project; no zero-vulnerability claim |
| Cloud/Kubernetes deployment | NOT APPLICABLE | Project 01 is local only |

### Benchmark qualification
One short read-only run via Vite proxy achieved 100/100 successful requests, 717.32 total requests/sec, P50 5.44 ms and P95 14.22 ms. This was an isolated run against a tiny 15-row dataset, not representative of a production retail store network. Treat it as evidence of a working test procedure only. Re-run on your machine and record actual measurements.

### Genuine application screenshots
Captured from the running React application connected to the Go API and PostgreSQL. Desktop displays all columns; on a narrow viewport, the catalog table scrolls horizontally to keep all fields and actions usable.

![Actual desktop catalog](evidence/catalog-desktop.png)

![Actual mobile catalog](evidence/catalog-mobile.png)

### Reproduce
- Run make unit, make integration, make up, make validate.
- Optional browser: create a Python venv, install playwright and browser, then `python scripts/browser-acceptance.py` on a fresh seeded running stack. Set BASE_URL=http://127.0.0.1:5173 for native Vite. The captured authoring run used a real headless Chromium with equivalent actions; the portable script has best-effort cleanup. This optional browser script is not part of the default CI.
- Perform Lab 04 DB stop/start checks and run scripts/benchmark.py.

No cloud resources, expenses, real payment data or production claims. Capture new local evidence after running Compose and GitHub Actions.
