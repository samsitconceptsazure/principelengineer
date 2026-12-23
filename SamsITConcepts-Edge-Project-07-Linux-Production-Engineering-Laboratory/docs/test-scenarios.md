# Test scenarios and expected outcomes
Native evidence, scripted Compose tests and learner-only checks are distinguished. Expected values are not claims of observed Docker execution.

| ID | Scenario | Expected | Coverage |
|---|---|---|---|
| T01 | /healthz without token | 200 UP | native/smoke |
| T02 | /readyz with seeded DB | 200 reachable | native/smoke |
| T03 | Catalog missing token | 401 | native/unit/smoke |
| T04 | System missing token | 401 | unit/smoke |
| T05 | Valid catalog | 12 rows, unique SKU | native/smoke |
| T06 | QA-LOAD | stock 1000000, price 100 paise | native/smoke |
| T07 | QA-EMPTY | stock zero | smoke |
| T08 | System PID | positive | native |
| T09 | Go heap/goroutines | positive | unit/smoke |
| T10 | Linux OS | linux | native |
| T11 | Proc FD count | positive | native |
| T12 | FS availability | positive bytes | native |
| T13 | Network interface | actual RX/TX | native |
| T14 | Cgroup missing | null/blank, no fabricated number | native |
| T15 | Invalid load mode | rejected | unit |
| T16 | Duration zero | rejected | unit |
| T17 | Duration 31 sec | rejected | unit |
| T18 | Cancel load | returns | unit |
| T19 | Real CPU child | CPU ticks increase | native |
| T20 | Memory child | touched 64 MiB, RSS >=50 MiB approximation | native |
| T21 | Disk child | 16 MiB file | native |
| T22 | Disk completion | temp dir cleaned | native |
| T23 | Actual TCP listener | 8087 LISTEN | native (netlink detail restricted) |
| T24 | Process UID | 10001 in container | learner |
| T25 | File chmod 000 | denied, 600 restores | learner |
| T26 | STOP/CONT/TERM owned child | T then running/sleep then exit | learner |
| T27 | DB DNS | resolves service | learner |
| T28 | DB TCP | 5432 succeeds | learner |
| T29 | Wrong TCP port | connection fails | learner |
| T30 | SQL count | 12 | learner / native reads |
| T31 | Actual DB stop | readiness 503 | native, outage script |
| T32 | Actual DB stop | catalog 503 | native, outage script |
| T33 | Actual DB stop | liveness UP | native, outage script |
| T34 | Restart DB | 12 rows recovered | native, outage script |
| T35 | SIGTERM app | graceful_shutdown log, exit | native |
| T36 | API restart | fresh process, healthy catalog | Compose script |
| T37 | React tests | 5 pass | native |
| T38 | React build | success | native |
| T39 | Frontend proxy | actual real catalog | native Vite |
| T40 | Nginx UI and interactions | renders dashboard, health and load commands | learner |
| T41 | Hosted GitHub CI | all steps green | learner |
| T42 | Cleanup | lab volume retained/down or removed/purge | learner |
