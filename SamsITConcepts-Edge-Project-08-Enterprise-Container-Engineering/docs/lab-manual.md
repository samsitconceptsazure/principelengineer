# Labs 36–40 — Enterprise Container Engineering
Complete in order on macOS with Docker Desktop running. Start with make up and make validate. Root means repository root, not OS root. Use only the local disposable project and synthetic data. Separate terminal for logs. All examples reference default API_VERSION=1.0.0; use your .env if changed.

## Lab 36 — Image construction and layer inspection (60 min)
**Objectives:** distinguish image/tag/ID/container, build context, cache, multi-stage and platform. 
1. Inspect backend/Dockerfile (source, test, build, scratch runtime), frontend/Dockerfile (Node build, Nginx runtime), .dockerignore, compose.yaml. Go module and npm locks isolate dependency download cache from source-change rebuild; BuildKit cache mounts keep compiler/npm cache outside final runtime. Scratch includes only copied static binary. Test builder retains modules for offline integration.
2. Build/rebuild:
   ~~~bash
   docker compose config --quiet
   docker compose --progress plain build api web
   docker compose --progress plain build api web
   docker compose up -d --wait
   make images
   docker image ls samsit-edge-p08-api
   docker image inspect samsit-edge-p08-api:1.0.0 --format '{{.Id}} {{.Size}} {{.Os}}/{{.Architecture}} {{json .Config.Labels}}'
   docker history samsit-edge-p08-api:1.0.0
   ~~~
   Expected: image ID/size/platform, OCI labels (title/version/revision), later repeat can reuse cached steps. Do not invent image size or cache speed; record actual build output. Build for host architecture, Apple Silicon usually linux/arm64. 
3. Compare a deliberately heavier local builder image with runtime, without deploying builder:
   ~~~bash
   docker build --target build -t samsit-edge-p08-builder:lab ./backend
   docker image inspect samsit-edge-p08-builder:lab samsit-edge-p08-api:1.0.0 --format '{{.RepoTags}} size={{.Size}}'
   docker history samsit-edge-p08-builder:lab
   docker image rm samsit-edge-p08-builder:lab
   ~~~
   Expected builder includes toolchain, source and deps; runtime much smaller. Compare uncompressed image sizes (not registry transfer size). 
4. Browser: connect, record app version and architecture; compare image labels and actual embedded build metadata. Build-time args are metadata only, not passwords. 
**Evidence:** image inspect, history, base vs runtime size, build cache excerpts. **Challenge:** explain layered union filesystems, content-addressability, tag mutability vs digest, why secrets in ARG/ENV can leak, multi-arch manifests.

## Lab 37 — Harden and inspect runtime (60–75 min)
**Objectives:** verify minimal immutable process, non-root config, constraints, health, diagnostics without host access.
1. Verify actual running containers:
   ~~~bash
   make verify
   ID=$(docker compose ps -q api)
   docker inspect "$ID" --format 'user={{.Config.User}} readonly={{.HostConfig.ReadonlyRootfs}} caps={{json .HostConfig.CapDrop}} security={{json .HostConfig.SecurityOpt}} memory={{.HostConfig.Memory}} cpu={{.HostConfig.NanoCpus}} pids={{.HostConfig.PidsLimit}}'
   docker compose stats --no-stream
   docker compose exec api /retail check
   docker compose exec api /bin/sh -c true || echo 'Expected: scratch has no shell'
   ~~~
   Expected API user 10001:10001, cap_drop ALL, read-only true, 256MiB, 1 CPU, 100 pids; web user 101:101, capped and read-only with /tmp tmpfs. Actual inspect verifies isolation. /retail check only needs binary. Shell absence alone isn't security. 
2. Inspect web temp vs root (owned lab paths only):
   ~~~bash
   docker compose exec web sh -c 'id; echo ok >/tmp/p08-write-test; cat /tmp/p08-write-test; rm /tmp/p08-write-test'
   docker compose exec web sh -c 'touch /usr/share/nginx/html/p08-write-test' || echo 'Expected immutable or denied'
   ~~~
   Expected tmp writable, root not. If unexpected file created, investigate config and remove only named test file. Never use privileged or mount Docker socket to debug. API no shell, use logs/health, docker inspect/top/stats and debug profile.
3. **Optional artifact security inspection** (depends on local Docker Scout availability):
   ~~~bash
   docker scout sbom samsit-edge-p08-api:1.0.0
   docker scout cves samsit-edge-p08-api:1.0.0
   ~~~
   Availability may require sign-in/plugin/registry access. If not available, record as not run. Do not claim scratch means no vulnerabilities; compiled dependencies and host kernel matter. A production release would use image digests, SBOM, scans, signing and policy enforcement.
**Evidence:** inspect JSON and successful binary check + denied shell/write. **Challenge:** why user UID, cap_drop, no-new-privileges, root read-only and limits address different threats. Compare debug container vs production shell.

## Lab 38 — Container networking and persistent data (75–90 min)
**Objective:** demonstrate web-public loopback, private API, isolated database network, DNS, named data volume and versioned stock.
1. Verify network membership:
   ~~~bash
   docker compose ps
   make verify
   docker network inspect samsit-edge-p08_frontend
   docker network inspect samsit-edge-p08_data
   docker compose --profile debug run --rm --no-deps debug-front -fsS http://api:8080/healthz
   docker compose --profile debug run --rm --no-deps debug-data -h db -p 5432 -U retail -d retail_lab
   ~~~
   Expected web only on frontend; API on both; DB only on internal data. Only web has published 127.0.0.1:3007. Debug curl on front reaches API health, PG debug on data sees db accepting connections. Debug images need pulls. Verify actual DB DNS absent on front by inspecting network; optional curl to db:5432 should not resolve/reach, but HTTP to PostgreSQL does not prove SQL.
2. Read actual schema/rows:
   ~~~bash
   docker compose exec db psql -U retail -d retail_lab -c 'SELECT sku,stock,version FROM products ORDER BY sku;'
   docker volume inspect samsit-edge-p08_pgdata
   set -a; source .env; set +a
   curl -fsS -H "Authorization: Bearer $API_TOKEN" http://localhost:3007/api/v1/catalog | python3 -m json.tool
   ~~~
3. In UI edit QA-PERSIST stock from 100 (or current) to 120; note returned revision. In two browser tabs open same product revision, save one then another: second receives 409, refresh before retrying. API PATCH requires stock and expected_version. No blind retry on 409/503.
4. Actual persistence automation:
   ~~~bash
   make persistence
   docker compose exec db psql -U retail -d retail_lab -c "SELECT sku,stock,version FROM products WHERE sku='QA-PERSIST';"
   ~~~
   Script changes current stock, recreates API then db individually, verifies stock+revision unchanged after each recreate, then restores original stock (revision increases). Initial database SQL only executes on new volume. To prove across full stop, note row, make down; make up; query same row. No purge until intentionally reset.
**Evidence:** network inspect, volume inspect, 409 conflict, SQL row before/after recreation. **Challenge:** named volume versus bind mount vs tmpfs, container writable layer, DB migration compatibility and backups.

## Lab 39 — Container lifecycle and break/fix (60–75 min)
1. Baseline make validate. Compare health and readiness:
   ~~~bash
   curl -i http://localhost:3007/healthz
   curl -i http://localhost:3007/readyz
   docker compose ps
   docker compose logs --tail=30 api web db
   ~~~
2. Actual DB outage (only disposable stack):
   ~~~bash
   docker compose stop db
   curl -i http://localhost:3007/healthz
   curl -i http://localhost:3007/readyz
   curl -i -H "Authorization: Bearer $API_TOKEN" http://localhost:3007/api/v1/catalog
   docker compose ps
   ~~~
   Expected API liveness 200, readiness and catalog 503. Docker health can become unhealthy after retries (does not automatically restart unhealthy process just because healthcheck fails). UI shows DB not ready. 
3. Restore DB: docker compose start db; make validate. Verify catalog and data. 
4. docker compose stop api; curl -i http://localhost:3007/healthz (typically 502); docker compose logs --tail=30 api (graceful_shutdown). docker compose start api; make validate. Nginx resolves service dynamically through Docker embedded DNS. Brief errors while process starts are expected. 
5. make outage runs repeatable checks and trap restoration; make verify. Record request IDs, timestamps, status, container state. Diagnose invalid token (401), unknown SKU (404), stale stock revision (409) and dependent outage separately. 
**Evidence:** before/after HTTP, actual process stop/start, log, health. **Challenge:** PID 1, signal delivery, graceful timeout, auto-restart policy vs healthchecks, startup order vs readiness. Propose separate liveness/readiness when migrating to Kubernetes.

## Lab 40 — Image release, rollback, artifact and CI (75–90 min)
1. Ensure baseline version 1.0.0 and all healthy. Update QA-PERSIST stock, record stock and row revision. 
2. Run make rollback: builds same source tagged 1.1.0 with embedded version, recreates API only, verifies metadata 1.1.0 and exact unchanged row; restores 1.0.0, verifies unchanged stock+version. It tests deployment mechanics, not a new feature. Browser auto-refresh may briefly show unavailable because one replica. 
3. Manual equivalent:
   ~~~bash
   API_VERSION=1.1.0 BUILD_REVISION=release-lab docker compose build api
   API_VERSION=1.1.0 docker compose up -d --no-deps --wait api
   curl -fsS -H "Authorization: Bearer $API_TOKEN" http://localhost:3007/api/v1/build
   API_VERSION=1.0.0 docker compose up -d --no-deps --wait api
   make validate
   ~~~
4. Optional local OCI/image transfer:
   ~~~bash
   mkdir -p artifacts
   docker image save -o artifacts/p08-api-1.0.0.tar samsit-edge-p08-api:1.0.0
   shasum -a 256 artifacts/p08-api-1.0.0.tar
   docker image load -i artifacts/p08-api-1.0.0.tar
   ~~~
   This Docker image archive is a local transferable artifact (not itself a registry manifest digest); do not commit. For actual multi-arch OCI export optionally run docker buildx build --platform linux/amd64,linux/arm64 --output type=oci,dest=artifacts/p08-multiarch.tar ./backend (requires buildx builder/platform support; can take considerable space/time, not necessary for core lab). Production publish requires own authenticated registry and immutable digest, provenance, SBOM, signing and promotion.
5. Run make test, integration, verify. GitHub Actions file includes all automation, cleanup on failure; push into own repo. CI is not confirmed until your workflow executes. Write a release checklist: build/test → image provenance/scan → promote digest → readiness/smoke → monitor → rollback. 
6. Cleanup make down; optionally make purge; optionally remove specific images/tar files. Re-run make up to verify data retained after down (purge deliberately resets seed).
**Evidence:** versions+row revision across actual tag rollout, image IDs, archive hash if done, CI result. **Challenge:** schema expand/contract, digest promotion, rollout/rollback when compatibility breaks, multi-arch or edge distribution with offline/cache.

## Completion checklist
- [ ] Evidence of Docker layers/cache and builder vs runtime.
- [ ] Non-root/readonly/resource/health evidence.
- [ ] Separate network and persistent DB evidence.
- [ ] Outage and graceful recovery evidence.
- [ ] Release + rollback + CI results and written RCA/ADR.
