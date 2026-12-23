#!/usr/bin/env python3
"""Consumes all five QA-RACE units. Requires initial stock exactly five."""
from smoke import req
from concurrent.futures import ThreadPoolExecutor
from collections import Counter
import uuid
if __name__=='__main__':
    assert req('/api/v1/inventory/QA-RACE')['available']==5,'Requires untouched five units; use isolated integration.sh instead.'
    prefix='race-'+uuid.uuid4().hex
    with ThreadPoolExecutor(max_workers=8) as pool:
        orders=list(pool.map(lambda i:req('/api/v1/orders',{'order_key':f'{prefix}-{i}','sku':'QA-RACE','quantity':1}),range(8)))
    c=Counter(x['status'] for x in orders);assert c=={'completed':5,'rejected':3},c
    assert all(x['reason']=='insufficient_stock' for x in orders if x['status']=='rejected')
    assert req('/api/v1/inventory/QA-RACE')['available']==0
    print('PASS',dict(c),'remaining=0')
