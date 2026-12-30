# ADR-003: Embedded Go Web UI and Layer-7 GR Health Checks

| Attribute | Value |
| :--- | :--- |
| **Status** | Accepted |
| **Deciders** | Multi-DB Engineering |

## Context

Operating 36 database stacks across 7 engines through raw shell scripts creates
friction during live demos, failover drills, and multi-node diagnostics.
Operators need one local browser workspace for HAProxy routing, multi-tab SQL,
`test_db` loading, Group Replication controls, and logical backups.

Two operational defects shaped this architecture.
First, Windows WSL2 mirrored
loopback networking intermittently blocks direct browser requests to published
ports such as `127.0.0.1:8407`.
Second, Layer-4 HAProxy TCP checks on port
`3306` keep a MySQL node marked `UP` (`L4OK`) even when Group Replication is
`OFFLINE` and `super_read_only=ON`.

## Constraints

- Zero external build toolchains (`node`, `npm`, or webpack) and zero extra
  Docker image pulls beyond the 32 pinned laboratory images.
- Localhost-only exposure (`127.0.0.1`) with strict `Origin` checks, password
  redaction, and non-root sidecar execution (`user: mysql`).
- Full support for Single-Primary switchover, Multi-Primary routing, and
  immediate exclusion of `OFFLINE` or read-only members on both MySQL 8.4
  (`innodb`) and MySQL 9.7 (`innodb97`).

## Architecture Overview

```mermaid
flowchart LR
    Browser["Local Browser :8090"] -->|HTTP JSON & HTML| UI["mdb ui Go Server (127.0.0.1)"]
    UI -->|"/haproxy-stats (HTTP or socat)"| HAP["HAProxy (6446/6447 or 6946/6947)"]
    UI -->|"docker exec CLI"| Nodes["MySQL GR Nodes (8.4 or 9.7)"]
    HAP -->|"GET /rw/node & /ro/node"| Sidecar["gr_healthcheck_innodb* (:9200)"]
    Sidecar -->|"TLS VERIFY_CA SQL probe"| Nodes
    HAP -->|"RW & RO TCP traffic"| Nodes
```

## Options and Trade-Offs

| Option | Operational Complexity | Accuracy & Cross-Platform Safety | Verdict |
| :--- | :--- | :--- | :--- |
| Embedded Go `html/template` + vanilla JS + `socat` bridge | Low (single binary) | High (works on WSL2, zero npm drift) | **Selected** |
| Separate SPA (`React`/`Vite`) + direct browser CORS calls | High (dual builds) | Low (breaks on WSL2 loopback ports) | Rejected |
| Non-root `mysql` sidecar (`gr_healthcheck.py` on `:9200`) | Low (zero new images) | High (`L7OK` 200 vs `L7STS` 503) | **Selected** |
| HAProxy Layer-4 `option tcp-check` on `:3306` | Lowest | Broken (`OFFLINE` + SRO stays `UP`) | Replaced |
| MySQL Router replacing HAProxy | Medium | Medium (loses unified HAProxy stats) | Rejected |

## Decision

1. **Unified Multi-Environment Go Web UI (`pkg/webui/`)**: Serve all 6 views
   (`Overview`, `SQL Workbench`, `Test DBs`, `Admin`, `Solutions`,
   `Ops & Proxies`) from `./mdb` with Go `embed.FS`, `html/template`, and
   vanilla JavaScript.
   `NewServer` registers unified handlers (`/api/status`,
   `/api/query`, `/api/datasets`, `/api/admin/*`, `/api/ops/*`) that resolve
   containers across all 36 environments with `DetectEnv` and `?env=<id>`.

2. **Adaptive Frontend State and Job Isolation**: `#env-select` synchronizes
   active environment state across `Overview`, `SQL Workbench`, `Test DBs`, and
   `Admin` (it hides `GR Cluster` outside InnoDB GR).
   `Solutions` consolidates
   node telemetry and stdout logs into 2 tabs (`Nodes & Containers` and
   `Live Logs`), while `jobStore` bounds async logs and redacts credentials.

3. **Hardened HAProxy and WSL2 Bridge (`fetchHAProxy`)**: Query direct HTTP
   stats first, then fall back to
   `docker exec -i <proxy> socat - TCP:127.0.0.1:<port>,shut-none` with
   `Connection: close` behind `/haproxy-stats` and `/api/ops/proxies/{ctr}/raw`.
   Keeping stdin open with `shut-none` stops HAProxy HTTP truncation and
   intermittent `502` responses.

4. **Layer-7 GR HAProxy Health Checks**: Run `gr_healthcheck_innodb`
   (`10.9.0.21:9200`, `mysql:8.4`) and `gr_healthcheck_innodb97`
   (`10.12.0.21:9200`, `mysql:9.7`) as bridge-internal non-root sidecars with
   `scripts/innodb/gr_healthcheck.py`, TLS `VERIFY_CA`, and a 1-second cache.
   Route HAProxy `mysql_primary` and `mysql_secondaries` across all 3 nodes
   with `option httpchk` against `/rw/%[srv_name]` and `/ro/%[srv_name]`.
   HAProxy probes every `2s` (`rise 2`, `fall 2`, `timeout check 4s`,
   `resolvers docker`) with `on-marked-down shutdown-sessions`.

5. **Three-Layer Reachability Telemetry**: Enrich `GET /api/status` with
   `proxy_rw_status`, `proxy_ro_status`, and `proxy_routable`, and compute
   `haproxy_primary_match` from live HAProxy `UP` servers instead of static
   `mysql_node1`.

## Live Visual Architecture

![Unified Web UI Overview on InnoDB Cluster](../../assets/screenshots/webui-overview.png)

*InnoDB Cluster Overview showing 3/3 ONLINE telemetry and HAProxy routing.*

![Unified Web UI SQL Workbench on PostgreSQL 18](../../assets/screenshots/webui-multi-engine.png)

*Live `#env-select` switch to PostgreSQL 18 executing SQL in SQL Workbench.*

## Consequences

- **Positive**: Stopping Group Replication on a member turns its HAProxy write
  and read backends `DOWN` (`L7STS`) within seconds and terminates stale
  sessions (`on-marked-down shutdown-sessions`).
- **Positive**: Operators see server liveness (`MYSQL UP`), Group Replication
  membership (`GR OFFLINE`), and frontend routing (`NOT ROUTABLE`) side by
  side, with hideable inline help and floating tooltips.
- **Negative**: Each InnoDB Cluster Compose stack runs one additional
  lightweight sidecar container on the internal bridge network.

## Related Reference and Procedures

- Reference:
  [Web UI API and Admin Reference](../../03-reference/cli-and-scripts/webui-api-and-admin-reference.md)
- Reference:
  [Topology and Port Matrix](../../03-reference/architecture-specs/topology-and-port-matrix.md)
- Procedure:
  [Administer Clusters with the Web UI](../../02-how-to-guides/operations/administer-clusters-with-webui.md)
