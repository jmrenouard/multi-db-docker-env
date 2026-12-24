# MDB CLI and Makefile Reference

CLI (`./mdb`, `mdb.cmd`) and [Makefile](../../../Makefile).

## `./mdb` Commands

| Command | Flags / Args | Purpose |
|---|---|---|
| `catalog` | `[--category standalone\|cluster] [--engine <e>] [--eol] [--all] [--json]` | List active or EOL envs (`aliases`: `list`, `envs`, `environments`, `topologies`). |
| `up` / `start` / `setup` | `<env>` (`mariadb114` default) | Ensure PKI, guard EOL, start/setup. |
| `down` / `stop` | `[env\|all]` | Stop target or all stacks. |
| `status` / `info` / `logs` | `[env\|svc] [--json] [--tail N] [-f]` | Show containers and logs. |
| `client` / `mycnf` / `interactive` | `[env]` / `[-a\|-i] [-l en\|fr]` | DB shell, `~/.my.cnf` (`~/.my.cnf.bak` backup), wizard (`alias`: `wizard`). |
| `lint` / `doctor` / `config` | `[--env <path>]` | Check `.sh` + Compose, tools, `.env`. |
| `test <env>` | `[--suite]` | Health check (`--suite`: cluster `test_*.sh`). |
| `bench <env>` | `[--workload <w>] [--threads <n>] [--duration <d>]` | Run Sysbench, PG, or Mongo bench. |
| `pki` / `images` | `<generate\|verify> [topo] [--dir <d>]` / `<list\|build\|pull\|check>` | Manage PKI and 32 images. |
| `backup` / `restore` / `clean` | `<galera\|repli> [db\|file] [--physical]` / `<target>` | Dumps, MariaBackup, cleanup. |
| `inject` / `audit` / `report` | `<employees\|sakila>` / `<galera\|innodb\|repli\|all>` / `[--json\|--html]` | Seed DBs, MySQLTuner, reports. |
| `ui` | `[env] [--port 8090] [--stats-port N] [--test-db DIR]` | Serve local Web UI ([Web UI Reference](webui-api-and-admin-reference.md)). |

## `Makefile` Compatibility Wrappers

### Global, Build, Injection, and Cleanup Targets

| Target | Purpose |
|---|---|
| `make help`, `make catalog`, `make doctor`, `make status`, `make info`, `make logs`, `make client`, `make mycnf`, `make interactive`, `make start`, `make stop` | Delegate core operations to `./mdb` (`start` uses `DEFAULT_SERVICE`, `logs` accepts `service=<name>`). |
| `make lint`, `make test`, `make verify`, `make test-config` | Validate `.sh` scripts, Compose files, `.env`, SSL, and profiles. |
| `make build-go`, `make test-go`, `make build-image`, `make install-client` | Build `bin/mdb`, run `go test ./...`, build `mariadb_ssh:004`, or install host client. |
| `make test-all`, `make test-all-topologies`, `make test-all-report`, `make test-failover`, `make test-backup-restore` | Run multi-version, HA, failover, backup/restore suites, and aggregate HTML reports. |
| `make gen-ssl-all`, `make check-ssl-all`, `make gen-ssl`, `make renew-ssl-galera`, `make renew-ssl-repli`, `make gen-profiles` | Generate/verify PKI, rotate Galera/Repli TLS with `FLUSH SSL`, and write shell profiles. |
| `make inject`, `make inject-employees`, `make inject-sakila`, `make inject-data`, `make sync-test-db` | Inject `employees`/`sakila` datasets or sync `test_db` submodule. |
| `make clean-ssl`, `make clean-reports`, `make clean-galera`, `make clean-repli`, `make clean-data` | Purge certs, reports, cluster data, or all data/backups/SSL. |

CAUTION: Save required backups before you run `make clean-data`, `make clean-galera`, or `make clean-repli`. These commands delete all database data, backups, and local SSL directories permanently.

### Standalone and Decommissioned EOL Targets

- Active standalone targets: `make mysql97`, `make mysql84`, `make mariadb123`, `make mariadb118`, `make mariadb114`, `make mariadb1011`, `make percona84`, `make postgres19`, `make postgres18`, `make postgres17`, `make postgres16`, `make postgres15`.
- Decommissioned EOL targets (`mysql57`, `mysql80`, `mysql96`, `mariadb106`, `percona80`) print their EOL date and replacement, then exit `1` ([Supported Products](../architecture-specs/supported-products-and-eol-matrix.md)).

### Galera, Replication, and Cluster Targets

| Topology | Lifecycle, Test, and Operations Targets |
|---|---|
| **Galera** | `make up-galera` (`galera-up`), `make bootstrap-galera`, `make emergency-galera` (`NODE=1`), `make down-galera` (`galera-down`), `make galera-status` (`check-galera`), `make logs-galera` (`galera-logs`), `make full-galera`, `make test-galera`, `make test-lb-galera`, `make test-perf-galera` (`PROFILE=light ACTION=run`), `make backup-galera`, `make backup-phys-galera`, `make restore-galera`, `make restore-phys-galera`, `make inject-employee-galera`, `make inject-sakila-galera`, `make logs-error-galera`, `make follow-error-galera`, `make logs-slow-galera`, `make follow-slow-galera` (`NODE=1..3`). |
| **Replication** | `make up-repli` (`repli-up`), `make setup-repli`, `make emergency-repli` (`NODE=1`), `make down-repli` (`repli-down`), `make repli-status` (`check-repli`), `make logs-repli` (`repli-logs`), `make full-repli`, `make test-repli`, `make test-perf-repli`, `make backup-repli`, `make backup-phys-repli`, `make restore-repli`, `make restore-phys-repli`, `make inject-employee-repli`, `make inject-sakila-repli`, `make logs-error-repli`, `make follow-error-repli`, `make logs-slow-repli`, `make follow-slow-repli`. |
| **Patroni** | `make patroni-up`, `make patroni-down`, `make patroni-status`, `make patroni-logs`, `make patroni-ps`, `make test-patroni`. |
| **PgPool-II** | `make pgpool-up`, `make pgpool-down`, `make pgpool-status`, `make pgpool-logs`, `make pgpool-ps`, `make test-pgpool`. |
| **InnoDB GR** | `make innodb-up`, `make innodb-down`, `make innodb-status`, `make innodb-logs`, `make innodb-ps`, `make test-innodb`, `make innodb97-up`, `make innodb97-down`, `make innodb97-status`, `make innodb97-logs`, `make innodb97-ps`, `make test-innodb97`. |
| **MongoDB** | `make mongo-up`, `make mongo-down`, `make mongo-status`, `make test-mongo`, `make test-perf-mongo`, `make mongo8-up`, `make mongo8-down`, `make mongo8-status`, `make test-mongo8`. |
| **MySQLTuner** | `make mysqltuner-galera`, `make mysqltuner-innodb`, `make mysqltuner-repli`, `make mysqltuner-all`. |

### 16 PostgreSQL Replication, Multi-Master, and Distributed SQL Stacks

Stacks: `pg17-baseline`, `pg-streaming`, `pg-logical`, `pg-birep`, `pgedge`, `bucardo`, `citus`, `cockroach`, `yugabyte`, `pg18-streaming`, `pg18-logical`, `pg18-birep`, `pg19-streaming`, `pg19-logical`, `pg19-birep`, `yt-cluster`.

- Lifecycle & tests: `make <stack>-up`, `make <stack>-down`, `make up-<stack>`, `make setup-<stack>`, `make down-<stack>`, `make <stack>-status`, `make <stack>-ps`, `make <stack>-logs`, `make test-<stack>` (`<stack>-test`).
- Extended matrix & benchmarks: `make test-pg-extended` (`T11`–`T18`), `make bench-pg-multimaster`, `make bench-pg-v2`, `make bench-pg18`, `make bench-pg19`, `make bench-yt-cluster`, `make bench-pg-optimized`, `make clean-pg18`, `make clean-pg19`.

## Exit Codes

| Code | Meaning |
|---|---|
| `0` | Success. |
| `1` | Runtime, EOL, Compose, or test error. |
| `2` | Invalid CLI flag (`flag.ExitOnError`). |
