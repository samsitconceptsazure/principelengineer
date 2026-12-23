#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
# Sequential only. No unbounded stress or destructive filesystem writes.
dc(){ docker compose exec -T api "$@"; }
if dc retail load cpu 31; then echo 'Expected rejection'; exit 1; fi
for kind in cpu memory disk; do
 echo "Starting bounded $kind"
 dc retail load "$kind" 8 &
 job=$!
 sleep 2
 dc ps -eo pid,ppid,stat,pcpu,rss,comm
 if [[ "$kind" == disk ]];then dc sh -c 'find /tmp -maxdepth 2 -path "/tmp/samsit-p07-load-*/bounded.bin" -printf "%p %s bytes\n"'; fi
 docker compose stats --no-stream api
 wait "$job"
done
echo 'PASS: three bounded workloads exited; inspect measurements above.'
