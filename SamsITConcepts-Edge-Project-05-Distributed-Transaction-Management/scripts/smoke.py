#!/usr/bin/env python3
"""Actual HTTP saga validation; consumes synthetic stock only."""
import os,json,urllib.request,urllib.error,uuid,time
base=os.environ.get("BASE_URL","http://127.0.0.1:8085")
token=os.environ["API_TOKEN"]
def req(path,body=None,expected=(200,),auth=True):
    if isinstance(expected,int):expected=(expected,)
    headers={"Content-Type":"application/json"}
    if auth:headers["Authorization"]="Bearer "+token
    r=urllib.request.Request(base+path,data=json.dumps(body).encode() if body is not None else None,headers=headers)
    try:
        with urllib.request.urlopen(r,timeout=10) as res:code,data=res.status,json.load(res)
    except urllib.error.HTTPError as e:code,data=e.code,json.load(e)
    assert code in expected,(path,code,data);return data
def stock(sku):return next(p["available"] for p in req("/api/v1/products") if p["sku"]==sku)
def submit(sku="QA-SAGA",qty=1,scenario="normal",prefix="smoke"):
    x={"order_key":prefix+"-"+uuid.uuid4().hex,"sku":sku,"quantity":qty,"scenario":scenario}
    return x,req("/api/v1/orders",x,expected=202)
def wait(key,states,timeout=40):
    end=time.monotonic()+timeout
    while time.monotonic()<end:
        o=req("/api/v1/orders/"+key)
        if o["state"] in states:return o
        time.sleep(.2)
    raise AssertionError(f"order {key} did not reach {states}: {o}")
def details(k):return req("/api/v1/orders/"+k+"/details")
if __name__=="__main__":
    assert req("/readyz",auth=False)["database"]=="UP"
    req("/api/v1/orders",expected=401,auth=False)
    assert len(req("/api/v1/products"))==11
    for scenario,state,inv,pay,delta in [("normal","completed","confirmed","charged",2),("payment_decline","compensated","released","declined",0),("fulfillment_failure","compensated","released","refunded",0)]:
        before=stock("QA-SAGA");x,o=submit(qty=2,scenario=scenario);assert o["state"]=="reserve_pending"
        v=wait(x["order_key"],[state]);d=details(x["order_key"]);assert d["reservation"]["status"]==inv and d["payment"]["status"]==pay,d
        assert v["amount_minor"]==900 and stock("QA-SAGA")==before-delta
        r=req("/api/v1/orders",x,expected=200);assert r["request_id"]==v["request_id"]
        req("/api/v1/orders",dict(x,quantity=3),expected=409)
        assert stock("QA-SAGA")==before-delta
        print(f"PASS: {scenario} -> {state}; inventory {inv}, payment {pay}, stock delta {delta}")
    for sku,reason in [("NO-SUCH-SKU","unknown_product"),("PER-002","inactive_product")]:
        x,o=submit(sku=sku);v=wait(x["order_key"],["rejected"]);assert v["reason"]==reason
        d=details(x["order_key"]);assert d["payment_status"]=="absent"
    req("/api/v1/orders",dict(x,quantity=0),expected=400)
    print("PASS: readiness, bearer auth, 11 products, stable-key replay/conflict, invalid input, unknown/inactive product rejection")
