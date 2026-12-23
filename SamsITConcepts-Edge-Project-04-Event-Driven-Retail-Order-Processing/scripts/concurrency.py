#!/usr/bin/env python3
"""Consume exactly five fresh QA-RACE units; run once per fresh application DB."""
from smoke import stock,order,wait
from concurrent.futures import ThreadPoolExecutor
from collections import Counter
if __name__=="__main__":
    assert stock("QA-RACE")==5,"requires fresh five units; use isolated DB integration test for repeat"
    with ThreadPoolExecutor(max_workers=8) as p:
        intents=list(p.map(lambda _:order("QA-RACE"),range(8)))
        orders=list(p.map(lambda x:wait(x[0]["order_key"],["completed","rejected"]),intents))
    counts=Counter(o["status"] for o in orders);assert counts=={"completed":5,"rejected":3},counts
    assert all(o["reason"]=="insufficient_stock" for o in orders if o["status"]=="rejected")
    assert stock("QA-RACE")==0
    print("PASS: eight real async HTTP orders, five completed, three rejected, zero remaining stock")
