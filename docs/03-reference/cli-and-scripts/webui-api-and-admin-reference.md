# Web UI API and Admin Reference

Source: [commands_ui.go](../../../cmd/mdb/commands_ui.go) and
[server.go](../../../pkg/webui/server.go).

## CLI Invocation and Flags

```bash
./mdb ui [env] [--port 8090] [--stats-port N] [--test-db test_db]
```

| Flag / Arg | Default | Constraints | Purpose |
| :--- | :--- | :--- | :--- |
| `[env]` | Auto-detect (`innodb97` or `innodb`) | Active catalog environment ID | Target primary profile on startup. |
| `--port` | `8090` | Integer `1`–`65535` | Localhost HTTP bind port (`127.0.0.1`). |
| `--stats-port` | Profile default (`8407` / `8410`) | Integer `0`–`65535` | Override HAProxy stats port. |
| `--test-db` | `test_db` | Local directory path | Path to `test_db` sample datasets. |

## Security and Runtime Limits

| Control | Value | Scope |
| :--- | :--- | :--- |
| Bind address | `127.0.0.1:<port>` | Localhost loopback only. |
| Origin guard | `127.0.0.1`, `localhost`, `::1` | Rejects external `Origin` (`403`). |
| Response cache | `Cache-Control: no-store` | All `/api/*` endpoints. |
| Content sniffing | `X-Content-Type-Options: nosniff` | All HTTP responses. |
| SQL query cap | `64 KB` body, `500` rows, `15s` timeout | `POST /api/query` and solution queries. |
| Async job cap | `50` jobs, `200` log lines, `5m`/`10m` | Inject, lifecycle, backup, restore jobs. |
| Secret redaction | Replaces `DB_ROOT_PASSWORD` | All JSON errors and job log lines. |

## Web UI Views and Header Controls

| View / Control | Selector | Capabilities |
| :--- | :--- | :--- |
| `Overview` | `view-overview` | HAProxy frontends/backends, `/haproxy-stats` link, 3-layer node badges (`MYSQL UP`/`DOWN`, GR state, `FRONTEND`/`NOT ROUTABLE`), TLS cipher, GTID. |
| `SQL Workbench` | `view-workbench` | Independent per-node and proxy tabs, database picker, presets, `Ctrl+Enter` run, tab history. |
| `Test DBs` | `view-datasets` | `test_db` dataset availability, primary injection, replication check across cluster nodes. |
| `GR Admin` | `view-admin` | 5 sub-tabs: `GR Cluster`, `Processlist`, `Schemas`, `Users`, `Variables`. |
| `Solutions` | `view-catalog` | 32 active solutions across 7 engines, KPI bar, filters, lifecycle jobs, universal workspace. |
| `Ops & Proxies` | `view-ops` | 3 sub-tabs: `Backup & Restore`, `Client Access`, `Proxies Inspector`. |
| `Auto 5s` / `Refresh` | `#btn-auto`, `#btn-ref` | Toggle 5-second polling or trigger immediate refresh. |
| `Help: ON` / `OFF` | `#btn-help-toggle` | Show or hide inline `.help-desc` text and floating `#mdb-tooltip` overlays. |
| `EN` / `FR` | `.seg-b` | Switch UI labels between English (default) and French. |

## REST API Endpoints

### Core Telemetry, SQL Workbench, and Datasets

| Method | Path | Request / Query | Response / Codes |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/status` | None | Proxy stats, node telemetry (`proxy_rw_status`, `proxy_ro_status`, `proxy_routable`), SQL targets (`200`). |
| `POST` | `/api/query` | `{"target","database","sql"}` | Columns, rows, routed host, `read_only`, `elapsed_ms` (`200`, `400`). |
| `GET` | `/api/datasets` | None | `test_db` status, per-node schemas, recent jobs (`200`). |
| `POST` | `/api/datasets/inject` | `{"dataset"}` | Starts async MySQL GR load (`202`, `400`, `409`). |
| `GET` | `/api/jobs` | None | Recent dataset injection jobs (`200`). |
| `GET` | `/api/jobs/{id}` | Path `{id}` | Single injection job status and logs (`200`, `404`). |
| `GET` | `/haproxy-stats` | None | Native HAProxy HTML stats bridged over direct HTTP or container `socat` (`200`, `502`). |

### Group Replication and MySQL Server Admin

| Method | Path | Request / Query | Response / Codes |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/admin/gr/details` | None | Group name, mode, consistency, members, queues, HAProxy alignment (`200`). |
| `POST` | `/api/admin/gr/action` | `{"action","target","member_uuid","confirm","force"}` | `switch_primary`, `mode_multi_primary`, `mode_single_primary`, `start_gr`, `stop_gr` (`200`, `400`, `409`). |
| `GET` | `/api/admin/processlist` | `?target=<node>` | Up to 200 rows from `performance_schema.processlist` (`200`). |
| `POST` | `/api/admin/kill` | `{"target","thread_id","mode"}` | Runs `KILL QUERY` or `KILL CONNECTION` (`200`, `400`). |
| `GET` | `/api/admin/schemas` | `?target=<node>` | Databases, charset, table count, data/index MB (`200`). |
| `POST` | `/api/admin/schemas` | `{"action","name","confirm"}` | `create` or `drop` user schema on primary (`403` on system schemas). |
| `GET` | `/api/admin/users` | `?target=<node>` | Accounts from `mysql.user` with lock and TLS metadata (`200`). |
| `POST` | `/api/admin/users` | `{"action","user","host","password","role","schema","confirm"}` | `create` (`readonly`/`readwrite`/`admin`), `lock`, `unlock`, `drop` (`403` on `root`, `repl_user`, `mysql.*`). |
| `GET` | `/api/admin/variables` | `?target=<node>&prefix=<p>` | Global variables and tunable allowlist (`200`). |
| `POST` | `/api/admin/variables` | `{"target","name","value"}` | Runs allowlisted `SET GLOBAL` on target node (`200`, `400`). |

#### Allowlisted `SET GLOBAL` Variables

| Variable | Type | Allowed Values / Bounds |
| :--- | :--- | :--- |
| `group_replication_consistency` | `enum` | `EVENTUAL`, `BEFORE_ON_PRIMARY_FAILOVER`, `BEFORE`, `AFTER`, `BEFORE_AND_AFTER` |
| `group_replication_flow_control_mode` | `enum` | `QUOTA`, `DISABLED` |
| `group_replication_member_expel_timeout` | `int` | `0`–`3600` |
| `group_replication_autorejoin_tries` | `int` | `0`–`2016` |
| `group_replication_member_weight` | `int` | `0`–`100` |
| `max_connections` | `int` | `10`–`10000` |

### Solutions Control Center (32 Environments)

| Method | Path | Request / Query | Response / Codes |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/catalog/solutions` | None | 32 active solutions, engine list, container counts (`200`). |
| `POST` | `/api/catalog/lifecycle` | `{"env","action","confirm"}` | Async `up`, `stop`, `restart`, `down`, `delete`, `test` (`202`, `400`, `409`). |
| `GET` | `/api/catalog/jobs` | None | Recent catalog lifecycle and dataset jobs (`200`). |
| `GET` | `/api/catalog/jobs/{id}` | Path `{id}` | Single catalog job status and streamed logs (`200`, `404`). |
| `GET` | `/api/solution/{env}/status` | Path `{env}` | Per-node telemetry, queryable targets, switchover capability (`200`, `404`). |
| `POST` | `/api/solution/{env}/query` | `{"container","database","query"}` | Multi-engine SQL or `mongosh` execution (`200`, `400`). |
| `GET` | `/api/solution/{env}/admin` | `?container=<c>` | Sessions, databases, users, and replication telemetry (`200`). |
| `POST` | `/api/solution/{env}/admin/kill` | `{"container","pid","mode"}` | Terminate query or session on MySQL, PG, or YugabyteDB (`200`, `400`). |
| `GET` | `/api/solution/{env}/logs` | `?container=<c>&tail=<n>` | Recent container log lines (`200`). |
| `POST` | `/api/solution/{env}/node-action` | `{"container","action","confirm"}` | Per-pod `start`, `stop`, or `restart` (`200`, `400`). |
| `POST` | `/api/solution/{env}/switchover` | `{"target","confirm"}` | Switchover for `innodb`, `innodb97`, `patroni`, `mongo`, `mongo8` (`200`, `400`). |
| `GET` | `/api/solution/{env}/datasets` | Path `{env}` | Engine-compatible `test_db` datasets and install status (`200`). |
| `POST` | `/api/solution/{env}/datasets/inject` | `{"dataset","container"}` | Starts async dataset injection job (`202`, `400`, `409`). |

### Operations, Backups, Client Access, and Proxies

| Method | Path | Request / Query | Response / Codes |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/ops/backups` | None | Backup files under `./backups/` (`200`). |
| `POST` | `/api/ops/backups/create` | `{"env","database"}` | Async logical dump (`mysqldump`, `pg_dump`, `mongodump`, `ysql_dump`) (`202`). |
| `POST` | `/api/ops/backups/restore` | `{"filename","env","database","confirm"}` | Async logical restore onto target primary (`202`, `400`). |
| `POST` | `/api/ops/backups/delete` | `{"filename","confirm"}` | Removes one validated archive from `./backups/` (`200`, `400`, `404`). |
| `DELETE` | `/api/ops/backups/{file}` | Path `{file}` | Removes one validated archive (`200`, `404`). |
| `GET` | `/api/ops/jobs` | None | Recent backup and restore jobs (`200`). |
| `GET` | `/api/ops/jobs/{id}` | Path `{id}` | Single backup or restore job status and logs (`200`, `404`). |
| `GET` | `/api/ops/access` | `[?env=<id>]` | CLI, DSN URI, TLS CA path, and `docker exec` commands for proxies and pods (`200`). |
| `GET` | `/api/ops/proxies` | None | Live stats for running HAProxy, Traefik, and PgPool-II containers (`200`). |
| `GET` | `/api/ops/proxies/{ctr}/raw` | Path `{ctr}` | Raw HAProxy HTML stats, Traefik JSON, or PgPool-II JSON (`200`, `404`, `502`). |

## `test_db` Datasets Matrix (`86b3a0f`)

| Dataset ID | Engine Family | Target Schema | Source Files under `test_db/` | Injection Mode |
| :--- | :--- | :--- | :--- | :--- |
| `sakila` | MySQL / MariaDB / Percona | `sakila` | `sakila/sakila-mv-schema.sql`, `sakila-mv-data.sql` | `docker cp` + `mysql --commands` (`SOURCE`) |
| `employees` | MySQL / MariaDB / Percona | `employees` | `employees/employees.sql` | `docker cp` + `mysql --commands` (`SOURCE`) |
| `employees_partitioned` | MySQL / MariaDB / Percona | `employees` | `employees/employees_partitioned.sql` | `docker cp` + `mysql --commands` (`SOURCE`) |
| `employees_objects` | MySQL / MariaDB / Percona | `employees` | `employees/objects.sql` | Stdin pipe to `mysql` |
| `pg_employees` | PostgreSQL | `employees` | `postgresql/employees.sql` + `employees/load_*.dump` | `docker cp` + `psql` (backticks stripped) |
| `sirene` | PostgreSQL | `sirene` | `sirene/load_sirene.sql` | `docker cp` + `psql -v ON_ERROR_STOP=1` |

## Proxy and Pod Access Matrix

| Proxy / Stack | Proxy Container | RW / Entry Port | RO Port | Stats / API Port & URI | Direct Node Ports |
| :--- | :--- | :--- | :--- | :--- | :--- |
| Standalone (11 envs) | `traefik-db-proxy` | `3306` / `5432` | — | `8088` (`/api/overview`) | Container internal |
| `innodb` (MySQL 8.4) | `haproxy_innodb` | `6446` | `6447` | `8407` (`/`) | `4411`–`4413` |
| `innodb97` (MySQL 9.7) | `haproxy_innodb97` | `6946` | `6947` | `8410` (`/`) | `4911`–`4913` |
| `galera` (MariaDB) | `haproxy_galera` | `3306` | — | `8404` (`/stats`) | `3511`–`3513` |
| `repli` (MariaDB) | `haproxy_repli` | `3406` | `3407` | `8405` (`/stats`) | `3411`–`3413` |
| `patroni` (PG 17) | `haproxy-patroni` | `5000` | `5001` | `7000` (`/` HTTPS) | Container internal |
| `pgpool` (PG 17) | `pgpool`, `haproxy_pgpool` | `9999`, `5100` | `5101` | `8406` (`/stats`) | `5611`–`5613` |
| `mongo` / `mongo8` | `haproxy_mongo` / `haproxy_mongo8` | `27100` / `27200` | — | `8408` / `8409` (`/`) | `27411`–`27413` / `27511`–`27513` |
| `pg-birep` / `pg18-birep` | `haproxy_pg_birep` / `haproxy_pg18_birep` | `15440` / `15540` | — | `15449` / `15549` (`/stats`) | `15441`–`15442` / `15541`–`15542` |
| `pgedge` / `cockroach` / `yugabyte` | `haproxy_pgedge` / `haproxy_cockroach` / `haproxy_yugabyte` | `15450` / `15480` / `15470` | — | `15459` / `15489` / `15479` (`/stats`) | `15451`–`15453` / `15481`–`15483` / `15471`–`15473` |

## Group Replication Layer-7 HAProxy Health Checks

Sidecar containers `gr_healthcheck_innodb` (`10.9.0.21:9200`, `mysql:8.4`) and
`gr_healthcheck_innodb97` (`10.12.0.21:9200`, `mysql:9.7`) run non-root
(`user: mysql`) with `scripts/innodb/gr_healthcheck.py` on the internal Docker
bridge (`inter 2s`, `rise 2`, `fall 2`, `timeout check 4s`, 1-second cache TTL).

| Endpoint | HTTP `200 OK` (`L7OK` -> `UP`) | HTTP `503` (`L7STS` -> `DOWN`) | HTTP `404` |
| :--- | :--- | :--- | :--- |
| `GET /health` | Sidecar process is alive. | — | — |
| `GET /rw/<node>` | `MEMBER_STATE='ONLINE'`, `MEMBER_ROLE='PRIMARY'`, `@@read_only=0`, `@@super_read_only=0`. | `OFFLINE`, `RECOVERING`, `ERROR`, `SECONDARY`, or read-only. | Node not in `GR_NODES`. |
| `GET /ro/<node>` | `MEMBER_STATE='ONLINE'` and (`SECONDARY` or `single_primary_mode=OFF`). | `OFFLINE`, `RECOVERING`, `ERROR`, or Single-Primary writer. | Node not in `GR_NODES`. |

`GET /api/admin/gr/details` compares live HAProxy `mysql_primary` `UP` servers
against `ONLINE` writable `PRIMARY` GR members to compute
`haproxy_primary_match`.

See [Topology and Port Matrix](../architecture-specs/topology-and-port-matrix.md)
and [MDB CLI and Makefile Reference](mdb-cli-and-makefile-reference.md).
