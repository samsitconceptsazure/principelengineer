#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
suffix="$(date +%s)_$$"
a="twopc_a_$suffix";b="twopc_b_$suffix";g1="lab05_a_$suffix";g2="lab05_b_$suffix"
psql_db(){ docker compose exec -T db psql -v ON_ERROR_STOP=1 -U retail -d "$1" "${@:2}"; }
cleanup(){
 psql_db "$a" -c "ROLLBACK PREPARED '$g1';" >/dev/null 2>&1||true
 psql_db "$b" -c "ROLLBACK PREPARED '$g2';" >/dev/null 2>&1||true
 docker compose exec -T db dropdb --if-exists -U retail "$a" >/dev/null 2>&1||true
 docker compose exec -T db dropdb --if-exists -U retail "$b" >/dev/null 2>&1||true
}
trap cleanup EXIT
docker compose exec -T db createdb -U retail "$a"
docker compose exec -T db createdb -U retail "$b"
for db in "$a" "$b";do psql_db "$db" -c "CREATE TABLE balance_lab(value int NOT NULL); INSERT INTO balance_lab VALUES(100);";done
# Coordinator prepares both participants, then observes in-doubt state.
psql_db "$a" -c "BEGIN;UPDATE balance_lab SET value=value-10;PREPARE TRANSACTION '$g1';"
psql_db "$b" -c "BEGIN;UPDATE balance_lab SET value=value+10;PREPARE TRANSACTION '$g2';"
psql_db postgres -c "SELECT gid,database FROM pg_prepared_xacts WHERE gid IN('$g1','$g2');"
[[ "$(psql_db "$a" -At -c 'SELECT value FROM balance_lab;')" == 100 ]]
[[ "$(psql_db "$b" -At -c 'SELECT value FROM balance_lab;')" == 100 ]]
psql_db "$a" -c "COMMIT PREPARED '$g1';"
psql_db "$b" -c "COMMIT PREPARED '$g2';"
[[ "$(psql_db "$a" -At -c 'SELECT value FROM balance_lab;')" == 90 ]]
[[ "$(psql_db "$b" -At -c 'SELECT value FROM balance_lab;')" == 110 ]]
# Simulate failed vote: prepare A, decide abort, rollback prepared A.
psql_db "$a" -c "BEGIN;UPDATE balance_lab SET value=value-20;PREPARE TRANSACTION '$g1';"
psql_db "$a" -c "ROLLBACK PREPARED '$g1';"
[[ "$(psql_db "$a" -At -c 'SELECT value FROM balance_lab;')" == 90 ]]
[[ "$(psql_db "$b" -At -c 'SELECT value FROM balance_lab;')" == 110 ]]
echo "PASS: isolated PostgreSQL prepare/commit across two DBs and rollback after failed vote. No saga data touched."
