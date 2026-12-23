# Architecture decision records
| ID | Decision | Why / trade-off |
|---|---|---|
| ADR-009-01 | Three Compose networks | Explicit zones, gateway/catalog dual memberships; not enterprise policy enforcement |
| ADR-009-02 | Publish only web loopback HTTP and HTTPS | Easy local browser plus verified TLS exercise, no external exposure; HTTP lab only |
| ADR-009-03 | DNS service names | Replacement IP dynamic; no fixed addresses |
| ADR-009-04 | Go L7 round robin | Visible attempt/HTTP semantics; not production load balancer |
| ADR-009-05 | Max two safe-read attempts | Bounded failure and no write retries; absent health-aware breaker |
| ADR-009-06 | TLS server auth and private CA | Verify hostname; keys generated, no global trust; production mTLS/rotation needed |
| ADR-009-07 | Fixed-target phase diagnostics | Real measurements, avoids arbitrary host probes/SSRF; phase timing not additive |
| ADR-009-08 | Gateway liveness separate from readiness | DB or replica outage doesn't equate to process failure |
| ADR-009-09 | Shared PostgreSQL for synthetic read-only catalog | Consistent rows and compact demo; common-mode failure intentional |
| ADR-009-10 | Non-root immutable runtime + debug toolbox | No shell/socket in Go scratch; scoped debug images separate |
