# Validation report
Execution performed during project creation on Linux amd64 with Go 1.24.11, actual PostgreSQL 16.16 embedded distribution, actual TCP gRPC/HTTP processes and npm tooling. Local database schemas were applied to three app databases and three isolated test databases. Raw test logs under evidence/; local example tokens are not production secrets.

| Component | Result |
|---|---|
| protobuf code generation | PASS using protoc (grpcio-tools) and pinned protoc-gen-go / protoc-gen-go-grpc |
| Go compile (3 CLI binaries; 4 server roles) | PASS |
| Go gateway/platform unit checks | PASS |
| Go real network & PostgreSQL integration with -race | PASS; 8 competing orders, 5 completed, 3 rejected, stock 0 |
| Injected post-reservation response loss | PASS; pending -> completed; stock delta 2; 1 reservation |
| REST smoke with real processes | PASS: health, auth, catalog, total, replay, conflict, stock, business rejections and validation |
| Legacy generated native client vs live v1 server | PASS: all original 4 fields equal, new client gets additive fields |
| Actual Inventory process outage and restart | PASS: HTTP 503 + durable pending, then completed on same key and stock delta 1 |
| React Vitest | PASS 5 tests |
| React TypeScript and production Vite build | PASS |
| Docker Compose end-to-end | NOT EXECUTED: Docker engine unavailable in this environment. Run deploy, validate, integration, contract on Mac |
| Interactive browser GUI / Nginx container | NOT EXECUTED; frontend build verified, manual lab UI test required |
| GitHub Actions cloud run | NOT EXECUTED; workflow supplied |
| Performance, production TLS, GKE/EKS | NOT EXECUTED / outside scope; targets not benchmarks |

Native processes used the same Go code and database SQL as Compose. Test injection is not a simulated completed deployment: the stock commit and RPC were real, then a deliberate wrapper returned Unavailable. No real cloud infrastructure was created. Don't infer production SLO or platform readiness from local tests.

Static final checks: Go vet, Go unit tests, YAML parse (Compose, OpenAPI, CI), bash syntax checks, Python AST parse, all ten SVGs are valid XML. Docker Compose rendering and runtime health remain unverified in this environment. Mermaid source was generated alongside SVGs; SVG was rendered using Graphviz (sequence SVG generated directly), not Mermaid CLI.
