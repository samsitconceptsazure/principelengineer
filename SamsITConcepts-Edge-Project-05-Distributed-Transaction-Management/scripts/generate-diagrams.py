#!/usr/bin/env python3
"""Create Mermaid + Graphviz sources and rendered SVGs, including lifeline sequence."""
from pathlib import Path
import subprocess,html
root=Path(__file__).resolve().parents[1]/'docs'/'diagrams';root.mkdir(exist_ok=True)
diagrams={
'01-business':('Retail purchase journey',{'A':'POS / Browser','B':'Submit stable order key','C':'Reserve inventory','D':'Synthetic charge','E':'Confirm stock / completed','F':'Payment declined','G':'Fulfillment failed after charge','H':'Refund synthetic payment','I':'Release stock / compensated','J':'Rejected / no payment'},[('A','B','HTTP'),('B','C','async'),('C','D','reserved'),('C','J','business rejection'),('D','E','success'),('D','F','decline'),('F','I','release'),('D','G','known injected fault'),('G','H','refund'),('H','I','release')]),
'02-architecture':('Saga-oriented retail platform',{'W':'React / Nginx :3004','A':'Go Saga REST API :8085','O':'PostgreSQL orders DB','S':'Go durable saga worker','I':'Go Inventory service :8086','P':'Go Synthetic Payment :8087','D':'PostgreSQL inventory DB','L':'PostgreSQL payments DB'},[('W','A','REST JSON'),('A','O','accept / query'),('S','O','claim / fenced checkpoint'),('S','I','reserve / confirm / release'),('S','P','charge / refund'),('I','D','local ACID'),('P','L','local ACID'),('A','I','read details / catalog'),('A','P','read details')]),
'03-states':('Durable saga state machine',{'A':'reserve_pending','B':'charge_pending','C':'confirm_pending','D':'refund_pending','E':'release_pending','F':'completed','G':'compensated','H':'rejected'},[('A','B','reserved'),('A','H','unknown / inactive / insufficient'),('B','C','charged, normal'),('B','D','charged, known fault'),('B','E','declined'),('C','F','confirmed'),('D','E','refunded'),('E','G','released'),('A','A','retry uncertainty'),('B','B','retry uncertainty'),('C','C','retry uncertainty'),('D','D','retry uncertainty'),('E','E','retry uncertainty')]),
'04-local-transactions':('Local ACID boundaries',{'O':'Orders DB','A':'Insert intent + history','B':'Claim lease + history','C':'Conditional checkpoint + history','I':'Inventory DB','R':'Reserve unique key + row lock + decrement','F':'Confirm OR release once','P':'Payments DB','G':'Charge + ledger','H':'Refund + ledger'},[('O','A','transaction'),('O','B','transaction'),('O','C','transaction'),('I','R','transaction'),('I','F','transaction'),('P','G','transaction'),('P','H','transaction'),('B','R','HTTP outside TX'),('B','G','HTTP outside TX'),('R','C','response'),('G','C','response')]),
'06-data':('Three independently owned logical databases',{'S':'orders.sagas / PK order_key / state + lease','H':'orders.saga_history / FK order_key','P':'inventory.products / PK sku / available >= 0','R':'inventory.reservations / PK order_key','M':'payments.payments / PK order_key','L':'payments.ledger / PK order_key + operation'},[('S','H','local FK'),('P','R','reserve / restore'),('S','R','logical key / HTTP'),('S','M','logical key / HTTP'),('M','L','local FK / unique operation')]),
'07-compensation':('Known business failure paths',{'A':'Inventory reserved','B':'Payment declined','C':'Payment charged','D':'Known fulfillment fault','E':'Refund synthetic payment','F':'Release inventory','G':'Compensated','H':'Uncertain network outcome','I':'Retry same step/key'},[('A','B','no charge'),('A','C','charge'),('C','D','known fault before confirm'),('D','E','refund_pending'),('E','F','release_pending'),('B','F','release_pending'),('F','G','stock restored'),('H','I','never blind compensate')]),
'08-recovery':('Crash window and lease fencing',{'A':'Claim charge_pending / lease token','B':'Payment local commit','C':'Worker crash before checkpoint','D':'Lease expires','E':'New worker claims','F':'Repeat exact charge / existing ledger','G':'Conditional checkpoint','H':'Confirm inventory / completed','X':'Stale worker state write denied'},[('A','B','RPC'),('B','C','SIGKILL'),('C','D','8s max lease'),('D','E','SKIP LOCKED'),('E','F','same key'),('F','G','one charge'),('G','H','continue'),('D','X','expired or replaced token')]),
'09-deployment':('Docker Compose services and loopback ports',{'H':'macOS localhost','W':'web :8080','A':'api :8085','I':'inventory :8086','P':'payment :8087','S':'worker (no host port)','D':'db :5432','V':'pgdata volume'},[('H','W',':3004'),('H','A',':8085'),('H','I',':8086'),('H','P',':8087'),('H','D',':54333'),('W','A','proxy'),('A','D','orders'),('S','D','orders'),('S','I','HTTP'),('S','P','HTTP'),('I','D','inventory'),('P','D','payments'),('D','V','persist')]),
'10-two-phase':('Isolated manual two-phase commit comparison',{'C':'Manual lab coordinator','A':'Temp participant DB A','B':'Temp participant DB B','P':'Both PREPARE / in-doubt locks','D':'Decision','E':'COMMIT PREPARED A+B','F':'ROLLBACK PREPARED on failed vote','G':'90 / 110 after commit'},[('C','A','begin/update'),('C','B','begin/update'),('A','P','prepare'),('B','P','prepare'),('P','D','observe pg_prepared_xacts'),('D','E','commit decision'),('D','F','abort decision'),('E','G','visible balances')])
}
def q(s):return '"'+s.replace('"','\\"')+'"'
for name,(title,nodes,edges) in diagrams.items():
    mer=['flowchart TD']+[f'    {k}["{v}"]' for k,v in nodes.items()]+[f'    {a} -->'+(f'|{label}|' if label else '')+f' {b}' for a,b,label in edges]
    (root/(name+'.mmd')).write_text('\n'.join(mer)+'\n')
    dot=['digraph G {','graph [rankdir=TB,bgcolor="#F2F4FA",pad="0.35",nodesep="0.43",ranksep="0.65",labelloc=t,label='+q(title)+',fontname="Arial",fontsize=22,fontcolor="#27365B"];','node [shape=box,style="rounded,filled",color="#A3B1D1",fillcolor="#FFFFFF",fontname="Arial",fontsize=13,fontcolor="#27365B",margin="0.20,0.14"];','edge [color="#50669B",fontname="Arial",fontsize=10,fontcolor="#4E6084",arrowsize=0.7];']
    for k,v in nodes.items():
        fill='#DAEAE2' if any(x in v.lower() for x in ['completed','postgresql','compensated','ledger','confirmed','released']) else '#FFFFFF'
        dot.append(f'{k} [label={q(v)},fillcolor="{fill}"];')
    for a,b,l in edges:dot.append(f'{a} -> {b} [label={q(l)}];')
    dot.append('}');f=root/(name+'.dot');f.write_text('\n'.join(dot)+'\n');subprocess.run(['dot','-Tsvg',str(f),'-o',str(root/(name+'.svg'))],check=True)
seq='''sequenceDiagram
    participant B as Browser
    participant A as API
    participant D as Orders DB
    participant W as Worker
    participant I as Inventory
    participant P as Payment
    B->>A: POST stable order key
    A->>D: Commit pending + history
    A-->>B: HTTP 202
    W->>D: Claim reserve_pending
    W->>I: Reserve (local transaction)
    I-->>W: Reserved and price
    W->>D: Fenced charge_pending
    W->>P: Charge (local ledger)
    P-->>W: Charged
    W->>D: Fenced confirm_pending
    W->>I: Confirm (local transaction)
    I-->>W: Confirmed
    W->>D: Fenced completed
    B->>A: GET order details
    A-->>B: Completed and participant states
'''
(root/'05-sequence.mmd').write_text(seq)
names=['Browser','API','Orders DB','Worker','Inventory','Payment']
steps=[(0,1,'POST stable key',0),(1,2,'Commit pending + history',0),(1,0,'HTTP 202',1),(3,2,'Claim reserve_pending',0),(3,4,'Reserve (local transaction)',0),(4,3,'Reserved and price',1),(3,2,'Fenced charge_pending',0),(3,5,'Charge (local ledger)',0),(5,3,'Charged',1),(3,2,'Fenced confirm_pending',0),(3,4,'Confirm',0),(4,3,'Confirmed',1),(3,2,'Fenced completed',0),(0,1,'GET order details',0),(1,0,'Completed + participant states',1)]
W=1680;H=950;xs=[140+280*i for i in range(6)]
parts=[f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}"><defs><marker id="arrow" markerWidth="10" markerHeight="8" refX="9" refY="4" orient="auto"><path d="M0 0 L10 4 L0 8 Z" fill="#50669B"/></marker></defs><rect width="{W}" height="{H}" fill="#F2F4FA"/><text x="840" y="36" text-anchor="middle" font-family="Arial" font-size="25" fill="#27365B">Healthy saga sequence: reserve, charge, confirm</text>']
for x,n in zip(xs,names):parts.append(f'<rect x="{x-109}" y="56" width="218" height="42" rx="9" fill="#E0E8F7" stroke="#A3B1D1"/><text x="{x}" y="82" text-anchor="middle" font-family="Arial" font-size="18" fill="#27365B">{n}</text><path d="M{x} 98 V920" stroke="#A4B5CF" stroke-dasharray="5 7"/>')
for i,(a,b,l,dash) in enumerate(steps):
    y=140+i*53;mid=(xs[a]+xs[b])//2;d='stroke-dasharray="6 5"' if dash else ''
    parts.append(f'<line x1="{xs[a]}" y1="{y}" x2="{xs[b]}" y2="{y}" stroke="#50669B" stroke-width="2" {d} marker-end="url(#arrow)"/><rect x="{mid-len(l)*4.3-6}" y="{y-24}" width="{len(l)*8.6+12}" height="23" rx="3" fill="#F2F4FA"/><text x="{mid}" y="{y-8}" text-anchor="middle" font-family="Arial" font-size="16" fill="#27365B">{html.escape(l)}</text>')
parts.append('</svg>');(root/'05-sequence.svg').write_text(''.join(parts))
