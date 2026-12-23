#!/usr/bin/env bash
# Local-only CA and individual server certificates. Never install globally or commit keys.
set -euo pipefail
cd "$(dirname "$0")/.."
dir="${CERT_DIR:-$PWD/certs}"
umask 077
mkdir -p "$dir";chmod 700 "$dir"
if [[ -e "$dir/ca.crt" && "${1:-}" != --rotate ]];then
 for n in web catalog-a catalog-b;do
  [[ -s "$dir/$n.key" && -s "$dir/$n.crt" ]] || { echo 'Incomplete certificates. Stop lab and run scripts/certs.sh --rotate';exit 1; }
  openssl verify -CAfile "$dir/ca.crt" "$dir/$n.crt"
  openssl x509 -checkend 3600 -noout -in "$dir/$n.crt" || { echo 'Certificate expiring; stop stack and rotate';exit 1; }
 done
 exit 0
fi
openssl req -x509 -newkey rsa:2048 -nodes -sha256 -days 30 -subj '/CN=SamsITConcepts P09 Local Lab CA' -keyout "$dir/ca.key" -out "$dir/ca.crt" -addext 'basicConstraints=critical,CA:TRUE' -addext 'keyUsage=critical,keyCertSign,cRLSign' >/dev/null 2>&1
for n in web catalog-a catalog-b;do
 san="DNS:localhost";[[ "$n" == web ]] || san="DNS:$n,DNS:localhost"
 openssl req -new -newkey rsa:2048 -nodes -sha256 -subj "/CN=$n" -keyout "$dir/$n.key" -out "$dir/$n.csr" >/dev/null 2>&1
 printf 'basicConstraints=critical,CA:FALSE\nkeyUsage=critical,digitalSignature,keyEncipherment\nextendedKeyUsage=serverAuth\nsubjectAltName=%s\n' "$san" >"$dir/$n.ext"
 openssl x509 -req -in "$dir/$n.csr" -CA "$dir/ca.crt" -CAkey "$dir/ca.key" -CAcreateserial -days 14 -sha256 -extfile "$dir/$n.ext" -out "$dir/$n.crt" >/dev/null 2>&1
 # Public certs and leaf keys individually readable by non-root containers; parent stays 0700.
 chmod 644 "$dir/$n.crt" "$dir/$n.key"
 rm -f "$dir/$n.csr" "$dir/$n.ext"
 openssl verify -CAfile "$dir/ca.crt" "$dir/$n.crt"
done
chmod 644 "$dir/ca.crt"
chmod 600 "$dir/ca.key"
echo 'Local CA generated. CA private key stays on host; leaf cert/key files mounted read-only.'
