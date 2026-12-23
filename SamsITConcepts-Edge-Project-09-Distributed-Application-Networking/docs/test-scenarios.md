# Test scenarios
Native and container learner checks are explicitly separate. Actual results in validation-report.md.
| ID | Scenario | Expected | Method |
|---|---|---|---|
| T01 | Gateway health | 200 | native |
| T02 | Gateway readiness | 200 | native |
| T03 | Missing catalog token | 401 | unit/native |
| T04 | Missing network token | 401 | unit/native |
| T05 | Six requests | three A, three B | native |
| T06 | Products | 15 identical | native |
| T07 | One successful attempt | one per healthy request | native |
| T08 | Round robin | A B A | unit |
| T09 | First 503 | second replica succeeds | unit |
| T10 | Both 503 | no items, 503 | unit |
| T11 | Upstream 401 | 502, only one attempt | unit |
| T12 | Untrusted CA | rejected, 503 | unit |
| T13 | TLS wrong hostname | curl rejects | native |
| T14 | CA verified TLS | correct localhost succeeds | native |
| T15 | DNS addresses | nonempty | native |
| T16 | TCP | successful connect | native |
| T17 | TLS negotiated | real version | native |
| T18 | HTTP readiness | 200 for both | native |
| T19 | Real catalog DB integration | 15 rows | race test |
| T20 | Stop A | B serves all reads | native |
| T21 | Stop A | actual A TCP failure | native |
| T22 | A initially chosen | two attempts, B success | native |
| T23 | A stopped | readiness remains UP | native |
| T24 | Both replicas stopped | gateway liveness UP | native |
| T25 | Both stopped | readiness 503 | native |
| T26 | Both stopped | catalog 503, no invented data | native |
| T27 | Restart replicas | both ready, alternating | native |
| T28 | Stop PostgreSQL | DNS/TCP/TLS still good | native |
| T29 | Stop PostgreSQL | HTTP readiness 503 both | native |
| T30 | Stop PostgreSQL | gateway liveness UP | native |
| T31 | Restore PostgreSQL | 15 identical products | native |
| T32 | React unit | 5 tests pass | native |
| T33 | React build | successful | native |
| T34 | Vite proxy | actual HTTP/TLS/DB response | native |
| T35 | Graceful shutdown | exits | native |
| T36 | Front DNS | gateway resolves | Compose make network |
| T37 | Services DNS and TCP | catalog names and ports | Compose make network |
| T38 | Data DNS and TCP | DB name, 5432 | Compose make network |
| T39 | Only web published | correct loopback ports | Compose inspect |
| T40 | Three zones | expected members, internal flags | Compose inspect |
| T41 | Ingress verified HTTPS | local CA success | Compose make validate |
| T42 | Docker TLS SAN mismatch | reject | Compose make tls |
| T43 | Actual network disconnect | B serves, A unavailable, recreate restores | Compose make partition |
| T44 | Container real outages | failover and restoration | Compose make failover |
| T45 | Hosted CI and cleanup | green workflow, project resources removed | learner |
