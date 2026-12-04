# Topologies PostgreSQL Réplication, Multi-Maître et SQL Distribué

## Matrice étendue V2 (`T11`–`T18`) & Benchmarks V2 (`bench-pg-v2`)

Exécutez `make test-pg-extended` pour lancer 8 sondes empiriques sur les 10 topologies :
- **`T11` Ingestion 10 000 lignes** : `pgedge` (`67 406 lignes/s`), `pg-birep` (`65 881 lignes/s`), `pg17-logical` (`52 816 lignes/s`), `cockroach` (`22 079 lignes/s`). Rattrapage pair : `105–417 ms`.
- **`T12` Course UPDATE vs DELETE (Tombstone)** :
  - `pg17-logical` diverge (`pub=upd_n1`, `sub=DELETED`, `UPDATE` ignoré sur ligne absente).
  - Les moteurs multi-maître asynchrones laissent `DELETE` gagner silencieusement.
  - Le streaming physique rejette l'écriture standby (`25006`), tandis que Raft sérialise.
- **`T13` Course FK inter-nœuds** : `bucardo` échoue `0/10` (`23503x10`) sous sa latence de polling (`p50=548.74 ms`). Le standby physique rejette (`25006x10`), tandis que logique/mesh/Raft réussissent `10/10`.
- **`T14` Fidélité MD5 (`BYTEA 64 Kio` / JSONB / UTF-8)** : L'image Rocky UBI `pgedge` utilise `SQL_ASCII` par défaut (`chr()` lève `54000`). L'encodage échappé converge `3/3` et tous les autres moteurs convergent (`md5=00493e3a`).
- **`T15` Latence brute de visibilité (`n=30`)** : `pgedge` `p50=1.16 ms` (`p95=1.63`), `pg-birep` `1.47/2.28 ms`, `pg17-logical` `1.68/2.14 ms`, `pg17-sync-streaming` `1.88/2.74 ms`. Suite : `yugabyte` `2.01/2.83 ms`, `cockroach` `4.09/4.98 ms`, `bucardo` `548.74/1275.25 ms`.
- **`T16` Crash `SIGKILL` (RPO) & `T17` Transaction longue** :
  - `RPO=0` sur 9/10 moteurs. `SIGKILL` sur `citus_worker2` lève `08006` jusqu'au redémarrage.
  - `SIGKILL` sur le nœud `bucardo` perd 1 écriture hors panne (`post_restart=20/21`). `T17` garde zéro lecture sale (`cockroach` `serializable_intent_wait=2.1s`).
- **`T18` Séquences après 50 insertions** :
  - Le streaming physique préserve la séquence après `pg_promote()` (`last_value=66|true`, zéro `23505`). Les séquences globales Raft passent.
  - `pg17-logical`, `pg-birep`, `pgedge` et `bucardo` laissent la séquence distante à `1|false` (`23505`). Utilisez `setval()`, des séquences décalées ou `snowflake.nextval()`.

Exécutez `make bench-pg-v2` pour `E2` lecture seule, `E3` écriture seule et `E4` point-select (`148 022 TPS` sur `pg17-async-streaming`). La suite teste `H_append_only_insert` (`3 108 TPS` standalone, `2 987 TPS` YugabyteDB, `2 207 TPS` pgEdge), `G_conc_c1..c32` et le WAN (`10 / 25 / 50 ms`, `pg17-sync-streaming` `121.75 -> 57.00 -> 25.79 TPS`, `yugabyte` `15.38 -> 5.78 -> 3.06 TPS`). Consultez [ClusterPostgreSQL-Series](https://github.com/jmrenouard/ClusterPostgreSQL-Series) pour les CSV complets, les graphiques Log10 et le tableau de bord.

## Topologies natives PostgreSQL 18.6 & synthèse des benchmarks (`v2.3.0`)

`make bench-pg18` exécute les 18 suites (`A`–`H`, WAN `10/25/50 ms`, concurrence `c1..c32`) sur les 5 topologies natives PG 18.6 (`PG_SCALE=2`) :

| Topologie | `A_rw` TPS | `C_ro` TPS | `E_sb_rw` TPS | `E2_ro` TPS | `E3_wo` TPS | `E4_pt` QPS | `H_append` TPS | `F_wan25` TPS | `T11` lignes/s |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `pg18-standalone` | `784.43` | `42 373.67` | `1 046.67` | `2 000.88` | `1 382.15` | `130 850.73` | `1 956.76` | N/A | `80 108` |
| `pg18-async-streaming` | `558.34` | `47 548.05` | `980.72` | `1 706.90` | `1 809.82` | `126 416.90` | `1 423.07` | `554.93` | `87 903` |
| `pg18-sync-streaming` | `497.94` | `32 258.16` | `767.63` | `1 869.54` | `1 184.57` | `122 246.91` | `1 760.26` | `41.56` | `75 629` |
| `pg18-logical` | `314.26` | `45 862.68` | `1 027.84` | `1 517.26` | `1 582.39` | `131 542.35` | `3 518.49` | `844.10` | `69 827` |
| `pg18-birep` (`uuidv7`) | `514.28` | `42 190.66` | `1 055.55` | `2 053.07` | `1 492.99` | `146 907.74` | `2 066.70` | `747.42` | `70 470` |

- **Arborescence Docker `PGDATA`** : `postgres:18` déplace `PGDATA` vers `/var/lib/postgresql/18/docker` (`VOLUME /var/lib/postgresql`). Les trois piles PG 18 montent `/var/lib/postgresql` et ciblent `${PGDATA:-/var/lib/postgresql/18/docker}`.
- **AIO `io_method` & Checksums** : Les défauts activent `io_method=worker` (`io_workers=3`) et `data_checksums=on`. `io_method=io_uring` échoue (`Operation not permitted`) sous le profil seccomp Docker. Le mode `worker` réduit le scan séquentiel à froid de `-18,5 %` (`829,4 ms` vs `1018,3 ms`).
- **`uuidv7()` natif & 7 compteurs `confl_*`** : `id UUID PRIMARY KEY DEFAULT uuidv7()` réussit `50/50` écritures bi-nœuds (`0` `23505`, `0` inversion) et `2 066,70 TPS` sur `H_append_only_insert` (`3,30x` vs `pg-birep`). `tests/test_pg18_birep.sh` vérifie les 7 compteurs `pg_stat_subscription_stats` dont `confl_multiple_unique_conflicts`.
- **Séquences logiques reportées à PG 19** : `CREATE SUBSCRIPTION` active `substream=p` et `publish_generated_columns=stored` fonctionne (`pubgencols=s`). `FOR ALL SEQUENCES` et `REFRESH SEQUENCES` lèvent `SQLSTATE 42601` en PG 18.6 (séquences abonnées à `1|false`).

## Pile actif-actif YT Cluster 1.21.3 (PostgreSQL 18.7, `v2.4.1`–`v2.5.0`)

`docker-compose-yt-cluster.yml` déploie 3 nœuds [`dbinvent/yt:1.21.3`](https://hub.docker.com/r/dbinvent/yt) (`yt1`..`yt3` sur `127.0.0.1:5491-5493:5432`). Chaque nœud associe PostgreSQL 18.7 (`io_method=worker`, `data_checksums=on`), `yt_cluster 1.21` et `ytserv` ([Présentation YT](https://dbinvent.com/30p), [`dbinvent.com/agent.md`](https://dbinvent.com/agent.md)).

- **Licence & réserve Jepsen** :
  - [`DBinvent/yt-cluster-lite`](https://github.com/DBinvent/yt-cluster-lite) utilise la licence **MIT** (feuille mono-BDD rejetant le multi-BDD avec `SQLSTATE 0A000`).
  - `ytserv` et `ytctl` dans `dbinvent/yt:1.21.3` utilisent **PolyForm Noncommercial 1.0.0 / Commercial**.
  - Le [rapport Jepsen](https://dbinvent.com/cluster/articles/jepsen) publié teste la version `1.20.1` (`cursor-stability`, `51` anomalies initiales -> `49/49` retestées).
- **Matrice Sync-2PC (`cc=half`, `make bench-yt-cluster`, `PG_SCALE=2`)** :
  - `yt_info('d')` active `def_cluster_commit={"at_least":0,"mode":1}` (`half` = 2PC XA 2-sur-3, `NO_SC`, `min_cluster_size=2`).
  - `yt-cluster` synchrone obtient `A_rw=20,63`, `B1=36,14`, `B2_overlap=10,69`, `C_ro=48 787,74`, `D_hot=67,76` (`0` dérive) et `T11=86 lignes/s`.
  - Il obtient aussi `E_sb=28,48`, `E2=2 122,68`, `E3=26,43`, `E4_pt=165 472,75`, `H_append=110,53` (`uuidv7()`), `F_wan=4,81/2,25/1,41` et `G_conc=28,07..4,60 TPS`.
- **Matrice Async (`cc=nodes>=0`, `yt-cluster-async`)** :
  - Le mode asynchrone obtient `A_rw=41,45`, `B1=88,19`, `B2_overlap=55,03`, `C_ro=40 774,49`, `D_hot=163,01` (`0` dérive), `E_sb=124,05` et `E2=2 083,85`.
  - Il obtient aussi `E3=133,55`, `E4_pt=177 442,88`, `H_append=224,93`, `F_wan` non-Leader `=8,47/4,78/2,90` et `G_conc=53,94..91,68..44,20 TPS`.
- **Limites vérifiées, quarantaine `recon` & réversibilité (`make yt-cluster-test`)** :
  - L'arbitrage garantit une dérive nulle (`55409` sur pertes / `SERIAL`, `40001` sur `UNIQUE`).
  - La réutilisation de `sbtest1..4` en mode asynchrone (`cc=nodes>=0`) déclenche `SQLSTATE 55000` (`recon: row [...] is blocked`).
  - Le lanceur isole la préparation `sbtest` par suite destructive.
  - Le rollback `SAVEPOINT` sur écritures échoue au `COMMIT` (`0A000`) et `2/3` pannes bloquent (`57P03`, `YT-E1852`).
  - `T16` `SIGKILL` préserve `RPO=0` (`20/20`, réserve `.s.YT.5432.pid` `YT-E1104`). `DROP EXTENSION yt_cluster CASCADE;` conserve les données (`5/5` -> `6/6`).

## Piles durcies pour la production & harnais unifié 18 topologies (`v2.6.0`, `make bench-pg-optimized`)

`v2.6.0` active des réglages durables (`fsync=on`, `full_page_writes=on`, `RPO=0` en mode synchrone/Raft/Citus/`yt-cluster` `cc=half`) sur 13 piles. Exécutez `make bench-pg-optimized` ou `./scripts/bench_pg_optimized_runner.sh --resume` pour `reports/benchmark_optimized.csv` (`318` lignes à `PG_SCALE=20`) :

- **Paramétrage Compose PostgreSQL 17 & 18** : Valeurs par défaut en variables d'environnement (`shared_buffers=512MB`, `effective_cache_size=2GB`, `work_mem=16MB`, `maintenance_work_mem=128MB`, `max_connections=200`, `wal_compression=lz4`, `checkpoint_completion_target=0.9`, `random_page_cost=1.1`, `effective_io_concurrency=16`, `jit=off`, `logical_decoding_work_mem=256MB`, `max_parallel_apply_workers_per_subscription=4`). PG 18 et `yt-cluster` activent `io_method=worker` et `io_workers=4` (omis sur PG 17).
- **Plafonds RAM 15 Gio & répartiteurs HAProxy** :
  - Limites mémoire strictes (`citus` `2048m` x3, `yugabyte` `3072m` x3, `cockroach` `3072m` x3). Exécutez 1 pile à la fois.
  - `haproxy_yugabyte` (`127.0.0.1:15470`, `:15479/stats`) et `haproxy_cockroach` (`127.0.0.1:15480`, `:15489/stats`) répartissent `A`/`E*`/`G*` (`resolvers docker` `127.0.0.11:53`, `init-addr last,libc,none`).
- **Optimisations par moteur (`bench_pg_optimized_lib.py`)** :
  - **Tables heap PG & HOT updates** : `WITH (fillfactor=90)` sur `pgbench_{branches,tellers,accounts}`, `pgbench -M prepared --max-tries=200`, préchauffage `5s` (`WARMUP_S=5`) et `sysbench` `4x25000` avec `/tmp/sb_wrap.lua` (rejeu `55409`, `40001`, `40P01`).
  - **`pgedge` & `bucardo`** : `pgedge` active `spock.delta_apply` (`log_old_value=true`) sur les soldes avant la remise à zéro sur `hs[0]`. `bucardo` active `quick_delta_check=1`, `ctl_sleep=0.1`, `kid_sleep=0.1`, `autokick=1`, `stayalive=1` et `kidsalive=1`.
  - **`citus` (`shard_count=32`)** : Exécute les `DROP TABLE` en appels autocommit distincts et route `branches(bid)`, `tellers(tid)`, `accounts(aid)` et `history(aid, colocate_with=>'pgbench_accounts')` sur 1 shard.
  - **`yugabyte`** : Active Read Committed (`yb_enable_read_committed_isolation=true`), files d'attente, stockage compacté, CBO, séquences `CACHE 1000` et lots `50k` (`PG_SCALE=20`).
  - **`cockroach` & `cockroach-rc`** : Active `sql.txn.read_committed_isolation.enabled = true` avec rôle `bench` (`ALTER ROLE bench SET default_transaction_isolation = 'read committed'`), évitant `root` `42501` (`--cache=1GiB --max-sql-memory=1GiB`).
  - **`yt-cluster` & `yt-cluster-async`** :
    - Paramètre `YT_MAX_PREPARED=300` sans écraser `shared_preload_libraries`, applique l'affinité Leader (`A`/`E*`/`G*`) et cible un non-Leader sur `F`.
    - Utilise `uuidv7()`, `CgPIAQE=`/`CgcSAhACyAEB`, rejeu `psycopg` `55409` sur `B2`/`D` et repréparation `sbtest` avant `E3`.

