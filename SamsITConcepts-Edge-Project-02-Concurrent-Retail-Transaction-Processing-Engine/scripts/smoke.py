#!/usr/bin/env python3
"""Real acceptance test against a running isolated lab. Test sales remain in journal."""
import json, os, time, uuid, urllib.request, urllib.error, concurrent.futures
BASE=os.getenv("BASE_URL","http://127.0.0.1:3001").rstrip("/")
API="/api/v1"
def call(path,status,method="GET",data=None):
 body=json.dumps(data).encode() if data is not None else None
 req=urllib.request.Request(BASE+path,data=body,method=method,headers={"Content-Type":"application/json"} if body is not None else {})
 try:r=urllib.request.urlopen(req,timeout=15)
 except urllib.error.HTTPError as e:r=e
 with r:
  raw=r.read();assert r.status==status,(method,path,r.status,status,raw[:500])
  return json.loads(raw),r.headers
def wait_terminal(keys,seconds=30):
 end=time.monotonic()+seconds
 pending=set(keys);results={}
 while pending and time.monotonic()<end:
  for key in list(pending):
   record,_=call(API+"/transactions/"+key,200)
   if record["status"]!="pending":results[key]=record;pending.remove(key)
  if pending:time.sleep(.1)
 assert not pending,("pending at timeout",pending)
 return results
prefix="SMOKE-"+uuid.uuid4().hex[:10]
def make(n,sku="QA-RACE",q=1):return {"key":f"{prefix}-{n:03d}","sku":sku,"quantity":q,"store":"STORE-QA"}
assert call("/readyz",200)[0]["status"]=="ready"
before=next(x for x in call(API+"/inventory",200)[0]["items"] if x["sku"]=="QA-RACE")["stock"]
items=[make(i) for i in range(8)]
response,headers=call(API+"/transactions/batch",202,"POST",{"items":items})
assert len(response["items"])==8 and headers.get("X-Request-ID")
results=wait_terminal([x["key"] for x in items])
completed=sum(r["status"]=="completed" for r in results.values());rejected=sum(r["reason"]=="insufficient_stock" for r in results.values())
assert completed==min(before,8) and rejected==8-completed,(before,completed,rejected)
after=next(x for x in call(API+"/inventory",200)[0]["items"] if x["sku"]=="QA-RACE")["stock"]
assert after==before-completed and after>=0
print(f"PASS scarce stock: start {before}, completed {completed}, rejected {rejected}, end {after}")
# Concurrent retries of a single key must have the same durable id.
one=make(30,"QA-LOAD")
with concurrent.futures.ThreadPoolExecutor(max_workers=6) as executor:
 ids=list(executor.map(lambda _:call(API+"/transactions",202,"POST",one)[0]["items"][0]["id"],range(6)))
assert len(set(ids))==1
out=wait_terminal([one["key"]])[one["key"]];assert out["status"]=="completed" and out["total_minor"]==100
call(API+"/transactions",409,"POST",dict(one,quantity=2))
rollback=make(31,"QA-LOAD");call(API+"/transactions/batch",409,"POST",{"items":[rollback,dict(one,quantity=2)]})
call(API+"/transactions/"+rollback["key"],404)
print("PASS concurrent idempotent replay, conflicting key, and atomic batch rollback")
bad=[make(40,"UNKNOWN-SKU"),make(41,"PER-002")]
call(API+"/transactions/batch",202,"POST",{"items":bad})
r=wait_terminal([x["key"] for x in bad]);assert r[bad[0]["key"]]["reason"]=="unknown_sku" and r[bad[1]["key"]]["reason"]=="inactive_sku"
call(API+"/transactions",400,"POST",make(50,q=0));call(API+"/transactions/batch",400,"POST",{"items":[]})
call(API+"/transactions?limit=101",400)
s=call(API+"/summary",200)[0];p=s["pool"];assert p["active"]<=p["workers"] and p["peak_active"]<=p["workers"] and p["queued"]<=p["queue_capacity"]
print("PASS business validation, invalid requests, and bounded pool metrics")
print("All real HTTP scenarios passed. Synthetic test journal intentionally retained.")
