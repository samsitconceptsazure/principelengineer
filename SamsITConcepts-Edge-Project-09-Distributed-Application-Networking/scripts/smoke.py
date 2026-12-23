#!/usr/bin/env python3
import os,json,urllib.request,urllib.error,time,ssl
BASE=os.environ.get("BASE_URL","http://127.0.0.1:3008")
TOKEN=os.environ["API_TOKEN"]
CTX=ssl.create_default_context(cafile=os.environ["TEST_CA"]) if BASE.startswith("https://") else None
def req(path,expected=200,auth=True):
    hdr={"Authorization":"Bearer "+TOKEN} if auth else {}
    r=urllib.request.Request(BASE+path,headers=hdr)
    try:
        with urllib.request.urlopen(r,timeout=5,context=CTX) as f:code,data=f.status,json.load(f)
    except urllib.error.HTTPError as e:code,data=e.code,json.load(e)
    assert code==expected,(path,code,data)
    return data
def recover(timeout=45):
    end=time.monotonic()+timeout
    while time.monotonic()<end:
        try:
            if req("/readyz",auth=False)["status"]=="UP":return
        except (AssertionError,urllib.error.URLError,TimeoutError):time.sleep(.4)
    raise AssertionError("gateway did not recover")
def catalog(expected=200):return req("/api/v1/catalog",expected)
def probes():return req("/api/v1/network")["probes"]
if __name__=="__main__":
    recover();assert req("/healthz",auth=False)["status"]=="UP"
    req("/api/v1/catalog",401,False);req("/api/v1/network",401,False)
    samples=[catalog() for _ in range(6)]
    assert all(len(x["items"])==15 and len(x["attempts"])==1 for x in samples),samples
    assert [x["served_by"] for x in samples].count("catalog-a")==3 and [x["served_by"] for x in samples].count("catalog-b")==3
    assert all(x["items"]==samples[0]["items"] for x in samples)
    p=probes();assert len(p)==2 and all(x["stage"]=="ready" and x["http_status"]==200 and x["tls_version"] and x["addresses"] for x in p),p
    print("PASS: six real alternating catalog responses (3 each), identical 15 products; DNS, TCP, TLS and HTTP readiness; auth")
    print(json.dumps(p,indent=2))
