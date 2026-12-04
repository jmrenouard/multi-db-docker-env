# Error and Alert Matrix

Observed failures and runbooks.

| Symptom / Error | Scope | Cause | Runbook |
|---|---|---|---|
| `decommissioned ... reached EOL` (exit `1`) | `./mdb up`, `Makefile` | EOL (`mysql57`, `mysql80`, `mysql96`, `mariadb106`, `percona80`). | [Deploy](../../02-how-to-guides/deployment/deploy-standalone-and-clusters.md) |
| Port `3306` or `5432` collision | Standalone | Active standalone container holds port. | [Backup / Switch](../../02-how-to-guides/operations/backup-restore-and-switch-engines.md) |
| `suite tests/test_<env>.sh not found` | `./mdb test --suite` | No suite script on standalone or `pg17-baseline`. | [Deploy](../../02-how-to-guides/deployment/deploy-standalone-and-clusters.md) |
| `wsrep_cluster_status=Non-Primary` | `galera` | Full shutdown or split lost quorum. | [Failover / Quorum](../../02-how-to-guides/incident-response/remediate-cluster-failover-and-quorum.md) |
| Missing `Leader` in `patronictl list` | `patroni` | Leader stopped or etcd lease expired. | [Failover / Quorum](../../02-how-to-guides/incident-response/remediate-cluster-failover-and-quorum.md) |
| `SQLSTATE 57014` / write timeout | `cockroach`, `yugabyte`, `mongo` | 2/3 `RF=3` node loss blocks writes. | [Failover / Quorum](../../02-how-to-guides/incident-response/remediate-cluster-failover-and-quorum.md) |
| `SQLSTATE 23505` / `23503` / `55000` | `pg-birep`, `bucardo`, `pgedge` | PK collision, FK race, or keyless update. | [Failover / Quorum](../../02-how-to-guides/incident-response/remediate-cluster-failover-and-quorum.md) |
| `mdb pki verify` / `openssl verify` fail | `ssl/`, `certs_patroni/` | Expired cert, bad SAN, or key mode not `0600`. | [TLS / TDE](../../02-how-to-guides/security/configure-tls-pki-and-tde-boundaries.md) |
| Unencrypted Docker volumes | All stacks | No external KMS (`OpenBao`/`KMIP`) or TDE. | [TLS / TDE](../../02-how-to-guides/security/configure-tls-pki-and-tde-boundaries.md) |
| Timeout on `127.0.0.1:8407` or `:8410` | Windows WSL2 mirrored loopback | Direct host TCP is blocked. Use `/haproxy-stats` `socat` bridge. | [Web UI Admin](../../02-how-to-guides/operations/administer-clusters-with-webui.md) |
| `HTTP 409` on `POST /api/admin/gr/action` (`stop_gr`) | `innodb`, `innodb97` | Quorum guard (`<= 2` online members). Resend with `force=true` only if intended. | [Web UI Admin](../../02-how-to-guides/operations/administer-clusters-with-webui.md) |
| HAProxy backend `DOWN` (`L7STS` HTTP `503`) | `innodb`, `innodb97` | Node is `OFFLINE`, `RECOVERING`, `ERROR`, or `super_read_only=1` (`gr_healthcheck_* :9200`). | [Web UI Admin](../../02-how-to-guides/operations/administer-clusters-with-webui.md) |

## PostgreSQL `SQLSTATE` Empirical Limits

| `SQLSTATE` | Stacks | Empirical Cause & Mitigation |
|---|---|---|
| `55000` | `pg-birep`, `yt-cluster-async` | Keyless `UPDATE`/`DELETE` (`pgbench_history`) or stale `recon` lock (`sbtest1..4`). Add PK or isolate prep. |
| `23505` | `pg-birep`, `pgedge`, `bucardo`, `yb`, `crdb` | Uncoordinated `SERIAL` or `UNIQUE` collision (`T18` `1\|false` seq). Use `uuidv7()`, stepped seqs, or `snowflake`. |
| `23503` | `bucardo` | Cross-node async FK race (`T13` `0/10` at `p50=548.74ms`). Use sync/Raft stacks or parent-before-child ordering. |
| `0A000` | `citus`, `yugabyte`, `yt-cluster` | Unsupported `ADD PK`/`SERIAL`/`UNIQUE`/`vector` (`citus`), `LISTEN`/`NOTIFY` (`yb`), multi-DB leaf or write `SAVEPOINT` (`yt`). |
| `XCEXF` | `cockroach` | `CREATE TEMP TABLE` blocked without `experimental_enable_temp_tables='on'`. |
| `42601` | `cockroach`, `pg18-*` | `LISTEN` unsupported (`crdb`), or `FOR ALL SEQUENCES` / `REFRESH SEQUENCES` invalid before PG 19. |
| `40001` | `cockroach`, `yt-cluster` | `WriteTooOldError` or `UNIQUE` serialization conflict. Retry in client (`--max-tries=200` / `/tmp/sb_wrap.lua`). |
| `42501` | `pgedge`, `cockroach` | Missing `output_plugin_libraries=pgoutput,spock_output` (`pgedge`), or `root` session isolation restriction (`cockroach-rc` uses `bench` role). |
| `54000` | `pgedge` | `SQL_ASCII` locale rejecting `chr()` in `T14`. Use escaped UTF-8 or UTF-8 template. |
| `57P03` | `yt-cluster` | `2/3` node loss (`YT-E1852`) halts writes until quorum returns. |

See [PG Multi-Master and Benchmarks Reference](../architecture-specs/pg-multimaster-and-benchmarks-reference.md) for benchmark and `T11`–`T18` matrices.
