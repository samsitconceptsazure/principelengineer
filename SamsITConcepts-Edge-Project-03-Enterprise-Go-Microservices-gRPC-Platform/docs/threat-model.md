# Threat model | Local sandbox
Assets: inventory quantity and reservation ledger, order/price integrity, service identities, DB volume, API token, source and build chain. Trust boundaries: browser -> same-origin Nginx -> REST adapter -> gRPC services -> PostgreSQL. All host ports loopback; local bridge still not cryptographically trusted.
| Risk | Existing defense | Production gap |
|---|---|---|
| Unauthorized HTTP | Constant-time bearer comparison, 401 | OIDC/JWT signature, issuer/audience/expiry, RBAC, tenant isolation |
| Unauthorized gRPC | Separate internal bearer, interceptor | mTLS, workload identity, method ACL; shared token permits reserve |
| Secret leakage | .env ignored, no token logging or localStorage | Vault/Secrets Manager, rotation, short-lived identity, no demo secrets in release |
| SQL injection | parameterized pgx queries, strict keys and quantity | security regression tests and least-privilege DB roles |
| Replay / oversell | unique keys, row locks, quantity and stock constraints | tenant/store-scoped key, TTL/retention and reconciliation |
| Input resource exhaustion | size/limit/timeouts, bounded pools | rate limits, bulkhead, per-tenant quota, request queue limits and monitoring |
| Tampering/eavesdropping | loopback only; no TLS implemented | HTTPS and mTLS, certificate policy, encrypted disk/backups |
| Sensitive logs | IDs, method, code, duration only | log classification, retention, audit actor and tenant |
| Supply chain | pinned Go modules/npm lock, CI | digest-pinned verified images, SBOM, vulnerability and provenance scanning |
| Lost DB | named persistent volume | backups, PITR, restore drills, replication and RPO/RTO |
Health endpoints unauthenticated expose only availability. Browser uses token in memory. This is not safe for internet exposure; no real payments, PII, cloud assets or card data. Direct local gRPC is intended for lab learners only. Before production assign identities and separate DB privileges; never share the internal token with browser users.
