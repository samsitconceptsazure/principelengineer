#!/usr/bin/env python3
"""Real fault tests; isolate this run from browser auto-refresh/other load."""
from smoke import req,snapshot,stats,fault,quote,recover,item
import time
from concurrent.futures import ThreadPoolExecutor
services=("catalog","inventory","pricing")
def reset():
    for name in services:fault(name,"normal")
    recover()
if __name__=="__main__":
    try:
        reset()
        req("/api/v1/lab/fault/inventory",expected=403)
        before=stats("inventory");fault("inventory","flaky",failures=2);s=snapshot();after=stats("inventory")
        assert s["dependencies"]["inventory"]["source"]=="live"
        assert after["attempts"]-before["attempts"]==3 and after["retries"]-before["retries"]==2
        print("PASS: actual inventory returned 503 twice; retry 3 succeeded; 2 retries")
        before=stats("pricing");fault("pricing","bad_request");s=snapshot();after=stats("pricing")
        assert s["dependencies"]["pricing"]["source"]=="stale"
        assert after["attempts"]-before["attempts"]==1 and after["retries"]==before["retries"] and after["state"]=="closed"
        fault("pricing","normal");recover()
        print("PASS: actual HTTP 400 not retried; breaker stayed closed; stale price marked")
        before=stats("inventory");fault("inventory","delay",delay_ms=1300);start=time.monotonic();s=snapshot();elapsed=time.monotonic()-start;after=stats("inventory")
        assert elapsed<2.5 and after["timeouts"]-before["timeouts"]==3 and s["dependencies"]["catalog"]["source"]=="live" and s["dependencies"]["pricing"]["source"]=="live"
        assert s["dependencies"]["inventory"]["source"]=="stale"
        print(f"PASS: 1300ms dependency delay -> 3 attempt timeouts in {elapsed:.3f}s; other domains live, stale inventory")
        q=quote(expected=503);assert not q["eligible"] and q["total_minor"] is None and q["reason"]=="live_dependencies_required"
        fault("inventory","normal");recover()
        print("PASS: live quote refused stale dependency; no total")
        before=stats("inventory");fault("inventory","delay",delay_ms=1300)
        with ThreadPoolExecutor(max_workers=16) as p:responses=list(p.map(lambda _:snapshot(),range(16)))
        after=stats("inventory")
        assert after["bulkhead_rejected"]>before["bulkhead_rejected"] and after["peak_in_flight"]<=4
        assert any(s["dependencies"]["pricing"]["source"]=="live" and s["dependencies"]["catalog"]["source"]=="live" for s in responses)
        fault("inventory","normal");recover()
        print(f"PASS: 16 real concurrent reads; inventory peak={after['peak_in_flight']}, bulkhead rejections delta={after['bulkhead_rejected']-before['bulkhead_rejected']}; healthy domain reads survived")
        before=stats("inventory");fault("inventory","unavailable")
        for j in range(3):snapshot()
        after=stats("inventory");assert after["state"]=="open" and after["attempts"]-before["attempts"]==9,after
        s=snapshot();rejected=stats("inventory");assert rejected["attempts"]==after["attempts"] and rejected["open_rejected"]>after["open_rejected"]
        assert s["dependencies"]["inventory"]["error"]=="circuit_open"
        print("PASS: 3 failed logical calls / 9 actual attempts opened breaker; next call sent zero inventory requests")
        fault("inventory","normal");recover();after=stats("inventory")
        assert after["state"]=="closed" and after["half_open_transitions"]>before["half_open_transitions"] and after["close_transitions"]>before["close_transitions"],after
        print("PASS: real half-open probe recovered and circuit closed")
        before=stats("pricing");fault("pricing","malformed");s=snapshot();after=stats("pricing")
        assert s["dependencies"]["pricing"]["source"]=="stale" and s["dependencies"]["pricing"]["error"]=="invalid_dependency_response" and after["attempts"]-before["attempts"]==1
        print("PASS: malformed dependency response rejected and marked stale, no retry")
    finally:reset()
