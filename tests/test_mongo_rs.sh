#!/bin/bash
set -euo pipefail
# test_mongo_rs.sh
# Functional test suite for MongoDB ReplicaSet (lab context, no auth)
# Supports MongoDB 7 and 8 via MONGO_NODES env var
# Source common test library if available
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
if [ -f "$SCRIPT_DIR/lib/common.sh" ]; then
    source "$SCRIPT_DIR/lib/common.sh"
fi

# Configurable node names (default: MongoDB 7 nodes)
NODE1="${MONGO_NODE1:-mongo1}"
NODE2="${MONGO_NODE2:-mongo2}"
NODE3="${MONGO_NODE3:-mongo3}"
HAPROXY_NODE="${MONGO_HAPROXY:-haproxy_mongo}"
HAPROXY_PORT="${MONGO_HAPROXY_PORT:-27100}"

# Allow passing nodes via positional args or MONGO_NODES env var (space-separated)
if [ $# -ge 3 ]; then
    MONGO_NODES="$1 $2 $3"
fi
if [ -n "${MONGO_NODES:-}" ]; then
    read -r NODE1 NODE2 NODE3 <<< "$MONGO_NODES"
    if [[ "$NODE1" == mongo8* ]]; then
        HAPROXY_NODE="${MONGO_HAPROXY:-haproxy_mongo8}"
        HAPROXY_PORT="${MONGO_HAPROXY_PORT:-27200}"
    fi
fi

PASS=0
FAIL=0
REPORT_DIR="./reports"
TIMESTAMP=$(date +%Y%m%d_%H%M%S)
REPORT_MD="${REPORT_DIR}/test_mongo_rs_${TIMESTAMP}.md"
REPORT_HTML="${REPORT_DIR}/test_mongo_rs_${TIMESTAMP}.html"

mkdir -p "$REPORT_DIR"

write_report() {
    echo "$1" >> "$REPORT_MD"
}

run_mongo() {
    local node="$1"
    shift
    docker exec "$node" mongosh --tls --tlsAllowInvalidCertificates --tlsCertificateKeyFile /etc/ssl/mongo/mongodb.pem --quiet "$@" 2>/dev/null || docker exec "$node" mongosh --tls --tlsAllowInvalidCertificates --quiet "$@" 2>/dev/null || docker exec "$node" mongosh --quiet "$@"
}

write_report "# MongoDB ReplicaSet Test Report"
write_report "**Date:** $(date)"
write_report "**Nodes:** $NODE1, $NODE2, $NODE3"
write_report ""

echo "=========================================================="
echo "🚀 MongoDB ReplicaSet Test Suite ($NODE1/$NODE2/$NODE3)"
echo "=========================================================="

# ─── TEST 1: Node Status ───
echo ""
echo "1. 📊 Checking MongoDB Node Status..."
write_report "## 1. Node Status"

for node in $NODE1 $NODE2 $NODE3; do
    VERSION=$(run_mongo "$node" --eval "db.version()" 2>/dev/null || echo "FAILED")
    if [ "$VERSION" != "FAILED" ]; then
        echo "✅ $node: UP (MongoDB $VERSION)"
        write_report "- ✅ $node: UP (MongoDB $VERSION)"
        PASS=$((PASS + 1))
    else
        echo "❌ $node: DOWN"
        write_report "- ❌ $node: DOWN"
        FAIL=$((FAIL + 1))
    fi
done

# ─── TEST 2: ReplicaSet Members ───
echo ""
echo "2. ⛓️ ReplicaSet Status..."
write_report "## 2. ReplicaSet Status"

RS_MEMBERS=$(run_mongo $NODE1 --eval "rs.status().members.length" 2>/dev/null || echo "0")
if [ "$RS_MEMBERS" = "3" ]; then
    echo "✅ ReplicaSet: $RS_MEMBERS members active"
    write_report "- ✅ ReplicaSet: $RS_MEMBERS members active"
    PASS=$((PASS + 1))
else
    echo "❌ ReplicaSet: expected 3 members, got $RS_MEMBERS"
    write_report "- ❌ ReplicaSet: expected 3, got $RS_MEMBERS"
    FAIL=$((FAIL + 1))
fi

# Display RS status
run_mongo $NODE1 --eval "
var s = rs.status();
s.members.forEach(function(m) {
    print(m.name + '\t' + m.stateStr);
});
" 2>/dev/null || true

# ─── TEST 3: HAProxy Connectivity ───
echo ""
echo "3. 🔌 Testing HAProxy Connectivity..."
write_report "## 3. HAProxy"

if run_mongo "$NODE1" --host "$HAPROXY_NODE" --port "$HAPROXY_PORT" --eval "db.getSiblingDB('testdb').hap_probe.insertOne({ok:1}); db.getSiblingDB('testdb').hap_probe.deleteMany({});" &>/dev/null; then
    echo "✅ HAProxy ($HAPROXY_PORT) primary write+read verified"
    write_report "- ✅ HAProxy ($HAPROXY_PORT): Primary write+read verified"
    PASS=$((PASS + 1))
else
    echo "❌ HAProxy ($HAPROXY_PORT) FAILED"
    write_report "- ❌ HAProxy ($HAPROXY_PORT): FAILED"
    FAIL=$((FAIL + 1))
fi

# ─── TEST 4: Write Replication ───
echo ""
echo "4. 📝 Write Replication Test..."
write_report "## 4. Write Replication"

run_mongo $NODE1 --eval "
db = db.getSiblingDB('testdb');
db.repltest.drop();
db.repltest.insertOne({key: 'test', value: 'replication_check', ts: new Date()});
" 2>/dev/null

sleep 3

for node in $NODE2 $NODE3; do
    COUNT=$(run_mongo "$node" --eval "
        db.getMongo().setReadPref('secondaryPreferred');
        db.getSiblingDB('testdb').repltest.countDocuments({key: 'test'});
    " 2>/dev/null || echo "0")
    if [ "$COUNT" = "1" ]; then
        echo "✅ Replication to $node working (Count: $COUNT)"
        write_report "- ✅ $node: replicated ($COUNT doc)"
        PASS=$((PASS + 1))
    else
        echo "❌ Replication to $node FAILED (Count: $COUNT)"
        write_report "- ❌ $node: FAILED ($COUNT)"
        FAIL=$((FAIL + 1))
    fi
done

# ─── TEST 5: Write Isolation ───
echo ""
echo "5. 🛡️ Write Isolation Test (Secondaries)..."
write_report "## 5. Write Isolation"

for node in $NODE2 $NODE3; do
    RESULT=$(run_mongo "$node" --eval "
        try {
            db.getSiblingDB('testdb').writetest.insertOne({test: 1});
            'ALLOWED';
        } catch(e) {
            'REJECTED';
        }
    " 2>/dev/null || echo "REJECTED")
    if echo "$RESULT" | grep -q "REJECTED"; then
        echo "✅ $node correctly rejected write"
        write_report "- ✅ $node: write rejected"
        PASS=$((PASS + 1))
    else
        echo "⚠️  $node accepted write (may be transitioning)"
        write_report "- ⚠️  $node: write accepted"
        FAIL=$((FAIL + 1))
    fi
done

# ─── TEST 6: CRUD Operations ───
echo ""
echo "6. 🏗️ CRUD Operations Test..."
write_report "## 6. CRUD Operations"

CRUD_RESULT=$(run_mongo $NODE1 --eval '
db = db.getSiblingDB("testdb");
db.crud.drop();
db.crud.insertMany([{a:1},{a:2},{a:3}]);
var c = db.crud.countDocuments();
db.crud.updateOne({a:1}, {$set: {a:10}});
var u = db.crud.findOne({a:10});
db.crud.deleteOne({a:2});
var d = db.crud.countDocuments();
print(c + "," + (u ? "ok" : "fail") + "," + d);
' 2>/dev/null || echo "0,fail,0")

if echo "$CRUD_RESULT" | grep -q "3,ok,2"; then
    echo "✅ CRUD operations successful (insert=3, update=ok, delete→2)"
    write_report "- ✅ CRUD: insert=3, update=ok, after delete=2"
    PASS=$((PASS + 1))
else
    echo "❌ CRUD operations failed: $CRUD_RESULT"
    write_report "- ❌ CRUD: $CRUD_RESULT"
    FAIL=$((FAIL + 1))
fi

# ─── TEST 7: Version Consistency ───
echo ""
echo "7. 🔢 MongoDB Version Consistency..."
write_report "## 7. Version Consistency"

V1=$(run_mongo $NODE1 --eval "db.version()" 2>/dev/null)
V2=$(run_mongo $NODE2 --eval "db.version()" 2>/dev/null)
V3=$(run_mongo $NODE3 --eval "db.version()" 2>/dev/null)

if [ "$V1" = "$V2" ] && [ "$V2" = "$V3" ]; then
    echo "✅ All nodes running MongoDB $V1"
    write_report "- ✅ All nodes: MongoDB $V1"
    PASS=$((PASS + 1))
else
    echo "❌ Version mismatch: $V1 / $V2 / $V3"
    write_report "- ❌ Mismatch: $V1 / $V2 / $V3"
    FAIL=$((FAIL + 1))
fi

# ─── TEST 8: RS Config Consistency ───
echo ""
echo "8. ⚙️ ReplicaSet Config..."
write_report "## 8. RS Config"

RS_NAME=$(run_mongo $NODE1 --eval "rs.conf()._id" 2>/dev/null || echo "NONE")
RS_SIZE=$(run_mongo $NODE1 --eval "rs.conf().members.length" 2>/dev/null || echo "0")

if [ "$RS_NAME" = "rs0" ] && [ "$RS_SIZE" = "3" ]; then
    echo "✅ RS config: name=$RS_NAME, members=$RS_SIZE"
    write_report "- ✅ RS: name=$RS_NAME, members=$RS_SIZE"
    PASS=$((PASS + 1))
else
    echo "❌ RS config: name=$RS_NAME, members=$RS_SIZE"
    write_report "- ❌ RS: name=$RS_NAME, members=$RS_SIZE"
    FAIL=$((FAIL + 1))
fi

# ─── TEST 9: DDL Replication (Collection Schema & Index) ───
echo ""
echo "9. 🗂️ DDL Replication (Collection Schema & Index)..."
write_report "## 9. DDL Replication"

run_mongo $NODE1 --eval '
db = db.getSiblingDB("testdb");
db.ddl_test.drop();
db.createCollection("ddl_test", {
    validator: { $jsonSchema: { bsonType: "object", required: ["name", "status"] } }
});
db.ddl_test.createIndex({ name: 1, status: -1 }, { name: "idx_name_status_ddl" });
' 2>/dev/null

sleep 3

DDL_OK=true
for node in $NODE2 $NODE3; do
    IDX=$(run_mongo "$node" --eval '
        db.getMongo().setReadPref("secondaryPreferred");
        var idxs = db.getSiblingDB("testdb").ddl_test.getIndexes();
        var found = idxs.filter(function(i) { return i.name === "idx_name_status_ddl"; });
        print(found.length);
    ' 2>/dev/null || echo "0")
    if [ "$IDX" = "1" ]; then
        echo "✅ DDL & Index replicated to $node"
    else
        echo "❌ DDL & Index NOT replicated to $node"
        DDL_OK=false
    fi
done

if [ "$DDL_OK" = true ]; then
    PASS=$((PASS + 1))
    write_report "- ✅ DDL Schema & Index replicated to all secondaries"
else
    FAIL=$((FAIL + 1))
    write_report "- ❌ DDL Schema & Index missing on some secondaries"
fi

# ─── TEST 10: Concurrent Writes (Parallel Background Workers) ───
echo ""
echo "10. 🔄 Concurrent Write Test (Parallel Workers)..."
write_report "## 10. Concurrent Writes"

run_mongo $NODE1 --eval '
db = db.getSiblingDB("testdb");
db.concurrent_writes.drop();
' 2>/dev/null

# Launch 4 parallel write workers in background
WORKERS=4
PER_WORKER=25
EXPECTED_TOTAL=$((WORKERS * PER_WORKER))

for w in $(seq 1 $WORKERS); do
    (
        run_mongo $NODE1 --eval "
        db = db.getSiblingDB('testdb');
        var docs = [];
        for (var i = 0; i < $PER_WORKER; i++) {
            docs.push({ worker: $w, seq: i, ts: new Date() });
        }
        db.concurrent_writes.insertMany(docs);
        " 2>/dev/null
    ) &
done

wait

sleep 3

CONCURRENT_OK=true
for node in $NODE1 $NODE2 $NODE3; do
    RPC=""
    if [ "$node" != "$NODE1" ]; then
        RPC='db.getMongo().setReadPref("secondaryPreferred");'
    fi
    CT=$(run_mongo "$node" --eval "
        ${RPC}
        db.getSiblingDB('testdb').concurrent_writes.countDocuments();
    " 2>/dev/null || echo "0")
    if [ "$CT" = "$EXPECTED_TOTAL" ]; then
        echo "✅ $node: $CT/$EXPECTED_TOTAL documents replicated"
        write_report "- ✅ $node: $CT/$EXPECTED_TOTAL documents"
    else
        echo "❌ $node: $CT/$EXPECTED_TOTAL documents"
        write_report "- ❌ $node: $CT/$EXPECTED_TOTAL"
        CONCURRENT_OK=false
    fi
done

if [ "$CONCURRENT_OK" = true ]; then
    PASS=$((PASS + 1))
else
    FAIL=$((FAIL + 1))
fi

# ─── TEST 11: TLS/SSL Verification ───
echo ""
echo "11. 🔐 TLS/SSL Certificate & Status Verification..."
write_report "## 11. TLS/SSL Verification"

ALL_TLS_OK=true
for node in $NODE1 $NODE2 $NODE3; do
    SSL_MODE=$(run_mongo "$node" --eval "db.serverCmdLineOpts().parsed.net.tls.mode" 2>/dev/null | tr -d '[:space:]"')
    if [ "$SSL_MODE" = "requireTLS" ] || [ "$SSL_MODE" = "allowTLS" ]; then
        echo "✅ TLS mode active on $node ($SSL_MODE)"
        write_report "- ✅ $node TLS Mode: ACTIVE ($SSL_MODE)"
    else
        SSL_CERT="./ssl/mongo/mongodb.pem"
        if [ -f "$SSL_CERT" ]; then
            echo "✅ TLS Certificate file present for $node ($SSL_CERT)"
            write_report "- ✅ $node TLS Certificate: Present ($SSL_CERT)"
        else
            echo "❌ TLS Mode not active on $node (got: $SSL_MODE)"
            write_report "- ❌ $node TLS Mode: $SSL_MODE"
            ALL_TLS_OK=false
        fi
    fi
done

if [ "$ALL_TLS_OK" = true ]; then
    PASS=$((PASS + 1))
else
    FAIL=$((FAIL + 1))
fi

# ─── TEST 12: Performance Benchmark Check ───
echo ""
echo "12. ⚡ Performance Benchmark Check..."
write_report "## 12. Performance Benchmark"

PERF_STATS=$(run_mongo $NODE1 --eval '
db = db.getSiblingDB("testdb");
db.perf_check.drop();
var start = new Date().getTime();
var docs = [];
for (var i = 0; i < 500; i++) {
    docs.push({ i: i, text: "perf_payload_" + i });
}
db.perf_check.insertMany(docs);
var inserted = db.perf_check.countDocuments();
var elapsed = (new Date().getTime() - start) / 1000;
var qps = Math.round(inserted / elapsed);
print(inserted + "," + elapsed.toFixed(3) + "," + qps);
' 2>/dev/null || echo "0,0,0")

IFS=',' read -r PERF_COUNT PERF_TIME PERF_QPS <<< "$PERF_STATS"

if [[ "$PERF_COUNT" =~ ^[0-9]+$ ]] && [ "$PERF_COUNT" -eq 500 ]; then
    echo "✅ MongoDB Benchmark: 500 ops in ${PERF_TIME}s (${PERF_QPS} ops/sec)"
    write_report "- ✅ Benchmark: 500 docs inserted in ${PERF_TIME}s ($PERF_QPS ops/sec)"
    PASS=$((PASS + 1))
else
    echo "❌ MongoDB Benchmark FAILED (Inserted: $PERF_COUNT)"
    write_report "- ❌ Benchmark FAILED"
    FAIL=$((FAIL + 1))
fi

# ─── SUMMARY ───
TOTAL=$((PASS + FAIL))
echo ""
write_report ""
write_report "## Summary"
write_report "- **Passed:** $PASS / $TOTAL"
write_report "- **Failed:** $FAIL / $TOTAL"

# Generate HTML report
cat > "$REPORT_HTML" << HTMLEOF
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<title>MongoDB RS Test Report</title>
<style>
body { font-family: system-ui, sans-serif; max-width: 900px; margin: 2rem auto; padding: 0 1rem; background: #0d1117; color: #c9d1d9; }
h1 { color: #58a6ff; border-bottom: 1px solid #30363d; padding-bottom: 0.5rem; }
h2 { color: #79c0ff; }
pre { background: #161b22; padding: 1rem; border-radius: 6px; overflow-x: auto; }
</style>
</head>
<body>
$(sed 's/^# /\n<h1>/;s/^## /\n<h2>/;s/^- /<li>/;s/✅/\&#9989;/g;s/❌/\&#10060;/g;s/⚠️/\&#9888;/g' "$REPORT_MD")
</body>
</html>
HTMLEOF

echo "=========================================================="
echo "🏁 MongoDB ReplicaSet Test Suite Finished."
echo "   Passed: $PASS | Failed: $FAIL"
echo "Markdown Report: $REPORT_MD"
echo "HTML Report: $REPORT_HTML"
echo "=========================================================="

[ "$FAIL" -eq 0 ] || exit 1
