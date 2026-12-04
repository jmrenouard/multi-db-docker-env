# Test Suites Reference

Automated Bash and Python test suites validating configuration, HA clusters, failover, and benchmarks. Reports live in `reports/test_<type>_<timestamp>.[md|html]`.

## Core Suites (`tests/`)

| Suite / Command | Scope | Checks Covered |
|---|---|---|
| `tests/test_lab.py` (`T2`) | Standalone engines | Lifecycle, `employees`/`sakila` integrity, `DB_ROOT_PASSWORD`, Traefik `3306`/`5432` routing. |
| `tests/test_config.sh` (`make test-config`) | Pre-flight & SSL | `.env` keys, repo dirs, `docker compose config`, `conf/` inventory, exec bits, CA chain/expiry/key match, profiles. |
| `tests/test_galera.sh` (`make test-galera`) | Galera (9 groups) | `wsrep_ready=ON` (`3` nodes), sync RW, auto-inc offsets, certification conflict, DDL, unique key, PFS/slow log, `wsrep_provider_options`, SSL `<30d`. |
| `tests/test_repli.sh` (`make test-repli`) | Replication | Master/Slave reachability, `Ssl_cipher`, `SHOW MASTER/SLAVE STATUS`, Master -> Replica 1/2 sync. |
| `tests/test_haproxy_galera.sh`, `tests/test_lb_galera.sh` | Galera HAProxy | Backend health, LB vs direct latency, RR/sticky routing, container `docker stop` failover, HTML report. |
| `tests/test_perf_galera.sh`, `tests/test_perf_repli.sh` | Sysbench | TPS, `p95` latency, error rate HTML reports. |

## Patroni (`tests/test_patroni.sh` — 11 Groups, 14 Assertions)

Run `./mdb test patroni --suite` (plus `bash ./tests/test_failover.sh patroni` for leader failover):

1. Cluster Status (`patronictl list`: 1 Leader + `>= 2` replicas)
2. HAProxy Connectivity (RW `5000`, RO `5001`, `resolvers docker`, mTLS)
3. Write Replication (Primary -> Standbys)
4. Write Isolation (`5001` rejects writes, `pg_is_in_recovery()`)
5. DDL Replication
6. CRUD Operations (`INSERT`/`UPDATE`/`DELETE`)
7. Version Consistency (`17.x`)
8. Config Consistency (`max_connections`, `shared_buffers`, `wal_level`)
9. HAProxy HTTPS Stats (`https://127.0.0.1:7000/`)
10. Concurrent Writes (`30/30` parallel writes)
11. TLS/SSL Verification (`ssl=on` and active cipher)

## PgPool-II (`tests/test_pgpool.sh` — 18 Groups, 24 Checks)

Run `make test-pgpool` (or `./mdb test pgpool --suite`):

| # | Group | Verification |
|---|---|---|
| 1–3 | Node, PgPool & HAProxy | `3` PG nodes UP, `9999` pool connect, HAProxy RW `5100` / RO `5101`. |
| 4–7 | Replication & LB | Streaming write sync, standby RO isolation, DDL sync, PgPool load balancing. |
| 8–10 | Version, WAL & Slots | Uniform PG version, `2` WAL streaming links, `2` active replication slots. |
| 11–14 | Writes, Info, CRUD, Stats | `30` concurrent rows, PgPool process info, CRUD ops, HAProxy stats `8406`. |
| 15–18 | Pools, Processes, TLS, Bench | `SHOW pool_pools`/`pool_processes`, Primary `ssl=on`, `20/20` micro-benchmark queries. |

See [Topology and Port Matrix](../architecture-specs/topology-and-port-matrix.md) and [MDB CLI and Makefile Reference](mdb-cli-and-makefile-reference.md).
