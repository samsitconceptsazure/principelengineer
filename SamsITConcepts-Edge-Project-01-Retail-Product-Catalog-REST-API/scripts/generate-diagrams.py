import pathlib, subprocess, json, html
d=pathlib.Path("docs/diagrams")
# These pairs are generated together to maintain semantic equivalence.
blue="#E9F1FC";teal="#E7F5F0";amber="#FFF2D7";red="#FEE7E5";gray="#F0F3F5"
views=[
("01-business","Business context","LR",[
 ("staff","Catalog administrator",blue),("ui","Retail catalog UI",teal),("service","Product master API",teal),("data","Catalog records\nSynthetic data",amber),("future","Future POS / inventory\nNot implemented",gray)],
 [("staff","ui","Maintain product master"),("ui","service","Browse / create / update / delete"),("service","data","Persist"),("future","service","Future consumer")]),
("02-high-level","High-level architecture","LR",[
 ("user","Browser\nlocalhost:3000",blue),("web","Nginx + React/TS\nweb:8080",teal),("api","Go / Gin REST API\napi:8080",teal),("db","PostgreSQL 16\ndb:5432",amber),("volume","Named volume\ncatalog_data",gray)],
 [("user","web","HTTP / static UI"),("web","api","/api/v1 + /readyz"),("api","db","pgxpool / parameterized SQL"),("db","volume","Persistent data")]),
("03-low-level","Backend component design","TB",[
 ("main","cmd/catalog/main.go\nPool + graceful shutdown",blue),("router","Router + middleware\nRequest ID, logging, recovery",teal),("handler","API handler\nHTTP / strict JSON",teal),("model","Product / Input\nNormalize + validate",gray),("repo","Repository interface\nContext-bound methods",teal),("pg","Postgres implementation\npgxpool / constraints",amber),("fake","Test repository fake\nHandler unit tests",gray)],
 [("main","router","Wire dependency"),("router","handler","Route"),("handler","model","Validate / parse"),("handler","repo","Call"),("repo","pg","Runtime"),("repo","fake","Unit tests")]),
("04-application-flow","Catalog request lifecycle","TB",[
 ("browser","Browser / API client",blue),("proxy","Nginx proxy or native API",teal),("check","Gin routing and validation",teal),("valid","Valid request?",amber),("db","Repository / PostgreSQL",teal),("ok","2xx response\nProduct or page",teal),("error","4xx response\nStructured error + ID",red),("unavail","503\nDatabase unavailable",red)],
 [("browser","proxy","Request"),("proxy","check","Forward"),("check","valid","Parse"),("valid","db","Yes"),("valid","error","No"),("db","ok","Success"),("db","error","404 or 409"),("db","unavail","Unexpected DB error")]),
("06-data-flow","Product data and constraints","LR",[
 ("form","React input\nINR decimal + stock",blue),("dto","Go DTO\nInteger paise + required fields",teal),("product","products\nPK id | UNIQUE sku\nname | description | category\nprice_minor | stock | active\nversion | created_at | updated_at",amber),("page","Paged product JSON\nVersion + timestamps",teal),("sql","Schema + seed SQL\n15 synthetic SKUs",gray)],
 [("form","dto","JSON"),("dto","product","Parameterized mutations"),("sql","product","Initialize"),("product","page","Read snapshot"),("page","form","Display / edit version")]),
("07-network","Local runtime networking","LR",[
 ("client","Mac / Linux host\nTrusted local user",blue),("web","127.0.0.1:3000\nweb container :8080",teal),("api","127.0.0.1:8080\napi container :8080",teal),("db","127.0.0.1:54329\ndb container :5432",amber)],
 [("client","web","UI HTTP"),("client","api","Direct curl / testing"),("client","db","Local psql / testing"),("web","api","Compose DNS api:8080"),("api","db","Compose DNS db:5432")]),
("08-security","Security controls and trust boundaries","TB",[
 ("local","Local browser / CLI only\nLoopback bindings",blue),("proxy","Nginx body limit\nSame origin",teal),("api","Gin strict decode + size limit\nValidation / request ID",teal),("repo","Parameterized SQL\nNon-root read-only API",teal),("database","Database uniqueness, CHECK\nVolume + lab credentials",amber),("gap","Production gaps\nAuth/RBAC, TLS, secrets rotation, audit",red)],
 [("local","proxy","UI access"),("proxy","api","Forward"),("local","api","Direct localhost API"),("api","repo","Bounded call"),("repo","database","SQL"),("gap","api","Required before public deployment")]),
("09-deployment","Build and deployment workflow","LR",[
 ("git","Git repo\nGo + React + SQL",blue),("ci","GitHub Actions\nGo race / real DB + UI tests",teal),("build","Docker multi-stage builds\nGo API + Nginx static site",teal),("compose","Docker Compose\nStart db → api → web",amber),("test","HTTP acceptance\nSmoke and health",teal),("clean","Local cleanup\nPreserve DB by default",gray)],
 [("git","ci","Push / PR"),("ci","build","Test job"),("build","compose","Images"),("compose","test","Ready"),("test","clean","Lab complete")]),
("10-recovery","Database failure and recovery","TB",[
 ("request","Catalog request",blue),("live","API process alive\n/healthz = 200",teal),("outage","DB stopped\nIntentional local outage",red),("ready","/readyz = 503\nData operation = 503",red),("fix","Start DB\nCheck schema / pool",amber),("restored","/readyz = 200\nCatalog GET = 200",teal),("rca","Capture request IDs\nRecord RCA / preventive action",gray)],
 [("request","live","Liveness"),("request","outage","Dependency fails"),("outage","ready","Bounded error"),("ready","fix","Restore dependency"),("fix","restored","Verify"),("restored","rca","Evidence")])
]
for name,title,direction,nodes,edges in views:
 m=[f"flowchart {direction}"]
 dot=[f'digraph G {{ rankdir={direction}; bgcolor="white"; pad="0.3"; nodesep=".5"; ranksep=".65"; labelloc="t"; label="{title}  |  SamsITConcepts"; fontsize=21; fontname="Arial Bold"; fontcolor="#17394A";','node [shape=box style="rounded,filled" fontname="Arial" fontsize=13 margin=".2,.15" color="#729495" penwidth=1.3 fontcolor="#183C47"];','edge [fontname="Arial" fontsize=10 color="#52727C" fontcolor="#294A50" arrowsize=.75];']
 for n,label,color in nodes:
  m += [f'  {n}["{label.replace(chr(10),"<br/>")}"]',f'  style {n} fill:{color},stroke:#729495,color:#183C47']
  dot += [f'{n} [label={json.dumps(label)} fillcolor="{color}"];']
 for a,b,label in edges:
  m += [f'  {a} -->|"{label}"| {b}']
  dot += [f'{a} -> {b} [label={json.dumps(label)}];']
 dot+=["}"]
 (d/(name+".mmd")).write_text("\n".join(m)+"\n")
 (d/(name+".dot")).write_text("\n".join(dot)+"\n")
 subprocess.run(["dot","-Tsvg",str(d/(name+".dot")),"-o",str(d/(name+".svg"))],check=True)
# Dedicated sequence diagram with participant lifelines, request/return arrows and conflict alternative.
seq="""sequenceDiagram
  actor U as Retail administrator
  participant W as React / Nginx
  participant A as Go / Gin API
  participant P as PostgreSQL
  U->>W: Edit product at version 1
  W->>A: PUT /products/id + version 1
  A->>A: Validate JSON and ID
  A->>P: UPDATE WHERE id AND version=1
  alt Row updated
    P-->>A: Product version 2
    A-->>W: HTTP 200, JSON
    W-->>U: Updated catalog
  else Stale version
    P-->>A: No rows; existence checked
    A-->>W: HTTP 409
    W-->>U: Reload latest product
  end
"""
(d/"05-sequence.mmd").write_text(seq)
xs=[130,375,620,865];labels=["Retail administrator","React / Nginx","Go / Gin API","PostgreSQL"]
s=['<svg xmlns="http://www.w3.org/2000/svg" width="1000" height="630" viewBox="0 0 1000 630" role="img" aria-label="Optimistic update sequence">','<rect width="1000" height="630" fill="white"/>','<defs><marker id="arrow" markerWidth="8" markerHeight="8" refX="7" refY="3.5" orient="auto"><path d="M0 0 L7 3.5 L0 7 Z" fill="#52727C"/></marker></defs>','<g font-family="Arial,sans-serif" fill="#17394A">','<text x="500" y="36" text-anchor="middle" font-size="24" font-weight="700">Optimistic version update | SamsITConcepts</text>']
for x,l in zip(xs,labels):
 s += [f'<rect x="{x-100}" y="55" width="200" height="42" rx="8" fill="#E7F5F0" stroke="#729495"/>',f'<text x="{x}" y="81" font-size="15" font-weight="700" text-anchor="middle">{l}</text>',f'<line x1="{x}" y1="97" x2="{x}" y2="600" stroke="#9BAEAD" stroke-dasharray="5 5"/>']
def arr(a,b,y,label,ret=False):
 x,z=xs[a],xs[b]
 s.append(f'<line x1="{x}" y1="{y}" x2="{z}" y2="{y}" stroke="#52727C" stroke-width="1.7" {"stroke-dasharray=\"5 4\"" if ret else ""} marker-end="url(#arrow)"/>')
 s.append(f'<text x="{(x+z)/2}" y="{y-8}" font-size="13" text-anchor="middle">{html.escape(label)}</text>')
arr(0,1,132,"Edit product, version 1");arr(1,2,178,"PUT + version 1")
s += ['<rect x="645" y="190" width="190" height="26" rx="5" fill="#F0F3F5"/>','<text x="740" y="207" font-size="12" text-anchor="middle">Validate JSON and ID</text>']
arr(2,3,249,"UPDATE WHERE id AND version=1")
s+=['<rect x="20" y="273" width="960" height="139" rx="6" fill="#E7F5F0" fill-opacity=".75" stroke="#72A992"/>','<text x="32" y="292" font-size="13" font-weight="700">Row updated</text>']
arr(3,2,322,"Product version 2",True);arr(2,1,362,"HTTP 200, JSON",True);arr(1,0,402,"Updated catalog",True)
s+=['<rect x="20" y="429" width="960" height="150" rx="6" fill="#FEE7E5" fill-opacity=".75" stroke="#C77C71"/>','<text x="32" y="449" font-size="13" font-weight="700">Alternative: stale version</text>']
arr(3,2,479,"No rows; existence checked",True);arr(2,1,520,"HTTP 409",True);arr(1,0,560,"Reload latest product",True)
s+=['</g></svg>'];(d/"05-sequence.svg").write_text("\n".join(s))
