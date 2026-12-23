#!/usr/bin/env python3
"""Print reproducible synthetic batch JSON; pipe to curl."""
import argparse,json,re
p=argparse.ArgumentParser();p.add_argument("--prefix",required=True);p.add_argument("--sku",default="QA-LOAD");p.add_argument("--store",default="STORE-001");p.add_argument("--count",type=int,default=10);p.add_argument("--quantity",type=int,default=1);a=p.parse_args()
if not (re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9_-]{7,59}",a.prefix) and 1<=a.count<=100 and 1<=a.quantity<=1000):p.error("prefix 8–60 ASCII chars, count 1–100, quantity 1–1000")
print(json.dumps({"items":[{"key":f"{a.prefix}-{i:03d}","sku":a.sku,"store":a.store,"quantity":a.quantity} for i in range(1,a.count+1)]}))
