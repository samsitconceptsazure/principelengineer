# Architecture decision records
| ID | Decision | Alternatives and trade-off | Status |
|---|---|---|---|
| ADR-006-01 | One independent client policy per dependency | Global circuit simpler but couples unrelated failures. Independent state enables isolation; costs per-replica memory. | Accepted for prototype |
| ADR-006-02 | Retry safe reads only under shared logical budget | Infinite retry causes amplification; no retry loses transient recovery. 3 attempts with jitter, single half-open probe. | Accepted |
| ADR-006-03 | 4-slot nonblocking semaphore per domain | Unbounded queue hides overload and increases tail; shared pool allows noisy-neighbor. Reject immediately and report. | Accepted |
| ADR-006-04 | Optional cache only for browse, TTL and explicit age/source | Always fail loses useful browse; unbounded stale misleads. Quote refuses fallback, no reservation claim. | Accepted |
| ADR-006-05 | Three logical DBs on one local instance | Three physical instances improve isolation but increase local setup cost. No claim of separate infrastructure domains. | Accepted for local lab |
| ADR-006-06 | HTTP JSON and standard-library resilience layer | gRPC/mesh/library could help production. Small auditable Go code reveals algorithms; must benchmark and review before production. | Accepted |
| ADR-006-07 | Auth-gated local fault controls, no production exposure | External chaos tools more realistic but heavier. Keep control authorization distinct and disable in deployment beyond lab. | Accepted |
| ADR-006-08 | Process-local cache/circuit/metrics | Distributed cache/state improves continuity but adds dependency and consistency risk. Restart loses state; cross-replica metrics aggregation needed. | Accepted for prototype |
