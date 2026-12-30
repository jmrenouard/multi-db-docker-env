# Référence PostgreSQL multi-maître et benchmarks

Les 16 piles Compose PostgreSQL de réplication, multi-maître et SQL distribué ([ClusterPostgreSQL-Series](https://github.com/jmrenouard/ClusterPostgreSQL-Series)).
Voir [Référence TDE](tde-et-chiffrement.md) pour le chiffrement.

## 16 piles Compose PostgreSQL

| Topologie | Image | Nœuds et routage | CAP / PACELC | Ports localhost |
|---|---|---|---|---|
| `pg17-baseline` | `postgres:17` | Standalone (`15431`) + streaming sync (`15432`–`15433`) | `CA` / `PC-EC` | `15431`–`15433` |
| `pg-streaming` | `postgres:17` (`wal_level=replica`) | 1 Primaire RW + 1 Standby RO (`async` / `sync`) | `AP` / `CP` | `15434` (pri), `15435` (stb) |
| `pg-logical` | `postgres:17` (`wal_level=logical`) | `pub_logical` -> `sub_logical` | `AP` / `PA-EL` | `15436` (pub), `15437` (sub) |
| `pg-birep` | `postgres:17` (`17.11`) + `haproxy:lts-alpine` | 2 nœuds actif-actif + HAProxy RR | `AP` / `PA-EL` | `15440` (LB), `15441`–`15442`, `15449` |
| `pg18-streaming` | `postgres:18` (`18.7`, AIO `worker`, checksums `on`) | Standalone + Primaire RW + Standby RO | `AP` / `CP` | `15531`, `15534` (pri), `15535` (stb) |
| `pg18-logical` | `postgres:18` (`18.7`, `substream=p`, `pubgencols=s`) | `pub_pg18_logical` -> `sub_pg18_logical` | `AP` / `PA-EL` | `15536` (pub), `15537` (sub) |
| `pg18-birep` | `postgres:18` (`18.7`, `uuidv7()`) + `haproxy:lts-alpine` | 2 actif-actif (`origin=none`) + HAProxy RR | `AP` / `PA-EL` | `15540` (LB), `15541`–`15542`, `15549` |
| `pg19-streaming` | `postgres:19` (AIO `worker`, `WAIT` LSN) | Autonome + Primaire RW + Standby RO + HAProxy | `AP` / `CP` | `15630` (RW), `15631`, `15632` (RO), `15634`–`15635` |
| `pg19-logical` | `postgres:19` (`FOR ALL SEQUENCES`, `substream=p`) | `pg19_logical_pub` -> `pg19_logical_sub` + HAProxy | `AP` / `PA-EL` | `15633` (LB), `15636`–`15637`, `15638` |
| `pg19-birep` | `postgres:19` (`uuidv7()`, `FOR ALL SEQUENCES`) | 2 actif-actif (`origin=none`) + HAProxy RR | `AP` / `PA-EL` | `15640` (LB), `15641`–`15642`, `15649` |
| `yt-cluster` | `dbinvent/yt:1.21.23` (PG `18.7` + `yt_cluster`/`ytserv`) | 3 actif-actif (`cc=half` 2PC / `cc=nodes>=0` async) | `CP` / `AP` | `5491`–`5493` (`127.0.0.1`) |
| `pgedge` | `ghcr.io/pgedge/pgedge-postgres:19-spock5-minimal` | 3 nœuds Spock `5.0.15` + Snowflake `2.6.1` | `AP` / `PA-EL` | `15450` (LB), `15451`–`15453` |
| `bucardo` | Custom `postgres:18` (`plperl`) + Bucardo `5.6.0` | 2 sources PG 18 + daemon Perl async | `AP` / `PA-EL` | `15461`–`15462` |
| `citus` | `citusdata/citus:15.0.0-pg19` | 1 Coordinateur + 2 Workers (`8` shards) | `CP` (2PC) | `15490` (coord), `15491`–`15492` |
| `yugabyte` | `yugabytedb/yugabyte:2026.1.3.3-b3` | 3 nœuds YSQL/DocDB Raft (`RF=3`, PG 15 YSQL) | `CP` / `PC-EC` | `15471`–`15473`, `17001` (UI) |
| `cockroach` | `cockroachdb/cockroach:latest-v26.4` | 3 nœuds Pebble Raft (`RF=3`, `SERIALIZABLE`) | `CP` / `PC-EC` | `15481`–`15483`, `18081` (UI) |

## Benchmarks empiriques `PG_SCALE=2` (`V1`, `V2`, `PG18`, `YT`)

Suites (`multi-db-pgbench-sysbench:latest`, `200 000` lignes `pgbench_accounts`) : `A` RW (`8c`, `20s`), `B1` disjoint (`2x4c`), `B2` chevauchant (`2x4c`), `C` RO (`16c`), `D` contention (`50` lignes, `8c`), `E` sysbench (`4x10k`), `F` WAN `25ms` (`~50ms` RTT).

| Topologie | `A` RW (TPS/ms) | `B1` Disjoint | `B2` Overlap (TPS/dérive) | `C` RO `16c` | `D` Hot (TPS/dérive) | `E` Sysbench (TPS/err) | `F` WAN `25ms` |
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

- **Limites opérationnelles V1** :
  - Un délai WAN `25ms` chute le débit `PC/EC` (`pg17-sync-streaming` `-86.1%`, `citus` `-93.0%`, `yugabyte` `-96.7%`, `cockroach` `-76.1%`).
    Les piles `PA/EL` restent proches de `~10ms`.
  - `pgedge` classe les tables sans clé primaire en `default_insert_only` et trace `23505` dans `spock.exception_log`.
    `bucardo` bloque `validate_sync` sans clé primaire et passe `sync_mm` à `Bad`.
  - `pg_advisory_lock` et `LISTEN`/`NOTIFY` restent locaux au nœud en maillage asynchrone.
    `yugabyte` et `cockroach` (`RF=3`) tolèrent `1/3` perte et bloquent à `2/3`.
  - `pgedge` UBI exige `output_plugin_libraries=pgoutput,spock_output` et `scram-sha-256`.
    `bucardo` compile `Dockerfile.pg` avec `postgresql-plperl-18`, `libdbi-perl` et `libdbd-pg-perl` (incompatible PG 19 `escape_string_warning`, `RCA-181`).

### V2, PG 18.7 (`make bench-pg18`), PG 19 (`make bench-pg19`) et YT Cluster (`make bench-yt-cluster`)

`make bench-pg-v2` ajoute `E2` RO, `E3` WO, `E4` point-select (`148,022 TPS` `pg17-async-streaming`), `H_append` (`3,108` standalone, `2,987` YB, `2,207` pgEdge), `G_conc_c1..c32` et WAN `10/25/50ms` (`pg17-sync-streaming` `121.75/57.00/25.79`, `yugabyte` `15.38/5.78/3.06`).

| Topologie | `A_rw` | `C_ro` | `E_sb_rw` | `E2_ro` | `E3_wo` | `E4_pt` QPS | `H_append` | `F_wan25` | `T11` rows/s |
|---|---|---|---|---|---|---|---|---|---|
| `pg18-standalone` | `784.43` | `42,373.67` | `1,046.67` | `2,000.88` | `1,382.15` | `130,850.73` | `1,956.76` | N/A | `80,108` |
| `pg18-async-streaming` | `558.34` | `47,548.05` | `980.72` | `1,706.90` | `1,809.82` | `126,416.90` | `1,423.07` | `554.93` | `87,903` |
| `pg18-sync-streaming` | `497.94` | `32,258.16` | `767.63` | `1,869.54` | `1,184.57` | `122,246.91` | `1,760.26` | `41.56` | `75,629` |
| `pg18-logical` | `314.26` | `45,862.68` | `1,027.84` | `1,517.26` | `1,582.39` | `131,542.35` | `3,518.49` | `844.10` | `69,827` |
| `pg18-birep` (`uuidv7`) | `514.28` | `42,190.66` | `1,055.55` | `2,053.07` | `1,492.99` | `146,907.74` | `2,066.70` | `747.42` | `70,470` |
| `yt-cluster` (`cc=half`) | `20.63` | `48,787.74` | `28.48` | `2,122.68` | `26.43` | `165,472.75` | `110.53` | `2.25` | `86` |
| `yt-cluster-async` (`cc=nodes>=0`) | `41.45` | `40,774.49` | `124.05` | `2,083.85` | `133.55` | `177,442.88` | `224.93` | `4.78` | — |

- `yt-cluster` sync : `B1=36.14`, `B2=10.69`, `D=67.76` (`0` dérive), `F_wan=4.81/2.25/1.41`, `G_conc=28.07..4.60`.
  Async : `B1=88.19`, `B2=55.03`, `D=163.01` (`0` dérive), `F_wan=8.47/4.78/2.90`, `G_conc=53.94..91.68..44.20`.
- **Licences YT & Jepsen** : MIT [`DBinvent/yt-cluster-lite`](https://github.com/DBinvent/yt-cluster-lite) mono-BDD + PolyForm Noncommercial `1.0.0` / Commercial (`ytserv`/`ytctl`).
  [Jepsen `1.20.1`](https://dbinvent.com/cluster/articles/jepsen) (`cursor-stability`, `49/49` revérifiés).

## Matrice étendue (`T11`–`T18`, `make test-pg-extended`) et réglages `v2.6.0` (`make bench-pg-optimized`)

| Sonde | Constats clés |
|---|---|
| `T11` Rattrapage `10k` | `pgedge` `67,406`, `pg-birep` `65,881`, `pg17-logical` `52,816`, `cockroach` `22,079` l/s (`105`–`417ms`). |
| `T12` Course `UPDATE`/`DELETE` | `pg17-logical` diverge (`pub=upd_n1`, `sub=DELETED`) ; sync standby `25006` ; Raft sérialisé. |
| `T13` Course FK inter-nœuds | `bucardo` échoue `0/10` (`23503x10`, `p50=548.74ms`) ; logique/mesh/Raft `10/10`. |
| `T14` MD5 (`64 KiB` / UTF-8) | `pgedge` UBI `SQL_ASCII` (`54000` sur `chr()`) ; UTF-8 échappé `3/3` (`md5=00493e3a`). |
| `T15` Latence visibilité (`n=30`) | `pgedge` `1.16/1.63ms`, `pg-birep` `1.47/2.28ms`, `pg17-logical` `1.68/2.14ms`, `yb` `2.01/2.83ms`, `crdb` `4.09/4.98ms`, `bucardo` `548.74/1275.25ms`. |
| `T16` Crash `SIGKILL` | `RPO=0` sur `9/10` + `yt-cluster` (`20/20`, `.s.YT.5432.pid`) ; `bucardo` `20/21` ; `citus` worker2 `08006`. |
| `T17` TX longue ouverte | Zéro lecture sale (`cockroach` `serializable_intent_wait=2.1s`). |
| `T18` Séquences (`50` inserts) | Streaming physique (`66\|true`) et Raft OK ; logique/birep/pgedge/bucardo pré-PG 19 restent à `1\|false` (`23505`), tandis que PG 19 ajoute `FOR ALL SEQUENCES` / `REFRESH SEQUENCES`. |

- **Harnais durable `v2.6.0` (`reports/benchmark_optimized.csv`, `318` lignes à `PG_SCALE=20`)** : `fsync=on`, `full_page_writes=on`, `shared_buffers=512MB`, `wal_compression=lz4`, `io_method=worker` (`-18.5%` scan froid sur PG 18/`yt-cluster`), caps RAM `15 GiB` (`citus` `2048m` x3, `yb`/`crdb` `3072m` x3), `WITH (fillfactor=90)`, `/tmp/sb_wrap.lua`, Citus `1`-shard (`shard_count=32`), rôle `bench` `cockroach-rc`, `YT_MAX_PREPARED=300`.

## Limites empiriques `SQLSTATE`

| `SQLSTATE` | Piles | Cause et remédiation |
|---|---|---|
| `55000` | `pg-birep`, `yt-cluster-async` | `UPDATE`/`DELETE` sans PK ou verrou `recon` (`sbtest1..4`). |
| `23505` | `pg-birep`, `pgedge`, `bucardo`, `yb`, `crdb` | Collision `SERIAL`/`UNIQUE` ou `T18` (`1\|false`). Utiliser `uuidv7()` ou `snowflake`. |
| `23503` | `bucardo` | Course FK asynchrone (`T13` `0/10`). |
| `0A000` | `citus`, `yugabyte`, `yt-cluster` | `ADD PK`/`SERIAL`/`vector` (`citus`), `LISTEN` (`yb`), multi-BDD ou `SAVEPOINT` écriture (`yt`). |
| `XCEXF` / `42601` | `cockroach`, `pg18-*` | `TEMP TABLE` sans flag (`XCEXF`), `LISTEN` (`crdb`), `FOR ALL SEQUENCES` pré-PG 19 (`42601`). |
| `40001` | `cockroach`, `yt-cluster` | `WriteTooOldError` / conflit `UNIQUE`. Boucle de retry client (`--max-tries=200`). |
| `42501` / `54000` | `pgedge`, `cockroach` | `output_plugin_libraries` / rôle `bench` (`42501`), locale `SQL_ASCII` `T14` (`54000`). |
| `57P03` | `yt-cluster` | Perte `2/3` nœuds (`YT-E1852`) bloque les écritures. |
