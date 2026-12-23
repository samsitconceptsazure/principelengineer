# Threat model — local sandbox
Assets: inventory, reservation/payment/ledger rows, saga history and leases, API/internal credentials, code and data volume. Boundaries: browser -> Nginx -> API -> orders; worker -> internal Inventory/Payment REST -> separate DBs. Loopback/bridge is not production trust. No real PII, card or transaction network.

| Threat | Local defense | Production gap |
|---|---|---|
| Unauthorized external API | constant-time bearer, no localStorage, separate internal token | OIDC, scoped RBAC, tenant isolation, token rotation |
| Internal service impersonation | shared internal bearer, method validation | mTLS/workload-specific identity, method ACLs |
| Duplicate charge/inventory | unique stable key and payload, local transaction, terminal transition, ledger PK | tenant/store-scoped keys and retention, provider idempotency guarantee |
| Stale worker | lease/state/token/expiry fenced update | lease monitoring, participant fencing where non-idempotent, distributed clocks |
| Tampering with scenarios | validate known scenario and input | synthetic fault controls removed from release, no client-triggered faults |
| SQL injection | parameterized pgx, strict keys, bounds | least-privileged DB roles, security regression |
| Data leak | no token logs, local files ignored | encrypted transport/storage, vault, audit retention |
| Denial of service | body 16KB, list 100, bounded timeouts and pools | quotas, backpressure, bulkheads, circuit breaking, pending-age alert |
| In-doubt 2PC lock | isolated demo GIDs, exit cleanup | strict coordinator decision logs, monitor pg_prepared_xacts, disable unused 2PC |
| Supply chain | module/npm lock, CI | SBOM, signed/digest-pinned images, scan |
| DB loss | persistent volume | replication, backups/PITR and restore tests |
Do not expose stack or use real payment details. Compensation is synthetic state change; no PCI/regulated production claim. No production mTLS, per-role DB accounts or separate physical failure domain.
