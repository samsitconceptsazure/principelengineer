# Actual validation report
Native Linux, Go 1.24.11 and PostgreSQL 16.16. Real loopback TLS listeners, real database and HTTP, not simulated containers.
- Go vet and seven Go tests (race-enabled including separate seeded database) passed. Round robin, first 503 failover, both unavailable, no retry on upstream 401, untrusted CA rejection, auth, real PostgreSQL.
- Generated local CA and separate web/catalog certificates; openssl verified all leaf chains. Correct CA/localhost TLS succeeded; curl rejected IP hostname mismatch. Both native catalog services negotiated TLS 1.3.
- Six authenticated real gateway catalog reads: 3 A, 3 B, each 15 identical products with one attempt. DNS addresses, actual TCP/TLS handshakes, HTTP readiness recorded.
- Actual catalog A process stopped: TCP failed, B served all reads, two-attempt fallback observed. Both stopped: readiness/catalog 503, no invented rows, gateway liveness 200. Both restarted, alternate reads recovered.
- Actual PostgreSQL process stopped: both catalog DNS/TCP/TLS still succeeded, HTTP readiness 503; gateway catalog and readiness 503, health UP. Actual restart restored both and 15 rows.
- Five React/Vitest tests, TypeScript/Vite build passed. Actual Vite dev server proxied gateway and TLS replica data. Go processes terminated gracefully.
- Static YAML, shell, Python, SVG XML and ZIP integrity checks. 
Evidence contains actual output. No private keys or .env shipped.

## Not executed
Docker engine unavailable in generation environment. The Docker Compose build, actual isolated network inspection, DNS service-name resolution in Docker, Docker partition, Nginx ingress HTTPS, Docker container stop/start, macOS-specific Docker Desktop and GitHub Actions runtime, interactive GUI and cleanup were not executed. Native stops and TLS verified independent processes; they do not prove container networking or Nginx config. Runnable scripts and expected outcomes included for learner validation; no invented measurements or cloud deployment.
