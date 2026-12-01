#!/bin/bash
set -euo pipefail

# Generate TLS certificates for MySQL InnoDB Cluster (8.4 and 9.7)
SSL_DIR="./ssl/innodb"
SSL97_DIR="./ssl/innodb97"
mkdir -p "$SSL_DIR" "$SSL97_DIR"

echo "=========================================================="
echo "🔐 MySQL InnoDB Cluster TLS Certificate Generator"
echo "=========================================================="

check_certificates() {
    [ -f "$1/ca-cert.pem" ] && \
    [ -f "$1/server-cert.pem" ] && \
    [ -f "$1/server-key.pem" ] && \
    openssl verify -CAfile "$1/ca-cert.pem" "$1/server-cert.pem" >/dev/null 2>&1
}

SANS="DNS:localhost,DNS:mysql1,DNS:mysql2,DNS:mysql3,DNS:mysql_node1,DNS:mysql_node2,DNS:mysql_node3,DNS:haproxy_innodb,DNS:mysql97_node1,DNS:mysql97_node2,DNS:mysql97_node3,DNS:haproxy_innodb97,IP:127.0.0.1"
for d in "$SSL_DIR" "$SSL97_DIR"; do
    if [ "${1:-}" != "--force" ] && check_certificates "$d"; then
        echo "✅ InnoDB TLS certificates in $d already valid. Skipping."
        continue
    fi
    mkdir -p "$d"
    bash "$(dirname "$0")/gen_pki.sh" --dir "$d" --cn "MySQL-InnoDB" --san "$SANS" "$@"
done
