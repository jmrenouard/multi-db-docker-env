#!/bin/bash
set -euo pipefail

# Generate TLS certificates for Patroni PostgreSQL cluster via mdb pki
ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
SSL_DIR="$ROOT_DIR/ssl/patroni"
mkdir -p "$SSL_DIR"

echo "=========================================================="
echo "🔐 Patroni PostgreSQL TLS Certificate Generator"
echo "=========================================================="

can_run_mdb() {
    [ -x "$ROOT_DIR/mdb" ] || return 1
    if command -v go >/dev/null 2>&1; then return 0; fi
    [ -x "$ROOT_DIR/bin/mdb" ] && [ -z "$(find "$ROOT_DIR/cmd" "$ROOT_DIR/pkg" -name '*.go' -newer "$ROOT_DIR/bin/mdb" 2>/dev/null | head -n 1)" ] && [ ! "$ROOT_DIR/go.mod" -nt "$ROOT_DIR/bin/mdb" ]
}

if can_run_mdb; then
    (cd "$ROOT_DIR" && "$ROOT_DIR/mdb" pki gen patroni "$@")
elif command -v go >/dev/null 2>&1; then
    (cd "$ROOT_DIR" && go run ./cmd/mdb pki gen patroni "$@")
elif [ -f "$ROOT_DIR/scripts/patroni/generate_certs.sh" ]; then
    CERT_DIR="$SSL_DIR" bash "$ROOT_DIR/scripts/patroni/generate_certs.sh"
else
    echo "❌ ERROR: mdb pki and generate_certs.sh unavailable" >&2
    exit 1
fi

echo "✅ Patroni TLS certificates generated in $SSL_DIR/"
echo "=========================================================="
