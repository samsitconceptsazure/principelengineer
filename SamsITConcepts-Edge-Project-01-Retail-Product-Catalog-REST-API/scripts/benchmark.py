#!/usr/bin/env python3
"""Small local read-only benchmark; synthetic data, not a production capacity test."""
import argparse, concurrent.futures, statistics, time, urllib.request
p=argparse.ArgumentParser();p.add_argument('--url',default='http://127.0.0.1:3000/api/v1/products?limit=10');p.add_argument('--requests',type=int,default=100);p.add_argument('--workers',type=int,default=5);a=p.parse_args()
if not 1<=a.requests<=10000 or not 1<=a.workers<=50:p.error('requests 1–10000; workers 1–50')
def get(_):
 start=time.perf_counter()
 try:
  with urllib.request.urlopen(a.url,timeout=10) as res:res.read();ok=res.status==200
 except Exception:ok=False
 return ((time.perf_counter()-start)*1000,ok)
start=time.perf_counter()
with concurrent.futures.ThreadPoolExecutor(a.workers) as pool:results=list(pool.map(get,range(a.requests)))
elapsed=time.perf_counter()-start;ms=[v for v,ok in results if ok];fail=len(results)-len(ms)
print(f'Requests: {len(results)} | successful: {len(ms)} | errors: {fail} | total RPS: {len(results)/elapsed:.2f}')
if ms:
 sorted_ms=sorted(ms);print(f'Latency successful requests: p50={statistics.median(ms):.2f} ms, p95={sorted_ms[max(0,(95*len(ms)+99)//100-1)]:.2f} ms')
raise SystemExit(bool(fail))
