# RFC-007 — Linux production engineering learning platform
**Status:** prototype accepted for local lab. **Reviewers:** Platform, SRE, Security, application engineering, product.

## Problem
An engineer needs to diagnose a retail service beyond application code: CPU saturation, memory pressure, filesystem, descriptors, dependency connectivity and process state. Training must use observable real work without harming the Mac or real systems.

## Proposed solution
Run a real read-only retail service on containerized Linux and PostgreSQL. Offer authenticated actual process/cgroup/procfs telemetry and a UI. Provide bounded CLI loads and controlled service stop/start. Keep role-specific health: process alive, DB-dependent readiness. Use non-root, capability drop, no host mounts, CPU/memory/PID limits. Clearly label kernel-wide vs cgroup-specific measurements.

## Candidate acceptance
Real catalog 12 deterministic rows, token enforced; Linux PID/RSS/FD/net/filesystem readings; CPU ticks increase during bounded load; memory child touches 64 MiB; file 16 MiB and cleanup; dependency stop returns readiness and catalog 503 but liveness 200; restart restores data; SIGTERM produces graceful shutdown; CI tests and cleanup documented. Native checks are evidence, Compose/macOS learner deployment separately verified.

## Alternatives
- Local macOS-only diagnostics: useful but lacks Linux procfs/cgroups.
- Full Linux VM: better host/systemd/network exercises, higher setup and cost. Optional follow-on.
- Privileged container with host mounts: gives invasive diagnostics but unacceptable for portable lab. Rejected.
- Simulated metrics: stable slides but poor hands-on proof. Rejected.

## Rollout and risk
Use isolated local development then GitHub CI; inspect output under Docker Desktop on Apple Silicon/Intel. Review images, lockfiles and lab tokens. No external users or actual personal data. For future production, split diagnostics image, use identity/mTLS and operational tooling with access controls, centralized metrics, rolling deploy, test under realistic store hardware and Linux distro.
