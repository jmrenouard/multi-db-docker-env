# Eight Infrastructure Families and 41 Catalog Topologies

The catalog in [catalog.go](../../../pkg/catalog/catalog.go) organizes 36 active topologies and 5 end-of-life (EOL) topologies into 8 infrastructure families. Each family balances operational simplicity, replication latency, and failover automation.

## Architectural Taxonomy

```mermaid
flowchart TB
    Cat["pkg/catalog: 36 Active + 5 EOL"] --> F1["1. Standalone (12)"]
    Cat --> F2["2. MariaDB Sync/Async HA (2)"]
    Cat --> F3["3. MySQL InnoDB GR HA (2)"]
    Cat --> F4["4. PG Classic HA & Pooling (2)"]
    Cat --> F5["5. PG 17-19 Replication (10)"]
    Cat --> F6["6. PG Multi-Master & Sharded (3)"]
    Cat --> F7["7. Distributed NewSQL (3)"]
    Cat --> F8["8. MongoDB ReplicaSets (2)"]
```

## Family-by-Family Design Trade-Offs

| Family | Active IDs | Routing & Isolation | Consistency & Failover Model |
| :--- | :--- | :--- | :--- |
| 1. Standalone | `mysql97`, `mysql84`, `mariadb123`, `mariadb118`, `mariadb114`, `mariadb1011`, `percona84`, `postgres19`, `postgres18`, `postgres17`, `postgres16`, `postgres15` | Traefik v3 shared `:3306` / `:5432` | Single container without automatic failover. |
| 2. MariaDB HA | `galera`, `repli` | Dedicated `/24` subnets + HAProxy | `galera` uses synchronous WSREP quorum (`3` nodes). `repli` uses asynchronous GTID streaming (`1` primary, `2` replicas). |
| 3. MySQL GR HA | `innodb`, `innodb97` | Internal bridge + HAProxy + `:9200` L7 sidecar | Paxos Group Replication with `RPO=0` quorum and L7 HTTP probes. |
| 4. PG Classic HA | `patroni`, `pgpool` | `haproxy-patroni` (`:5000`/`5001`) or `pgpool` (`:9999`) | `patroni` pairs `etcd` consensus with PG 19 failover. `pgpool` (`4.7.4`) adds PG 19 pooling and RW/RO balancing. |
| 5. PG 17-19 Replication | `pg17-baseline`, `pg-streaming`, `pg-logical`, `pg-birep`, `pg18-streaming`, `pg18-logical`, `pg18-birep`, `pg19-streaming`, `pg19-logical`, `pg19-birep` | Dedicated host ports (`15431`–`15649`) | Compares physical WAL streaming, logical replication (`FOR ALL SEQUENCES` in PG 19), and bidirectional HAProxy stacks across PG 17, PG 18.7 AIO, and PG 19. |
| 6. PG Multi-Master | `pgedge`, `bucardo`, `citus` | Direct ports or HAProxy (`15450`–`15492`) | `pgedge` (Spock `5.0.15`/PG 19) and `bucardo` (`5.6.0`/PG 18, incompatible with PG 19 `escape_string_warning`) replicate across writable nodes. `citus` (`15.0.0`/PG 19) shards tables across coordinator and workers. |
| 7. Distributed NewSQL | `cockroach`, `yugabyte`, `yt-cluster` | Dedicated ports + HAProxy (`15470`–`15489`, `5491`–`5493`) | Raft-backed distributed SQL (`cockroach` `26.4`, `yugabyte` `2026.1.3.3`) and active-active PG 18.7 (`yt-cluster` `1.21.23`). |
| 8. MongoDB ReplicaSets | `mongo`, `mongo8` | Internal `/24` + HAProxy (`:27100` / `:27200`) | Three-node `rs0` replica set with `keyFile` authentication, TLS, and `majority` write concern. |

## Decommissioned EOL Guardrails

Five legacy standalone profiles (`mysql57`, `mysql80`, `mysql96`, `mariadb106`, `percona80`) remain in the registry with status `eol` and explicit replacement pointers. The catalog resolver blocks startup with exit code `1` so operators never benchmark unsupported releases.

## Related Documentation

- Topology details: [Topology and Port Matrix](../../03-reference/architecture-specs/topology-and-port-matrix.md)
- Product lifecycle: [Supported Products and EOL Matrix](../../03-reference/architecture-specs/supported-products-and-eol-matrix.md)
- Routing internals: [Global Topology and Routing](global-topology-and-routing.md)
