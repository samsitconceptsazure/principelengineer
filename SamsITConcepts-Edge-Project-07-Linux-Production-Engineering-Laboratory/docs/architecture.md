# Architecture
![Architecture](diagrams/01-architecture.svg)

The original local application uses one read-only Go REST service, one PostgreSQL service, and React served by Nginx. Browser calls /healthz, /readyz, /api/v1/catalog and /api/v1/system through a same-origin proxy. Go uses pgxpool max 10, connect timeout 1s, readiness SQL 1s, catalog SQL 2s and bounded HTTP server read/write timeouts. Readiness queries products independently from liveness; database failure does not stop process health. Catalog returns 503 on query failure, never cached/guessed values.

## Linux observation
- Process: PID, elapsed uptime, Go goroutines/heap, /proc/self/status including VmRSS, fd count.
- Memory/load: /proc/meminfo KiB and /proc/loadavg may reflect VM scope, not container quota.
- Cgroup v2: memory.current/max, cpu.stat including usage_usec and throttling, cpu.max. When unsupported, missing values are null/blank; UI displays unavailable.
- Filesystem: statfs on runtime temp path, bytes and free inodes; not necessarily database volume capacity.
- Network: /proc/net/dev cumulative RX/TX bytes per visible network interface.
- Data: PostgreSQL products table, unique SKU, positive prices as paise, nonnegative stock, 12 synthetic rows.
- Observability: JSON stdout request logs (method/path/duration), readiness, system telemetry, docker compose stats. No Prometheus server, histograms, distributed tracing or persistent history.

## Lab workload design
The CLI retail load cpu|memory|disk SECONDS refuses unsupported mode/duration outside 1–30. CPU does one busy loop, memory touches 64 MiB in a separate process, disk writes a 16 MiB fixed file in its unique tmp directory and fsyncs. Context timer/SIGTERM bounds work and cleanup; fsync could block in kernel and hard kill bypass cleanup. Do not run parallel workloads. Docker caps CPU/memory/PIDs and drops capabilities. No endpoint launches arbitrary commands.

## Container vs VM
Containers share Docker Desktop Linux VM kernel; namespaces limit view, cgroups enforce limits. The API runs Debian non-root. PostgreSQL is one logical DB on a persistent volume. Nginx and API can be independently stopped. This is not a physical host/systemd administration lab; learner can extend to an isolated Linux VM for systemd/journalctl practice.
