# Production-readiness assessment
This is a single-machine prototype. No measured production SLA, security certification, p99, capacity or multi-store availability claim.

## Candidate NFRs (proposals, not measured)
- Browse availability 99.9% over 30 days; track degraded responses separately from fully live success. Live quote availability separate and correctness blocks unsafe fallback.
- Candidate live p95 300ms and degraded p95 1.8s, validate under representative store WAN, CPU/memory and dependency latency.
- Capacity: benchmark normal/burst and sustained offline transitions; count rejected calls, connection use, cache memory and retry amplification.
- Observe rate, errors, duration, saturation, open transitions, cache age and live quote refusal. Define SLO-based alerts and runbooks, not simply UP.
- Independent failover, backup/restore including RPO/RTO evidence, schema versioning/backward compatibility, rolling upgrade and mixed versions.
- Kubernetes later: deployment replicas, resources, PDB, anti-affinity, network policy, readiness semantics, secrets, telemetry collectors. Per-replica caches and breaker behavior require design.
- Secure external access via identity/TLS, least privilege database accounts, disable lab control and add rate limits. Build image scanning, SBOM, signature verification.
- Test brownout, partial responses, network partitions, DNS failures, DB failover, CPU and GC pressure, rolling upgrades and cache corruption. No destructive chaos outside isolated environments.
