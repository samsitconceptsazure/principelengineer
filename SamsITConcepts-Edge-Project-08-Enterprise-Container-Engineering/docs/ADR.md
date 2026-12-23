# Architecture decision records
| ID | Decision | Trade-off |
|---|---|---|
| ADR-008-01 | Multi-stage Go static scratch runtime and separate test/build stage | Smaller artifact, no shell or CA bundle. Production external TLS would require trust store. |
| ADR-008-02 | Nginx non-root with read-only root plus bounded tmpfs | Supports static React/proxy with narrow mutable directory; custom config required. |
| ADR-008-03 | API and web non-root, no caps, no-new-privileges, limits | Security/isolation improved; debug via separately scoped tools, not privileged app. |
| ADR-008-04 | Front/data segmentation; data internal; publish web loopback only | Limits exposure, API dual-homed by design. Not a replacement for network policy. |
| ADR-008-05 | PostgreSQL named volume | Independent of container lifecycle; initialization on empty volume. Backup/restore separate. |
| ADR-008-06 | Optimistic stock update version | Prevents silent overwrite; clients handle 409 and refresh; not idempotent order system. |
| ADR-008-07 | Distinct liveness/readiness; return 503 on unavailable DB | Avoid empty successful catalog and misleading liveness; Compose health does not restart unhealthy process. |
| ADR-008-08 | Versioned local images and rollback of API only | No rolling deployment/zero downtime, tags mutable. Production digest promotion and migrations. |
| ADR-008-09 | Same-origin HTTP and development bearer | Simple safe local use; production mTLS/TLS, OIDC/workload identity and DB least privilege needed. |
| ADR-008-10 | Isolated debug/test profiles; no Docker socket exposure | Reproducible tests without bloating runtime; debug images pulled as needed. |
