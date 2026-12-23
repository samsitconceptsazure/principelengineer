#!/usr/bin/env python3
"""Bounded end-to-end load experiment, dedicated QA-LOAD SKU; consumes synthetic stock."""
import argparse, concurrent.futures, json, statistics, time, urllib.request, urllib.error, uuid
p=argparse.ArgumentParser();p.add_argument("--url",default="http://127.0.0.1:3001");p.add_argument("--count",type=int,default=100);p.add_argument("--batch",type=int,default=20);p.add_argument("--clients",type=int,default=4);a=p.parse_args()
if not (1<=a.count<=1000 and 1<=a.batch<=100 and 1<=a.clients<=8):p.error("count 1–1000, batch 1–100, clients 1–8")
base=a.url.rstrip("/");prefix="LOAD-"+uuid.uuid4().hex[:12];items=[{"key":f"{prefix}-{i:04d}","sku":"QA-LOAD","quantity":1,"store":"STORE-LOAD"} for i in range(a.count)]
def call(path,data=None):
 req=urllib.request.Request(base+path,data=json.dumps(data).encode() if data is not None else None,headers={"Content-Type":"application/json"} if data is not None else {})
 with urllib.request.urlopen(req,timeout=15) as response:return json.load(response)
def submit(batch):
 t=time.perf_counter();end=time.monotonic()+30
 while True:
  try:call("/api/v1/transactions/batch",{"items":batch});return (time.perf_counter()-t)*1000
  except urllib.error.HTTPError as e:
   if e.code not in (429,503) or time.monotonic()>=end:raise
   time.sleep(.5)  # same keys; bounded retries
start=time.perf_counter()
with concurrent.futures.ThreadPoolExecutor(a.clients) as pool:latencies=list(pool.map(submit,[items[i:i+a.batch] for i in range(0,len(items),a.batch)]))
pending={x["key"] for x in items};counts={"completed":0,"rejected":0};deadline=time.monotonic()+60
while pending and time.monotonic()<deadline:
 for key in list(pending):
  r=call("/api/v1/transactions/"+key)
  if r["status"] in counts:counts[r["status"]]+=1;pending.remove(key)
 if pending:time.sleep(.1)
elapsed=time.perf_counter()-start;ordered=sorted(latencies);s=call("/api/v1/summary")
print(f"Transactions: {a.count}, completed: {counts['completed']}, rejected: {counts['rejected']}, pending: {len(pending)}")
print(f"Observed terminal throughput: {(a.count-len(pending))/elapsed:.2f} tx/s over {elapsed:.2f}s (includes submit and status polling)")
print(f"Batch admission p50: {statistics.median(latencies):.2f} ms | p95: {ordered[max(0,(95*len(ordered)+99)//100-1)]:.2f} ms")
print("Process-local peak workers:",s["pool"]["peak_active"],"configured:",s["pool"]["workers"],"errors:",s["pool"]["errors"])
raise SystemExit(bool(pending or counts["rejected"]))
