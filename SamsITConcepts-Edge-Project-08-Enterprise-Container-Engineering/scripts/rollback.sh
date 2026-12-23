#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; source .env; set +a
baseline="$API_VERSION"
alternate=1.1.0
[[ "$baseline" != "$alternate" ]] || { echo 'Set API_VERSION=1.0.0 in .env for rollback lab'; exit 1; }
restore(){ API_VERSION="$baseline" docker compose up -d --no-deps --wait --wait-timeout 90 api || true; }
trap restore EXIT
export BASELINE_VERSION="$baseline" ALTERNATE_VERSION="$alternate"
PYTHONPATH=scripts python3 - <<'PY'
import os,subprocess
from smoke import recover,item,build
def dc(v,*args):
    subprocess.run(["docker","compose",*args],env=dict(os.environ,API_VERSION=v),check=True)
recover();before=item();base=os.environ["BASELINE_VERSION"];alt=os.environ["ALTERNATE_VERSION"]
assert build()["version"]==base
dc(alt,"build","api")
dc(alt,"up","-d","--no-deps","--wait","--wait-timeout","90","api")
recover()
assert build()["version"]==alt and item()==before
print("PASS: deployed",alt,"and stock/row revision unchanged")
dc(base,"up","-d","--no-deps","--wait","--wait-timeout","90","api")
recover()
assert build()["version"]==base and item()==before
print("PASS: rollback to",base,"and data preserved")
PY
trap - EXIT
