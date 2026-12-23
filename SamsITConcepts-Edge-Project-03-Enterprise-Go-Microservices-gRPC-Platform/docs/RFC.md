# RFC-003 | Retail domain services and gRPC
Status: accepted for proof of concept (not approved for production)
Owners: SamsITConcepts learner / principal engineer review
Date: 2026-12-23

## Problem and scope
Multiple retail applications need reusable product reads, stock reads/reservations and order submission. Each domain should evolve independently, preserve correctness under concurrency, tolerate temporary dependency failures and expose browser-friendly access. Portability to local edge environments matters. No payment settlement, multi-line basket, multi-store partitioning or offline synchronization in this increment.

## Requirements and acceptance
- Independent Go processes, typed versioned unary contracts. Browser gets REST v1, domain traffic gRPC.
- Domain-owned data, immutable order intent and quoted price, integer paise.
- Concurrent stock check/decrement atomic; unique stable intent keys; same-key replay no extra deduction, changed payload conflict.
- Explicit failure semantics: pending when outcome uncertain, terminal status on success/business rejection, bounded deadlines.
- Local demo authentication, health, correlation logs, documented limits and repeatable CI.
- Evidence: 8 parallel orders on 5 units (5/3/0), actual process outage and recovery; older generated client accesses newer service; 401 for wrong token; integration race detector.

## Alternatives
| Option | Advantages | Costs |
|---|---|---|
| Modular monolith | Small operational surface, one transaction | Service-boundary and gRPC learning lost; scaling coupled |
| REST everywhere | Familiar tooling, simple debugging | Less explicit generated wire contract and streaming evolution |
| Shared DB tables | Simple joins, low data duplication | Hidden coupling, indep. evolution difficult |
| Chosen: gRPC + REST adapter + logical domain DBs | Explicit contracts, owned data, independent execution | Distributed consistency, more deployment, network and versioning complexity |
| Event-driven outbox/saga | Reconciliation, buffering for intermittent connections | Broker, consumers, duplicate delivery, operational cost; future increment |

## Technical proposal
See architecture.md and ADR.md. Durable pending order, immutable quote, inventory local ACID transaction with unique reservation key, terminal update, client same-key retry. Reject invalid or unavailable inventory as domain outcome. Gateway maps status codes and preserves request ID. No transactions across RPCs. API and internal bearer tokens separate; transport local plaintext. DB health and JSON logging provide learning-level observability.

## NFRs and verification
Proposed local SLO (not measured): 99.5% gateway availability during a 30-minute run, p95 completed order under 500 ms at 20 RPS on documented laptop with warm DB; 0 negative-stock violations; 0 duplicate decrements for an identical key; retry convergence within 10 s after recovery with active client. Measure latency, 5xx ratio, lock wait, pending age, DB pool utilization and CPU; load test before committing SLO. Current evidence covers correctness and process failure only. See production-readiness.md.
## Review questions
What guarantees should cross-region edge nodes provide? How would a POS reconcile offline orders? Who owns cancellation, stock reservation expiry and retry horizon? How do we avoid two stores sharing a key namespace? How will we roll schemas and contracts without breaking older devices? Document stakeholder decisions before rollout.
## Rollout
Local POC -> staging with per-service credentials/mTLS, contract checks and reconciler -> load/chaos tests, security review -> canary -> staged rollout. Roll back application binaries only if DB schema backward compatible; never automatically reverse committed inventory. For data migration, use additive changes, backfill/reconcile and retire only after old clients drain.
