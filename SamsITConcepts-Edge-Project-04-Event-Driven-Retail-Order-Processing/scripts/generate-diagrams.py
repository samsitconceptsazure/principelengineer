#!/usr/bin/env python3
"""Render architecture diagrams: Mermaid + Graphviz SVG, sequence SVG."""
from pathlib import Path
import subprocess,html
root=Path(__file__).resolve().parents[1]/'docs'/'diagrams';root.mkdir(exist_ok=True)
diagrams={
'01-business':('Retail order journey',{'A':'Retail POS / browser','B':'Submit stable key','C':'Accepted / queued','D':'Async order worker','E':'Completed / stock deducted','F':'Rejected / no deduction','G':'Failed / DLQ','H':'Correct root cause + replay'},[('A','B',''),('B','C','HTTP 202'),('C','D','durable message'),('D','E','valid stock'),('D','F','business rejection'),('D','G','retry exhausted'),('G','H','operator'),('H','C','new generation')]),
'02-architecture':('Event-driven retail platform',{'W':'React / Nginx :3003','A':'Go REST API :8084','D':'PostgreSQL / orders + outbox + inbox + stock','P':'Go outbox publisher','N':'NATS JetStream / RETAIL_EVENTS','C':'Go durable order worker','L':'Dead letters + terminal event outbox'},[('W','A','REST JSON'),('A','D','atomic intent + outbox'),('P','D','claim / mark published'),('P','N','publish + broker ACK'),('N','C','pull / explicit ACK'),('C','D','atomic stock + order + inbox'),('C','L','failure or result'),('L','D','durable records')]),
'03-topology':('Subjects and durable consumer',{'P':'Outbox publisher','S':'RETAIL_EVENTS / file stream / 7 days','C':'retail.order.created','R':'retail.order.completed','J':'retail.order.rejected','F':'retail.order.failed','D':'retail.order.dlq','W':'RETAIL_ORDER_WORKER / durable pull'},[('P','S','Nats-Msg-Id'),('S','C','subject'),('S','R','subject'),('S','J','subject'),('S','F','subject'),('S','D','subject'),('C','W','filtered created only')]),
'04-outbox':('Transactional outbox and publish boundary',{'A':'POST intent','T':'SQL transaction','O':'orders / queued','B':'outbox / pending','P':'Publisher claims row','N':'JetStream pub ACK','M':'Mark published_at + commit','R':'Rollback / retry stable event ID'},[('A','T',''),('T','O','insert'),('T','B','insert same commit'),('B','P','FOR UPDATE SKIP LOCKED'),('P','N','bounded publish'),('N','M','acknowledged'),('N','R','failure / ACK gap'),('R','P','same event ID')]),
'06-data':('Database invariants',{'P':'products / PK sku / available >= 0','O':'orders / PK order_key / unique current_event_id','B':'outbox / PK event_id / published_at','I':'inbox / PK event_id / outcome','D':'dead_letters / PK dead_id','T':'Consumer transaction'},[('O','B','intent + result events'),('O','I','FK order_key'),('T','P','lock / decrement'),('T','O','lock / terminal'),('T','I','unique dedup'),('T','B','output'),('T','D','exhausted retry')]),
'07-retry':('Delivery, acknowledgement and retry',{'N':'Durable created event','V':'Validate envelope and match intent','I':'Check inbox','T':'Atomic processing','A':'Commit then ACK','R':'NAK delayed / retry','F':'Retry budget exhausted / failed + DLQ','Q':'Quarantine invalid envelope'},[('N','V','pull'),('V','Q','invalid'),('V','I','valid'),('I','A','duplicate'),('I','T','new'),('T','A','terminal success/rejection'),('T','R','temporary failure'),('R','N','redeliver'),('R','F','application budget exhausted'),('F','A','durable DLQ commit'),('Q','A','durable quarantine commit')]),
'08-security':('Local trust boundaries',{'B':'Browser / token in memory','A':'HTTP API / bearer auth','D':'Postgres / local owner','P':'Publisher','N':'Plaintext NATS local bridge','W':'Worker / validate event & DB intent','X':'Invalid HTTP auth','Q':'Invalid message','R':'401 / reject','L':'Quarantine / DLQ'},[('B','A','same origin'),('A','D','parameterized SQL'),('P','D','outbox'),('P','N','local publish'),('N','W','local pull'),('W','D','transaction'),('X','A',''),('A','R','401'),('Q','W',''),('W','L','quarantine')]),
'09-deployment':('Docker Compose processes and persistence',{'H':'Mac localhost','WEB':'web :8080','API':'api :8084','DB':'db :5432','N':'nats :4222 / monitor 8222','P':'publisher','W':'worker','PV':'pgdata volume','NV':'natsdata volume'},[('H','WEB',':3003'),('H','API',':8084'),('H','DB',':54332'),('H','N',':4222 / :8222'),('WEB','API','proxy'),('API','DB','SQL'),('P','DB','poll'),('P','N','pub'),('W','N','pull'),('W','DB','SQL'),('DB','PV','persist'),('N','NV','persist')]),
'10-recovery':('Outage recovery and corrected replay',{'A':'Order queued / outbox pending','B':'Broker unavailable','C':'Broker restored','D':'Created event published','E':'Worker unavailable','F':'Worker restored / drains','G':'Completed','H':'Failed / DLQ','I':'Repair fault + POST replay','J':'New generation + event ID'},[('A','B','publish fails'),('B','C','restart same storage'),('C','D','retry same ID'),('D','E','consumer stopped'),('E','F','restart durable'),('D','F','normal'),('F','G','success'),('F','H','retry exhausted'),('H','I','operator'),('I','J','atomic'),('J','A','new event')])
}
def q(s):return '"'+s.replace('"','\\"')+'"'
for name,(title,nodes,edges) in diagrams.items():
    lines=['flowchart TD']+[f'    {k}["{v}"]' for k,v in nodes.items()]+[f'    {a} -->'+(f'|{label}|' if label else '')+f' {b}' for a,b,label in edges]
    (root/(name+'.mmd')).write_text('\n'.join(lines)+'\n')
    dot=['digraph G {','graph [rankdir=TB, bgcolor="#F1F5F8", pad="0.35", nodesep="0.43", ranksep="0.62", labelloc=t, label='+q(title)+', fontname="Arial", fontsize=22, fontcolor="#16354D"];','node [shape=box, style="rounded,filled", color="#8CA9B7", fillcolor="#FFFFFF", fontname="Arial", fontsize=13, fontcolor="#16354D", margin="0.21,0.14"];','edge [color="#267B83",fontname="Arial",fontsize=10,fontcolor="#345B70",arrowsize=0.7];']
    for k,v in nodes.items():
        color='#D9EDE9' if any(x in v.lower() for x in ['postgres','jetstream','completed','volume','ack']) else '#FFFFFF'
        dot.append(f'{k} [label={q(v)},fillcolor="{color}"];')
    for a,b,l in edges:dot.append(f'{a} -> {b} [label={q(l)}];')
    dot.append('}');f=root/(name+'.dot');f.write_text('\n'.join(dot)+'\n');subprocess.run(['dot','-Tsvg',str(f),'-o',str(root/(name+'.svg'))],check=True)
seq='''sequenceDiagram
    participant B as Browser
    participant A as API
    participant D as PostgreSQL
    participant P as Publisher
    participant N as JetStream
    participant W as Worker
    B->>A: POST stable order key
    A->>D: Commit queued order and outbox
    D-->>A: Durable order
    A-->>B: HTTP 202 queued
    P->>D: Claim pending outbox
    P->>N: Publish created event
    N-->>P: Broker pub ACK
    P->>D: Mark published and commit
    W->>N: Pull durable message
    N-->>W: Deliver event
    W->>D: Commit inbox, inventory, order, output
    W-->>N: ACK after commit
    B->>A: GET order by stable key
    A->>D: Read state
    D-->>A: Completed or rejected or failed
    A-->>B: HTTP 200 order state
'''
(root/'05-sequence.mmd').write_text(seq)
names=['Browser','API','PostgreSQL','Publisher','JetStream','Worker']
steps=[(0,1,'POST stable key',0),(1,2,'Commit order + outbox',0),(2,1,'Durable order',1),(1,0,'HTTP 202 queued',1),(3,2,'Claim pending outbox',0),(3,4,'Publish created event',0),(4,3,'Broker pub ACK',1),(3,2,'Mark published + commit',0),(5,4,'Pull durable message',0),(4,5,'Deliver event',1),(5,2,'Commit inbox, stock, order, output',0),(5,4,'ACK after commit',1),(0,1,'GET stable key',0),(1,2,'Read state',0),(2,1,'Terminal state',1),(1,0,'HTTP 200 order state',1)]
W=1680;H=1000;xs=[140+280*i for i in range(6)]
parts=[f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}"><defs><marker id="arrow" markerWidth="10" markerHeight="8" refX="9" refY="4" orient="auto"><path d="M0 0 L10 4 L0 8 Z" fill="#267B83"/></marker></defs><rect width="{W}" height="{H}" fill="#F1F5F8"/><text x="840" y="36" text-anchor="middle" font-family="Arial" font-size="25" fill="#16354D">Durable acceptance, asynchronous processing and commit-before-ACK</text>']
for x,n in zip(xs,names):parts.append(f'<rect x="{x-112}" y="56" width="224" height="42" rx="9" fill="#D9EDE9" stroke="#8CA9B7"/><text x="{x}" y="82" text-anchor="middle" font-family="Arial" font-size="18" fill="#16354D">{n}</text><path d="M{x} 98 V970" stroke="#A4B9C1" stroke-dasharray="5 7"/>')
for i,(a,b,l,dash) in enumerate(steps):
    y=140+i*53;mid=(xs[a]+xs[b])//2;d='stroke-dasharray="6 5"' if dash else ''
    parts.append(f'<line x1="{xs[a]}" y1="{y}" x2="{xs[b]}" y2="{y}" stroke="#267B83" stroke-width="2" {d} marker-end="url(#arrow)"/><rect x="{mid-len(l)*4.3-6}" y="{y-24}" width="{len(l)*8.6+12}" height="23" rx="3" fill="#F1F5F8"/><text x="{mid}" y="{y-8}" text-anchor="middle" font-family="Arial" font-size="16" fill="#16354D">{html.escape(l)}</text>')
parts.append('</svg>');(root/'05-sequence.svg').write_text(''.join(parts))
