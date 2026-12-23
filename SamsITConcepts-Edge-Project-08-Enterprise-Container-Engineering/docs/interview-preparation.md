# Principal Engineer interview prep — enterprise containers

## 20 questions and model answers
1. **Container versus image?** Image is content-addressed layers/config; a running container adds process, namespaces, cgroups and writable layer. Named volumes persist independently.
2. **Dockerfile build context?** Files sent to build; .dockerignore excludes node_modules, env and generated outputs; smaller context and fewer secrets. Lockfiles and dependency-first COPY improve cache.
3. **Multi-stage benefit?** Build/test tools remain in intermediate stage, only binary/static assets copied runtime. Smaller runtime and reduced attack surface, not automatically secure.
4. **Scratch versus distroless?** Scratch empty; static binary works with no libc/shell, but trust store/timezone may be missing. Distroless can provide base runtime/CA. Debug externally.
5. **Why CGO_ENABLED=0?** Build pure Go static binary when dependencies support it; check file/ldd. CGO required for race detector/native C libs; test builder distinct.
6. **Layer cache?** Cache keyed by relevant inputs/instructions; dependency-first copy and BuildKit cache mounts reduce repeated work. No secret in ARG/ENV or layers.
7. **Tag vs digest?** Tags mutable aliases; digest identifies immutable manifest. Sign and promote digest; embed build metadata for human debugging; labels alone aren't provenance.
8. **Multi-arch?** Build native/target OS and architecture manifests; inspect compatibility. Buildx supports multi-platform; test actual architecture, QEMU may be slow.
9. **PID 1 and SIGTERM?** Runtime signal delivered to main process; exec form avoids shell swallowing. Go handles TERM with shutdown context; grace period must exceed drain.
10. **Non-root vs cap_drop?** UID limits filesystem/permissions; capabilities split privileges. no-new-privileges prevents elevation; read-only root reduces writes; network policy and seccomp still needed.
11. **Why bounded tmpfs?** Make only required ephemeral paths writable while root immutable; data lost on restart, memory accounting matters.
12. **Container resources?** Cgroups constrain CPU/memory/PIDs; inspect limits and usage, quota throttling and OOM; tune with measured load. 
13. **Compose DNS / networks?** Service names resolve on shared user-defined networks. Front web/API and separate data API/DB. Internal network restricts external connectivity; avoid publishing DB. Dynamic proxy resolution handles recreated container IP.
14. **Volume vs bind mount?** Named runtime-managed volume persists; bind mount host path; tmpfs ephemeral memory. Volumes do not replace backups. Schema init only fresh volume.
15. **Healthcheck vs restart?** Health reports state, dependencies boot order helps startup but not runtime resilience. Restart policy responds to process exit, not merely unhealthy. Separate process liveness and dependency readiness.
16. **Why optimistic version?** Conditional update WHERE version; one winner, stale conflict. Refresh before retry; ambiguous network outcome requires status validation.
17. **What to log?** Request ID, route, status, duration, build version; don't log bearer/data. Add central collectors, metrics and tracing in production.
18. **Rollback with DB migrations?** Application image rollback only safe if schema backward compatible; expand/contract and mixed-version tests, backups and recovery plan. This lab changes release tag only.
19. **Container supply chain?** Pin reviewed base digests, reproducible builds, SBOM, vulnerability scan, signature/provenance, verified registry policy, no credentials in layers. Scan dependencies despite minimal base.
20. **Edge distribution challenges?** Multi-architecture, intermittent WAN, local caching, offline updates, store-by-store rollout, artifact signing, resource bounds, state preservation and rollback.

## Scenario-based leadership
- A Go image exceeds 1 GB: inspect history/size, compare builder vs runtime, layer caching and minimal distribution; measure actual sizes and startup.
- A container exits during rollouts: inspect process state, exit code, logs and health; verify signals, grace, resource limits and dependencies. Don't add privileged mode.
- Web gets 502 after API recreate: identify proxy service DNS cache and new IP, check networks/readiness; short TTL and dynamic resolve; verify actual recovery.
- Database volume disappeared after redeploy: investigate Compose project/volume and -v cleanup, restore backups; no automatic recreation of real data.
- Security found root and Docker socket: remove privileged mount, non-root/cap drop/read-only, independent debug tooling and security policy.
- A store uses ARM while CI builds AMD64: multi-arch image/index, test target hardware, promote digest per platform and audit build metadata.
- Rollback image fails with migrated DB: pause rollout, verify compatibility, use expand-contract and tested recovery; don't blindly roll back schema.
- A principal must align multiple squads: present RFC, POC and actual tests; define shared base image, constraints, version policy, deployment/rollback acceptance and mentorship.

## STAR practice
Situation: retail edge application requires portable safe container delivery. Task: standardize immutable builds, secure runtime and data continuity. Action: implemented multi-stage build, separated networks, version metadata, volume persistence, health, optimistic edits, scripted rollback and validation. Result: use actual native integration evidence from validation-report; run Compose on Mac before claiming image size, security settings or container lifecycle results. Connect your AWS/DevOps experience to platform-wide design reviews.
