#!/usr/bin/env python3
import json,subprocess
def inspect(s):
    cid=subprocess.check_output(["docker","compose","ps","-q",s],text=True).strip()
    return json.loads(subprocess.check_output(["docker","inspect",cid],text=True))[0]
web,g,a,b,db=[inspect(s) for s in ("web","gateway","catalog-a","catalog-b","db")]
W,G,A,B,D=[set(x["NetworkSettings"]["Networks"]) for x in (web,g,a,b,db)]
assert len(W)==len(D)==1 and W.isdisjoint(D)
assert len(G)==2 and len(A)==len(B)==2 and A==B and G&W==W and A&D==D
assert len(G&A)==1 and not G&D and not A&W
for x in (g,a,b,db):assert not any(v for v in (x["NetworkSettings"]["Ports"] or {}).values()),x["Name"]
p=web["NetworkSettings"]["Ports"];assert p["8080/tcp"]==[{"HostIp":"127.0.0.1","HostPort":"3008"}] and p["8443/tcp"]==[{"HostIp":"127.0.0.1","HostPort":"3449"}]
for n in (G&A)|D:
    assert json.loads(subprocess.check_output(["docker","network","inspect",n],text=True))[0]["Internal"]
print("PASS: only web published, gateway front/services, catalog services/data, DB data-only, both internal networks inspected")
