#!/usr/bin/env bash
# Setup PostgreSQL 19 native uni-directional logical replication (pub -> sub).
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
exec env PUB="pg19_logical_pub" SUB="pg19_logical_sub" PUB_NAME="pub_pg19_logical" SUB_NAME="sub_pg19_logical" SHOW_SUBSTREAM=1 \
    bash "${SCRIPT_DIR}/../pg_common/setup_logical.sh" "$@"
