# Principal Software Engineer – Edge Platform interview prep
Use the project as a genuine portfolio discussion, not as proof of work on a commercial platform. Emphasize AWS/DevOps and payments experience while demonstrating hands-on Go, data and distributed systems.

## 10 technical questions
1. **Why gRPC?** Generated clients, explicit compatible protobuf contracts and HTTP/2; trade-offs browser support, debugging and operational coupling. REST adapter handles browser JSON.
2. **Why three services?** Different business ownership and release/scaling needs. Compare modular monolith; service split is not inherently superior and increases failure modes.
3. **How does Go prevent overselling?** Go synchronization alone cannot protect multiple replicas. SQL transaction with SELECT FOR UPDATE plus stock constraint and conditional decrement serializes stock changes across processes.
4. **How do you guarantee idempotency?** Key and immutable normalized payload persist; unique reservation and order keys; replay terminal result and reject key conflicts. Never claim exactly-once networking.
5. **What if inventory commits but response is lost?** Order remains pending, retry same key, inventory returns prior reservation, conditional order finalization. Real test injects this after remote commit.
6. **How do you set deadlines?** Propagate context; gateway budget 5s, dependent calls 2s, upstream earlier deadline wins. Use bounded pools, no unlimited retries.
7. **How do you evolve protobuf?** Preserve numbers/types/semantics, reserve retired tags, add fields, test old binaries against new live service. Breaking semantic changes need v2/rollout.
8. **How do you secure service calls?** Local shared token demonstrates interceptor; production use mTLS/workload identity + authorization, scoped DB users, TLS and token rotation.
9. **What is observability here?** Structured logs and request IDs; production add OpenTelemetry spans, latency histograms, errors, saturation, pending age and dashboards.
10. **How would you deploy to GKE/EKS?** Independent Deployments and ClusterIP Services, health probes, secret/workload identity, HPA with metrics, network policies, managed PG, rollout gates and GitOps. Do not claim this repo deploys Kubernetes.

## Five scenario-based questions
1. **Eight POS terminals buy the last five units.** Establish invariant, row-lock and unique key solution, demonstrate 5 complete/3 reject. Discuss hot-row contention and scoped inventory by store.
2. **Inventory outage mid-order during peak hours.** Bound deadline, persist pending, return transient error, GET status, same-key retry. Use actual stop/restart evidence, follow-up reconciler and alerts.
3. **Legacy tills cannot upgrade for six months.** Keep service path and tags, test old clients, rollout additive schema/server before clients, measure usage, publish deprecation plan.
4. **Store goes offline for hours.** POC fails requests rather than fabricate available stock. Design per-store inventory authority, local durable queue, identity-scoped keys and sync/conflict policy, define consistency and CAP trade-offs.
5. **Global teams disagree over gRPC vs REST.** Gather requirements, write RFC, prototype both under realistic workload, compare compatibility, operational cost and team skill, record ADR, rollout plan and ownership. Mentor using pair reviews and service demos.

## Three-minute demonstration
Show UI, three gRPC endpoints and SQL tables; submit/replay order; show contract old/new test and concurrent results. Stop inventory, show pending and retry after restart. Explain limitations (single local PG instance, no TLS/reconciler/Kubernetes), proposed production changes and measured vs target metrics.
## Self-assessment
Score each 0–3: 0 unfamiliar, 1 explain, 2 complete labs without guidance, 3 debug and defend trade-offs. Topics: Go contexts/concurrency, protobuf, gRPC codes, middleware, service boundaries, PostgreSQL locks, idempotency, partial failures, versioning, docker networking, CI, security, observability, RFC/ADR. Pick your lowest three and implement a follow-up exercise. Aim to explain correctness without relying on generated answers.
