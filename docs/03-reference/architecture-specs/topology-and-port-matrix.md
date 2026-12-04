# Topology and Port Matrix

Source: [catalog.go](../../../pkg/catalog/catalog.go).

## Standalone (Traefik UI `:8088`)

| IDs | Images | Port |
|---|---|---|
| `mysql97`, `mysql84` | `mysql:9.7`, `8.4` | `3306` |
| `mariadb123`..`1011` | `mariadb:12.3`, `11.8`, `11.4`, `10.11` | `3306` |
| `percona84` | `percona/percona-server:8.4` | `3306` |
| `postgres18` | `postgres:18` (`/var/lib/postgresql`) | `5432` |
| `postgres17`..`15` | `postgres:17`, `16`, `15` (`/var/lib/postgresql/data`) | `5432` |

## HA and NoSQL Clusters

| ID | Subnet | Containers & Static IPs | LB / Entry Ports | Node Ports | TLS Dir |
|---|---|---|---|---|---|
| `galera` | `10.6.0.0/24` | `galera_01`–`03` (`.11`–`.13`), `haproxy_galera` (`.100`) | `3306`, `8404` | `3511`–`3513` (SSH `24001`–`24003`, sync `4567`/`4568`/`4444`) | `ssl/` |
| `repli` | `10.5.0.0/24` | `mariadb_01` (primary), `mariadb_02`–`03` (replicas) (`.11`–`.13`), `haproxy_repli` (`.100`) | `3406`, `3407`, `8405` | `3411`–`3413` (SSH `23001`–`23003`) | `ssl/` |
| `innodb` | `10.9.0.0/24` | `mysql_node1`–`3` (`.11`–`.13`), `haproxy_innodb` (`.20`), `gr_healthcheck_innodb` (`.21:9200`) | `6446`, `6447`, `8407` | `4411`–`4413` | `ssl/innodb/` |
| `innodb97` | `10.12.0.0/24` | `mysql97_node1`–`3` (`.11`–`.13`), `haproxy_innodb97` (`.20`), `gr_healthcheck_innodb97` (`.21:9200`) | `6946`, `6947`, `8410` | `4911`–`4913` | `ssl/innodb97/` |
| `patroni` | Bridge | `etcd1`–`3`, `node1`–`3`, `haproxy-patroni` | `5000`, `5001`, `7000` (HTTPS) | `8008` (REST mTLS), `2379` (etcd mTLS) | `certs_patroni/` |
| `pgpool` | `10.8.0.0/24` | `pg_node1`–`3` (`.11`–`.13`), `pgpool` `4.4.3` (`.20:9999`), `haproxy_pgpool` (`.100`) | `9999`, `5100`, `5101`, `8406` | `5611`–`5613` | `ssl/pgpool/` |
| `mongo` | `10.10.0.0/24` | `mongo1`–`3` (`.11`–`.13`), `haproxy_mongo` (`.20`) | `27100`, `8408` | `27411`–`27413` | `ssl/mongo/` |
| `mongo8` | `10.11.0.0/24` | `mongo8_n1`–`n3` (`.11`–`.13`), `haproxy_mongo8` (`.20`) | `27200`, `8409` | `27511`–`27513` | `ssl/certs/mongo8/` |

## Patroni Self-Contained Images (`conf/patroni.yml`)

| Image Tag | Dockerfile (Context `.`) | Pinned Base | Non-Root User |
|---|---|---|---|
| `patroni-rhel8-etcd:latest` | `scripts/patroni/Dockerfile.etcd` | `quay.io/coreos/etcd:v3.5.17` + `debian:bookworm-slim` | `etcd` |
| `patroni-rhel8-postgresql:latest` | `scripts/patroni/Dockerfile.postgresql` | `postgres:17-bookworm` + PGDG `patroni` + `supervisor` | `postgres` |
| `patroni-rhel8-haproxy:latest` | `scripts/patroni/Dockerfile.haproxy` | `haproxy:lts` + `conf/haproxy-patroni.cfg` | `haproxy` |

## Cluster Engine Defaults

| Topology | Parameter | Value |
|---|---|---|
| `pgpool` | `backend_clustering_mode` / `num_init_children` / `max_pool` | `streaming_replication` / `32` / `4` |
| `pgpool` | `connection_cache` / `load_balance_mode` | `on` / `on` |
| `pgpool` | `sr_check_period` / `health_check_period` | `5s` / `10s` |
| `innodb`, `innodb97` | `gtid-mode` / `enforce-gtid-consistency` / `binlog-format` | `ON` / `ON` / `ROW` |
| `innodb`, `innodb97` | `group-replication-group-seeds` | `mysql_node1..3:33061` (`innodb`), `mysql97_node1..3:33061` (`innodb97`) |
| `mongo`, `mongo8` | ReplicaSet `rs0` / auth / write concern | Priorities `2` (primary), `1` (secondaries) / `keyFile` / `majority` |

## PostgreSQL Topology Comparison

| Feature | Standalone | Patroni | PgPool-II |
|---|---|---|---|
| Nodes | `1` | `3` PG + `3` ETCD | `3` PG + `pgpool` |
| Automatic Failover | No | Yes | No |
| Connection Pooling | No | Optional (`PgBouncer :6432`) | Yes (`:5432` / `:9999`) |
| Load Balancing & RW/RO Split | No | Yes (`HAProxy :5000/:5001`) | Yes (`PgPool` + `HAProxy :5100/:5101`) |
| Replication | None | Synchronous | Async Streaming |
| TLS | No | Mutual TLS | `ssl=on` (`gen-ssl-pgpool`) |

## PG Distributed Stacks

| ID | Engine / Version | Ports |
|---|---|---|
| `pg17-baseline` | PG `17` standalone + sync | `15431`–`15433` |
| `pg-streaming` / `pg18-streaming` | PG `17` / `18.6` streaming | `15434`–`15435` / `15531`, `15534`–`15535` |
| `pg-logical` / `pg18-logical` | PG `17` / `18.6` logical | `15436`–`15437` / `15536`–`15537` |
| `pg-birep` / `pg18-birep` | PG `17` / `18.6` birep + LB | `15440`–`15442`, `15449` / `15540`–`15542`, `15549` |
| `pgedge` / `bucardo` / `citus` | Spock 5 / Bucardo 5 / Citus 14.2 | `15450`–`15453` / `15461`–`15462` / `15490`–`15492` |
| `cockroach` / `yugabyte` / `yt-cluster` | CRDB `25.4` / YB `2026.1.3` / YT `1.21.3` | `15481`–`15483` (`18081`) / `15471`–`15473` (`17001`) / `5491`–`5493` |

EOL (exit `1`): `mysql57`, `mysql80`, `mysql96`, `mariadb106`, `percona80` ([Supported Products](../../../documentation/supported_products.md)).
