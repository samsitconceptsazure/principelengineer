# Five hands-on labs — Project 07
Start at the repository root with make up, make validate and the browser at http://localhost:3006. Use two terminals for observation and workload. The Docker Desktop host is macOS, while the service container runs Linux. All fault tests are local; never run on production hosts.

## Lab 31 — Linux fundamentals, processes, permissions and service logs
**Goal:** identify application process, UID, namespaces, filesystem, open files, logs and health. **Duration:** 60 min.

### Baseline
~~~bash
docker compose ps
docker compose exec api bash
id
uname -a
cat /etc/os-release
ps -eo pid,ppid,user,stat,pcpu,rss,args
cat /proc/self/cgroup
ls -l /usr/local/bin/retail
exit
~~~
Expected: Linux kernel, Debian userspace, UID 10001, a Go retail serve process and init process. PID varies. /proc/self/cgroup identifies the current shell; cgroup paths can differ by runtime. The app is not root. Run make diagnostics for a collected snapshot.

### Permissions and descriptors, isolated scratch
~~~bash
docker compose exec api bash
d=$(mktemp -d /tmp/p07-permissions.XXXXXX)
printf 'synthetic retail diagnostic\n' > "$d/notes.txt"
ls -l "$d/notes.txt"
chmod 000 "$d/notes.txt"
cat "$d/notes.txt" || echo 'Expected permission denied'
chmod 600 "$d/notes.txt"
cat "$d/notes.txt"
stat "$d/notes.txt"
rm "$d/notes.txt"
rmdir "$d"
ulimit -n
ps -C retail -o pid,ppid,cmd
exit
docker compose logs --tail=30 api
~~~
Expected: cannot read mode 000 as non-root; 600 restores access. app logs are JSON on stdout; container runtime collects logs. Use process PID from UI for /proc/<PID>/status, /proc/<PID>/fd (same container/UID). FD readings may differ by one between read and observer; don't hardcode count.

### Verification
curl -fsS http://localhost:8087/healthz returns UP. curl -fsS http://localhost:8087/readyz returns UP + reachable DB. Capture UID, process list, Permission denied/restored, health and logs. **Challenge:** explain Linux PID, mount, network and user namespaces vs cgroups; why container host and macOS PIDs differ.

## Lab 32 — CPU, scheduling, load average and signals
**Goal:** observe actual CPU consumption and control isolated process lifecycle. **Duration:** 60–75 min.
1. Browser: connect API token, note CPU usage (cumulative cgroup seconds if available), Go process PID, load average. Terminal A:
   ~~~bash
   docker compose stats --no-stream api
   docker compose exec api uptime
   docker compose exec api top -b -n 1
   docker compose exec api retail load cpu 20
   ~~~
2. While the last command runs, Terminal B:
   ~~~bash
   docker compose stats --no-stream api
   docker compose exec api ps -eo pid,ppid,stat,pcpu,rss,args
   docker compose exec api sh -c 'cat /sys/fs/cgroup/cpu.max; cat /sys/fs/cgroup/cpu.stat'
   ~~~
   Expected: CPU workload child consumes CPU, often near one core; cumulative usage increases; may see throttling if cgroup v2 and usage hits quota. Load average is not CPU percent and can reflect VM-wide processes including uninterruptible wait. If cgroup v2 files absent, UI shows unavailable and Docker stats remains useful.
3. Demonstrate signals only on your own child in API container:
   ~~~bash
   docker compose exec api bash
   sleep 120 & child=$!
   ps -o pid,stat,comm -p "$child"
   kill -STOP "$child"
   ps -o pid,stat,comm -p "$child"
   kill -CONT "$child"
   ps -o pid,stat,comm -p "$child"
   kill -TERM "$child"
   wait "$child" || true
   exit
   ~~~
   Expected T after STOP, S or R after CONT, child gone after TERM. Do not send signals to arbitrary service/host PIDs. In Lab 35 test actual service graceful shutdown via compose stop.
4. Optional strace an owned child: docker compose exec api strace -c /usr/bin/true. Depending on Docker seccomp/runtime this may be denied; record that and use procfs/ps instead; do not add capabilities.
**Challenge:** difference between CPU saturation, CFS quota throttling, load average and runnable vs blocked task. Compare browser and docker stats before/during/after; record values, not production conclusions.

## Lab 33 — Memory, cgroups, descriptors, filesystem and I/O
**Goal:** differentiate Go heap, process RSS, total cgroup memory, tmp filesystem and storage. **Duration:** 75–90 min.
1. Baseline:
   ~~~bash
   docker compose exec api free -m
   docker compose exec api df -h /tmp
   docker compose exec api df -i /tmp
   docker compose exec api sh -c 'cat /proc/self/status | grep -E "VmRSS|VmSize|Threads"; cat /sys/fs/cgroup/memory.current 2>/dev/null || true'
   docker compose stats --no-stream api
   ~~~
2. Terminal A: docker compose exec api retail load memory 20. Terminal B during run:
   ~~~bash
   docker compose exec api ps -eo pid,pcpu,rss,vsz,args
   docker compose stats --no-stream api
   docker compose exec api sh -c 'cat /sys/fs/cgroup/memory.current 2>/dev/null || true'
   ~~~
   Expected: workload touches 64 MiB, RSS includes runtime overhead; Go API heap need not increase because workload is a separate process. After child exits memory usage falls (page-cache/accounting may differ). Do not induce OOM.
3. Terminal A: docker compose exec api retail load disk 20. Terminal B:
   ~~~bash
   docker compose exec api sh -c 'find /tmp -maxdepth 2 -path "/tmp/samsit-p07-load-*/bounded.bin" -printf "%p %s bytes\n"'
   docker compose exec api df -h /tmp
   docker compose exec api df -i /tmp
   docker compose exec api iostat -dx 1 3
   ~~~
   Expected file exactly 16777216 bytes while load holds, fsync performed, file and its own unique directory removed on exit. iostat may show VM-wide counters or be limited. df change can be hard to see on large filesystem. After workload rerun find (no output if no old artifacts). The API runs as non-root with resource limits.
4. Run make load: duration >30 rejected, CPU/memory/disk sequential. 
**Challenge:** analyze difference between free vs available memory, RSS vs virtual size, disk capacity vs inodes, page cache vs leak, process fd limit vs cgroup PID limit. Propose monitoring and no-destructive-test approach.

## Lab 34 — networking and service dependency diagnosis
**Goal:** trace browser -> reverse proxy -> API -> database using Linux networking evidence. **Duration:** 60–75 min.

~~~bash
docker compose exec api ip addr
docker compose exec api ip route
docker compose exec api ss -lntp
docker compose exec api getent hosts db
docker compose exec api nc -vz -w 3 db 5432
docker compose exec api nc -vz -w 2 db 15432 || echo 'Expected wrong-port failure'
docker compose exec api curl -fsS http://127.0.0.1:8087/readyz
docker compose exec db psql -U retail -d retail_lab -c 'SELECT count(*) FROM products;'
~~~
Expected: service name db resolves internal IP; internal TCP 5432 reachable; wrong port fails; readiness 200; SQL count 12. ip/ss detail depends on namespace permissions; if denied, rely on getent, nc and application tests instead. Docker service DNS and correct container port matter, not host mapped 54335.

From macOS root:
~~~bash
set -a; source .env; set +a
curl -s -o /dev/null -w 'HTTP %{http_code}\n' http://localhost:3006/api/v1/catalog
curl -fsS -H "Authorization: Bearer $API_TOKEN" http://localhost:3006/api/v1/catalog | python3 -m json.tool
curl -fsS -H "Authorization: Bearer $API_TOKEN" http://localhost:8087/api/v1/system | python3 -m json.tool
~~~
Expected auth-less 401; authenticated 12 products; telemetry with PID, goroutines, network RX/TX, DB pool and Linux metrics. Explain TCP connection vs successful SQL and auth. Do not expose host ports beyond loopback or manipulate host firewalls. 
**Challenge:** design investigation when DNS resolves but connection refused, vs connection times out, vs 401, vs 503. Produce browser/API/DB evidence.

## Lab 35 — actual outage, graceful restart, incident RCA and CI
**Goal:** distinguish liveness/readiness, recover real dependencies and document incident. **Duration:** 75–90 min.
1. Baseline: make validate. Browser catalog 12 rows, process UP, DB READY. Capture status.
2. Actual PostgreSQL outage:
   ~~~bash
   docker compose stop db
   curl -i http://localhost:8087/healthz
   curl -i http://localhost:8087/readyz
   curl -i -H "Authorization: Bearer $API_TOKEN" http://localhost:8087/api/v1/catalog
   docker compose logs --tail=25 api db
   ~~~
   Expected process UP 200, readiness 503, catalog 503; UI refresh shows database NOT READY and catalog unavailable rather than fabricated stock. System endpoint still reports process telemetry. Docker generally marks API unhealthy based on readiness. 
3. Restore: docker compose start db; wait for readyz (make validate polls). Verify SQL data and 12 rows. 
4. Actual API stop and start:
   ~~~bash
   docker compose stop api
   docker compose logs --tail=20 api
   docker compose start api
   make validate
   ~~~
   Expected graceful_shutdown log; Nginx may return 502 while stopped; process restarts with reset PID/uptime/heap (PID may be reused). If proxy remains 502 after recreation, docker compose restart web. 
5. Run make outage to automate actual stop/start checks with restoration trap; make integration; make test; inspect .github/workflows/ci.yml. Push own repo if desired and collect workflow result. 
6. Write incident summary: symptom, impact, detection, timeline from logs, root cause (deliberate PostgreSQL stop), mitigation, verification, prevention. Do not claim measured production SLA.
7. Cleanup make down, optionally make purge to delete only project data.
**Challenge:** why restart-on-liveness should not trigger for DB unavailability; what changes for Kubernetes startup/liveness/readiness probes, disruption budget and service-level monitoring?

## Completion checklist
- [ ] Capture baseline environment and permission test.
- [ ] Show CPU and process signals with correct interpretation.
- [ ] Show memory RSS, file size and cleanup, cgroup/FD scope.
- [ ] Trace HTTP/DNS/TCP/SQL and auth failure.
- [ ] Show actual outage + recovered catalog; record graceful shutdown log.
- [ ] Run automation and complete RCA, RFC/ADR review.
