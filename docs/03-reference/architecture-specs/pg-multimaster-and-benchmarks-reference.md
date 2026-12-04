# PostgreSQL Multi-Master and Benchmarks Reference

All 13 PostgreSQL replication, multi-master, and distributed SQL stacks ([ClusterPostgreSQL-Series](https://github.com/jmrenouard/ClusterPostgreSQL-Series)). See [Error and Alert Matrix](../troubleshooting-codes/error-and-alert-matrix.md) for `SQLSTATE` limits and [TDE Reference](../configuration/tde-and-encryption-reference.md) for encryption.

## 13 PostgreSQL Compose Stacks

| Topology | Image | Nodes & Routing | CAP / PACELC | Localhost Ports |
|---|---|---|---|---|
| `pg17-baseline` | `postgres:17` | Standalone (`15431`) + Sync Streaming (`15432`–`15433`) | `CA` / `PC-EC` | `15431`–`15433` |
| `pg-streaming` | `postgres:17` (`wal_level=replica`) | 1 Primary RW + 1 Standby RO (`async` / `sync`) | `AP` / `CP` | `15434` (pri), `15435` (stb) |
| `pg-logical` | `postgres:17` (`wal_level=logical`) | `pub_logical` -> `sub_logical` | `AP` / `PA-EL` | `15436` (pub), `15437` (sub) |
| `pg-birep` | `postgres:17` (`17.11`) + `haproxy:lts-alpine` | 2 active-active nodes + HAProxy RR | `AP` / `PA-EL` | `15440` (LB), `15441`–`15442`, `15449` |
| `pg18-streaming` | `postgres:18` (`18.6`, AIO `worker`, checksums `on`) | Standalone + Primary RW + Standby RO | `AP` / `CP` | `15531`, `15534` (pri), `15535` (stb) |
| `pg18-logical` | `postgres:18` (`18.6`, `substream=p`, `pubgencols=s`) | `pub_pg18_logical` -> `sub_pg18_logical` | `AP` / `PA-EL` | `15536` (pub), `15537` (sub) |
| `pg18-birep` | `postgres:18` (`18.6`, `uuidv7()`) + `haproxy:lts-alpine` | 2 active-active (`origin=none`) + HAProxy RR | `AP` / `PA-EL` | `15540` (LB), `15541`–`15542`, `15549` |
| `yt-cluster` | `dbinvent/yt:1.21.3` (PG `18.7` + `yt_cluster` / `ytserv`) | 3 active-active (`cc=half` 2PC / `cc=nodes>=0` async) | `CP` / `AP` | `5491`–`5493` (`127.0.0.1`) |
| `pgedge` | `ghcr.io/pgedge/pgedge-postgres:17-spock5-minimal` | 3-node Spock `5.0.14` + Snowflake `2.6.1` | `AP` / `PA-EL` | `15450` (LB), `15451`–`15453` |
| `bucardo` | Custom `postgres:17` (`plperl`) + Bucardo `5.6.0` | 2 PG 17 sources + Perl async daemon | `AP` / `PA-EL` | `15461`–`15462` |
| `citus` | `citusdata/citus:14.2.0-pg17` | 1 Coordinator + 2 Workers (`8` shards) | `CP` (2PC) | `15490` (coord), `15491`–`15492` |
| `yugabyte` | `yugabytedb/yugabyte:2026.1.3.0-b100` | 3 YSQL/DocDB Raft (`RF=3`) | `CP` / `PC-EC` | `15471`–`15473`, `17001` (UI) |
| `cockroach` | `cockroachdb/cockroach:latest-v25.4` | 3 Pebble Raft (`RF=3`, `SERIALIZABLE`) | `CP` / `PC-EC` | `15481`–`15483`, `18081` (UI) |

## `PG_SCALE=2` Empirical Benchmarks (`V1`, `V2`, `PG18`, `YT`)

Suites (`multi-db-pgbench-sysbench:latest`, `200,000` `pgbench_accounts` rows): `A` single RW (`8c`, `20s`), `B1` disjoint RW (`2x4c`), `B2` overlap RW (`2x4c`), `C` RO (`16c`), `D` hot-row (`50` rows, `8c`), `E` sysbench RW (`4x10k`), `F` WAN `25ms` (`~50ms` RTT).

| Topology | `A` RW (TPS / ms) | `B1` Disjoint | `B2` Overlap (TPS / drift) | `C` RO `16c` | `D` Hot (TPS / drift) | `E` Sysbench | `F` WAN `25ms` |
|---|---|---|---|---|---|---|---|
| `pg17-standalone` | `866.82` / `9.22` | `920.07` / `0` | `879.01` / `0` | `55,614.16` | `3,128.63` / `0` | `1,129.51` | N/A |
| `pg17-async-streaming` | `610.15` / `13.09` | `627.39` / `0` | `584.80` / `0` | `45,358.52` | `2,081.26` / `0` | `962.84` | `599.61` (`34.38ms`) |
| `pg17-sync-streaming` | `409.48` / `19.52` | `407.41` / `0` | `465.22` / `0` | `54,483.07` | `1,370.10` / `0` | `819.36` | `57.00` (`353.49ms`) |
| `pg17-logical` | `532.38` / `14.99` | `251.63` / `0` | `355.57` / `0` | `42,302.43` | `2,386.93` / `0` | `595.81` | `654.11` (`30.58ms`) |
| `pg-birep` | `875.91` / `9.12` | `820.09` / `0` | `1,228.60` / `-4,567` | `53,072.52` | `1,231.15` / `-71,063` | `1,105.32` | `824.04` (`24.95ms`) |
| `pgedge` (LWW / `delta_apply`) | `556.06` / `14.37` | `346.95` / `0` | `818.65` / `-66,328` | `54,124.99` | `2,280.11` / `-278,698` (`1,837.64` / `0` `delta_apply`) | `888.56` | `646.77` (`32.40ms`) |
| `bucardo` | `735.38` / `10.86` | `1,078.90` / `0` | `1,267.77` / `+123,679` | `53,731.92` | `1,378.79` / `-531,620` | `1,232.84` | `763.23` (`27.26ms`) |
| `citus` | `309.04` / `25.85` | `265.29` / `0` | `312.98` / `0` | `21,324.70` | `1,691.45` / `0` | `189.44` | `21.67` (`633.96ms`) |
| `yugabyte` | `173.64` / `45.88` | `194.75` / `0` | `170.19` / `0` | `17,150.58` | `832.65` / `0` | `128.24` | `5.78` (`3,401.33ms`) |
| `cockroach` | `42.08` / `187.60` | `60.35` / `0` | `74.17` / `0` | `13,185.54` | `471.61` / `0` | `44.84` | `10.06` (`2,930.54ms`) |

### V2, PG 18.6 (`make bench-pg18`), and YT Cluster (`make bench-yt-cluster`)

`make bench-pg-v2` adds `E2` RO, `E3` WO, `E4` point-select (`148,022 TPS` `pg17-async-streaming`), `H_append` (`3,108` standalone, `2,987` YB, `2,207` pgEdge), `G_conc_c1..c32`, and WAN `10/25/50 ms` (`pg17-sync-streaming` `121.75/57.00/25.79`, `yugabyte` `15.38/5.78/3.06`).

| Topology | `A_rw` | `C_ro` | `E_sb_rw` | `E2_ro` | `E3_wo` | `E4_pt` QPS | `H_append` | `F_wan25` | `T11` rows/s |
|---|---|---|---|---|---|---|---|---|---|
| `pg18-standalone` | `784.43` | `42,373.67` | `1,046.67` | `2,000.88` | `1,382.15` | `130,850.73` | `1,956.76` | N/A | `80,108` |
| `pg18-async-streaming` | `558.34` | `47,548.05` | `980.72` | `1,706.90` | `1,809.82` | `126,416.90` | `1,423.07` | `554.93` | `87,903` |
| `pg18-sync-streaming` | `497.94` | `32,258.16` | `767.63` | `1,869.54` | `1,184.57` | `122,246.91` | `1,760.26` | `41.56` | `75,629` |
| `pg18-logical` | `314.26` | `45,862.68` | `1,027.84` | `1,517.26` | `1,582.39` | `131,542.35` | `3,518.49` | `844.10` | `69,827` |
| `pg18-birep` (`uuidv7`) | `514.28` | `42,190.66` | `1,055.55` | `2,053.07` | `1,492.99` | `146,907.74` | `2,066.70` | `747.42` | `70,470` |
| `yt-cluster` (`cc=half`) | `20.63` | `48,787.74` | `28.48` | `2,122.68` | `26.43` | `165,472.75` | `110.53` | `2.25` | `86` |
| `yt-cluster-async` (`cc=nodes>=0`) | `41.45` | `40,774.49` | `124.05` | `2,083.85` | `133.55` | `177,442.88` | `224.93` | `4.78` | — |

- `yt-cluster` sync also measured `B1=36.14`, `B2=10.69`, `D=67.76` (`0` drift), `F_wan` `4.81/2.25/1.41`, `G_conc` `28.07..4.60`; async measured `B1=88.19`, `B2=55.03`, `D=163.01` (`0` drift), `F_wan` `8.47/4.78/2.90`, `G_conc` `53.94..91.68..44.20`.
- **YT Licensing & Jepsen**: MIT [`DBinvent/yt-cluster-lite`](https://github.com/DBinvent/yt-cluster-lite) single-DB leaf + PolyForm Noncommercial `1.0.0` / Commercial `ytserv`/`ytctl`; [Jepsen `1.20.1`](https://dbinvent.com/cluster/articles/jepsen) (`cursor-stability`, `49/49` retested).
