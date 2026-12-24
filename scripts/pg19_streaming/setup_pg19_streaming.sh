#!/usr/bin/env bash
# Setup PostgreSQL 19 physical streaming replication (async or sync mode).
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
exec env PG_LABEL="pg19-streaming" PRI="pg19_stream_primary" STB="pg19_stream_standby" SLOT="slot_pg19_standby" SHOW_IOM=1 \
    bash "${SCRIPT_DIR}/../pg_common/setup_streaming.sh" "$@"
