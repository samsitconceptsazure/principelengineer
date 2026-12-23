# Local threat model
| Risk | Implemented control | Production gap |
|---|---|---|
| Duplicate sale after timeout | UNIQUE key immutable payload; one atomic booking | Tenant-scoped keys, retention, upstream payment idempotency |
| Oversell / concurrent write | DB SKU row lock, stock CHECK, ledger PK | Multi-SKU ordered locking, distributed inventory reservation |
| Runaway workers | Fixed worker cap, bounded channel, deadlines | Autoscale on queue age + business SLO, quotas |
| Excess pending rows | MAX_PENDING under admission advisory lock; 429 | Tenant quotas, max total journal retention; direct DB bypass not covered |
| SQL injection | Parameterized SQL, identifier-free dynamic input | Review future queries |
| Unauthorized submit/read | Loopback-only, synthetic data | OIDC/RBAC, TLS/mTLS, per-tenant policy/audit |
| Credential leakage | .env ignored, URL not logged; local-only credentials | Secret manager, credential rotation, least privilege roles |
| Profiling exposure | Optional loopback-only binding, not proxied | Disable by default; tightly restrict in prod |
| Invalid messages | Body/field/range validation, SQL checks | Schema evolution, semantic fraud checks; no real payments |
| Log disclosure | Structured request ID/status/route, no bodies/DSN | Centralized retention, protect log access |
| Supply chain | Locked Go/npm dependencies, multi-stage builds, non-root API | Digest pinning, scans, SBOM, signed releases |
| Unrecoverable volume loss | Named volume, backup procedure | HA DB, tested backups, DR RPO/RTO |
| Stuck poison job | Context deadline, polling retry, visible backlog/errors | Bounded retries with jitter, DLQ and alert escalation |

The app intentionally has no auth/TLS, payments, PII or public access. Do not deploy publicly. No security certification or vulnerability-free claim.
