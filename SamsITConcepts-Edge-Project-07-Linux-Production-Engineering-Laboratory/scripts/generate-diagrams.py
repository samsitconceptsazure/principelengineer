#!/usr/bin/env python3
"""Create editable Mermaid and Graphviz source plus rendered SVG. Requires dot."""
from pathlib import Path
import subprocess
ROOT=Path(__file__).resolve().parents[1]/"docs"/"diagrams"
ROOT.mkdir(exist_ok=True)
DIAGRAMS=[
("01-architecture","Retail Linux production engineering lab",[
("Browser on macOS","React / Nginx :3006","HTTP"),("React / Nginx :3006","Go API Linux :8087","same-origin proxy"),("Go API Linux :8087","PostgreSQL :54335","pgx SQL via :5432"),("Go API Linux :8087","procfs / cgroups / statfs","read"),("Go API Linux :8087","JSON logs","stdout"),("PostgreSQL :54335","Named pgdata","persist")]),
("02-container-boundaries","macOS, Linux VM and namespaces",[
("macOS host","Docker Desktop Linux VM","virtualization"),("Docker Desktop Linux VM","API namespace","container"),("Docker Desktop Linux VM","DB namespace","container"),("Docker Desktop Linux VM","Web namespace","container"),("API namespace","API cgroup","CPU / RAM / PIDs"),("API namespace","non-root UID 10001","permissions"),("Web namespace","API namespace","Compose network"),("API namespace","DB namespace","Compose network")]),
("03-process-lifecycle","Owned process lifecycle and signals",[
("Start child","Runnable or sleeping","schedule"),("Runnable or sleeping","Stopped T","SIGSTOP"),("Stopped T","Runnable or sleeping","SIGCONT"),("Runnable or sleeping","Graceful termination","SIGTERM"),("Graceful termination","Exited / reaped","wait"),("Go HTTP server","Shutdown context 5s","SIGTERM"),("Shutdown context 5s","Clean exit","drain")]),
("04-cpu","CPU and scheduling diagnosis",[
("CPU workload CLI","One busy goroutine","hash loop"),("One busy goroutine","Linux scheduler","run"),("Linux scheduler","Cgroup CPU quota","account"),("Cgroup CPU quota","Throttle when quota exhausted","limit"),("Cgroup CPU quota","cpu.stat","measure"),("Linux scheduler","ps / top / uptime","inspect"),("cpu.stat","UI cumulative CPU usage","snapshot")]),
("05-memory","Memory accounting boundaries",[
("Go API","HeapAlloc","Go runtime"),("Go API","Process RSS","proc status"),("Memory CLI","64 MiB touched pages","separate process"),("64 MiB touched pages","Child RSS","proc status"),("Process RSS","Cgroup memory.current","group accounting"),("Child RSS","Cgroup memory.current","group accounting"),("Cgroup memory.current","memory.max","quota"),("Linux VM","proc meminfo / free","VM scope")]),
("06-storage","Filesystem and data paths",[
("Disk CLI","Unique temp directory","mkdtemp"),("Unique temp directory","16 MiB file","write"),("16 MiB file","fsync","sync"),("fsync","Remove file and own directory","exit"),("Go API","statfs temp filesystem","inspect"),("DB service","Named volume","persistent data"),("Named volume","products table","seed SQL")]),
("07-network","Browser to PostgreSQL diagnosis",[
("Browser :3006","Nginx","HTTP"),("Nginx","Go API :8087","proxy"),("Go API :8087","Compose DNS db","getent"),("Compose DNS db","DB TCP :5432","nc / socket"),("DB TCP :5432","SQL query","pgx"),("SQL query","12 rows","success"),("DB TCP :5432","Timeout or refusal","failure")]),
("08-health","Health semantics under dependency outage",[
("GET healthz","Process alive 200","own status"),("GET readyz","Query products","1s context"),("Query products","Ready 200","success"),("Query products","503 unready","failure"),("GET catalog","Query products","2s context"),("Query products","Real product rows","success"),("Query products","503 catalog unavailable","failure")]),
("09-incident","Actual outage and restore lab",[
("Baseline 12 products","Stop DB","fault"),("Stop DB","Liveness 200","API alive"),("Stop DB","Readiness and catalog 503","dependency failed"),("Readiness and catalog 503","Start DB","restore"),("Start DB","Poll readiness","recovery"),("Poll readiness","12 rows restored","verify"),("12 rows restored","Stop API","SIGTERM"),("Stop API","Start API / verify","graceful restart")]),
("10-observability","Evidence and measurement scope",[
("Linux kernel","procfs","read"),("Cgroup v2","CPU / memory counters","read or null"),("Go runtime","heap / goroutines / PID","snapshot"),("Filesystem","statfs","measure"),("Network","RX and TX","proc net dev"),("procfs","Authenticated system API","aggregate"),("CPU / memory counters","Authenticated system API","aggregate"),("heap / goroutines / PID","Authenticated system API","aggregate"),("statfs","Authenticated system API","aggregate"),("RX and TX","Authenticated system API","aggregate"),("Authenticated system API","React dashboard","display")])
]
def quote(s):return '"'+s.replace('"','\\"')+'"'
for name,title,edges in DIAGRAMS:
    nodes={}
    for a,b,l in edges:
        for n in [a,b]:nodes.setdefault(n,"N"+str(len(nodes)))
    mer=["flowchart TD"]+[f'{v}["{k}"]' for k,v in nodes.items()]+[f"{nodes[a]} -->|{l}| {nodes[b]}" for a,b,l in edges]
    dot=["digraph G {",'graph [bgcolor="#F1F6FA",pad="0.4",labelloc=t,fontsize=23,fontname="Arial",fontcolor="#173950",label='+quote(title)+'];','node [shape=box,style="rounded,filled",fillcolor="#DFEEF6",color="#7C9EB5",fontname="Arial",fontsize=13,margin=".18,.12"];','edge [fontname="Arial",fontsize=11,color="#52758D",fontcolor="#36596E"];']+[f'{v} [label={quote(k)}];' for k,v in nodes.items()]+[f'{nodes[a]} -> {nodes[b]} [label={quote(l)}];' for a,b,l in edges]+["}"]
    (ROOT/(name+".mmd")).write_text("\n".join(mer)+"\n")
    (ROOT/(name+".dot")).write_text("\n".join(dot)+"\n")
    subprocess.run(["dot","-Tsvg",str(ROOT/(name+".dot")),"-o",str(ROOT/(name+".svg"))],check=True)
