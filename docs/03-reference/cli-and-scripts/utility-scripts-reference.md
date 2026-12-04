# Utility Scripts Reference

Shell, Python, and PKI helper scripts under `scripts/` (prefer `./mdb` for unified orchestration).

## Backup and Restore Scripts

| Script | Signature | Behavior |
|---|---|---|
| `scripts/backup_logical.sh` | `[galera\|repli] [database_name\|--all-databases]` | Compressed `mariadb-dump` (`pigz`) with routines, triggers, and events. |
| `scripts/restore_logical.sh` | `[galera\|repli] [backup_filename.sql.gz]` | Restores compressed SQL dump from container `/backups`. |
| `scripts/backup_physical.sh` | `[galera\|repli]` | Hot `mariabackup` snapshot prepared and archived as `.tar.gz`. |
| `scripts/restore_physical.sh` | `[galera\|repli] [backup_filename.tar.gz]` | Stops MariaDB on `galera_01` / `mariadb_01` and restores `/var/lib/mysql`. |

**CAUTION:** Back up required databases before you run `restore_physical.sh`. This script stops MariaDB and overwrites `/var/lib/mysql`.

## Security and PKI Scripts

- **`scripts/gen_pki.sh`**: Unified OpenSSL PKI and SAN generator (`0600` keys, `0644` certs).
  - Flags: `--dir PATH`, `--cn NAME`, `--san SAN_LIST`, `--mode mariadb|single|standard`, `--combine FILE`, `--chown UID:GID`, `--force`.
- **Topology SSL scripts**: `scripts/gen_ssl.sh` (`ssl/`), `scripts/gen_ssl_innodb.sh`, `scripts/gen_ssl_pgpool.sh`, `scripts/gen_ssl_mongo.sh`, `scripts/patroni/generate_certs.sh` (`certs_patroni/`).

## Setup, Audit, and Release Helpers

| Script | Flags / Inputs | Purpose & Outputs |
|---|---|---|
| `scripts/setup_repli.sh` | `.env`, `REPLI_USER`/`REPLI_PASS` | `mariadb-dump --master-data=1`, `START SLAVE`, `read_only=ON`, `gtid_strict_mode=ON`. |
| `scripts/gen_profiles.sh` | — | Generates `profile_galera` and `profile_repli` container shell aliases. |
| `scripts/start_mariadb.sh` | `MARIADB_GALERA_BOOTSTRAP` | `mariadb-install-db`, `/docker-entrypoint-initdb.d/`, `--wsrep-new-cluster` guard. |
| `scripts/run_mysqltuner.sh` | `--topology|-t`, `--port|-p`, `MYSQLTUNER_PATH` | Audits MySQL/MariaDB stacks into `reports/mysqltuner_<topo>_<ts>.txt`. |
| `scripts/aggregate_reports.sh` | `reports/*.html` / `*.json` | Writes `reports/test_all_aggregated_<ts>.html` and `latest_aggregated_report.html`. |
| `scripts/release_notes.py` | `--tag`, `--check` | Validates `VERSION`, `Changelog`, and release tags for `.github/workflows/release.yml`. |
| `interactive_runner.py`, `mysql_docker.py` | `-i, -a, -l en\|fr` / `list\|start\|stop\|rm\|info` | Legacy `v3.0`-deprecated Python helpers (prefer `./mdb interactive`). |

See [MDB CLI and Makefile Reference](mdb-cli-and-makefile-reference.md) and [Environment and TLS Matrix](../configuration/environment-and-tls-matrix.md).
