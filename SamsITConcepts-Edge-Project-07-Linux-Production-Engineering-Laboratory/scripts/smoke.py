#!/usr/bin/env python3
import os,json,urllib.request,urllib.error,time
BASE=os.environ.get("BASE_URL","http://127.0.0.1:8087")
TOKEN=os.environ["API_TOKEN"]
def get(path,expected=200,auth=True):
    req=urllib.request.Request(BASE+path,headers={"Authorization":"Bearer "+TOKEN} if auth else {})
    try:
        with urllib.request.urlopen(req,timeout=6) as response:code,data=response.status,json.load(response)
    except urllib.error.HTTPError as e:code,data=e.code,json.load(e)
    assert code==expected,(path,code,data)
    return data
def recover(timeout=40):
    end=time.monotonic()+timeout
    while time.monotonic()<end:
        try:
            if get("/readyz",auth=False)["status"]=="UP":return
        except (AssertionError,urllib.error.URLError):time.sleep(.5)
    raise AssertionError("database not ready after recovery")
if __name__=="__main__":
    assert get("/healthz",auth=False)["status"]=="UP"
    recover()
    for endpoint in ("/api/v1/catalog","/api/v1/system"):get(endpoint,401,False)
    p=get("/api/v1/catalog")
    assert len(p)==12 and len({x["sku"] for x in p})==12
    assert next(x for x in p if x["sku"]=="QA-LOAD")["stock"]==1000000
    assert next(x for x in p if x["sku"]=="QA-EMPTY")["stock"]==0
    s=get("/api/v1/system")
    assert s["pid"]>0 and s["goroutines"]>0 and s["db_pool"]["max"]==10
    if s["go_os"]=="linux":assert s["fd_count"]>0 and s["temp_filesystem"]["available_bytes"]>0
    print("PASS: health/readiness/auth/12 product rows and live system telemetry")
