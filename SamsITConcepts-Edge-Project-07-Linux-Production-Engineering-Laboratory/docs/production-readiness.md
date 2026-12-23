# Production readiness and security
Local prototype, not production HA or an externally exposed application.

## NFR targets for future validation
Proposed catalog p95 <300ms with representative hardware/data and traffic; availability 99.9% with explicitly defined user-facing success. Readiness detects DB unavailability, not an SLA. Measure p95/p99, errors, rate, saturation, CPU throttling, RSS/cgroup events, I/O, FD/PID utilization and pool wait times; build alerts around SLO burn. No production latency/capacity measurement claimed.

## Security / operational gaps
- Bind loopback and use synthetic data only. Demo bearer in .env, API reads only fixed kernel paths and DB; never pass commands from browser. No TLS, rotation, production identity.
- Nonroot/cap drop/no-new-privileges API, limit CPU/PIDs/memory, command bound per invocation. These do not replace tenant screening or ingress quotas. Multiple concurrent load commands can exceed intended budget; run serial only.
- Diagnostic tools intentionally in lab runtime; production minimal image, controlled ephemeral diagnostics/audit, image digests and scans, SBOM, patch management.
- Consider separate credentials with DB read-only role, secret store, TLS and network policy. Current demo DB owner has broader rights, despite read-only API.
- Multi-replica compute with health-based routing and independently resilient DB, backups/restore RPO/RTO test; service identity and PDB; load and failure testing. 
- Centralized structured logs, time series metrics & tracing; this UI gives snapshots only, no historical SLO. Avoid exposing /api/v1/system to untrusted clients.
