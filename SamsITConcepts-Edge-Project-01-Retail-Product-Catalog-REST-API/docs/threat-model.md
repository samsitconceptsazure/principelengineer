# Threat model (local lab)

Trust boundaries: browser to loopback Nginx/API; API to PostgreSQL on local Compose network; repository/build and dependencies. Assets: synthetic product rows, lab credential, application source and logs.

| Threat | Existing lab control | Remaining risk / future work |
|---|---|---|
| Unauthorized CRUD | Bind only loopback; no real data | No authentication/authorization; add OIDC and role-based access before shared deployment |
| SQL injection | pgx parameter binding, literal text filter, DB checks | Review any future dynamic SQL |
| Mass assignment | Strict JSON decoder; known input fields; required numbers | Add authorization per writable field in real service |
| Resource exhaustion | 64 KiB body, bounded page, query timeout, pool size | Rate limit, per-client quota, load tests; large offsets still costly |
| Lost update | Compare version in same SQL mutation | Conflict handling and audit; POST idempotency not yet implemented |
| Credential exposure | .env excluded, no URL logged, local test credential | DB owner broad privileges; dedicated roles + secret rotation + managed secrets for prod |
| Transport interception | Loopback only | TLS/mTLS and DB TLS required when remote |
| Vulnerable dependencies/images | Go/npm lockfiles, CI tests | Audit packages, SBOM/scans, sign immutable images in Project 23; no zero-CVE claim |
| XSS through product text | React text rendering, no raw HTML, nosniff | Add production CSP and security reviews |
| Destructive delete | Explicit UI confirmation + version | No row-level auth or audit; add soft deletion, retention and permission checks |
| Backup disclosure | Local synthetic data; artifacts ignored | Encrypt backups, restrict access, retention and restore test |
| Logging injection / information disclosure | Structured logs; don't log request body, full query or DSN | Review log pipeline, access and retention |

No payment information is accepted. PCI DSS is a later domain discussion only. No production security/compliance certification or attestation is claimed.
