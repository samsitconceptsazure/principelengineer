# Troubleshooting
| Symptom | Diagnose | Recover |
|---|---|---|
| Docker engine absent | docker info | start Docker Desktop |
| Port conflict | lsof -nP -iTCP:3008 -sTCP:LISTEN; also 3449 | stop only conflicting lab |
| OpenSSL addext unsupported | openssl version | use brew install openssl@3 and export its bin PATH |
| Missing cert bind file | ls certs (don't print keys) | make certs then make up |
| TLS expired/close expiry | openssl x509 -in certs/web.crt -noout -dates | stop lab; rotate local certs then up |
| TLS IP SAN failure | openssl x509 -ext subjectAltName | use https://localhost:3449 and correct CA, never disable verification |
| Browser TLS warning | CA not browser-trusted | HTTP loopback dashboard, curl --cacert for TLS tests |
| DNS resolution failure | probes; inspect correct network; scoped nslookup | restore service/network membership, not hardcoded IP |
| TCP refused/timeout | nc correct service name/port | verify listener, container state and network |
| TLS handshake failed | openssl s_client correct SNI and CA | verify identity, chain, expiration, cert paths |
| HTTP 401 | bearer token scope | correct API_TOKEN, distinct INTERNAL_TOKEN |
| HTTP 502 in gateway response | non-eligible upstream status or proxy issue | check attempts/logs and auth |
| HTTP 503 with one replica down | other replica/DB may also be unready | probes both; restore at least one |
| DNS/TCP/TLS pass but HTTP 503 | DB/schema readiness failure | docker compose logs db; start db; inspect SQL |
| Proxy 502/504 | gateway down / stale DNS during recreate | start gateway; wait short resolver validity; inspect front network |
| Partition interruption | catalog-a missing services membership | docker compose up -d --no-deps --force-recreate --wait catalog-a |
| DB password changed on existing volume | DB auth logs | original password or disposable lab purge |
| CI pull/build fails | docker compose logs, build output | check internet, supported Docker/BuildKit; do not expose secrets |
| Host can’t reach DB/catalog directly | inspect published ports | expected, use scoped debug container and db exec |
| Outage script interrupted | docker compose ps | start db both catalogs gateway web, make validate |

## Incident flow
Confirm browser/proxy symptoms, health and request ID. Compare probes: DNS -> TCP -> TLS -> HTTP -> DB. Check actual network membership and ports, not host assumptions. Identify whether one replica or both affected. Restore only relevant dependency/membership; verify both ready and alternating identical catalog. Capture timeline/logs, mitigation, prevention and owner. Never change host routing/firewall or install global CA merely to make a local lab work.
