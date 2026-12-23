# Test scenarios and evidence checklist

| Lab | Test | Procedure | Expected result |
|---|---|---|---|
| 01 | Module compile and liveness | go build; go test; run service with unreachable DB | Build succeeds, liveness 200, readiness 503 |
| 02 | Full product CRUD | UI + curl, create unique SKU, read, update, delete | 201/200/200/204/404 |
| 02 | Search and pagination | limit=3, category=Grocery, q=rice | At most 3 items, matching category and search |
| 02 | Lost update | Two tabs or old version curl | One success, stale change 409 |
| 03 | SQL integrity | Insert negative price in transaction | CHECK constraint rejects it |
| 03 | Real integration | make integration | Duplicate rejected; one of concurrent updates succeeds |
| 03 | Persistence | Save test row, restart DB, get row | Row retained |
| 04 | Input guards | Invalid JSON, negative stock, duplicate SKU, bad media | 400/409/415 |
| 04 | Request correlation | Compare response X-Request-ID with API logs | Same request id |
| 04 | Failure injection | stop DB; health/ready/list; start DB | 200/503/503; then readiness/list 200 |
| 05 | Go unit/race | make unit | All configured tests pass; real DB test skips absent URL |
| 05 | Frontend | npm test and npm run build | Tests pass and dist produced |
| 05 | Full-stack proxy | ./scripts/deploy.sh and ./scripts/validate.sh | Containers ready, all smoke scenarios pass |
| 05 | Runtime non-root | docker compose exec api id | Nonzero UID |
| 05 | Cleanup | cleanup.sh then docker compose ps -a | No service containers; volume retained unless purged |

## Capture actual evidence

Create an artifacts/ folder (ignored by Git) and save:
1. Terminal preflight output and architecture/OS.
2. Build and Go unit tests.
3. HTTP create, update conflict and delete responses (select only synthetic data).
4. Database schema and SELECT output with price conversion.
5. Browser list, create form, edit result and delete confirmation.
6. Database outage: liveness vs readiness and corresponding JSON log.
7. Docker Compose ps, images and API UID.
8. Real integration and smoke tests; frontend build.
9. Optional benchmark results and actual test environment.
10. Cleanup status and, if desired, proof data volume is retained.

Console verification: Docker Desktop → Containers → sams-edge-catalog group → db/api health and logs; Images → built images; Volumes → sams-edge-catalog_catalog_data. Browser Developer Tools → Network → requests to /api/v1/products; inspect response status, Location, X-Request-ID. Exact labels may differ by version. No fabricated console screenshots.
