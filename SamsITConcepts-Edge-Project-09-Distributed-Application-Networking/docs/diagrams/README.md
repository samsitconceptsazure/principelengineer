# Architecture diagrams
Ten diagrams in Mermaid (.mmd) and rendered SVG (.svg), no DOT files.
1. [Business flow](01-business.svg)
2. [Architecture](02-architecture.svg)
3. [Network zones](03-network-zones.svg)
4. [DNS/TCP](04-dns-tcp.svg)
5. [TLS](05-tls.svg)
6. [L7 routing](06-l7-routing.svg)
7. [Probe phases](07-phase-probe.svg)
8. [Network partition](08-partition.svg)
9. [Database outage](09-db-outage.svg)
10. [CI](10-ci.svg)

Regenerate with brew install graphviz and python3 scripts/generate-diagrams.py. Graph source held in memory.
