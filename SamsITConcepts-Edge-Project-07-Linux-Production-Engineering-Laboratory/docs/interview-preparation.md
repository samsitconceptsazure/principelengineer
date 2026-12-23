# Principal Engineer interview preparation — Linux & Production Engineering

## Core questions and model answers
1. **What is process versus thread?** A process has address space/resources; threads share process memory while maintaining scheduling context. Go multiplexes goroutines on OS threads. Observe ps and process status without equating goroutine count to thread count.
2. **Explain PID, mount, network, user namespaces and cgroups.** Namespaces isolate visibility; cgroups account for and constrain resources. Docker on macOS uses a Linux VM; container PID and Linux load do not correspond directly to macOS.
3. **Load average versus CPU percent?** Linux load averages count runnable and uninterruptible tasks over 1/5/15 minutes; CPU percentage is CPU time over elapsed interval. High load with modest CPU can indicate I/O waits. Check states, quota, iostat and context.
4. **CPU throttling?** Cgroup quota/period permits bounded CPU runtime per period; exhaustion delays tasks even when host appears idle. Inspect cpu.stat nr_throttled/throttled_usec and compare usage. Tune only with evidence.
5. **What is RSS?** Resident physical pages mapped to process; includes runtime and stacks/mapped pages; not Go heap or virtual size. Shared pages, cache and other processes complicate sums. cgroup memory.current measures accounted group memory, not one process.
6. **Free vs available memory?** Free is unused; available estimates memory reclaimable without swapping. Linux uses page cache. Cgroup-specific limits are separate. Avoid dropping caches or provoking OOM just to make metrics change.
7. **OOM behavior?** Kernel OOM can kill processes under memory pressure; container limits can trigger cgroup OOM. Investigate actual events, RSS/heap and workload; prevent by bounded memory and sizing. This lab deliberately avoids OOM.
8. **File descriptors and limits?** Sockets/files/pipes are FDs. Per-process soft/hard limits affect open operations. Examine /proc/PID/fd, limits, lsof. A rising FD count can signal leak; observe time series and reproduce, not one point.
9. **Disk full vs inode exhaustion?** One lacks capacity, other metadata entries. df -h and df -i diagnose; du and open deleted files may account for differences. Never delete unknown logs/files to fix.
10. **SIGTERM vs SIGKILL vs SIGSTOP?** TERM requests normal termination, can be caught; KILL bypasses cleanup; STOP suspends and CONT resumes. Only signal owned/identified lab processes. Go signal.NotifyContext and HTTP Shutdown drain bounded in-flight work.
11. **TCP refused vs timeout?** Refused often immediate RST/no listener; timeout may indicate packet drops, routing, congestion. DNS resolution success doesn't guarantee transport or SQL auth. Use getent, nc, ss, HTTP and SQL evidence.
12. **Why liveness != readiness?** Liveness is process ability; readiness is capability to handle intended traffic. Dependency failures may merit removing from traffic but not restarting healthy process; avoid a cascading restart storm. Kubernetes has distinct probe semantics.
13. **What is connection pooling?** Pool reuses bounded DB connections; reduces overhead but saturation can block requests. Context deadlines, max connections and metrics prevent unlimited work. Monitor waits and timeouts; size against DB across replicas.
14. **What if CPU usage looks high but request latency is fine?** Establish performance and saturation baseline; compare rate/error/duration, throttling and capacity. Tune based on SLO and utilization trends, not arbitrary CPU alone.
15. **Why no host-level debug capability?** Least privilege; unrestricted host mounts/proc or ptrace create broad access. Use secure authorized diagnostics, isolated debug environment and RBAC. A lab image with tools is distinct from a production runtime.
16. **How to diagnose slow PostgreSQL?** Check readiness, TCP connection, query time, locks, pool, CPU/I/O, explain plans and indexes; correlate request latency. Don't restart blindly; preserve evidence. 
17. **What is fsync?** Request durability of file contents to backing storage; actual guarantees depend on FS/device/VM; costly on critical path. Lab writes bounded file and syncs, not benchmark.
18. **How to deploy in Kubernetes?** Separate startup/liveness/readiness, resources requests/limits, health-based routing, PDB, identity/network policies, telemetry, graceful termination with appropriate grace period. Production debug images/pods, not privileged app.
19. **What does iostat measure?** Block-device throughput, latency/queue and utilization metrics; container/VM visibility may be limited. Not direct utilization of a specific app; correlate with process I/O and application latency.
20. **How prove recovery?** Baseline before, inject one fault, verify expected layer failure, restore, assert stable healthy API/DB results and clean state; collect timestamped logs and evidence.

## Scenario-based leadership exercises
- **Retail POS browser shows empty catalog but container is running.** Trace browser HTTP, proxy, API token, readiness, DNS, TCP and SQL. Use correct status rather than empty success for DB failure.
- **Store edge CPU throttles despite idle VM.** Review quota, requests, cgroup stats and app p95, compare burst and sustained load; propose resource sizing and hold CPU under control. 
- **Go heap small but memory limit close.** Compare process RSS, all processes, cgroup current, page cache, native/runtime overhead. In this lab, separate memory child explains discrepancy.
- **FDs increase every hour.** Establish trend; inspect types, socket lifecycle, leak from unreleased rows/files. Reproduce in staging and add regression; do not simply raise limit blindly.
- **Filesystem full during outage.** Separate free bytes vs inodes and app vs DB mounts; identify ownership and retention, preserve evidence, apply approved cleanup only. Plan quotas/log rotation.
- **PostgreSQL stopped; API unhealthy.** Liveness stays UP; readiness 503. Restore DB, verify 12 rows and stock invariants; separate probe semantics in production.
- **Security denies strace:** respect restrictions; use permitted procfs, metrics/logs, approved debug pod/VM; don't grant privilege casually.
- **Principal role:** propose RFC, involve SRE/security/product, measure real baseline and fault evidence, stage rollout, assign action owners, teach colleagues reproducible labs.

## STAR practice for Sam
Situation: an Edge Platform retail service needed Linux-level observability and failure diagnostics. Task: produce safe reproducible fault drills. Action: designed bounded real workloads and separate health/readiness, applied resource and capability limits, captured Linux process and PostgreSQL evidence. Result: reference native CPU/memory/file measurements and verified database recovery, not imagined enterprise impact. Discuss how your AWS/DevOps background translates to platform design, incident leadership and mentoring.
