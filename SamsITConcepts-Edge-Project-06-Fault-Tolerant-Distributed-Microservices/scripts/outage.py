#!/usr/bin/env python3
"""Stop real containers; use scripts/outage.sh for temporary short lab windows."""
import subprocess,time
from smoke import recover, snapshot, item, quote
def dc(*args): subprocess.run(["docker","compose",*args],check=True)
recover()
dc("stop","inventory")
s=snapshot()
assert s["degraded"] and s["dependencies"]["inventory"]["source"]=="stale",s
assert item(s)["available"]==1000000
assert not quote(expected=503)["eligible"]
print("PASS: stopped inventory container, stale browsing and live quote refused")
time.sleep(5)
s=snapshot()
assert item(s)["available"] is None and s["dependencies"]["inventory"]["source"]=="unavailable",s
print("PASS: expired cache cannot fabricate stock")
dc("start","inventory")
recover()
assert quote()["eligible"]
dc("stop","catalog")
s=snapshot()
assert not s["items"] and s["dependencies"]["catalog"]["source"]=="unavailable",s
assert s["dependencies"]["pricing"]["source"]=="live",s
print("PASS: stopped catalog container, essential dependency denied browsing")
dc("start","catalog")
recover()
assert quote()["eligible"]
print("PASS: actual containers recovered")
