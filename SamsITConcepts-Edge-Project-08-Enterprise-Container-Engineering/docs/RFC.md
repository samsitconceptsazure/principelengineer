# RFC-008 — Immutable retail service container baseline
**Status:** proposed/pre-production lab implementation. **Reviewers:** Platform, SRE, security, product and application teams.

## Problem
Edge services ship across heterogeneous environments. Uncontrolled base images, root containers, host exposure, mutable deployment and weak failure semantics make maintenance and recovery risky. We need reproducible portable engineering exercises while preserving store state through replacement.

## Requirements and acceptance
- Multi-stage builds and dependency locks; embedded build version/commit-like metadata and OCI labels; runtime excludes toolchain.
- Use non-root, read-only root, no Linux capabilities, no-new-privileges, bounded resource usage on API/web. No privileged access or Docker socket. Only local loopback UI published.
- Separate frontend/data networks and named database volume; preserve row+version across API/DB recreation.
- Validated synthetic service, token, one concurrent stock update wins, stale returns 409. 
- Health/readiness and graceful restart; on stopped DB liveness UP and readiness/catalog 503; restore catalog.
- Build/tag/deploy alternate release, verify runtime build metadata and same persisted data, rollback baseline. CI includes static/unit, live stack, integration, verify and cleanup.
- Measure real image sizes, cache, limits and health via commands on Docker Desktop, not fabricated outputs. Native test status documented separately.

## Alternatives
Single-stage full SDK image: easy debugging, larger attack surface/startup transfer. Chosen static minimal Go image and separate test/debug contexts. Distroless with certificates/debug options could support TLS and richer needs. Rootful privileged containers rejected; separate network and narrow read-only permissions. Host bind mount DB rejected for portable local deployment; named volume easier but not backup. Kubernetes/registry/managed database future steps; Compose lower burden for local hands-on.

## Rollout, recovery and tradeoffs
Local practice then GitHub CI; assess multi-architecture images, SBOM and vulnerabilities; use organization registry and immutable digests; stage/canary by store group with version skew testing. Expand-contract database migrations, reversible application deployment, explicit backup/restore and rollback criteria. Single host and one DB are deliberate constraints, not enterprise HA. 
