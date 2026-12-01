# MySQL InnoDB Cluster (8.4 LTS and 9.7 LTS)

MySQL 8.4 LTS (`innodb`) and MySQL 9.7 LTS (`innodb97`) 3-node Group
Replication clusters behind HAProxy with Layer-7 GR-aware health checks.

## Architecture

```mermaid
graph TD
    Client_W["Write Client"] -->|"RW :6446 / :6946"| LB["HAProxy LB (10.9.0.20 / 10.12.0.20)"]
    Client_R["Read Client"] -->|"RO :6447 / :6947"| LB

    subgraph InnoDB_Cluster ["InnoDB Cluster (10.9.0.0/24 or 10.12.0.0/24)"]
        LB -->|"GET /rw & /ro :9200"| HC["gr_healthcheck_innodb* (10.9.0.21 / 10.12.0.21)"]
        HC -->|"TLS VERIFY_CA GR probe"| N1["node1 (:4411 / :4911)"]
        HC -->|"TLS VERIFY_CA GR probe"| N2["node2 (:4412 / :4912)"]
        HC -->|"TLS VERIFY_CA GR probe"| N3["node3 (:4413 / :4913)"]
        LB -->|"Dynamic RW / RO"| N1
        LB -->|"Dynamic RW / RO"| N2
        LB -->|"Dynamic RW / RO"| N3

        N1 <-->|"Group Replication"| N2
        N2 <-->|"Group Replication"| N3
        N3 <-->|"Group Replication"| N1
    end
```

### Topology Comparison

| Attribute | `innodb` (MySQL 8.4 LTS) | `innodb97` (MySQL 9.7 LTS) |
| :--- | :--- | :--- |
| Compose file | `docker-compose-innodb-cluster.yml` | `docker-compose-innodb97-cluster.yml` |
| Image | `mysql:8.4` | `mysql:9.7` |
| Bridge subnet | `10.9.0.0/24` | `10.12.0.0/24` |
| DB nodes | `mysql_node1`–`3` (`10.9.0.11`–`13`, `:4411`–`4413`) | `mysql97_node1`–`3` (`10.12.0.11`–`13`, `:4911`–`4913`) |
| HAProxy container | `haproxy_innodb` (`10.9.0.20`) | `haproxy_innodb97` (`10.12.0.20`) |
| HAProxy ports (RW / RO / Stats) | `6446` / `6447` / `8407` | `6946` / `6947` / `8410` |
| GR L7 healthcheck sidecar | `gr_healthcheck_innodb` (`10.9.0.21:9200`) | `gr_healthcheck_innodb97` (`10.12.0.21:9200`) |
| TLS PKI directory | `ssl/innodb/` | `ssl/innodb97/` |

## Layer-7 Group Replication Health Checks

Both HAProxy backends (`mysql_primary` and `mysql_secondaries`) list all 3
MySQL nodes and run HTTP checks against the non-root `gr_healthcheck_innodb*`
sidecar (`scripts/innodb/gr_healthcheck.py`, port `9200`, bridge-internal only):

| Endpoint | `HTTP 200` (`L7OK` -> `UP`) | `HTTP 503` (`L7STS` -> `DOWN`) |
| :--- | :--- | :--- |
| `GET /health` | Sidecar liveness probe. | — |
| `GET /rw/<node>` | `MEMBER_STATE='ONLINE'`, `MEMBER_ROLE='PRIMARY'`, `@@read_only=0`, `@@super_read_only=0`. | `OFFLINE`, `RECOVERING`, `ERROR`, `SECONDARY`, or read-only. |
| `GET /ro/<node>` | `MEMBER_STATE='ONLINE'` and (`SECONDARY` or `single_primary_mode=OFF`). | `OFFLINE`, `RECOVERING`, `ERROR`, or Single-Primary writer. |

HAProxy probes every `2s` (`rise 2`, `fall 2`, `timeout check 4s`) and drops
active client sessions immediately when a node transitions to `DOWN`
(`on-marked-down shutdown-sessions`). This supports Single-Primary failover,
Multi-Primary routing, and immediate removal of `OFFLINE` or `super_read_only`
nodes.

## Quick Start

### 1. Start a Cluster

```bash
# MySQL 8.4 LTS
./mdb up innodb        # or: make innodb-up

# MySQL 9.7 LTS
./mdb up innodb97      # or: make innodb97-up
```

Startup generates `ssl/innodb/` or `ssl/innodb97/` PKI certificates, starts the
3 MySQL nodes, HAProxy, and the GR healthcheck sidecar, and bootstraps Group
Replication.

### 2. Inspect Status and Launch Web UI

```bash
# CLI / Makefile checks
make innodb-status
make innodb97-status
make innodb97-ps
make innodb97-logs

# Local Web UI (Overview, SQL Workbench, Test DBs, GR Admin, Solutions, Ops)
./mdb ui innodb --port 8090
./mdb ui innodb97 --port 8090
```

On Windows WSL2 mirrored networking, if `http://127.0.0.1:8407/` or `:8410`
times out directly, open `http://127.0.0.1:8090/haproxy-stats` through the
built-in `socat` bridge.

### 3. Example Connections

```bash
# MySQL 8.4 HAProxy Read-Write and Read-Only
MYSQL_PWD="$DB_ROOT_PASSWORD" mysql -h 127.0.0.1 -P 6446 -uroot
MYSQL_PWD="$DB_ROOT_PASSWORD" mysql -h 127.0.0.1 -P 6447 -uroot

# MySQL 9.7 HAProxy Read-Write, Read-Only, and direct node 1
MYSQL_PWD="$DB_ROOT_PASSWORD" mysql -h 127.0.0.1 -P 6946 -uroot
MYSQL_PWD="$DB_ROOT_PASSWORD" mysql -h 127.0.0.1 -P 6947 -uroot
MYSQL_PWD="$DB_ROOT_PASSWORD" mysql -h 127.0.0.1 -P 4911 -uroot
```

## Group Replication Configuration

| Parameter | Value |
| :--- | :--- |
| `gtid-mode` | `ON` |
| `enforce-gtid-consistency` | `ON` |
| `binlog-format` | `ROW` |
| `require_secure_transport` | `ON` |
| `group-replication-group-seeds` (8.4) | `mysql_node1:33061,mysql_node2:33061,mysql_node3:33061` |
| `group-replication-group-seeds` (9.7) | `mysql97_node1:33061,mysql97_node2:33061,mysql97_node3:33061` |

## Automated Testing

```bash
make test-innodb
make test-innodb97
```

Both targets run `tests/test_innodb_cluster.sh` (node health, Group Replication
quorum, HAProxy RW/RO routing, write replication, write isolation, DDL
replication, GTID consistency, TLS enforcement, and micro-benchmark). Reports
are written to `./reports/`.

## Cleanup

```bash
make innodb-down
make innodb97-down
```

Removes all containers, networks, and volumes for a clean restart.
