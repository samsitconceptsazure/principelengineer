# RFC-009 — Portable distributed networking baseline
**Status:** proposed local reference implementation. **Reviewers:** platform, security, SRE, product, application teams.

## Problem and goals
Edge store applications must diagnose failures across DNS, TCP, TLS, HTTP and storage. A single endpoint without visibility produces restart storms and ambiguous outages. Need deterministic local exercises showing real network and application behavior, service discovery, isolation, failover and recovery.

## Proposed design
Three Compose networks, web ingress, gateway, two TLS catalog replicas and one DB. Explicit service DNS rather than fixed addresses. CA-verified TLS hostname identity plus independently scoped bearer. Fixed-target diagnostic probes expose phase and actual status; no arbitrary URL. Round robin and bounded retry of safe reads, no blind write replay. Separate readiness/liveness and structured request IDs. Simple read-only retail catalog.

## Acceptance
15 real identical products per replica; six calls alternate 3/3. Correct chain/name succeeds, wrong SAN/untrusted CA fails. Only ingress published, internal data/services networks, inspect proof. Real network disconnect / stopped replica: remaining replica serves; both stopped: 503; DB stopped: TCP/TLS succeed and HTTP 503; restore both. Unit/race and actual native TLS/DB test evidence, Compose CI learner verification. Cert keys generated locally, never checked in. 
## Alternatives
- Single network and host ports: easier debug, weak boundaries. Rejected.
- L4-only load balancing: transport efficient, cannot interpret HTTP readiness/response. Choose L7 learning gateway.
- Full service mesh/Kubernetes: more enterprise features and complexity, later project.
- mTLS: production desirable; lab server auth + separate token easier to expose TLS validation. 
- Global CA install or skip TLS checks: rejected. Use local explicit CA and loopback UI.
## Rollout and gaps
Review with security, validate Compose topology on macOS/CI, then map to K8s Services, ingress, DNS and NetworkPolicy, workload identity and cert lifecycle. Shared DB one failure domain, no real WAN/offline store, no HA claim. Production metrics, automatic health-aware routing, retries budget across layers, rate limiting, mTLS, key management, independent DB resilience.
