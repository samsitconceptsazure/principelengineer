#!/usr/bin/env python3
"""Recreate actual API and DB containers; verify PostgreSQL volume retains writes."""
from smoke import item,patch,recover
import subprocess
def dc(*a):subprocess.run(["docker","compose",*a],check=True)
recover();before=item()
new=before["stock"]+1 if before["stock"]<1000000 else before["stock"]-1
updated=patch(new,before["version"])[1]
try:
    for service in ("api","db"):
        dc("up","-d","--no-deps","--force-recreate","--wait","--wait-timeout","90",service)
        recover()
        now=item()
        assert now["stock"]==updated["stock"] and now["version"]==updated["version"],(service,now)
        print("PASS: real",service,"container recreated; same persisted stock and version")
finally:
    dc("start","db","api")
    recover()
    now=item()
    if now["stock"]!=before["stock"]:patch(before["stock"],now["version"])
