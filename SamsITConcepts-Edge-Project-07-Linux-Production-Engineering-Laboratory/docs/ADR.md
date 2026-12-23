# Architecture decision records
| ID | Decision | Alternative / trade-off |
|---|---|---|
| ADR-007-01 | Docker Linux on macOS | Full VM is richer for systemd but heavier; container teaches namespace/cgroup and user-space layers. |
| ADR-007-02 | Non-root, cap drop ALL, no privileged modes | Root diagnostics offer more access but increase blast radius. Some strace/ss/ip detail may be restricted. |
| ADR-007-03 | Fixed bounded CLI loads | Stress-ng/open arbitrary shell endpoint enables broader faults but could exhaust resources. Fixed 1 CPU/64 MiB/16 MiB, 1–30 seconds. |
| ADR-007-04 | Separate liveness/readiness | Single status hides dependency failure or restart storm. DB unavailable means unready but alive. |
| ADR-007-05 | Real procfs plus cgroup metrics | Simulated telemetry misleading; procfs may reflect VM scope and cgroup v2 can be absent. Return null/blank honestly. |
| ADR-007-06 | One PostgreSQL DB, read-only REST | Distributed writes unnecessary; single DB deliberately observable outage. No HA claim. |
| ADR-007-07 | Local bearer and loopback | Production needs identity/TLS/RBAC; demo defaults are public. |
| ADR-007-08 | Diagnostic tools only in lab image | Production minimal images reduce attack surface; use authorized ephemeral debug tooling. |
