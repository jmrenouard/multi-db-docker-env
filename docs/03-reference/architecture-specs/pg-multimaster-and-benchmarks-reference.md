# PostgreSQL Multi-Master and Benchmarks Reference

All 16 PostgreSQL replication, multi-master, and distributed SQL stacks ([ClusterPostgreSQL-Series](https://github.com/jmrenouard/ClusterPostgreSQL-Series)).
See [Error and Alert Matrix](../troubleshooting-codes/error-and-alert-matrix.md) for `SQLSTATE` limits and [TDE Reference](../configuration/tde-and-encryption-reference.md) for encryption.

## 16 PostgreSQL Compose Stacks

| Topology | Image | Nodes & Routing | CAP / PACELC | Localhost Ports |
|---|---|---|---|---|
| `pg17-baseline` | `postgres:17` | Standalone (`15431`) + Sync Streaming (`15432`–`15433`) | `CA` / `PC-EC` | `15431`–`15433` |
| `pg-streaming` | `postgres:17` (`wal_level=replica`) | 1 Primary RW + 1 Standby RO (`async` / `sync`) | `AP` / `CP` | `15434` (pri), `15435` (stb) |
| `pg-logical` | `postgres:17` (`wal_level=logical`) | `pub_logical` -> `sub_logical` | `AP` / `PA-EL` | `15436` (pub), `15437` (sub) |
| `pg-birep` | `postgres:17` (`17.11`) + `haproxy:lts-alpine` | 2 active-active nodes + HAProxy RR | `AP` / `PA-EL` | `15440` (LB), `15441`–`15442`, `15449` |
| `pg18-streaming` | `postgres:18` (`18.7`, AIO `worker`, checksums `on`) | Standalone + Primary RW + Standby RO | `AP` / `CP` | `15531`, `15534` (pri), `15535` (stb) |
| `pg18-logical` | `postgres:18` (`18.7`, `substream=p`, `pubgencols=s`) | `pub_pg18_logical` -> `sub_pg18_logical` | `AP` / `PA-EL` | `15536` (pub), `15537` (sub) |
| `pg18-birep` | `postgres:18` (`18.7`, `uuidv7()`) + `haproxy:lts-alpine` | 2 active-active (`origin=none`) + HAProxy RR | `AP` / `PA-EL` | `15540` (LB), `15541`–`15542`, `15549` |
| `pg19-streaming` | `postgres:19` (AIO `worker`, `WAIT` LSN) | Standalone + Primary RW + Standby RO + HAProxy | `AP` / `CP` | `15630` (RW), `15631`, `15632` (RO), `15634`–`15635` |
| `pg19-logical` | `postgres:19` (`FOR ALL SEQUENCES`, `substream=p`) | `pg19_logical_pub` -> `pg19_logical_sub` + HAProxy | `AP` / `PA-EL` | `15633` (LB), `15636`–`15637`, `15638` |
| `pg19-birep` | `postgres:19` (`uuidv7()`, `FOR ALL SEQUENCES`) | 2 active-active (`origin=none`) + HAProxy RR | `AP` / `PA-EL` | `15640` (LB), `15641`–`15642`, `15649` |
| `yt-cluster` | `dbinvent/yt:1.21.23` (PG `18.7` + `yt_cluster` / `ytserv`) | 3 active-active (`cc=half` 2PC / `cc=nodes>=0` async) | `CP` / `AP` | `5491`–`5493` (`127.0.0.1`) |
| `pgedge` | `ghcr.io/pgedge/pgedge-postgres:19-spock5-minimal` | 3-node Spock `5.0.15` + Snowflake `2.6.1` | `AP` / `PA-EL` | `15450` (LB), `15451`–`15453` |
| `bucardo` | Custom `postgres:18` (`plperl`) + Bucardo `5.6.0` | 2 PG 18 sources + Perl async daemon | `AP` / `PA-EL` | `15461`–`15462` |
| `citus` | `citusdata/citus:15.0.0-pg19` | 1 Coordinator + 2 Workers (`8` shards) | `CP` (2PC) | `15490` (coord), `15491`–`15492` |
| `yugabyte` | `yugabytedb/yugabyte:2026.1.3.3-b3` | 3 YSQL/DocDB Raft (`RF=3`, PG 15 YSQL) | `CP` / `PC-EC` | `15471`–`15473`, `17001` (UI) |
| `cockroach` | `cockroachdb/cockroach:latest-v26.4` | 3 Pebble Raft (`RF=3`, `SERIALIZABLE`) | `CP` / `PC-EC` | `15481`–`15483`, `18081` (UI) |

## `PG_SCALE=2` Empirical Benchmarks (`V1`, `V2`, `PG18`, `YT`)

Suites (`multi-db-pgbench-sysbench:latest`, `200,000` `pgbench_accounts` rows): `A` single RW (`8c`, `20s`), `B1` disjoint RW (`2x4c`), `B2` overlap RW (`2x4c`), `C` RO (`16c`).
Suites also cover `D` hot-row (`50` rows, `8c`), `E` sysbench RW (`4x10k`), and `F` WAN `25ms` (`~50ms` RTT).

| Topology | `A` RW (TPS / ms) | `B1` Disjoint | `B2` Overlap (TPS / drift) | `C` RO `16c` | `D` Hot (TPS / drift) | `E` Sysbench (TPS / err) | `F` WAN `25ms` |
|---|---|---|---|---|---|---|---|
| `pg17-standalone` | `866.82` / `9.22` | `920.07` / `0` | `879.01` / `0` | `55,614.16` | `3,128.63` / `0` | `1,129.51` / `112` | N/A |
| `pg17-async-streaming` | `610.15` / `13.09` | `627.39` / `0` | `584.80` / `0` | `45,358.52` | `2,081.26` / `0` | `962.84` / `107` | `599.61` (`34.38ms`) |
| `pg17-sync-streaming` | `409.48` / `19.52` | `407.41` / `0` | `465.22` / `0` | `54,483.07` | `1,370.10` / `0` | `819.36` / `118` | `57.00` (`353.49ms`) |
| `pg17-logical` | `532.38` / `14.99` | `251.63` / `0` | `355.57` / `0` | `42,302.43` | `2,386.93` / `0` | `595.81` / `65` | `654.11` (`30.58ms`) |
| `pg-birep` | `875.91` / `9.12` | `820.09` / `0` | `1,228.60` / `-4,567` | `53,072.52` | `1,231.15` / `-71,063` | `1,105.32` / `96` | `824.04` (`24.95ms`) |
| `pgedge` (LWW / `delta_apply`) | `556.06` / `14.37` | `346.95` / `0` | `818.65` / `-66,328` | `54,124.99` | `2,280.11` / `-278,698` (`1,837.64` / `0` `delta_apply`) | `888.56` / `114` | `646.77` (`32.40ms`) |
| `bucardo` | `735.38` / `10.86` | `1,078.90` / `0` | `1,267.77` / `+123,679` | `53,731.92` | `1,378.79` / `-531,620` | `1,232.84` / `112` | `763.23` (`27.26ms`) |
| `citus` | `309.04` / `25.85` | `265.29` / `0` | `312.98` / `0` | `21,324.70` | `1,691.45` / `0` | `189.44` / `9` | `21.67` (`633.96ms`) |
| `yugabyte` | `173.64` / `45.88` | `194.75` / `0` | `170.19` / `0` | `17,150.58` | `832.65` / `0` | `128.24` / `0` | `5.78` (`3,401.33ms`) |
| `cockroach` | `42.08` / `187.60` | `60.35` / `0` (`87` ret) | `74.17` / `0` (`96` ret) | `13,185.54` | `471.61` / `0` | `44.84` / `685` | `10.06` (`2,930.54ms`) |

- **V1 Operational Caveats**:
  - `25ms` WAN RTT dropped `PC/EC` throughput (`pg17-sync-streaming` `-86.1%`, `citus` `-93.0%`, `yugabyte` `-96.7%`, `cockroach` `-76.1%`) while `PA/EL` stacks stayed near `~10ms`.
  - `pgedge` marks keyless tables `default_insert_only` and logs `23505` to `spock.exception_log`.
    `bucardo` blocks `validate_sync` without PKs and flags `sync_mm` `Bad` on collisions.
  - `pg_advisory_lock` and `LISTEN`/`NOTIFY` remain node-local on async meshes.
    `yugabyte` and `cockroach` (`RF=3`) survive `1/3` node loss and halt on `2/3` loss.
  - `pgedge` UBI needs `output_plugin_libraries=pgoutput,spock_output` and `scram-sha-256` replication auth.
    `bucardo` builds `Dockerfile.pg` with `postgresql-plperl-18`, `libdbi-perl`, and `libdbd-pg-perl` (incompatible with PG 19 `escape_string_warning`, `RCA-181`).

### V2, PG 18.7 (`make bench-pg18`), PG 19 (`make bench-pg19`), and YT Cluster (`make bench-yt-cluster`)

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

- `yt-cluster` sync also measured `B1=36.14`, `B2=10.69`, `D=67.76` (`0` drift), `F_wan` `4.81/2.25/1.41`, `G_conc` `28.07..4.60`.
  Async measured `B1=88.19`, `B2=55.03`, `D=163.01` (`0` drift), `F_wan` `8.47/4.78/2.90`, `G_conc` `53.94..91.68..44.20`.
- **YT Licensing & Jepsen**: MIT [`DBinvent/yt-cluster-lite`](https://github.com/DBinvent/yt-cluster-lite) single-DB leaf + PolyForm Noncommercial `1.0.0` / Commercial `ytserv`/`ytctl`.
  [Jepsen `1.20.1`](https://dbinvent.com/cluster/articles/jepsen) (`cursor-stability`, `49/49` retested).

## Extended Matrix (`T11`–`T18`, `make test-pg-extended`)

| Probe | Findings Across Topologies |
|---|---|
| `T11` Bulk `10k` catch-up | `pgedge` `67,406`, `pg-birep` `65,881`, `pg17-logical` `52,816`, `cockroach` `22,079` rows/s (`105`–`417ms` catch-up). |
| `T12` `UPDATE` vs `DELETE` race | `pg17-logical` diverged (`pub=upd_n1`, `sub=DELETED`); async meshes let `DELETE` win; sync standby `25006`; Raft serialized. |
| `T13` Cross-node FK race | `bucardo` failed `0/10` (`23503x10`, `p50=548.74ms`); logical/mesh/Raft passed `10/10`. |
| `T14` Rich-data MD5 (`64 KiB`) | `pgedge` UBI defaulted to `SQL_ASCII` (`54000` on `chr()`); escaped UTF-8 converged `3/3` (`md5=00493e3a`). |
| `T15` Visibility lag (`n=30`) | `pgedge` `1.16/1.63ms`, `pg-birep` `1.47/2.28ms`, `pg17-logical` `1.68/2.14ms`, `yb` `2.01/2.83ms`, `crdb` `4.09/4.98ms`, `bucardo` `548.74/1275.25ms`. |
| `T16` `SIGKILL` crash RPO | `RPO=0` across `9/10` + `yt-cluster` (`20/20`, `.s.YT.5432.pid`); `bucardo` metadata `SIGKILL` dropped 1 write (`20/21`); `citus` worker2 `08006`. |
| `T17` Long open TX | Zero dirty reads (`cockroach` `serializable_intent_wait=2.1s`). |
| `T18` Sequence sync (`50` inserts) | Physical streaming (`66\|true`) and Raft passed; pre-PG 19 logical/birep/pgedge/bucardo left peer sequences at `1\|false` (`23505`), while PG 19 adds `FOR ALL SEQUENCES` / `REFRESH SEQUENCES`. |

## Durable Production-Tuned Harness (`v2.6.0`, `make bench-pg-optimized`)

Generates `reports/benchmark_optimized.csv` (`318` rows at `PG_SCALE=20`) with `fsync=on`, `full_page_writes=on`, `shared_buffers=512MB`, `effective_cache_size=2GB`, `work_mem=16MB`, `maintenance_work_mem=128MB`, `max_connections=200`, `wal_compression=lz4`, `checkpoint_completion_target=0.9`, `random_page_cost=1.1`, `effective_io_concurrency=16`, `jit=off`, `logical_decoding_work_mem=256MB`, `max_parallel_apply_workers_per_subscription=4` (plus `io_method=worker`, `io_workers=4` on PG 18 / `yt-cluster`, `-18.5%` cold scan latency).

- **15 GiB RAM Caps & LBs**: `citus` `2048m` x3, `yugabyte`/`cockroach` `3072m` x3 (1 stack at a time), `haproxy_yugabyte` (`15470`/`15479`), `haproxy_cockroach` (`15480`/`15489`).
- **Harness Tunings (`bench_pg_optimized_lib.py`)**: `WITH (fillfactor=90)`, `WARMUP_S=5`, `pgbench -M prepared --max-tries=200`, `sysbench` `4x25000` `/tmp/sb_wrap.lua` retrying `55409`/`40001`/`40P01`.
  Citus uses `shard_count=32` 1-shard co-location (`colocate_with=>'pgbench_accounts'`), and YB enables read-committed isolation + `CACHE 1000` + `50k` batches.
  `cockroach-rc` uses `bench` role (`sql.txn.read_committed_isolation.enabled = true`, `--cache=1GiB --max-sql-memory=1GiB`), and `yt-cluster` sets `YT_MAX_PREPARED=300` without overriding `shared_preload_libraries` + `uuidv7()`.
