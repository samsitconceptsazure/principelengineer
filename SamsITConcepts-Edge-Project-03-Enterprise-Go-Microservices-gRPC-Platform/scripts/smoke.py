#!/usr/bin/env python3
"""End-to-end smoke against an actual running stack; consumes QA-LOAD only."""
import json, os, urllib.request, urllib.error, uuid
base=os.environ.get("BASE_URL","http://127.0.0.1:8083")
token=os.environ["API_TOKEN"]
def req(path,body=None,expected=200,auth=True):
    headers={"Content-Type":"application/json"}
    if auth: headers["Authorization"]="Bearer "+token
    r=urllib.request.Request(base+path,data=json.dumps(body).encode() if body is not None else None,headers=headers)
    try:
        with urllib.request.urlopen(r,timeout=10) as res: code,data=res.status,json.load(res)
    except urllib.error.HTTPError as e: code,data=e.code,json.load(e)
    assert code==expected,(path,code,data)
    return data
if __name__=="__main__":
    assert req("/readyz",auth=False)=={"product":"UP","inventory":"UP","order":"UP"}
    req("/api/v1/products",expected=401,auth=False)
    assert len(req("/api/v1/products")["items"])==11
    assert req("/api/v1/products/QA-RACE")["category"]=="Lab"
    before=req("/api/v1/inventory/QA-LOAD")["available"]
    intent={"order_key":"smoke-"+uuid.uuid4().hex,"sku":"QA-LOAD","quantity":2}
    result=req("/api/v1/orders",intent); assert result["status"]=="completed" and result["total_minor"]=="200",result
    assert req("/api/v1/orders",intent)==result
    req("/api/v1/orders",dict(intent,quantity=3),expected=409)
    assert req("/api/v1/orders/"+intent["order_key"])==result
    assert req("/api/v1/inventory/QA-LOAD")["available"]==before-2
    for sku,reason in [("NO-SUCH-SKU","unknown_product"),("QA-NOSTOCK","unknown_inventory"),("PER-002","inactive_product")]:
        rejected=req("/api/v1/orders",{"order_key":"smoke-"+uuid.uuid4().hex,"sku":sku,"quantity":1})
        assert rejected["status"]=="rejected" and rejected["reason"]==reason,rejected
    req("/api/v1/orders",dict(intent,quantity=0),expected=400)
    print("PASS: health, authentication, 11 products, protobuf JSON, durable order, replay, conflict, exact stock decrement, three rejection reasons and validation")
