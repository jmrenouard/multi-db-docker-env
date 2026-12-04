#!/bin/bash
set -euo pipefail

# Generate TLS certificates for MongoDB ReplicaSet
SSL_DIR="./ssl/mongo"
mkdir -p "$SSL_DIR"

echo "=========================================================="
echo "🔐 MongoDB ReplicaSet TLS Certificate Generator"
echo "=========================================================="

check_certificates() {
    [ -f "$1/ca.pem" ] && [ -f "$1/mongodb.pem" ] && \
    openssl verify -CAfile "$1/ca.pem" "$1/server.crt" >/dev/null 2>&1
}

if [ "${1:-}" != "--force" ] && check_certificates "$SSL_DIR" && check_certificates "./ssl/certs/mongo8"; then
    echo "✅ MongoDB TLS certificates already valid. Skipping."
    exit 0
fi

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
can_run_mdb() {
    [ -x "$ROOT_DIR/mdb" ] || return 1
    if command -v go >/dev/null 2>&1; then
        return 0
    fi
    [ -x "$ROOT_DIR/bin/mdb" ] && [ -z "$(find "$ROOT_DIR/cmd" "$ROOT_DIR/pkg" -name '*.go' -newer "$ROOT_DIR/bin/mdb" 2>/dev/null | head -n 1)" ] && [ ! "$ROOT_DIR/go.mod" -nt "$ROOT_DIR/bin/mdb" ]
}

SANS="DNS:localhost,DNS:mongo1,DNS:mongo2,DNS:mongo3,DNS:mongo_n1,DNS:mongo_n2,DNS:mongo_n3,DNS:mongo8_n1,DNS:mongo8_n2,DNS:mongo8_n3,DNS:haproxy_mongo,DNS:haproxy_mongo8,IP:127.0.0.1"
for pair in "$SSL_DIR:mongo" "./ssl/certs/mongo8:mongo8"; do
    d="${pair%%:*}"
    topo="${pair#*:}"
    if [ "${1:-}" != "--force" ] && check_certificates "$d"; then
        continue
    fi
    mkdir -p "$d"
    if can_run_mdb; then
        "$ROOT_DIR/mdb" pki gen "$topo" "$@"
    else
        bash "$(dirname "$0")/gen_pki.sh" --dir "$d" --cn "MongoDB-RS" --mode single --combine mongodb.pem --san "$SANS" "$@"
    fi
done
