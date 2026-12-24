#!/usr/bin/env bash
# pg19-streaming functional, postgres19 smoke, PG 19 features, L1-L8, T11-T18, and failover suite.
set -euo pipefail

[ -f .env ] && { set -a; . ./.env; set +a; }
U="${PG_USER:-postgres}"; D="${PG_DB:-labdb}"; P="${DB_ROOT_PASSWORD:-rootpass}"
STD="pg19_standalone"; PRI="pg19_stream_primary"; STB="pg19_stream_standby"; HAP="haproxy_pg19_streaming"
mkdir -p reports; REP="reports/test_pg19_streaming_$(date +%Y%m%d_%H%M%S).md"
PASS=0; FAIL=0; LIMIT=0; TMP_LOG=""; TMP_STALL=""
trap 'rm -f "$TMP_LOG" "$TMP_STALL"' EXIT

log() { echo "$1"; echo "$1" >> "$REP"; }
ok() { PASS=$((PASS + 1)); log "[PASS] $1"; }
bad() { FAIL=$((FAIL + 1)); log "[FAIL] $1"; }
lim() { LIMIT=$((LIMIT + 1)); log "[EXPECTED_LIMITATION] $1"; }
qn() { docker exec -e PGPASSWORD="$P" "$1" psql -q -v ON_ERROR_STOP=1 -U "$U" -d "$D" -tAc "$2"; }
qraw() { docker exec -e PGPASSWORD="$P" "$1" psql -v VERBOSITY=verbose -v ON_ERROR_STOP=1 -U "$U" -d "$D" -c "$2" 2>&1 || true; }
weq() {
    local i=0 g=""
    while [ "$i" -lt "${4:-20}" ]; do
        g="$(qn "$1" "$2" 2>/dev/null | tr -d '[:space:]' || true)"
        [ "$g" = "$3" ] && return 0; sleep 1; i=$((i + 1))
    done; return 1
}

echo "# pg19-streaming Report ($(date -u +%Y-%m-%dT%H:%M:%SZ))" > "$REP"

# 0. Standalone postgres19 smoke when ssl/postgres certs exist
if [ -f ssl/postgres/server.crt ]; then
    p19_v=""
    if docker compose --profile postgres19 up -d --no-deps --wait postgres19 >/dev/null; then
        p19_v="$(docker exec -e PGPASSWORD="$P" -e PGSSLMODE=verify-ca -e PGSSLROOTCERT=/var/lib/postgresql/ssl/ca-cert.pem \
            postgres-19 psql -h postgres-19 -U postgres -d postgres -tAc "SELECT version();" 2>&1 | head -n 1 || true)"
    fi
    docker compose --profile postgres19 down -v >/dev/null 2>&1 || docker rm -fv postgres-19 >/dev/null 2>&1 || true
    echo "$p19_v" | grep -q "PostgreSQL 19" && ok "postgres19 standalone TLS smoke passed" || bad "postgres19: $p19_v"
fi

# 1. PG 19 baseline: AIO workers, checksums, uuidv7(), dynamic effective_wal_level, REPACK
ver_std="$(qn "$STD" "SELECT version();")"; ver="$(qn "$PRI" "SELECT version();")"
iom="$(qn "$PRI" "SHOW io_method;")"; iomin="$(qn "$PRI" "SHOW io_min_workers;")"; iomax="$(qn "$PRI" "SHOW io_max_workers;")"
chk="$(qn "$PRI" "SHOW data_checksums;")"; u7="$(qn "$PRI" "SELECT uuidv7();")"
echo "$ver_std" | grep -q "PostgreSQL 19" && echo "$ver" | grep -q "PostgreSQL 19" && [ -n "$u7" ] \
    && ok "PG 19 OK: io_method=$iom workers=${iomin}-${iomax} chk=$chk u7=$u7" || bad "PG 19 mismatch"

tls_ok="$(docker exec -e PGPASSWORD="$P" -e PGSSLMODE=verify-ca -e PGSSLROOTCERT=/var/lib/postgresql/ssl/ca-cert.pem "$STD" \
    psql -h "$STD" -p 5432 -U "$U" -d "$D" -tAc "SELECT 1;" 2>/dev/null | tr -d '[:space:]' || true)"
[ "$tls_ok" = "1" ] && ok "TLS verify-ca verified on $STD" || bad "TLS verify-ca failed"

ewl0="$(qn "$STD" "SHOW effective_wal_level;")"
qn "$STD" "SELECT pg_create_logical_replication_slot('pg19_dyn_probe','pgoutput');" >/dev/null
ewl1="$(qn "$STD" "SHOW effective_wal_level;")"
qn "$STD" "SELECT pg_drop_replication_slot('pg19_dyn_probe');" >/dev/null
[ "$ewl0" = "replica" ] && [ "$ewl1" = "logical" ] && ok "Dynamic effective_wal_level: $ewl0 -> $ewl1" || bad "wal_level: $ewl0->$ewl1"

qn "$STD" "CREATE TABLE IF NOT EXISTS repack_probe (id INT PRIMARY KEY, pad TEXT); TRUNCATE repack_probe; INSERT INTO repack_probe SELECT g, repeat('x',64) FROM generate_series(1,200) g; DELETE FROM repack_probe WHERE id%2=0;" >/dev/null
qn "$STD" "REPACK (CONCURRENTLY) repack_probe;" >/dev/null
[ "$(qn "$STD" "SELECT count(*) FROM repack_probe;")" = "100" ] && ok "REPACK (CONCURRENTLY) preserved 100 rows" || bad "REPACK failed"

# 2. Async streaming + PG 19 WAIT FOR LSN + HAProxy
wl="$(qn "$PRI" "SHOW wal_level;")"; pr="$(qn "$PRI" "SELECT pg_is_in_recovery();")"; sr="$(qn "$STB" "SELECT pg_is_in_recovery();")"
sa="$(qn "$PRI" "SELECT active FROM pg_replication_slots WHERE slot_name='slot_pg19_standby';")"
st="$(qn "$PRI" "SELECT sync_state FROM pg_stat_replication WHERE application_name='$STB';")"
[ "$wl" = "replica" ] && [ "$pr" = "f" ] && [ "$sr" = "t" ] && [ "$sa" = "t" ] && [ "$st" = "async" ] \
    && ok "Async healthy: wl=$wl slot=$sa sync=$st" || bad "Async: $wl $pr $sr $sa $st"

qn "$PRI" "INSERT INTO accounts(owner,email,balance) VALUES('aa','aa@lab',500),('ab','ab@lab',750);" >/dev/null
wlsn="$(qn "$PRI" "SELECT pg_current_wal_lsn();" | tr -d '[:space:]')"
qn "$STB" "WAIT FOR LSN '${wlsn}' WITH (MODE 'standby_replay', TIMEOUT '15s');" >/dev/null
[ "$(qn "$STB" "SELECT count(*) FROM accounts;")" = "2" ] && ok "WAIT FOR LSN '$wlsn' synced 2/2 rows" || bad "WAIT FOR LSN failed"

rw_r="$(docker exec -e PGPASSWORD="$P" "$STD" psql -h "$HAP" -p 5432 -U "$U" -d "$D" -tAc "SELECT pg_is_in_recovery();" | tr -d '[:space:]')"
ro_r="$(docker exec -e PGPASSWORD="$P" "$STD" psql -h "$HAP" -p 5433 -U "$U" -d "$D" -tAc "SELECT pg_is_in_recovery();" | tr -d '[:space:]')"
hst="$(docker exec "$HAP" wget -qO- -T 3 http://127.0.0.1:8404/stats 2>/dev/null | grep -c "pg19_stream_" || true)"
[ "$rw_r" = "f" ] && [ "$ro_r" = "t" ] && [ "$hst" -ge 2 ] && ok "HAProxy RW/RO and stats verified" || bad "HAProxy: $rw_r $ro_r $hst"

# 3. Sync mode + L1-L4 limits
qn "$PRI" "ALTER SYSTEM SET synchronous_standby_names='$STB';" >/dev/null
qn "$PRI" "ALTER SYSTEM SET synchronous_commit='on';" >/dev/null
qn "$PRI" "SELECT pg_reload_conf();" >/dev/null
weq "$PRI" "SELECT sync_state FROM pg_stat_replication WHERE application_name='$STB';" "sync" 15 && ok "Sync mode active" || bad "Sync switch failed"
qn "$PRI" "INSERT INTO accounts(owner,email,balance) VALUES('sc','sc@lab',900),('sd','sd@lab',1100);" >/dev/null
weq "$STB" "SELECT count(*) FROM accounts;" "4" 10 && ok "Sync replicated 4/4 rows (RPO=0)" || bad "Sync count mismatch"

echo "$(qraw "$STB" "INSERT INTO accounts(owner,email,balance) VALUES('ro','ro@lab',10);")" | grep -q "25006" && lim "L1: Standby RO (25006)" || bad "L1 missed"
qn "$PRI" "SELECT pg_advisory_lock(4242); SELECT pg_sleep(3);" >/dev/null 2>&1 & lp=$!; sleep 1
[ "$(qn "$STB" "SELECT pg_try_advisory_lock(4242);")" = "t" ] && lim "L2: advisory_lock local" || bad "L2 missed"; wait "$lp" || true
TMP_LOG="$(mktemp)"
docker exec -e PGPASSWORD="$P" "$STB" bash -c "psql -U '$U' -d '$D' -c 'LISTEN ch_pg19; SELECT pg_sleep(3);'" >"$TMP_LOG" 2>&1 & lnp=$!; sleep 1
qn "$PRI" "NOTIFY ch_pg19,'cross';" >/dev/null; wait "$lnp" || true
! grep -q "cross" "$TMP_LOG" && lim "L3: NOTIFY local" || bad "L3 missed"
echo "$(qraw "$STB" "CREATE TEMP TABLE tmp_stb(x INT);")" | grep -q "25006" && lim "L4: Standby TEMP TABLE (25006)" || bad "L4 missed"

# 4. L5/L7 + T11-T15, T17 physical WAL probes
docker exec -i -e PGPASSWORD="$P" "$PRI" psql -v ON_ERROR_STOP=1 -U "$U" -d "$D" >/dev/null <<'SQL'
CREATE TABLE stream_nokey(tid INT,aid INT,delta INT);
INSERT INTO stream_nokey VALUES(1,10,50),(1,11,60); UPDATE stream_nokey SET delta=999 WHERE aid=10; DELETE FROM stream_nokey WHERE aid=11;
ALTER TABLE stream_nokey ADD COLUMN extra TEXT DEFAULT 'v1';
BEGIN; INSERT INTO stream_nokey VALUES(2,12,70,'sp'); SAVEPOINT sp1; INSERT INTO stream_nokey VALUES(2,13,80,'r'); ROLLBACK TO SAVEPOINT sp1; COMMIT;
CREATE TABLE t11_bulk(id INT PRIMARY KEY,payload TEXT); INSERT INTO t11_bulk SELECT g,repeat('x',64) FROM generate_series(1,2000) g;
CREATE TABLE t12_tomb(id INT PRIMARY KEY,val TEXT); INSERT INTO t12_tomb VALUES(1,'init'); DELETE FROM t12_tomb WHERE id=1;
CREATE TABLE t13_p(id INT PRIMARY KEY); CREATE TABLE t13_c(id INT PRIMARY KEY,pid INT REFERENCES t13_p(id)); INSERT INTO t13_p VALUES(1); INSERT INTO t13_c VALUES(10,1);
CREATE TABLE t14_fidelity(id INT PRIMARY KEY,j JSONB,b BYTEA,ts TIMESTAMPTZ,u TEXT);
INSERT INTO t14_fidelity VALUES(1,'{"k":[1,true,null]}'::jsonb,decode(repeat('deadbeef',1024),'hex'),'2026-11-19 12:34:56.789123+00'::timestamptz,chr(233)||chr(20013)||chr(128640));
CREATE TABLE t17_longtx(id INT PRIMARY KEY,v TEXT); INSERT INTO t17_longtx VALUES(1,'before');
SQL
weq "$STB" "SELECT count(*)||'|'||max(delta)||'|'||min(extra) FROM stream_nokey;" "2|999|sp" 15 && ok "L5/L7: DDL/keyless/SAVEPOINT synced" || bad "L5/L7 failed"
weq "$STB" "SELECT count(*) FROM t11_bulk;" "2000" 15 && ok "T11: 2000 rows replicated" || bad "T11 failed"
[ "$(qn "$STB" "SELECT count(*) FROM t12_tomb;")" = "0" ] && echo "$(qraw "$STB" "DELETE FROM t12_tomb WHERE id=1;")" | grep -q "25006" && ok "T12: Tombstone & RO 25006" || bad "T12 failed"
[ "$(qn "$STB" "SELECT count(*) FROM t13_c;")" = "1" ] && ok "T13: FK consistent" || bad "T13 failed"
h_sql="SELECT octet_length(b)||'|'||md5(j::text||'|'||md5(encode(b,'hex'))||'|'||to_char(ts AT TIME ZONE 'UTC','YYYY-MM-DD HH24:MI:SS.US')||'|'||md5(u)) FROM t14_fidelity WHERE id=1;"
[ "$(qn "$PRI" "$h_sql")" = "$(qn "$STB" "$h_sql")" ] && ok "T14: Fidelity MD5 identical" || bad "T14 failed"

qn "$PRI" "INSERT INTO accounts(owner,email,balance) VALUES('lag','lag@lab',10);" >/dev/null
lag_lsn="$(qn "$PRI" "SELECT pg_current_wal_lsn();" | tr -d '[:space:]')"
qn "$STB" "WAIT FOR LSN '${lag_lsn}' WITH (MODE 'standby_replay', TIMEOUT '10s');" >/dev/null
lag_ms="$(qn "$PRI" "SELECT COALESCE(EXTRACT(EPOCH FROM replay_lag)*1000,0)::numeric(10,2) FROM pg_stat_replication WHERE application_name='$STB';")"
ok "T15: Replay lag=${lag_ms}ms via WAIT FOR LSN"

qn "$PRI" "BEGIN; UPDATE t17_longtx SET v='uncommitted' WHERE id=1; SELECT pg_sleep(2); COMMIT;" >/dev/null & txp=$!; sleep 1
[ "$(qn "$STB" "SELECT v FROM t17_longtx WHERE id=1;")" = "before" ] && ok "T17: Long TX NO_DIRTY_READ" || bad "T17 failed"
wait "$txp"; weq "$STB" "SELECT v FROM t17_longtx WHERE id=1;" "uncommitted" 10 || bad "T17 commit failed"

# 5. L6/L8 SyncRep stall + async outage WAL retention + T16 recovery
docker stop "$STB" >/dev/null; TMP_STALL="$(mktemp)"
docker exec -e PGPASSWORD="$P" "$PRI" psql -v VERBOSITY=verbose -U "$U" -d "$D" -c "INSERT INTO accounts(owner,email,balance) VALUES('stall','st@lab',1);" >"$TMP_STALL" 2>&1 & spid=$!
weq "$PRI" "SELECT count(*) FROM pg_stat_activity WHERE wait_event='SyncRep';" "1" 10 || true
scnt="$(qn "$PRI" "SELECT count(*) FROM pg_stat_activity WHERE wait_event='SyncRep';")"
qn "$PRI" "SELECT pg_cancel_backend(pid) FROM pg_stat_activity WHERE wait_event='SyncRep';" >/dev/null || true; wait "$spid" || true
[ "${scnt:-0}" -ge 1 ] && lim "L6: SyncRep wait stalled primary (count=$scnt)" || bad "L6 missed"

qn "$PRI" "ALTER SYSTEM SET synchronous_standby_names='';" >/dev/null
qn "$PRI" "SELECT pg_reload_conf();" >/dev/null
for k in $(seq 1 10); do qn "$PRI" "INSERT INTO accounts(owner,email,balance) VALUES('out_${k}','out_${k}@lab',50);" >/dev/null; done
si="$(qn "$PRI" "SELECT active::text||'|'||pg_wal_lsn_diff(pg_current_wal_lsn(),restart_lsn) FROM pg_replication_slots WHERE slot_name='slot_pg19_standby';")"
sa="${si%%|*}"; wb="${si##*|}"
( [ "$sa" = "false" ] || [ "$sa" = "f" ] ) && [ "${wb:-0}" -gt 0 ] && ok "L8: Outage WAL retained=${wb}B" || bad "L8: $si"
docker start "$STB" >/dev/null
i=0; until docker exec -e PGPASSWORD="$P" "$STB" pg_isready -U "$U" -d "$D" >/dev/null 2>&1; do i=$((i + 1)); [ "$i" -ge 30 ] && break; sleep 1; done
weq "$STB" "SELECT count(*) FROM accounts WHERE owner LIKE 'out_%';" "10" 30 && ok "T16: Caught up 10/10 rows" || bad "T16 failed"

# 6. T18 Sequence continuity after pg_promote()
qn "$PRI" "CREATE TABLE seq_promo_test(id SERIAL PRIMARY KEY,payload TEXT); INSERT INTO seq_promo_test(payload) SELECT 'pri_'||g FROM generate_series(1,50) g;" >/dev/null
weq "$STB" "SELECT count(*) FROM seq_promo_test;" "50" 15 && ok "50 sequence rows replicated" || bad "seq_promo_test failed"
plv="$(qn "$PRI" "SELECT last_value FROM seq_promo_test_id_seq;")"; slv="$(qn "$STB" "SELECT last_value FROM seq_promo_test_id_seq;")"
docker stop "$PRI" >/dev/null; qn "$STB" "SELECT pg_promote(wait => true);" >/dev/null
weq "$STB" "SELECT pg_is_in_recovery();" "f" 15 && ok "pg_promote() promoted standby" || bad "Promotion failed"
nid="$(qn "$STB" "INSERT INTO seq_promo_test(payload) VALUES('post') RETURNING id;" | head -n 1 | tr -d '[:space:]')"
[ "${nid:-0}" -ge 51 ] && ok "T18: Sequence preserved pri=$plv stb=$slv next=$nid (zero 23505)" || bad "T18: $nid"

echo "pg19-streaming Summary: PASS=$PASS FAIL=$FAIL EXPECTED_LIMITATION=$LIMIT (Report: $REP)"
[ "$FAIL" -eq 0 ] || exit 1
