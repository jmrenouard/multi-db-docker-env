#!/bin/bash
set -euo pipefail

# Script to generate SSL certificates for MariaDB Cluster
# Highly inspired by MariaDB documentation and best practices

SSL_DIR="./ssl"
mkdir -p "$SSL_DIR"

echo "=========================================================="
echo "🔐 MariaDB SSL Certificate Generator"
echo "=========================================================="

# Function to check if certificates exist and are valid
check_certificates() {
    [ -f "$SSL_DIR/ca-cert.pem" ] && \
    [ -f "$SSL_DIR/ca-key.pem" ] && \
    [ -f "$SSL_DIR/server-cert.pem" ] && \
    [ -f "$SSL_DIR/server-key.pem" ] && \
    [ -f "$SSL_DIR/client-cert.pem" ] && \
    [ -f "$SSL_DIR/client-key.pem" ] && \
    openssl verify -CAfile "$SSL_DIR/ca-cert.pem" "$SSL_DIR/server-cert.pem" >/dev/null 2>&1 && \
    openssl verify -CAfile "$SSL_DIR/ca-cert.pem" "$SSL_DIR/client-cert.pem" >/dev/null 2>&1 || return 1
    local san_ext
    if ! san_ext="$(openssl x509 -noout -ext subjectAltName -in "$SSL_DIR/server-cert.pem" 2>/dev/null)"; then
        return 1
    fi
    if ! printf '%s\n' "$san_ext" | grep -Eq '(^|[[:space:],])DNS:haproxy_galera([[:space:],]|$)' || \
       ! printf '%s\n' "$san_ext" | grep -Eq '(^|[[:space:],])DNS:haproxy_repli([[:space:],]|$)'; then
        return 1
    fi
}

if [ "${1:-}" != "--force" ] && check_certificates; then
    echo "✅ SSL Certificates already exist and are valid. Skipping generation."
    echo "=========================================================="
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

if can_run_mdb; then
    exec "$ROOT_DIR/mdb" pki gen mariadb "$@"
fi
exec bash "$(dirname "$0")/gen_pki.sh" --dir "$SSL_DIR" --cn "MariaDB" --san "DNS:localhost,DNS:mariadb,DNS:galera_01,DNS:galera_02,DNS:galera_03,DNS:mariadb_01,DNS:mariadb_02,DNS:mariadb_03,DNS:haproxy_galera,DNS:haproxy_repli,IP:127.0.0.1" "$@"
