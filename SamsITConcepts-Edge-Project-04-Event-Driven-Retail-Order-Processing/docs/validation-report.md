# Validation report
Executed in Linux amd64 with Go 1.24.11, real PostgreSQL 16.16, NATS Server 2.10.26 with JetStream file storage, separate native Go API/publisher/worker processes, actual HTTP and broker traffic. No fake deployment. Raw evidence under evidence/.

| Component | Result |
|---|---|
| Go module compile and eventctl | PASS |
| Go unit + race integration on fresh PostgreSQL database | PASS |
| Real Go API, publisher, worker and NATS end-to-end smoke | PASS: 12 products, 202->completed, token validation, stable key, conflict, total and business rejections |
| Eight actual simultaneous HTTP orders on five units | PASS: 5 completed, 3 rejected, 0 stock |
| Concurrent handling of same event in DB | PASS: one effect, one duplicate |
| Real forced duplicate NATS transport message | PASS: payload event_id same, distinct broker message ID, no additional stock decrement |
| Transient injected failure | PASS: NAK twice, then completion |
| Permanent injected failure | PASS: 3 deliveries, durable DLQ, no stock decrement |
| Invalid version event | PASS: native broker message quarantined |
| DB corrupted payload / same invalid payload | PASS: valid intent processable, quarantine dedup |
| Broker process stop/start, same JetStream storage | PASS: 202 while down, queued/pending outbox, recovered automatically |
| Worker process stop/start | PASS: published event remained queued, durable backlog completed |
| Corrected replay after fault cleared | PASS: generation 2 completed, exactly one stock decrement |
| Final native consumer state | PASS: pending 0, ack pending 0 |
| Frontend Vite dev proxy against actual Go API | PASS: actual HTML and authenticated catalog request |
| React tests | PASS: 6 |
| TypeScript and production build | PASS |
| Docker Compose / Nginx runtime, including Compose-specific shell wrappers | NOT EXECUTED; Docker engine unavailable here. Actual underlying code and native services validated. |
| Interactive GUI on macOS | NOT EXECUTED. Manual browser validation required. |
| CI hosted execution | NOT EXECUTED; workflow included. |
| HA, benchmark, security production hardening, Kubernetes/cloud | Not executed / out of scope. |

Faults were deliberately configured in the worker for demonstration, not real production root causes. Native NATS and database were real. Duplicate transport used same event payload and different Nats-Msg-Id; application inbox dedup, not only broker dedup, was tested. Integration wrapper test rollback on broker error is a deliberate local injection; actual broker outage also executed. No promised measured SLO or RPO. Test exact steps on macOS using scripts/validate.sh, integration.sh, duplicate.sh, outage.sh and the lab manual.

Static checks: Go vet, Go unit checks, Compose/CI/OpenAPI YAML parse, event JSON schema parse, all ten SVG XML checks, bash syntax and Python AST parse. SVGs rendered via Graphviz (sequence rendered directly); Mermaid sources included, not separately compiled by Mermaid CLI.
