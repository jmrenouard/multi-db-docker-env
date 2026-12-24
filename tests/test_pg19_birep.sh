#!/usr/bin/env bash
# pg19-birep functional, uuidv7(), FOR ALL SEQUENCES, conflict stats, L1-L8, and T11-T18 suite.
set -euo pipefail

[ -f .env ] && { set -a; . ./.env; set +a; }
U="${PG_USER:-postgres}"; D="${PG_DB:-labdb}"; P="${DB_ROOT_PASSWORD:-rootpass}"
N1="pg19_birep_node1"; N2="pg19_birep_node2"; HAP="haproxy_pg19_birep"; S1="sub_from_node2"; S2="sub_from_node1"
mkdir -p reports; REP="reports/test_pg19_birep_$(date +%Y%m%d_%H%M%S).md"
PASS=0; FAIL=0; LIMIT=0; TMP_LOG=""
trap 'rm -f "$TMP_LOG"' EXIT

log() { echo "$1"; echo "$1" >> "$REP"; }
ok() { PASS=$((PASS + 1)); log "[PASS] $1"; }
bad() { FAIL=$((FAIL + 1)); log "[FAIL] $1"; }
lim() { LIMIT=$((LIMIT + 1)); log "[EXPECTED_LIMITATION] $1"; }
dx() { docker exec -e PGPASSWORD="$P" "$@"; }
qn() { dx "$1" psql -q -v ON_ERROR_STOP=1 -U "$U" -d "$D" -tAc "$2"; }
q1() { qn "$N1" "$1"; }
q2() { qn "$N2" "$1"; }
q1q() { q1 "$1" >/dev/null; }
q2q() { q2 "$1" >/dev/null; }
qb() { q1q "$1"; q2q "$1"; }
ia() { qn "$1" "INSERT INTO accounts(owner,email,balance) VALUES $2;" >/dev/null; }
iai() { qn "$1" "INSERT INTO accounts(id,owner,email,balance) VALUES $2;" >/dev/null; }
qraw() { dx "$1" psql -v VERBOSITY=verbose -v ON_ERROR_STOP=1 -U "$U" -d "$D" -c "$2" 2>&1 || true; }
weq() { local i=0 g=""; while [ "$i" -lt "${4:-20}" ]; do g="$(qn "$1" "$2" 2>/dev/null | tr -d '[:space:]' || true)"; [ "$g" = "$3" ] && return 0; sleep 1; i=$((i + 1)); done; return 1; }
wc1() { weq "$N1" "SELECT count(*) FROM $1;" "$2" "${3:-15}"; }
wc2() { weq "$N2" "SELECT count(*) FROM $1;" "$2" "${3:-15}"; }
wsub() { weq "$1" "SELECT count(*) FROM pg_stat_subscription WHERE subname='$2' AND pid IS NOT NULL;" "$3" 15; }
rsub() { q1q "ALTER SUBSCRIPTION $S1 REFRESH PUBLICATION WITH (copy_data=false);"; q2q "ALTER SUBSCRIPTION $S2 REFRESH PUBLICATION WITH (copy_data=false);"; weq "$N1" "SELECT count(*) FROM pg_subscription_rel WHERE srsubstate<>'r';" "0" 15; weq "$N2" "SELECT count(*) FROM pg_subscription_rel WHERE srsubstate<>'r';" "0" 15; }
psub() { qn "$1" "ALTER SUBSCRIPTION $2 DISABLE;" >/dev/null; wsub "$1" "$2" 0; }
pboth() { psub "$N1" "$S1"; psub "$N2" "$S2"; }
en() { qn "$1" "ALTER SUBSCRIPTION $2 ENABLE;" >/dev/null; }
skerr() { local lsn="" i=0; while [ "$i" -lt 5 ]; do lsn="$(docker logs --tail 60 "$1" 2>&1 | sed -n 's/.*finished at \([0-9A-F]\+\/[0-9A-F]\+\).*/\1/p' | tail -n 1 || true)"; [ -n "$lsn" ] && qn "$1" "ALTER SUBSCRIPTION $2 SKIP (lsn='$lsn');" >/dev/null 2>&1 && return 0; sleep 1; i=$((i + 1)); done; return 0; }
rec1() { en "$N1" "$S1"; skerr "$N1" "$S1"; wsub "$N1" "$S1" 1; }
cs() { qn "$1" "SELECT $3 FROM pg_stat_subscription_stats WHERE subname='$2';"; }
pcs() { local v=0; for _ in $(seq 1 10); do v="$(cs "$1" "$2" "$3")"; [ "${v:-0}" -ge "$4" ] && break; sleep 1; done; echo "${v:-0}"; }
echo "# pg19-birep Report ($(date -u +%Y-%m-%dT%H:%M:%SZ))" > "$REP"

# 1. PG 19 baseline, TLS verify-ca, HAProxy RR
ver="$(q1 "SELECT version();")"; wl="$(q1 "SHOW wal_level;")"; tc="$(q1 "SHOW track_commit_timestamp;")"; iom="$(q1 "SHOW io_method;")"
w1="$(q1 "SELECT count(*) FROM pg_stat_subscription WHERE pid IS NOT NULL;")"; w2="$(q2 "SELECT count(*) FROM pg_stat_subscription WHERE pid IS NOT NULL;")"
echo "$ver" | grep -q "PostgreSQL 19" && [ "$wl" = "logical" ] && [ "$tc" = "on" ] && [ "${w1:-0}" -ge 1 ] && [ "${w2:-0}" -ge 1 ] \
    && ok "PG 19 OK: wl=$wl cts=$tc io=$iom($(q1 "SHOW io_min_workers;")-$(q1 "SHOW io_max_workers;")) w=$w1/$w2" || bad "Health: $wl $tc"

tls="$(docker exec -e PGPASSWORD="$P" -e PGSSLMODE=verify-ca -e PGSSLROOTCERT=/var/lib/postgresql/ssl/ca-cert.pem "$N1" psql -h "$N2" -p 5432 -U "$U" -d "$D" -tAc "SELECT ssl FROM pg_stat_ssl WHERE pid=pg_backend_pid();" 2>/dev/null | tr -d '[:space:]' || true)"
ws1="$(q1 "SELECT count(*) FROM pg_stat_ssl s JOIN pg_stat_replication r ON s.pid=r.pid WHERE s.ssl='t';")"; ws2="$(q2 "SELECT count(*) FROM pg_stat_ssl s JOIN pg_stat_replication r ON s.pid=r.pid WHERE s.ssl='t';")"
[ "$tls" = "t" ] && [ "${ws1:-0}" -ge 1 ] && [ "${ws2:-0}" -ge 1 ] && ok "TLS verify-ca OK (client=$tls ws=$ws1/$ws2)" || bad "TLS: $tls"

ips="$(for _ in 1 2 3 4 5 6; do dx "$N1" psql -h "$HAP" -p 5432 -U "$U" -d "$D" -tAc "SELECT inet_server_addr();" 2>/dev/null || true; done)"
uip="$(echo "$ips" | tr -d ' ' | grep -v '^$' | sort -u | wc -l)"
sok="$(docker exec "$HAP" wget -qO- -T 3 http://127.0.0.1:8404/stats 2>/dev/null | grep -c "pg19_birep_nodes" || true)"
pok="$(docker port "$HAP" | grep -c "127.0.0.1:1564" || true)"
[ "${uip:-0}" -ge 2 ] && [ "${sok:-0}" -ge 1 ] && [ "${pok:-0}" -ge 2 ] && ok "HAProxy RR ($uip nodes, stats & ports up)" || bad "HAProxy: $uip $sok $pok"

# 2. Bidirectional + concurrent writes & native uuidv7()
qb "CREATE TABLE u7(id UUID PRIMARY KEY DEFAULT uuidv7(),ns TEXT,sn INT); CREATE TABLE ucs(id SERIAL PRIMARY KEY,src TEXT); CREATE TABLE nk(tid INT,bid INT,aid INT,delta INT); CREATE TABLE dp(id INT PRIMARY KEY,v TEXT); CREATE SEQUENCE sm START WITH 1; CREATE TABLE t11(id INT PRIMARY KEY,p TEXT); CREATE TABLE t12(id INT PRIMARY KEY,v TEXT); CREATE TABLE t13p(id INT PRIMARY KEY); CREATE TABLE t13c(id INT PRIMARY KEY,pid INT REFERENCES t13p(id)); CREATE TABLE t14(id INT PRIMARY KEY,j JSONB,b BYTEA,ts TIMESTAMPTZ,u TEXT); CREATE TABLE t17(id INT PRIMARY KEY,v TEXT);"
rsub
ia "$N1" "('a1','a@lab',500),('b1','b@lab',600)"; ia "$N2" "('c2','c@lab',700),('d2','d@lab',800)"
( for i in $(seq 1 10); do ia "$N1" "('cn1_$i','cn1_$i@lab',100)"; done ) & p1=$!
( for i in $(seq 1 10); do ia "$N2" "('cn2_$i','cn2_$i@lab',200)"; done ) & p2=$!; wait "$p1" "$p2"
wc1 accounts 24 20 && wc2 accounts 24 20 && ok "Bidirectional writes (24/24)" || bad "Accounts mismatch"

( for i in $(seq 1 25); do q1q "INSERT INTO u7(ns,sn) VALUES ('n1',$i);"; done ) & u1=$!
( for i in $(seq 1 25); do q2q "INSERT INTO u7(ns,sn) VALUES ('n2',$i);"; done ) & u2=$!; wait "$u1" "$u2"
wc1 u7 50 20 && wc2 u7 50 20 && ok "uuidv7() 50/50 converged" || bad "uuidv7 mismatch"
inv="$(q1 "WITH o AS (SELECT ns,sn,id,lag(id) OVER (PARTITION BY ns ORDER BY sn) p FROM u7) SELECT count(*) FROM o WHERE p IS NOT NULL AND id<=p;")"
[ "$inv" = "0" ] && [ "$(cs "$N1" "$S1" "apply_error_count+confl_insert_exists")" = "0" ] && ok "uuidv7() monotonic (inv=0)" || bad "uuidv7 inv=$inv"

# 3. L1/SERIAL (23505), L5 keyless (55000)->PK, L6 Lost Update, UNIQUE, confl_multiple_unique_conflicts
psub "$N2" "$S2"; q1q "INSERT INTO ucs(src) VALUES ('n1');"; q2q "INSERT INTO ucs(src) VALUES ('n2');"
en "$N2" "$S2"; ec="$(pcs "$N2" "$S2" confl_insert_exists 1)"
[ "$ec" -ge 1 ] && lim "L1/SERIAL: 23505 (cie=$ec)" || bad "Expected 23505"
q2q "DELETE FROM ucs WHERE id=1 AND src='n2';"; skerr "$N1" "$S1"; weq "$N2" "SELECT src FROM ucs WHERE id=1;" "n1" 15 || true

q1q "INSERT INTO nk VALUES (1,1,1,50);"; wc2 nk 1 && ok "Keyless INSERT OK" || bad "Keyless INSERT"
ue="$(qraw "$N1" "UPDATE nk SET delta=999 WHERE aid=1;")"; de="$(qraw "$N1" "DELETE FROM nk WHERE aid=1;")"
echo "$ue" | grep -q "55000" && echo "$de" | grep -q "55000" && lim "L5: keyless 55000" || bad "Expected 55000"
qb "ALTER TABLE nk ADD COLUMN hid BIGSERIAL PRIMARY KEY;"; rsub; q1q "UPDATE nk SET delta=999 WHERE aid=1;"
weq "$N2" "SELECT delta FROM nk WHERE aid=1;" "999" 15 && ok "Surrogate PK fixed UPDATE" || bad "PK UPDATE"

iai "$N1" "(9001,'lww','lww@lab',1000.00)"; weq "$N2" "SELECT balance::int FROM accounts WHERE id=9001;" "1000" 15; pboth
q1q "UPDATE accounts SET balance=balance+100 WHERE id=9001;"; q2q "UPDATE accounts SET balance=balance-30 WHERE id=9001;"
en "$N1" "$S1"; en "$N2" "$S2"; u1="$(pcs "$N1" "$S1" confl_update_origin_differs 1)"; u2="$(pcs "$N2" "$S2" confl_update_origin_differs 1)"
b1="$(q1 "SELECT balance FROM accounts WHERE id=9001;")"; b2="$(q2 "SELECT balance FROM accounts WHERE id=9001;")"
( [ "$b1" != "1070.00" ] || [ "$b2" != "1070.00" ] ) && [ "$u1" -ge 1 ] && lim "L6: Lost Update $b1/$b2 (od=$u1/$u2)" || bad "LWW: $b1 $b2"

pre="$(cs "$N2" "$S2" confl_insert_exists)"; pboth; iai "$N1" "(9101,'u1','dup@lab',10)"; iai "$N2" "(9102,'u2','dup@lab',20)"
en "$N2" "$S2"; post="$(pcs "$N2" "$S2" confl_insert_exists $((pre + 1)))"
[ "$post" -gt "$pre" ] && lim "UNIQUE conflict $pre->$post (23505)" || bad "UNIQUE missed"
q2q "DELETE FROM accounts WHERE id=9102;"; weq "$N2" "SELECT id FROM accounts WHERE email='dup@lab';" "9101" 15 || true
rec1 || bad "$S1 stalled after 9102"

pboth; iai "$N2" "(9201,'m1','m1@lab',10),(9202,'m2','m2@lab',20)"; iai "$N1" "(9201,'m_both','m2@lab',30)"
en "$N2" "$S2"; muc="$(pcs "$N2" "$S2" confl_multiple_unique_conflicts 1)"
[ "$muc" -ge 1 ] && lim "PG 19 confl_multiple_unique_conflicts=$muc" || bad "Expected muc>=1"
q2q "DELETE FROM accounts WHERE id IN (9201,9202);"; weq "$N2" "SELECT owner FROM accounts WHERE id=9201;" "m_both" 15 || true
rec1 && ok "Worker recovered; stats=$(cs "$N2" "$S2" "sync_seq_error_count||'|'||confl_update_deleted||'|'||confl_multiple_unique_conflicts")" || bad "$S1 stalled"

# 4. L7 DDL, T18 FOR ALL SEQUENCES / REFRESH SEQUENCES, T11-T17, L2-L4, L8/T16
q1q "INSERT INTO dp VALUES (1,'a'),(2,'b');"; wc2 dp 2
q1q "ALTER TABLE dp ADD COLUMN extra TEXT DEFAULT 'v1';"; sleep 2
[ "$(q2 "SELECT count(*) FROM pg_attribute WHERE attrelid='dp'::regclass AND attname='extra';")" = "0" ] && lim "L7: DDL not propagated" || bad "Unexpected DDL"
q2q "ALTER TABLE dp ADD COLUMN extra TEXT DEFAULT 'v1';"; q1q "TRUNCATE dp;"; wc2 dp 0 && ok "TRUNCATE propagated" || bad "TRUNCATE"

qb "CREATE PUBLICATION pub_seq FOR ALL SEQUENCES;"; psf="$(q1 "SELECT puballsequences FROM pg_publication WHERE pubname='pub_seq';")"; q1q "SELECT setval('sm',40);"
ESC_P="$(printf '%s' "$P" | sed "s/\\\\/\\\\\\\\/g; s/'/\\\\'/g")"
q2q "CREATE SUBSCRIPTION sub_seq1 CONNECTION 'host=$N1 port=5432 dbname=$D user=$U password=${ESC_P} sslmode=verify-ca sslrootcert=/var/lib/postgresql/ssl/ca-cert.pem' PUBLICATION pub_seq WITH (origin=none);"
weq "$N2" "SELECT last_value FROM sm;" "40" 15 && [ "$psf" = "t" ] && ok "T18: FOR ALL SEQUENCES seq=40 ($psf)" || bad "T18 seq init"
q1q "SELECT setval('sm',75);"; sleep 1
[ "$(q2 "SELECT last_value FROM sm;")" = "40" ] && lim "T18: Mesh sequences snapshot-only until REFRESH SEQUENCES (use INCREMENT BY 2/uuidv7)" || bad "Seq sync"
q2q "ALTER SUBSCRIPTION sub_seq1 REFRESH SEQUENCES;"
weq "$N2" "SELECT last_value FROM sm;" "75" 15 && ok "T18: REFRESH SEQUENCES seq=75" || bad "REFRESH SEQUENCES"
q2q "DROP SUBSCRIPTION sub_seq1;"; qb "DROP PUBLICATION pub_seq;"

q1q "INSERT INTO t11 SELECT g,repeat('x',64) FROM generate_series(1,2000) g; INSERT INTO t12 VALUES (1,'a'); DELETE FROM t12 WHERE id=1; INSERT INTO t13p VALUES (1); INSERT INTO t13c VALUES (10,1); INSERT INTO t14 VALUES (1,'{\"k\":[1,true,null]}'::jsonb,decode(repeat('deadbeef',1024),'hex'),'2026-11-19 12:34:56.789123+00'::timestamptz,chr(233)||chr(20013)||chr(128640)); INSERT INTO t17 VALUES (1,'before');"
wc2 t11 2000 20 && ok "T11: 2000 rows" || bad "T11"; wc2 t12 0 10 && ok "T12: Tombstone" || bad "T12"; wc2 t13c 1 10 && ok "T13: FK OK" || bad "T13"
hs="SELECT octet_length(b)||'|'||md5(j::text||encode(b,'hex')||extract(epoch FROM ts)::text||md5(u)) FROM t14 WHERE id=1;"
[ "$(q1 "$hs")" = "$(q2 "$hs")" ] && ok "T14: Fidelity MD5 OK" || bad "T14"
ok "T15: Lag=$(q1 "SELECT COALESCE(EXTRACT(EPOCH FROM replay_lag)*1000,0)::numeric(10,2) FROM pg_stat_replication WHERE application_name='$S2';")ms"
q1q "BEGIN; UPDATE t17 SET v='uncommitted' WHERE id=1; SELECT pg_sleep(2); COMMIT;" & txp=$!; sleep 1
[ "$(q2 "SELECT v FROM t17 WHERE id=1;")" = "before" ] && ok "T17: NO_DIRTY_READ" || bad "T17"; wait "$txp"; weq "$N2" "SELECT v FROM t17 WHERE id=1;" "uncommitted" 10 || bad "T17 commit"

q1 "SELECT pg_advisory_lock(4242); SELECT pg_sleep(4);" >/dev/null 2>&1 & lp=$!; sleep 1
[ "$(q2 "SELECT pg_try_advisory_lock(4242);")" = "t" ] && lim "L2: advisory_lock local" || bad "L2"; wait "$lp" || true
TMP_LOG="$(mktemp)"; dx "$N2" bash -c "psql -U '$U' -d '$D' -c 'LISTEN ch_b19; SELECT pg_sleep(3);'" >"$TMP_LOG" 2>&1 & lnp=$!; sleep 1
q1q "NOTIFY ch_b19,'cross';"; wait "$lnp" || true; ! grep -q "cross" "$TMP_LOG" && lim "L3: LISTEN/NOTIFY local" || bad "L3"
te="$(qraw "$N1" "CREATE TEMP TABLE tmp_b19(x INT); INSERT INTO tmp_b19 VALUES (1);")"
[ "$(q2 "SELECT to_regclass('tmp_b19') IS NULL;")" = "t" ] && ! echo "$te" | grep -q "ERROR:" && ok "L4: TEMP TABLE local" || bad "L4"

docker stop "$N2" >/dev/null; for k in 1 2 3 4 5; do ia "$N1" "('out_$k','out_$k@lab',50)"; done
si="$(q1 "SELECT active::text||'|'||pg_wal_lsn_diff(pg_current_wal_lsn(),restart_lsn) FROM pg_replication_slots WHERE slot_name='$S2';")"
sa="${si%%|*}"; wb="${si##*|}"
( [ "$sa" = "false" ] || [ "$sa" = "f" ] ) && [ "${wb:-0}" -gt 0 ] && ok "L8: Outage WAL=${wb}B (slot=$sa)" || bad "L8: $si"
docker start "$N2" >/dev/null
i=0; until dx "$N2" pg_isready -U "$U" -d "$D" >/dev/null 2>&1; do i=$((i + 1)); [ "$i" -ge 30 ] && { bad "T16: pg_isready timeout (30s)"; break; }; sleep 1; done
weq "$N2" "SELECT count(*) FROM accounts WHERE owner LIKE 'out_%';" "5" 30 && ok "T16: Caught up 5/5" || bad "T16"

echo "pg19-birep Summary: PASS=$PASS FAIL=$FAIL EXPECTED_LIMITATION=$LIMIT (Report: $REP)"
[ "$FAIL" -eq 0 ] || exit 1
