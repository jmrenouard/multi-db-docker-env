#!/usr/bin/env bash
# pg19-logical functional, PG 19 sequence sync (FOR ALL SEQUENCES / REFRESH SEQUENCES), L1-L8, and T11-T18 suite.
set -euo pipefail

[ -f .env ] && { set -a; . ./.env; set +a; }
U="${PG_USER:-postgres}"; D="${PG_DB:-labdb}"; P="${DB_ROOT_PASSWORD:-rootpass}"
PUB="pg19_logical_pub"; SUB="pg19_logical_sub"; HAP="haproxy_pg19_logical"
mkdir -p reports; REP="reports/test_pg19_logical_$(date +%Y%m%d_%H%M%S).md"
PASS=0; FAIL=0; LIMIT=0; TMP_LOG=""
trap 'rm -f "$TMP_LOG"' EXIT

log() { echo "$1"; echo "$1" >> "$REP"; }
ok() { PASS=$((PASS + 1)); log "[PASS] $1"; }
bad() { FAIL=$((FAIL + 1)); log "[FAIL] $1"; }
lim() { LIMIT=$((LIMIT + 1)); log "[EXPECTED_LIMITATION] $1"; }
qn() { docker exec -e PGPASSWORD="$P" "$1" psql -q -v ON_ERROR_STOP=1 -U "$U" -d "$D" -tAc "$2"; }
qp() { qn "$PUB" "$1"; }
qs() { qn "$SUB" "$1"; }
qb() { qp "$1" >/dev/null; qs "$1" >/dev/null; }
qraw() { docker exec -e PGPASSWORD="$P" "$1" psql -v VERBOSITY=verbose -v ON_ERROR_STOP=1 -U "$U" -d "$D" -c "$2" 2>&1 || true; }
ws() {
    local i=0 g=""
    while [ "$i" -lt "${3:-15}" ]; do
        g="$(qs "$1" 2>/dev/null | tr -d '[:space:]' || true)"
        [ "$g" = "$2" ] && return 0; sleep 1; i=$((i + 1))
    done; return 1
}
rsub() { qs "ALTER SUBSCRIPTION sub_pg19_logical REFRESH PUBLICATION WITH (copy_data=false);" >/dev/null; ws "SELECT count(*) FROM pg_subscription_rel WHERE srsubstate<>'r';" "0"; }
cstats() { qs "SELECT apply_error_count||'|'||sync_seq_error_count||'|'||confl_insert_exists||'|'||confl_update_deleted||'|'||confl_update_missing||'|'||confl_delete_missing FROM pg_stat_subscription_stats WHERE subname='sub_pg19_logical';"; }

echo "# pg19-logical Report ($(date -u +%Y-%m-%dT%H:%M:%SZ))" > "$REP"

# 1. PG 19 baseline, AIO workers, TLS verify-ca, HAProxy, origin=none, substream, generated cols
info="$(qp "SELECT version()||'|'||current_setting('io_method')||'|'||current_setting('io_min_workers')||'|'||current_setting('io_max_workers')||'|'||current_setting('data_checksums');")"
sst="$(qs "SELECT substream FROM pg_subscription WHERE subname='sub_pg19_logical';")"
wk="$(qs "SELECT count(*) FROM pg_stat_subscription WHERE subname='sub_pg19_logical' AND pid IS NOT NULL;")"
echo "$info" | grep -q "PostgreSQL 19" && [ "$wk" -ge 1 ] && ok "PG 19 OK: $info substream=$sst workers=$wk" || bad "PG 19 mismatch: $info $sst $wk"

tls_ok="$(docker exec -e PGPASSWORD="$P" -e PGSSLMODE=verify-ca -e PGSSLROOTCERT=/var/lib/postgresql/ssl/ca-cert.pem "$SUB" psql -h "$PUB" -p 5432 -U "$U" -d "$D" -tAc "SELECT ssl FROM pg_stat_ssl WHERE pid=pg_backend_pid();" 2>/dev/null | tr -d '[:space:]' || true)"
wssl="$(qp "SELECT count(*) FROM pg_stat_ssl s JOIN pg_stat_replication r ON s.pid=r.pid WHERE s.ssl='t';")"
[ "$tls_ok" = "t" ] && [ "${wssl:-0}" -ge 1 ] && ok "TLS verify-ca verified (client=$tls_ok walsender=$wssl)" || bad "TLS: $tls_ok $wssl"

rw_ok="$(docker exec -e PGPASSWORD="$P" "$SUB" psql -h "$HAP" -p 5432 -U "$U" -d "$D" -tAc "SELECT pg_is_in_recovery();" | tr -d '[:space:]')"
hst="$(docker exec "$HAP" wget -qO- -T 3 http://127.0.0.1:8404/stats 2>/dev/null | grep -c "pg19_logical_" || true)"
[ "$rw_ok" = "f" ] && [ "${hst:-0}" -ge 2 ] && ok "HAProxy routing & stats ($hst)" || bad "HAProxy: $rw_ok $hst"

gc="$(qp "CREATE PUBLICATION pub_gen_probe FOR ALL TABLES WITH (publish_generated_columns=stored); SELECT pubgencols FROM pg_publication WHERE pubname='pub_gen_probe'; DROP PUBLICATION pub_gen_probe;" | head -n 1)"
or="$(qs "CREATE SUBSCRIPTION sub_orig_probe CONNECTION 'host=$PUB port=5432 dbname=$D user=$U password=$P' PUBLICATION pub_pg19_logical WITH (connect=false,slot_name=NONE,origin=none); SELECT suborigin FROM pg_subscription WHERE subname='sub_orig_probe';" | head -n 1)"
qs "DROP SUBSCRIPTION sub_orig_probe;" >/dev/null
[ "$gc" = "s" ] && [ "$or" = "none" ] && ok "publish_generated_columns=stored & origin=none OK" || bad "gc=$gc orig=$or"

qp "INSERT INTO accounts(owner,email,balance) VALUES ('pub_a','pa@lab',500),('pub_b','pb@lab',700);" >/dev/null
ws "SELECT count(*) FROM accounts;" "2" && ok "Uni-directional pub->sub replicated 2/2" || bad "Initial sync failed"
qs "INSERT INTO accounts(id,owner,email,balance) VALUES (8001,'sub_only','subonly@lab',99);" >/dev/null; sleep 2
[ "$(qp "SELECT count(*) FROM accounts WHERE id=8001;")" = "0" ] && ok "Subscriber local write isolated" || bad "Reverse sync"

# 2. Keyless table UPDATE/DELETE (55000) -> surrogate PK; DDL non-propagation & TRUNCATE
qb "CREATE TABLE IF NOT EXISTS logical_nokey(tid INT,bid INT,aid INT,delta INT);"
rsub; qp "INSERT INTO logical_nokey VALUES (1,1,1,50);" >/dev/null
ws "SELECT count(*) FROM logical_nokey;" "1" && ok "Keyless INSERT replicated" || bad "Keyless INSERT failed"
ue="$(qraw "$PUB" "UPDATE logical_nokey SET delta=999 WHERE aid=1;")"; de="$(qraw "$PUB" "DELETE FROM logical_nokey WHERE aid=1;")"
echo "$ue" | grep -q "55000" && echo "$de" | grep -q "55000" && lim "Keyless UPDATE/DELETE rejected (55000)" || bad "Expected 55000"
qb "ALTER TABLE logical_nokey ADD COLUMN hid BIGSERIAL PRIMARY KEY;"
rsub; qp "UPDATE logical_nokey SET delta=999 WHERE aid=1;" >/dev/null
ws "SELECT delta FROM logical_nokey WHERE aid=1;" "999" && ok "Surrogate PK restored UPDATE" || bad "PK UPDATE failed"

qb "CREATE TABLE IF NOT EXISTS ddl_probe(id INT PRIMARY KEY,v TEXT);"
rsub; qp "INSERT INTO ddl_probe VALUES (1,'a'),(2,'b');" >/dev/null; ws "SELECT count(*) FROM ddl_probe;" "2"
qp "ALTER TABLE ddl_probe ADD COLUMN extra TEXT DEFAULT 'v1';" >/dev/null; sleep 2
[ "$(qs "SELECT count(*) FROM information_schema.columns WHERE table_name='ddl_probe' AND column_name='extra';")" = "0" ] \
    && lim "ALTER TABLE ADD COLUMN did not auto-propagate" || bad "Unexpected DDL propagation"
qs "ALTER TABLE ddl_probe ADD COLUMN extra TEXT DEFAULT 'v1';" >/dev/null
qp "TRUNCATE TABLE ddl_probe;" >/dev/null
ws "SELECT count(*) FROM ddl_probe;" "0" && ok "TRUNCATE TABLE propagated" || bad "TRUNCATE failed"

# 3. T18 PG 19 Sequence Sync: FOR ALL SEQUENCES + ALTER SUBSCRIPTION ... REFRESH SEQUENCES
qb "CREATE TABLE IF NOT EXISTS seq_trap(id SERIAL PRIMARY KEY,payload TEXT);"
rsub; qp "INSERT INTO seq_trap(payload) SELECT 'pub_'||g FROM generate_series(1,50) g;" >/dev/null
ws "SELECT count(*) FROM seq_trap;" "50" && ok "50 rows replicated into seq_trap" || bad "seq_trap failed"
pre_seq="$(qs "SELECT last_value||'|'||is_called FROM seq_trap_id_seq;")"
qp "CREATE PUBLICATION pub_pg19_seq FOR ALL SEQUENCES;" >/dev/null
psf="$(qp "SELECT puballsequences FROM pg_publication WHERE pubname='pub_pg19_seq';")"
qs "CREATE SUBSCRIPTION sub_pg19_seq CONNECTION 'host=$PUB port=5432 dbname=$D user=$U password=$P sslmode=verify-ca sslrootcert=/var/lib/postgresql/ssl/ca-cert.pem' PUBLICATION pub_pg19_seq;" >/dev/null
ws "SELECT last_value||'|'||CASE WHEN is_called THEN 't' ELSE 'f' END FROM seq_trap_id_seq;" "50|t" \
    && ok "FOR ALL SEQUENCES synced ($pre_seq->50|true, puballsequences=$psf)" || bad "FOR ALL SEQUENCES failed"

qp "INSERT INTO seq_trap(payload) SELECT 'pub2_'||g FROM generate_series(1,25) g;" >/dev/null
ws "SELECT count(*) FROM seq_trap;" "75"
[ "$(qs "SELECT last_value FROM seq_trap_id_seq;")" = "50" ] && lim "Sequences stay at 50 until REFRESH SEQUENCES" || bad "Unexpected sequence advance"
qs "ALTER SUBSCRIPTION sub_pg19_seq REFRESH SEQUENCES;" >/dev/null
ws "SELECT last_value||'|'||CASE WHEN is_called THEN 't' ELSE 'f' END FROM seq_trap_id_seq;" "75|t" \
    && ok "REFRESH SEQUENCES synced to 75|true" || bad "REFRESH SEQUENCES failed"
nid="$(qs "INSERT INTO seq_trap(payload) VALUES ('post') RETURNING id;" | head -n 1 | tr -d '[:space:]')"
[ "$nid" = "76" ] && ok "T18: Post-refresh insert id=$nid (zero 23505)" || bad "T18 got $nid"
qs "DROP SUBSCRIPTION sub_pg19_seq;" >/dev/null; qp "DROP PUBLICATION pub_pg19_seq;" >/dev/null

# 4. PG 19 conflict stats (insert_exists, update_missing, delete_missing)
pre_c="$(cstats)"
qs "INSERT INTO accounts(id,owner,email,balance) VALUES (9501,'sub_loc','col9501@lab',10);" >/dev/null
qp "INSERT INTO accounts(id,owner,email,balance) VALUES (9501,'pub_win','pub9501@lab',20);" >/dev/null
for _ in $(seq 1 10); do cie="$(qs "SELECT confl_insert_exists FROM pg_stat_subscription_stats WHERE subname='sub_pg19_logical';")"; [ "${cie:-0}" -ge 1 ] && break; sleep 1; done
[ "${cie:-0}" -ge 1 ] && lim "Conflict insert_exists tracked (pre=$pre_c post=$(cstats))" || bad "confl_insert_exists < 1"
qs "DELETE FROM accounts WHERE id=9501;" >/dev/null
ws "SELECT owner FROM accounts WHERE id=9501;" "pub_win" 20 && ok "Deleting collision unblocked worker" || bad "Recovery failed"

qp "INSERT INTO accounts(id,owner,email,balance) VALUES (9502,'mu','mu@lab',10),(9503,'md','md@lab',10);" >/dev/null
ws "SELECT count(*) FROM accounts WHERE id IN (9502,9503);" "2"
qs "DELETE FROM accounts WHERE id IN (9502,9503);" >/dev/null
qp "UPDATE accounts SET balance=99 WHERE id=9502; DELETE FROM accounts WHERE id=9503;" >/dev/null
um=0; dm=0; for _ in $(seq 1 10); do md="$(qs "SELECT confl_update_missing||'|'||confl_delete_missing FROM pg_stat_subscription_stats WHERE subname='sub_pg19_logical';")"; um="${md%%|*}"; dm="${md##*|}"; [ "${um:-0}" -ge 1 ] && [ "${dm:-0}" -ge 1 ] && break; sleep 1; done
[ "${um:-0}" -ge 1 ] && [ "${dm:-0}" -ge 1 ] && lim "Missing-row counters: $um|$dm" || bad "Missing counters <1: $um|$dm"

# 5. T11-T15, T17 logical probes & node-local locks/NOTIFY/TEMP
qb "CREATE TABLE IF NOT EXISTS t11_bulk(id INT PRIMARY KEY,payload TEXT); CREATE TABLE IF NOT EXISTS t12_tomb(id INT PRIMARY KEY,val TEXT); CREATE TABLE IF NOT EXISTS t13_p(id INT PRIMARY KEY); CREATE TABLE IF NOT EXISTS t13_c(id INT PRIMARY KEY,pid INT REFERENCES t13_p(id)); CREATE TABLE IF NOT EXISTS t14_fidelity(id INT PRIMARY KEY,j JSONB,b BYTEA,ts TIMESTAMPTZ,u TEXT); CREATE TABLE IF NOT EXISTS t17_longtx(id INT PRIMARY KEY,v TEXT);"
rsub
qp "INSERT INTO t11_bulk SELECT g,repeat('x',64) FROM generate_series(1,2000) g; INSERT INTO t12_tomb VALUES (1,'init'); DELETE FROM t12_tomb WHERE id=1; INSERT INTO t13_p VALUES (1); INSERT INTO t13_c VALUES (10,1); INSERT INTO t14_fidelity VALUES (1,'{\"k\":[1,true,null]}'::jsonb,decode(repeat('deadbeef',1024),'hex'),'2026-11-19 12:34:56.789123+00'::timestamptz,chr(233)||chr(20013)||chr(128640)); INSERT INTO t17_longtx VALUES (1,'before');" >/dev/null
ws "SELECT count(*) FROM t11_bulk;" "2000" 20 && ok "T11: 2000 rows" || bad "T11 failed"
ws "SELECT count(*) FROM t12_tomb;" "0" 10 && ok "T12: Tombstone" || bad "T12 failed"
ws "SELECT count(*) FROM t13_c;" "1" 10 && ok "T13: FK consistent" || bad "T13 failed"
h_sql="SELECT octet_length(b)||'|'||md5(j::text||'|'||md5(encode(b,'hex'))||'|'||to_char(ts AT TIME ZONE 'UTC','YYYY-MM-DD HH24:MI:SS.US')||'|'||md5(u)) FROM t14_fidelity WHERE id=1;"
[ "$(qp "$h_sql")" = "$(qs "$h_sql")" ] && ok "T14: Fidelity MD5 OK" || bad "T14 failed"
ok "T15: Logical lag=$(qp "SELECT COALESCE(EXTRACT(EPOCH FROM replay_lag)*1000,0)::numeric(10,2) FROM pg_stat_replication WHERE application_name='sub_pg19_logical';")ms"
qp "BEGIN; UPDATE t17_longtx SET v='uncommitted' WHERE id=1; SELECT pg_sleep(2); COMMIT;" >/dev/null & txp=$!; sleep 1
[ "$(qs "SELECT v FROM t17_longtx WHERE id=1;")" = "before" ] && ok "T17: NO_DIRTY_READ" || bad "T17 failed"
wait "$txp"; ws "SELECT v FROM t17_longtx WHERE id=1;" "uncommitted" 10 || bad "T17 commit failed"

qp "SELECT pg_advisory_lock(4242); SELECT pg_sleep(3);" >/dev/null 2>&1 & lp=$!; sleep 1
[ "$(qs "SELECT pg_try_advisory_lock(4242);")" = "t" ] && lim "L2: advisory_lock node-local" || bad "L2 missed"; wait "$lp" || true
TMP_LOG="$(mktemp)"
docker exec -e PGPASSWORD="$P" "$SUB" bash -c "psql -U '$U' -d '$D' -c 'LISTEN ch_log19; SELECT pg_sleep(3);'" >"$TMP_LOG" 2>&1 & lnp=$!; sleep 1
qp "NOTIFY ch_log19,'cross';" >/dev/null; wait "$lnp" || true
! grep -q "cross" "$TMP_LOG" && lim "L3: LISTEN/NOTIFY node-local" || bad "L3 missed"
qp "CREATE TEMP TABLE tmp_log19(x INT); INSERT INTO tmp_log19 VALUES (1);" >/dev/null
[ "$(qs "SELECT count(*) FROM information_schema.tables WHERE table_name='tmp_log19';")" = "0" ] && ok "TEMP TABLE local" || bad "TEMP TABLE unexpected"

# 6. T16 / L8: Subscriber outage -> logical slot WAL retention -> catch-up
docker stop "$SUB" >/dev/null
for k in 1 2 3 4 5; do qp "INSERT INTO accounts(owner,email,balance) VALUES ('outage_${k}','out_${k}@lab',50);" >/dev/null; done
si="$(qp "SELECT active::text||'|'||pg_wal_lsn_diff(pg_current_wal_lsn(),restart_lsn) FROM pg_replication_slots WHERE slot_name='sub_pg19_logical';")"
sa="${si%%|*}"; wb="${si##*|}"
( [ "$sa" = "false" ] || [ "$sa" = "f" ] ) && [ "${wb:-0}" -gt 0 ] && ok "L8: Outage WAL retained=${wb}B" || bad "L8: $si"
docker start "$SUB" >/dev/null
i=0; until docker exec -e PGPASSWORD="$P" "$SUB" pg_isready -U "$U" -d "$D" >/dev/null 2>&1; do i=$((i + 1)); [ "$i" -ge 30 ] && break; sleep 1; done
ws "SELECT count(*) FROM accounts WHERE owner LIKE 'outage_%';" "5" 30 && ok "T16: Caught up 5/5 outage rows" || bad "T16 failed"

echo "pg19-logical Summary: PASS=$PASS FAIL=$FAIL EXPECTED_LIMITATION=$LIMIT (Report: $REP)"
[ "$FAIL" -eq 0 ] || exit 1
