# Interview preparation — Distributed Application Networking
1. **L3 vs L4 vs L7?** L3 routes IP packets, L4 TCP/UDP transport/ports, L7 application protocol/status/path semantics. Go gateway routes HTTP and retries safe reads; Compose network is L2/L3 isolation.
2. **DNS service discovery?** Resolve dynamic service names to reachable IP within network membership; avoid baked container IP. Cache/TTL can temporarily hold old address. 
3. **Docker bridge and port publish?** Network namespace and virtual bridge, host port mapping forwards to container. Internal port and host published port differ; DB has no host port here.
4. **TCP handshake vs readiness?** TCP handshake proves transport listener; application auth/query may fail. Diagnose DNS then TCP then TLS then HTTP, then DB.
5. **Refused vs timeout?** Refused usually listener absent/RST, timeout can be packet loss, filtering, backlog or routing. Don't infer root cause from error alone.
6. **TLS server validation?** Verify chain to trusted CA, validity, DNS SAN and hostname; key proves possession during handshake. TLS encryption alone without verification insufficient.
7. **SNI vs SAN?** SNI selects virtual server cert based on requested hostname. SAN identifies valid names, checked against requested hostname; SNI doesn't replace validation.
8. **mTLS?** Both peers present certificates and verify identity. This lab uses server TLS plus internal bearer; production workloads should use workload identity/mTLS where appropriate.
9. **Certificate rotation?** Short-lived leaves, expiry alerts, trust overlap, staged renewal and revocation. Lab stop/replace CA is deliberately not zero downtime.
10. **L4 vs L7 load balancer?** L4 routes connections, L7 routes individual requests and understands status and protocol. Round robin counts requests, not even latency or load.
11. **Health readiness?** Liveness process functional; readiness serves intended traffic. Catalog DB-down means unready but alive; gateway ready if any replica ready.
12. **Retry budget?** Max two targets, 900ms capped attempt and 2100ms parent; retry only safe reads on specific transient failures. Avoid multiplying retries across layers.
13. **Connection pooling?** Reuse TCP/TLS to reduce handshake overhead, cap active/idle conns. DNS changes matter for new connections, pooled connections may outlive DNS TTL.
14. **Network segmentation?** Minimize allowed connectivity between zones; no host publication for internal services. Compose is coarse; production Kubernetes NetworkPolicy and security groups with auth.
15. **Network partition vs service stop?** Partition prevents communication despite running process; service stop removes listener. Probe stages and network inspect differentiate.
16. **Shared DB common fate?** Replicas don't protect shared dependency. DB HA, connection pools, backups and independent failure domains necessary.
17. **Observability of request path?** Correlation ID, per-hop status/duration, DNS and handshake metrics, distributed tracing. This lab provides snapshots/logs not production traces.
18. **What is head-of-line blocking?** Requests wait behind slow work in shared connections/queues; multiplexing/limits/deadlines help. Validate with measured load.
19. **Edge intermittent WAN?** Local service discovery, versioned cache with freshness, bounded retries, offline reconciliation and workload identity. Don't claim offline writes in read-only lab.
20. **Kubernetes design?** Services/CoreDNS, ingress/Gateway API, readiness probes, Pod NetworkPolicy, mTLS/service mesh where useful, topology and DB HA. Test traffic/latency and rollout.
## Scenarios
- One catalog stop: show requests failover to B; compare TCP/DNS and attempt logs; restore.
- Both catalog probes TLS OK but HTTP 503: isolate DB dependency, don't change firewall or certificates; restore and verify 15 rows.
- Incorrect hostname after service migration: inspect SAN/CA/SNI; issue correct cert and plan overlap, no insecure bypass.
- Unexpected public DB access: inspect published ports, network membership and security policy; remove exposure and audit identity.
- Intermittent 502 on recreate: check DNS cache and pooled connections, bounded retry and readiness; measure recovery.
- Store WAN flapping produces retry storm: per-call budget, jitter, breaker/bulkhead, rate limit and offline read policy.
## STAR practice
Situation: distributed retail read path needs reliable discovery and diagnosis. Task: isolate network and application failures while keeping available replicas serving. Action: built three-zone topology, verified TLS, bounded read failover, fixed-target diagnostics, request IDs and actual process outage tests. Result: cite actual measured native evidence, and run Docker network/partition checks on macOS before claiming container observations. Relate to your AWS/DevOps experience and cross-team architecture review.
