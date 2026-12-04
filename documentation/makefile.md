# Unified CLI (`./mdb`) & Makefile Compatibility Reference 🛠️

## 🌐 Galera Cluster Commands

| Command | Description |
| :--- | :--- |
| `make up-galera` / `make galera-up` | Start the Galera cluster nodes and HAProxy. |
| `make bootstrap-galera`| Sequentially bootstrap a new cluster (sets node 1 as primary). |
| `make emergency-galera`| Emergency start of a single Galera node (Usage: `make emergency-galera NODE=1`). |
| `make down-galera` / `make galera-down` | Stop and remove the Galera cluster. |
| `make galera-status` / `make check-galera` | Inspect Galera cluster health and WSREP status. |
| `make logs-galera` / `make galera-logs` | View real-time logs for the Galera cluster. |
| `make test-galera` | Run the advanced Galera test suite (Replication, DDL, Audit, SSL). |
| `make test-lb-galera` | Run the HAProxy validation suite (Performance, Failover, Reports). |
| `make backup-galera` | Run a logical SQL backup. |
| `make backup-phys-galera`| Run a physical (MariaBackup) backup. |
| `make restore-galera` | Restore a logical SQL backup. |
| `make restore-phys-galera`| Restore a physical (MariaBackup) backup. |
| `make test-perf-galera`| Run Sysbench benchmarks (Usage: `make test-perf-galera PROFILE=light ACTION=run`). |

## 💉 Data Injection

These commands automate the deployment of a clean Galera cluster followed by the injection of sample datasets.

| Command | Description |
| :--- | :--- |
| `make inject-data` | 💉 Inject a sample database (`employees` or `sakila`) into a single-instance service. |
| `make test-all` | 🧪 Run full test suite across multiple DB versions. |
| `make sync-test-db` | 🔄 Synchronize the `test_db` submodule from remote master. |
| `make inject-employee-galera`| **Full Cycle**: Reset Galera and inject the `employees` database. |
| `make inject-sakila-galera`  | **Full Cycle**: Reset Galera and inject the `sakila` (MV) database. |
| `make inject-employee-repli` | **Full Cycle**: Reset Replication and inject `employees` database. |
| `make inject-sakila-repli`   | **Full Cycle**: Reset Replication and inject `sakila` database. |

## 🔄 Replication Cluster Commands

| Command | Description |
| :--- | :--- |
| `make up-repli` / `make repli-up` | Start the Replication cluster nodes and HAProxy. |
| `make setup-repli` | Configure Master/Slave relationship and initial sync. |
| `make emergency-repli`| Emergency start of a single Replication node (Usage: `make emergency-repli NODE=1`). |
| `make down-repli` / `make repli-down` | Stop and remove the Replication cluster. |
| `make repli-status` / `make check-repli` | Inspect Replication cluster health and GTID slave status. |
| `make logs-repli` / `make repli-logs` | View real-time logs for the Replication cluster. |
| `make test-repli` | Run the Replication functional test suite. |
| `make backup-repli` | Run a logical SQL backup (on a slave). |
| `make backup-phys-repli`| Run a physical (MariaBackup) backup. |
| `make restore-repli` | Restore a logical SQL backup. |
| `make restore-phys-repli`| Restore a physical (MariaBackup) backup. |
| `make test-perf-repli` | Run Sysbench benchmarks (Usage: `make test-perf-repli PROFILE=light ACTION=run`). |

## 🔍 Troubleshooting & Logs

Run these commands to read node logs directly without `docker compose logs`.

| Command | Description |
| :--- | :--- |
| `make logs-error-galera` | View last 100 lines of MariaDB error log on a Galera node. |
| `make follow-error-galera`| Follow (tail -f) the MariaDB error log on a Galera node. |
| `make logs-slow-galera` | View last 100 lines of MariaDB slow query log on a Galera node. |
| `make follow-slow-galera` | Follow (tail -f) the slow query log on a Galera node. |
| `make logs-error-repli` | View last 100 lines of MariaDB error log on a Replication node. |
| `make follow-error-repli` | Follow (tail -f) the error log on a Replication node. |
| `make logs-slow-repli` | View last 100 lines of MariaDB slow query log on a Replication node. |
| `make follow-slow-repli` | Follow (tail -f) the slow query log on a Replication node. |

> **Pro Tip**: Use `NODE=2` or `NODE=3` (e.g., `make logs-error-galera NODE=2`) to target a specific node. Default is Node 1.

## 🐘 Patroni PostgreSQL HA Cluster Commands

| Command | Description |
| :--- | :--- |
| `make patroni-up` | Start 3-node PostgreSQL 17 + ETCD + HAProxy cluster. |
| `make patroni-down` | Stop Patroni cluster and remove volumes. |
| `make patroni-status` | Display Patroni node status with `patronictl`. |
| `make patroni-logs` | Follow real-time logs for Patroni cluster. |
| `make patroni-ps` | List running Patroni containers. |
| `make test-patroni` | Run Patroni functional test suite. |

## 🐘 PgPool-II Cluster Commands

| Command | Description |
| :--- | :--- |
| `make pgpool-up` | Start PostgreSQL 17 + PgPool-II load balancer cluster. |
| `make pgpool-down` | Stop PgPool-II cluster and remove volumes. |
| `make pgpool-status` | Show PgPool-II node status with `SHOW pool_nodes`. |
| `make pgpool-logs` | Follow real-time logs for PgPool-II cluster. |
| `make pgpool-ps` | List running PgPool-II containers. |
| `make test-pgpool` | Run PgPool-II functional test suite. |

## 🐬 MySQL InnoDB Cluster Commands

| Command | Description |
| :--- | :--- |
| `make innodb-up` | Start MySQL 8.4 LTS InnoDB Cluster (3 nodes + HAProxy). |
| `make innodb-down` | Stop InnoDB Cluster and remove volumes. |
| `make innodb-status` | Display Group Replication members status. |
| `make innodb-logs` | Follow real-time logs for InnoDB Cluster. |
| `make innodb-ps` | List running InnoDB Cluster containers. |
| `make test-innodb` | Run InnoDB Cluster functional test suite. |

## 🍃 MongoDB ReplicaSet Commands

| Command | Description |
| :--- | :--- |
| `make mongo-up` | Start MongoDB 7 ReplicaSet (3 nodes + HAProxy). |
| `make mongo-down` | Stop MongoDB 7 ReplicaSet and remove volumes. |
| `make mongo-status` | Display ReplicaSet member health and status. |
| `make test-mongo` | Run MongoDB 7 functional test suite. |
| `make test-perf-mongo` | Run performance benchmark on MongoDB ReplicaSet. |
| `make mongo8-up` | Start MongoDB 8 ReplicaSet (3 nodes + HAProxy). |
| `make mongo8-down` | Stop MongoDB 8 ReplicaSet and remove volumes. |
| `make mongo8-status` | Display MongoDB 8 ReplicaSet member status. |
| `make test-mongo8` | Run MongoDB 8 functional test suite. |

## 🔍 MySQLTuner Integration Commands

| Command | Description |
| :--- | :--- |
| `make mysqltuner-galera` | Run MySQLTuner audit against Galera Cluster. |
| `make mysqltuner-innodb` | Run MySQLTuner audit against InnoDB Cluster. |
| `make mysqltuner-repli` | Run MySQLTuner audit against MariaDB Replication. |
| `make mysqltuner-all` | Run MySQLTuner audit across all HA topologies. |

## 🐘 PostgreSQL Replication, Multi-Master & Distributed SQL (13 Compose Stacks)

The 13 PostgreSQL Compose stacks provide `<stack>-*` targets and `up-`, `setup-`, `test-`, and `down-` wrappers. Stacks include `pg17-baseline`, `pg-streaming`, `pg-logical`, `pg-birep`, `pgedge`, `bucardo`, `citus`, `cockroach`, `yugabyte`, `pg18-streaming`, `pg18-logical`, `pg18-birep`, and `yt-cluster`.

| Command Pattern | Description |
| :--- | :--- |
| `make <stack>-up` / `<stack>-down` | Start (+ setup) or tear down the topology (including volumes). |
| `make up-<stack>` / `setup-<stack>` / `down-<stack>` | Split lifecycle steps (e.g. `make up-yt-cluster && make setup-yt-cluster && make test-yt-cluster && make down-yt-cluster`). |
| `make <stack>-status` / `<stack>-ps` / `<stack>-logs` | Inspect cluster health, running containers, or logs. |
| `make test-<stack>` (alias `<stack>-test`) | Run functional and empirical limits test suite (`./mdb test <stack> --suite`). |
| `make test-pg-extended` | Run extended T11–T18 verification matrix across PostgreSQL topologies. |
| `make bench-pg-multimaster` / `bench-pg-v2` / `bench-pg18` / `bench-yt-cluster` | Run sequential V1, V2, PG 18.6, and YT Cluster 1.21.3 benchmark suites. |

> See [pg_multimaster.md](pg_multimaster.md) for ports, node layouts, and benchmark parameters.
