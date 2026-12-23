# Production-readiness and security
Local reference lab, not production deployment. Single replica and database, demo auth/no TLS, local volume not backup, no registry provisioning, no measured production SLA. 
- Propose availability/error budgets and p95/p99 for real retail browse/update. Measure under representative store hardware and WAN; quantify image transfer and cold boot, CPU/memory saturation, connection pool and DB latency. 
- Use locked dependencies, pinned base digests, SBOM, vulnerability policy, signed images/attestations and digest promotion. Version/revision linker values are not cryptographic evidence. No external registries needed for core exercise.
- Isolate SRE/debug permissions, no Docker socket or privileged mount. Read-only root, non-root, capabilities, resource/pid limits; DB separate least-privilege identity, mTLS/workload identity and audited RBAC. 
- Secrets from managed secret store, not image layers. Demo .env contains public local placeholders and network uses plaintext within one host; never expose real secrets.
- Production observability: central logs, metrics/alerts, tracing, SLO dashboards; include version, store identity and rollout ring. Avoid product/customer data in logs.
- HA and lifecycle: DB backup/restore and RPO/RTO tests, independent failure domains, Kubernetes startup/live/ready probes, rolling deployment/PDB, horizontal scaling with pool sizing, immutable digest rollback, schema expand-contract and compatibility. 
