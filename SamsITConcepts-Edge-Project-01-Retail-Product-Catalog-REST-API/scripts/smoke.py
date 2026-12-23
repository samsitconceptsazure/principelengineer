#!/usr/bin/env python3
"""Real HTTP acceptance test. Default targets Nginx proxy via Compose."""
import json, os, uuid, urllib.request, urllib.error
BASE=os.environ.get("BASE_URL","http://127.0.0.1:3000").rstrip("/")
API="/api/v1/products"
def request(path, expect, method="GET", data=None, raw=None, ctype="application/json"):
    body=raw if raw is not None else (json.dumps(data).encode() if data is not None else None)
    req=urllib.request.Request(BASE+path,data=body,method=method,headers={"Content-Type":ctype} if body is not None else {})
    try: resp=urllib.request.urlopen(req,timeout=15)
    except urllib.error.HTTPError as e: resp=e
    with resp:
        output=resp.read()
        assert resp.status==expect, f"{method} {path}: expected {expect}, got {resp.status}: {output[:250]}"
        value=json.loads(output) if output and "application/json" in resp.headers.get("Content-Type","") else None
        return value,resp.headers
sku="QA-"+uuid.uuid4().hex[:10].upper()
payload={"sku":sku,"name":"QA catalog product","description":"Temporary smoke test","category":"QA Test","price_minor":12345,"stock":11,"active":True}
created=None
try:
    value,h=request("/readyz",200);assert value["status"]=="ready"
    page,_=request(API+"?limit=5&offset=0",200);assert len(page["items"])<=5 and page["total"]>=0
    print("PASS readiness and bounded pagination")
    created,h=request(API,201,"POST",payload);pid=created["id"];assert created["version"]==1 and h["Location"].endswith("/"+str(pid)) and h["X-Request-ID"]
    path=f"{API}/{pid}"
    retrieved,_=request(path,200);assert retrieved["sku"]==sku and retrieved["price_minor"]==12345
    p,_=request(API+"?q="+sku+"&category=QA%20Test",200);assert p["total"]==1 and p["items"][0]["id"]==pid
    print("PASS create, retrieve, search and filter")
    err,_=request(API,409,"POST",payload);assert err["error"]["code"]=="duplicate_sku"
    bad=dict(payload,price_minor=-1);request(API,400,"POST",bad)
    request(API,400,"POST",dict(payload,stock=None))
    request(API,400,"POST",raw=b'{"unexpected":1}')
    request(API,400,"POST",raw=b'{} {}')
    request(API,415,"POST",raw=b'{}',ctype="text/plain")
    request(API+"?limit=101",400);request(API+"/bad",400)
    request(API+"?q=%27%20OR%201%3D1--",200)
    print("PASS duplicate, validation, malformed JSON, media type, query guards")
    changed=dict(payload,name="QA updated product",stock=2,version=1)
    updated,_=request(path,200,"PUT",changed);assert updated["stock"]==2 and updated["version"]==2
    err,_=request(path,409,"PUT",changed);assert err["error"]["code"]=="version_conflict"
    request(path+"?version=1",409,"DELETE")
    print("PASS update and stale write/delete rejection")
    request(path+"?version=2",204,"DELETE");created=None
    request(path,404)
    print("PASS delete and missing product")
finally:
    if created:
        path=f"{API}/{created['id']}"
        try:
            latest,_=request(path,200);request(path+"?version="+str(latest["version"]),204,"DELETE")
        except Exception as e: print("Cleanup warning:",e)
print("All smoke scenarios passed.")
