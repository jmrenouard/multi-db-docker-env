#!/usr/bin/env bash
# Setup bidirectional logical replication on two PostgreSQL 19 nodes.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
exec env N1="pg19_birep_node1" N2="pg19_birep_node2" PUB_NAME="pub_pg19_birep" \
    bash "${SCRIPT_DIR}/../pg_common/setup_birep.sh" "$@"
