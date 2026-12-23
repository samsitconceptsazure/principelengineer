#!/usr/bin/env python3
"""Generate editable Mermaid/Graphviz + rendered SVG diagrams (requires Graphviz)."""
from pathlib import Path
import subprocess,html
root=Path(__file__).resolve().parents[1]/'docs'/'diagrams';root.mkdir(exist_ok=True)
# Machine-readable node names; arrows annotated with actual protocol/operation.
diagrams={
'01-business':('Retail purchase journey',{'A':'Store operator / POS','B':'Browse catalog','C':'Check stock','D':'Submit stable order key','E':'Order completed or rejected','F':'Pending: check and retry'},[('A','B',''),('B','C',''),('C','D',''),('D','E','terminal'),('D','F','transient failure'),('F','D','same key')]),
'02-architecture':('Enterprise retail microservices',{'W':'React / Nginx :3002','G':'Go REST gateway :8083','P':'Product gRPC :50051','I':'Inventory gRPC :50052','O':'Order gRPC :50053','C':'Postgres catalog DB','S':'Postgres inventory DB','D':'Postgres orders DB'},[('W','G','REST / JSON'),('G','P','gRPC'),('G','I','gRPC'),('G','O','gRPC'),('O','P','quote'),('O','I','reserve'),('P','C','SQL'),('I','S','SQL + lock'),('O','D','SQL')]),
'03-contracts':('Versioned gRPC contract',{'V':'retail.v1 / protobuf','P':'ProductService','I':'InventoryService','O':'OrderService','L':'Legacy product client / fields 1–4','N':'Current Go client / fields 1–6','S':'Generated message + RPC stubs'},[('V','P','Get / List'),('V','I','Get / List / Reserve'),('V','O','Create / Get / List'),('V','S','protoc + Go plugins'),('L','P','same RPC path'),('N','P','same RPC path')]),
'04-gateway':('REST adaptation and error semantics',{'B':'HTTP client','A':'API bearer + request ID','G':'Typed Go REST adapter','R':'Unary gRPC client','S':'Domain service','J':'protobuf JSON response','E':'HTTP error mapping'},[('B','A','HTTP'),('A','G','authorized'),('G','R','validated JSON'),('R','S','protobuf'),('S','J','success / business rejection'),('S','E','gRPC status'),('J','B','HTTP 200'),('E','B','400/401/404/409/503/504')]),
'06-data':('Domain-owned PostgreSQL logical databases',{'P':'catalog.products / PK sku','I':'inventory.stock / PK sku / available >= 0','R':'inventory.reservations / PK order_key','O':'orders.orders / PK order_key / immutable intent','Q':'Quote snapshot / integer minor units'},[('P','O','SKU reference (logical)'),('P','I','SKU reference (logical)'),('I','R','atomic transaction'),('O','R','stable key (logical)'),('O','Q','persisted quote')]),
'07-network':('Local network and port mapping',{'H':'macOS localhost','W':'web :8080','G':'gateway :8083','P':'product :50051','I':'inventory :50052','O':'order :50053','D':'db :5432'},[('H','W','127.0.0.1:3002'),('H','G','127.0.0.1:8083'),('H','D','127.0.0.1:54331'),('H','P','loopback :50051'),('H','I','loopback :50052'),('H','O','loopback :50053'),('W','G','compose DNS'),('G','P','gRPC'),('G','I','gRPC'),('G','O','gRPC'),('O','P',''),('O','I',''),('P','D','catalog'),('I','D','inventory'),('O','D','orders')]),
'08-security':('Authentication and trust boundaries',{'B':'Browser (token in memory)','G':'REST gateway / API_TOKEN','A':'Internal gRPC interceptor / INTERNAL_TOKEN','S':'Domain services','D':'PostgreSQL / local lab credential','X':'Invalid or missing token','F':'401 / Unauthenticated'},[('B','G','API bearer'),('G','A','internal bearer + request ID'),('A','S','authorized'),('S','D','parameterized SQL'),('X','A','internal call'),('X','G','external call'),('A','F','invalid'),('G','F','invalid')]),
'09-deployment':('Compose start and CI',{'C':'GitHub Actions / developer','B':'Build Go and React images','D':'Postgres init + named volume','P':'Product + Inventory health','O':'Order service health','G':'Gateway readyz','W':'Nginx / React','T':'Smoke, integration, legacy contract'},[('C','B',''),('B','D','compose up'),('D','P','schema ready'),('P','O','healthy'),('O','G','all healthy'),('G','W','ready'),('W','T','validate')]),
'10-recovery':('Durable order state and retry',{'A':'New stable key / pending','Q':'Freeze quote','R':'Reserve atomically','C':'Completed','J':'Rejected','U':'RPC outcome uncertain / pending','T':'Retry same key and payload','X':'Existing terminal reservation'},[('A','Q','valid product'),('A','J','unknown / inactive'),('Q','R','call inventory'),('R','C','reserved'),('R','J','insufficient / unknown stock'),('R','U','timeout / response loss'),('U','T','restore dependency'),('T','R','safe replay'),('R','X','key already committed'),('X','C','reserved'),('X','J','rejected')])
}
def quote(s):return '"'+s.replace('"','\\"')+'"'
for name,(title,nodes,edges) in diagrams.items():
    mer=['flowchart TD']+[f'    {k}["{v}"]' for k,v in nodes.items()]+[f'    {a} -->'+(f'|{label}|' if label else '')+f' {b}' for a,b,label in edges]
    (root/(name+'.mmd')).write_text('\n'.join(mer)+'\n')
    dot=['digraph G {','graph [rankdir=TB, bgcolor="#F2F7F6", pad="0.35", nodesep="0.42", ranksep="0.6", labelloc=t, label='+quote(title)+', fontname="Arial", fontsize=22, fontcolor="#163C42"];','node [shape=box, style="rounded,filled", color="#87A9A2", fillcolor="#FFFFFF", fontname="Arial", fontsize=13, fontcolor="#163C42", margin="0.2,0.13"];','edge [color="#38826F",fontname="Arial",fontsize=10,fontcolor="#2D5B53",arrowsize=0.7];']
    for k,v in nodes.items():
        fill='#D5EEE4' if 'Postgres' in v or 'Completed' in v or 'health' in v else '#FFFFFF'
        dot.append(f'{k} [label={quote(v)},fillcolor="{fill}"];')
    for a,b,label in edges:dot.append(f'{a} -> {b} [label={quote(label)}];')
    dot.append('}')
    f=root/(name+'.dot');f.write_text('\n'.join(dot)+'\n')
    subprocess.run(['dot','-Tsvg',str(f),'-o',str(root/(name+'.svg'))],check=True)
sequence='''sequenceDiagram
    participant B as Browser
    participant G as Gateway
    participant O as Order
    participant D as Orders DB
    participant P as Product
    participant I as Inventory
    participant S as Inventory DB
    B->>G: POST stable key + SKU + qty
    G->>O: CreateOrder
    O->>D: Insert pending
    O->>P: GetProduct
    P-->>O: Quote
    O->>D: Freeze quote
    O->>I: Reserve same key
    I->>S: Unique key + lock stock + commit
    S-->>I: Terminal reservation
    I-->>O: Reserved / rejected
    O->>D: Conditional terminal update
    O-->>G: Order
    G-->>B: HTTP 200 JSON
'''
(root/'05-sequence.mmd').write_text(sequence)
names=['Browser','Gateway','Order','Orders DB','Product','Inventory','Inventory DB']
steps=[(0,1,'POST stable key + SKU + qty',0),(1,2,'CreateOrder',0),(2,3,'Insert pending',0),(2,4,'GetProduct',0),(4,2,'Quote',1),(2,3,'Freeze quote',0),(2,5,'Reserve same key',0),(5,6,'Unique key + lock + commit',0),(6,5,'Terminal reservation',1),(5,2,'Reserved / rejected',1),(2,3,'Conditional terminal update',0),(2,1,'Order',1),(1,0,'HTTP 200 JSON',1)]
W=1680;H=850;xs=[120+240*i for i in range(7)];svg=[f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}"><defs><marker id="arrow" markerWidth="10" markerHeight="8" refX="9" refY="4" orient="auto"><path d="M0 0 L10 4 L0 8 Z" fill="#227360"/></marker></defs><rect width="{W}" height="{H}" fill="#F2F7F6"/><text x="840" y="36" text-anchor="middle" font-family="Arial" font-size="25" fill="#163C42">Order creation — synchronous success / rejection sequence</text>']
for x,n in zip(xs,names):
    svg.append(f'<rect x="{x-95}" y="55" width="190" height="42" rx="8" fill="#D5EEE4" stroke="#87A9A2"/><text x="{x}" y="82" text-anchor="middle" font-family="Arial" font-size="17" fill="#163C42">{n}</text><path d="M{x} 97 V805" stroke="#9BB5B0" stroke-dasharray="5 7"/>')
for i,(a,b,label,dash) in enumerate(steps):
    y=132+i*52;x1=xs[a];x2=xs[b];mid=(x1+x2)//2
    svg.append(f'<line x1="{x1}" y1="{y}" x2="{x2}" y2="{y}" stroke="#227360" stroke-width="2" {"stroke-dasharray=\"6 5\"" if dash else ""} marker-end="url(#arrow)"/><rect x="{mid-len(label)*4.3-5}" y="{y-24}" width="{len(label)*8.6+10}" height="22" rx="3" fill="#F2F7F6"/><text x="{mid}" y="{y-8}" text-anchor="middle" font-family="Arial" font-size="16" fill="#163C42">{html.escape(label)}</text>')
svg.append('</svg>');(root/'05-sequence.svg').write_text(''.join(svg))
