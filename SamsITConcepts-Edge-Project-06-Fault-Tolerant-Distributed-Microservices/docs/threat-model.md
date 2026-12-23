# Threat model and security boundaries
Assets: data correctness, availability, demo tokens, fault controls. Trust boundaries: browser → gateway, gateway → domain services, domain → PostgreSQL. All exposed host ports bind loopback; HTTP only inside local lab. API and internal and fault tokens are distinct; internal service endpoints use internal bearer, lab route requires API bearer and X-Lab-Token, disabled if LAB_ENABLED=false. Token checks constant-time; body and header limits, strict JSON parsing, SKU/quantity validation, bounded deadlines, no external user URLs. Do not log authorization values. The UI holds supplied tokens in runtime memory; reset by reload. The data is synthetic and intentionally shared DB demo user.

| Threat | Local mitigation | Production work |
|---|---|---|
| Unauthorized fault injection | Separate lab token + enable flag | Remove control routes/build, RBAC, audit |
| Token interception | Loopback, private Compose network | TLS/mTLS, workload identity, rotating short-lived credentials |
| Downstream resource exhaustion | Deadlines, semaphore, retry budget | ingress rate limit, fleet retry budget, quotas, load test |
| Forged/invalid dependencies | Validate payloads before cache | schema versions, signed snapshots, authenticated transport |
| Lateral DB access | Logical DBs | Per-service least-privilege roles, network policies, separate DB as needed |
| Stale quote accepted | No fallback for quote | inventory reservation workflow and end-to-end idempotency |
| Supply-chain risk | manifests/lockfiles, pinned Go patch | scans, SBOM, digests, signing, dependency updates |
