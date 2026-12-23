# Threat model
Assets: durable intents, order ledger, stock, outbox/inbox, stream events, DLQ history, bearer token and build chain. Boundaries: loopback browser->Nginx->API->DB; publisher->NATS->worker->DB. All host ports bind loopback; other local processes and bridge containers can still access plaintext broker/DB. No real PII or payment data.

| Threat | Lab defense | Production gap |
|---|---|---|
| Unauthenticated API | constant-time bearer check, no token in browser storage, read/write protected | OIDC/workload identity, method ACL, tenant scope and rate limiting |
| Unauthorized replay | requires failed state, row lock, new generation | operator-only permission, approval/audit actor and replay limit |
| Forged/poison event | strict event version/ID, validate DB immutable intent/generation, quarantine malformed | broker subject ACL/TLS, event producer identity/signature, schema registry |
| Duplicate effects | unique event IDs, transactional inbox and locks | scope keys by tenant/store, retention policy/tombstones |
| SQL injection | parameterized pgx, validated key/SKU/quantity | per-role DB permissions, security tests |
| Resource exhaustion | 16KB message/body max, 100 record listing, bounded DB pool/timeouts | quotas, backpressure admission, DLQ rate limits, memory/storage monitoring |
| Data tampering | local SQL constraints, no raw malformed payload persisted | signed audit log, at-rest encryption, backup/restore, access review |
| Secret exposure | .env ignored, HTTP token separate from DB, logs omit tokens | vault rotation, short-lived credentials, no shared demo values |
| Broker/DB compromise | no external listeners intended | mTLS and broker subject/account permissions, network policies, least-privilege DB role |
| Supply chain | Go/npm lock, pinned main versions, CI | digest pinning, SBOM, image signing, dependency scanning |

No TLS/broker auth or real RBAC is implemented. Never expose this stack to the internet, shared untrusted networks, customer records or actual payment events. Health endpoints low-information unauthenticated. NATS monitoring endpoint emits stream/account metadata locally. Raw poison discarded; production may require encrypted and access-reviewed quarantine retention.
