#!/bin/bash
set -euo pipefail

# Multi-Topology SSL/TLS Security Audit
echo "=========================================================="
echo "🛡️  Multi-Topology SSL/TLS Security Audit"
echo "=========================================================="

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

run_mdb() {
    if [ -x "$REPO_ROOT/mdb" ] && { [ -x "$REPO_ROOT/bin/mdb" ] || command -v go >/dev/null 2>&1; }; then
        "$REPO_ROOT/mdb" "$@"
    elif command -v go >/dev/null 2>&1; then
        (cd "$REPO_ROOT" && go run ./cmd/mdb "$@")
    else
        return 127
    fi
}

AUDIT_DIR="${SSL_AUDIT_DIR:-}"
TMP_SSL=""
cleanup() { [ -n "$TMP_SSL" ] && rm -rf "$TMP_SSL"; }
trap cleanup EXIT

echo "0. Generating PKI certificates for audit..."
if [ -z "$AUDIT_DIR" ]; then
    TMP_SSL="$(mktemp -d)"
    if run_mdb pki gen all --dir "$TMP_SSL"; then
        AUDIT_DIR="$TMP_SSL"
        echo "✅ PKI certificates generated via mdb pki gen all"
    else
        rc=$?
        [ "$rc" -eq 127 ] || exit "$rc"
        AUDIT_DIR="$REPO_ROOT/ssl"
        if [ ! -d "$AUDIT_DIR" ]; then
            echo "⚠️ mdb/go unavailable. Falling back to scripts/gen_ssl.sh..."
            bash "$REPO_ROOT/scripts/gen_ssl.sh"
        fi
    fi
fi

DIRS_CHECKED=0
CERTS_CHECKED=0
KEYS_CHECKED=0

for d in "$AUDIT_DIR" "$AUDIT_DIR"/*; do
    [ -d "$d" ] || continue
    CA=""
    for c in "$d/ca.crt" "$d/ca-cert.pem" "$d/ca.pem"; do
        [ -f "$c" ] && { CA="$c"; break; }
    done
    [ -n "$CA" ] || continue
    DIRS_CHECKED=$((DIRS_CHECKED + 1))

    for cert in "$d"/*.crt "$d"/*-cert.pem; do
        [ -f "$cert" ] || continue
        base="$(basename "$cert")"
        case "$base" in ca.crt|ca-cert.pem|ca.pem) continue ;; esac

        if ! openssl verify -CAfile "$CA" "$cert" >/dev/null 2>&1; then
            echo "❌ Certificate chain failed: $cert (CA: $CA)" >&2
            exit 1
        fi
        EXPIRY=$(openssl x509 -enddate -noout -in "$cert" | cut -d= -f2)
        if ! openssl x509 -checkend 0 -noout -in "$cert" >/dev/null 2>&1; then
            echo "❌ Certificate expired: $cert ($EXPIRY)" >&2
            exit 1
        fi
        CERTS_CHECKED=$((CERTS_CHECKED + 1))

        case "$base" in
            *-cert.pem) key="$d/${base%-cert.pem}-key.pem" ;;
            *) key="$d/${base%.crt}.key" ;;
        esac
        if [ -f "$key" ]; then
            CERT_PUB=$(openssl x509 -noout -pubkey -in "$cert" | openssl md5)
            KEY_PUB=$(openssl pkey -pubout -in "$key" 2>/dev/null | openssl md5)
            if [ "$CERT_PUB" != "$KEY_PUB" ]; then
                echo "❌ Key mismatch for $cert vs $key" >&2
                exit 1
            fi
            KEYS_CHECKED=$((KEYS_CHECKED + 1))
        fi
    done
    echo "✅ $(basename "$d") verified against $(basename "$CA")"
done

[ "$DIRS_CHECKED" -gt 0 ] && [ "$CERTS_CHECKED" -gt 0 ] || {
    echo "❌ No TLS certificates verified!" >&2
    exit 1
}
if [ -n "$TMP_SSL" ] && [ "$AUDIT_DIR" = "$TMP_SSL" ] && [ "$DIRS_CHECKED" -lt 24 ]; then
    echo "❌ Expected at least 24 TLS directories from mdb pki gen all, got $DIRS_CHECKED!" >&2
    exit 1
fi

if run_mdb pki verify all --dir "$AUDIT_DIR"; then
    echo "✅ mdb pki verify all passed"
else
    rc=$?
    [ "$rc" -eq 127 ] || exit "$rc"
fi

echo -e "\n=========================================================="
echo "🎉 SSL Security Audit Passed! (dirs=$DIRS_CHECKED certs=$CERTS_CHECKED keys=$KEYS_CHECKED)"
echo "=========================================================="
