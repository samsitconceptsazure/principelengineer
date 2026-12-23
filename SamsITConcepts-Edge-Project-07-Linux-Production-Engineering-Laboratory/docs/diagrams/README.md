# Diagrams
Each SVG is rendered from source; Mermaid and Graphviz editable versions included.
1. [System architecture](01-architecture.svg)
2. [Container isolation](02-container-boundaries.svg)
3. [Process lifecycle](03-process-lifecycle.svg)
4. [CPU scheduling](04-cpu.svg)
5. [Memory accounting](05-memory.svg)
6. [Storage](06-storage.svg)
7. [Networking](07-network.svg)
8. [Health semantics](08-health.svg)
9. [Incident/recovery](09-incident.svg)
10. [Observability](10-observability.svg)

To regenerate SVGs on macOS: brew install graphviz; python3 scripts/generate-diagrams.py from root.
