# Architecture diagrams
Every diagram is supplied as Mermaid (.mmd) and rendered SVG (.svg). No DOT files.
1. [Retail business flow](01-business.svg)
2. [System architecture](02-architecture.svg)
3. [Multi-stage build](03-image-pipeline.svg)
4. [Layer cache](04-layer-cache.svg)
5. [Container security](05-security.svg)
6. [Compose network](06-network.svg)
7. [Persistent storage](07-storage.svg)
8. [Health and outages](08-health.svg)
9. [Release and rollback](09-release-rollback.svg)
10. [GitHub Actions CI](10-ci.svg)

To regenerate SVGs locally: brew install graphviz; python3 scripts/generate-diagrams.py. Graphviz input is generated in memory, not saved in .dot files.
