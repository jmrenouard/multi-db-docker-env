# Global Topology and Routing

Standalone Traefik routing and HAProxy cluster forwarding on one host.

## Routing Architecture

```mermaid
flowchart LR
    Client["Client (3306 / 5432)"] --> Traefik["Traefik v3 Proxy"]
    Traefik -->|"Label Route"| Standalone["Standalone DB"]
    HAApp["Cluster Client"] -->|"RW / RO Ports"| HAProxy["HAProxy (mode tcp)"]
    HAProxy -->|"httpchk / mysql-check"| Nodes["3-Node HA Cluster"]
```

## Traefik v3 vs HAProxy Trade-Offs

| Dimension | Traefik v3 (Standalone) | HAProxy LTS (`mode tcp`) |
|---|---|---|
| Discovery | Docker labels (`traefik.enable=true`) | Static `/24` IPs or Docker DNS |
| Ports | Shared `3306` / `5432` | Dedicated RW/RO (`5000`/`5001`, `3406`/`3407`) |
| Probes | Container socket state | `httpchk` (`:8008`), `mysql-check`, `tcp-check` |
| Concurrency | One profile per port | Multiple clusters concurrently |

Traefik avoids port sprawl across 12 standalone profiles (`mysql84`–`postgres19`) at one active profile per port.
HAProxy runs `mode tcp` with active probes so apps connect to fixed RW/RO ports.

## Cluster Topologies

### MariaDB Galera and GTID Replication

```mermaid
graph TD
    Client["Client / App"] -->|Port 3307| LB["HAProxy LB 10.6.0.100"]
    subgraph Galera_Cluster ["Galera Cluster 10.6.0.0/24"]
        LB -->|"LB / Check"| G1["galera_01 10.6.0.11:3306"]
        LB -->|"LB / Check"| G2["galera_02 10.6.0.12:3306"]
        LB -->|"LB / Check"| G3["galera_03 10.6.0.13:3306"]
        G1 <-->|"Sync 4567, 4568, 4444"| G2
        G2 <-->|"Sync 4567, 4568, 4444"| G3
        G3 <-->|"Sync 4567, 4568, 4444"| G1
    end
```

```mermaid
graph TD
    Client_W["Write Client"] -->|Port 3406| LB["HAProxy LB 10.5.0.100"]
    Client_R["Read Client"] -->|Port 3407| LB
    subgraph Replication_Topology ["Replication 10.5.0.0/24"]
        LB -->|Writes| M1["mariadb_01 Primary 10.5.0.11"]
        LB -->|Read RR| S1["mariadb_02 Replica 1 10.5.0.12"]
        LB -->|Read RR| S2["mariadb_03 Replica 2 10.5.0.13"]
        M1 --"Async GTID"--> S1
        M1 --"Async GTID"--> S2
    end
```

### PostgreSQL Patroni and PgPool-II

Patroni pairs three `etcd` consensus nodes (`etcd1`–`3`) with three PostgreSQL 19 nodes (`node1`–`3`) behind `haproxy-patroni` (`resolvers docker`, ports `5000`/`5001`, HTTPS stats `7000`, mTLS REST `8008`).
PgPool-II `4.7.4` (`10.8.0.20:9999`) sits between `haproxy_pgpool` (`5100`/`5101`) and three streaming PostgreSQL 19 nodes (`pg_node1`–`3`, `10.8.0.11`–`13`) to add connection pooling and read load balancing.

## Observability and Repository Layout

Galera and Replication nodes enable Performance Schema (`performance_schema = ON`) for statement, wait, and transaction inspection.
Slow query logging captures outliers (`long_query_time = 2.0`, `log_slow_rate_limit = 5`) into `/var/lib/mysql/*.slow` (`make logs-slow-*`).

| Directory | Role |
|---|---|
| `mdb`, `mdb.cmd` | Unified CLI entry points running `bin/mdb` or `go run ./cmd/mdb`. |
| `cmd/mdb/`, `pkg/` | Go CLI, catalog, Docker runner, topology, PKI, verifiers, Web UI. |
| `Makefile` | Thin compatibility wrapper delegating targets to `./mdb`. |
| `scripts/`, `conf/`, `tests/` | Setup/backup/benchmark scripts, engine configs, and test suites. |
| `docs/`, `reports/`, `ssl/`, `datadir_*/` | Documentation portal, test reports, local X.509 PKI, and persistent data. |

## Related Documentation

- Deployment procedures: [Deploy Standalone and Clusters](../../02-how-to-guides/deployment/deploy-standalone-and-clusters.md)
- Ports and subnets: [Topology and Port Matrix](../../03-reference/architecture-specs/topology-and-port-matrix.md)
