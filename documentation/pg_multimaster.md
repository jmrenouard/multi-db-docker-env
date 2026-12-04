# PostgreSQL Replication, Multi-Master & Distributed SQL Topologies

## V2 Extended Matrix (`T11`–`T18`) & V2 Benchmarks (`bench-pg-v2`)

Run `make test-pg-extended` to run 8 probes across 10 topologies:
- **`T11` Bulk 10k Catch-Up**: `pgedge` (`67,406 rows/s`), `pg-birep` (`65,881 rows/s`), `pg17-logical` (`52,816 rows/s`), `cockroach` (`22,079 rows/s`). Peer catch-up took `105–417 ms`.
- **`T12` UPDATE vs DELETE Tombstone Race**:
  - `pg17-logical` diverged (`pub=upd_n1`, `sub=DELETED`, missing-row `UPDATE` skipped).
  - Async multi-master engines let `DELETE` win silently.
  - Physical streaming rejected standby writes (`25006`), while Raft serialized deterministically.
- **`T13` Cross-Node FK Race**: `bucardo` failed `0/10` (`23503x10`) under async poll lag (`p50=548.74 ms`). Physical standby rejected writes (`25006x10`), while logical/mesh/Raft passed `10/10`.
- **`T14` Rich-Data MD5 (`64 KiB` BYTEA / JSONB / UTF-8)**: `pgedge` Rocky UBI defaulted to `SQL_ASCII` (`chr()` raised `54000`). Escaped UTF-8 converged `3/3`, while all other engines matched (`md5=00493e3a`).
- **`T15` Raw Visibility Lag (`n=30`)**: `pgedge` `p50=1.16 ms` (`p95=1.63`), `pg-birep` `1.47/2.28 ms`, `pg17-logical` `1.68/2.14 ms`, `pg17-sync-streaming` `1.88/2.74 ms`. Remaining: `yugabyte` `2.01/2.83 ms`, `cockroach` `4.09/4.98 ms`, `bucardo` `548.74/1275.25 ms`.
- **`T16` `SIGKILL` Crash RPO & `T17` Long Open TX**:
  - `RPO=0` held across 9/10 engines. `citus` worker2 `SIGKILL` raised `08006` until restart.
  - `bucardo` metadata `SIGKILL` dropped 1 outage write (`post_restart=20/21`). `T17` had zero dirty reads (`cockroach` `serializable_intent_wait=2.1s`).
- **`T18` Sequence Sync after 50 Inserts**:
  - Physical streaming preserved sequence state across `pg_promote()` (`last_value=66|true`, `0` `23505`). Raft global sequences passed.
  - `pg17-logical`, `pg-birep`, `pgedge`, and `bucardo` left peer sequences at `1|false` (`23505`). Use `setval()`, stepped sequences, or `snowflake.nextval()`.

Run `make bench-pg-v2` for `E2` read-only, `E3` write-only, and `E4` point-select (`148,022 TPS` on `pg17-async-streaming`). It adds `H_append_only_insert` (`3,108 TPS` standalone, `2,987 TPS` YugabyteDB, `2,207 TPS` pgEdge), `G_conc_c1..c32`, and WAN sweeps (`10/25/50 ms`: `pg17-sync-streaming` `121.75 -> 57.00 -> 25.79 TPS`, `yugabyte` `15.38 -> 5.78 -> 3.06 TPS`). See [ClusterPostgreSQL-Series](https://github.com/jmrenouard/ClusterPostgreSQL-Series) for CSV datasets, Log10 charts, and interactive dashboards.

## PostgreSQL 18.6 Native Stacks & Benchmark Highlights (`v2.3.0`)

`make bench-pg18` executes all 18 suites (`A`–`H`, WAN `10/25/50 ms`, concurrency `c1..c32`) across all 5 native PG 18.6 topologies (`PG_SCALE=2`):

| Topology | `A_rw` TPS | `C_ro` TPS | `E_sb_rw` TPS | `E2_ro` TPS | `E3_wo` TPS | `E4_pt` QPS | `H_append` TPS | `F_wan25` TPS | `T11` rows/s |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `pg18-standalone` | `784.43` | `42,373.67` | `1,046.67` | `2,000.88` | `1,382.15` | `130,850.73` | `1,956.76` | N/A | `80,108` |
| `pg18-async-streaming` | `558.34` | `47,548.05` | `980.72` | `1,706.90` | `1,809.82` | `126,416.90` | `1,423.07` | `554.93` | `87,903` |
| `pg18-sync-streaming` | `497.94` | `32,258.16` | `767.63` | `1,869.54` | `1,184.57` | `122,246.91` | `1,760.26` | `41.56` | `75,629` |
| `pg18-logical` | `314.26` | `45,862.68` | `1,027.84` | `1,517.26` | `1,582.39` | `131,542.35` | `3,518.49` | `844.10` | `69,827` |
| `pg18-birep` (`uuidv7`) | `514.28` | `42,190.66` | `1,055.55` | `2,053.07` | `1,492.99` | `146,907.74` | `2,066.70` | `747.42` | `70,470` |

- **Docker `PGDATA` layout**: `postgres:18` moved `PGDATA` to `/var/lib/postgresql/18/docker` (`VOLUME /var/lib/postgresql`). All three PG 18 stacks mount `/var/lib/postgresql` and target `${PGDATA:-/var/lib/postgresql/18/docker}`.
- **AIO `io_method` & Checksums**: Defaults set `io_method=worker` (`io_workers=3`) and `data_checksums=on`. `io_method=io_uring` fails (`Operation not permitted`) under Docker seccomp. Worker I/O cut cold scan latency by `-18.5%` (`829.4 ms` vs `1018.3 ms`).
- **Native `uuidv7()` & 7 `confl_*` Counters**: `id UUID PRIMARY KEY DEFAULT uuidv7()` completed `50/50` dual-node writes (`0` `23505`, `0` B-tree inversions) and `2,066.70 TPS` on `H_append_only_insert` (`3.30x` vs `pg-birep`). `tests/test_pg18_birep.sh` verifies all 7 `pg_stat_subscription_stats` counters (`confl_multiple_unique_conflicts` included).
- **Logical Sequence Sync Deferred to PG 19**: `CREATE SUBSCRIPTION` defaults to `substream=p` and `publish_generated_columns=stored` works (`pubgencols=s`). `FOR ALL SEQUENCES` and `REFRESH SEQUENCES` return `SQLSTATE 42601` in PG 18.6 (peer sequences remain `1|false`).

## YT Cluster 1.21.3 (PostgreSQL 18.7) Active-Active Stack (`v2.4.1`–`v2.5.0`)

`docker-compose-yt-cluster.yml` deploys 3 [`dbinvent/yt:1.21.3`](https://hub.docker.com/r/dbinvent/yt) nodes (`yt1`..`yt3` on `127.0.0.1:5491-5493:5432`). Nodes run PostgreSQL 18.7 (`io_method=worker`, `data_checksums=on`), `yt_cluster 1.21`, and `ytserv` ([YT Overview](https://dbinvent.com/30p), [`dbinvent.com/agent.md`](https://dbinvent.com/agent.md)).

- **Licensing & Jepsen Caveat**:
  - [`DBinvent/yt-cluster-lite`](https://github.com/DBinvent/yt-cluster-lite) uses the MIT license (embedded single-DB leaf rejecting multi-DB writes with `SQLSTATE 0A000`).
  - `ytserv` and `ytctl` in `dbinvent/yt:1.21.3` use **PolyForm Noncommercial 1.0.0 / Commercial**.
  - Published [Jepsen results](https://dbinvent.com/cluster/articles/jepsen) tested `1.20.1` (`cursor-stability`, `51` initial findings -> `49/49` retested).
- **Sync-2PC (`cc=half`) Metrics (`make bench-yt-cluster`, `PG_SCALE=2`)**:
  - `yt_info('d')` sets `def_cluster_commit={"at_least":0,"mode":1}` (`half`, 2-of-3 synchronous XA 2PC, `NO_SC`, `min_cluster_size=2`).
  - Sync `yt-cluster` hit `A_rw=20.63`, `B1=36.14`, `B2_overlap=10.69`, `C_ro=48,787.74`, `D_hot=67.76` (`0` drift), and `T11=86 rows/s`.
  - Sync suites also hit `E_sb=28.48`, `E2=2,122.68`, `E3=26.43`, `E4_pt=165,472.75`, `H_append=110.53` (`uuidv7()`), `F_wan=4.81/2.25/1.41`, `G_conc=28.07..4.60 TPS`.
- **Async (`cc=nodes>=0`) Matrix (`yt-cluster-async`)**:
  - Async mode hit `A_rw=41.45`, `B1=88.19`, `B2_overlap=55.03`, `C_ro=40,774.49`, `D_hot=163.01` (`0` drift), `E_sb=124.05`, `E2=2,083.85`.
  - Async suites also hit `E3=133.55`, `E4_pt=177,442.88`, `H_append=224.93`, non-Leader `F_wan=8.47/4.78/2.90`, `G_conc=53.94..91.68..44.20 TPS`.
- **Verified Limits, `recon` Quarantine & Reversibility (`make yt-cluster-test`)**:
  - Conflict arbitration keeps `0` balance drift (`55409` on lost updates / `SERIAL`, `40001` on `UNIQUE`).
  - Reusing `sbtest1..4` in async mode (`cc=nodes>=0`) can hit `SQLSTATE 55000` (`recon: row [...] is blocked`).
  - The test runner isolates `sbtest` prep per suite to avoid stale `recon` locks.
  - `SAVEPOINT` rollback over writes fails at `COMMIT` (`0A000`), while `2/3` node loss halts writes (`57P03`, `YT-E1852`).
  - `T16` `SIGKILL` preserves `RPO=0` (`20/20`, caveat `.s.YT.5432.pid` `YT-E1104`). `DROP EXTENSION yt_cluster CASCADE;` removes triggers cleanly (`5/5` -> `6/6`).

## Durable Production-Tuned Stacks & 18-Topology Harness (`v2.6.0`, `make bench-pg-optimized`)

`v2.6.0` applies durable production defaults (`fsync=on`, `full_page_writes=on`, `RPO=0` on sync/Raft/Citus/`yt-cluster` `cc=half`) across 13 Compose files. Run `make bench-pg-optimized` or `./scripts/bench_pg_optimized_runner.sh --resume` for `reports/benchmark_optimized.csv` (`318` canonical rows at `PG_SCALE=20`):

- **PostgreSQL 17 & 18 Compose Tunings**: Parameterized env-var defaults for `shared_buffers=512MB`, `effective_cache_size=2GB`, `work_mem=16MB`, `maintenance_work_mem=128MB`, `max_connections=200`, `wal_compression=lz4`, `checkpoint_completion_target=0.9`, `random_page_cost=1.1`, `effective_io_concurrency=16`, `jit=off`, `logical_decoding_work_mem=256MB`, `max_parallel_apply_workers_per_subscription=4`. PG 18 stacks and `yt-cluster` expose `io_method=worker` and `io_workers=4` (omitted on PG 17).
- **15 GiB Host Memory Caps & HAProxy Load Balancers**:
  - Cluster `mem_limit` caps protect hosts (`citus` `2048m` x3, `yugabyte` `3072m` x3, `cockroach` `3072m` x3). Run 1 stack at a time.
  - `haproxy_yugabyte` (`127.0.0.1:15470`, `:15479/stats`) and `haproxy_cockroach` (`127.0.0.1:15480`, `:15489/stats`) route `A`/`E*`/`G*` across 3 nodes (`resolvers docker` `127.0.0.11:53`, `init-addr last,libc,none`).
- **Engine-Specific Optimizations in `bench_pg_optimized_lib.py`**:
  - **PG Heap & Hot Updates**: `WITH (fillfactor=90)` on `pgbench_{branches,tellers,accounts}`, `pgbench -M prepared --max-tries=200`, `5s` warmup (`WARMUP_S=5`), and `sysbench` `4x25000` with `/tmp/sb_wrap.lua` retrying `55409`, `40001`, and `40P01`.
  - **`pgedge` & `bucardo`**: `pgedge` sets `spock.delta_apply` (`log_old_value=true`) on balance columns and drains peer replication before `hs[0]` resets. `bucardo` sets `quick_delta_check=1`, `ctl_sleep=0.1`, `kid_sleep=0.1`, `autokick=1`, `stayalive=1`, and `kidsalive=1`.
  - **`citus` (`shard_count=32`)**: Separates autocommit `DROP TABLE` calls to prevent deadlocks and routes 1-shard queries (`branches(bid)`, `tellers(tid)`, `accounts(aid)`, `history(aid, colocate_with=>'pgbench_accounts')`).
  - **`yugabyte`**: Enables Read Committed (`yb_enable_read_committed_isolation=true`), wait queues, packed rows, CBO, `CACHE 1000` on `BIGSERIAL`, and `50k`-row `INSERT` batches (`PG_SCALE=20`).
  - **`cockroach` & `cockroach-rc`**: Enables `sql.txn.read_committed_isolation.enabled = true` with role `bench` (`ALTER ROLE bench SET default_transaction_isolation = 'read committed'`), bypassing `root` `42501` (`--cache=1GiB --max-sql-memory=1GiB`).
  - **`yt-cluster` & `yt-cluster-async`**:
    - Sets `YT_MAX_PREPARED=300` without changing `shared_preload_libraries`, enforces Raft Leader affinity on `A`/`E*`/`G*`, and targets non-Leader nodes on `F`.
    - Uses `uuidv7()`, `CgPIAQE=`/`CgcSAhACyAEB` parallel apply flags, `psycopg` `55409` retries on `B2`/`D`, and `E3` `sbtest` cleanup.

