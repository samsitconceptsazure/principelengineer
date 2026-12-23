#!/usr/bin/env bash
# Collect nonprivileged local Linux evidence, not host metrics.
set -euo pipefail
cd "$(dirname "$0")/.."
docker compose ps
docker compose exec -T api sh -c 'id; uname -a; cat /etc/os-release; ps -eo pid,ppid,user,stat,pcpu,pmem,rss,comm; uptime; free -m; df -h /tmp; df -i /tmp; ip addr; ip route; ss -lnt; getent hosts db; cat /proc/self/cgroup'
docker compose stats --no-stream
