#!/usr/bin/env python3
from smoke import stock,submit,wait
from concurrent.futures import ThreadPoolExecutor
from collections import Counter
if __name__=="__main__":
    assert stock("QA-RACE")==5,"fresh five units required; isolated tests can be repeated"
    with ThreadPoolExecutor(max_workers=8) as p:
        intents=list(p.map(lambda _:submit(sku="QA-RACE",prefix="race"),range(8)))
        orders=list(p.map(lambda x:wait(x[0]["order_key"],["completed","rejected"],timeout=60),intents))
    counts=Counter(x["state"] for x in orders);assert counts=={"completed":5,"rejected":3},counts
    assert stock("QA-RACE")==0
    print("PASS: eight actual HTTP orders, five completed, three rejected, stock 0")
