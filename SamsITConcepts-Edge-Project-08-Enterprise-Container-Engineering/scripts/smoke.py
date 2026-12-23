#!/usr/bin/env python3
"""Real HTTP smoke and optimistic-stock mutation, restore stock (version increases)."""
import os,json,urllib.request,urllib.error,time
from concurrent.futures import ThreadPoolExecutor
BASE=os.environ.get("BASE_URL","http://127.0.0.1:3007")
TOKEN=os.environ["API_TOKEN"]
def req(path,method="GET",body=None,expected=200,auth=True):
    allowed=(expected,) if isinstance(expected,int) else expected
    headers={"Content-Type":"application/json"}
    if auth:headers["Authorization"]="Bearer "+TOKEN
    r=urllib.request.Request(BASE+path,method=method,data=json.dumps(body).encode() if body is not None else None,headers=headers)
    try:
        with urllib.request.urlopen(r,timeout=8) as response:
            code,data=response.status,json.load(response)
    except urllib.error.HTTPError as e:
        code=e.code
        try:data=json.load(e)
        except ValueError:data={}
    assert code in allowed,(path,code,data)
    return code,data
def catalog():return req("/api/v1/catalog")[1]
def item():return next(p for p in catalog() if p["sku"]=="QA-PERSIST")
def patch(stock,version,expected=200):return req("/api/v1/products/QA-PERSIST/stock","PATCH",{"stock":stock,"expected_version":version},expected)
def recover(timeout=40):
    end=time.monotonic()+timeout
    while time.monotonic()<end:
        try:
            if req("/readyz",auth=False)[1]["status"]=="UP":return
        except (AssertionError,urllib.error.URLError,TimeoutError):time.sleep(.5)
    raise AssertionError("readiness didn't recover")
def build():return req("/api/v1/build")[1]
if __name__=="__main__":
    recover();assert req("/healthz",auth=False)[1]["status"]=="UP"
    req("/api/v1/catalog",expected=401,auth=False)
    rows=catalog();assert len(rows)==15 and len({x["sku"] for x in rows})==15
    b=build();assert b["version"]==os.environ.get("EXPECTED_VERSION","1.0.0") and b["db_pool_max"]==10
    if os.environ.get("EXPECT_CONTAINER")=="true":assert b["uid"]==10001 and b["os"]=="linux",b
    initial=item();new=101 if initial["stock"]!=101 else 102
    try:
        with ThreadPoolExecutor(max_workers=2) as p:
            results=list(p.map(lambda _:patch(new,initial["version"],(200,409)),range(2)))
        assert sorted(c for c,_ in results)==[200,409],results
        now=item();assert now["stock"]==new and now["version"]==initial["version"]+1
        patch(-1,now["version"],400)
        req("/api/v1/products/NO-SUCH/stock","PATCH",{"stock":1,"expected_version":1},404)
        assert item()==now
    finally:
        now=item()
        if now["stock"]!=initial["stock"]:patch(initial["stock"],now["version"])
    print("PASS: 15 products; API auth; build metadata; one concurrent stock commit, one conflict; invalid updates rejected; initial stock restored")
