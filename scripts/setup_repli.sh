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

echo "=========================================================="
echo "⚙️  MariaDB Replication Setup (in-container, idempotent)"
echo "=========================================================="

run_sql() {
    local svc="$1"
    local query="$2"
    docker compose -f "$COMPOSE_FILE" exec -T -e MYSQL_PWD="$PASS" "$svc" \
        mariadb -u"$USER" -sN -e "$query" 2>/dev/null
}

show_slave_status() {
    local svc="$1"
    docker compose -f "$COMPOSE_FILE" exec -T -e MYSQL_PWD="$PASS" "$svc" \
        mariadb -u"$USER" -e "SHOW SLAVE STATUS\G" 2>/dev/null || true
}

is_slave_active() {
    local status="$1"
    local io_running sql_running
    io_running=$(printf '%s\n' "$status" | awk -F': ' '/Slave_IO_Running:/ {print $2; exit}' | tr -d '[:space:]')
    sql_running=$(printf '%s\n' "$status" | awk -F': ' '/Slave_SQL_Running:/ {print $2; exit}' | tr -d '[:space:]')
    [ "$io_running" = "Yes" ] && [ "$sql_running" = "Yes" ]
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
    if [ "$FORCE" != "1" ] && is_slave_active "$(show_slave_status "$svc")"; then
        echo "✅ Replica $svc already configured and running (IO: Yes, SQL: Yes) — skipping re-sync."
        continue
    fi

    echo ">> Resetting Replica $svc..."
    run_sql "$svc" "STOP SLAVE;" || true
    run_sql "$svc" "RESET SLAVE ALL;"

    echo ">> Dumping data from $MASTER_SVC and piping to $svc (with --master-data=1)..."
    # Inject MASTER_HOST, MASTER_USER and MASTER_PASSWORD into CHANGE MASTER TO from --master-data=1.
    if docker compose -f "$COMPOSE_FILE" exec -T -e MYSQL_PWD="$PASS" "$MASTER_SVC" \
        mariadb-dump -u"$USER" \
            --all-databases \
            --master-data=1 \
            --single-transaction \
            --routines --triggers --events \
        | sed "0,/^CHANGE MASTER TO /s/^CHANGE MASTER TO /CHANGE MASTER TO MASTER_HOST='$MASTER_IP', MASTER_USER='$REPLI_USER', MASTER_PASSWORD='$REPLI_PASS', /" \
        | docker compose -f "$COMPOSE_FILE" exec -T -e MYSQL_PWD="$PASS" "$svc" mariadb -u"$USER"; then
        echo "✅ Data sync and Master link successful for $svc."
    else
        echo "❌ Failed to sync data or link Master for $svc."
        exit 1
    fi

    echo ">> Starting Replica $svc and enforcing Read-Only + GTID..."
    run_sql "$svc" "START SLAVE; SET GLOBAL read_only=ON; SET GLOBAL gtid_strict_mode=ON;"

    echo ">> Checking Replica Status on $svc..."
    sleep "$STATUS_DELAY"
    STATUS="$(show_slave_status "$svc")"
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
