#!/usr/bin/env python3
"""Real HTTP end-to-end test; consumes synthetic QA-LOAD (and faults if requested)."""
import os,json,urllib.request,urllib.error,time,uuid,argparse
base=os.environ.get("BASE_URL","http://127.0.0.1:8084")
token=os.environ["API_TOKEN"]
def req(path,body=None,expected=(200,),auth=True,method=None):
    if isinstance(expected,int):expected=(expected,)
    headers={"Content-Type":"application/json"}
    if auth:headers["Authorization"]="Bearer "+token
    r=urllib.request.Request(base+path,data=json.dumps(body).encode() if body is not None else None,headers=headers,method=method)
    try:
        with urllib.request.urlopen(r,timeout=10) as res:code,data=res.status,json.load(res)
    except urllib.error.HTTPError as e:code,data=e.code,json.load(e)
    assert code in expected,(path,code,data);return data
def stock(sku):
    return next(p["available"] for p in req("/api/v1/products") if p["sku"]==sku)
def order(sku,q=1,prefix="smoke"):
    x={"order_key":prefix+"-"+uuid.uuid4().hex,"sku":sku,"quantity":q}
    return x,req("/api/v1/orders",x,expected=(202,200))
def wait(key,statuses,timeout=25):
    end=time.monotonic()+timeout
    while time.monotonic()<end:
        o=req("/api/v1/orders/"+key)
        if o["status"] in statuses:return o
        time.sleep(.25)
    raise AssertionError(f"order {key} did not reach {statuses}: {o}")
def until(fn,timeout=20):
    end=time.monotonic()+timeout
    while time.monotonic()<end:
        if fn():return
        time.sleep(.25)
    raise AssertionError("condition timed out")
if __name__=="__main__":
    p=argparse.ArgumentParser();p.add_argument("--faults",action="store_true");a=p.parse_args()
    assert req("/readyz",auth=False)["database"]=="UP"
    req("/api/v1/products",expected=401,auth=False)
    assert len(req("/api/v1/products"))==12
    before=stock("QA-LOAD")
    x,o=order("QA-LOAD",2);assert o["status"]=="queued" and o["generation"]==1
    v=wait(x["order_key"],["completed"]);assert v["total_minor"]==200
    r=req("/api/v1/orders",x,expected=200);assert r["current_event_id"]==v["current_event_id"]
    req("/api/v1/orders",dict(x,quantity=3),expected=409)
    assert stock("QA-LOAD")==before-2
    req("/api/v1/orders",dict(x,quantity=0),expected=400)
    for sku,reason in [("NO-SUCH-SKU","unknown_product"),("PER-002","inactive_product")]:
        x,o=order(sku);v=wait(x["order_key"],["rejected"]);assert v["reason"]==reason,v
    print("PASS: readiness, auth, 12 products, queued -> completed, integer money, stable key, conflict, stock delta, business rejections, input validation")
    if a.faults:
        before=stock("QA-RETRY");x,o=order("QA-RETRY");v=wait(x["order_key"],["completed"]);assert stock("QA-RETRY")==before-1
        before=stock("QA-DLQ");x,o=order("QA-DLQ");v=wait(x["order_key"],["failed"]);assert v["reason"]=="retry_budget_exhausted" and stock("QA-DLQ")==before
        dlq=next(d for d in req("/api/v1/dead-letters") if d["order_key"]==x["order_key"]);assert dlq["deliveries"]>=3
        print("PASS: transient fault recovered; permanent fault -> failed, durable DLQ, no stock decrement, deliveries",dlq["deliveries"])
    until(lambda:req("/api/v1/overview")["outbox_pending"]==0)
    print("PASS: publisher drained event outbox")
