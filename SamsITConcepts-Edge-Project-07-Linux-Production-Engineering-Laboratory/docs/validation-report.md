# Validation report — native Linux, PostgreSQL and HTTP
Actual native tests ran with Go 1.24.11 and PostgreSQL 16.16, using separate seeded database for race-enabled integration and a real application DB.
- Go vet and race-enabled unit/integration: all four tests passed (auth/system, bounds, cancellation, real database).
- Actual Go HTTP endpoint: 12 seeded products, authorization, readiness, Linux procfs/filesystem/network and process telemetry. In this runtime cgroup v2 fields were unavailable (null); no fabricated values.
- CPU child: ps ~102% CPU in native runtime, CPU ticks increased from 112 to 166 over 0.5 seconds. This was native, not Docker one-CPU quota measurement.
- Memory child: actual RSS 74,672 KiB (~72.9 MiB) while 64 MiB was touched plus runtime overhead.
- Disk child: actual 16,777,216-byte temporary file; removed after exit.
- Real socket listener on port 8087 shown by ss; netlink detail was restricted in native environment.
- Real PostgreSQL process stopped using fast shutdown: /readyz and /api/v1/catalog returned 503, /healthz stayed UP. PostgreSQL restarted, readiness recovered and 12 real rows returned.
- Real Vite development proxy served authenticated Go catalog. 5 Vitest tests and TypeScript/Vite production build passed.
- Actual API SIGTERM produced graceful_shutdown and clean exit.

The evidence files preserve actual command output. Docker was not installed here, so Compose build/start, Docker Desktop-specific cgroup/limits, Nginx runtime, container diagnostics commands, interactive browser UI, hosted GitHub CI and cleanup were not executed. They are included for learner verification; static YAML, shell, Python and XML checks are not runtime container tests. No cloud or production system was deployed.
