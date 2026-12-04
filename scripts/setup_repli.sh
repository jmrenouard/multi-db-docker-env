#!/bin/bash
set -euo pipefail

# Configuration
if [ -f .env ]; then
    set -a
    . ./.env
    set +a
fi

COMPOSE_FILE="${REPLI_COMPOSE_FILE:-docker-compose-repli.yml}"
MASTER_SVC="mariadb_01"
SLAVE_SVCS=("mariadb_02" "mariadb_03")
MASTER_IP="10.5.0.11"
MASTER_HOST="${REPLI_MASTER_HOST:-$MASTER_IP}"
USER="root"
DB_PASS="${DB_ROOT_PASSWORD:-rootpass}"
PASS="$DB_PASS"
REPLI_USER="${REPLI_USER:-repli_user}"
REPLI_PASS="${REPLI_PASS:-replipass}"
MAX_WAIT="${REPLI_WAIT_SECONDS:-90}"
STATUS_DELAY="${REPLI_STATUS_DELAY:-2}"
FORCE="${FORCE_REPLI_SETUP:-0}"

for arg in "$@"; do
    case "$arg" in
        --force|-f) FORCE=1 ;;
        *) echo "Usage: $0 [--force]"; exit 1 ;;
    esac
done

LOCK_DIR="${TMPDIR:-/tmp}/setup_repli_${COMPOSE_FILE//[^A-Za-z0-9_.-]/_}.lock"
cleanup_lock() { rmdir "$LOCK_DIR" 2>/dev/null || true; }
if ! mkdir "$LOCK_DIR" 2>/dev/null; then
    echo "❌ Another setup_repli.sh run is already in progress ($LOCK_DIR)." >&2
    exit 1
fi
trap cleanup_lock EXIT INT TERM

echo "=========================================================="
echo "⚙️  MariaDB Replication Setup (in-container, idempotent)"
echo "=========================================================="

sql_escape() {
    local val="$1"
    case "$val" in
        *$'\n'*|*$'\r'*) echo "❌ Invalid newline in SQL value." >&2; exit 1 ;;
    esac
    val="${val//\\/\\\\}"
    val="${val//\'/\'\'}"
    printf '%s' "$val"
}

run_sql() {
    local svc="$1"
    local query="$2"
    docker compose -f "$COMPOSE_FILE" exec -T -e MYSQL_PWD="$PASS" "$svc" \
        mariadb -u"$USER" -sN -e "$query" 2>/dev/null
}

show_slave_status() {
    local svc="$1"
    docker compose -f "$COMPOSE_FILE" exec -T -e MYSQL_PWD="$PASS" "$svc" \
        mariadb -u"$USER" -e "SHOW SLAVE STATUS\G"
}

is_slave_active() {
    local status="$1"
    local io_running sql_running master_host
    io_running=$(printf '%s\n' "$status" | awk -F': ' '/Slave_IO_Running:/ {print $2; exit}' | tr -d '[:space:]')
    sql_running=$(printf '%s\n' "$status" | awk -F': ' '/Slave_SQL_Running:/ {print $2; exit}' | tr -d '[:space:]')
    master_host=$(printf '%s\n' "$status" | awk -F': ' '/Master_Host:/ {print $2; exit}' | tr -d '[:space:]')
    [ "$io_running" = "Yes" ] && [ "$sql_running" = "Yes" ] && { [ "$master_host" = "$MASTER_HOST" ] || [ "$master_host" = "$MASTER_SVC" ]; }
}

echo "1. ⏳ Waiting for Master and Replicas to be ready (max ${MAX_WAIT}s)..."
START_WAIT=$(date +%s)
READY=false

while [ $(($(date +%s) - START_WAIT)) -lt "$MAX_WAIT" ]; do
    ALL_UP=true
    for svc in "$MASTER_SVC" "${SLAVE_SVCS[@]}"; do
        if ! run_sql "$svc" "SELECT 1" > /dev/null 2>&1; then
            ALL_UP=false
            break
        fi
    done
    if $ALL_UP; then
        READY=true
        break
    fi
    echo -n "."
    sleep "$STATUS_DELAY"
done
echo ""

if [ "$READY" = false ]; then
    echo "❌ Timeout: Master or Replicas not reachable after ${MAX_WAIT}s."
    exit 1
fi

echo "✅ All nodes are reachable. Checking replication state..."

for svc in "${SLAVE_SVCS[@]}"; do
    echo -e "\n2. ⛓️  Checking Replica $svc..."
    if ! STATUS="$(show_slave_status "$svc")"; then
        echo "❌ Failed to query replication status on $svc." >&2
        exit 1
    fi
    if [ "$FORCE" != "1" ] && is_slave_active "$STATUS"; then
        run_sql "$svc" "SET GLOBAL read_only = ON;"
        echo "✅ Replica $svc already configured and running (IO: Yes, SQL: Yes) — read_only=ON enforced, skipping re-sync."
        continue
    fi

    echo ">> Resetting Replica $svc..."
    run_sql "$svc" "STOP SLAVE;" || true
    run_sql "$svc" "RESET SLAVE ALL;"

    echo ">> Dumping data from $MASTER_SVC and piping to $svc (with --master-data=1)..."
    # Inject MASTER_HOST, MASTER_USER and SQL-escaped MASTER_PASSWORD into CHANGE MASTER TO.
    ESC_HOST="$(sql_escape "$MASTER_HOST")"
    ESC_USER="$(sql_escape "$REPLI_USER")"
    ESC_PASS="$(sql_escape "$REPLI_PASS")"
    CHANGE_PREFIX="CHANGE MASTER TO MASTER_HOST='${ESC_HOST}', MASTER_USER='${ESC_USER}', MASTER_PASSWORD='${ESC_PASS}', "
    if docker compose -f "$COMPOSE_FILE" exec -T -e MYSQL_PWD="$PASS" "$MASTER_SVC" \
        mariadb-dump -u"$USER" \
            --all-databases \
            --master-data=1 \
            --single-transaction \
            --routines --triggers --events \
        | CHANGE_PREFIX="$CHANGE_PREFIX" awk '{
            if (!done && index($0, "CHANGE MASTER TO ") == 1) {
                printf "%s%s\n", ENVIRON["CHANGE_PREFIX"], substr($0, 18)
                done = 1
                next
            }
            print
        }' \
        | docker compose -f "$COMPOSE_FILE" exec -T -e MYSQL_PWD="$PASS" "$svc" mariadb -u"$USER"; then
        echo "✅ Data sync and Master link successful for $svc."
    else
        echo "❌ Failed to sync data or link Master for $svc."
        exit 1
    fi

    echo ">> Starting Replica $svc and enforcing Read-Only + GTID..."
    run_sql "$svc" "START SLAVE; SET GLOBAL read_only = ON; SET GLOBAL gtid_strict_mode=ON;"

    echo ">> Checking Replica Status on $svc..."
    sleep "$STATUS_DELAY"
    if ! STATUS="$(show_slave_status "$svc")"; then
        echo "❌ Failed to verify replication status on $svc." >&2
        exit 1
    fi
    GTID_MODE=$(run_sql "$svc" "SELECT @@gtid_strict_mode;")
    READ_ONLY=$(run_sql "$svc" "SELECT @@read_only;")

    if is_slave_active "$STATUS"; then
        echo "✅ Replica $svc is UP and RUNNING (GTID: $GTID_MODE, RO: $READ_ONLY)"
    else
        echo "❌ Replica $svc failed to start replication."
        printf '%s\n' "$STATUS" | grep -E "Slave_IO_Running|Slave_SQL_Running|Last_IO_Error|Last_SQL_Error" || true
        exit 1
    fi
done

echo -e "\n=========================================================="
echo "🏁 Replication Setup Finished"
echo "=========================================================="
