#!/usr/bin/env bash
# pg17-baseline synchronous streaming, standalone, TLS, and HAProxy test suite.
set -euo pipefail

[ -f .env ] && { set -a; . ./.env; set +a; }
U="${PG_USER:-postgres}"
D="${PG_DB:-labdb}"
P="${DB_ROOT_PASSWORD:-rootpass}"
SA="pg17_standalone"
PRI="pg17_sync_primary"
STB="pg17_sync_standby"
HAP="haproxy_pg17_baseline"
mkdir -p reports
REP="reports/test_pg17_baseline_$(date +%Y%m%d_%H%M%S).md"
PASS=0
FAIL=0

log() { echo "$1"; echo "$1" >> "$REP"; }
ok() { PASS=$((PASS + 1)); log "[PASS] $1"; }
bad() { FAIL=$((FAIL + 1)); log "[FAIL] $1"; }
qn() { docker exec -e PGPASSWORD="$P" "$1" psql -q -v ON_ERROR_STOP=1 -U "$U" -d "$D" -tAc "$2"; }
qtls() { docker exec -e PGPASSWORD="$P" -e PGSSLMODE=verify-ca -e PGSSLROOTCERT=/var/lib/postgresql/ssl/ca-cert.pem "$1" psql -q -v ON_ERROR_STOP=1 -h "$2" -p "$3" -U "$U" -d "$D" -tAc "$4"; }
qraw() { docker exec -e PGPASSWORD="$P" "$1" psql -v VERBOSITY=verbose -v ON_ERROR_STOP=1 -U "$U" -d "$D" -c "$2" 2>&1 || true; }
weq() {
    local i=0 g=""
    while [ "$i" -lt "${4:-20}" ]; do
        g="$(qn "$1" "$2" 2>/dev/null | tr -d '[:space:]' || true)"
        [ "$g" = "$3" ] && return 0
        sleep 1
        i=$((i + 1))
    done
    return 1
}

echo "# pg17-baseline Report ($(date -u +%Y-%m-%dT%H:%M:%SZ))" > "$REP"

# 1. Synchronous replication roles, sync_state, and TLS transport
qn "$PRI" "ALTER SYSTEM SET synchronous_standby_names = '${STB}';" >/dev/null
qn "$PRI" "ALTER SYSTEM SET synchronous_commit = 'on';" >/dev/null
qn "$PRI" "SELECT pg_reload_conf();" >/dev/null
pr="$(qn "$PRI" "SELECT pg_is_in_recovery();" | tr -d '[:space:]')"
sr="$(qn "$STB" "SELECT pg_is_in_recovery();" | tr -d '[:space:]')"
weq "$PRI" "SELECT sync_state FROM pg_stat_replication WHERE application_name='${STB}';" "sync" 20 && ss="sync" || ss="missing"
ssl_pri="$(qtls "$PRI" "$PRI" 5432 "SELECT ssl FROM pg_stat_ssl WHERE pid = pg_backend_pid();" | tr -d '[:space:]')"
[ "$pr" = "f" ] && [ "$sr" = "t" ] && [ "$ss" = "sync" ] && [ "$ssl_pri" = "t" ] \
    && ok "Sync streaming + verify-ca TLS healthy: primary_rec=$pr standby_rec=$sr sync_state=$ss ssl=$ssl_pri" \
    || bad "Sync streaming/TLS mismatch: pr=$pr sr=$sr ss=$ss ssl=$ssl_pri"

# 2. Synchronous RPO=0 write propagation and read-only standby enforcement (25006)
qn "$PRI" "CREATE TABLE IF NOT EXISTS baseline_sync_probe (id INT PRIMARY KEY, v TEXT); TRUNCATE baseline_sync_probe; INSERT INTO baseline_sync_probe VALUES (1, 'sync_rpo0');" >/dev/null
weq "$STB" "SELECT count(*) FROM baseline_sync_probe;" "1" 15 \
    && ok "Synchronous INSERT replicated with RPO=0 to standby" || bad "Standby failed to receive synchronous INSERT"

ro_err="$(qraw "$STB" "INSERT INTO baseline_sync_probe VALUES (2, 'ro_fail');")"
echo "$ro_err" | grep -q "25006" \
    && ok "Standby rejected write (SQLSTATE 25006)" \
    || bad "Expected SQLSTATE 25006 on standby write, got: $ro_err"

# 3. Standalone node SQL and verify-ca TLS
sa_rec="$(qn "$SA" "SELECT pg_is_in_recovery();" | tr -d '[:space:]')"
qn "$SA" "CREATE TABLE IF NOT EXISTS baseline_sa_probe (id INT PRIMARY KEY); INSERT INTO baseline_sa_probe VALUES (1) ON CONFLICT DO NOTHING;" >/dev/null
sa_ssl="$(qtls "$SA" "$SA" 5432 "SELECT ssl FROM pg_stat_ssl WHERE pid = pg_backend_pid();" | tr -d '[:space:]')"
[ "$sa_rec" = "f" ] && [ "$sa_ssl" = "t" ] \
    && ok "Standalone pg17_standalone SQL + verify-ca TLS healthy (ssl=$sa_ssl)" \
    || bad "Standalone check failed: rec=$sa_rec ssl=$sa_ssl"

# 4. HAProxy RW (:5432), RO (:5433), and stats (:8404/stats)
rw_rec="$(qtls "$PRI" "$HAP" 5432 "SELECT pg_is_in_recovery();" | tr -d '[:space:]')"
ro_rec="$(qtls "$PRI" "$HAP" 5433 "SELECT pg_is_in_recovery();" | tr -d '[:space:]')"
docker exec "$HAP" wget -qO- http://127.0.0.1:8404/stats >/dev/null 2>&1 && st_ok=1 || st_ok=0
[ "$rw_rec" = "f" ] && [ "$ro_rec" = "t" ] && [ "$st_ok" -eq 1 ] \
    && ok "HAProxy haproxy_pg17_baseline RW/RO/stats endpoints healthy (rw_rec=$rw_rec ro_rec=$ro_rec)" \
    || bad "HAProxy endpoint failure: rw_rec=$rw_rec ro_rec=$ro_rec stats=$st_ok"

echo "=========================================================="
echo "pg17-baseline Summary: PASS=$PASS FAIL=$FAIL"
echo "Report: $REP"
echo "=========================================================="
[ "$FAIL" -eq 0 ] || exit 1
