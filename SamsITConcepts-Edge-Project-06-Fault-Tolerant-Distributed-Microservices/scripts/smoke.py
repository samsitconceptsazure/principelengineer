#!/usr/bin/env python3
"""Real HTTP tests for read-only retail quote and catalog."""
import os,json,urllib.request,urllib.error,time
base=os.environ.get("BASE_URL","http://127.0.0.1:8088")
token=os.environ["API_TOKEN"]
lab=os.environ.get("LAB_TOKEN","")
def req(path,body=None,expected=200,auth=True,control=False):
    if isinstance(expected,int):expected=(expected,)
    headers={"Content-Type":"application/json"}
    if auth:headers["Authorization"]="Bearer "+token
    if control:headers["X-Lab-Token"]=lab
    r=urllib.request.Request(base+path,data=json.dumps(body).encode() if body is not None else None,headers=headers)
    try:
        with urllib.request.urlopen(r,timeout=10) as res:code,data=res.status,json.load(res)
    except urllib.error.HTTPError as e:code,data=e.code,json.load(e)
    assert code in expected,(path,code,data)
    return data
def snapshot():return req("/api/v1/catalog",expected=(200,503))
def stats(service):return req("/api/v1/resilience")[service]
def fault(service,mode,delay_ms=0,failures=0):return req("/api/v1/lab/fault/"+service,{"mode":mode,"delay_ms":delay_ms,"failures":failures},control=True)
def quote(sku="QA-LOAD",quantity=2,expected=200):return req("/api/v1/quote",{"sku":sku,"quantity":quantity},expected=expected)
def recover(timeout=35):
    end=time.monotonic()+timeout
    while time.monotonic()<end:
        s=snapshot()
        if not s["degraded"] and len(s["items"])==11:return s
        time.sleep(.35)
    raise AssertionError("dependencies did not recover: "+str(s))
def item(s,sku="QA-LOAD"):return next(x for x in s["items"] if x["sku"]==sku)
if __name__=="__main__":
    assert req("/readyz",auth=False)["status"]=="UP"
    req("/api/v1/catalog",expected=401,auth=False)
    s=recover();assert len(s["items"])==11 and item(s)["available"]==1000000 and item(s)["price_minor"]==100
    q=quote();assert q["eligible"] and q["total_minor"]==200 and q["currency"]=="INR"
    for sku,qty,reason in [("QA-LOW",3,"insufficient_stock"),("PER-002",1,"inactive_product"),("QA-NOSTOCK",1,"inventory_record_missing"),("NO-SUCH",1,"unknown_product")]:
        x=quote(sku,qty);assert not x["eligible"] and x["reason"]==reason and x["total_minor"] is None,x
    quote(quantity=0,expected=400)
    assert item(snapshot())["available"]==1000000
    print("PASS: 11 real retail products; auth; live quote 200 paise; four business rejections; invalid input; quote has no stock mutation")
