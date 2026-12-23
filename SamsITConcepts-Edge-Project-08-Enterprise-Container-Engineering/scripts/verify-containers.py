#!/usr/bin/env python3
"""Assert configured/running container security and networking from Docker inspect."""
import json,subprocess
def dc(*a):return subprocess.check_output(["docker","compose",*a],text=True).strip()
def inspect(s):return json.loads(subprocess.check_output(["docker","inspect",dc("ps","-q",s)],text=True))[0]
api,web,db=[inspect(s) for s in ("api","web","db")]
for obj,uid in ((api,"10001:10001"),(web,"101:101")):
    h=obj["HostConfig"];assert obj["Config"]["User"]==uid
    assert h["ReadonlyRootfs"] and "ALL" in h["CapDrop"]
    assert "no-new-privileges:true" in h["SecurityOpt"] or "no-new-privileges" in h["SecurityOpt"]
    assert h["Memory"]>0 and h["NanoCpus"]>0 and h["PidsLimit"]>0
    assert not h["Privileged"]
    assert not any(m.get("Source","").endswith("/docker.sock") for m in obj["Mounts"])
for obj in (api,db):assert not any(v for v in (obj["NetworkSettings"]["Ports"] or {}).values())
p=web["NetworkSettings"]["Ports"]["8080/tcp"];assert p[0]["HostIp"]=="127.0.0.1" and p[0]["HostPort"]=="3007"
a,n,d=[set(x["NetworkSettings"]["Networks"]) for x in (api,web,db)]
assert len(n)==len(d)==1 and n.isdisjoint(d) and a==n|d
net=json.loads(subprocess.check_output(["docker","network","inspect",next(iter(d))],text=True))[0];assert net["Internal"]
assert any(m["Type"]=="volume" and m["Destination"]=="/var/lib/postgresql/data" for m in db["Mounts"])
print("PASS: actual inspected non-root/read-only/no-new-privs/capabilities/limits, loopback-only web, segregated internal DB network, named volume")
