"""Render matching Mermaid and DOT graph descriptions; Graphviz required. SVG is rendered from DOT."""
from pathlib import Path
import json, subprocess, html
d=Path("docs/diagrams");d.mkdir(parents=True,exist_ok=True)
B="#E9F1FD";T="#E5F6F0";A="#FFF2D9";R="#FCE8E5";G="#EDF1F4"
views=[
("01-business","Retail transaction business context","LR",[
 ("pos","Synthetic POS terminals\nMultiple store labels",B),("api","Transaction engine\nAccept batch",T),("inv","Shared stock pool\nSKU / quantity",A),("ledger","Sales ledger\nOne row per completion",T),("ops","Operations dashboard\nPending / completed / rejected",G)],
 [("pos","api","Submit independent keys"),("api","inv","Check and deduct"),("api","ledger","Record successful sale"),("api","ops","Expose outcome"),("inv","ops","Stock snapshot")]),
("02-high-level","High-level application architecture","LR",[
 ("user","Browser\nlocalhost:3001",B),("web","React + Nginx\nweb:8080",T),("go","Go HTTP engine\napi:8082",T),("db","PostgreSQL 16\ndb:5432",A),("disk","Named volume\nretail_data",G)],
 [("user","web","HTTP/UI"),("web","go","/api /readyz"),("go","db","pgxpool / SQL"),("db","disk","Durable data")]),
("03-worker-pool","Bounded concurrency and scheduling","TB",[
 ("req","API accept + commit",B),("pg","PostgreSQL pending rows\nDurable truth",A),("disp","Dispatcher\nPoll + coalescing wake",T),("dedup","Mutex + scheduled map\nSkip local duplicates",G),("chan","Bounded jobs channel\nDefault 16 IDs",T),("w1","Worker 1",T),("w2","Worker 2",T),("w3","Worker 3",T),("w4","Worker 4",T),("wait","WaitGroup + cancel\nJoin at shutdown",G),("tx","SQL claim and atomic decision",A)],
 [("req","pg","Insert"),("pg","disp","Scan pending IDs"),("req","disp","Wake hint"),("disp","dedup","Check"),("dedup","chan","Non-blocking enqueue"),("chan","w1","Job"),("chan","w2","Job"),("chan","w3","Job"),("chan","w4","Job"),("w1","tx","Process"),("w2","tx","Process"),("w3","tx","Process"),("w4","tx","Process"),("wait","disp","Cancel"),("tx","pg","Commit or rollback")]),
("04-admission","Durable admission and backpressure","TB",[
 ("req","POST single or batch (1–100)",B),("valid","Strict JSON + validation",T),("lock","Admission advisory lock\nOne DB transaction",A),("same","Existing key + same payload?",G),("conflict","409 Key conflict\nRollback whole batch",R),("new","Insert missing rows\nCompute pending count",T),("full","429 Backlog full\nRollback inserts",R),("commit","Commit rows\n202 Accepted",T),("invalid","400 / 415 / 413",R)],
 [("req","valid","Request"),("valid","lock","Valid"),("valid","invalid","Invalid"),("lock","same","Lookup key"),("same","conflict","Mismatch"),("same","new","Matching or new key"),("new","full","New rows exceed cap"),("new","commit","Within cap or all replays")]),
("06-data-model","Transactional data model","LR",[
 ("inventory","inventory\nPK sku\nprice_minor | stock ≥ 0\nactive",A),("tx","retail_transactions\nPK id | UNIQUE request_key\nSKU | quantity | store\nstatus | reason | total_minor",T),("ledger","sales_ledger\nPK/FK transaction_id\nFK sku | quantity\nunit_price_minor | total_minor",T),("pending","Partial pending index\nid WHERE status=pending",G)],
 [("tx","inventory","Worker locks SKU (no FK for rejected unknown SKU)"),("tx","ledger","One completion → one ledger row"),("inventory","ledger","SKU reference"),("pending","tx","Indexed scan")]),
("07-network","Local-only network topology","LR",[
 ("mac","Mac/Linux host\nTrusted local operator",B),("web","127.0.0.1:3001\nweb container :8080",T),("api","127.0.0.1:8082\napi container :8082",T),("db","127.0.0.1:54330\ndb container :5432",A),("prof","Optional native pprof\n127.0.0.1:6062",G)],
 [("mac","web","Browser"),("mac","api","curl"),("mac","db","Lab SQL"),("web","api","Compose DNS api:8082"),("api","db","Compose DNS db:5432"),("mac","prof","Native profiling only")]),
("08-security","Security and trust boundaries","TB",[
 ("host","Local synthetic clients\nLoopback only",B),("http","Body cap 64 KiB\nInput validation / request ID",T),("engine","Non-root API\nRead-only filesystem",T),("sql","Bound parameters\nRow locks + constraints",A),("secret","Lab URL-safe .env credential\nIgnored in Git",G),("gap","Production gates\nAuth, TLS, audit, least privilege, quotas",R)],
 [("host","http","HTTP"),("http","engine","Valid request"),("engine","sql","SQL mutation"),("secret","sql","Local connection"),("gap","host","Required for shared deployment")]),
("09-deployment","CI and deployment flow","LR",[
 ("src","GitHub repository\nGo + React + SQL",B),("test","CI validation\nGo race + actual PG + Vitest",T),("images","Multi-stage builds\nGo binary + Nginx static assets",T),("compose","Compose\nDB → API → web",A),("smoke","HTTP + reconciliation\nLocal acceptance",T),("clean","Cleanup\nPreserve data by default",G)],
 [("src","test","Push / PR"),("test","images","Build"),("images","compose","Run"),("compose","smoke","Ready"),("smoke","clean","Complete lab")]),
("10-recovery","Cancellation, shutdown and durable recovery","TB",[
 ("load","Accepted pending rows",B),("work","Worker claims inside SQL tx",T),("cancel","Context cancellation / SIGTERM\nDB outage or timeout",R),("rb","Rollback uncommitted writes\nPending row retained",A),("stop","Dispatcher stops\nWaitGroup joins workers",G),("resume","Restart or next poll\nClaim still-pending rows",T),("finish","Commit terminal decision\nNo double ledger booking",T)],
 [("load","work","Dispatch"),("work","cancel","Interrupted"),("cancel","rb","Abort"),("cancel","stop","If shutdown"),("rb","resume","Durable pending"),("stop","resume","Restart"),("resume","finish","Process"),("work","finish","Normal path")])
]
for name,title,direction,nodes,edges in views:
 m=[f"flowchart {direction}"]
 dot=[f'digraph G {{ rankdir={direction}; bgcolor="white"; pad="0.3"; nodesep=".45"; ranksep=".6"; labelloc="t"; label="{title} | SamsITConcepts"; fontsize=22; fontname="Arial Bold"; fontcolor="#17394A";','node [shape=box style="rounded,filled" fontname="Arial" fontsize=13 margin=".19,.14" color="#729495" penwidth=1.25 fontcolor="#183C47"];','edge [fontname="Arial" fontsize=10 color="#52727C" fontcolor="#294A50" arrowsize=.75];']
 for n,label,color in nodes:
  m.extend([f'  {n}["{label.replace(chr(10),"<br/>")}"]',f'  style {n} fill:{color},stroke:#729495,color:#183C47']);dot.append(f'{n} [label={json.dumps(label)} fillcolor="{color}"];')
 for a,b,l in edges:
  m.append(f'  {a} -->|"{l}"| {b}');dot.append(f'{a} -> {b} [label={json.dumps(l)}];')
 dot.append("}");(d/(name+".mmd")).write_text("\n".join(m)+"\n");(d/(name+".dot")).write_text("\n".join(dot)+"\n");subprocess.run(["dot","-Tsvg",str(d/(name+".dot")),"-o",str(d/(name+".svg"))],check=True)
sequence="""sequenceDiagram
  actor U as POS / React
  participant A as Go HTTP API
  participant W as Dispatcher + worker
  participant P as PostgreSQL
  U->>A: POST batch with stable keys
  A->>P: Admit and commit pending rows
  P-->>A: Durable transaction IDs
  A-->>U: HTTP 202 (not completed sale)
  A->>W: Coalescing wake hint
  W->>P: Claim pending row and lock inventory
  alt Stock sufficient
    W->>P: Deduct stock, insert ledger, mark completed
  else Missing, inactive or insufficient
    W->>P: Mark rejected (no ledger or deduction)
  end
  P-->>W: Atomic commit
  U->>A: GET transaction by key
  A->>P: Read terminal state
  A-->>U: HTTP 200 completed or rejected
"""
(d/"05-sequence.mmd").write_text(sequence)
xs=[140,380,620,860];labels=["POS / React","Go HTTP API","Dispatcher + worker","PostgreSQL"]
s=['<svg xmlns="http://www.w3.org/2000/svg" width="1000" height="660" viewBox="0 0 1000 660" role="img" aria-label="Transaction sequence">','<rect width="1000" height="660" fill="white"/>','<defs><marker id="arrow" markerWidth="8" markerHeight="8" refX="7" refY="3.5" orient="auto"><path d="M0 0 L7 3.5 L0 7 Z" fill="#52727C"/></marker></defs>','<g font-family="Arial,sans-serif" fill="#17394A">','<text x="500" y="35" text-anchor="middle" font-size="24" font-weight="700">Durable transaction sequence | SamsITConcepts</text>']
for x,l in zip(xs,labels):s += [f'<rect x="{x-102}" y="52" width="204" height="38" rx="6" fill="#E5F6F0" stroke="#729495"/>',f'<text x="{x}" y="76" font-size="14" font-weight="700" text-anchor="middle">{l}</text>',f'<line x1="{x}" y1="90" x2="{x}" y2="637" stroke="#9BAEAD" stroke-dasharray="5 5"/>']
def arr(a,b,y,l,ret=False):
 x,z=xs[a],xs[b];dash='stroke-dasharray="5 4"' if ret else ''
 s.append(f'<line x1="{x}" y1="{y}" x2="{z}" y2="{y}" stroke="#52727C" stroke-width="1.6" {dash} marker-end="url(#arrow)"/>')
 s.append(f'<text x="{(x+z)/2}" y="{y-7}" font-size="12" text-anchor="middle">{html.escape(l)}</text>')
arr(0,1,124,"POST batch, stable keys");arr(1,3,162,"Admit + commit pending rows");arr(3,1,197,"Durable IDs",True);arr(1,0,231,"HTTP 202 accepted",True);arr(1,2,268,"Wake hint");arr(2,3,303,"Claim row + lock inventory")
s+=['<rect x="30" y="322" width="940" height="71" rx="6" fill="#E5F6F0" fill-opacity=".75" stroke="#72A992"/>','<text x="45" y="341" font-size="13" font-weight="700">Stock sufficient</text>'];arr(2,3,377,"Deduct + ledger + completed")
s+=['<rect x="30" y="407" width="940" height="71" rx="6" fill="#FCE8E5" fill-opacity=".75" stroke="#C77C71"/>','<text x="45" y="426" font-size="13" font-weight="700">Alternative: unknown, inactive or insufficient</text>'];arr(2,3,462,"Mark rejected; no deduction")
arr(3,2,510,"Atomic commit",True);arr(0,1,546,"GET by key");arr(1,3,582,"Read terminal state");arr(1,0,622,"HTTP 200 decision",True)
s+=['</g></svg>'];(d/"05-sequence.svg").write_text("\n".join(s))
