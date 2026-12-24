#!/usr/bin/env bash
# Sequential functional limits (L1-L8 + T11-T18 + PG 18/19 probes) matrix runner.
set -euo pipefail

export LIMITS_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$LIMITS_ROOT"
if [ -f .env ]; then
  set -a
  # shellcheck disable=SC1091
  . ./.env
  set +a
fi
export PYTHONDONTWRITEBYTECODE=1
export PG_LAB_PASSWORD="${DB_ROOT_PASSWORD:-${PG_LAB_PASSWORD:-rootpass}}"
export DB_ROOT_PASSWORD="$PG_LAB_PASSWORD"
export LIMITS_OUT_DIR="${LIMITS_OUT_DIR:-${LIMITS_ROOT}/reports}"

exec python3 "$LIMITS_ROOT/scripts/test_pg_limits_lib.py" "$@"
