# Architecture decision records
Accepted for local POC, production subject to review.

## ADR-005-01 | Orchestrated saga instead of 2PC
Decision: durable saga worker owns forward/compensation. Alternatives single DB, 2PC, choreography. Intermediate states and remediation, no remote distributed locks. Optional prepared transaction demo is not used by saga.
## ADR-005-02 | Independent domain databases
Decision: three logical DBs on one PostgreSQL instance; separate runtime roles, no cross-DB SQL. Alternative separate instances/shared tables. Shared failure domain/owner locally, production scoped roles, migration ownership, HA.
## ADR-005-03 | Immutable key and idempotency
Decision: stable order key and normalized input, unique reservations/payments and per-operation ledger, idempotent state transitions. Alternatives broker dedup, Go mutex, blind retry. Retain identity horizon; conflicts investigate.
## ADR-005-04 | Lease and fenced checkpoints
Decision: SKIP LOCKED, 8s lease, 3s RPC, update only state/token/expiry match. Alternative locks across HTTP, workflow engine. Stale worker may still call participant; idempotency required. Production lease renewal, clock/lag and alert.
## ADR-005-05 | Compensate only known failure
Decision: known decline release; fulfillment fault after charge refund then release. Unexpected/timeout retry same step, no guessed failure. Pending may remain until repaired; production audited reconciliation, cancellation/TTL policies.
## ADR-005-06 | Local-only security and synthetic ledger
Decision: separate demo tokens, loopback, plaintext HTTP, synthetic charge/refund. Alternatives mTLS/workload identity, provider sandbox. Not production settlement/security; scoped roles, encryption, tenant keys, compliance review needed.
