# Action Logbook & Strategic Roadmap — Multi-DB Docker Environment

> **Governance Rule ([`AGENTS.md`](../AGENTS.md) §3 & [`.agents/rules/project-governance.md`](../.agents/rules/project-governance.md))**:
> This Action Logbook & Strategic Roadmap **MUST be systematically updated on every request, every change, and every result**:
> - New requests are logged under **"1. Ongoing Actions (`IN PROGRESS`)"** as soon as a GitHub Issue is opened.
> - Once validated by tests and merged via Pull Request, entries are completed with **Changes** and **Result** under **"2. Completed Actions (`COMPLETED`)"**.
> - The strategic roadmap and phase milestones below are kept in sync with development progress.

---

## 🗺️ Strategic Roadmap & Milestones

### Executive Phase Progress Dashboard

| Phase | Milestone Title | Target / Scope | Status | Verification Target |
| :--- | :--- | :--- | :---: | :--- |
| **Phase 1** | Test Parity across all HA Topologies | Galera, Repli, Patroni, PgPool, InnoDB, Mongo | ✅ Complete | `make test-all-topologies` |
| **Phase 2** | TLS Generalization & SAN Certs | End-to-end encrypted client connections | ✅ Complete | `make check-ssl-all` |
| **Phase 3** | Quality Improvements & Unified Testing | Shared test library, report aggregation, failover | ✅ Complete | `make test-all-report` |
| **Phase 4** | MySQLTuner E2E Topology Integration | Cross-project tuning audit integration | ✅ Complete | `make mysqltuner-all` |
| **Phase 5** | Sourcery AI Code & Security Hardening | 99 code review findings resolved across 36 PRs | ✅ Complete | `documentation/sourcery_ai_audit.md` |
| **Phase 6** | Governance & Engineering Standards | CIS Benchmarks rules, `< 15K` diff limit, registers | ✅ Complete | `python -m unittest discover -s tests -v` |
| **Phase 7** | Golang v2.0.0 Migration & Orchestrator | Statically compiled CLI, native PKI, verifiers, reports | ✅ Complete | `make test-go` |
| **Phase 8** | PostgreSQL Multi-Master & Distributed SQL (`v2.1.0`) | `pg-birep`, `pgedge`, `bucardo`, `citus`, `cockroach`, `yugabyte`, benchmarks | ✅ Complete | `make bench-pg-multimaster` |
| **Phase 9** | PostgreSQL Streaming, Logical, Extended Matrix & V2 Benchmarks (`v2.2.0`) | `pg-streaming`, `pg-logical`, `T11`-`T18` matrix, V2 suites (`E2`-`E4`, `H`, `G`, WAN `10/25/50ms`) | ✅ Complete | `make test-pg-extended`, `make bench-pg-v2` |
| **Phase 10** | Ponytail Quality Audit, Release CI, Test Expansion & Governance Consolidation | Automated release pipeline, 18 audit fixes, 46 Python + 9 Go test suites, unified registers | ✅ Complete | `python -m unittest discover -s tests -v`, `go test ./...` |
| **Phase 11** | PostgreSQL 18.6 Native Topologies, Benchmark Suite & `v2.3.0` Release | `pg18-streaming`, `pg18-logical`, `pg18-birep` (`uuidv7`), `bench-pg18`, Go CLI 19 topologies, `v2.3.0` tag | ✅ Complete | `make bench-pg18`, `go test ./...`, `./bin/mdb topologies` |
| **Phase 12** | Database Version Upgrades & EOL Decommissioning | Upgrade to MySQL 8.4/9.7 LTS, MariaDB 12.3 LTS, Percona 8.4 LTS, PG 18 standalone, CockroachDB v25.4, Traefik v3, HAProxy LTS; decommission 7 EOL versions | ✅ Complete | `python -m unittest discover -s tests -v`, `go test ./...`, CI `test-and-validate` |
| **Phase 13** | YT Cluster 1.21.3 (PG 18) Active-Active Topology & `v2.4.0` / `v2.4.1` | 3-node `yt-cluster` Compose stack, setup, `L1-L8`/`T11-T18`/`T_REVERT` tests, 36-row `bench-yt-cluster`, Go CLI 20 topologies | ✅ Complete | `make yt-cluster-test`, `make bench-yt-cluster`, `go test ./...`, `./bin/mdb topologies` |
| **Phase 14** | Unified `./mdb` CLI, 12 Usability Audit Fixes & `v2.5.0` Release | `pkg/catalog`, unified `./mdb`/`mdb.cmd`, bilingual wizard, 13 PG stack wrappers, `make lint`/`test`, EN/FR docs, `v2.5.0` sync | ✅ Complete | `python -m unittest discover -s tests -v`, `go test ./...`, CI `test-and-validate` |
| **Phase 15** | Durable Production-Tuned PG Compose Stacks & Unified 18-Topology Benchmark Harness (`v2.6.0`) | Tuned 13 PG Compose stacks (`fsync`/`RPO=0` preserved), YB/CRDB HAProxy LBs, `bench_pg_optimized_*` (`PG_SCALE=20`, `--resume`), unit/static tests, EN/FR docs, `v2.6.0` tag | ✅ Complete | `make bench-pg-optimized`, `bash ./tests/test_config.sh`, `python -m unittest`, `go test ./...` |
| **Phase 16** | Self-Contained Patroni Images, `mdb images` CLI & 31/31 Live E2E Parity (`v2.6.1`) | 3 non-root Patroni Dockerfiles + `Dockerfile.bench`, `mdb images` CLI (`31/31` images), Patroni 4.x/mTLS live E2E, EN/FR docs & governance | ✅ Complete | `./mdb images check`, `./mdb test patroni --suite`, `go test ./...`, `python -m unittest` |
| **Phase 17** | Documentation Audit Remediation, ASD-STE100 Parity, Diataxis Indexing & Hygiene Gate (`v2.6.3`) | Fix links/anchors/rules, remove dead audit logs, achieve 0 STE errors across 21 EN/FR docs, Diataxis `INDEX*`, add `test_docs_hygiene.py` & CI step, release `v2.6.3` | Complete | `python -W error::ResourceWarning -m unittest discover -s tests -v`, `release_notes.py --tag v2.6.3 --check` |
| **Phase 18** | Transparent Data Encryption (TDE) Documentation Parity & `v2.6.4` Release | EN/FR `tde_encryption*.md` guides, `TDE` product matrices, TLS layer note, `INDEX*` & `pg_multimaster*` links, `APP-032`/`IDEA-015`, release `v2.6.4` | Complete | `ste_check.py --no-vocab`, `python -W error::ResourceWarning -m unittest discover -s tests -v`, `release_notes.py --tag v2.6.4 --check` |
| **Phase 19** | Diataxis Documentation Portal, Versioned MkDocs Material & IONOS CI/CD | MkDocs Material config/hooks, `v2.3.0+` builder, 4-quadrant Diataxis docs (`docs/index.md` + 01..04), 2 unittest suites (`95` tests), `docs-ci`/`docs-publish` workflows, `RCA-143` | Complete | `unittest discover`, `diataxis_check.py --strict --check-ste`, `mkdocs build --strict`, `docs-ci.yml` |
| **Phase 20** | Architecture Unification & `v2.7.0` Release | Wrapper staleness & CI Go baseline, `pkg/catalog` SSOT, `pkg/ops`, Web UI multi-engine admin, HAProxy + TLS across all stacks | ✅ Complete | `go test ./...`, `python -m unittest discover -s tests -v`, `make test-config` |
| **Phase 21** | PG 19.0 GA, Third-Party Upgrades & `v2.8.0` | PG 19 stacks (`36` active, `24` TLS), Spock `5.0.15`, Citus `15.0.0`, CRDB `v26.4`, YB `2026.1.3.3`, YT `1.21.23`, Patroni/PgPool PG 19, Bucardo PG 18 | ✅ Complete | `make test-config`, `go test ./...`, `unittest`, `release_notes.py --tag v2.8.0 --check` |

---

### Detailed Milestones & Architecture

#### Phase 1: Test Parity Matrix (✅ Complete)
- All HA cluster test suites (`test_galera.sh`, `test_repli.sh`, `test_patroni.sh`, `test_pgpool.sh`, `test_innodb_cluster.sh`, `test_mongo_rs.sh`) share complete parity across 14 categories: Node Status, Cluster Status, Router Connectivity, Write Replication, Write Isolation, DDL Replication, CRUD Operations, Version Consistency, Concurrent Writes, Config Consistency, TLS/SSL Verification, Performance Benchmark, HTML Report, and Structured PASS/FAIL Counters.
- **Execution Order**:
  1. `make test-config` (Configuration and directory audit)
  2. `make test-all` (Standalone MySQL, MariaDB, Percona, PostgreSQL)
  3. Per-cluster targets (`make test-galera`, `make test-repli`, `make test-innodb`, `make test-pgpool`, `make test-patroni`, `make test-mongo`)
  4. Resilience & failover (`make test-failover`, `make test-backup-restore`)
  5. Consolidated run (`make test-all-topologies`)

#### Phase 2: TLS Generalization (✅ Complete)
- Galera & Replication: mounted TLS certs via `make gen-ssl`.
- Patroni: Docker-native SAN certs via `make gen-ssl-patroni`.
- PgPool-II: `make gen-ssl-pgpool`, `PGPOOL_PARAMS_SSL=on`.
- InnoDB Cluster: `make gen-ssl-innodb`, `require_secure_transport=ON`.
- MongoDB ReplicaSet: `make gen-ssl-mongo`, `--tlsMode requireTLS`.
- Unified targets: `make gen-ssl-all` and `make check-ssl-all`.

#### Phase 3: Quality Improvements & Automation (✅ Complete)
- Shared bash test library (`tests/lib/common.sh`) with standardized assertions.
- Consolidated dashboard reporting via `make test-all-report` (`scripts/aggregate_reports.sh`).
- Automated primary failover tests (`make test-failover`) and backup/restore tests (`make test-backup-restore`).
- GitHub Actions CI workflow (`.github/workflows/ci.yml`).

#### Phase 4: MySQLTuner E2E Integration (✅ Complete)
- Bridge between `multi-db-docker-env` and `MySQLTuner-perl` via `scripts/run_mysqltuner.sh`.
- Makefile audit targets: `mysqltuner-galera`, `mysqltuner-innodb`, `mysqltuner-repli`, `mysqltuner-all`.

#### Phase 5: Sourcery AI Security & Quality Hardening (✅ Complete)
- Security: TLS key permissions restricted to `600`, key directories to `755` (`scripts/gen_ssl_pgpool.sh`); unprivileged supervisor isolation (`conf/supervisord-patroni.conf`); clean token environment references; `.env` credential decoupling.
- Reliability: Pinned container tags (`pgpool:4.6`); Makefile error guards (`|| exit 1`); robust HTML report aggregation with word boundaries; clean CI failure propagation.
- Maintainability: Unified `SSL_FLAGS` initialization (`tests/lib/common.sh`); shared Group Replication online loop (`wait_for_innodb_gr_online`); array loop for MongoDB fallbacks.

#### Phase 6: Project Governance & Engineering Standards (✅ Complete)
- Reintegrated and aligned with CIS Benchmarks development framework: English documentation, `< 15,000` character PR diff limits, 8-step GitHub lifecycle, living Action Logbook and RCA Register, and automated unit tests (`tests/test_project_governance_rules.py`).

#### Phase 7: Golang v2.0.0 Migration & Orchestrator (✅ Complete)
- Major migration to statically compiled pure-Go CLI (`bin/mdb`), typed config (`pkg/config`), native x509 PKI (`pkg/pki`), declarative topologies (`pkg/topology`), pure-Go database health verifiers (`pkg/dbclient`), concurrent runner pipeline (`pkg/runner`), sysbench collector (`pkg/bench`), and embedded HTML reporting (`pkg/report`). Verified via `make test-go` with 0 data races.

---

## 1. Ongoing Actions (`IN PROGRESS`)

| Action ID | Date / Time (ISO) | Issue / Branch | Status | Request, Ongoing Changes & Expected Results |
| :--- | :--- | :--- | :--- | :--- |
| *None* | — | — | — | All current actions are completed and archived below. |

## 2. Completed Actions (`COMPLETED`)

### ACT-455 -- Format One Sentence Per Line in FR Explanation Docs (`#1263`)
- `2026-12-30` (`#1263`): applied one-sentence-per-line formatting across 4 FR docs in `docs/04-explications/`; verified `133` unit tests (`9` skipped), `44/44` doc/MkDocs checks (`-W error::ResourceWarning`), and strict EN/FR `mkdocs build`.

### ACT-454 -- Format One Sentence Per Line in EN Explanation Docs (`#1261`)
- `2026-12-30` (`#1261`): applied one-sentence-per-line formatting across 4 remaining EN docs in `docs/04-explanation/`; verified `133` unit tests (`9` skipped) and `44/44` doc/MkDocs checks (`-W error::ResourceWarning`).

### ACT-453 -- Format One Sentence Per Line in FR Reference Docs (`#1259`)
- `2026-12-30` (`#1259`): applied one-sentence-per-line formatting across 7 FR docs in `docs/03-reference-fr/`; verified `133` unit tests (`9` skipped) and `44/44` doc/MkDocs checks (`-W error::ResourceWarning`).

### ACT-452 -- Format One Sentence Per Line in EN Reference Docs (`#1257`)
- `2026-12-30` (`#1257`): applied one-sentence-per-line formatting across 7 EN docs in `docs/03-reference/`; verified `133` unit tests (`9` skipped) and `44/44` doc/MkDocs checks (`-W error::ResourceWarning`).

### ACT-451 -- Format One Sentence Per Line in FR How-To Guides (`#1255`)
- `2026-12-30` (`#1255`): applied one-sentence-per-line formatting across 6 FR guides in `docs/02-guides-pratiques/`; verified `133` unit tests (`9` skipped) and `44/44` doc/MkDocs checks (`-W error::ResourceWarning`).

### ACT-450 -- Format One Sentence Per Line in EN How-To Guides (`#1253`)
- `2026-12-30` (`#1253`): applied one-sentence-per-line formatting across 6 EN guides in `docs/02-how-to-guides/`; verified `133` unit tests (`9` skipped) and `44/44` doc/MkDocs checks (`-W error::ResourceWarning`).

### ACT-449 -- Format One Sentence Per Line in EN/FR Tutorials (`#1251`)
- `2026-12-30` (`#1251`): applied one-sentence-per-line formatting in `docs/01-tutorials/04-webui-and-mysql97-gr-lab.md` and `docs/01-tutoriels/04-lab-webui-et-mysql97-gr.md`; verified `133` unit tests (`9` skipped) and `44/44` doc/MkDocs checks (`-W error::ResourceWarning`).

### ACT-448 -- Format Global Topology & Routing and Remove Diataxis Mention (`#1249`)
- `2026-12-30` (`#1249`): removed visible Diataxis mention and split multi-sentence prose onto one sentence per line in `docs/04-explanation/architecture-overview/global-topology-and-routing.md`; verified `133` unit tests (`9` skipped), `44/44` doc/MkDocs checks (`-W error::ResourceWarning`), and strict EN/FR `mkdocs build`.

### ACT-447 -- Remove Visible Diataxis Mentions and Format Portal/ADR-002 Docs (`#1247`)
- `2026-12-30` (`#1247`): rephrased visible Diataxis/Diátaxis occurrences across `docs/index.md`, `docs/index_fr.md`, `docs/04-explanation/index.md`, `docs/04-explanation/design-decisions/adr-002-diataxis-versioned-mkdocs.md` (including H1 used by `mkdocs.yml`), `README.md`, and `README_fr.md` while keeping filenames/URLs intact; applied sentence-per-line formatting; verified `133` unittest (`9` skipped), `44/44` doc/MkDocs checks (`-W error::ResourceWarning`), strict EN/FR `mkdocs build`, and FR `.md-sidebar--secondary` (`RCA-198`).

### ACT-446 -- Special-Objects Runner & Static Tests (`#1245`)
- `2026-12-28` (`#1245`): added runner, static tests, and `Makefile` target; PG 17/18/19 (`148/0`) + `unittest`/`go test`/`make test-config` pass.

### ACT-445 -- Add Special-Object SQL Modules 06-10 (`#1243`)
- `2026-12-28` (`#1243`): added `tests/sql/pg_birep/06..10_*.sql` and `RCA-197`; `unittest`, `go test ./...`, `make test-config` pass.

### ACT-444 -- Add Special-Object SQL Modules 01-05 (#1241)
- `2026-12-28` (`#1241`): added `tests/sql/pg_birep/01..05_*.sql` and `RCA-195`/`RCA-196`; `unittest`, `go test ./...`, `make test-config` pass (`Refs #1241`).

### ACT-443 -- Format MkDocs `CHANGELOG/` Rendering and Add Prominent README Website Links (`#1239`)
- **Meta**: `2026-12-28` | `#1239` | `fix/issue-1239-changelog-md-and-readme-links` | COMPLETED: added `_escape_changelog_inline()` and `format_changelog_markdown()` in `scripts/mkdocs_hooks.py` (preserving root `Changelog`), wired `on_files()`, added top-level and ecosystem links to `https://multi-db-docker-env.lightpath.fr/` and `https://postgresql-cluster.lightpath.fr/` in `README.md`/`README_fr.md`, and extended `test_mkdocs_publishing.py` + `test_diataxis_documentation.py` (`unittest` + strict EN/FR MkDocs build pass, `Closes #1239`).

### ACT-442 -- Archive `ACT-437`, Align YT `1.21.23` Comments, and Sync `Changelog` (`#1237`)
- **Meta**: `2026-12-25` | `#1237` | `docs/issue-1237-logbook-yt-sync` | COMPLETED: moved `ACT-437` (`#1228`, PR `#1229` `2f5846f`) to Completed, updated `1.21.3` -> `1.21.23` comments/logs in `scripts/yt_cluster/setup_yt_cluster.sh` and `tests/test_yt_cluster.sh`, and synced `Changelog` `2.8.0` with post-tag PRs (`#1228`–`#1237`); `make test-config` and `unittest` pass (`Closes #1237`).

### ACT-441 -- Switch YugabyteDB HAProxy Health Check to HTTP `:9000` (`#1235`)
- **Meta**: `2026-12-25` | `#1235` | `fix/issue-1235-yb-haproxy-httpchk` | COMPLETED: replaced `option pgsql-check user yugabyte` in `conf/haproxy/yugabyte.cfg` with `option httpchk` (`port 9000`, `GET /api/v1/health-check`, `status 200`), updated `tests/test_repo_static.py`, and added static guard in `tests/test_pg_libs.py`; `unittest` & `go test ./...` pass (`Closes #1235`).

### ACT-440 -- Post-Conflict `probe_sub_stats` (`#1232`)
- `2026-12-25` (`#1232`): 4-tuple `probe_pg_features`, post-`T12` `probe_sub_stats` (`DISABLE`/`ENABLE`, poll, `FAIL`), tests pass (`Closes #1232`).

### ACT-439 -- Fix PG 18/19 Limits Probes Part 1 (`#1232`)
- **Meta**: `2026-12-25` | `#1232` | COMPLETED: fixed `AP / PA+EL`, `pg19-birep` `L1` `EXPECTED_LIMITATION`, `log_uni` `L1`/`T18` `manual REFRESH SEQUENCES`, PG 19 `io_min_workers`/`io_max_workers`; `unittest` & `go test` pass (`Refs #1232`; `probe_sub_stats` follows in PR 2).

### ACT-438 -- Fix `cockroach` `init_ds`, `pg-birep` `run_sb`, and Docs SFTP Timeout (`#1230`)
- **Meta**: `2026-12-24` | `#1230` | `fix/issue-1230-crdb-birep-sftp` | COMPLETED: replaced `pgbench -i` in `init_ds` for `cockroach*` with `_sql_seed` batched `generate_series` inserts + `ANALYZE`, extended `run_sb(..., hs=None)` + `bench_pg_multimaster.sh` for `pg-birep` `sbtest*` schema sync and subscription guards, raised `docs-publish.yml` `deploy-ionos` `timeout-minutes` to `25`, and added unit tests (`tests/test_pg_libs.py`); `unittest`, `go test ./...`, and `tests/test_config.sh` pass (`Closes #1230`).

### ACT-437 -- Propagate `lim_uq` via `_dtable` and Add SQLSTATE `55409` `yt_retry` Fallback (`#1228`)
- **Meta**: `2026-12-24` | `#1228` | `fix/issue-1228-limits-uq-yt-55409` | COMPLETED (PR `#1229` `2f5846f`): propagated `lim_uq` via `_dtable` in `bench_pg_lib.py`, `bench_pg_optimized_lib.py`, and `test_pg_limits_probes.py`, added SQLSTATE `55409` `yt_retry` fallback in `bench_yt_runner.sh`, and updated `tests/test_pg_libs.py` and `docs/RCA_REGISTER.md` (`Closes #1228`).

### ACT-436 -- M4 EN/FR Documentation Alignment & `v2.8.0` Release Sync (`#1216`)
- **Meta**: `2026-12-24` | `#1216` | COMPLETED across PRs `#1217`–`#1226` and PR 2 (`chore/issue-1216-release-v2.8.0`): aligned `README*.md`, `ROADMAP.md`, `POTENTIAL_ISSUES.md`, `docs/index*.md`, and EN/FR Diataxis `docs/01..04*` (`36` active envs, `24` TLS dirs, `32` E2E images, `16` PG stacks, PG 19, upgraded third-party versions, Bucardo PG 19 `escape_string_warning` incompatibility `RCA-181`), bumped `VERSION`/`cmd/mdb/main.go`/`Changelog` (`2.8.0`), rotated `Changelog` (`<= 600` lines); `release_notes.py --tag v2.8.0 --check`, `make build-go`, `make test-config`, `go test ./...`, and `unittest` pass (`Closes #1216`).

### ACT-427..435 -- PG 19 Benchmark Runners, PKI & PG 18/19 Functional Limits (`#1206`)
- **Meta**: `2026-12-24` | `#1206` | COMPLETED across PRs `#1207`..`#1214` and `feat/issue-1206-pg-limits-runner-sh` (`bench_pg_opt_*.py`, `ensure_pki`, `bench_pg19_*`, PKI across 5 PG runners + YT `1.21.23`, `test_pg_limits_probes.py`, `test_pg_limits_lib.py`, parameterized `log_sub` in `test_pg_extended_lib.py`, executable `test_pg_limits_runner.sh`, `TestPgLimitsLib`); `make test-config`, `go test ./...`, and `unittest` pass (`Closes #1206`).

### ACT-426 -- Wire PG 19 CLI Bench, Makefile, WebUI E2E & SSL/DBClient Guards (`#1203`)
- **Meta**: `2026-12-24` | `#1203` | `feat/issue-1203-pg19-cli-makefile` | COMPLETED across PR `#1204` (`commands_bench.go`, `commands_images.go`, `commands_ui_test.go`, `main_test.go`, `Makefile` `bench-pg19`/`clean-pg19`/`23 PG topologies`/`18.7`/`1.21.23`, `bench_pg_optimized_runner.sh` `SPEC`, `test_repo_static.py`) and PR `#1205` (`TestWebUILivePostgres19E2E`, `>= 24` TLS dirs in `test_security_ssl.sh`, `allow_unsafe_internals = true` in `postgres_mongo_test.go`); `make test-config`, `go test ./...`, and `unittest` pass (`Closes #1203`).

### ACT-425 -- Register `pg19-birep` in Catalog & Topology (`#1195`)
- **Meta**: `2026-12-24` | `#1195` | `feat/issue-1195-pg19-catalog-birep` | registered `pg19-birep` (`36` active envs, `24` clusters, `24` TLS dirs) in `catalog*.go`, `topology_test.go` (`25`), `main_test.go`, `ops_test.go`, `test_catalog_makefile_docs_parity.py`; `make test-config` & `go test` pass (`Closes #1195`).

### ACT-424 -- Register `pg19-logical` in Catalog & Topology (`#1195`)
- **Meta**: `2026-12-24` | `#1195` | `feat/issue-1195-pg19-catalog-logical` | registered `pg19-logical` (`34 -> 35` active envs, `22 -> 23` clusters, `23` catalog TLS dirs) in `pkg/catalog/catalog*.go`, `topology_test.go` (`24`), `main_test.go`, `ops_test.go`, and `test_catalog_makefile_docs_parity.py`; `make test-config`, `go test ./...`, and `unittest` pass (`< 15K`; `pg19-birep` follows in PR 4c).

### ACT-423 -- Register `pg19-streaming` in Catalog & Topology (`#1195`)
- **Meta**: `2026-12-24` | `#1195` | `feat/issue-1195-pg19-catalog-part2` | registered `pg19-streaming` (`33 -> 34` active envs, `21 -> 22` clusters, `22` catalog TLS dirs) in `pkg/catalog/catalog*.go`, `topology_test.go` (`23`), `main_test.go`, `ops_test.go`, and `test_catalog_makefile_docs_parity.py`; `make build-go`, `./mdb pki gen/verify all`, `make test-config`, `go test ./...`, and `unittest` pass (`< 15K`; `pg19-logical` & `pg19-birep` follow).

### ACT-422 -- Add PG 19 Multi-Master Docs & Register Standalone `postgres19` in Catalog (`#1195`)
- **Meta**: `2026-12-24` | `#1195` | `feat/issue-1195-pg19-catalog-part1` | updated EN/FR `pg-multimaster` reference docs for 16 PG stacks (`pg19-streaming`, `pg19-logical`, `pg19-birep`), registered standalone `postgres19` in `pkg/catalog/catalog*.go` (`32 -> 33` active envs), and updated `main_test.go`, `ops_test.go`, and `test_catalog_makefile_docs_parity.py`; `make test-config` and Diataxis/hygiene/MkDocs tests pass (`< 15K`; PG 19 cluster catalog registration follows in PR 4).

### ACT-421 -- Update EN/FR Topology & Port Matrices for PG 19 & Upgraded Stacks (`#1195`)
- **Meta**: `2026-12-24` | `#1195` | `docs/issue-1195-pg19-topology-port-matrix` | added `postgres19`, `pg19-streaming`, `pg19-logical`, `pg19-birep` and updated `patroni`/`pgpool`/`pgedge`/`bucardo`/`citus`/`cockroach`/`yugabyte`/`yt-cluster` versions and 24 active TLS directory references in `topology-and-port-matrix.md` and `matrice-topologies-et-ports.md`; `make test-config` and Diataxis/hygiene/MkDocs tests pass (`< 15K`; `pg-multimaster` docs and `pkg/catalog` follow in PR 3-4).

### ACT-420 -- Register PG 19 & Upgraded Stack Versions in EN/FR Product Matrices (`#1195`)
- **Meta**: `2026-12-24` | `#1195` | `docs/issue-1195-pg19-reference-matrices` | added `postgres19`, `pg19-streaming`, `pg19-logical`, `pg19-birep` and updated `pgedge`/`citus`/`cockroach`/`yugabyte`/`yt-cluster`/`patroni`/`pgpool`/`bucardo` versions and 32 E2E image counts in `supported-products-and-eol-matrix.md` and `produits-supportes-et-eol.md`; `make test-config` and Diataxis/hygiene/MkDocs tests pass (`< 15K`; `topology-and-port` matrices and `pkg/catalog` follow).

### ACT-419 -- Register PostgreSQL 19 PKI, DBClient Verifiers & Makefile Targets (`#1195`)
- **Meta**: `2026-12-24` | `#1195` | `feat/issue-1195-pg19-catalog-pki` | added `postgres19`/`postgres-19` SANs and `pg19-streaming`/`pg19-logical`/`pg19-birep` PKI specs (`pkg/pki/cert*.go`, 24 TLS dirs), registered `pg19-*` verifiers (`pkg/dbclient/*.go`), and added `postgres19`/`pg19-*` targets in `Makefile` (`STANDALONE_PROFILES`, `PG_STACKS`, `-status`); `make test-config`, `mdb pki gen/verify all`, `go test ./...`, and `unittest` pass (`< 15K`; EN/FR parity docs and `pkg/catalog` follow in PR 2-4).

### ACT-418 -- Add `pg19-birep` Bidirectional Logical Replication Stack (`#1191`)
- **Meta**: `2026-12-24` | `#1191` | `test/issue-1191-pg19-birep-guards` | PR `#1192` added `docker-compose-pg19-birep.yml`, `conf/haproxy/pg19_birep.cfg`, and `scripts/pg19_birep/setup_pg19_birep.sh`; PR `#1193` added `tests/test_pg19_birep.sh` (`21/0/9`, `uuidv7()`, `FOR ALL SEQUENCES`, `REFRESH SEQUENCES`, `pg_stat_subscription_stats`, `verify-ca` TLS, HAProxy RR, `L1-L8`, `T11-T18`) and `RCA-186`; PR 2b added `test_repo_static.py` PG 19 guards; `make test-config`, `go test ./...`, `unittest` pass (`Closes #1191`).

### ACT-417 -- Add `pg19-logical` Native Logical Replication Stack (`#1187`)
- **Meta**: `2026-12-24` | `#1187` | `test/issue-1187-pg19-logical-guards` | PR `#1188` added `docker-compose-pg19-logical.yml`, `conf/haproxy/pg19_logical.cfg`, and `scripts/pg19_logical/setup_pg19_logical.sh`; PR `#1189` added `tests/test_pg19_logical.sh` (`23/0/7`, `FOR ALL SEQUENCES`, `REFRESH SEQUENCES`, `pg_stat_subscription_stats`, `origin=none`, `substream=p`, `verify-ca` TLS, `L1-L8`, `T11-T18`) and `RCA-185`; PR 2b added `test_repo_static.py` PG 19 guards; `make test-config`, `go test ./...`, `unittest` pass (`Closes #1187`).

### ACT-416 -- Add `postgres19` & `pg19-streaming` Native Stack (`#1183`)
- **Meta**: `2026-12-24` | `#1183` | `test/issue-1183-pg19-streaming-guards` | PR `#1184` added `postgres19` + `pg19-streaming` Compose/HAProxy/setup; PR `#1185` added `tests/test_pg19_streaming.sh` (`22/0/5`, `L1-L8`, `T11-T18`, `WAIT FOR LSN`, `REPACK`, `effective_wal_level`, `pg_promote()`), `100755` script modes, and `RCA-184`; PR 2b added `test_repo_static.py` PG 19 guards; `make test-config`, `go test ./...`, `unittest` pass (`Closes #1183`).

### ACT-415 -- Remove Stale PgPool-II `4.4.3` & `postgres:17-alpine` Entries (`#1177`)
- **Meta**: `2026-12-24` | `#1177` | `chore/issue-1177-pgpool-image-cleanup` | removed obsolete `pgpool/pgpool:4.4.3`, `postgres:17` `pgpool` tag, and `postgres:17-alpine` from `cmd/mdb/commands_images.go`, updated `cmd/mdb/commands_images_test.go` (`pull=24`, `clusters=9`, `helpers=2`), and verified `make test-config`, `go test ./...`, and `unittest` (`Closes #1177`).

### ACT-414 -- Switch PgPool-II Cluster & WebUI Switchover to PG 19 / `pgpool2` 4.7.4 (`#1177`)
- **Meta**: `2026-12-24` | `#1177` | `feat/issue-1177-pgpool-switchover` | switched `docker-compose-pgpool.yml` (`postgres:19`, `:/var/lib/postgresql`, `multi-db-pgpool:latest`), `setup_replication.sh`, `test_pgpool.sh` (`25/0`), `pkg/webui/engine_exec.go` (`switchoverPgPool` PG 19/17 fallback), `catalog_admin_test.go`, `test_repo_static.py`; `make test-config`, `go test ./...`, `unittest` pass (`<15K`; stale `commands_images` cleanup next).

### ACT-413 -- Register `multi-db-pgpool:latest` (`4.7.4`) & PG 19 Catalog/Topology (`#1177`)
- **Meta**: `2026-12-24` | `#1177` | `feat/issue-1177-pgpool-pg19` | registered `multi-db-pgpool:latest` + `postgres:19` in `commands_images.go` / `commands_images_test.go` (keeping `pgpool/pgpool:4.4.3` until Compose switchover PR) and updated `catalog.go` (`pgpool` `19`, `ComposeBuild: true`) + `pkg/topology/pgpool.go`; `make test-config`, `go test ./...`, and `unittest` pass (`< 15K`).

### ACT-412 -- Prep PGDG `pgpool2` 4.7.4 Image & Patroni/Bucardo Metadata Cleanup (`#1177`)
- **Meta**: `2026-12-24` | `#1177` | `feat/issue-1177-pgpool-prep` | added self-contained `scripts/pgpool/Dockerfile` (`debian:trixie-slim` + PGDG `pgpool2` 4.7.4 + `postgresql-client-19`) and `scripts/pgpool/entrypoint.sh` (`PGPOOL_PARAMS_*` -> `pgpool.conf`, `0600` TLS key chown), updated `pkg/topology/patroni.go` (`PostgreSQL 19`) and `scripts/test_pg_extended_matrix.sh` (`Bucardo ... PG 18`), logged `RCA-182`; `make test-config`, `go test ./...`, and `unittest` pass (`< 15K`; Compose switchover in PR 2).

### ACT-411 -- Upgrade Patroni (`5.0.0`/PG 19) & Bucardo (`5.6.0`/PG 18) (`#1177`)
- **Meta**: `2026-12-24` | `#1177` | `feat/issue-1177-upgrade-patroni-pgpool-bucardo` | upgraded `patroni` (`postgres:19-trixie`, `5.0.0`) & `bucardo` (`postgres:18`, `plperl-18`, `/var/lib/postgresql`), updated `catalog.go`, `commands_images*.go`, `test_repo_static.py`; split `pgpool` (`pgpool2 4.7.4`/PG 19, `25/0`) to follow-up PR (`<15K`); `test_patroni.sh` (`14/0`), `test_bucardo.sh` (`7/0/7`), `make test-config`, `go test -race`, `unittest` pass.

### ACT-410 -- Upgrade CockroachDB (`v26.4.3`), YugabyteDB (`2026.1.3.3-b3`) & YT Cluster (`1.21.23`) (`#1175`)
- **Meta**: `2026-12-24` | `#1175` | `feat/issue-1175-upgrade-crdb-yb-yt` | upgraded `cockroach` (`latest-v26.4` `v26.4.3`), `yugabyte` (`2026.1.3.3-b3`, PG 15 YSQL ceiling), `yt-cluster` (`1.21.23`, PG `18.7`, no PG 19 upstream); added `allow_unsafe_internals = true` (`setup_cockroach.sh`, `test_cockroach.sh`, `pkg/dbclient/postgres.go`), updated `commands_images.go`, `catalog.go`, `test_pg_extended_matrix.sh`, `test_yt_cluster.sh`, and tests; live `test_cockroach` (`10/0`), `test_yugabyte` (`9/0`), `test_yt_cluster` (`13/0/5`), `make test-config`, `go test -race`, `unittest` pass (`< 15K`).

### ACT-409 -- Upgrade pgEdge (Spock 5 / PG 19) & Citus (15.0.0 / PG 19) (`#1173`)
- **Meta**: `2026-12-24` | `#1173` | `feat/issue-1173-upgrade-pgedge-citus` | upgraded `pgedge` (`19-spock5-minimal`, `/var/lib/pgsql/19/data`, `$PGDATA` in `setup_pgedge.sh`) & `citus` (`15.0.0-pg19`, `/var/lib/postgresql`), fixed `EXP_W2_BAL` in `test_citus.sh`, updated `commands_images.go`, `catalog.go`, `test_pg_extended_matrix.sh`, `test_pgedge.sh`, and `test_repo_static.py`; verified `test_pgedge.sh` (`11/0/6`), `test_citus.sh` (`9/0`), PG 18 smokes (`18.7` + `5.0.15`/`15.0.0`), and `make test-config` (`< 15K`).

### ACT-408 -- Subpage `hreflang` & Root FR Sitemap Index (`#1171`)
- **Meta**: `2026-12-21` | `#1171` | `fix/issue-1171-subpage-hreflang-fr-sitemap` | scoped `hreflang` to each subpage's URL + existing counterpart (`scripts/mkdocs_hooks.py`), added `/fr/sitemap.xml` to root index (`scripts/build_versioned_docs.py`), added E2E assertions, logged `RCA-178`.

### ACT-407 -- Head SEO, Absolute `hreflang` & CF Beacon (`#1169`)
- **Meta**: `2026-12-21` | `#1169` | `feat/issue-1169-seo-head-cf-beacon` | added `overrides/main.html`, `on_page_context()` (`scripts/mkdocs_hooks.py`) fixing 85-char duplicate `<title>`, absolute EN/FR/`x-default` `hreflang`, OG/Twitter/JSON-LD, and Cloudflare beacon `384b21e91c354d0c9758b0694abf2e0c`; updated workflows and `tests/test_mkdocs_publishing.py` (`< 15K`).

### ACT-406 -- Root SEO Crawl Manifests & Apache `X-Robots-Tag` (`#1167`)
- **Meta**: `2026-12-21` | `#1167` | `feat/issue-1167-seo-portal-remediation` | added root `robots.txt`, `sitemap.xml` (`<sitemapindex>`), `llms.txt`, `BingSiteAuth.xml`, and Apache `X-Robots-Tag: noindex, follow` / `Cache-Control` in `scripts/build_versioned_docs.py`, updated `docs-publish.yml` and `tests/test_mkdocs_publishing.py`, and logged `RCA-177` (`< 15K`).

### ACT-405 -- Resolve Secret Scanning Alert #1 & Add Static GitHub Token Leak Guard (`#1165`)
- **Meta**: `2026-12-20` | `#1165` | `fix/issue-1165-secret-scanning-guard` | resolved Secret Scanning alert `#1` (`state=resolved`, `resolution=revoked`) after verifying HTTP `401` token revocation, `main` removal of `scripts/fix_issue.sh` and `documentation/sourcery_ai_audit.md`, and minimized PR `#25`/`#26` Sourcery AI comments (`PRR_kwDOO686vM8AAAABIAMzpw`, `PRR_kwDOO686vM8AAAABIAU9VQ`); added `test_no_github_pat_or_legacy_audit_leaks` in `tests/test_repo_static.py` and logged `RCA-176` (`< 15K`).

### ACT-404 -- Wire CockroachDB mTLS Client Launchers & `cockroach-rc` Root Auth (`#1162`)
- **Meta**: `2026-12-08` | `#1162` | `fix/issue-1162-crdb-runner-wiring` | wired `launch_bench_client` / `launch_ext_client` across all 4 PG benchmark/matrix `.sh` runners, switched `cockroach-rc` to `root` + `PGOPTIONS=-c default_transaction_isolation=read\ committed` (avoiding `ALTER ROLE root` per `RCA-083`), hardened `shlex.quote(owner)` in `bench_pg_lib.py`, expanded `tests/test_pg_libs.py`, and updated `RCA-175` (`< 15K`).

### ACT-403 -- Add Shared CockroachDB mTLS Client Container Launchers (`#1161`)
- **Meta**: `2026-12-08` | `#1161` | `fix/issue-1161-crdb-bench-mtls` | added `launch_client_container` / `launch_bench_client` (`bench_pg_lib.py`, re-exported via `bench_pg_opt_common.py` + `bench_pg_optimized_lib.py`) and `launch_ext_client` (`test_pg_extended_lib.py`), added unit tests (`tests/test_pg_libs.py`), and logged `RCA-175` (`< 15K`; runner wiring follows in `#1162`).

### ACT-402 -- Fix CLI `--help` / `-h` Exit Codes (`#1158`)
- **Meta**: `2026-12-08` | `#1158` | `fix/issue-1158-cli-help-exit-zero` | `parseFlagHelp`, `runReportCmd`, `flag.ErrHelp` -> `nil`/`stdout` in `cmd/mdb/*.go`, `TestCLIHelpFlagsReturnNil`, `RCA-174`.

### ACT-401 -- Fix PKI Key Verification & Non-Windows `_find_mdb_bin` (`#1157`)
- **Meta**: `2026-12-08` | `#1157` | `fix/issue-1157-pki-key-verify-and-cli-help` | added PEM private key + combined bundle public-key validation in `pkg/pki/cert.go` (`VerifyTopologyCerts`) with mismatch/corrupted-bundle tests in `pkg/pki/cert_test.go`, preferred `mdb` over `mdb.exe` on non-Windows in `tests/test_webui_e2e.py`, and logged `RCA-173` (`< 15K`; `cmd/mdb` `--help` split to `#1158`).

### ACT-400 -- PR-14b (R5): `Makefile` Delegation, `PG_STACKS` Parity & Phase 20 Completion (`#1155`)
- **Meta**: `2026-12-08` | `#1155` | `refactor/issue-1155-makefile-delegation-r5` | delegated `Makefile` `test-%` (`PG_STACKS`), `down-%` (`MARIA_TOPOS`), `setup-repli`, `inject-employee-%`/`inject-sakila-%` (non-CI), `gen-ssl*`, and `clean-data` targets to `./mdb`, included `$(PG_STACKS)` in `test-all-topologies`, switched `cockroach-status` to `--certs-dir=/cockroach/certs`, expanded `check-ssl-all` across `ssl` + `ssl/*`, and marked Phase 20 `✅ Complete` (`< 15K`).

### ACT-399 -- PR-14a (R5): PG 17 Baseline Suite & Multi-Topology SSL Audit (`#1153`)
- **Meta**: `2026-12-08` | `#1153` | `feat/issue-1153-r5-makefile-tests-ssl` | added `tests/test_pg17_baseline.sh` (sync replication, `verify-ca` TLS, `25006`, HAProxy) and updated `cmd/mdb/main_test.go`, plus extended `tests/test_security_ssl.sh` using isolated `mdb pki gen all --dir` + `mdb pki verify all` across all 21 TLS dirs (`< 15K`; `Makefile` delegation follows in `PR-14b`).

### ACT-398 -- PR-13c-3c: Update `yugabyte` Go Callers to `verify-ca` TLS (`#1151`)
- **Meta**: `2026-12-08` | `#1151` | `feat/issue-1151-yugabyte-go-callers` | propagated `PGSSLMODE=verify-ca` / `PGSSLROOTCERT=/home/yugabyte/certs/ca.crt` (plus `sslmode=require` fallback in `client_cmd`) across `pkg/catalog/client_cmd.go`, `pkg/dbclient/postgres.go`, `pkg/ops/backup.go`, and unit tests (`< 15K`).

### ACT-397 -- PR-13c-3b: Enable `yugabyte` Catalog TLS & Record `APP-022`/`APP-028` Invalidation (`#1149`)
- **Meta**: `2026-12-08` | `#1149` | `feat/issue-1149-yugabyte-catalog-rca` | configured `TLSDir: "ssl/yugabyte"` and `RequiredCerts` (`ca.crt`, `node.yb-node{1..3}.crt`) in `pkg/catalog/catalog.go` (21/21 TLS dirs), updated `pkg/catalog/catalog_test.go`, and recorded TLS benchmark baseline invalidation in `docs/RCA_REGISTER.md` (`APP-022`/`APP-028`) (`< 15K`; Go callers follow in `PR-13c-3c`).

### ACT-396 -- PR-13c-3a: Enable TLS on `yugabyte` Stack & Scripts (`#1147`)
- **Meta**: `2026-12-08` | `#1147` | `feat/issue-1147-yugabyte-tls` | enabled YSQL client-to-server TLS (`--tserver_flags` `certs_dir` + `use_client_to_server_encryption=true,certs_for_client_dir`, `0600` per-node cert copy) in `docker-compose-yugabyte.yml` and unconditional `verify-ca` in `scripts/yugabyte/setup_yugabyte.sh` + `tests/test_yugabyte.sh` (`< 15K`; catalog/RCA and Go callers follow in `PR-13c-3b`/`3c`).

### ACT-395 -- PR-13c-2c: Enable `cockroach` Catalog `TLSDir` & Certs (`#1145`)
- **Meta**: `2026-12-08` | `#1145` | `feat/issue-1145-crdb-catalog-tls` | configured `TLSDir: "ssl/cockroach"` and `RequiredCerts` (`ca.crt`, `node.crt`, `client.root.crt`) in `pkg/catalog/catalog.go`, updated `pkg/catalog/catalog_test.go`, and updated `pkg/webui/admin_test.go` for passworded CRDB user creation (`< 15K`).

### ACT-394 -- PR-13c-2b: Update `cockroach` Go Callers to mTLS (`#1143`)
- **Meta**: `2026-12-08` | `#1143` | `feat/issue-1143-crdb-go-callers` | switched CockroachDB Go callers (`pkg/catalog/client_cmd.go`, `pkg/dbclient/postgres.go`, `pkg/ops/backup.go`) and unit tests from `--insecure` / `sslmode=disable` to `--certs-dir=/cockroach/certs` and `verify-ca` mTLS DSNs (`< 15K`; catalog `TLSDir`/`RequiredCerts` and `admin_test.go` follow in `PR-13c-2c`).

### ACT-393 -- PR-13c-2a: Enable mTLS on `cockroach` Stack & Scripts (`#1141`)
- **Meta**: `2026-12-08` | `#1141` | `feat/issue-1141-cockroach-tls` | enabled mTLS (`--certs-dir=/cockroach/certs`, `0600` key copy, HTTPS healthchecks) in `docker-compose-cockroach.yml`, HAProxy SSL/CA backend checks in `conf/haproxy/cockroach.cfg`, and `--certs-dir`/`verify-ca` in `scripts/cockroach/setup_cockroach.sh` and `tests/test_cockroach.sh` (`< 15K`; Go callers and catalog follow in `PR-13c-2b`/`2c`).

### ACT-392 -- PR-13c-1: Enable TLS on `citus` & `yt-cluster` (`#1139`)
- **Meta**: `2026-12-08` | `#1139` | `feat/issue-1139-citus-yt-tls` | enabled server TLS (`ssl=on`, `0600` key copy) across `docker-compose-{citus,yt-cluster}.yml`, `PGSSLMODE=verify-ca` + `PGSSLROOTCERT` on Citus nodes, and catalog `TLSDir`/`RequiredCerts` (`< 15K`).

### ACT-391 -- PR-13b-2c: Enable TLS on `pgedge` Spock 5 (`#1137`)
- **Meta**: `2026-12-08` | `#1137` | `feat/issue-1137-pgedge-tls` | enabled server TLS (`ssl=on`, `user: "0:0"` + `0600` key copy + `runuser -u postgres` drop) in `docker-compose-pgedge.yml`, `verify-ca` Spock node/subscription DSNs in `scripts/pgedge/setup_pgedge.sh`, and catalog `TLSDir`/`RequiredCerts` (`< 15K`).

### ACT-390 -- PR-13b-2b: Enable TLS on `pg18-logical`, `pg18-birep` & `bucardo` (`#1135`)
- **Meta**: `2026-12-08` | `#1135` | `feat/issue-1135-pg18-logical-birep-bucardo-tls` | enabled server TLS (`ssl=on`, `0600` key copy) across `docker-compose-{pg18-logical,pg18-birep,bucardo}.yml`, `verify-ca` on `bucardo_daemon` (`PGSSLMODE`/`PGSSLROOTCERT`), and catalog `TLSDir`/`RequiredCerts` (`< 15K`).

### ACT-389 -- PR-13b-2a: Enable TLS on `pg18-streaming` (`#1133`)
- **Meta**: `2026-12-08` | `#1133` | `feat/issue-1133-pg18-streaming-tls` | enabled server TLS (`ssl=on`, `0600` key copy) across `pg18_standalone`, `pg18_stream_primary`, and `pg18_stream_standby`, `verify-ca` replication (`psql`, `pg_basebackup`, `primary_conninfo`), and catalog `TLSDir`/`RequiredCerts` (`< 15K`).

### ACT-388 -- PR-13b-1c: Enable TLS on `pg-logical` & `pg-birep` (`#1131`)
- **Meta**: `2026-12-08` | `#1131` | `feat/issue-1131-pg-logical-birep-tls` | enabled server TLS (`ssl=on`, `0600` key copy) on `docker-compose-pg-{logical,birep}.yml`, `verify-ca` subscription connections in `scripts/pg_common/setup_{logical,birep}.sh`, and catalog `TLSDir`/`RequiredCerts` (`< 15K`).

### ACT-387 -- PR-13b-1b: Enable TLS on `pg-streaming` (`#1129`)
- **Meta**: `2026-12-08` | `#1129` | `feat/issue-1129-pg-streaming-tls` | enabled server TLS (`ssl=on`, `0600` key copy), `verify-ca` replication (`psql`, `pg_basebackup`, `primary_conninfo`), and catalog `TLSDir`/`RequiredCerts` on `pg-streaming` (`< 15K`; `pg-logical`/`pg-birep` follow in `PR-13b-1c`).

### ACT-386 -- PR-13b-1a: Enable TLS on `pg17-baseline` (`#1127`)
- **Meta**: `2026-12-08` | `#1127` | `feat/issue-1127-pg17-clusters-tls` | enabled server TLS (`ssl=on`, `0600` key copy), `verify-ca` replication (`pg_basebackup`, `primary_conninfo`), and catalog `TLSDir`/`RequiredCerts` on `pg17-baseline`, plus `withTempDir(t)` in `TestPGStacks_UpRunsComposeAndSetupWithBucardoBuild` (`< 15K`; `pg-streaming`/`pg-logical`/`pg-birep` split to `PR-13b-1b`/`1c`).

### ACT-385 -- PR-13a-2: Enable TLS Across Standalone Compose, Catalog & Topology (`#1125`)
- **Meta**: `2026-12-08` | `#1125` | `feat/issue-1125-standalone-tls` | wired TLS mounts, `0600` key copy entrypoints, and `-h 127.0.0.1` PG healthcheck in `docker-compose.yml`, populated standalone `TLSDir`/`RequiredCerts` in `pkg/catalog`, added auto-PKI check/gen in `StandaloneTopology.UpProfile`, and enabled TLS verification in `tests/test_lab.py` (`< 15K`).

### ACT-384 -- PR-13a-1: Extend `pkg/pki` (`#1123`)
- **Meta**: `2026-12-08` | `#1123` | `feat/issue-1123-extend-pki-pg-distributed` | added `DualAuth`, `pgTopo()`, standalone SANs, 12 PG + `cockroach`/`yugabyte` topologies, and dual-EKU checks in `pkg/pki` (`< 15K`; Compose wiring in `PR-13a-2`..`13c`).

### ACT-383 -- PR-12c-4: Standardize PG Bench/Matrix Runner Passwords & Global Guard (`#1121`)
- **Meta**: `2026-12-08` | `#1121` | `chore/issue-1121-standardize-pg-bench-passwords` | replaced `pg_poc_ephemeral` with `rootpass` across all 6 PG bench/matrix runner scripts while preserving `PG_LAB_PASSWORD` fallback behavior and added global `pg_poc_ephemeral` regression guard across `docker-compose*.yml`, `scripts/`, and `tests/*.sh` in `tests/test_repo_static.py` (`< 15K`).

### ACT-382 -- PR-12c-3b: Standardize pgEdge, CockroachDB, YugabyteDB & PG Test Scripts (`#1119`)
- **Meta**: `2026-12-08` | `#1119` | `chore/issue-1119-standardize-pgedge-crdb-yb-scripts` | bound host ports to `${BIND_ADDR:-127.0.0.1}` across `docker-compose-{pgedge,cockroach,yugabyte}.yml` and `tests/test_pg_birep.sh`, replaced `pg_poc_ephemeral` with `${DB_ROOT_PASSWORD:-rootpass}` across `docker-compose-pgedge.yml`, `scripts/pgedge/setup_pgedge.sh`, and `tests/test_pg*.sh`, and expanded `tests/test_repo_static.py` parity checks (`< 15K`; bench/matrix runners split to `PR-12c-4`).

### ACT-381 -- PR-12c-3: Standardize PG Stacks Batch 2 (`#1117`)
- **Meta**: `2026-12-08` | `#1117` | `chore/issue-1117-standardize-pg-stacks-2` | standardized `docker-compose-{pg18-birep,bucardo,citus,yt-cluster}.yml`, `bucardo_daemon` healthcheck+PID guard, setup/test scripts (`lib.sh`, Citus, YT, Bucardo, `pg18-birep`), and `tests/test_repo_static.py` (`< 15K`; `pgedge`/`cockroach`/`yugabyte` split to follow-up).

### ACT-380 -- PR-12c-2: Standardize PG Stacks Batch 1 (`#1115`)
- **Meta**: `2026-12-08` | `#1115` | `chore/issue-1115-standardize-pg-stacks-1` | updated `docker-compose-{pg17-baseline,pg-streaming,pg-logical,pg-birep,pg18-streaming,pg18-logical}.yml` to `${BIND_ADDR:-127.0.0.1}:` host port bindings and `${DB_ROOT_PASSWORD:-rootpass}` (`< 15K`).

### ACT-379 -- PR-12c-1: Standardize Standalone Compose (`#1113`)
- **Meta**: `2026-12-08` | `#1113` | `chore/issue-1113-standardize-standalone-compose` | bound Traefik host ports to `${BIND_ADDR:-127.0.0.1}`, unified `${DB_ROOT_PASSWORD:-rootpass}`, added `restart: unless-stopped` + `--ping=true` healthcheck on `traefik` and YAML-anchored healthchecks across all 11 standalone DBs in `docker-compose.yml` (`< 15K`).

### ACT-378 -- PR-12b-2: Standardize Patroni & PgPool-II Compose Files (`#1111`)
- **Meta**: `2026-12-08` | `#1111` | `chore/issue-1111-standardize-patroni-pgpool` | standardized `docker-compose-{patroni,pgpool}.yml` (`${BIND_ADDR:-127.0.0.1}`, `restart: unless-stopped`, healthchecks) and unified `REPLI_USER`/`REPLI_PASS` across pgpool compose, `pg_primary.conf`, and `setup_replication.sh` (`< 15K`).

### ACT-377 -- PR-12b-1: Standardize InnoDB & MongoDB Compose Files (`#1109`)
- **Meta**: `2026-12-08` | `#1109` | `chore/issue-1109-standardize-innodb-mongo` | bound all host ports to `${BIND_ADDR:-127.0.0.1}` and added node/HAProxy healthchecks across `docker-compose-{innodb,innodb97}-cluster.yml` and `docker-compose-{mongo,mongo8}-rs.yml` (`< 15K`).

### ACT-376 -- PR-12a-docs: Update Galera HAProxy Port to `3307` in Docs (`#1107`)
- **Meta**: `2026-12-08` | `#1107` | `docs/issue-1107-galera-port-3307-docs` | updated Galera LB default host port `3306` -> `3307` in `README.md`, `README_fr.md`, and EN/FR reference matrices (`< 15K`).

### ACT-375 -- PR-12a: Standardize Galera & Repli Compose Files (`#1105`)
- **Meta**: `2026-12-08` | `#1105` | `fix/issue-1105-standardize-galera-repli` | standardized `docker-compose-{galera,repli}.yml`, `Makefile` `clean-%` (`down -v`), catalog/tests/profiles (`< 15K`; docs `:3307` follow-up).

### ACT-374 -- PR-11b-2d: Sync Patroni FR Docs & Tests (`#1103`)
- **Meta**: `2026-12-07` | `#1103` | `docs/issue-1103-sync-patroni-fr-docs` | synced 4 FR reference docs, `scripts/gen_ssl_patroni.sh`, and `tests/test_repo_static.py` to `ssl/patroni/` + `./mdb pki gen patroni` (`< 15K`).

### ACT-373 -- PR-11b-2c: Retire `generate_certs.sh` (`#1101`)
- **Meta**: `2026-12-07` | `#1101` | `refactor/issue-1101-retire-patroni-generate-certs` | retired `scripts/patroni/generate_certs.sh` (`< 15K`).

### ACT-372 -- PR-11b-2b: Update Patroni SSL EN Docs (`#1099`)
- **Meta**: `2026-12-07` | `#1099` | `docs/issue-1099-patroni-ssl-docs` | updated all 7 EN Diátaxis docs from `certs_patroni/` and `generate_certs.sh` to `ssl/patroni/` and `./mdb pki gen patroni` (`< 15K`; FR docs + `generate_certs.sh` retirement follow in `PR-11b-2c`).

### ACT-371 -- PR-11b-2a: Remove `certs_patroni` Code/Config Refs (`#1097`)
- **Meta**: `2026-12-07` | `#1097` | `refactor/issue-1097-remove-certs-patroni-refs` | removed `certs_patroni` from `commands_admin.go`, `.gitignore`, `mkdocs*.yml`, `test_mkdocs_publishing.py`, and `test_patroni.sh` (`< 15K`; EN/FR docs & `generate_certs.sh` removal in follow-up).

### ACT-370 -- PR-11b-1b: Wire Patroni SSL (`#1095`)
- **Meta**: `2026-12-07` | `#1095` | `refactor/issue-1095-wire-patroni-ssl` | wired `ssl/patroni/` across topology, catalog, Compose, Makefile (`patroni-gen-certs`, `check-ssl-all`), and `gen_ssl_patroni.sh` (`< 15K`; `.gitignore`/`commands_admin`/mkdocs/docs deferred to PR-11b-2).

### ACT-369 -- PR-11b-1a: Native Patroni PKI Bundle (`#1093`)
- **Meta**: `2026-12-07` | `#1093` | `refactor/issue-1093-unify-patroni-pki` | added native Patroni mTLS bundle generation/verification (`ssl/patroni/`) in `pkg/pki/cert.go` + unit tests (`< 15K`; Compose/catalog/topology wiring split to follow-up PR).

### ACT-368 -- PR-11a-docs: Update `mongo8` SSL Reference Docs (`#1091`)
- **Meta**: `2026-12-07` | `#1091` | `docs/issue-1091-mongo8-ssl-docs` | updated EN/FR TLS and topology reference matrices from `ssl/certs/mongo8/` to `ssl/mongo8/` (`< 15K`).

### ACT-367 -- PR-11a: Normalize `mongo8` SSL Dir (`#1089`)
- **Meta**: `2026-12-07` | `#1089` | `refactor/issue-1089-normalize-mongo8-ssl-dir` | normalized `ssl/certs/mongo8` -> `ssl/mongo8` across PKI, catalog, topology, Compose, Makefile, `gen_ssl_mongo.sh`, and governance tests (`< 15K`; reference docs split to follow-up PR).

### ACT-366 -- PR-10b: HAProxy PG Stacks 2 (`#1087`)
- **Meta**: `2026-12-07` | `#1087` | `feat/issue-1087-haproxy-pg-stacks-2` | added `conf/haproxy/{pg18_logical,bucardo,citus,yt_cluster}.cfg`, Compose `haproxy_*`, catalog `Proxies`, `e2eImages`, parity checks (`< 15K`).

### ACT-365 -- PR-10a: HAProxy for Direct PG Stacks 1 (`#1085`)
- **Meta**: `2026-12-07` | `#1085` | `feat/issue-1085-haproxy-pg-stacks-1` | added `conf/haproxy/{pg17_baseline,pg_streaming,pg_logical,pg18_streaming}.cfg`, Compose `haproxy_*` services, Go catalog `Proxies`, `e2eImages`, and `test_repo_static.py` checks (`< 15K`).

### ACT-364 -- PR-9: Unify HAProxy Configs (`#1083`)
- **Meta**: `2026-12-07` | `#1083` | `refactor/issue-1083-unify-haproxy-cfgs` | moved 5 `scripts/*/haproxy.cfg` to `conf/haproxy/*.cfg`, updated Compose mounts, added `mongo2..3`/`mongo8_n2..3` backends, updated `test_repo_static.py` (`< 15K`).

### ACT-363 -- PR-8b (`#1081`)
- **Meta**: `2026-12-07` | `#1081` | `feat/issue-1081-webui-write-admin-ui` | multi-engine schemas/users/vars UI + `mongodb` kill fallback + Node VM contract (`< 15K`).

### ACT-362 -- PR-8a-5 (`#1079`)
- **Meta**: `2026-12-07` | `#1079` | `feat/issue-1079-pgpool-switchover` | `pgpool` switchover (`pg_promote`, slot sync, `standby.signal` rejoin, `docker restart pgpool`, `< 15K`).

### ACT-361 -- PR-8a-4 (`#1077`)
- **Meta**: `2026-12-07` | `#1077` | `feat/issue-1077-mongo-killop-repli-pgpool-switchover` | `mongodb` `killOp` + `repli` switchover (`log_slave_updates=ON`; `pgpool` deferred to PR-8a-5, `< 15K`).

### ACT-360 -- PR-8a-3: Variables Admin (`#1075`)
- **Meta**: `2026-12-07` | `#1075` | `feat/issue-1075-multi-engine-variables-admin` | added PG/CRDB tuning and YugabyteDB read-only `pg_settings` to `/api/admin/variables` (`validateTunableValue`, `< 15K`).

### ACT-359 -- PR-8a-2: Multi-Engine Write Admin (`users`) (`#1073`)
- **Meta**: `2026-12-07` | `#1073` | `feat/issue-1073-multi-engine-users-admin` | added PostgreSQL, CockroachDB, YugabyteDB, and MongoDB `create`/`grant`/`drop` user admin in `admin_server.go` (`isProtectedUser`, role allowlist, CRDB insecure handling, `ON_ERROR_STOP` / `try-catch`, secret redaction) + unit tests (`< 15K`).

### ACT-358 -- PR-8a-1: Multi-Engine Write Admin (`schemas`) (`#1071`)
- **Meta**: `2026-12-07` | `#1071` | `feat/issue-1071-multi-engine-write-admin` | added PostgreSQL, CockroachDB, YugabyteDB, and MongoDB create/drop write support in `pkg/webui/admin_server.go` (`POST /api/admin/schemas`) with `reSQLIdent`/`reMongoDB` and expanded `systemSchemas` guards plus unit tests in `admin_test.go`; `users` (`PR-8a-2`) and `variables` (`PR-8a-3`) deferred to keep PR `< 10K`.

### ACT-357 -- PR-7d: Delete `interactive_runner.py` (`#1069`)
- **Meta**: `2026-12-07` | `#1069` | `chore/issue-1069-remove-interactive-runner` | deleted deprecated `interactive_runner.py` (isolated legacy-file deletion under `APP-031`), completing removal of legacy Python runner scripts.

### ACT-356 -- PR-7c: Delete `mysql_docker.py` (`#1067`)
- **Meta**: `2026-12-07` | `#1067` | `chore/issue-1067-remove-mysql-docker` | deleted deprecated `mysql_docker.py` helper ahead of `interactive_runner.py` removal (`< 15K`).

### ACT-355 -- PR-7b: Delete `tests/test_python_runners.py` (`#1065`)
- **Meta**: `2026-12-07` | `#1065` | `chore/issue-1065-remove-test-python-runners` | deleted `tests/test_python_runners.py` (isolated legacy-file deletion under `APP-031`), preserved `test_makefile_usability_fixes_and_delegation` in `tests/test_repo_static.py`, and removed the `test_python_runners.py` reference in `tests/README.md`.

### ACT-354 -- PR-7a: Remove Active `mysql_docker.py` & `interactive_runner.py` References (`#1063`)
- **Meta**: `2026-12-07` | `#1063` | `chore/issue-1063-remove-python-runner-refs` | removed `mysql_docker` / `interactive_runner` imports and test blocks from `tests/test_python_audit_fixes.py` and `tests/test_secure_password.sh`, and cleaned active references in EN/FR utility script reference docs and `adr-001-unified-mdb-cli.md` ahead of file removal (`< 15K`).

### ACT-353 -- PR-6c-4c: Delete `opsErr` & Migrate `datasets.go:handleJobByID` Error (`#1061`)
- **Meta**: `2026-12-07` | `#1061` | `refactor/issue-1061-delete-opserr` | deleted `opsErr` (`ops_backup.go`) and migrated `ops_backup.go`, `ops_access_proxy.go`, and `datasets.go:handleJobByID` error responses onto `writeJSONError`; deferred `query.go`/`status.go` inline error maps to stay `< 13.5K` (`< 15K`).

### ACT-352 -- PR-6c-4b: Delete `writeCatErr` & Unify Remaining JSON Decoders (`#1059`)
- **Meta**: `2026-12-07` | `#1059` | `refactor/issue-1059-delete-writecaterr` | deleted `writeCatErr` (`catalog_admin.go`), migrated all `catalog_admin.go` and `datasets.go` error calls to `writeJSONError`, and consolidated `datasets.go` and `query.go` body decoding onto `decodeJSONBody`; `opsErr` queued for `PR-6c-4c` (`< 15K`).

### ACT-351 -- PR-6c-4a: Unify JSON Body Decoders & `writeAdminErr` onto `server.go` Helpers (`#1057`)
- **Meta**: `2026-12-07` | `#1057` | `refactor/issue-1057-unify-json-helpers` | added `writeJSONError` and `decodeJSONBody` in `server.go`, migrated `decodeAdminJSON`, `decodeCatJSON`, `opsDecode`, and `writeAdminErr` (`admin_gr.go`, `admin_server.go`, `catalog_admin.go`, `ops_backup.go`), and added unit tests in `core_test.go`; queued `writeCatErr` (`PR-6c-4b`) and `opsErr` (`PR-6c-4c`) to stay `< 15K` (`< 13.5K`).

### ACT-350 -- PR-6c-3: Delete `opsJobStore` Wrapper (`#1055`)
- **Meta**: `2026-12-07` | `#1055` | `refactor/issue-1055-delete-opsjobstore` | deleted `opsJobStore` (`ops_backup.go`) and updated `ops_test.go` to call `s.jobStore()` directly (`< 15K`).

### ACT-349 -- PR-6c-2b: Unify `opsLiveCtr`/`opsMatchEnvLive` into `catContainer`/`matchEnvContainers` (`#1053`)
- **Meta**: `2026-12-07` | `#1053` | `refactor/issue-1053-unify-opslivectr` | deleted `opsLiveCtr`, `opsIsNonDB`, and `opsMatchEnvLive` in `ops_backup.go`/`ops_access_proxy.go` in favor of `catContainer`/`matchEnvContainers` (`engine_exec.go`), and added `opsEnvPods` sidecar/proxy filtering and `CustomEnv` `matchEnvContainers` unit tests in `ops_test.go` (`< 15K`).

### ACT-348 -- PR-6c-2a: Delete `catJobStore` Wrapper (`#1051`)
- **Meta**: `2026-12-07` | `#1051` | `refactor/issue-1051-unify-jobstore-livectr` | deleted `catJobStore` (`catalog_admin.go`) and updated `catalog_admin_test.go` to call `s.jobStore()` directly; queued `opsLiveCtr` unification (+ `opsEnvPods`/`matchEnvContainers` tests), `opsJobStore`, and error/JSON helpers for `PR-6c-2b+` (`< 15K`).

### ACT-347 -- PR-6c-1: Unify Active Env Resolvers (`#1049`)
- **Meta**: `2026-12-07` | `#1049` | `refactor/issue-1049-consolidate-webui-helpers` | unified `resolveEnv`, `resolveAdminEnv`, and `opsLookupEnv` into `Server.resolveActiveEnv` (`server.go`) with explicit-`env` guard on backup/restore (`< 15K`).

### ACT-346 -- PR-6b-2: Catalog-Driven `/haproxy-stats?env=<id>` & TLS HTML Stats Fetch (`#1047`)
- **Meta**: `2026-12-07` | `#1047` | `fix/issue-1047-haproxy-stats-env-catalog` | updated `handleHAProxyHTML` (`?env=<id>`, `CustomEnv`, `400`/`404`, live container + `InternalStatsPort`/`StatsURI`/`TLS`) and `fetchHAProxy` (`OPENSSL`/`wget --no-check-certificate`), and added multi-env/TLS tests (`< 15K`).

### ACT-345 -- PR-6b-1: Catalog-Driven `annotateNodeProxyStatus` & UI Proxy Badges (`#1045`)
- **Meta**: `2026-12-07` | `#1045` | `fix/issue-1045-catalog-driven-proxy-telemetry` | drove `annotateNodeProxyStatus` and `catalogProxyStatus` from `catalog.ProxySpec` (`RWBackend`/`ROBackend` + Compose container matching), removed regex fallback in `app.js`, and added multi-stack tests; queued `/haproxy-stats?env=` & TLS HTML fetch for `PR-6b-2` (`< 15K`).

### ACT-344 -- PR-6a-2b: Delete Dead Solution Dataset Helpers & Restore Multi-Engine Test Coverage (`#1043`)
- **Meta**: `2026-12-07` | `#1043` | `refactor/issue-1043-delete-dead-solution-dataset-helpers` | deleted `SolutionDataset`, `listSolutionDatasets`, `injectSolutionDataset` (`engine_exec.go`) and unused `datasets.go` shims, and added `cockroach`/`yugabyte` `POST /api/query` (`query_test.go`) and `GET /api/admin/processlist?env=cockroach` (`admin_test.go`) tests (`< 15K`).

### ACT-343 -- PR-6a-2a: Remove Unused `/api/solution` Datasets Routes (`#1041`)
- **Meta**: `2026-12-07` | `#1041` | `refactor/issue-1041-remove-solution-datasets-routes` | deleted `datasets`/`datasets/inject` routes in `catalog_admin.go` and cleaned `catalog_admin_test.go` (404 checks + mock cleanup); queued dead `engine_exec.go`/`datasets.go` helpers and `query_test`/`admin_test` cases for `PR-6a-2b` (`< 15K`).

### ACT-342 -- PR-6a-1: Remove Unused `/api/solution` Query/Admin Routes (`#1039`)
- **Meta**: `2026-12-07` | `#1039` | `refactor/issue-1039-remove-unused-solution-routes` | deleted `query`, `admin`, `admin/kill` routes/handlers from `pkg/webui/catalog_admin.go` and updated `catalog_admin_test.go` (404 checks); queued `datasets`/`datasets/inject` + dead `engine_exec.go`/`datasets.go` helpers for `PR-6a-2` (`< 15K`).

### ACT-341 -- PR-5b-2: Wire `mdb bench --json` (`#1037`)
- **Meta**: `2026-12-07` | `#1037` | `feat/issue-1037-wire-mdb-bench-json` | `runBenchCmd --json` across all 4 strategies (`commands_bench.go`), `test_perf_mongo.sh`, `commands_lifecycle.go`, `main_test.go` (`< 15K`).

### ACT-340 -- PR-5b-1: `BenchReport` & Parsers (`#1035`)
- **Meta**: `2026-12-07` | `#1035` | `feat/issue-1035-unified-bench-json` | `pkg/bench/bench_report.go` + tests; `cmd/mdb` `--json` queued for `PR-5b-2` (`< 15K`).

### ACT-339 -- PR-5a: Unified `mdb status <env>` (`#1033`)
- **Meta**: `2026-12-07` | `#1033` | `feat/issue-1033-unified-status-json` | `EnvironmentStatus` (`--json` + table) in `cmd/mdb/commands_inspect.go` + tests in `main_test.go` (`< 15K`).

### ACT-338 -- PR-4b-2b: Wire `pkg/webui/datasets.go` to `pkg/ops` (`#1031`)
- **Meta**: `2026-12-07` | `#1031` | `refactor/issue-1031-wire-webui-datasets-ops` | wired `pkg/webui/datasets.go` and `server.go` (`DefaultMySQLDatasets`, `DatasetsForFamily`, `LookupDataset`, `DatasetAvailable`, `PickPrimaryContainer`, `InjectDataset`), keeping 1-line shims for `catalog_admin.go`/`engine_exec.go` (deleted in `PR-6a`) to stay `< 15K`.

### ACT-337 -- PR-4b-2a (`#1029`)
- **Meta**: `2026-12-07` | `#1029` | `refactor/issue-1029-wire-webui-pkg-ops` | `ops_backup.go` -> `pkg/ops`, `ops_test.go`, `datasets.go` -> `PR-4b-2b`.

### ACT-336 -- PR-4b-1c: Wire `pkg/interactive` to `pkg/ops` (`#1027`)
- **Meta**: `2026-12-07` | `#1027` | `refactor/issue-1027-wire-interactive-ops` | wired `pkg/interactive/steps.go` (`IsMySQLFamily`, `verifierType`, `BuildSteps`) to `pkg/ops` (`EngineFamily`, `LookupDataset`), emitting `mdb inject sirene` for PostgreSQL environments alongside MySQL datasets, and updated `steps_test.go` + `wizard_test.go`; verified Go and Python suites (`< 15,000` bytes).

### ACT-335 -- PR-4b-1b: Wire `cmd/mdb` Backup & Restore to `pkg/ops` (`#1025`)
- **Meta**: `2026-12-07` | `#1025` | `refactor/issue-1025-wire-mdb-backup-restore-ops` | wired `runBackupCmd` & `runRestoreCmd` (`cmd/mdb/commands_admin.go`, `cmd/mdb/main.go`) to `pkg/ops` (`PickPrimaryContainer`, `BuildBackupCmd`, `BuildRestoreCmd`, `NeedMariaFallback`) with `.gz` compression/decompression and CockroachDB SQL schema warning, added tests in `cmd/mdb/main_test.go`; verified Go and Python suites (`< 15,000` bytes).

### ACT-334 -- PR-4b-1a: Wire `cmd/mdb` Inject to `pkg/ops` (`#1023`)
- **Meta**: `2026-12-07` | `#1023` | `refactor/issue-1023-wire-mdb-interactive-ops` | wired `runInjectCmd` (`cmd/mdb/commands_admin.go`) to `pkg/ops` (`PickPrimaryContainer`, `EngineFamily`, `LookupDataset`, `DatasetAvailable`, `InjectDataset`) supporting MySQL and PostgreSQL datasets, updated `test_python_audit_fixes.py` for `/var/tmp/` check across `pkg/ops/datasets.go`, queued `runBackupCmd`/`runRestoreCmd` and `pkg/interactive/steps.go` for `PR-4b-1b` (`< 15K`); verified Go, Python, and WSL suites.

### ACT-333 -- PR-4a-3: Add Shared `pkg/ops` Dataset Helpers (`datasets.go`, `datasets_test.go`) (`#1021`)
- **Meta**: `2026-12-07` | `#1021` | `feat/issue-1021-pkg-ops-datasets` | added `pkg/ops/datasets.go` and `pkg/ops/datasets_test.go` (`DatasetSpec`, `DefaultMySQLDatasets`, `DatasetsForFamily`, `LookupDataset`, `DatasetAvailable`, `InjectDataset` covering MySQL/MariaDB fallback, `PipeStdin`, `pg_employees`, `sirene`, and path/schema validation); verified Go and Python suites (`< 15,000` bytes).

### ACT-332 -- PR-4a-2: Add Shared `pkg/ops` Backup & Restore Builders (`backup.go`, `backup_test.go`) (`#1019`)
- **Meta**: `2026-12-07` | `#1019` | `feat/issue-1019-pkg-ops-backup` | added `pkg/ops/backup.go` and `pkg/ops/backup_test.go` (`StreamRunner`, `NeedMariaFallback`, `BuildBackupCmd`, `BuildRestoreCmd` for `mysql`/`mariadb`/`percona`, `postgres`, `yugabytedb`, `mongodb` with conditional TLS, and `cockroachdb` SQL schema export + restore format guard); verified Go and Python suites (`< 15,000` bytes).

### ACT-331 -- PR-4a-1: Add Shared `pkg/ops` Primary Discovery (`ops.go`, `ops_test.go`) (`#1017`)
- **Meta**: `2026-12-07` | `#1017` | `feat/issue-1017-pkg-ops-shared` | added `pkg/ops/ops.go` and `pkg/ops/ops_test.go` (`CommandRunner`, `EngineFamily`, `PickPrimaryContainer` for `mongo`/`mongo8`/`pgpool`/`repli`/`innodb`/`patroni`/`pg18-streaming`), queued `backup.go` and `datasets.go` for `PR-4a-2`/`PR-4a-3` (`< 15,000` bytes); verified Go and Python suites.

### ACT-330 -- PR-3b-2g: Delete Dead `ClusterProfile` & `DefaultProfiles` Registry from `pkg/webui/server.go` (`#1015`)
- **Meta**: `2026-12-07` | `#1015` | `refactor/issue-1015-delete-server-dead-profiles` | deleted `DefaultProfiles()`, `ClusterProfile`, `webui.NodeSpec`, `profileForCatalogEnv()`, `Config.Profile`, `Server.profile`, `routes()`, and `targetInfos()` from `pkg/webui/server.go`, driving `NewServer` directly from `catalog.DefaultCatalog()` and `Config.CustomEnv`; verified Go, Python, and WSL suites (`< 15,000` bytes).

### ACT-329 -- PR-3b-2f: Migrate Callers & Tests to `Config.CustomEnv` & `catalog.Environment` (`#1013`)
- **Meta**: `2026-12-07` | `#1013` | `refactor/issue-1013-delete-server-default-profiles` | added `Config.CustomEnv`/`envStatsPort`, switched `execMySQLRoutes`/`findPrimaryNodeFor` to `s.env`, migrated `admin_gr`/`datasets`/`status`/`query` and tests (`admin_test`, `core_test`, `status_test`, `query_test`) off `ClusterProfile`/`Config.Profile`; verified Go/Python/WSL suites (`< 15K`).

### ACT-328 -- PR-3b-2e: Retire `forProfile` & Migrate `query`, `ops_access_proxy`, `admin_test` (`#1011`)
- **Meta**: `2026-12-07` | `#1011` | `refactor/issue-1011-retire-query-admingr-profile` | migrated `pkg/webui/{query,ops_access_proxy,admin_test}.go` to `s.env`/`s.forEnv`, deleted `forProfile` and the 3rd `ClusterProfile` return value from `resolveAdminEnv` across `admin_gr.go`/`admin_server.go`, added `/api/admin/schemas?env=custom_gr` assertion, and verified Go and Python suites (`< 15,000` bytes).

### ACT-327 -- PR-3b-2d: Migrate `admin_server.go` to `s.forEnv` & `catalog.Environment` (`#1009`)
- **Meta**: `2026-12-07` | `#1009` | `refactor/issue-1009-webui-adminserver-catalog` | migrated `pkg/webui/admin_server.go` from `ClusterProfile` / `forProfile` to `catalog.Environment` / `s.forEnv` (preserving custom `Config.Profile` via `resolveAdminEnv` + `s.env`), and verified Go and Python suites (`< 15,000` bytes).

### ACT-326 -- PR-3b-2c: Migrate `admin_gr.go` & Delete `Server.nodes` (`#1007`)
- **Meta**: `2026-12-07` | `#1007` | `refactor/issue-1007-webui-admingr-catalog` | migrated `pkg/webui/admin_gr.go` to `s.env`/`catalog.NodeSpec`, deleted dead `Server.nodes`/`lookupNode`, added custom `Config.Profile` GR test in `admin_test.go`, and verified Go and Python suites (`< 15,000` bytes).

### ACT-325 -- PR-3b-2b: Migrate `status.go` & `datasets.go` to `pkg/catalog` (`#1005`)
- **Meta**: `2026-12-07` | `#1005` | `refactor/issue-1005-webui-status-datasets-catalog` | migrated `pkg/webui/status.go` and `pkg/webui/datasets.go` from `s.profile`/`DefaultProfiles()`/`ClusterProfile` to `s.env` and `pkg/catalog` while preserving custom `Config.Profile` overlay, and verified Go and Python suites (`< 15,000` bytes).

### ACT-324 -- PR-3b-2a: Catalog Env Helpers & Core Caller Migration (`#1003`)
- **Meta**: `2026-12-07` | `#1003` | `refactor/issue-1003-delete-default-profiles` | added `env`, `statsPort`, `envRoutes`, `envTargetInfos`, and `envNodeHostPort` in `pkg/webui/server.go` (preserving `Config.Profile` custom overlay and `ROPort == 0` guard); migrated `cmd/mdb/commands_ui.go`, `pkg/webui/{embed,haproxy,core_test,status_test}.go` directly to `pkg/catalog`; verified Go and Python suites (`< 15,000` bytes).

### ACT-323 -- PR-3b-1c: Remove `opsSpecForEnv` Adapter in `ops_access_proxy.go` (`#1001`)
- **Meta**: `2026-12-07` | `#1001` | `refactor/issue-1001-remove-opsspec-adapter` | deleted `opsTopoSpec`, `opsProxyDef`, `opsPodDef`, and `opsSpecForEnv` in `pkg/webui/ops_access_proxy.go`, driving `opsBuildEnvAccess` directly from `env.Nodes`, `env.Proxies`, `env.TLSDir`, and `env.RequiredCerts`, and verified Go, Python, and diff size (`< 15,000` bytes).

### ACT-322 -- PR-3b-1b: Direct `pkg/catalog` Consumption in `status`, `server`, `query`, `ops_backup` (`#999`)
- **Meta**: `2026-12-07` | `#999` | `refactor/issue-999-direct-catalog-ops-webui` | deleted `opsSpecMatchesContainer` in `pkg/webui/ops_access_proxy.go` in favor of `envMatchesNodeOrProxy(env, ...)`, switched `status.go`, `server.go`, `query.go`, `ops_backup.go`, and `ops_test.go` directly to `pkg/catalog` (`env.Nodes`, `env.Proxies`, `catalog.PrimaryProxy`), and verified Go, Python, and WSL suites (`< 15,000` bytes).

### ACT-321 -- PR-3b-1a: Delete `opsClusterSpecs`, `opsHA`, `opsPods` via `pkg/catalog` (`#997`)
- **Meta**: `2026-12-07` | `#997` | `refactor/issue-997-delete-ops-cluster-specs` | deleted `opsClusterSpecs`, `opsHA`, and `opsPods` in `pkg/webui/ops_access_proxy.go`, backing `opsSpecMatchesContainer`, `opsSpecForEnv`, `opsAllProxyContainers`, and `opsResolveHAProxyMeta` directly from `pkg/catalog`, and verified Go, Python, and WSL suites (`< 15,000` bytes).

### ACT-320 -- PR-3a: Catalog-Driven Topology Registry & Doctor TLS Dirs (`#995`)
- **Meta**: `2026-12-07` | `#995` | `refactor/issue-995-catalog-driven-topology-registry` | deleted `pkg/topology/pg_multimaster.go`, generated `topology.DefaultRegistry()` from `pkg/catalog` (`BaseTopology.composeBuild` + specialized HA constructors), replaced hardcoded TLS dir list in `cmd/mdb/commands_ops.go` with `catalog.TLSDirs()`, and verified Go, Python, and WSL suites (`< 15,000` bytes).

### ACT-319 -- PR-2b: `pkg/catalog` 13 PG Stack Nodes & 5 HAProxy Proxies (`#993`)
- **Meta**: `2026-12-07` | `#993` | `feat/issue-993-catalog-pg-stacks-metadata` | populated `Nodes` for all 13 `PG_STACKS` and `Proxies` for the 5 HAProxy-fronted PG stacks (`pg-birep`, `pg18-birep`, `pgedge`, `cockroach`, `yugabyte`) in `pkg/catalog/catalog.go`, expanded `catalog_test.go` and `test_catalog_makefile_docs_parity.py`, and verified Go, Python, and WSL suites (`< 15,000` bytes).

### ACT-318 -- PR-2a: `pkg/catalog` Metadata & JSON Parity (`#991`)
- **Meta**: `2026-12-07` | `#991` | `feat/issue-991-catalog-metadata-json-parity` | added `NodeSpec`, `ProxySpec`, `TLSDirs()`, `PrimaryProxy()`, standalone/core-8/`bucardo` metadata, and `catalog --json` parity test; Go/Python/WSL pass.

### ACT-317 -- PR-1b-3: Dynamic CRDB/Yugabyte Verifier Hosts, Catalog-Driven `mdb report` & CLI Help (`#989`)
- **Meta**: `2026-12-07` | `#989` | `fix/issue-989-postgres-hosts-report-help` | replaced hardcoded `crdb_node1`/`yb-node1` hosts in `pkg/dbclient/postgres.go` with dynamic `p.cfg.Container` resolution; drove `mdb report` default targets from `activeCatalog()` (`defaultReportTargets`); updated `printUsage` flags in `cmd/mdb/commands_lifecycle.go`; added tests in `postgres_mongo_test.go` and `main_test.go`; verified Go, Python, and WSL suites (`< 15,000` diff chars).

### ACT-316 -- PR-1b-2: Atomic `repli` Primary Container & Verifier Fix (`#987`)
- **Meta**: `2026-12-07` | `#987` | `fix/issue-987-repli-verifier-targeting` | set `repli` `Container: "mariadb_01"` in `pkg/catalog/catalog.go`, removed `commands_admin.go` `mariadb_02` workaround, set `repli` `ExpectedNodes: 3` and primary+replica probing (`mariadb_02`/`mariadb_03`) in `pkg/dbclient/mysql.go`, updated `catalog_test.go`, `main_test.go`, `dbclient_test.go`, and `RCA-172`; verified Go, Python, and WSL suites (`< 15,000` diff chars).

### ACT-315 -- PR-1b-1: Web UI Kill Alignment, Citus DefaultDB & Config TestDBDir (`#985`)
- **Meta**: `2026-12-07` | `#985` | `fix/issue-985-kill-and-targeting-bugs` | added `SupportsKill` (`supports_kill`) to `StatusResponse` (`pkg/webui/status.go`) and aligned `admin.js`; set `citus` `DefaultDB: "labdb"` in `pkg/catalog/catalog.go`; changed `DefaultConfig().TestDBDir` to `"test_db"`; verified Go, Python, and WSL test suites (`< 15,000` diff chars).

### ACT-314 -- PR-1a: Wrapper Staleness, CI Go 1.24 Setup & Baseline Test Fixes (`#983`)
- **Meta**: `2026-12-07` | `#983` | `fix/issue-983-wrapper-ci-baseline` | extended `mdb`, `mdb.cmd`, and `scripts/aggregate_reports.sh` staleness checks to `pkg/webui/assets/*`, `pkg/report/templates/*`, `VERSION`, and `go.sum`; added `actions/setup-go@v5` (`1.24`) to `.github/workflows/ci.yml`; isolated `TestResolveVersion` in `t.TempDir()`; captured `proc.returncode` before `tearDownClass()` in `tests/test_webui_e2e.py`; synced `v2.7.0` + `RCA-171`.

### ACT-313 -- PR-51: Align `README.md` `./mdb inject`/`backup` Examples & `pkg/*` Tree with Go CLI (`#981`)
- **Meta**: `2026-12-07` | `#981` | `fix/issue-981-readme-cli-parity` | updated `README.md` (`./mdb inject` CLI vs `./mdb ui` datasets, `./mdb backup galera` `/backups` volume, all 11 `pkg/*` subpackages); STE (`0 errors, 0 warnings`), strict MkDocs & unittest pass.

### ACT-312 -- Lot 5A PR-50c: README_fr.md FR Links, Ecosystem, Governance & `test_portal_and_readmes` (`#977`)
- **Meta**: `2026-12-07` | `#977` | `docs/issue-977-lot5a-readme-fr-p3` | switched `README_fr.md` + `test_portal_and_readmes` to FR Diataxis links, added `12` Go pkgs + Verified Ecosystem, relocated `Politique Anglais`, fixed STF warnings (`0 errors, 0 warnings`); strict MkDocs & unittest pass.

### ACT-311 -- Lot 5A PR-50b: README_fr.md 8-Family 32-Topology Matrix (`#977`)
- **Meta**: `2026-12-07` | `#977` | `docs/issue-977-lot5a-readme-fr-p2` (`PR-50c` next for FR links, Ecosystem & STF cleanup) | replaced cluster prose with 8-family 32-topology matrix inside `README_fr.md`; STF (`0 errors`) & strict MkDocs pass.

### ACT-310 -- Lot 5A PR-50a: Overhaul README_fr.md Top Hero, Quick Start, WebUI Showcase & CLI (`#977`)
- **Meta**: `2026-12-07` | `#977` | `docs/issue-977-lot5a-readme-fr-p1` (`PR-50b`/`c` next) | updated `README_fr.md` top half (`<picture>` adaptive banner, `32 = 11+21` status, 60s quick start, 5-screenshot WebUI showcase with `webui-overview-fr.png`, updated `./mdb` CLI table, `pkg/webui` tree); STF100 & strict MkDocs pass.

### ACT-309 -- Lot 5A PR-49c: README.md Verified Ecosystem, 12 Go Pkgs, Relocated Policy & STE Cleanup (`#973`)
- **Meta**: `2026-12-07` | `#973` | `docs/issue-973-lot5a-readme-p3` | updated `README.md` bottom half (Verified Ecosystem / Adopted By, `12` Go packages in `test-go`, relocated `English-Only Policy`, STE `0 errors, 0 warnings`); strict MkDocs & unittest pass.

### ACT-308 -- Lot 5A PR-49b: README.md 8-Family 32-Topology Matrix (`#973`)
- **Meta**: `2026-12-07` | `#973` | `docs/issue-973-lot5a-readme-p2` (`PR-49c` next for Verified Ecosystem & STE cleanup) | replaced `Technical Environment` with the 8-family 32-topology matrix inside `18 KB` Docker Hub trim; STE (`0 errors`) & strict MkDocs pass.

### ACT-307 -- Lot 5A PR-49a: Overhaul README.md Top Hero, Quick Start, WebUI Showcase & CLI (`#973`)
- **Meta**: `2026-12-07` | `#973` | `docs/issue-973-lot5a-readme-p1` (`PR-49b` next for bottom half) | updated `README.md` top half (`<picture>` adaptive banner, `32 = 11+21` status, 60s quick start, 5-screenshot WebUI showcase, updated `./mdb` CLI table, `L80` typo fix, `pkg/webui` tree entry); STE & strict MkDocs pass.

### ACT-306 -- Lot 5A PR-48b: Overhaul FR Portal Page with Brand Assets & WebUI Showcase (`#970`)
- **Meta**: `2026-12-07` | `#970` | `docs/issue-970-lot5a-fr-portal` | upgraded `docs/index_fr.md` to full parity (`<picture>` adaptive banner, 4 `.mdb-metric` cards, `./mdb` quick start, `.mdb-gallery` WebUI screenshots, 4 FR Diataxis cards, governance links); strict MkDocs & unittest pass.

### ACT-305 -- Lot 5A PR-48a: Overhaul EN Portal Page with Brand Assets & WebUI Showcase (`#970`)
- **Meta**: `2026-12-07` | `#970` | `docs/issue-970-lot5a-portals` (`PR-48b` next for `docs/index_fr.md`) | upgraded `docs/index.md` (`<picture>` adaptive banner, 4 `.mdb-metric` cards, `./mdb` quick start, `.mdb-gallery` WebUI screenshots, updated Diataxis cards, fixed `26 legacy` text); strict MkDocs & unittest pass.

### ACT-304 -- Lot 5B PR-47c: Sync FR WebUI Cluster Administration Guide & Screenshots (`#966`)
- **Meta**: `2026-12-07` | `#966` | `docs/issue-966-lot5b-fr-webui-howto` | synced `administrer-clusters-avec-webui.md` (`#env-select`, adaptive 5-tab `Admin`, 2-tab `Solutions` workspace, all 8 Lot 5C screenshots); STF100 & strict MkDocs pass.

### ACT-303 -- Lot 5B PR-47b: Add FR Distributed PG & NoSQL Deployment Guide (`#966`)
- **Meta**: `2026-12-07` | `#966` | `docs/issue-966-lot5b-fr-howtos` (`PR-47c` next for FR WebUI guide) | added `deployer-pg-distribue-et-nosql.md`, updated `02-guides-pratiques/index.md` & `mkdocs.fr.yml`; STF100 & strict MkDocs pass.

### ACT-302 -- Lot 5B PR-47a: EN Distributed PG/NoSQL Deploy Guide & WebUI Guide Sync (`#966`)
- **Meta**: `2026-12-07` | `#966` | `docs/issue-966-lot5b-en-howtos` | added `deploy-pg-distributed-and-nosql.md`, synced `administer-clusters-with-webui.md` (+ 8 live screenshots), updated `02-how-to-guides/index.md` & `mkdocs.yml`; STE & strict MkDocs pass.

### ACT-301 -- Lot 5B PR-46b: FR Eight Families Explanation & WebUI Architecture Sync (`#963`)
- **Meta**: `2026-12-07` | `#963` | `docs/issue-963-lot5b-fr-explanations` | added `huit-familles-infrastructure.md`, synced `architecture-webui-et-healthchecks-gr.md` (+ screenshots), updated `04-explications/index.md`, `mkdocs.fr.yml`, `MIXED_STE_DOCS`; strict MkDocs & STF pass.

### ACT-300 -- Lot 5B PR-46a: EN Eight Families Explanation & WebUI ADR-003 Sync (`#963`)
- **Meta**: `2026-12-07` | `#963` | `docs/issue-963-lot5b-en-explanations` | added `eight-infrastructure-families.md`, synced `adr-003-go-webui-and-gr-healthchecks.md` (+ screenshots), updated `04-explanation/index.md`, `mkdocs.yml`, `MIXED_STE_DOCS`; strict MkDocs & STE pass.

### ACT-299 -- Lot 5B PR-45c: Add FR Release Pipeline Reference (`#959`)
- **Meta**: `2026-12-07` | `#959` | `docs/issue-959-lot5b-fr-release-ref` | added `docs/03-reference-fr/reference-pipeline-release.md`, updated `03-reference-fr/index.md`, `mkdocs.fr.yml` & `MIXED_STE_DOCS`; strict MkDocs & STF checks pass.

### ACT-298 -- Lot 5B PR-45b: Add FR WebUI API & Admin Reference (`#959`)
- **Meta**: `2026-12-07` | `#959` | `docs/issue-959-lot5b-fr-webui-ref` (`PR-45c` next) | added `docs/03-reference-fr/reference-api-webui-et-admin.md`, updated `03-reference-fr/index.md`, `mkdocs.fr.yml` & `MIXED_STE_DOCS`; strict MkDocs & STF checks pass.

### ACT-297 -- Lot 5B PR-45a: Sync EN WebUI API & Admin Reference (`#959`)
- **Meta**: `2026-12-07` | `#959` | `docs/issue-959-lot5b-webui-ref-en-fr` (`PR-45b`/`c` next for FR) | synced `webui-api-and-admin-reference.md` & `03-reference/index.md` for Lot 4 `?env=<id>`, `#env-select`, 2-tab Solutions workspace, and `/api/ops/proxies/{ctr}/raw`; strict MkDocs & STE checks pass.

### ACT-296 -- Lot 5B PR-44b: FR Env/TLS & Errors/Alerts Reference Matrices (`#956`)
- **Meta**: `2026-12-07` | `#956` | `docs/issue-956-lot5b-fr-ref-matrices` (`PR-44b`) | added `matrice-environnement-et-tls.md` & `matrice-erreurs-et-alertes.md`, wired `mkdocs.fr.yml` & `MIXED_STE_DOCS`; strict MkDocs & STF checks pass (`< 14.8K`).

### ACT-295 -- Lot 5B PR-44a: FR Topologies & Ports Matrix (`#956`)
- **Meta**: `2026-12-07` | `#956` | `docs/issue-956-lot5b-fr-ref-matrices` (`PR-44b` next) | added `docs/03-reference-fr/matrice-topologies-et-ports.md` (32+5), wired `mkdocs.fr.yml` & `MIXED_STE_DOCS`; strict MkDocs & STF checks pass (`< 14.8K`).

### ACT-294 -- Lot 5C PR-43: Capture 8 Live 1440x900 Unified Web UI Screenshots (`#954`)
- **Meta**: `2026-12-07` | `#954` | `docs/issue-954-lot5c-webui-screenshots` | captured & optimized 8 live 1440x900 PNGs (`overview`, `workbench`, `datasets`, `gr-admin`, `solutions`, `ops` with masked `$DB_ROOT_PASSWORD`, `multi-engine` live `postgres18`, `overview-fr`) via Chrome CDP with 0 JS errors; strict MkDocs & tests pass.

### ACT-293 -- Lot 5D PR-42b: Obsidian Theme `extra.css`, `mkdocs*.yml` & `srcset` Tests (`#951`)
- **Meta**: `2026-12-07` | `#951` | `docs/issue-951-lot5d-mkdocs-theme` | updated `docs/stylesheets/extra.css` (Obsidian/Cyan-Emerald tokens, concentric radii, `.mdb-gallery`, `.mdb-shot-card`, `.mdb-family-badge`), `mkdocs.yml`/`mkdocs.fr.yml` palette & `og_image`, and `tests/test_mkdocs_publishing.py` (`srcset` + asset tests); strict builds & tests pass.

### ACT-292 -- Lot 5D PR-42a: Unified Brand Assets & `srcset` Hook Overlay (`#951`)
- **Meta**: `2026-12-07` | `#951` | `docs/issue-951-lot5d-visual-identity` (`PR-42b` next) | created Obsidian/Cyan-Emerald `logo.svg`, `header-banner.svg`, `header-banner-light.svg`, `social-preview.png`, crisp `logo.png` (`71 KB`), `srcset` hook & versioned overlay; checks pass (`< 14.8K`).

### ACT-291 -- Lot 4 PR-41: `socat` Proxy Raw Fix, Unified Multi-Env E2E & Live `postgres18` Check (`#949`)
- **Meta**: `2026-12-07` | `#949` | `test/issue-949-lot4-unified-webui-e2e` | fixed `socat` premature TCP FIN (`Connection: close` + `,shut-none` in `pkg/webui/haproxy.go`), rebuilt `bin/mdb.exe`, expanded `pkg/webui/webui_e2e_test.go` + `tests/test_webui_e2e.py` (including live `innodb` & optional `postgres18`); checks pass (`< 14.8K`).

### ACT-290 -- Lot 4 PR-40d: Remove Unused `catalog.css` Rules (`#944`)
- **Meta**: `2026-12-07` | `#944` | `refactor/issue-944-lot4-catalog-css-cleanup` | removed unused `.cat-q*`/`.cat-ntab*`/`.cat-sql`/`.cat-kbd`/`.cat-dbinp`/`.cat-repl`/`.cat-split`/`.cat-h3` selectors from `pkg/webui/assets/catalog.css`; checks pass (`< 14.8K`).

### ACT-289 -- Lot 4 PR-40c: Remove Dead Catalog Admin/Datasets JS & i18n (`#944`)
- **Meta**: `2026-12-07` | `#944` | `refactor/issue-944-lot4-catalog-cleanup` (`PR-40d` next for `catalog.css`) | removed dead `catalog.js` Admin/Datasets code + unused i18n keys; checks pass (`< 14.8K`).

### ACT-288 -- Lot 4 PR-40b: Wire Quick Actions & Remove Console Code (`#944`)
- **Meta**: `2026-12-07` | `#944` | `refactor/issue-944-lot4-catalog-slim` (`PR-40c` next for Admin/Datasets/CSS cleanup); checks pass (`< 14.8K`).

### ACT-287 -- Lot 4 PR-40a: 2-Tab Solutions Markup & `ops.js` Routing (`#944`)
- **Meta**: `2026-12-07` | `#944` | `refactor/issue-944-lot4-solutions-2tab-ops` (`PR-40b` next) | null-safe `clear`/`setErr`/`switchWsTab`, node `Query` -> `mdb:open-sql`; checks pass (`< 14.5K`).

### ACT-286 -- Lot 4 PR-39b: Admin Tab `?env=`, `POST` `env`/`target` & Row Guards (`#941`)
- **Meta**: `2026-12-07` | `#941` | `feat/issue-941-lot4-admin-ui-tabs` | `Processlist`/`Schemas`/`Users`/`Variables`/`GR` multi-env wiring & row capability guards; checks pass (`< 14.8K`).

### ACT-285 -- Lot 4 PR-39a: Adaptive Admin Sync & Capabilities (`#941`)
- **Meta**: `2026-12-07` | `#941` | `feat/issue-941-lot4-admin-ui-multienv` (`PR-39b` next) | checks pass (`< 14.8K`).

### ACT-284 -- Lot 4 PR-38c: Universal SQL Workbench & `Test DBs` (`#937`)
- **Meta**: `2026-12-07` | `#937` | `feat/issue-937-lot4-appjs-workbench-ds` | multi-engine presets (`dataset.sql`, `pRd`/`pInf` default), `dsSeq` guards, `mdb:open-sql`, `Test DBs`, `RCA-169`; checks pass (`< 14.8K`).

### ACT-283 -- Lot 4 PR-38b: `#env-select` & Overview (`#937`)
- **Meta**: `2026-12-07` | `#937` | `feat/issue-937-lot4-appjs-multienv` (`PR-38c` next) | checks pass (`< 14.8K`).

### ACT-282 -- Lot 4 PR-38a: Shell HTML/CSS & Lot 5D Brand Tokens (`#937`)
- **Meta**: `2026-12-07` | `#937` | `feat/issue-937-lot4-unified-shell-ui` (`PR-38b` next for `app.js`); checks pass (`< 14.8K`).

### ACT-281 -- Lot 4 PR-37e: Schemas & Users (`#935`)
- **Meta**: `2026-12-07` | `#935` | `feat/issue-935-lot4-multienv-admin-schemas-users` | checks pass (`< 14.8K`).

### ACT-280 -- Lot 4 PR-37d: Multi-Env Admin (`#933`)
- **Meta**: `2026-12-07` | `#933` | `feat/issue-933-lot4-multienv-admin-server` (`PR-37e`: schemas/users).

### ACT-279 -- Lot 4 PR-37c: Multi-Env `/api/admin/gr/*?env=<id>` (`#931`)
- **Date / Issue / Branch**: `2026-12-07T01:55Z` | `#931` | `feat/issue-931-lot4-multienv-admin-gr`
- **Request / Result**: Multi-env `GET /api/admin/gr/details` and `POST /api/admin/gr/action` (`PR-37d` follows for `admin_server.go`); `go vet`, `go test -race`, `go test`, `unittest` pass (`< 14.8K`).

### ACT-278 -- Lot 4 PR-37b: Multi-Env `/api/datasets` (`#929`)
- **Meta**: `2026-12-07` | `#929` | `feat/issue-929-lot4-multienv-datasets` (`PR-37c` next); checks pass.

### ACT-277 -- Lot 4 PR-37a: Unify Dataset Specs & Availability in `datasets.go` (`#927`)
- **Date / Issue / Branch**: `2026-12-07T01:10Z` | `#927` | `feat/issue-927-lot4-unified-datasets`
- **Request**: Unify `solDatasets` + `solDatasetAvailable` into `datasets.go`, keeping `/api/solution/{env}/datasets*` working (`?env=<id>` on `/api/datasets` follows in `PR-37b`).
- **Changes / Result**: Unified `DatasetSpec`, `catalogDatasets`, `findCatalogDataset`, `datasetAvailable`, and `pickDatasetTarget` in `datasets.go`, updated `engine_exec.go` and `catalog_admin.go`; `go vet`, `go test -race`, `go test`, `unittest` pass (`< 14.8K`).

### ACT-276 -- Lot 4 PR-36b: Multi-Env `NewServer`/`DetectEnv` & `/api/query` (`#925`)
- **Date / Issue / Branch**: `2026-12-07T01:01Z` | `#925` | `feat/issue-925-lot4-multienv-query`
- **Request**: Support active catalog envs in `NewServer`/`DetectEnv` and unify `/api/query`.
- **Changes / Result**: Added `profileForCatalogEnv`, `execMySQLRoutes`, multi-env `DetectEnv`, unified `/api/query`, tests; `go vet`, `go test -race`, `go test`, `unittest` pass (`< 14.8K`).

### ACT-275 -- Lot 4 PR-36a: Multi-Env `/api/status?env=<id>` (`#923`)
- **Date / Issue / Branch**: `2026-12-07T00:40Z` | `#923` | `feat/issue-923-lot4-multienv-status-query`
- **Request**: Support active catalog environments in `/api/status?env=<id>` (multi-env `NewServer`/`DetectEnv` + unified `/api/query` follow in `PR-36b`).
- **Changes / Result**: Updated `status.go` (cross-env InnoDB, non-zero ports, `infra` filter, `502` ps err, non-HAProxy proxy) and `status_test.go`; `go vet`, `go test -race`, `go test` pass (`< 14.8K`).

### ACT-274 -- Lot 4 PR-35b: Migrate `ops_access_proxy.go` onto `haproxy.go` (`#921`)
- **Date / Issue / Branch**: `2026-12-07T00:26Z` | `#921` | `refactor/issue-921-lot4-ops-haproxy`
- **Request**: Migrate `pkg/webui/ops_access_proxy.go` onto `fetchHAProxy`, `parseHAProxyCSV`, and `sanitizeHAProxyHTML` and remove duplicate helpers.
- **Changes / Result**: Replaced duplicate HAProxy fetch/CSV/sanitize logic in `ops_access_proxy.go` with `haproxy.go`, added `httpGet` option + entity-encoded `javascript:`/XSS test in `ops_test.go`, hardened `sanitizeHAProxyHTML` via `html.UnescapeString`; `go vet`, `go test -race`, `go test`, `unittest` pass (`< 14.8K`).

### ACT-273 -- Lot 4 PR-35a: Unified `haproxy.go` & Status Migration (`#919`)
- **Date / Issue / Branch**: `2026-12-07T00:10Z` | `#919` | `refactor/issue-919-lot4-unified-haproxy`
- **Request**: Introduce `pkg/webui/haproxy.go` and migrate `status.go` (`ops_access_proxy.go` in `PR-35b`).
- **Changes / Result**: Added `haproxy.go` (`fetchHAProxy`, `parseHAProxyCSV`, `sanitizeHAProxyHTML`), migrated `status.go`, added tests; `go test -race`, `go test`, `go vet`, `unittest` pass (`< 14.9K`).

### ACT-272 -- Lot 4 PR-34b: Migrate Catalog & Ops Job Stores to `jobStore` (`#917`)
- **Date / Issue / Branch**: `2026-12-06T23:55Z` | `#917` | `refactor/issue-917-lot4-jobstore-migrate`
- **Request**: Migrate `pkg/webui/catalog_admin.go` and `pkg/webui/ops_backup.go` onto `s.jobStore()`, remove legacy `catStore`/`opsStore` fields from `Server`, and enforce atomic restore conflict checks.
- **Changes / Result**: Migrated `catalog_admin.go` and `ops_backup.go` to `s.jobStore()`, added `errOpsRestoreBusy` atomic conflict check + `TestOpsJobStoreAtomicRestoreConflict`, cleaned `server.go`; `go test -race`, `go test`, and `unittest` pass (`< 14.8K`).

### ACT-271 -- Lot 4 PR-34a: Introduce Unified WebUI `jobStore` & Wire Dataset Jobs (`#915`)
- **Date / Issue / Branch**: `2026-12-06T23:38Z` | `#915` | `refactor/issue-915-lot4-unified-jobstore`
- **Request**: Introduce `pkg/webui/jobs.go` (`jobStore`), unit tests, and migrate `datasets.go`/`server.go` (`catalog_admin.go`/`ops_backup.go` follow in `PR-34b`).
- **Changes / Result**: Added `pkg/webui/jobs.go` and `pkg/webui/jobs_test.go`, wired `server.go` & `datasets.go`; `go test` and `unittest` pass (`< 14.8K`).

### ACT-270 -- Lot 3 PR-33: Unify PG/YT Benchmark Routing (`#913`)
- **Date / Issue / Branch**: `2026-12-06T22:31Z` | `#913` | `refactor/issue-913-lot3-bench-routing`
- **Request**: Route `mdb bench` and `Makefile` `bench-pg*`/`bench-yt-cluster` to `scripts/bench_pg_optimized_runner.sh --topologies ...`, keeping `postgres15`/`postgres16`/`postgres18`/`pg17-baseline`/`pgpool`/`patroni` on `pgbench` and `yt-cluster` on `yt-cluster,yt-cluster-async`.
- **Changes / Result**: Consolidated `pgOptimizedBenchMap` in `cmd/mdb/commands_bench.go`, updated `Makefile`, `TestBenchRouting` (`cmd/mdb/main_test.go`), `test_bench_makefile_and_mdb_topologies_match_optimized_spec` (`tests/test_repo_static.py`); `go test`, `test_config.sh`, `unittest` pass (`< 14.8K`).

### ACT-269 -- Lot 3 PR-32b: Shell/Makefile Report Delegation & `-h` Polish (`#911`)
- **Date / Issue / Branch**: `2026-12-06T22:16Z` | `#911` | `chore/issue-911-lot3-report-wrapper`
- **Request**: Delegate `scripts/aggregate_reports.sh` and `Makefile` `test-all-report` to `./mdb report --aggregate`, resolve relative paths from caller cwd, skip `bin/mdb.exe` under WSL, and exit 0 on `-h/--help`.
- **Changes / Result**: Updated `scripts/aggregate_reports.sh`, `Makefile`, `cmd/mdb/main.go`, `cmd/mdb/main_test.go`, `tests/test_repo_static.py`, `RCA-168`; `go test`, `bash -n`, `make -n`, `test_config.sh`, `unittest` pass (`< 14.8K`).

### ACT-268 -- Lot 3 PR-32a: Offline `--aggregate` (`#909`)
- **Date / Issue / Branch**: `2026-12-06T21:50Z` | `#909` | `feat/issue-909-lot3-report-delegation`
- **Request**: Offline `--aggregate`/`--reports-dir` in `./mdb report` (`PR-32b` next).
- **Changes / Result**: `aggregate.go`, `main.go`, `report_test.go`, `main_test.go`; `go test`, `test_config.sh`, `unittest` pass (`< 14.9K`).

### ACT-267 -- Fix PR-H2: Add `haproxy_galera` & `haproxy_repli` SANs and Stale-Cert Regen (`#907`)
- **Timestamp / Issue / Branch**: `2026-12-06T21:25Z` | `#907` | `fix/issue-907-mariadb-haproxy-sans`
- **Request**: Add `haproxy_galera` and `haproxy_repli` SANs to MariaDB certs and auto-regenerate stale certs missing required SANs without `--force`.
- **Changes**: Updated `mariadbSpec.dns` and `VerifyTopologyCerts` SAN verification (`pkg/pki/cert.go`), `EnsureCerts` (`pkg/topology/topology.go`), `check_certificates` + `--san` (`scripts/gen_ssl.sh`), and regression tests (`pkg/pki/cert_test.go`, `pkg/topology/topology_test.go`, `cmd/mdb/main_test.go`); logged `RCA-167`.
- **Result**: `go test -count=1 ./...`, `wsl bash -n scripts/gen_ssl.sh`, `test_config.sh`, `test_security_ssl.sh`, and `unittest` pass (`< 15K` diff).

### ACT-266 -- Fix PR-H: `client_cmd.go` & `engine_exec.go` TLS (`#905`)
- **Timestamp / Issue / Branch**: `2026-12-06T21:05Z` | `#905` | `fix/issue-905-client-cmd-tls-hardening`
- **Request**: Fix `#847` & `#906` (`client_cmd.go`, `engine_exec.go`; SANs -> `PR-H2`).
- **Changes**: `mongosh` URI, `InsecureTLS`, `mysqlTLSFlags`, `commands_ops.go`, `engine_exec.go`, tests, `RCA-166`.
- **Result**: `go test`, `test_config.sh`, `unittest` pass (`<14.9K`).

### ACT-265 -- Fix PR-G2: Complete `Makefile` Quoting & Harden PG Streaming/Bucardo Setup (`#902`)
- **Timestamp / Issue / Branch**: `2026-12-06T20:32Z` | `#902` | `fix/issue-902-makefile-quoting-and-pg-setup`
- **Request**: Complete `Makefile` quoting (`inject-employee-%`, `inject-%`, `check-%`), extend `test_repo_static.py`, preserve `sync` mode in `setup_streaming.sh`, and add `ERR` restart trap in `setup_bucardo.sh`.
- **Changes**: Updated `Makefile` (`$(CG)` in `inject-employee-%`, `"$$DB_SERVICE"` in `inject-%`, `$${n:-1}` in `check-%`), expanded `tests/test_repo_static.py` (`COMPOSE_GALERA`/`COMPOSE_REPLI` + stubbed-`docker` behavioral checks), updated `setup_streaming.sh` (`MODE_EXPLICIT`) and `setup_bucardo.sh` (`EXIT`/`INT`/`TERM` trap), logged `RCA-165`.
- **Result**: `wsl make -n`, `bash -n`, `test_config.sh`, `go test -count=1 ./...`, and `unittest` pass (`< 15K` diff).

### ACT-264 -- Fix PR-G: `up-bucardo` & `Makefile` Quoting (`#900`)
- **Timestamp / Issue / Branch**: `2026-12-06T20:18Z` | `#900` | `fix/issue-900-makefile-bucardo-quoting`
- **Request**: Route `up-%` via `./mdb up $*`; quote `Makefile` vars (`#881`/`#885`/`#901`).
- **Changes**: Routed `up-%` to `./mdb up $*`; added `Q`/`CG`/`CR`/`CQ` (`inject-employee-%` -> `PR-G2`); `test_repo_static.py`, `RCA-164`.
- **Result**: `make -n`, `test_config.sh`, `go test`, `unittest` pass (`<14.9K`).

### ACT-263 -- Fix PR-F: Harden `scripts/setup_repli.sh` SQL Escaping, Error Handling & Lock (`#898`)
- **Timestamp / Issue / Branch**: `2026-12-04T21:16Z` | `#898` | `fix/issue-898-setup-repli-hardening`
- **Request**: Remediate Sourcery High findings (`#879`) in `scripts/setup_repli.sh` and expand `tests/test_repo_static.py`.
- **Changes**: Added `sql_escape()` + `NO_BACKSLASH_ESCAPES` clear + `awk` `ENVIRON` injection, removed `|| true` in `show_slave_status`, enforced strict `Master_Host` and `SET GLOBAL read_only = ON;` with error diagnostic, added per-user canonical/stale-safe `mkdir` lock + `EXIT`/`INT`/`TERM` traps, expanded `test_repo_static.py`, and logged `RCA-163` & `ACT-263`.
- **Result**: `bash -n scripts/setup_repli.sh`, `test_config.sh`, `go test -count=1 ./...`, and `unittest` (`133` OK, `6` skipped) pass (`< 15K` diff).

### ACT-262 -- Lot 3 PR-31b: Delegate `gen_ssl*.sh` Wrappers to `./mdb pki gen` & Harden CLI/Docker Timeout (`#896`)
- **Timestamp / Issue / Branch**: `2026-12-04T20:59Z` | `#896` | `feat/issue-896-lot3-gen-ssl-delegation`
- **Request**: Delegate `scripts/gen_ssl{,_innodb,_mongo,_pgpool}.sh` to `./mdb pki gen` with `gen_pki.sh` fallback, plus `--chown` ordering/empty-value/`verify` rejection and `30s` Docker timeout.
- **Changes**: Added `chownSet` & early `ParseOwner` checks in `cmd/mdb/main.go`, `exec.CommandContext` `30s` timeout and `topoTargetFiles` key/PEM presence verification in `pkg/pki/cert.go`, delegated the 4 `scripts/gen_ssl*.sh` wrappers to `./mdb pki gen` with `gen_pki.sh` fallback, added unit tests in `cmd/mdb/main_test.go` and `pkg/pki/cert_test.go`, and logged `ACT-262`.
- **Result**: `go test -count=1 ./...`, `bash -n scripts/gen_ssl*.sh`, `test_config.sh`, `test_security_ssl.sh`, and `unittest` pass (`< 15K` diff).

### ACT-261 -- Lot 3 PR-31a: `./mdb pki gen`, `--force`, `--chown` & `haproxy_mongo8` (`#894`)
- **Timestamp / Issue / Branch**: `2026-12-04T20:36Z` | `#894` | `feat/issue-894-lot3-pki-delegation`
- **Request**: Lot 3 PKI Go support (shell & CLI hardening in PR-31b).
- **Changes**: `runPKICmd`, no-symlink `ChownTopologyCerts`, `ParseUint`, `haproxy_mongo8` SAN, tests.
- **Result**: `go test` & `test_config.sh` pass (`< 14.9K`).

### ACT-260 -- Fix PR-E2: Restore FR PG Multi-Master V1 Suite E Errors & Operational Caveats (`#892`)
- **Timestamp / Issue / Branch**: `2026-12-04T20:29Z` | `#892` | `fix/issue-892-fr-pg-multimaster-caveats`
- **Request**: Complete French parity after PR `#891` by updating `docs/03-reference-fr/pg-multimaster-et-benchmarks.md` with V1 Suite E errors, Cockroach retries, and operational caveats.
- **Changes**: Updated `docs/03-reference-fr/pg-multimaster-et-benchmarks.md` matching EN reference and `ec7b74c:documentation/pg_multimaster_fr.md` (strict STF rules), referencing `RCA-162`, and logged `ACT-260`.
- **Result**: `wsl bash ./tests/test_config.sh`, `go test -count=1 ./...`, `unittest`, and EN/FR `mkdocs build --strict` pass (`< 15K` diff chars).

### ACT-259 -- Fix PR-E1: Strengthen `test_docs_hygiene.py` & Restore EN PG Multi-Master V1 Caveats (`#890`)
- **Timestamp / Issue / Branch**: `2026-12-04T20:24Z` | `#890` | `fix/issue-890-docs-hygiene-and-pg-caveats`
- **Request**: Strengthen `tests/test_docs_hygiene.py` (`documentation/` redirect checks & `.PHONY:` exclusion) and restore missing V1 Suite E error counts / operational caveats from `ec7b74c:documentation/pg_multimaster.md` (FR parity split to PR-E2 for `< 15K` diff).
- **Changes**: Updated `tests/test_docs_hygiene.py`, restored V1 Suite E errors, Cockroach retries, and operational caveats in `docs/03-reference/architecture-specs/pg-multimaster-and-benchmarks-reference.md`, and logged `RCA-162` & `ACT-259`.
- **Result**: `wsl bash ./tests/test_config.sh`, `go test -count=1 ./...`, `unittest`, and EN/FR `mkdocs build --strict` pass (`< 15K` diff chars).

### ACT-258 -- Fix PR-D2: `pgpool` / `haproxy_pgpool` Client Container Resolution (`#888`)
- **Timestamp / Issue / Branch**: `2026-12-04T20:13Z` | `#888` | `fix/issue-888-pgpool-client-routing`
- **Request**: Fix Sourcery `#849` `pgpool` / `haproxy_pgpool` resolution in `cmd/mdb/commands_ops.go` and verify `pkg/webui/ops_access_proxy.go` `ExecCtr` parity.
- **Changes**: Guarded `resolveEnvContainer` against matching `haproxy_pgpool` for `pgpool`, routed `haproxy_pgpool` via `pg_node1` (`IsPod: false`, port `5100`) with running-node & `haproxy*` proxy guards in `resolveExecContainer`/`buildClientCommand`, added unit tests in `cmd/mdb/main_test.go`, and logged `RCA-161` & `ACT-258`.
- **Result**: `go test -count=1 ./...`, `wsl bash ./tests/test_config.sh`, and `unittest` (`132` OK, `6` skipped) pass (`< 15K` diff chars).

### ACT-257 -- Fix PR-D1: `BuildClientCommand` Routing, TLS & DefaultDB (`#886`)
- **Timestamp / Issue / Branch**: `2026-12-04T20:05Z` | `#886` | `fix/issue-886-client-cmd-hardening`
- **Request**: Fix Sourcery `#847` findings in `pkg/catalog/client_cmd.go` (`cmd/mdb` split to PR-D2).
- **Changes**: Added non-pod `ExecArgs` host/port, YB `labdb` batch default, `DefaultDB` parity, `tlsCAFile`/`?ssl-ca=`, `-it` for `!Batch`, unit tests, and `RCA-160`.
- **Result**: `go test`, `test_config.sh`, and `unittest` (`132` OK, `6` skipped) pass (`< 15K` diff).

### ACT-256 -- Fix PR-C: `MARIA_TOPOS` `./mdb` Delegation, Quoting, Error Propagation & Final Compaction (`#884`)
- **Timestamp / Issue / Branch**: `2026-12-04T19:55Z` | `#884` | `fix/issue-884-makefile-hardening-compaction`
- **Request**: Fix all remaining Sourcery `Makefile` findings (`#875`, `#873`, `#867`, `#865`, `#863`, `#853`) and complete `Makefile` compaction (`< 15K` chars).
- **Changes**: Removed `MDB_CHECK` and `MARIA_TOPOS` fallbacks, quoted `"$(TARGET)"`, fixed `clean-%` paths, removed `|| true` in `check-%`/`mysqltuner-all`, propagated errors in `FLUSH SSL`/`docker compose cp`, honored `COMPOSE_GALERA`/`COMPOSE_REPLI`, compacted `Makefile`, and recorded `RCA-159` & `ACT-256`.
- **Result**: `wsl bash ./tests/test_config.sh`, `wsl make -n`, `go test -count=1 ./...`, and `unittest` (`132` OK, `6` skipped) pass (`< 15K` diff chars).

### ACT-255 -- Fix PR-B2: Standalone Readiness Wait, `test-all` Teardown, `TEST_DB_DIR` & `--` Arg Parsing (`#882`)
- **Timestamp / Issue / Branch**: `2026-12-04T19:50Z` | `#882` | `fix/issue-882-cli-readiness-testdb-dash-args`
- **Request**: Fix remaining Sourcery `#871`/`#863` findings: standalone readiness polling in `./mdb test`, guaranteed teardown in `Makefile` `test-all`, `TEST_DB_DIR` support in `./mdb inject`, and `--` end-of-flags handling in `splitFlagsAndArgs` (`< 15K` chars).
- **Changes**: Added `testReadyMaxAttempts` polling in `runTestCmd`, `testDBDir()` in `runInjectCmd`, `--` separator in `splitFlagsAndArgs`, `Makefile` `test-all`/`inject-data`/backup-restore guards, unit tests in `cmd/mdb/main_test.go`, and `RCA-158` / `ACT-255`.
- **Result**: `wsl bash ./tests/test_config.sh`, `wsl make -n`, `go test -count=1 ./...`, and `unittest` (`132` OK, `6` skipped) pass (`< 15K` diff chars).

### ACT-254 -- Fix PR-B1b: `bucardo --build`, PG Stack Setup & `test-all-topologies` Teardown Guards (`#880`)
- **Timestamp / Issue / Branch**: `2026-12-04T19:45Z` | `#880` | `fix/issue-880-bucardo-build-pg-stack-up`
- **Request**: Fix Sourcery findings `#851`/`#853`/`#855`/`#871`: pass `--build` on `bucardo` `Up`/`up-bucardo`, verify PG stack setup on `<stack>-up`, guard `test-all-topologies` teardowns, and verify `innodb97` test routing (`< 15K` chars).
- **Changes**: Added `ComposeUpBuild`, `BaseTopology.upWithOptions`, `BucardoTopology.Up`, `Makefile` `up-bucardo --build` + teardown `|| exit 1` checks, `TestPGStacks_UpRunsComposeAndSetupWithBucardoBuild`, and `INNODB_PRIMARY` check in `cmd/mdb/main_test.go`; recorded `RCA-157` & `ACT-254`.
- **Result**: `wsl bash ./tests/test_config.sh`, `wsl make -n`, `go test -count=1 ./...`, and `unittest` (`132` OK, `6` skipped) pass (`< 15K` diff chars).

### ACT-253 -- Fix PR-B1a: Make `setup_repli.sh` Idempotent & In-Container (`#878`)
- **Timestamp / Issue / Branch**: `2026-12-04T19:35Z` | `#878` | `fix/issue-878-repli-idempotent-bucardo-build`
- **Request**: Fix Sourcery Critical `#861` (`setup_repli.sh` idempotency + no host `mariadb` binaries; `bucardo --build` split cleanly to `PR-B1b` for `< 15K` diff).
- **Changes**: Refactored `scripts/setup_repli.sh` to use `docker compose exec -T` and skip re-sync when `Slave_IO_Running=Yes` & `Slave_SQL_Running=Yes` (unless `--force`), added `test_setup_repli_is_idempotent_and_uses_container_exec`, and recorded `RCA-156` & `ACT-253`.
- **Result**: `wsl bash ./tests/test_config.sh`, `go test -count=1 ./...` (`199` passed), and `unittest` (`132` OK, `6` skipped) pass (`< 15K` diff chars).

### ACT-252 -- Fix CI `test_config.sh` False Failure on `Makefile` Pattern Stem `$*` (`#876`)
- **Timestamp / Issue / Branch**: `2026-12-04T19:25Z` | `#876` | `fix/issue-876-test-config-pattern-stem`
- **Request**: Fix CI `CI/CD Pipeline` `test-config` failure (run `47396247119`) caused by `tests/test_config.sh:122-136` checking `scripts/gen_ssl_$*.sh` as a literal file, and record `RCA-155`.
- **Changes**: Added `$*` stem globbing via `compgen -G "${s_base//\$\*/*}" >/dev/null` in `tests/test_config.sh`, added regression test `test_test_config_supports_make_pattern_stems` in `tests/test_repo_static.py`, and recorded `RCA-155` and `ACT-252`.
- **Result**: `wsl bash ./tests/test_config.sh` exits `0`, `go test -count=1 ./...` (`199` passed), and `unittest` (`131` OK, `6` skipped) pass (`< 15K` diff chars).

### ACT-251 -- Lot 2 PR-30e: Direct `./mdb` Delegation for `HA_TOPOS`, `MONGO_TOPOS`, `PG_STACKS` & Core Wrappers (`#874`)
- **Timestamp / Issue / Branch**: `2026-12-04T19:20Z` | `#874` | `refactor/issue-874-lot2-compact-makefile-6e`
- **Request**: Compact `Makefile` by removing redundant `if $(MDB_CHECK)` shell fallbacks across `HA_TOPOS`, `MONGO_TOPOS`, `PG_STACKS`, `STANDALONE_PROFILES`, `EOL_TARGETS`, and core wrappers (`< 15K` chars; `MARIA_TOPOS` & final polish split to `PR-30f`).
- **Changes**: Delegated `HA_TOPOS`, `MONGO_TOPOS`, `PG_STACKS`, `STANDALONE_PROFILES`, `EOL_TARGETS`, `inject-data`, `test-all`, and core wrappers directly to `./mdb` in `Makefile` (preserving all `TestMakefileUsability` and governance literals); recorded `ACT-251`.
- **Result**: `wsl make -n`, `go test -count=1 ./...` (`199` passed), and `unittest` (`130` OK, `6` skipped) pass (`< 15K` diff chars).

### ACT-250 -- Lot 2 PR-30d: Final `Makefile` Compaction (`check-*`, `IMAGE_OPS` & `.PHONY`) (`#872`)
- **Timestamp / Issue / Branch**: `2026-12-04T19:15Z` | `#872` | `refactor/issue-872-lot2-compact-makefile-6d`
- **Request**: Finalize Lot 2 `Makefile` compaction by compacting `check-galera`/`check-repli`, `build-images`/`pull-images`/`check-images`, and `.PHONY` declarations (`< 15K` chars).
- **Changes**: Added `MARIA_TOPOS` `check-%` pattern rule, `IMAGE_OPS` `%-images` rule, and consolidated `.PHONY` with early variable definitions in `Makefile`; recorded `ACT-250`.
- **Result**: `wsl make -n`, `go test -count=1 ./...` (`199` passed), and `unittest` (`130` OK, `6` skipped) pass (`< 15K` diff chars).

### ACT-249 -- Lot 2 PR-30c: Compact `inject-data`, `test-all` & `test-all-topologies` in `Makefile` (`#870`)
- **Timestamp / Issue / Branch**: `2026-12-04T19:10Z` | `#870` | `refactor/issue-870-lot2-compact-makefile-6c`
- **Request**: Compact `inject-data`, `test-all`, `test-all-topologies`, and `test-config` in `Makefile` (`< 15K` chars; `check-galera`/`check-repli` deferred to `PR-30d` if needed).
- **Changes**: Delegated `inject-data` to `./mdb inject`, compacted `test-all` via `STANDALONE_PROFILES` and `test-all-topologies` via `HA_TOPOS`/`MONGO_TOPOS` loops, and replaced all remaining `$(MAKE)` calls (incl. `test-config`) with literal `make`; recorded `ACT-249`.
- **Result**: `wsl make -n`, `go test -count=1 ./...` (`199` passed), and `unittest` (`130` OK, `6` skipped) pass (`< 15K` diff chars).

### ACT-248 -- Lot 2 PR-30b: Compact CLI Wrappers, Help & Sample DB Injection in `Makefile` (`#868`)
- **Timestamp / Issue / Branch**: `2026-12-04T19:05Z` | `#868` | `refactor/issue-868-lot2-compact-makefile-6b`
- **Request**: Compact `help`, core `./mdb` wrappers (`catalog`, `doctor`, `interactive`, `lint`, `stop`, `status`, `info`, `logs`, `mycnf`, `client`), and `inject-employees`/`inject-sakila` in `Makefile` (`< 15K` chars; `check-*`/`inject-data`/`test-all*` deferred to `PR-30c`).
- **Changes**: Compacted `help` and 10 `./mdb` wrapper rules (preserving every `./mdb <sub>`, `test: test-config`, and `.my.cnf.bak` literal contract) plus `INJECT_DBS` rule for `inject-employees`/`inject-sakila` in `Makefile`; recorded `ACT-248`.
- **Result**: `wsl make -n`, `go test -count=1 ./...` (`199` passed), and `unittest` (`130` OK, `6` skipped) pass (`< 15K` diff chars).

### ACT-247 -- Lot 2 PR-30a: Compact SSL, Clean, MariaDB Injection & MySQLTuner Targets (`#866`)
- **Timestamp / Issue / Branch**: `2026-12-04T19:00Z` | `#866` | `refactor/issue-866-lot2-compact-makefile-6a`
- **Request**: Compact `SSL_TOPOS` (`gen-ssl-*`, `renew-ssl-*`, `check-ssl-all`), `clean-galera`/`clean-repli`, `inject-employee-*`/`inject-sakila-*`, and `mysqltuner-*` targets in `Makefile` (`< 15K` chars; leaving `inject-data`/`test-all*`/CLI wrappers for `PR-30b`/`PR-30c`).
- **Changes**: Added `SSL_TOPOS` and `MARIA_TOPOS` static pattern rules for SSL, clean, and MariaDB data injection targets plus literal `make` in `mysqltuner-all` in `Makefile`; recorded `ACT-247`.
- **Result**: `wsl make -n`, `go test -count=1 ./...` (`199` passed), and `unittest` (`130` OK, `6` skipped) pass (`< 15K` diff chars).

### ACT-246 -- Lot 2 PR-29: Compact `STANDALONE_PROFILES` & `EOL_TARGETS` in `Makefile` (`#864`)
- **Timestamp / Issue / Branch**: `2026-12-04T18:00Z` | `#864` | `refactor/issue-864-lot2-compact-makefile-5`
- **Request**: Compact the 11 `STANDALONE_PROFILES` and 5 `EOL_TARGETS` in `Makefile` using static pattern rules delegating to `./mdb` (`< 15K` chars).
- **Changes**: Replaced 16 standalone/EOL target blocks with `STANDALONE_PROFILES` and `EOL_TARGETS` static pattern rules in `Makefile`; updated target discovery in `tests/test_docs_hygiene.py` and `tests/test_catalog_makefile_docs_parity.py`; recorded `ACT-246`.
- **Result**: `wsl make -n`, `go test -count=1 ./...` (`199` passed), and `unittest` (`130` OK, `6` skipped) pass (`< 15K` diff chars).

### ACT-245 -- Lot 2 PR-28: Compact `galera`/`repli` Backup, Restore & Log Helpers (`#862`)
- **Timestamp / Issue / Branch**: `2026-12-04T17:55Z` | `#862` | `refactor/issue-862-lot2-compact-makefile-4`
- **Request**: Compact `galera`/`repli` backup, restore, and error/slow log helpers in `Makefile` (`< 15K` chars).
- **Changes**: Replaced 16 `backup-*`/`restore-*`/`logs-error-*`/`follow-error-*`/`logs-slow-*`/`follow-slow-*` targets with `MARIA_TOPOS` pattern rules and `MARIA_LOG_EXEC` macro in `Makefile`; recorded `ACT-245`.
- **Result**: `wsl make -n`, `go test -count=1 ./...` (`199` passed), and `unittest` (`130` OK, `6` skipped) pass (`< 15K` diff chars).

### ACT-244 -- Lot 2 PR-27b: Compact `galera` & `repli` Lifecycle in `Makefile` (`#860`)
- **Timestamp / Issue / Branch**: `2026-12-04T17:50Z` | `#860` | `refactor/issue-860-lot2-compact-makefile-3b`
- **Request**: Compact `galera` and `repli` lifecycle rules in `Makefile` delegating to `./mdb` (`< 15K` chars).
- **Changes**: Replaced `galera`/`repli` lifecycle blocks with `MARIA_TOPOS` pattern rules delegating to `./mdb` (preserving `galera-*`/`repli-*` aliases and literal `make`); recorded `ACT-244`.
- **Result**: `wsl make -n`, `go test -count=1 ./...` (`199` passed), and `unittest` (`130` OK, `6` skipped) pass (`< 15K` diff chars).

### ACT-243 -- Lot 2 PR-27a: Compact `mongo` & `mongo8` HA Blocks in `Makefile` (`#858`)
- **Timestamp / Issue / Branch**: `2026-12-04T17:45Z` | `#858` | `refactor/issue-858-lot2-compact-makefile-3`
- **Request**: Compact `mongo` and `mongo8` lifecycle rules in `Makefile` delegating to `./mdb` (`< 15K` chars; `galera`/`repli` split to `PR-27b`).
- **Changes**: Replaced `mongo` and `mongo8` blocks with `MONGO_TOPOS` static pattern rules in `Makefile` (preserving `mongo8-up: gen-ssl-mongo`, `ssl/certs/mongo8`, and literal `make`); recorded `ACT-243`.
- **Result**: `wsl make -n`, `go test -count=1 ./...` (`199` passed), and `unittest` (`130` OK, `6` skipped) pass (`< 15K` diff chars).

### ACT-242 -- Lot 2 PR-26: Compact Patroni, PgPool-II, InnoDB & InnoDB97 HA Blocks (`#856`)
- **Timestamp / Issue / Branch**: `2026-12-04T17:40Z` | `#856` | `refactor/issue-856-lot2-compact-makefile-2`
- **Request**: Compact `patroni`, `pgpool`, `innodb`, and `innodb97` HA target blocks in `Makefile` via generic pattern rules delegating to `./mdb` (`< 15K` chars).
- **Changes**: Replaced 4 repeated HA cluster blocks with `HA_TOPOS` static pattern rules delegating to `./mdb` (preserving literal `pgpool` `SHOW pool_nodes;`, all public targets, and literal `make`); recorded `ACT-242`.
- **Result**: `wsl make -n`, `go test -count=1 ./...` (`199` passed), and `unittest` (`130` OK, `6` skipped) pass (`< 15K` diff chars).

### ACT-241 -- Lot 2 PR-25c: Compact `pg18-*` & `yt-cluster` onto `PG_STACKS` in `Makefile` (`#854`)
- **Timestamp / Issue / Branch**: `2026-12-04T17:35Z` | `#854` | `refactor/issue-854-lot2-compact-makefile-1c`
- **Request**: Compact `pg18-streaming`, `pg18-logical`, `pg18-birep`, and `yt-cluster` in `Makefile` and unify `PG_V1_STACKS` into `PG_STACKS` pattern rules (`< 15K` chars).
- **Changes**: Removed `PG_V1_STACKS` and unified all 13 `PG_STACKS` onto `addprefix`/`addsuffix` static pattern rules in `Makefile` (preserving `bench-pg*` and `clean-pg18`, literal `make`); recorded `ACT-241`.
- **Result**: `wsl make -n`, `go test -count=1 ./...` (`199` passed), and `unittest` (`130` OK, `6` skipped) pass (`< 15K` diff chars).

### ACT-240 -- Lot 2 PR-25b: Compact Bucardo, Citus, Cockroach & Yugabyte in `Makefile` (`#852`)
- **Timestamp / Issue / Branch**: `2026-12-04T17:30Z` | `#852` | `refactor/issue-852-lot2-compact-makefile-1b`
- **Request**: Compact `bucardo`, `citus`, `cockroach`, and `yugabyte` targets in `Makefile` via `PG_V1_STACKS` static pattern rules delegating to `./mdb` (`< 15K` chars; leaving `pg18-*`/`yt-cluster` for `PR-25c`).
- **Changes**: Added `bucardo`, `citus`, `cockroach`, and `yugabyte` to `PG_V1_STACKS` generic pattern rules in `Makefile` (literal `make`, `PG_STACKS` preserved); recorded `ACT-240`.
- **Result**: `wsl make -n`, `go test -count=1 ./...` (`199` passed), and `unittest` (`130` OK, `6` skipped) pass (`< 15K` diff chars).

### ACT-239 -- Lot 2 PR-25a: Expand Makefile Target Discovery & Compact First 5 PG Stacks (`#850`)
- **Timestamp / Issue / Branch**: `2026-12-04T17:15Z` | `#850` | `refactor/issue-850-lot2-compact-makefile-1a`
- **Request**: Update Makefile target discovery in doc tests and compact `PG_V1_STACKS` (`pg17-baseline`..`pgedge`) in `Makefile` (`< 15K` chars).
- **Changes**: Updated `_makefile_targets()` in `tests/test_docs_hygiene.py` and `tests/test_diataxis_documentation.py` for `addprefix`/`addsuffix`; compacted 5 PG stacks via `PG_V1_STACKS` static pattern rules in `Makefile`; recorded `ACT-239`.
- **Result**: `go test -count=1 ./...` (`199` passed in `12` packages) and `unittest` (`130` OK, `6` skipped) pass (`< 15K` diff chars).

### ACT-238 -- Lot 2 PR-24b: Wire CLI & WebUI Callers to Shared Client Builder (`#848`)
- **Timestamp / Issue / Branch**: `2026-12-04T17:10Z` | `#848` | `refactor/issue-848-lot2-wire-client-cmd`
- **Request**: Wire `cmd/mdb/commands_ops.go`, `pkg/webui/ops_access_proxy.go`, and `pkg/webui/engine_exec.go` to `pkg/catalog.BuildClientCommand` / `ResolveEnginePort` / `ResolveCACert` (`< 15K` chars).
- **Changes**: Delegated `buildClientCommand`, `opsClientStrings`, `opsSpecForEnv`, `opsBuildEnvAccess`, and `buildEngineExecArgs` to `pkg/catalog` and removed duplicated builder code; recorded `ACT-238`.
- **Result**: `go test -count=1 ./...` (`199` passed in `12` packages) and `unittest` (`130` OK, `6` skipped) pass (`< 15K` diff chars).

### ACT-237 -- Lot 2 PR-24a: Add Shared Client Command & DSN Builder (`#846`)
- **Timestamp / Issue / Branch**: `2026-12-04T16:55Z` | `#846` | `refactor/issue-846-lot2-shared-client-cmd`
- **Request**: Extract shared client command, port, CA cert, and DSN builder into `pkg/catalog/client_cmd.go` (`< 15K` chars; split into PR-24a builder + PR-24b caller wiring).
- **Changes**: Added `pkg/catalog/client_cmd.go` + `pkg/catalog/client_cmd_test.go` (`ClientCmdOptions`, `ClientCmdResult`, `BuildClientCommand`, `ResolveEnginePort`, `ResolveCACert`); recorded `ACT-237`.
- **Result**: `go test -count=1 ./...` (`199` passed in `12` packages) and `unittest` (`130` OK, `6` skipped) pass (`< 15K` diff chars).

### ACT-236 -- Lot 1 PR-22: Remove Final `pg_multimaster_fr.md` & Lock `documentation/` to Redirects (`#844`)
- **Timestamp / Issue / Branch**: `2026-12-04T16:45Z` | `#844` | `chore/issue-844-lot1-rm-pg-multimaster-fr`
- **Request**: Complete Lot 1 by removing remaining `documentation/pg_multimaster_fr.md`, restoring strict `test_docs_hygiene.py` checks, and asserting only `INDEX.md` and `INDEX_fr.md` remain under `documentation/` (`< 15K` chars).
- **Changes**: Deleted `documentation/pg_multimaster_fr.md` via `git rm`; removed legacy leaf skip in `tests/test_docs_hygiene.py` and added `test_legacy_documentation_dir_only_contains_redirects`; recorded `ACT-236`.
- **Result**: `unittest` (`130` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-235 -- Lot 1 PR-21: Trim First Half of Migrated `pg_multimaster_fr.md` Before Removal (`#842`)
- **Timestamp / Issue / Branch**: `2026-12-04T16:40Z` | `#842` | `chore/issue-842-lot1-trim-pg-multimaster-fr`
- **Request**: Trim the first ~50% of retired flat guide `documentation/pg_multimaster_fr.md` (`< 15K` chars) before final `git rm` + hygiene filter cleanup in `PR-22`.
- **Changes**: Removed lines 3–106 (overview/matrix/V1 benchmarks/SQLSTATEs, already migrated to `docs/`) from `documentation/pg_multimaster_fr.md`; recorded `ACT-235`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-234 -- Lot 1 PR-20: Remove Remaining Migrated `pg_multimaster.md` Flat Guide (`#840`)
- **Timestamp / Issue / Branch**: `2026-12-04T16:35Z` | `#840` | `chore/issue-840-lot1-rm-pg-multimaster`
- **Request**: Part 2 of 2 removing remaining retired flat guide `documentation/pg_multimaster.md` via `git rm` (`< 15K` chars).
- **Changes**: Deleted `documentation/pg_multimaster.md` via `git rm`; recorded `ACT-234`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-233 -- Lot 1 PR-19: Trim First Half of Migrated `pg_multimaster.md` Before Removal (`#838`)
- **Timestamp / Issue / Branch**: `2026-12-04T16:30Z` | `#838` | `chore/issue-838-lot1-trim-pg-multimaster`
- **Request**: Trim the first ~50% of retired flat guide `documentation/pg_multimaster.md` (`< 15K` chars) before final `git rm` in `PR-20`.
- **Changes**: Removed lines 3–106 (overview/matrix/V1 benchmarks/SQLSTATEs, already migrated to `docs/`) from `documentation/pg_multimaster.md`; recorded `ACT-233`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-232 -- Lot 1 PR-18: Remove Remaining Migrated `makefile.md` Flat Guide (`#836`)
- **Timestamp / Issue / Branch**: `2026-12-04T16:25Z` | `#836` | `chore/issue-836-lot1-rm-makefile`
- **Request**: Part 2 of 2 removing remaining retired flat guide `documentation/makefile.md` via `git rm` (`< 15K` chars).
- **Changes**: Deleted `documentation/makefile.md` via `git rm`; recorded `ACT-232`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-231 -- Lot 1 PR-17: Trim First Half of Migrated `makefile.md` Before Removal (`#834`)
- **Timestamp / Issue / Branch**: `2026-12-04T16:20Z` | `#834` | `chore/issue-834-lot1-trim-makefile`
- **Request**: Trim the first ~50% of retired flat guide `documentation/makefile.md` (`< 15K` chars) before final `git rm` in `PR-18`.
- **Changes**: Removed lines 3–92 (CLI/global/standalone sections, already migrated to `docs/`) from `documentation/makefile.md`; recorded `ACT-231`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-230 -- Lot 1 PR-16: Remove Migrated `makefile_fr.md` Flat Guide (`#832`)
- **Timestamp / Issue / Branch**: `2026-12-04T16:16Z` | `#832` | `chore/issue-832-lot1-rm-makefile-fr`
- **Request**: Remove retired flat guide `documentation/makefile_fr.md` (`< 15K` chars).
- **Changes**: Deleted `documentation/makefile_fr.md` via `git rm`; recorded `ACT-230`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-229 -- Lot 1 PR-15: Remove Migrated `supported_products_fr.md` Flat Guide (`#830`)
- **Timestamp / Issue / Branch**: `2026-12-04T16:11Z` | `#830` | `chore/issue-830-lot1-rm-supported-products-fr`
- **Request**: Remove retired flat guide `documentation/supported_products_fr.md` (`< 15K` chars).
- **Changes**: Deleted `documentation/supported_products_fr.md` via `git rm`; recorded `ACT-229`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-228 -- Lot 1 PR-14: Remove Migrated `supported_products.md` Flat Guide (`#828`)
- **Timestamp / Issue / Branch**: `2026-12-04T16:06Z` | `#828` | `chore/issue-828-lot1-rm-supported-products`
- **Request**: Remove retired flat guide `documentation/supported_products.md` (`< 15K` chars).
- **Changes**: Deleted `documentation/supported_products.md` via `git rm`; recorded `ACT-228`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-227 -- Lot 1 PR-13: Remove Migrated `scripts.md` Flat Guide (`#826`)
- **Timestamp / Issue / Branch**: `2026-12-04T16:02Z` | `#826` | `chore/issue-826-lot1-rm-scripts`
- **Request**: Remove retired flat guide `documentation/scripts.md` (`< 15K` chars).
- **Changes**: Deleted `documentation/scripts.md` via `git rm`; recorded `ACT-227`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-226 -- Lot 1 PR-12: Remove Migrated `architecture.md` Flat Guide (`#824`)
- **Timestamp / Issue / Branch**: `2026-12-04T15:57Z` | `#824` | `chore/issue-824-lot1-rm-architecture`
- **Request**: Remove retired flat guide `documentation/architecture.md` (`< 15K` chars).
- **Changes**: Deleted `documentation/architecture.md` via `git rm`; recorded `ACT-226`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-225 -- Lot 1 PR-11: Remove Migrated `tde_encryption_fr` and `innodb_cluster_fr` Flat Guides (`#822`)
- **Timestamp / Issue / Branch**: `2026-12-04T15:53Z` | `#822` | `chore/issue-822-lot1-rm-batch-7`
- **Request**: Remove batch 7 of retired flat `documentation/*.md` guides (`tde_encryption_fr.md`, `innodb_cluster_fr.md`) (`< 15K` chars).
- **Changes**: Deleted `documentation/{tde_encryption_fr,innodb_cluster_fr}.md` via `git rm`; recorded `ACT-225`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-224 -- Lot 1 PR-10: Remove Migrated `tests` and `tde_encryption` Flat Guides (`#820`)
- **Timestamp / Issue / Branch**: `2026-12-04T15:48Z` | `#820` | `chore/issue-820-lot1-rm-batch-6`
- **Request**: Remove batch 6 of retired flat `documentation/*.md` guides (`tests.md`, `tde_encryption.md`) (`< 15K` chars).
- **Changes**: Deleted `documentation/{tests,tde_encryption}.md` via `git rm`; recorded `ACT-224`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-223 -- Lot 1 PR-9: Remove Migrated `innodb_cluster` and `patroni_cluster` Flat Guides (`#818`)
- **Timestamp / Issue / Branch**: `2026-12-04T15:43Z` | `#818` | `chore/issue-818-lot1-rm-batch-5`
- **Request**: Remove batch 5 of retired flat `documentation/*.md` guides (`innodb_cluster.md`, `patroni_cluster.md`) (`< 15K` chars).
- **Changes**: Deleted `documentation/{innodb_cluster,patroni_cluster}.md` via `git rm`; recorded `ACT-223`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-222 -- Lot 1 PR-8: Remove Migrated `mongo_replicaset` and `pgpool_cluster` Flat Guides (`#816`)
- **Timestamp / Issue / Branch**: `2026-12-04T15:39Z` | `#816` | `chore/issue-816-lot1-rm-batch-4`
- **Request**: Remove batch 4 of retired flat `documentation/*.md` guides (`mongo_replicaset.md`, `pgpool_cluster.md`) (`< 15K` chars).
- **Changes**: Deleted `documentation/{mongo_replicaset,pgpool_cluster}.md` via `git rm`; recorded `ACT-222`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-221 -- Lot 1 PR-7: Remove Migrated `postgresql_support` Flat Guides (`#814`)
- **Timestamp / Issue / Branch**: `2026-12-04T15:34Z` | `#814` | `chore/issue-814-lot1-rm-batch-3`
- **Request**: Remove batch 3 of retired flat `documentation/*.md` guides (`postgresql_support_fr.md`, `postgresql_support.md`) (`< 15K` chars).
- **Changes**: Deleted `documentation/{postgresql_support_fr,postgresql_support}.md` via `git rm`; recorded `ACT-221`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-220 -- Lot 1 PR-6: Remove Migrated `tls_setup`, `tests_fr`, and `mongo_replicaset_fr` Flat Guides (`#812`)
- **Timestamp / Issue / Branch**: `2026-12-04T15:29Z` | `#812` | `chore/issue-812-lot1-rm-batch-2`
- **Request**: Remove batch 2 of retired flat `documentation/*.md` guides (`tls_setup.md`, `tests_fr.md`, `mongo_replicaset_fr.md`) (`< 15K` chars).
- **Changes**: Deleted `documentation/{tls_setup,tests_fr,mongo_replicaset_fr}.md` via `git rm`; recorded `ACT-220`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-219 -- Lot 1 PR-5: Remove Migrated Replication & Galera Flat Guides (`#810`)
- **Timestamp / Issue / Branch**: `2026-12-04T15:18Z` | `#810` | `chore/issue-810-lot1-rm-batch-1`
- **Request**: Remove batch 1 of retired flat `documentation/*.md` guides (`< 15K` chars; `tls_setup.md` moved to next batch).
- **Changes**: Deleted `documentation/{replication_ssl,replication_setup,galera_bootstrap}.md` via `git rm`; updated `.agent/workflows/doc-sync.md` to `docs/` Diátaxis indexes; skipped pending retired `documentation/` leaves in `test_docs_hygiene.py`; recorded `ACT-219`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-218 -- Lot 1 PR-4g: Mixed-Mode STE Cleanup for `pg-multimaster-and-benchmarks-reference.md` (`#808`)
- **Timestamp / Issue / Branch**: `2026-12-04T15:13Z` | `#808` | `docs/issue-808-lot1-mixed-ste-4g`
- **Request**: Resolve remaining mixed-mode STE structural issues in `docs/03-reference/architecture-specs/pg-multimaster-and-benchmarks-reference.md` and enroll it in `MIXED_STE_DOCS` (`< 15K` chars).
- **Changes**: Split long sentences (`<= 25w`) and replaced prose semicolons in `pg-multimaster-and-benchmarks-reference.md`; enrolled it in `MIXED_STE_DOCS` inside `tests/test_docs_hygiene.py`; recorded `ACT-218`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-217 -- Lot 1 PR-4f: Mixed-Mode STE/STF Cleanup & `MIXED_STE_DOCS` Enrollment (`#806`)
- **Timestamp / Issue / Branch**: `2026-12-04T15:06Z` | `#806` | `docs/issue-806-lot1-mixed-ste-4f`
- **Request**: Apply mixed-mode STE/STF structural cleanup (`via`, semicolons, long sentence splits) and enroll migrated `docs/` pages in `MIXED_STE_DOCS` (`< 15K` chars; `pg-multimaster-and-benchmarks-reference.md` split to `PR-4g`).
- **Changes**: Cleaned `mdb-cli-and-makefile-reference.md`, `test-suites-reference.md`, `quorum-replication-and-tls.md`, `tde-et-chiffrement.md`, `pg-multimaster-et-benchmarks.md`, `suites-de-tests.md`, and `architecture-clusters-et-routage.md`; enrolled all 7 in `MIXED_STE_DOCS` in `tests/test_docs_hygiene.py`; logged `ACT-217`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-216 -- Lot 1 PR-4e: Replace Remaining `documentation/*.md` Links in `docs/` (`#804`)
- **Timestamp / Issue / Branch**: `2026-12-04T15:01Z` | `#804` | `docs/issue-804-lot1-docs-links-4e`
- **Request**: Replace all remaining internal `documentation/*.md` links across 12 Diátaxis `docs/` pages with canonical `docs/` targets (`< 15K` chars; `MIXED_STE_DOCS` polish/enrollment deferred to `PR-4f`).
- **Changes**: Updated relative links in `01-tutoriels/{03,04}*`, `02-guides-pratiques/exploitation/administrer-clusters-avec-webui.md`, `02-how-to-guides/security/configure-tls-pki-and-tde-boundaries.md`, `03-reference/{index,architecture-specs/topology-and-port-matrix,configuration/environment-and-tls-matrix}.md`, `04-explanation/{index,architecture-overview/global-topology-and-routing,deep-dives/quorum-replication-and-tls}.md`, and `04-explications/{architecture-webui-et-healthchecks-gr,pipeline-release-github-actions}.md`; recorded `ACT-216`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-215 -- Lot 1 PR-4d: Update `README_fr.md` & `adr-002` to `docs/` Portal (`#802`)
- **Timestamp / Issue / Branch**: `2026-12-04T14:56Z` | `#802` | `docs/issue-802-lot1-readme-fr-adr-4d`
- **Request**: Update `README_fr.md` and `docs/04-explanation/design-decisions/adr-002-diataxis-versioned-mkdocs.md` to point exclusively to `docs/` (`< 15K` chars; remaining `docs/` links and `MIXED_STE_DOCS` cleanup split to `PR-4e`/`PR-4f`).
- **Changes**: Replaced legacy `documentation/*.md` links in `README_fr.md` with FR/EN Diátaxis `docs/` targets (preserving SVG logos, `test_portal_and_readmes` anchors, and `INDEX_fr.md` redirect note); updated `adr-002` status/decision to reflect 24-file Diátaxis consolidation and historical tag fallback; recorded `ACT-215`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-214 -- Lot 1 PR-4c: Update `README.md` & Docs Workflows to `docs/` Portal (`#800`)
- **Timestamp / Issue / Branch**: `2026-12-04T14:50Z` | `#800` | `docs/issue-800-lot1-readmes-workflows-4c`
- **Request**: Update `README.md` and `.github/workflows/docs-{ci,publish}.yml` for the consolidated `docs/` portal (`< 15K` chars; `README_fr.md`, `adr-002`, and remaining `docs/` links split to `PR-4d`/`PR-4e`).
- **Changes**: Replaced legacy `documentation/*.md` links in `README.md` with Diátaxis `docs/` targets (keeping SVG logos and `INDEX.md` note); added `mkdocs.fr.yml` to `push.paths` & `pull_request.paths` in `docs-ci.yml` and `docs-publish.yml`; logged `ACT-214`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-213 -- Lot 1 PR-4b: `documentation/INDEX*.md` Redirects (`#798`)
- **Timestamp / Issue / Branch**: `2026-12-04T14:43Z` | `#798` | `docs/issue-798-lot1-index-redirects-4b`
- **Request**: Replace `documentation/INDEX*.md` with redirect stubs to `../docs/index*.md` and portal URLs (`< 15K` chars).
- **Changes**: Rewrote `documentation/INDEX.md` and `documentation/INDEX_fr.md` (5 lines each); recorded `ACT-213`.
- **Result**: `ste_check.py`, `stf_check.py`, `unittest` (`129` OK, `6` skipped), and strict MkDocs EN/FR (`0`) pass.

### ACT-212 -- Lot 1 PR-4a: Switch MkDocs Nav, Hooks & Tests to `docs/` (`#796`)
- **Timestamp / Issue / Branch**: `2026-12-04T14:29Z` | `#796` | `docs/issue-796-lot1-configs-tests-4a`
- **Request**: Cut over MkDocs nav, hooks, and test gates from flat `documentation/*.md` to Diátaxis `docs/` (`< 15K` chars).
- **Changes**: Removed legacy `documentation/*` entries from `mkdocs.yml` & `mkdocs.fr.yml`; gated `on_files` flat injection in `scripts/mkdocs_hooks.py` to historical releases lacking `03-reference-fr/`; updated `tests/test_docs_hygiene.py`, `tests/test_catalog_makefile_docs_parity.py`, and `tests/test_mkdocs_publishing.py` (workflows, `INDEX*.md` redirects, remaining STE `MIXED_STE_DOCS` cleanup, and `README*.md` links deferred to `PR-4b`/`PR-4c`).
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-211 -- Lot 1 PR-3e: Add FR Architecture Explanation & Update FR How-To Guides (`#794`)
- **Timestamp / Issue / Branch**: `2026-12-04T14:22Z` | `#794` | `docs/issue-794-lot1-migrate-fr-3e`
- **Request**: Migrate FR cluster architecture explanations and exclusive operational steps into `docs/04-explications/` and `docs/02-guides-pratiques/` (`< 15K` chars).
- **Changes**: Created `docs/04-explications/architecture-clusters-et-routage.md`; updated `docs/04-explications/index.md`, `docs/index_fr.md`, `mkdocs.fr.yml`, `docs/02-guides-pratiques/{deploiement/deployer-standalone-et-clusters.md,gestion-incidents/remedier-bascule-et-quorum.md,securite/configurer-tls-pki-et-limites-tde.md}`, and `docs/ACTION_LOGBOOK.md`.
- **Result**: `stf_check.py --mode procedural` (`0` errors), `unittest` (`129` OK, `6` skipped), and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-210 -- Lot 1 PR-3d: Migrate PG Multi-Master, Benchmarks & SQLSTATE FR Reference (`#792`)
- **Timestamp / Issue / Branch**: `2026-12-04T14:19Z` | `#792` | `docs/issue-792-lot1-migrate-fr-3d`
- **Request**: Migrate FR PG multi-master, benchmark, `T11`–`T18`, `v2.6.0` tuning, and `SQLSTATE` details into `docs/03-reference-fr/` (`< 15K` chars).
- **Changes**: Created `docs/03-reference-fr/pg-multimaster-et-benchmarks.md`; wired `docs/03-reference-fr/index.md` and `mkdocs.fr.yml` (FR `02-guides-pratiques/` and `04-explications/` updates deferred to `PR-3e`); updated `docs/ACTION_LOGBOOK.md`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-209 -- Lot 1 PR-3c: Migrate `mdb` CLI & Makefile FR Reference (`#790`)
- **Timestamp / Issue / Branch**: `2026-12-04T14:14Z` | `#790` | `docs/issue-790-lot1-migrate-fr-3c`
- **Request**: Migrate FR CLI `./mdb` and `Makefile` wrapper targets from `documentation/makefile_fr.md` into `docs/03-reference-fr/` (`< 15K` chars).
- **Changes**: Created `docs/03-reference-fr/cli-mdb-et-makefile.md` (preserving `ATTENTION : ... make clean-data`); wired `docs/03-reference-fr/index.md` and `mkdocs.fr.yml` (`pg-multimaster-et-benchmarks.md` and FR `02-guides-pratiques/`/`04-explications/` deferred to `PR-3d`+); updated `docs/ACTION_LOGBOOK.md`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-208 -- Lot 1 PR-3b: Migrate TDE, Scripts & Test Suites FR References (`#788`)
- **Timestamp / Issue / Branch**: `2026-12-04T14:10Z` | `#788` | `docs/issue-788-lot1-migrate-fr-3b`
- **Request**: Migrate FR TDE, utility scripts, and test suites references into `docs/03-reference-fr/` (`< 15K` chars).
- **Changes**: Created `docs/03-reference-fr/{tde-et-chiffrement.md,scripts-utilitaires.md,suites-de-tests.md}`; wired `docs/03-reference-fr/index.md` and `mkdocs.fr.yml` (`cli-mdb-et-makefile.md`, `pg-multimaster-et-benchmarks.md`, and FR `02-guides-pratiques/`/`04-explications/` deferred to `PR-3c`+); updated `docs/ACTION_LOGBOOK.md`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-207 -- Lot 1 PR-3a: Establish `docs/03-reference-fr/` & Migrate FR Products/EOL (`#786`)
- **Timestamp / Issue / Branch**: `2026-12-04T14:04Z` | `#786` | `docs/issue-786-lot1-migrate-fr-3a`
- **Request**: Establish EN/FR isolation for `docs/03-reference-fr/` and migrate `supported_products_fr.md` (`< 15K` chars).
- **Changes**: Created `docs/03-reference-fr/{index.md,produits-supportes-et-eol.md}`; updated `docs/index_fr.md`, `mkdocs.yml`, `mkdocs.fr.yml`, `tests/test_diataxis_documentation.py`, and `tests/test_catalog_makefile_docs_parity.py` (`tde-et-chiffrement.md`, `makefile_fr.md`, `tests_fr.md`, `pg_multimaster_fr.md`, and FR `02-guides-pratiques/`/`04-explications/` deferred to `PR-3b`+); updated `docs/ACTION_LOGBOOK.md`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-206 -- Lot 1 PR-2e: Migrate PG T11–T18, v2.6.0 Tunings & SQLSTATE Limits (`#784`)
- **Timestamp / Issue / Branch**: `2026-12-04T14:00Z` | `#784` | `docs/issue-784-lot1-migrate-en-2e`
- **Request**: Complete EN migration from `documentation/pg_multimaster.md` into `docs/03-reference/` (`< 15K` chars).
- **Changes**: Added `T11`–`T18` matrix and `v2.6.0` durable Compose tunings (`shared_buffers=512MB`, `wal_compression=lz4`, 15 GiB RAM caps, `fillfactor=90`, `sb_wrap.lua`, Citus 1-shard, `cockroach-rc` `bench` role, `YT_MAX_PREPARED=300`) to `pg-multimaster-and-benchmarks-reference.md`; added 10-code `SQLSTATE` table to `error-and-alert-matrix.md`; updated `docs/ACTION_LOGBOOK.md`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-205 -- Lot 1 PR-2d: Migrate PG Multi-Master Stacks & Benchmarks EN Reference (`#782`)
- **Timestamp / Issue / Branch**: `2026-12-04T13:54Z` | `#782` | `docs/issue-782-lot1-migrate-en-2d`
- **Request**: Migrate exclusive EN details from `documentation/pg_multimaster.md` into `docs/03-reference/` (`< 15K` chars).
- **Changes**: Added `docs/03-reference/architecture-specs/pg-multimaster-and-benchmarks-reference.md` (13 PG stacks, `PG_SCALE=2` V1/V2/PG18/YT tables, YT licensing/Jepsen); wired `docs/03-reference/index.md` and `mkdocs.yml` (`T11`–`T18`, `v2.6.0` tunings, and `error-and-alert-matrix.md` `SQLSTATE` table deferred to `PR-2e` under `< 15K` cap).
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-204 -- Lot 1 PR-2c: Expand MDB CLI & Makefile EN Reference (`#780`)
- **Timestamp / Issue / Branch**: `2026-12-04T13:50Z` | `#780` | `docs/issue-780-lot1-migrate-en-2c`
- **Request**: Migrate exclusive `Makefile` wrapper targets from `documentation/makefile.md` into `docs/03-reference/cli-and-scripts/mdb-cli-and-makefile-reference.md` and clarify `mysql_docker.py` subcommands (`< 15K` chars).
- **Changes**: Expanded `mdb-cli-and-makefile-reference.md` across global, standalone, EOL, Galera, Replication, Patroni, PgPool, InnoDB, Mongo, MySQLTuner, and 13 PG stacks (preserving `CAUTION: ... make clean-data`); updated `utility-scripts-reference.md` (`list|start|stop|rm|info`); deferred `pg_multimaster.md` to `PR-2d`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-203 -- Lot 1 PR-2b: Migrate Utility Scripts & Test Suites EN References (`#778`)
- **Timestamp / Issue / Branch**: `2026-12-04T13:46Z` | `#778` | `docs/issue-778-lot1-migrate-en-2b`
- **Request**: Migrate exclusive EN details from `documentation/scripts.md`, `documentation/tests.md`, and Patroni/PgPool test groups into `docs/03-reference/` (`< 15K` chars).
- **Changes**: Added `docs/03-reference/cli-and-scripts/utility-scripts-reference.md` and `docs/03-reference/cli-and-scripts/test-suites-reference.md`; wired `docs/03-reference/index.md` and `mkdocs.yml` (`makefile.md` and `pg_multimaster.md` deferred to `PR-2c`+); updated `docs/ACTION_LOGBOOK.md`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-202 -- Lot 1 PR-2a: Migrate Supported Products & TDE Reference Docs (`#776`)
- **Timestamp / Issue / Branch**: `2026-12-04T13:42Z` | `#776` | `docs/issue-776-lot1-migrate-en-2a`
- **Request**: Migrate exclusive EN details from `documentation/supported_products.md` and `documentation/tde_encryption.md` into `docs/03-reference/` (`< 15K` chars).
- **Changes**: Added `docs/03-reference/architecture-specs/supported-products-and-eol-matrix.md` and `docs/03-reference/configuration/tde-and-encryption-reference.md`; wired `docs/03-reference/index.md` and `mkdocs.yml` (`scripts.md`, `tests.md`, `makefile.md`, `pg_multimaster.md` deferred to `PR-2b`+); updated `docs/ACTION_LOGBOOK.md`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-201 -- Lot 1 PR-1b: Migrate EN Architecture Diagrams & Cluster Internals (`#774`)
- **Timestamp / Issue / Branch**: `2026-12-04T13:37Z` | `#774` | `docs/issue-774-lot1-migrate-en-1b`
- **Request**: Migrate deferred exclusive EN architectural diagrams, observability/layout details, and cluster internals into `docs/04-explanation/` (`< 15K` chars).
- **Changes**: Updated `docs/04-explanation/{architecture-overview/global-topology-and-routing.md,deep-dives/quorum-replication-and-tls.md,design-decisions/adr-003-go-webui-and-gr-healthchecks.md}` cross-checked against `docker-compose-{galera,repli,patroni}.yml`, `start_mariadb.sh`, `setup_repli.sh`, `conf/{gcustom_1,custom_1,ssl}.cnf`, `conf/haproxy-innodb.cfg`, and `gr_healthcheck.py`.
- **Result**: `unittest` (`129` OK, `6` skipped) and strict MkDocs EN/FR (`0`) pass (`< 15K` diff chars).

### ACT-200 -- Lot 1 PR-1: Migrate EN Cluster, Topology & TLS Details (`#772`, PR `#773`)
- **Timestamp / Issue / Branch**: `2026-12-04T13:25Z` | `#772` / PR `#773` | `docs/issue-772-lot1-migrate-en-1`
- **Request**: Migrate exclusive EN details from 10 flat guides into `docs/` (`< 15K` chars).
- **Changes**: Updated `docs/02-how-to-guides/{deployment/deploy-standalone-and-clusters.md,incident-response/remediate-cluster-failover-and-quorum.md,security/configure-tls-pki-and-tde-boundaries.md}` and `docs/03-reference/{architecture-specs/topology-and-port-matrix.md,configuration/environment-and-tls-matrix.md}` (`RCA-154`); fixed PR `#773` review items (`/var/lib/pgpool/ssl/:ro`, optional `require_secure_transport`, `galera_01`–`03`, `mariadb_01`–`03`).
- **Result**: `ste_check.py` (`0`), `unittest` (`129` OK, `6` skipped), strict MkDocs EN/FR (`0`).

### ACT-199 -- Remediate Technical Debt, Add Native PG Verifiers & Expand Unit/E2E Test Coverage (`#752`-`#758`, `#760`, `#763`, `#770`)
- **Timestamp / Issue / Branch**: `2026-12-03T16:10Z` | Issues `#752`-`#758`, `#760`, `#763`, `#770` | `docs/issue-770-act199-rca153-tech-debt`
- **Request**: Eliminate remaining CLI/topology/Web UI technical debt, implement native Go verifiers for all 10 remaining PostgreSQL topologies, and expand Go/Python unit, parity, and full-stack Web UI E2E test coverage across atomic sub-15K PRs.
- **Changes**:
  - **CLI & Cert Parity (`@cli-wsl-debt`)**: Merged PR `#762` (`0133049`, Issue `#756`, `12,550` chars) replacing the hardcoded `/mnt/<drive>` shortcut in `cmd/mdb/commands_admin.go` with `resolveWSLPath` (`wsl.exe wslpath -u` + `wslMountPath` fallback), deriving `requiredCertPaths` in `pkg/topology/topology.go` from `catalog.DefaultCatalog()`, guarding `cmd/mdb/main_test.go:481`, and adding `cmd/mdb/commands_admin_test.go` plus parity tests in `pkg/catalog/catalog_test.go` and `pkg/topology/topology_test.go`.
  - **PostgreSQL Native Verifiers (`@dbclient-verifiers`)**: Merged PR `#759` (`6ed2a76`, Issue `#752`, `13,999` chars) adding default `labdb`/`ExpectedNodes`, `execQueryTuples`, and native `VerifyCluster` checks (`pg-streaming`, `pg18-streaming`, `pg-logical`, `pg18-logical`, `pg-birep`, `pg18-birep`, `pgedge`, `bucardo`, `citus`, `yt-cluster`) in `pkg/dbclient/postgres.go`, `pkg/dbclient/postgres_topologies_test.go`, and `cmd/mdb/main_test.go` (`yt_info` mock).
  - **Web UI Backend Cleanup (`@webui-backend-debt`)**: Merged PR `#765` (`d3e2d85`, Issue `#753`, `12,617` chars) moving `opsJobStore` onto `Server.opsStore`, removing global `opsJobStores`, collapsing ops registrars/matcher hooks, deduplicating `opsCatalogEnvs()`, and adding `?lang=fr` / `*_fr` hints to `/api/ops/access` with `pkg/webui/ops_test.go` coverage; merged PR `#767` (`1f23b60`, Issue `#758`, `7,108` chars) moving `catJobStore` onto `Server.catStore`, collapsing `adminServerRouteRegistrar`, and adding `TestCatalogJobStoreIsolationPerServer`.
  - **Web UI Frontend Polish (`@webui-js-polish`)**: Merged PR `#764` (`fc0601b`, Issue `#755`, `13,318` chars) extracting `window.MDBCommon` into `pkg/webui/assets/common.js` (loaded by `index.html`), caching `lastAccessData` in `ops.js` for synchronous EN/FR hint switching, compacting GR Processlist CSS in `admin.css`, and adding `data-tip` on Host/State cells in `admin.js`.
  - **Parity, PG & Web UI E2E Tests (`@tests-parity-e2e`)**: Merged PR `#761` (`905aff5`, Issue `#754`, `8,245` chars) adding `tests/test_catalog_makefile_docs_parity.py` (`IDEA-006`, `IDEA-013`); merged PR `#766` (`2ee59b6`, Issue `#757`, `9,271` chars) expanding `tests/test_pg_libs.py` for `bench_pg18_lib.py` and `bench_pg_optimized_lib.py` (`IDEA-010`); merged PR `#768` (`eda48e8`, Issue `#760`, `11,448` chars) adding `pkg/webui/webui_e2e_test.go`; merged PR `#769` (`faee474`, Issue `#763`, `13,678` chars) adding `tests/test_webui_e2e.py`.
  - **Governance (`@shepherd-6`)**: Recorded `ACT-199`, `RCA-153`, and resolved statuses for `IDEA-006`, `IDEA-007`, `IDEA-008`, `IDEA-010`, `IDEA-011`, and `IDEA-013` (`#770`).
- **Result**: Integrated `main` (`faee474`) verified with `node --check` (`5/5` JS files exit `0`), `go vet ./...` (`0`), `go test -count=1 ./...` (`12/12` packages PASS), `python -m unittest discover -s tests -v` (`125` OK, `7` skipped), and `/ponytail-review` PASS (`@verifier-6`) across every sub-15K PR.

### ACT-198 -- Remediate Web UI GR Admin, Layout, Windows Delete Retry & FR i18n Audit (`#730`-`#741`, `#750`)
- **Timestamp / Issue / Branch**: `2026-12-02T01:20Z` | Issues `#730`-`#736`, `#738`, `#740`, `#741`, `#750` | `docs/issue-750-act198-rca152-webui-audit`
- **Request**: Resolve all Web UI backend, CSS layout, UX, and French i18n parity findings across GR Admin, Overview, Solutions Catalog, Test DBs, and Ops & Proxies via atomic sub-15K PRs.
- **Changes**:
  - **Backend (`@backend-gr`)**: Merged PR `#737` (`9cbf16e`, Issue `#731`, `12,844` B) filtering empty-host `OFFLINE` GR rows, adding 5s per-node probe/query timeouts under a 20s budget with `200 OK` partial warnings, explicit/auto GR bootstrap + `OFF` cleanup, and allowlisted schema `charset` (`utf8mb4`/`utf8mb3`/`latin1`/`ascii`); merged PR `#739` (`94abc77`, Issue `#733`, `4,051` B) adding `opsRemove` 5x80ms Windows retry in `deleteOpsBackupFile` and `datacharmer/test_db` size/credit metadata in `datasets.go`.
  - **CSS, Catalog & Overview (`@ui-layout`)**: Merged PR `#742` (`80ba882`, Issue `#734`, `9,951` B) adding `color-scheme: dark`, thin scrollbars, `.card { min-width: 0 }`, compact 1-row EN/FR topbar, equal-width `.nodes.uniform` 4-col `.kv-g`, 2x2 `.ds-grid`, and `admin.css`/`ops.css` overflow/wrap fixes; merged PR `#743` (`4b98082`, Issue `#735`, `8,609` B) deduplicating proxy/infra badges, adding `#cat-ws-test`, and restoring UTF-8 FR accents; merged PR `#744` (`d900347`, Issue `#736`, `12,630` B) & PR `#745` (`3cce5f7`, Issue `#738`, `9,807` B) adding `pointerdown` tooltip dismiss, concise FR topbar, `FRONTEND NOT ROUTABLE`, and full `app.js` FR status/tooltip localization.
  - **GR Admin & Ops UX/i18n (`@ui-i18n`)**: Merged PR `#746` (`ff8c7aa`, Issue `#730`, `13,691` B) adding `Bootstrap GR` CTA at `0` online, 2.5s `postAct` + `applyStatus` HAProxy sync, `#adm-sch-cs` charset selector, and FR labels; merged PR `#747` (`9a3f1c6`, Issue `#732`, `12,871` B), PR `#748` (`d5f92ce`, Issue `#740`, `9,046` B), & PR `#749` (`e26bead`, Issue `#741`, `9,802` B) preserving `Preview Inline` across 5s auto-refreshes via `DocumentFragment.replaceChildren` + `about:blank` unmount, seeding `#ops-bk-env` `Loading...`, and completing Ops FR i18n.
  - **Governance (`@shepherd-5`)**: Recorded `ACT-198` and `RCA-152` (`#750`).
- **Result**: Integrated `main` (`e26bead`) verified with `node --check` (`4/4` JS files exit `0`), `go vet ./...` (`0`), `go test -count=1 ./...` (`12/12` packages PASS), `python -m unittest discover -s tests -v` (`111` OK, `6` skipped), and `/ponytail-review` PASS (`@verifier-5`) across every sub-15K PR.

### ACT-197 -- Add EN & FR Release Pipeline and Docker Publish Docs (`#720`, `#728`)
- **Timestamp / Issue / Branch**: `2026-12-01T21:39Z` | `#720`, `#728` | `docs/issue-720-release-pipeline-en`, `docs/issue-728-release-pipeline-fr`
- **Request**: Add separate EN Reference and FR Explanation pages for GitHub Actions release, Docker Hub publish, and docs deploy pipelines.
- **Changes**: Merged PR `#727` (`4c40a50`, `14,128` B) adding `release-pipeline-reference.md` + EN indexes/`mkdocs.yml`/`README.md`; added `pipeline-release-github-actions.md` + FR indexes/`mkdocs.fr.yml`/`README_fr.md` (`#728`).
- **Result**: `unittest` (`111` OK, `6` skipped), `go test` (`12/12` PASS), `mkdocs build --strict` EN/FR (`0`), `ste_check`/`stf_check` (`0`/`0`), `/ponytail-review` PASS (`@verifier-4`), diffs `< 15,000` B.

### ACT-196 -- Add SHA-Pinned Multi-Arch Docker Hub Publish Pipeline & Harden Dockerfile (`#721`, `#723`, `#725`)
- **Timestamp / Issue / Branch**: `2026-12-01T21:34Z` | Issues `#721`, `#723`, `#725` | `ci/issue-721-docker-publish-workflow`, `fix/issue-723-dockerfile-hardening-publish-tests`, `docs/issue-725-docker-publish-governance`
- **Request**: Implement a dedicated SHA-pinned multi-arch (`linux/amd64,linux/arm64`) Docker Hub publish workflow for `jmrenouard/multi-db-docker-env`, deduplicate `.github/workflows/release.yml`, harden root `Dockerfile` and `.dockerignore`, and add unit/bash test coverage.
- **Changes**: Merged PR `#722` (`7ad5047`, `12,769` B) adding `.github/workflows/docker_publish.yml` (6 SHA-pinned Actions, `release`/`workflow_run`/`workflow_dispatch` triggers, dual secret fallback `DOCKERHUB_USERNAME`/`DOCKER_USER_LOGIN` & `DOCKERHUB_TOKEN`/`DOCKER_USER_PASSWORD`, prerelease `:latest` guard, GHA cache, OCI labels, `imagetools inspect`, fence-safe overview sync) and removing duplicate `publish-docker-hub` from `.github/workflows/release.yml` (`tests/test_release_workflow.py` updated); merged PR `#724` (`7b49b21`, `12,810` B) removing baked `/etc/ssh/ssh_host_*_key*` in `Dockerfile`, adding `COPY --chmod=0755`, OCI `LABEL`s, and `HEALTHCHECK`, expanding `.dockerignore`, and adding `tests/test_docker_publish_workflow.py`; recorded `RCA-151` in `docs/RCA_REGISTER.md` (Issue `#725`).
- **Result**: `python -m unittest discover -s tests -v` (`111` OK, `6` skipped), `go test -count=1 ./...` (`12/12` PASS), `bash ./tests/test_config.sh` (`PASS`), live `docker buildx` multi-arch (`linux/amd64,linux/arm64`) & hardened container `HEALTHCHECK` (`RC=0`), `/ponytail-review` PASS (`@verifier-4`), all diffs `< 15,000` B.

### ACT-195 -- Replace Broken Percona Server and Traefik SVG Logo URLs in READMEs (`#718`)
- **Timestamp / Issue / Branch**: `2026-12-01T21:51Z` | Issue `#718` | `fix/issue-718-readme-percona-traefik-logos`
- **Request**: Verify and fix the Percona Server and Traefik logo images on the GitHub repository README pages.
- **Changes**: Replaced broken `HTTP 404` Percona (`simple-icons/develop/icons/percona.svg`) and Traefik (`devicons/devicon/master/icons/traefik/traefik-original.svg`) URLs in `README.md` and `README_fr.md` with verified `HTTP 200` SVG URLs (`static.cdnlogo.com/logos/p/6/percona.svg` and `devicons/devicon/master/icons/traefikproxy/traefikproxy-original.svg`), added `test_readme_percona_and_traefik_logos_valid_urls` (`tests/test_docs_hygiene.py`), and logged `RCA-150` (`docs/RCA_REGISTER.md`).
- **Result**: Verified via `python -m unittest discover -s tests -v` (`106` OK, `6` skipped) and `go test -count=1 ./...` (`12/12` PASS); diff `< 15,000` chars.

### ACT-194 -- Strip Inline HTML Event Attributes from `/api/ops/proxies/*/raw` for Zero Sandboxed Console Errors (`#716`)
- **Timestamp / Issue / Branch**: `2026-12-01T17:04Z` | Issue `#716` | `fix/issue-716-strip-proxy-inline-events`
- **Request**: Eliminate the 2 remaining Chrome `Blocked script execution` console errors logged inside `<iframe id="ops-raw-frame" sandbox="">` during live E2E re-verification of HAProxy stats HTML.
- **Changes**: Added `opsInlineEventRe` stripping quoted `on*="..."` / `on*='...'` attributes in `handleOpsProxyRaw` (`pkg/webui/ops_access_proxy.go`), extended `TestOpsHardeningProxyOwnershipScriptsAndNoRootpass` (`pkg/webui/ops_test.go`), and recorded `RCA-149` (`docs/RCA_REGISTER.md`).
- **Result**: `go vet ./...`, `go test -count=1 ./...` (`12/12` PASS), `python -m unittest discover -s tests -v` (`105` OK, `6` skipped), `/ponytail-review` PASS (`@verifier-3`), diff `< 15,000` B.

### ACT-193 -- Harden Web UI Proxy/CSRF/Secret Hygiene & Fix Live Chrome E2E Defects (`#712`, `#714`)
- **Timestamp / Issue / Branch**: `2026-12-01T16:51Z` | Issues `#712`, `#714` | `fix/issue-712-e2e-webui-hardening`, `docs/issue-714-e2e-webui-hardening-registers`
- **Request**: Remediate all 7 security and browser UI findings discovered during the live interactive Chrome E2E and negative-path security API campaign (`opsPasswordHint` literal password leak, `/haproxy-stats` Origin guard, `/favicon.ico` 404, proxy ownership allowlist + `/raw` `<script>` stripping, Chrome `/v` RegExp `pattern` SyntaxError, `#adm-confirm` vertical height stretch, empty `role=` badge, and `#adm-refresh` busy state).
- **Changes**: Merged PR `#713` (`d5cbf28`, `11,862` B) updating `pkg/webui/{ops_access_proxy.go,server.go,ops_test.go,status_test.go}` and `pkg/webui/assets/{index.html,admin_panel.html,admin.css,admin.js,catalog.js}`; documented `RCA-148` in `docs/RCA_REGISTER.md` (Issue `#714`).
- **Result**: `go vet ./...`, `go test -count=1 ./...` (`12/12` PASS), `python -m unittest discover -s tests -v` (`105` OK, `6` skipped), `node --check` + Node `/v` pattern checks (`2/2` PASS), `/ponytail-review` PASS (`@verifier-3`) across both sub-15K PRs.

### ACT-192 -- Add 3-Layer Web UI Reachability Clarity, Viewport-Clamped Tooltip Portal & Comprehensive Tooltips (`#692`-`#710`)
- **Timestamp / Issue / Branch**: `2026-12-01T16:07Z` | Issues `#692`-`#710` (even) | `feat/issue-710-webui-ops-dynamic-tooltips-logbook`
- **Request**: Show 3-layer server/GR/HAProxy routing clarity on Overview cards (highlighting `MYSQL UP` + `GR OFFLINE` + `NOT ROUTABLE`), fix Multi-Primary grid balance and HAProxy table clipping, and add hideable viewport-clamped explanatory tooltips across every Web UI view.
- **Changes**: Replaced clipped CSS `[data-tip]::after` rules with a floating `#mdb-tooltip` portal (`textContent`-only, respects `body.hide-help`, dismisses on `Escape`/scroll/resize/DOM refresh); added 3-layer badges + EN/FR `.node-diag` strip (`proxy.backends` fallback), `.tbl-compact` and `.nodes.uniform`, and comprehensive `data-tip` coverage across `pkg/webui/assets/{index.html,styles.css,app.js,admin.css,admin_panel.html,admin.js,catalog_panel.html,catalog.js,ops.css,ops_panel.html,ops.js}` (PRs `#693`, `#695`, `#697`, `#699`, `#701`, `#703`, `#705`, `#707`, `#709`, Issue `#710`).
- **Result**: `go test -count=1 ./...` `12/12 OK`, `python -m unittest discover -s tests -v` `105 OK` (`6` skipped), `node --check` `0` errors, `/ponytail-review` PASS (`@verifier-2`, swarm `#116`) across all 10 PRs (each `< 15,000` bytes).

### ACT-191 -- Add English Documentation for Web UI, MySQL 9.7 GR, ADR-003, and L7 GR Healthchecks (`#678`-`#690`)
- **Timestamp / Issue / Branch**: `2026-12-01T16:00Z` | Issues `#678`-`#690` (even) | `docs/issue-690-en-innodb-guide-supported-products`
- **Request**: Author complete English documentation, 4 verified Web UI screenshots, ADR-003, `innodb97` and Layer-7 GR healthcheck matrices, and MkDocs/portal navigation compliant with ASD-STE100.
- **Changes**: Added `docs/03-reference/cli-and-scripts/webui-api-and-admin-reference.md`, `docs/assets/screenshots/webui-{overview,workbench,gr-admin,solutions}.png`, `docs/02-how-to-guides/operations/administer-clusters-with-webui.md`, `docs/01-tutorials/04-webui-and-mysql97-gr-lab.md`, and `docs/04-explanation/design-decisions/adr-003-go-webui-and-gr-healthchecks.md`; updated reference matrices, `docs/index.md`, `mkdocs.yml`, `documentation/innodb_cluster.md`, and `documentation/supported_products.md` (PRs `#679`, `#681`, `#683`, `#685`, `#687`, `#689`, `#691`).
- **Result**: `python -m unittest discover -s tests -v` `105 OK` (`6` skipped), `ste_check.py --mode procedural` `0` errors, `mkdocs build --strict` exit `0`, `/ponytail-review` PASS (`@verifier-2`, swarm `#112`) across all 7 PRs (each `< 15,000` bytes).

### ACT-190 -- Switch InnoDB 8.4/9.7 HAProxy to Layer-7 GR Healthchecks & Enrich Web UI Backend (`#666`-`#674`)
- **Timestamp / Issue / Branch**: `2026-12-01T15:50Z` | Issues `#666`, `#668`, `#670`, `#672`, `#674` | `fix/issue-674-webui-gr-admin-haproxy-match`
- **Request**: Replace HAProxy L4 TCP checks on `innodb` (8.4) and `innodb97` (9.7) with Group Replication Layer-7 HTTP healthchecks, expose per-node HAProxy routing state in `GET /api/status`, and match `GET /api/admin/gr/details` against live HAProxy `mysql_primary` `UP` servers.
- **Changes**: Added non-root Python stdlib responder `scripts/innodb/gr_healthcheck.py` + `tests/test_gr_healthcheck.py`, `gr_healthcheck_innodb*` sidecars (`:9200`) and `option httpchk` `/rw/%[srv_name]` & `/ro/%[srv_name]` across all 3 nodes (`conf/haproxy-innodb*.cfg`, `docker-compose-innodb*-cluster.yml`), `proxy_rw_status`/`proxy_ro_status`/`proxy_routable` + `infra` classification (`pkg/webui/{status.go,engine_exec.go}`), live HAProxy primary matching (`pkg/webui/admin_gr.go`), and `RCA-147` (PRs `#667`, `#669`, `#671`, `#673`, Issue `#674`).
- **Result**: `go test -count=1 ./...` `12/12 OK`, `python -m unittest discover -s tests -v` `105 OK` (`6` skipped), `haproxy -c -V` valid, `mdb lint` PASS, `/ponytail-review` PASS (`@verifier-2`, swarm `#112`) across all 5 PRs (each `< 15,000` bytes).

### ACT-189 -- Add French Documentation for Web UI, MySQL 9.7 GR, and L7 GR Healthchecks (`#656`-`#664`)
- **Timestamp / Issue / Branch**: `2026-12-01T15:43Z` | Issues `#656`, `#658`, `#660`, `#662`, `#664` | `docs/issue-664-fr-innodb-guide-logbook`
- **Request**: Author complete French documentation covering the Go Web UI (`./mdb ui`), MySQL 9.7 Group Replication (`innodb97`), and Layer-7 GR HAProxy healthchecks with strict ASD-STF100 compliance and FR/EN portal isolation.
- **Changes**: Added `docs/04-explications/architecture-webui-et-healthchecks-gr.md`, `docs/02-guides-pratiques/exploitation/administrer-clusters-avec-webui.md`, and `docs/01-tutoriels/04-lab-webui-et-mysql97-gr.md`; updated `docs/02-guides-pratiques/deploiement/deployer-standalone-et-clusters.md`, `docs/index_fr.md`, `mkdocs.fr.yml`, `documentation/supported_products_fr.md`, and `documentation/innodb_cluster_fr.md` (PRs `#657`, `#659`, `#661`, `#663`, Issue `#664`).
- **Result**: `go test -count=1 ./...` `12/12 OK`, `python -m unittest discover -s tests -v` `98 OK` (`6` skipped), `stf_check.py --mode procedural` `0` errors, `mkdocs build -f mkdocs.fr.yml --strict` exit `0`, `/ponytail-review` PASS (`@verifier-2`, swarm `#108`) across all 5 PRs (each `< 15,000` bytes).

### ACT-188 -- Add Ops & Proxies Panel Frontend & Go Backend (`#632`-`#654`)
- **Timestamp / Issue / Branch**: `2026-12-01T14:34Z` | Issues `#632`-`#654` (even) | `test/issue-654-ops-be-proxies-tests-logbook`
- **Request**: Implement Backup & Restore across all 7 engines, Standard Client Access for all 32 catalog solutions (Proxy & Per-Pod), and All-Proxies Inspector (HAProxy, Traefik, PgPool-II) with native stats preview.
- **Changes**: Added `pkg/webui/assets/{ops_panel.html,ops.css,ops.js}` (`ops-fe`, PRs `#633`, `#635`, `#637`, `#639`, `#641`); added `pkg/webui/{ops_backup.go,ops_access_proxy.go,ops_test.go}` with atomic streaming backups, gzip restore, strict path/symlink validation, 32-env client access, and proxy inspector (`ops-be`, PRs `#643`, `#645`, `#647`, `#649`, `#651`, `#653`, Issue `#654`).
- **Result**: `go test -count=1 ./...` `12/12 OK`, `go test -race` `0` races, `unittest` `98 OK` (`6` skipped), `/ponytail-review` PASS (swarm `#75`, `#80`) across all 12 PRs (each `< 15,000` bytes).

### ACT-187 -- Add MySQL Group Replication Admin Go Backend (`#626`-`#630`)
- **Timestamp / Issue / Branch**: `2026-12-01T14:27Z` | Issues `#626`, `#628`, `#630` | `test/issue-630-gr-admin-be-unit-tests`
- **Request**: Implement all 10 `/api/admin/*` endpoints for MySQL Group Replication telemetry/failover/mode-switch/start/stop (HTTP `409` quorum guard), processlist/kill, schemas, users, and allowlisted `SET GLOBAL` tuning across `innodb` (8.4) and `innodb97` (9.7).
- **Changes**: Added `pkg/webui/{admin_gr.go,admin_server.go,admin_test.go}` via `adminRouteRegistrar` with strict regex validation, `403` system schema/account locks, password scrubbing, and unit tests (PRs `#627`, `#629`, `#631`).
- **Result**: `go test -count=1 ./...` `12/12 OK`, `go test -race` `0` races, `/ponytail-review` PASS (swarm `#72`) across all 3 PRs (each `< 15,000` bytes).

### ACT-186 -- Add All-Database Solutions (32 Envs, 7 Engines) Backend & Control Center Frontend (`#600`-`#624`)
- **Timestamp / Issue / Branch**: `2026-12-01T14:25Z` | Issues `#600`-`#624` (even) | `feat/issue-624-multidb-catalog-js-part3`
- **Request**: Implement 32-solution multi-engine catalog discovery, async lifecycle jobs (`up|stop|restart|down|delete|test`), 7-engine telemetry/query/admin/kill/logs/node-action/switchover APIs, multi-engine `test_db` dataset injection, and the Cyber-Bento Control Center UI.
- **Changes**: Added `pkg/webui/{engine_exec.go,catalog_admin.go,catalog_admin_test.go}` (`multidb-be`, PRs `#601`, `#603`, `#605`, `#607`, `#609`, `#611`, `#613`, `#615`); added `pkg/webui/assets/{catalog_panel.html,catalog.css,catalog.js}` (`multidb-fe`, PRs `#617`, `#619`, `#621`, `#623`, `#625`).
- **Result**: `go test -count=1 ./...` `12/12 OK`, `go test -race` `0` races, `/ponytail-review` PASS (swarm `#66`, `#70`) across all 13 PRs (each `< 15,000` bytes).

### ACT-185 -- Add MySQL Group Replication Admin Frontend Panel (`#590`-`#598`)
- **Timestamp / Issue / Branch**: `2026-12-01T14:16Z` | Issues `#590`, `#592`, `#594`, `#596`, `#598` | `feat/issue-598-gr-admin-css-polish`
- **Request**: Implement the 5-tab MySQL Group Replication Complete Administration frontend (`admin_panel.html`, `admin.css`, `admin.js`) supporting `innodb` (8.4) and `innodb97` (9.7) with quorum-loss guard, zero `innerHTML`, and Cyber-Bento styling.
- **Changes**: Added `pkg/webui/assets/admin_panel.html` (PR `#591`), `pkg/webui/assets/admin.js` across 3 atomic PRs covering core/confirm guard, GR Cluster/Processlist/Schemas, Users/Variables/Live Tuning/FR i18n (PRs `#593`, `#595`, `#597`), and `pkg/webui/assets/admin.css` + Live Tune select polish (Issue `#598`).
- **Result**: `go test -count=1 ./...` `12/12 OK`, `unittest` `98 OK` (`6` skipped), `/ponytail-review` PASS (swarm `#56`) across all 5 PRs (each `< 15,000` bytes).

### ACT-184 -- Add Core Localhost Web UI Backend (`mdb ui`) & Cyber-Bento Frontend (`#572`-`#588`)
- **Timestamp / Issue / Branch**: `2026-12-01T14:14Z` | Issues `#572`, `#574`, `#576`, `#578`, `#580`, `#582`, `#584`, `#586`, `#588` | `feat/issue-588-webui-sql-datasets-ui`
- **Request**: Implement localhost (`127.0.0.1`) Go `html/template` Web UI (`mdb ui`) with HAProxy/GR telemetry, per-node SQL workbench, async `test_db` injector, and Archetype #5 Cyber-Bento UI shell.
- **Changes**: Added `pkg/webui/{embed.go,server.go,status.go,query.go,datasets.go}` + `cmd/mdb/commands_ui.go` + unit tests (PRs `#573`, `#575`, `#577`, `#579`, `#581`); added `pkg/webui/assets/{index.html,styles.css,app.js}` with Help toggle, EN/FR switch, `window.MDB`, SQL workbench, and dataset injector (PRs `#583`, `#585`, `#587`, `#589`).
- **Result**: `go test -count=1 ./...` `12/12 OK`, `go test -race` `0` races, `/ponytail-review` PASS (swarm `#56`, `#58`) across all 9 PRs (each `< 15,000` bytes).

### ACT-183 -- Add MySQL 9.7 Group Replication (`innodb97`) Topology, CLI & Test Support (`#564`, `#566`, `#568`, `#570`)
- **Timestamp / Issue / Branch**: `2026-12-01T14:02Z` | Issues `#564`, `#566`, `#568`, `#570` | `feat/issue-570-innodb97-makefile-tls-tests`
- **Request**: Add full MySQL 9.7 Group Replication (`innodb97`) high-availability support across Compose, HAProxy, Go catalog/PKI/dbclient/topology/CLI, Makefile wrappers, TLS generation, and automated tests across 4 atomic sub-15K PRs.
- **Changes**: Added `docker-compose-innodb97-cluster.yml` (`10.12.0.0/24`, `:4911-4913`, `:6946-6947`, `:8410`), `conf/haproxy-innodb97.cfg`, `conf/innodb97-cluster/node{1,2,3}.cnf`, and parameterized `conf/innodb-cluster/setup_cluster.sh` (PR `#565`); registered `innodb97` in `pkg/catalog`, `pkg/pki` (`ssl/innodb97`), and `pkg/dbclient` (PR `#567`); wired `pkg/topology` and `cmd/mdb` commands (PR `#569`); added `Makefile` wrappers, `--force` TLS cert support in `scripts/gen_ssl_innodb.sh`, and `innodb97` support in `tests/test_innodb_cluster.sh` (Issue `#570`).
- **Result**: `haproxy -c -f` exit `0`, zero subnet/port collisions, `go test ./...` `11/11 OK`, `unittest` `98 OK` (`6` skipped), `/ponytail-review` PASS across all 4 sequential PRs (each `< 15,000` bytes).

### ACT-182 -- Harden HAProxy InnoDB Stats Socket/Healthcheck & Update `test_db` Submodule (`#562`)
- **Timestamp / Issue / Branch**: `2026-12-01T13:45Z` | Issue `#562` | `fix/issue-562-haproxy-stats-test-db`
- **Request**: Diagnose Windows `http://127.0.0.1:8407/` timeout on `haproxy_innodb`, harden HAProxy InnoDB stats/healthcheck, update `test_db` submodule to `origin/master` (`86b3a0f`), and record `RCA-146`.
- **Changes**: Added `stats socket /tmp/haproxy.sock mode 660 level user` and HTTP timeouts (`timeout http-request 10s`, `timeout http-keep-alive 10s`) in `conf/haproxy-innodb.cfg`; added `socat` CSV stats `healthcheck` to `haproxy_innodb` in `docker-compose-innodb-cluster.yml`; updated `test_db` submodule `6b2a9143` -> `86b3a0f`; excluded external `test_db` submodule from `ROOT.rglob("*.md")` scan in `tests/test_diataxis_documentation.py`; logged `RCA-146`.
- **Result**: `haproxy -c -f` exit `0`, `docker compose config -q` exit `0`, `socat` HTML/CSV `200 OK` via Windows `docker.cmd`, `go test ./...` `11/11 OK`, `unittest` `98 OK` (`6` skipped), `/ponytail-review` PASS, diff `< 7,000` chars (`< 15,000`).

### ACT-181 -- Add Executable Tutorial, How-To, Mermaid & STF Doc Tests (`#560`)
- **Timestamp / Issue / Branch**: `2026-11-24T02:02Z` | Issue `#560` | `test/issue-560-docs-executable-suite`
- **Request**: Add executable doc validation for EN/FR tutorials, STF100/STE100 guides, Mermaid/ASCII hygiene, and FR/EN MkDocs isolation inside `tests/test_diataxis_documentation.py`.
- **Changes**: Added `_load_mkdocs_yaml`, `_iter_fenced_blocks`, and `TestDocsExecutableAndI18n` in `tests/test_diataxis_documentation.py` (verifying FR/EN Diataxis + STF100 + MkDocs split, 0 ASCII box diagrams, column-0 Mermaid, `docker-compose*.yml` YAML, `bash -n`, `make -n`, and `./mdb --help`/`catalog --json`; executed by both `ci.yml` and `docs-ci.yml`).
- **Result**: `unittest` `98 OK` (`6` live DB skipped), WSL Linux `make -n`/`bash -n`/`go run` `11/11 OK`, `go test ./...` `11/11 OK`, `diataxis_check.py`/`diataxis_check_fr.py`/`stf_check.py` `0` errors / `0` warnings, EN+FR `mkdocs build --strict` exit `0`, `audit_helpers.py` PASS (`19/19` `mmdc`).

### ACT-180 -- Add French ASD-STF100 Procedural How-To Guides (`#558`)
- **Timestamp / Issue / Branch**: `2026-11-24T01:55Z` | Issue `#558` | `docs/issue-558-french-stf100-guides`
- **Request**: Add French ASD-STF100 procedural guides (`docs/02-guides-pratiques/`) and `docs/04-explications/index.md`, and wire them into `docs/index_fr.md`, `docs/01-tutoriels/`, `mkdocs.yml`, and `mkdocs.fr.yml`.
- **Changes**: Added 5 STF100 pages under `docs/02-guides-pratiques/` (`./mdb backup galera`, `make emergency-galera NODE=1`, non-overlapping HA cluster examples) plus `docs/04-explications/index.md` (`04-explications/` excluded from EN `mkdocs.yml`), and wired navigation.
- **Result**: `diataxis_check_fr.py docs --strict --check-stf` `0` errors / `0` warnings, `stf_check.py --mode procedural` `0` errors / `0` warnings, `diataxis_check.py` `0` errors, `mkdocs build --strict` EN/FR OK, `audit_helpers.py` PASS, `unittest` `95 OK`.

### ACT-179 -- Add French Diátaxis Portal, Tutorials & Hook Fallbacks (`#556`)
- **Timestamp / Issue / Branch**: `2026-11-24T01:26Z` | Issue `#556` | `docs/issue-556-french-diataxis-stf100`
- **Request**: Create French Diátaxis portal (`docs/index_fr.md`), guided tutorials (`docs/01-tutoriels/`), and French historical hook fallbacks in `scripts/mkdocs_hooks.py`, and wire them into `mkdocs.fr.yml`.
- **Changes**: Added `docs/index_fr.md` and 4 tutorial pages under `docs/01-tutoriels/`, updated `scripts/mkdocs_hooks.py` for FR historical tag fallbacks, and updated `mkdocs.fr.yml`.
- **Result**: `diataxis_check.py --strict --check-ste --lang en` `0` errors, `mkdocs build --strict` EN/FR OK, `audit_helpers.py` PASS (`19/19` `mmdc`), `unittest` `95 OK`.

### ACT-178 -- Add `mkdocs.fr.yml`, Versioned FR Builder & Bilingual Tests (`#554`)
- **Timestamp / Issue / Branch**: `2026-11-24T00:58Z` | Issue `#554` | `docs/issue-554-mkdocs-fr-versioned`
- **Request**: Add 100% French `mkdocs.fr.yml`, build `<ver>/fr/` alongside `<ver>/` in `build_versioned_docs.py`, and add EN/FR E2E tests (respecting `IMP-008` OAuth workflow scope).
- **Changes**: Added `mkdocs.fr.yml`, updated `scripts/build_versioned_docs.py` and `tests/test_mkdocs_publishing.py`, and logged `APP-034`.
- **Result**: `mkdocs build --strict` (EN + FR) OK, `audit_helpers.py` PASS (`0` `language_mix`, `alternate_valid=True`), `unittest` `95 OK`.

### ACT-177 -- Isolate English `mkdocs.yml` & Make `mkdocs_hooks.py` Language-Aware (`#552`)
- **Timestamp / Issue / Branch**: `2026-11-24T00:48Z` | Issue `#552` | `docs/issue-552-mkdocs-en-split`
- **Request**: Keep `mkdocs.yml` 100% EN (`exclude_docs`, `extra.alternate`) and make `scripts/mkdocs_hooks.py` language-aware.
- **Changes**: Updated `mkdocs.yml`, `scripts/mkdocs_hooks.py`, and logged `RCA-145`.
- **Result**: `audit_helpers.py` (`language_mix=0`), `unittest` `95 OK`, and `mkdocs build --strict` exit `0`.

### ACT-176 -- Convert PostgreSQL Diagrams to Mermaid & Align Cluster Docs (`#550`)
- **Timestamp / Issue / Branch**: `2026-11-24T00:30Z` | Issue `#550` | `docs/issue-550-diataxis-i18n-mermaid`
- **Request**: Convert Unicode box diagrams to Mermaid, fix broken Patroni Mermaid syntax, align stale InnoDB/PgPool versions, and clean README tree links (`< 15K` PR 1 of multi-PR Diataxis i18n series).
- **Changes**: Updated `documentation/postgresql_support*.md` (Mermaid), `documentation/patroni_cluster.md` (quoted labels), `documentation/innodb_cluster*.md` (`mysql:8.4`, dropped removed `transaction-write-set-extraction`), `documentation/pgpool_cluster.md` (`4.4.3`), `README*.md`, and logged `RCA-144`.
- **Result**: PR `#551`; `audit_helpers.py` (`18` Mermaid blocks, `0` ASCII, `0` `mmdc` failures), `unittest`, `go test`, and `mkdocs build --strict` verified.

### ACT-175 -- Record Phase 19 Milestone, IONOS SFTP Check & Cleanup (`#548`)
- **Timestamp / Issue / Branch**: `2026-11-23T21:31Z` | Issue `#548` | `docs/issue-548-phase19-governance`
- **Request**: Verify IONOS SFTP artifacts, remove `.worktrees/*`, add `Phase 19`, and log `RCA-143`/`APP-033`.
- **Changes**: Added `Phase 19` + `ACT-175`, logged `RCA-143`/`APP-033`, and pruned `.worktrees/*`.
- **Result**: SFTP confirmed `.htaccess`, `versions.json`, `main`, `v2.3.0..v2.6.4` on IONOS; `unittest` `95` OK.

### ACT-174 -- Add Docs-as-Code CI & Versioned IONOS Publish Workflows (`#542`)
- **Timestamp / Issue / Branch**: `2026-11-23T21:14Z` | Issue `#542` | `ci/issue-542-docs-workflows`
- **Request**: Add SHA-pinned `.github/workflows/docs-ci.yml` and `docs-publish.yml` plus workflow governance tests in `tests/test_mkdocs_publishing.py`.
- **Changes**: Added `docs-ci.yml` (`40` lines), `docs-publish.yml` (`133` lines), and `test_docs_ci_and_publish_workflows` (`33` lines).
- **Result**: `unittest` `95` OK on Python 3.11 (`skipped=7`), system 3.14, and venv (`skipped=6`), `mkdocs build --strict` OK, `/ponytail-review` `APPROVE`, diff `< 14,000` B.

### ACT-173 -- Fix Python 3.11 F-String Compatibility in `mkdocs_hooks.py` (`#545`)
- **Timestamp / Issue / Branch**: `2026-11-23T21:00Z` | Issue `#545` | `fix/issue-545-py311-hooks`
- **Request**: Fix Python 3.11 CI `SyntaxError` on PEP 701 f-string backslash in `scripts/mkdocs_hooks.py:57` exposed by PR `#544` (`CI/CD Pipeline`).
- **Changes**: Extracted `_QUOTE_PFX_RE` outside f-string in `convert_github_alerts()`, unnested f-string in `_rw()`, and logged `RCA-142`.
- **Result**: `unittest` `94` OK (system, `skipped=7`) + `7/7` OK (venv `test_mkdocs_publishing`), diff `< 5,000` B.

### ACT-172 -- Add MkDocs Hooks & Multi-Version Builder Test Suite (`#539`)
- **Timestamp / Issue / Branch**: `2026-11-23T20:57Z` | Issue `#539` | `test/issue-539-mkdocs-publishing`
- **Request**: Add `tests/test_mkdocs_publishing.py` (`unittest` + bare-CI fallback) covering `mkdocs.yml`, `mkdocs_hooks.py`, `build_versioned_docs.py`, and live E2E build.
- **Changes**: Added `tests/test_mkdocs_publishing.py` (`188` lines).
- **Result**: `unittest` `94` OK (6 skipped) on system + venv Python (live E2E unskipped in venv), bare CI `7` OK (1 skipped), `/ponytail-review` `APPROVE`, diff `< 14,000` B.

### ACT-171 -- Add Diataxis 4-Quadrant, Cross-Link & STE Test Suite (`#538`)
- **Timestamp / Issue / Branch**: `2026-11-23T20:45Z` | Issue `#538` | `test/issue-538-diataxis-suite`
- **Request**: Add `tests/test_diataxis_documentation.py` (`unittest` + bare-CI YAML fallback) checking quadrants, links, genre rules, STE, `mkdocs.yml`, and READMEs.
- **Changes**: Added `tests/test_diataxis_documentation.py` (`225` lines).
- **Result**: `unittest` `87` OK (6 skipped) on system + venv Python, bare `yaml=None` `8/8` OK, `/ponytail-review` `APPROVE`, diff `< 14,000` B.

### ACT-170 -- Add Diataxis Portal Index and README Portal Links (`#535`)
- **Timestamp / Issue / Branch**: `2026-11-23T20:25Z` | Issue `#535` | `docs/issue-535-diataxis-portal`
- **Request**: Add `docs/index.md` portal landing page and link the live Diataxis portal (`multi-db-docker-env.lightpath.fr`) from `README.md` and `README_fr.md` with 0 STE errors.
- **Changes**: Added `docs/index.md` and updated `README.md` and `README_fr.md` with Docs badges and Diataxis links.
- **Result**: `diataxis_check.py --strict --check-ste` (`0` errors, `22` files), `mkdocs build --strict` (`52` pages OK), `unittest` 79 OK, `/ponytail-review` `APPROVE`, diff `< 11,500` B.

### ACT-169 -- Add Multi-Version MkDocs Material Builder for IONOS (`#531`)
- **Timestamp / Issue / Branch**: `2026-11-23T20:23Z` | Issue `#531` | `feat/issue-531-versioned-docs-builder`
- **Request**: Add `scripts/build_versioned_docs.py` building `main` + semver tags `>= v2.3.0`, `versions.json`, `.htaccess`, redirects, and zip/secret guards.
- **Changes**: Added `scripts/build_versioned_docs.py` (`211` lines).
- **Result**: Multi-version build (`main`, `v2.6.4`, `v2.3.0`) OK; security guards OK; `unittest` 79 OK; `/ponytail-review` `APPROVE`; diff `< 14,000` B.

### ACT-168 -- Add Diataxis Sandbox Tutorials & Environment TLS Matrix (`#534`)
- **Timestamp / Issue / Branch**: `2026-11-23T20:17Z` | Issue `#534` | `docs/issue-534-diataxis-tutorials`
- **Request**: Add 3 `01-tutorials/` labs (`01-local-sandbox-setup.md`, `02-first-ha-failover-lab.md`, `03-postgres-multimaster-lab.md`) + `03-reference/configuration/environment-and-tls-matrix.md` and update indexes.
- **Changes**: Added all 4 pages (with `"HEALTHY"` casing fix in `03-postgres-multimaster-lab.md`) and updated `01-tutorials/index.md` + `03-reference/index.md`.
- **Result**: 0 STE errors (`ste_check.py`), `unittest` 79 OK (6 skipped) on system + venv Python, `/ponytail-review` `APPROVE`, diff `< 13,000` B.

### ACT-167 -- Add MkDocs Material Build Hooks for Virtual Docs & Link Rewriting (`#528`)
- **Timestamp / Issue / Branch**: `2026-11-23T20:16Z` | Issue `#528` | `feat/issue-528-mkdocs-hooks`
- **Request**: Add lazy-imported `scripts/mkdocs_hooks.py` for virtual docs, `documentation/*.md` injection, GFM slugs/alerts, link rewriting, and nav pruning.
- **Changes**: Added `scripts/mkdocs_hooks.py` (`237` lines).
- **Result**: Bare import OK; `mkdocs build --strict` (47 pages) + `v2.3.0..v2.6.4` builds OK; `unittest` 79 OK; `/ponytail-review` `APPROVE`; diff `< 14,000` B.

### ACT-166 -- Add Diataxis Explanation Architecture Overview, ADRs & Deep Dive (`#532`)
- **Timestamp / Issue / Branch**: `2026-11-23T20:08Z` | Issue `#532` | `docs/issue-532-diataxis-explanation`
- **Request**: Add 4 `04-explanation/` pages (`global-topology-and-routing.md`, `adr-001`, `adr-002`, `quorum-replication-and-tls.md`) matching `mkdocs.yml` paths and wire links.
- **Changes**: Added the 4 Explanation pages (with `26` file count fix in `adr-002`) and updated `04-explanation/index.md` + 4 How-To Explanation links.
- **Result**: 0 STE errors (`ste_check.py`), `unittest` 79 OK (6 skipped) on system + venv Python, `/ponytail-review` `APPROVE`, diff `< 14,000` B.

### ACT-165 -- Add Diataxis Reference Architecture, CLI & Error Matrices (`#529`)
- **Timestamp / Issue / Branch**: `2026-11-23T20:01Z` | Issue `#529` | `docs/issue-529-diataxis-reference`
- **Request**: Add 3 Diataxis Reference pages (`topology-and-port-matrix.md`, `mdb-cli-and-makefile-reference.md`, `error-and-alert-matrix.md`) and wire links from `03-reference/index.md` and `02-how-to-guides/`.
- **Changes**: Added the 3 Reference specs and updated `docs/03-reference/index.md` + 4 How-To guide Reference footers.
- **Result**: 0 STE errors (`ste_check.py`), `unittest` 79 OK (6 skipped) on system + venv Python, `/ponytail-review` `APPROVE`, diff `< 14,000` B.

### ACT-164 -- Add MkDocs Material Config, Docs-as-Code Linters & Portal Assets (`#524`)
- **Timestamp / Issue / Branch**: `2026-11-23T19:54Z` | Issue `#524` | `feat/issue-524-mkdocs-config`
- **Request**: Configure 5 IONOS GitHub Secrets and add `mkdocs.yml`, `requirements-docs.txt`, `.vale.ini`, `.markdownlint.json`, `.gitignore`, KaTeX/CSS, and SVGs.
- **Changes**: Added PR 1 config/assets (`#524`), fixed KaTeX load order (`RCA-141`), and provisioned 5 `IONOS_*` GitHub Secrets.
- **Result**: `unittest` 79 OK (6 skipped) on system + venv Python, `/ponytail-review` `APPROVE`, diff `< 14,500` B.

### ACT-163 -- Add Diataxis Quadrant Indexes and 4 STE How-To Guides (`#525`)
- **Timestamp / Issue / Branch**: `2026-11-23T19:52Z` | Issue `#525` | `docs/issue-525-diataxis-guides`
- **Request**: Add 4 Diataxis quadrant `index.md` stubs and 4 ASD-STE100 How-To guides (`03-reference/*` split to PR 4b).
- **Changes**: Added `docs/0{1-tutorials,2-how-to-guides,3-reference,4-explanation}/index.md`, 4 `docs/02-how-to-guides/*/*.md` guides, and `RCA-140`.
- **Result**: 0 STE errors (`ste_check.py`), `unittest` 79 OK (6 skipped), `/ponytail-review` `APPROVE`, diff `< 14,500` B.

### ACT-162 -- Prepare Release `v2.6.4` TDE Documentation Parity (`#522`)
- **Timestamp / Issue / Branch**: `2026-11-23T19:07Z` | Issue `#522` | `chore/issue-522-release-v2-6-4`
- **Request**: Synchronize `v2.6.4` release metadata across `VERSION`, `cmd/mdb/main.go`, `cmd/mdb/main_test.go`, `README.md`, `README_fr.md`, `ROADMAP.md`, prepend `2.6.4 2026-11-23` to `Changelog` (`<= 600` lines FIFO), and record Phase 18.
- **Changes**: Bumped `2.6.3` -> `2.6.4` in `VERSION`, Go CLI/tests, EN/FR READMEs, and `ROADMAP.md`; linked `tde_encryption*.md` in READMEs; prepended ordered `2.6.4 2026-11-23` notes to `Changelog`; recorded Phase 18 milestone.
- **Result**: Verified `python3 scripts/release_notes.py --tag v2.6.4 --check`, `go run ./cmd/mdb --version`, Windows + WSL `unittest`, `test_config.sh`, `go test`, `./mdb lint`, and diff `< 14,800` B.

### ACT-161 -- Add TDE Matrix to `supported_products_fr.md`, PG Multi-Master Notes & RCA Entries (`#520`)
- **Timestamp / Issue / Branch**: `2026-11-23T19:03Z` | Issue `#520` | `docs/issue-520-tde-matrices-fr-and-pg`
- **Request**: Complete Part 2 of TDE cross-linking: add `TDE` column to `documentation/supported_products_fr.md`, add TDE note to `documentation/pg_multimaster.md` and `pg_multimaster_fr.md`, and add `APP-032`/`IDEA-015` to `docs/RCA_REGISTER.md` (`< 14,800` B).
- **Changes**: Updated `documentation/supported_products_fr.md`, `documentation/pg_multimaster.md`, `documentation/pg_multimaster_fr.md`, and logged `APP-032`/`IDEA-015` in `docs/RCA_REGISTER.md`.
- **Result**: Verified 0 STE errors (`ste_check.py --mode procedural --no-vocab`), Windows + WSL `unittest`, `test_config.sh`, `go test`, `./mdb lint`, and diff `< 14,800` B.

### ACT-160 -- Add TDE Matrix to `supported_products.md`, TLS Layer Note & Index Links (`#518`)
- **Timestamp / Issue / Branch**: `2026-11-23T18:59Z` | Issue `#518` | `docs/issue-518-tde-matrices-and-index`
- **Request**: Add `TDE` column to `documentation/supported_products.md`, add transport-vs-TDE section to `documentation/tls_setup.md`, and register `tde_encryption*.md` in `documentation/INDEX.md` and `INDEX_fr.md` (`supported_products_fr.md`, `pg_multimaster*.md`, and `RCA_REGISTER.md` follow in the next atomic PR to keep diff `< 14,800` B).
- **Changes**: Updated `documentation/supported_products.md`, `documentation/tls_setup.md`, `documentation/INDEX.md`, and `documentation/INDEX_fr.md`.
- **Result**: Verified 0 STE errors (`ste_check.py --no-vocab`), Windows + WSL `unittest`, `test_config.sh`, `go test`, `./mdb lint`, and diff `< 14,800` B.

### ACT-159 -- Add Bilingual TDE and Data-at-Rest Encryption Reference Guides (`#516`)
- **Timestamp / Issue / Branch**: `2026-11-23T18:52Z` | Issue `#516` | `docs/issue-516-tde-encryption-guide`
- **Request**: Author EN/FR TDE and data-at-rest guides covering layers, MySQL, MariaDB, Percona, PostgreSQL (`pg_tde` 2.1, Distributed SQL), and MongoDB with 0 STE errors and register them in `tests/test_docs_hygiene.py`.
- **Changes**: Created `documentation/tde_encryption.md` and `documentation/tde_encryption_fr.md` and registered both in `MIXED_STE_DOCS` inside `tests/test_docs_hygiene.py`.
- **Result**: Verified 0 STE errors (`ste_check.py --mode mixed --no-vocab`), Windows + WSL `unittest`, `test_config.sh`, `go test`, `./mdb lint`, and diff `< 14,800` B.

### ACT-158 -- Prepare Release `v2.6.3` Documentation Audit, STE Parity, and CI Gate (`#514`)
- **Timestamp / Issue / Branch**: `2026-11-23T00:34Z` | Issue `#514` | `chore/issue-514-release-v2-6-3`
- **Request**: Synchronize `v2.6.3` release metadata across `VERSION`, `cmd/mdb/main.go`, `cmd/mdb/main_test.go`, `README.md`, `README_fr.md`, `ROADMAP.md`, prepend `2.6.3 2026-11-22` to `Changelog` (`<= 600` lines FIFO), and finalize Phase 17 registers.
- **Changes**: Bumped `2.6.2` -> `2.6.3` in `VERSION`, Go CLI/tests, EN/FR READMEs, and `ROADMAP.md`; prepended ordered `2.6.3 2026-11-22` notes to `Changelog`; recorded Phase 17 milestone and `RCA-139`.
- **Result**: Verified `python3 scripts/release_notes.py --tag v2.6.3 --check`, `go run ./cmd/mdb --version`, Windows + WSL `unittest` (79 OK, 6 live-DB skipped), `go test`, `test_config.sh`, `./mdb lint`, diff `< 14,800` B.

### ACT-157 -- Add Automated Documentation Hygiene Gate and CI Step (`#512`)
- **Timestamp / Issue / Branch**: `2026-11-23T00:28Z` | Issue `#512` | `ci/issue-512-docs-hygiene-gate`
- **Request**: Implement stdlib `tests/test_docs_hygiene.py` (links, GFM anchors, `file:///`, `Makefile` targets, root duplicate rules, `CAUTION`/`ATTENTION` warnings, and STE structural rules) and add `python3 -W error::ResourceWarning -m unittest discover -s tests -v` to `.github/workflows/ci.yml`.
- **Changes**: Created `tests/test_docs_hygiene.py` covering 6 deterministic doc gates across tracked `.md` and 21 cleaned docs, and added Python unittest CI step in `.github/workflows/ci.yml`; logged `RCA-138`.
- **Result**: Verified Windows + WSL `unittest` (including all 6 `TestDocsHygiene` checks passing non-skipped), `go test`, `test_config.sh`, `./mdb lint`, diff `< 14,800` B.

### ACT-156 -- Align `pg_multimaster_fr.md` Part 3 (YT Cluster and `v2.6.0`) with ASD-STE100 (`#510`)
- **Timestamp / Issue / Branch**: `2026-11-23T00:22Z` | Issue `#510` | `docs/issue-510-pg-multimaster-fr-part3`
- **Request**: Bring `YT Cluster 1.21.3` and `Piles durcies` (`v2.6.0`) in `documentation/pg_multimaster_fr.md` to `0` STE errors and `0` `via`/weak modals.
- **Changes**: Split YT Cluster, RAM caps, HAProxy, and engine bullets into `<= 20`-word French sentences without semicolons or `via`; logged `RCA-137`.
- **Result**: Verified full-file `0 errors, 0 warnings` (`ste_check.py`), Windows + WSL `unittest` (73 OK, 6 skipped), `go test`, `test_config.sh`, `./mdb lint`, diff `< 14,800` B.

### ACT-155 -- Align `pg_multimaster_fr.md` Part 2 (V2 Matrix and PG 18.6) with ASD-STE100 (`#508`)
- **Timestamp / Issue / Branch**: `2026-11-23T00:18Z` | Issue `#508` | `docs/issue-508-pg-multimaster-fr-part2`
- **Request**: Refactor `Matrice etendue V2` + `bench-pg-v2` and `Topologies natives PostgreSQL 18.6` in `documentation/pg_multimaster_fr.md` into `<= 20`-word French STE sentences without semicolons (`YT Cluster` + `v2.6.0` follow in Part 3).
- **Changes**: Split semicolon-chained V2 `T11`-`T18`, `bench-pg-v2`, and PG 18.6 bullets into short active French sentences while preserving every metric and SQLSTATE verbatim; logged `RCA-136`.
- **Result**: Verified 0 STE errors up to `## Pile actif-actif YT Cluster` (`ste_check.py --mode procedural --lang fr --no-vocab`), Windows + WSL `unittest` (73 OK, 6 skipped), `go test`, `test_config.sh`, `./mdb lint`, diff `< 14,800` B.

### ACT-154 -- Align `pg_multimaster_fr.md` Part 1 (Overview & Empirical Limits) with ASD-STE100 (`#506`)
- **Timestamp / Issue / Branch**: `2026-11-23T00:14Z` | Issue `#506` | `docs/issue-506-pg-multimaster-fr-part1`
- **Request**: Refactor `documentation/pg_multimaster_fr.md` overview, V1 takeaways, and Empirical Limits into `<= 20`-word French STE sentences without semicolons and update `v2.5.0` -> `v2.6.2` (V2/PG18 and YT/`v2.6.0` follow in Part 2/3 PRs).
- **Changes**: Updated L3/L30 (`v2.6.2`), shortened L52, and split takeaways and empirical SQLSTATE bullets into <= 20-word sentences without semicolons in `documentation/pg_multimaster_fr.md`; logged `RCA-135`.
- **Result**: Verified 0 STE errors up to `## Matrice` (`ste_check.py --mode procedural --lang fr --no-vocab`), Windows + WSL `unittest` (73 OK, 6 skipped), `go test`, `test_config.sh`, `./mdb lint`, diff `< 14,800` B.

### ACT-153 -- Align `pg_multimaster.md` Part 3 (YT Cluster and `v2.6.0`) with ASD-STE100 (`#504`)
- **Timestamp / Issue / Branch**: `2026-11-23T00:10Z` | Issue `#504` | `docs/issue-504-pg-multimaster-en-part3`
- **Request**: Refactor `YT Cluster 1.21.3` and `Durable Production-Tuned Stacks` (`v2.6.0`) in `documentation/pg_multimaster.md` so the full file achieves `0` STE procedural errors (`ste_check.py --mode procedural --lang en --no-vocab`).
- **Changes**: Split YT Cluster, RAM caps, HAProxy, and engine optimization bullets into `<= 20`-word STE sentences without semicolons or possessives while retaining every port, parameter, and metric verbatim; logged `RCA-134`.
- **Result**: Verified full-file `ste_check.py --mode procedural --lang en --no-vocab documentation/pg_multimaster.md` (`0 errors`), 0 forbidden words, Windows + WSL `unittest` (73 OK, 6 skipped), `go test`, `test_config.sh`, `./mdb lint`, diff `< 14,800` B.

### ACT-152 -- Align `pg_multimaster.md` Part 2 (V2 Matrix and PG 18.6) with ASD-STE100 (`#502`)
- **Timestamp / Issue / Branch**: `2026-11-23T00:06Z` | Issue `#502` | `docs/issue-502-pg-multimaster-en-part2`
- **Request**: Refactor `V2 Extended Matrix (T11-T18)` + `bench-pg-v2` and `PostgreSQL 18.6 Native Stacks` sections of `documentation/pg_multimaster.md` into `<= 20`-word active STE sentences without semicolons (`YT Cluster` + `v2.6.0` follow in Part 3).
- **Changes**: Split semicolon-chained `T11`-`T18`, `bench-pg-v2`, and PG 18.6 bullets into short active sentences while preserving all SQLSTATEs, TPS, and latency metrics verbatim; logged `RCA-133`.
- **Result**: Verified 0 STE errors up to `## YT Cluster` (`ste_check.py --mode procedural --lang en --no-vocab`), Windows + WSL `unittest` (73 OK, 6 skipped), `go test`, `test_config.sh`, `./mdb lint`, diff `< 14,800` B.

### ACT-151 -- Align `pg_multimaster.md` Part 1 (Overview & Empirical Limits) with ASD-STE100 (`#500`)
- **Timestamp / Issue / Branch**: `2026-11-22T23:58Z` | Issue `#500` | `docs/issue-500-pg-multimaster-en-part1`
- **Request**: Refactor `documentation/pg_multimaster.md` overview, V1 takeaways, and Empirical Limits into <= 20-word STE sentences with 0 semicolons and update `v2.5.0` -> `v2.6.2` (V2 matrix, PG18, YT, and `v2.6.0` sections follow in the next atomic PRs to stay `< 14,800` B).
- **Changes**: Split L3, L52, Key Takeaways, and Empirical SQLSTATE Limit bullets into short STE sentences without semicolons or possessives in `documentation/pg_multimaster.md`; logged `RCA-132`.
- **Result**: Verified 0 STE errors across lines 1-106 (`ste_check.py --mode procedural --lang en --no-vocab`), Windows + WSL `unittest` (73 OK, 6 skipped), `go test`, `test_config.sh`, `./mdb lint`, diff `< 14,800` B.

### ACT-150 -- Organize `documentation/INDEX_fr.md` into Four Diataxis Quadrants (`#498`)
- **Timestamp / Issue / Branch**: `2026-11-22T23:53Z` | Issue `#498` | `docs/issue-498-diataxis-index-fr`
- **Request**: Reorganize `documentation/INDEX_fr.md` into the 4 Diataxis quadrants and mark English-only deep guides with `[en anglais]` while preserving STE 0 errors and valid TOC anchors.
- **Changes**: Grouped all links under `Tutoriels & Demarrage Rapide`, `Guides Pratiques`, `Reference`, and `Explication & Architecture` (`U+FE0F`-free) with synced TOC `#anchor` slugs and `[en anglais]` labels in `documentation/INDEX_fr.md`; logged `RCA-131`.
- **Result**: Verified `ste_check.py --mode mixed --lang fr --no-vocab` (0 errors, 0 warnings), 100% valid TOC anchors/links, Windows + WSL `unittest` (73 OK, 6 skipped), `go test`, `test_config.sh`, `./mdb lint`, diff `< 14,800` B.

### ACT-149 -- Organize `documentation/INDEX.md` into Four Diataxis Quadrants (`#496`)
- **Timestamp / Issue / Branch**: `2026-11-22T23:49Z` | Issue `#496` | `docs/issue-496-diataxis-index-en`
- **Request**: Reorganize `documentation/INDEX.md` into Tutorials/Quickstart, How-To Guides, Reference, and Explanation while maintaining STE 0 errors and valid TOC anchors.
- **Changes**: Grouped all links under the 4 Diataxis H2 sections (`U+FE0F`-free) with synced TOC anchors in `documentation/INDEX.md`; logged `RCA-130`.
- **Result**: Verified `ste_check.py --mode mixed --lang en --no-vocab` (0 errors, 0 warnings), 100% valid TOC anchors/links, Windows + WSL `unittest`, `go test`, `test_config.sh`, `./mdb lint`, diff `< 14,800` B.

### ACT-148 -- Replace `INDEX.md` and `INDEX_fr.md` HTML Logo Blocks and Fix STE (`#494`)
- **Timestamp / Issue / Branch**: `2026-11-22T23:45Z` | Issue `#494` | `docs/issue-494-diataxis-index`
- **Request**: Resolve 60-word HTML logo block STE errors in `documentation/INDEX.md` and `documentation/INDEX_fr.md`, clear remaining `-ing` warnings in `INDEX.md`, and note English-only deep guide availability in `INDEX_fr.md` (Diataxis 4-quadrant reorganization split cleanly into the next two sub-15K PRs).
- **Changes**: Converted raw `<p>` HTML logo blocks to Markdown pipe tables in `INDEX.md` and `INDEX_fr.md`, fixed `-ing` wording in `INDEX.md`, and added language note in `INDEX_fr.md`; logged `RCA-129`.
- **Result**: Verified `ste_check.py --mode mixed --no-vocab` (0 errors, 0 warnings on both files), 100% valid TOC anchors and relative links, Windows + WSL `unittest` (73 OK, 6 skipped), `go test`, `test_config.sh`, `./mdb lint`, diff `< 14,800` B.

### ACT-147 -- Align `supported_products_fr.md` with ASD-STE100 (`#492`)
- **Timestamp / Issue / Branch**: `2026-11-22T23:40Z` | Issue `#492` | `docs/issue-492-ste-supported-products-fr`
- **Request**: Bring `documentation/supported_products_fr.md` to 0 STE procedural errors and 0 `via`/forbidden words while preserving the French EOL H2 anchor and verified EOL data.
- **Changes**: Split semicolon-heavy PostgreSQL multi-master bullet into <= 20-word bullets, rewrote EOL intro paragraph to <= 20-word active sentences, and replaced `via` with `(Traefik)` / `avec` in `documentation/supported_products_fr.md`; logged `RCA-128`.
- **Result**: Verified `ste_check.py --mode procedural --lang fr --no-vocab documentation/supported_products_fr.md` (0 errors, 0 warnings), 0 `via`/forbidden words, intact EOL anchor, Windows + WSL `unittest` (73 OK, 6 skipped), `go test`, `test_config.sh`, `./mdb lint`, diff `< 14,800` B.

### ACT-146 -- Align `supported_products.md` with ASD-STE100 (`#490`)
- **Timestamp / Issue / Branch**: `2026-11-22T23:36Z` | Issue `#490` | `docs/issue-490-ste-supported-products`
- **Request**: Bring `documentation/supported_products.md` to 0 STE procedural errors and 0 `via`/forbidden words while preserving existing EOL H2 anchors and verified engine versions (`supported_products_fr.md` split to next atomic PR).
- **Changes**: Split semicolon-heavy PostgreSQL multi-master bullet into <= 20-word list items, rewrote EOL intro paragraph to active short sentences, and replaced `via` with `(Traefik)` / `with` in `documentation/supported_products.md`; logged `RCA-127`.
- **Result**: Verified `ste_check.py --mode procedural --lang en --no-vocab documentation/supported_products.md` (0 errors, 1 warning), 0 `via`/forbidden words, intact `#-decommissioned-versions-end-of-life` anchor, Windows + WSL `unittest` (73 OK, 6 skipped), `go test`, `test_config.sh`, `./mdb lint`, diff `< 14,800` B.

### ACT-145 -- Align `tests.md` and `tests_fr.md` with ASD-STE100 and Section Parity (`#488`)
- **Timestamp / Issue / Branch**: `2026-11-22T23:30Z` | Issue `#488` | `docs/issue-488-ste-tests-parity`
- **Request**: Bring `documentation/tests.md` and `documentation/tests_fr.md` to 0 STE procedural errors and 0 forbidden words (`via`, `ensure`, `e.g.`, `etc.`), and add missing `Rapports de Tests` and `Informations d'Architecture` sections in `tests_fr.md`.
- **Changes**: Removed passive voice (`is correctly signed by`), `via`/`Ensure/Ensures`/`e.g.` and possessives in `tests.md`; added `Rapports de Tests` and `Informations d'Architecture` sections matching `tests.md` and replaced `via`/`etc.`/`S'assure` in `tests_fr.md`; logged `RCA-126`.
- **Result**: Verified `ste_check.py --mode procedural --no-vocab` (0 errors on both EN and FR files), 0 forbidden words, intact `#00-*` anchors, Windows + WSL `unittest` (73 OK, 6 skipped), `go test`, `test_config.sh`, `./mdb lint`, diff `< 14,800` B.

### ACT-144 -- Align `scripts.md` and `architecture.md` with ASD-STE100 and Cluster Cross-Links (`#486`)
- **Timestamp / Issue / Branch**: `2026-11-22T23:24Z` | Issue `#486` | `docs/issue-486-ste-scripts-architecture`
- **Request**: Bring `documentation/scripts.md` (procedural mode) and `documentation/architecture.md` (mixed mode) to 0 STE errors and 0 forbidden words (`via`, `ensure`, `perform`, `e.g.`), linking shared TLS and PostgreSQL HA guides.
- **Changes**: Removed semicolons, `e.g.`, `via`, `Performs`, and passive constructions (`are automatically used by`, `have been`), added imperative caution text for `restore_physical.sh` in `scripts.md`, and added Section 6 cross-linking `tls_setup.md`, `patroni_cluster.md`, `pgpool_cluster.md`, and `pg_multimaster.md` in `architecture.md`; logged `RCA-125`.
- **Result**: Verified `ste_check.py` (0 errors on both files), 0 forbidden words, Windows + WSL `unittest` (73 OK, 6 skipped), `go test`, `test_config.sh`, `./mdb lint`, diff `< 14,800` B.

### ACT-143 -- Align Replication and TLS Guides with ASD-STE100 (`#484`)
- **Timestamp / Issue / Branch**: `2026-11-22T23:21Z` | Issue `#484` | `docs/issue-484-ste-repli-tls-scripts`
- **Request**: Bring `replication_setup.md`, `replication_ssl.md`, and `tls_setup.md` to 0 STE procedural errors and 0 forbidden words (`via`, `ensure`, `perform`), linking shared design context to `architecture.md` and `tls_setup.md`.
- **Changes**: Rewrote >20-word sentences, removed `e.g.` and passive voice (`are performed`, `can be encrypted`, `is encrypted by`, `can be enabled`), removed `via`/`ensure`, and cross-linked `architecture.md`/`tls_setup.md` across all 3 files; logged `RCA-124`.
- **Result**: Verified `ste_check.py --mode procedural --lang en --no-vocab` (0 errors on all 3 files), 0 forbidden words, Windows + WSL `unittest` (73 OK, 6 skipped), `go test`, `test_config.sh`, `./mdb lint`, diff `< 14,800` B.

### ACT-142 -- Align Patroni, PgPool-II, and Galera Runbooks with ASD-STE100 (`#482`)
- **Timestamp / Issue / Branch**: `2026-11-22T23:15Z` | Issue `#482` | `docs/issue-482-ste-cluster-runbooks`
- **Request**: Bring `patroni_cluster.md`, `pgpool_cluster.md`, and `galera_bootstrap.md` to 0 STE procedural errors and 0 forbidden words (`via`, `ensure`, `perform`), linking shared topology details to `architecture.md`.
- **Changes**: Shortened >20-word sentences, removed semicolons and passive voice (`are required`), replaced `via`/`ensure`/`perform` with active STE phrasing, and added cross-links to `architecture.md` across all 3 files; logged `RCA-123`.
- **Result**: Verified `ste_check.py --mode procedural --lang en --no-vocab` (0 errors on all 3 files), 0 forbidden words, Windows + WSL `unittest` (73 OK, 6 skipped), `go test`, `test_config.sh`, `./mdb lint`, diff `< 14,800` B.

### ACT-141 -- Complete 13-Section French Parity and `ATTENTION` Block in `makefile_fr.md` (`#480`)
- **Timestamp / Issue / Branch**: `2026-11-22T23:09Z` | Issue `#480` | `docs/issue-480-makefile-fr-parity-attention`
- **Request**: Add ASD-STE100 Rule 7.1-7.3 `ATTENTION :` safety block covering `clean-data`/`clean-galera`/`clean-repli` and bring `documentation/makefile_fr.md` to 13-section parity with `documentation/makefile.md` (`0` STE errors).
- **Changes**: Added `ATTENTION :` block and missing Data Injection, Troubleshooting & Logs, Patroni, PgPool-II, InnoDB Cluster, MongoDB ReplicaSet, MySQLTuner, and PG 13-stack sections/targets to `documentation/makefile_fr.md`; logged `RCA-122`.
- **Result**: Verified `ste_check.py --mode procedural --lang fr --no-vocab documentation/makefile_fr.md` (0 errors, 0 warnings), Windows + WSL `unittest` (73 OK, 6 skipped), `go test`, `test_config.sh`, `./mdb lint`, diff `< 14,800` B.

### ACT-140 -- Align `README_fr.md` with STE (0 Errors) and `v2.6.2` (`#478`)
- **Timestamp / Issue / Branch**: `2026-11-22T23:03Z` | Issue `#478` | `docs/issue-478-ste-readme-fr-sync`
- **Request**: Resolve STE procedural violations (`<= 20` words, 0 semicolons, 0 `via`/weak modals) and stale `v2.5.0`/`v2.6.1` tags in `README_fr.md`.
- **Changes**: Converted HTML logo/badge blocks to Markdown, shortened sentences, removed semicolons and `via`, and synced `v2.6.2` in `README_fr.md`; logged `RCA-121`.
- **Result**: Verified `ste_check.py --mode procedural --lang fr --no-vocab README_fr.md` (0 errors, 0 warnings), Windows + WSL `unittest` (73 OK, 6 skipped), `go test`, `test_config.sh`, `./mdb lint`, diff `< 14,800` B.

### ACT-139 -- Add STE `CAUTION` Block to `makefile.md` and Sync `ROADMAP`/`README` Tags (`#476`)
- **Timestamp / Issue / Branch**: `2026-11-22T22:58Z` | Issue `#476` | `docs/issue-476-makefile-caution-and-version-sync`
- **Request**: Replace `**DANGER**` with ASD-STE100 Rule 7.1-7.3 `CAUTION:` block in `documentation/makefile.md`, achieve 0 STE errors/forbidden words in `makefile.md`, sync `ROADMAP.md` and `README.md:215` to `v2.6.2`, and remove `via` in `README_fr.md:148,183,197`.
- **Changes**: Added `CAUTION:` block for `make clean-data`/`clean-galera`/`clean-repli` and fixed STE wording in `documentation/makefile.md`; synced `ROADMAP.md` and `README.md:215` to `v2.6.2`; updated `README_fr.md` `via` prepositions; logged `RCA-120`.
- **Result**: Verified `ste_check.py --mode procedural --lang en --no-vocab documentation/makefile.md ROADMAP.md README.md` (0 errors), Windows + WSL `unittest` (73 OK, 6 skipped), `go test`, `test_config.sh`, `./mdb lint`, and diff `< 14,800` B.

### ACT-138 -- Align `README.md` with ASD-STE100 (0 Errors) (`#474`)
- **Timestamp / Issue / Branch**: `2026-11-22T22:50Z` | Issue `#474` | `docs/issue-474-ste-readme-and-version-sync`
- **Request**: Resolve STE procedural violations (`<= 20` words, 0 semicolons, active voice, 0 `may`/`ensure`/`via`) and version tags in `README.md`.
- **Changes**: Converted logo block to table, shortened sentences, removed semicolons/non-STE terms, synced `v2.6.2` on T3/CLI headings (`PG 13-stack` tag + `ROADMAP.md` split to next PR); logged `RCA-119`.
- **Result**: Verified `ste_check.py --mode procedural --lang en --no-vocab README.md` (0 errors), Windows + WSL `unittest` (73 OK, 6 skipped), `go test`, `test_config.sh`, `./mdb lint`, diff `< 14,800` B.

### ACT-137 -- Remove Unreferenced 6,190-Line `documentation/sourcery_ai_audit.md` (`#472`)
- **Timestamp / Issue / Branch**: `2026-11-22T22:44Z` | Issue `#472` | `docs/issue-472-remove-sourcery-audit-log`
- **Request**: Fix documentation audit finding #8 by deleting the unreferenced 6,190-line (-374 KB) `documentation/sourcery_ai_audit.md` bot log and documenting the single-file deletion exception to the 15K PR diff limit.
- **Changes**: Removed `documentation/sourcery_ai_audit.md` via `git rm` (-6,190 lines, 0 repo links remaining after PR `#471`); logged `APP-031` in `docs/RCA_REGISTER.md`.
- **Result**: Verified 0 dangling references, `non_ascii_added` = 0 in governance, Windows + WSL `-W error::ResourceWarning` `unittest` (73 tests OK, 6 skipped), `go test -count=1 ./...`, `tests/test_config.sh`, and `./mdb lint`.

### ACT-136 -- Repair 9 Broken GFM Anchors and Move `tests*.md` H2 Icons (`#470`)
- **Timestamp / Issue / Branch**: `2026-11-22T22:40Z` | Issue `#470` | `docs/issue-470-fix-gfm-anchors`
- **Request**: Fix all 9 broken GFM anchors (`README.md:128`, `README_fr.md:129`, `architecture.md:128`, `makefile.md:89`, `makefile_fr.md:51`, `INDEX.md:22,23,92`, `INDEX_fr.md:71`), remove raw `<img>` tags from `tests.md`/`tests_fr.md` H2 titles, and drop the `sourcery_ai_audit.md` index link prior to M3 deletion.
- **Changes**: Moved 4 engine icons below H2 headings in `documentation/tests.md` and `tests_fr.md`; stripped `U+FE0F` selectors and removed `sourcery_ai_audit.md` row in `documentation/INDEX.md`; updated all 9 `#anchor` targets to exact GFM slugs; logged `RCA-118`.
- **Result**: Verified 0 broken relative links/anchors, Windows + WSL `-W error::ResourceWarning` `unittest` (73 tests OK, 6 skipped), `go test -count=1 ./...`, `tests/test_config.sh`, `./mdb lint`, and diff `< 14,800` B.

### ACT-135 -- Remove Stale Audit/Plan Docs, Clean `tests/README.md`, and Fix `ACT-001` Link (`#468`)
- **Timestamp / Issue / Branch**: `2026-11-22T22:34Z` | Issue `#468` | `docs/issue-468-fix-stale-docs-and-gfm-anchors`
- **Request**: Fix audit #2/#9 stale file and path items: delete `audit_report.md` and `INTEGRAL_TEST_PLAN.md`, clean `tests/README.md`, and fix `ACT-001` `.agents/rules/` link (9 GFM anchors split to next PR).
- **Changes**: Deleted `documentation/audit_report.md` and `documentation/INTEGRAL_TEST_PLAN.md`; dropped `test_perf_threads.sh` and updated `tests/README.md` for multi-DB suites; fixed `ACT-001` link (`../.agents/AGENTS.md`); logged `RCA-117`.
- **Result**: Verified Windows + WSL `-W error::ResourceWarning` `unittest` (73 tests OK, 6 skipped), `go test -count=1 ./...`, `tests/test_config.sh`, `./mdb lint`, and diff `< 14,800` B.

### ACT-134 -- Fix `.agent/` Links, Nonexistent Targets/Scripts, and Version/CLI Drift (`#466`)
- **Timestamp / Issue / Branch**: `2026-11-22T22:27Z` | Issue `#466` | `docs/issue-466-fix-agent-links-and-rules-drift`
- **Request**: Fix documentation audit findings #1, #3, #4, and #7: replace `file://` local URI links in `.agent/workflows/doc-sync.md`, remove nonexistent targets/scripts in workflows/rules, and align `./mdb` + active DBMS versions in `.agent/rules/` and `AGENTS.md`.
- **Changes**: Rewrote `.agent/workflows/doc-sync.md` links to verified relative `../../` paths; updated `.agent/workflows/maintenance.md` (`make clean-reports`, `./mdb down`), `.agent/workflows/architecture-audit.md`, `.agent/rules/02_architecture.md` (multi-engine catalog, `./mdb doctor`), `.agent/rules/03_execution_rules.md` (`./mdb` primary CLI), and `AGENTS.md` (active LTS/supported versions); logged `RCA-116`.
- **Result**: Verified zero `file://` links, Windows + WSL `-W error::ResourceWarning` `unittest` (73 tests OK, 6 skipped), `go test -count=1 ./...`, `tests/test_config.sh`, `./mdb lint`, and diff `< 14,800` B.

### ACT-133 -- Remove Duplicate Root Rule Files and Align Governance Test Paths (`#464`)
- **Timestamp / Issue / Branch**: `2026-11-22T22:22Z` | Issue `#464` | `docs/issue-464-fix-doc-links-rules-dedup`
- **Request**: Fix documentation audit duplicate-rule finding: remove root `03_execution_rules.md` and `04_best_practices.md` duplicating `.agent/rules/`, and update `tests/test_project_governance_rules.py` to check `.agent/rules/`.
- **Changes**: Removed root `03_execution_rules.md` and `04_best_practices.md`; updated `tests/test_project_governance_rules.py` lines 21-30 to point `exec_rule_md` and `bp_rule_md` to `.agent/rules/`; updated historical `ACT-001` references to avoid dead root links; logged `RCA-115`.
- **Result**: Verified Windows + WSL `-W error::ResourceWarning` `unittest` (73 tests, 6 skipped), `go test -count=1 ./...` (11 packages), `tests/test_config.sh`, `./mdb lint`, and diff `< 14,800` B.

### ACT-132 -- Release `v2.6.2`: PG Audit Hardening, Deduplication & Test Parity (`#462`)
- **Timestamp / Issue / Branch**: `2026-11-22T02:54Z` | Issue `#462` | `chore/issue-462-release-v2.6.2`
- **Request**: Bump project version to `v2.6.2` across `VERSION`, `cmd/mdb/main.go`, `cmd/mdb/main_test.go`, and `Changelog` (`<= 600` lines FIFO), update governance registers, and push tag `v2.6.2` once merged.
- **Changes**: Updated `VERSION`, `cmd/mdb/main.go`, `cmd/mdb/main_test.go`, and `Changelog` (FIFO trimmed oldest `1.0.8`-`1.0.14` entries to keep `<= 600` lines); logged `RCA-114`.
- **Result**: Verified `release_notes.py --tag v2.6.2 --check`, Windows + WSL `-W error::ResourceWarning` `unittest`, `go test -count=1 ./...`, `tests/test_config.sh`, `mdb lint`, and diff `< 14,800` B.

### ACT-131 -- Expand Unit Tests for All Runners, `pb_run`, `reset_ds`, `YT_RETRY_PY` & PG18 (`#460`)
- **Timestamp / Issue / Branch**: `2026-11-22T02:47Z` | Issue `#460` | `test/issue-460-pg-libs-runner-coverage`
- **Request**: Expand `tests/test_pg_libs.py` across `.env`/`BENCH_OUT_DIR` handling on all 6 runners, `pb_run`/`pb_run_opt` crash/sampling-rate detection, `wcnt`/`wait_sub_ready`/`wait_wal_replay` timeouts, bidirectional `reset_ds`/`reset_ds_opt`, missing-file V2 CSV upsert, `YT_RETRY_PY` socket-drop recovery, and PG 18 sysbench/netem wrappers (`#191.16` part 2).
- **Changes**: Added unit tests across `TestBenchPgLib`, `TestBenchPgV2Lib`, `TestBenchPgOptimizedLib`, and `TestBenchPg18Lib` in `tests/test_pg_libs.py`; logged `RCA-113`.
- **Result**: Verified Windows + WSL `-W error::ResourceWarning` `unittest`, `go test -count=1 ./...`, `tests/test_config.sh`, and diff `< 14,800` B.

### ACT-130 -- Expand Static Guard for HAProxy L7/Resolvers & Compose Health Parity (`#458`)
- **Timestamp / Issue / Branch**: `2026-11-22T02:43Z` | Issue `#458` | `test/issue-458-static-haproxy-compose-parity`
- **Request**: Extend `tests/test_repo_static.py` to cover all 5 `scripts/*/haproxy.cfg` L7/resolver rules, Compose HAProxy/`:8404` healthchecks, `yb_node3` & `crdb_node1..3` readiness healthchecks, `15459:8404` on `haproxy_pgedge`, and Citus/YT `DB_ROOT_PASSWORD`-first order (`#191.16` part 1).
- **Changes**: Expanded `test_pg_compose_durable_tunings_and_haproxy_ram_caps` in `tests/test_repo_static.py`; logged `RCA-112`.
- **Result**: Verified Windows + WSL `-W error::ResourceWarning` `unittest`, `go test -count=1 ./...`, `tests/test_config.sh`, and diff `< 14,800` B.

### ACT-129 -- Add HAProxy Docker Resolvers, L7 Checks & Compose Healthchecks (`#456`)
- **Timestamp / Issue / Branch**: `2026-11-22T02:38Z` | Issue `#456` | `fix/issue-456-haproxy-resolvers-compose-health`
- **Request**: Add `resolvers docker` + `init-addr last,libc,none resolvers docker` + `option pgsql-check` across `pg_birep`, `pg18_birep`, `pgedge`, and `yugabyte` `haproxy.cfg` (`#191.12`); add `yb_node3`, `crdb_node1..3`, and all 5 HAProxy `healthcheck`s plus `127.0.0.1:15459:8404` on `haproxy_pgedge` (`#191.18`).
- **Changes**: Updated `scripts/{pg_birep,pg18_birep,pgedge,yugabyte}/haproxy.cfg` and `docker-compose-{yugabyte,cockroach,pgedge,pg-birep,pg18-birep}.yml`; logged `RCA-111`.
- **Result**: Verified `haproxy -c -f` on all 5 configs, `docker compose config -q`, `test_config.sh`, Windows + WSL `-W error::ResourceWarning` `unittest`, `go test -count=1 ./...`, and diff `< 14,800` B.

### ACT-128 -- Parameterize Shared PG 17/18 Bidirectional Setup (`#454`)
- **Timestamp / Issue / Branch**: `2026-11-22T02:25Z` | Issue `#454` | `refactor/issue-454-parameterize-pg-birep`
- **Request**: Deduplicate PG 17 and PG 18 bidirectional logical replication setup scripts via shared `scripts/pg_common/setup_birep.sh` while preserving CLI paths (`#191.20` part 3c).
- **Changes**: Added `scripts/pg_common/setup_birep.sh` backed by `lib.sh` (`wait_pg_nodes`, `esc_conn_val`) and converted `scripts/pg_birep/setup_birep.sh` + `scripts/pg18_birep/setup_pg18_birep.sh` into thin wrappers; logged `RCA-110`.
- **Result**: Verified `bash -n`, mock-docker smoke test, `test_config.sh`, Windows + WSL `-W error::ResourceWarning` `unittest`, `go test -count=1 ./...`, and diff `< 14,800` B.

### ACT-127 -- Parameterize Shared PG 17/18 Logical Replication Setup (`#451`)
- **Timestamp / Issue / Branch**: `2026-11-22T02:22Z` | Issue `#451` | `refactor/issue-451-parameterize-pg-logical`
- **Request**: Deduplicate PG 17 and PG 18 uni-directional logical replication setup scripts via shared `scripts/pg_common/setup_logical.sh` while preserving CLI paths (`#191.20` part 3b).
- **Changes**: Added `scripts/pg_common/setup_logical.sh` using `lib.sh` (`wait_pg_nodes`, `esc_conn_val`) and converted `scripts/pg_logical/setup_pg_logical.sh` + `scripts/pg18_logical/setup_pg18_logical.sh` to thin wrappers; logged `RCA-109`.
- **Result**: Verified `bash -n`, mock-docker smoke test, `test_config.sh`, Windows + WSL `-W error::ResourceWarning` `unittest`, `go test -count=1 ./...`, and diff `< 14,800` B.

### ACT-126 -- Harden `mdb inject`, Client Inference & Markers (`#416`)
- **Timestamp / Issue / Branch**: `2026-11-22T02:18Z` | `#416` | `fix/issue-416-mdb-ops-reliability`
- **Request**: Mock `streamCommand`, bound `runInjectCmd`, fix `mysql_node1`, wire hosts/`DefaultDB`, `shortcut:` & tests.
- **Changes**: `cmd/mdb/*.go`, `{interactive_runner,mysql_docker}.py`, `Changelog`, `RCA-108`.
- **Result**: `go test` 11/11, `go vet`, `mdb lint`, `unittest` 61/67, `release_notes.py` OK.

### ACT-125 -- Extract Shared PG Setup Helpers & Parameterize PG 17/18 Streaming (`#449`)
- **Timestamp / Issue / Branch**: `2026-11-22T02:13Z` | Issue `#449` | `refactor/issue-449-parameterize-pg-setup`
- **Request**: Deduplicate PG 17 and PG 18 physical streaming setup scripts via shared parameterized helpers while preserving existing script entry paths (`#191.20` part 3a).
- **Changes**: Added `scripts/pg_common/lib.sh` (`run_sql`, `wait_pg_nodes`, `esc_conn_val`) and `scripts/pg_common/setup_streaming.sh`; converted `scripts/pg_streaming/setup_pg_streaming.sh` and `scripts/pg18_streaming/setup_pg18_streaming.sh` to thin wrappers; logged `RCA-107`.
- **Result**: Verified `bash -n`, mock-docker smoke test, `test_config.sh`, Windows + WSL `-W error::ResourceWarning` `unittest`, `go test -count=1 ./...`, and diff `< 14,800` B.

### ACT-124 -- Replace Fixed `/tmp/*.out` Test Logs with `mktemp` & `EXIT` Traps (`#447`)
- **Timestamp / Issue / Branch**: `2026-11-22T02:09Z` | Issue `#447` | `fix/issue-447-mktemp-pg-test-logs`
- **Request**: Replace fixed host `/tmp/*.out` paths with `mktemp` + `EXIT` trap cleanup across `tests/test_{pg_birep,bucardo,pg_logical,pg18_logical,pgedge,pg_streaming,pg18_streaming}.sh` (`#191.20` part 2).
- **Changes**: Replaced `/tmp/{lb,lbuc,ll,ll18,ls,pg_sync_stall,pg18_sync_stall}.out` with `mktemp` + `trap 'rm -f ...' EXIT` across all 7 test scripts; logged `RCA-106`.
- **Result**: Verified `bash -n`, `test_config.sh`, Windows + WSL `-W error::ResourceWarning` `unittest`, `go test -count=1 ./...`, and diff `< 14,800` B.

### ACT-123 -- Recover `sub_from_node2` in `test_pg18_birep.sh`, Sync `v25.4` Labels & Citus/YT Auth Order (`#445`)
- **Timestamp / Issue / Branch**: `2026-11-22T02:04Z` | Issue `#445` | `fix/issue-445-birep-sub-mktemp-labels`
- **Request**: Recover and verify `sub_from_node2` worker `= 1` after `9102` and `9201` in `test_pg18_birep.sh` (`#191.10`), use `mktemp` + `trap` in `test_pg18_birep.sh`, update stale `v24.3.0` labels to `v25.4` in `test_cockroach.sh` and `test_pg_extended_matrix.sh` (`#191.20`), and align `DB_ROOT_PASSWORD`-first order in `test_citus.sh` and `test_yt_cluster.sh` (`#191.17`).
- **Changes**: Updated `tests/test_pg18_birep.sh`, `tests/test_cockroach.sh`, `tests/test_citus.sh`, `tests/test_yt_cluster.sh`, and `scripts/test_pg_extended_matrix.sh`; logged `RCA-105`.
- **Result**: Verified `bash -n`, `test_config.sh`, Windows + WSL `-W error::ResourceWarning` `unittest`, `go test -count=1 ./...`, and diff `< 14,800` B.

### ACT-122 -- Harden Setup Creds, Fail on YB/CRDB Quorum Timeout & Fix `test_pgpool`/`test_config` (`#443`)
- **Timestamp / Issue / Branch**: `2026-11-22T01:58Z` | Issue `#443` | `fix/issue-443-setup-quorum-pgpool-tests`
- **Request**: Harden Bucardo/PgPool credential passing and `/root/.bucardorc` mode `600`, fail on CockroachDB/YugabyteDB quorum timeouts, use `mktemp` + `v25.4` in `setup_cockroach.sh`, inspect PgPool network dynamically + `curl --max-time 5`, and avoid `+x` mutations in `tests/test_config.sh`.
- **Changes**: Updated `scripts/bucardo/setup_bucardo.sh`, `scripts/pgpool/setup_replication.sh`, `scripts/cockroach/setup_cockroach.sh`, `scripts/yugabyte/setup_yugabyte.sh`, `tests/test_pgpool.sh`, and `tests/test_config.sh`; logged `RCA-104`.
- **Result**: Verified `bash -n`, `test_config.sh`, Windows + WSL Python `unittest`, `go test -count=1 ./...`, and diff `< 14,800` B.

### ACT-121 -- Deduplicate `mdb` Container and Setup Lookups via Catalog (`#433`)
- **Timestamp / Issue / Branch**: `2026-11-22T00:54Z` | Issue `#433` | `refactor/issue-433-mdb-catalog-ssot-dedup`
- **Request**: Read `defaultContainer` and `mongo8` setup/test metadata from `pkg/catalog`, delegate `resolveEnvContainer` to `client.ResolveContainer`, and delete `pickContainerName`/`resolveContainer` (Slice 4C of `#415` -> `#432` -> `#433`).
- **Changes**: Updated `cmd/mdb/main.go`, `cmd/mdb/commands_ops.go`, `cmd/mdb/commands_lint.go`, `cmd/mdb/main_test.go`, and `RCA-103`.
- **Result**: `go test -count=1 ./...` (`11/11`), `go vet ./...`, `go run ./cmd/mdb lint` (`70` shell scripts + `21` Compose files), `python -W error::ResourceWarning -m unittest discover -s tests -v` (`67` ran: `61` OK, `6` skipped) pass; PR diff `< 15,000` chars.

### ACT-120 -- Bound Standby `pg_basebackup` Retries, Escape `conninfo` & Fix `DB_ROOT_PASSWORD` Order (`#440`)
- **Timestamp / Issue / Branch**: `2026-11-22T01:49Z` | Issue `#440` | `fix/issue-440-standby-retries-creds-precedence`
- **Request**: Escape `primary_conninfo` credentials, move `rm -rf` inside bounded 30-attempt `pg_basebackup` loops, and standardize `${DB_ROOT_PASSWORD:-${PG_LAB_PASSWORD:-pg_poc_ephemeral}}` order.
- **Changes**: Updated `docker-compose-{pg17-baseline,pg-streaming,pg18-streaming,citus,yt-cluster}.yml`, `scripts/citus/setup_citus.sh`, and `scripts/yt_cluster/setup_yt_cluster.sh`; logged `RCA-102`.
- **Result**: Verified `docker compose config -q`, `bash -n`, live `esc_lp`/`esc_guc` conninfo auth, Win/WSL `unittest`, `go test -count=1 ./...`, `tests/test_config.sh`, and diff `< 14,800` B.

### ACT-119 -- Consume Catalog Setup SSOT in Topology & Remove Dead `SysbenchRunner` (`#432`)
- **Timestamp / Issue / Branch**: `2026-11-22T00:44Z` | Issue `#432` | `refactor/issue-432-topology-catalog-bench-cleanup`
- **Request**: Read setup SSOT from `catalog.DefaultCatalog()`, use `client.ResolveContainer` in `pkg/topology`, and delete dead `SysbenchRunner`/`CommandExecutor` code in `pkg/bench` (Slice 4B of `#415` -> `#432` -> `#433`).
- **Changes**: Updated `pkg/topology/topology.go`, `pkg/topology/galera.go`, `pkg/bench/sysbench.go`, `pkg/bench/sysbench_test.go`, and `RCA-101`.
- **Result**: `go test -count=1 ./...` (`11/11`), `go vet ./...`, `go run ./cmd/mdb lint` (`70` shell scripts + `21` Compose files), `python -W error::ResourceWarning -m unittest discover -s tests -v` (`67` ran: `61` OK, `6` skipped) pass; PR diff `< 14,500` chars.

### ACT-118 -- Harden PG 18 `sysbench` Quoting/Drain & Consolidate Shared Helpers (`#437`)
- **Timestamp / Issue / Branch**: `2026-11-22T01:40Z` | Issue `#437` | `fix/issue-437-pg18-lib-drain-dedup`
- **Request**: Consolidate `assert_zero_pg18_containers`, `_ref`, `conv_chk_pg18`, `_drop_sb_sub`, `_tc`, and `run_wan_netem_pg18` in `bench_pg18_lib.py`, rely on `reset_ds` for `pg18-birep` pre-drain/reset, quote PG18 `sysbench` passwords via `PGPASSWORD`, and enforce `wait_sub_ready` + `wait_wal_replay`.
- **Changes**: Updated `scripts/bench_pg18_lib.py`; logged `RCA-100`.
- **Result**: Verified Windows + WSL Python `unittest` (`-W error::ResourceWarning`), `go test -count=1 ./...`, `tests/test_config.sh`, and diff `< 14,800` B.

### ACT-117 -- Consolidate `run_wan_netem`, Quote V2 `sysbench` & Enforce WAL Drain (`#434`)
- **Timestamp / Issue / Branch**: `2026-11-22T01:36Z` | Issue `#434` | `fix/issue-434-v2-pg18-drain-dedup`
- **Request**: Consolidate `run_wan_netem`, `drop_sb_sub`, `ref_sub`, and `assert_zero_containers`; pass V2 sysbench `pw` via `PGPASSWORD` + `shlex.quote` and enforce WAL replay drain + `srsubstate='r'` timeout.
- **Changes**: Added `run_wan_netem` to `bench_pg_lib.py`; updated `bench_pg_opt_workloads.py` and `bench_pg_v2_lib.py`; logged `RCA-099`.
- **Result**: Verified Windows + WSL Python `unittest` (`-W error::ResourceWarning`), `go test -count=1 ./...`, `tests/test_config.sh`, and diff `< 14,800` B.

### ACT-116 -- Add Catalog `SetupArgs`/`SetupEnv`/`DefaultDB` SSOT Fields & Wire `ResolveContainer` in `interactive` (`#415`)
- **Timestamp / Issue / Branch**: `2026-11-22T01:33Z` | Issue `#415` | `refactor/issue-415-catalog-ssot-dead-code`
- **Request**: Consolidate `DefaultDB`, `SetupArgs`, and `SetupEnv` into `pkg/catalog` as SSOT and replace inline `client.PS` resolution in `pkg/interactive/steps.go` with `client.ResolveContainer` (Slice 4A of 3-PR split `#415` -> `#432` -> `#433` to stay `< 15,000` diff bytes).
- **Changes**: Updated `pkg/catalog/catalog.go` (`DefaultDB`, `SetupArgs`, `SetupEnv` fields, `cloneEnv` defensive copies, `mongo8` `SetupArgs`/`SetupEnv`, `DefaultDB: "labdb"` on the 10 PG clusters defaulting `POSTGRES_DB=${PG_DB:-labdb}`), `pkg/catalog/catalog_test.go`, `pkg/interactive/steps.go` (`VerifyEnvironment` via `client.ResolveContainer`), and `RCA-098`.
- **Result**: `go test -count=1 ./...` (`11/11` packages PASS), `go vet ./...` (PASS), `go run ./cmd/mdb lint` (`70` scripts + `21` Compose files PASS), `python -W error::ResourceWarning -m unittest discover -s tests -v` (`67` ran: `61` OK, `6` skipped in `test_lab.py`), and PR diff `< 15,000` bytes.

### ACT-115 -- Drain WAL Replay, Reset Opt Bi-Dir Peers & Quote Sysbench Passwords (`#428`)
- **Timestamp / Issue / Branch**: `2026-11-22T01:28Z` | Issue `#428` | `fix/issue-428-opt-workloads-drain-reset`
- **Request**: Poll `pg_stat_replication` before `_drop_sb_sub` and fail on `srsubstate='r'` timeout, drain/reset `pg-birep`/`pg18-birep` in `reset_ds_opt`, and quote `sysbench` passwords via `PGPASSWORD`.
- **Changes**: Added `wait_wal_replay`, `wait_sub_ready`, and `drop_sb_sub` to `scripts/bench_pg_lib.py` and updated `scripts/bench_pg_opt_workloads.py`; logged `RCA-097`.
- **Result**: Verified Windows + WSL Python `unittest` (`-W error::ResourceWarning`), `go test -count=1 ./...`, `tests/test_config.sh`, and diff `< 14,800` B.

### ACT-114 -- Parameterize Patroni HAProxy Stats Auth & Harden `generate_certs.sh` (`#414`)
- **Timestamp / Issue / Branch**: `2026-11-22T01:24Z` | Issue `#414` | `fix/issue-414-patroni-haproxy-certs`
- **Request**: Replace hardcoded `admin:adminpass` in Patroni HAProxy stats configuration and tests with `HAPROXY_STATS_AUTH`, document it in `.env.example`, and harden variable quoting and `755` directory permissions in `scripts/patroni/generate_certs.sh` with static regression checks.
- **Changes**: Updated `conf/haproxy-patroni.cfg` (`stats auth "$HAPROXY_STATS_AUTH"`), `docker-compose-patroni.yml` (`HAPROXY_STATS_AUTH=${HAPROXY_STATS_AUTH:-admin:adminpass}`), `tests/test_patroni.sh` (`-u "${HAPROXY_STATS_AUTH:-admin:adminpass}"`), and `.env.example` (`# HAPROXY_STATS_AUTH=admin:adminpass`); quoted all `$CERT_DIR`, `$name`, `$cn`, and `$1` references and aligned `chmod 755 "$CERT_DIR"` (`600` on `*.key`/`haproxy.pem`) in `scripts/patroni/generate_certs.sh`; extended `test_patroni_self_contained_dockerfiles_and_mtls` in `tests/test_repo_static.py`; logged `RCA-096`.
- **Result**: Verified live `haproxy -c -V` and live HTTPS Basic Auth (`200` valid / `401` invalid) in `patroni-rhel8-haproxy:latest` (HAProxy 3.4.8), live `generate_certs.sh` with spaces in `CERT_DIR` (`755`/`600`/`644`), `python -W error::ResourceWarning -m unittest discover -s tests -v` (`67` ran: `61` OK, `6` skipped in `test_lab.py`), `go test -count=1 ./...` (`11/11` packages), `go run ./cmd/mdb lint` (`70` scripts, `21` compose files), and PR diff `< 15,000` chars.

### ACT-113 -- Close V2 Runner Log Handle via `with` & Add PG 18 / `ResourceWarning` Tests (`#413`)
- **Timestamp / Issue / Branch**: `2026-11-22T00:21Z` | Issue `#413` | `fix/issue-413-python-file-leaks`
- **Request**: Replace remaining unclosed `.open(...)` handles in benchmark runners with context managers and add unit, `ResourceWarning`, and static `.open(` regression tests in `tests/test_pg_libs.py`.
- **Changes**: Updated `scripts/bench_pg_v2_runner.sh` to wrap `run_topo(topo, logf)` in `with ((LOGD / f"{topo}.log").open(...) if topo in NEW_CORE else nullcontext()) as logf:` (removing manual `logf.close()`; `bench_pg_multimaster.sh`, `bench_pg_v2_lib.py`, `bench_pg18_lib.py`, and `bench_yt_runner.sh` were already resolved on `main` via PRs #419/#421/#423); added `TestBenchPg18Lib` and `TestBenchResourceHygiene` to `tests/test_pg_libs.py`; logged `RCA-095`.
- **Result**: Verified `python -W error::ResourceWarning -m unittest discover -s tests -v` (`67` ran: `61` OK, `6` live-DB skipped in `test_lab.py`), `go test -count=1 ./...` (`11/11` packages PASS), `go run ./cmd/mdb lint` (`70` scripts + `21` compose files OK), and PR diff `< 15,000` chars.

### ACT-112 -- Compose Env via `RunWithEnv` & `Client.ResolveContainer` (`#412`)
- **Timestamp / Issue / Branch**: `2026-11-21T23:40Z` | `#412` | `refactor/issue-412-compose-env-resolve`
- **Request**: Pass Compose env via `RunWithEnv`, add `wsl`/`wsl.exe` to `WSLENV`, add `ResolveContainer`.
- **Changes**: `compose.go` (`runCompose`), `client.go` (`wsl`/`wsl.exe`, `ResolveContainer`, drop `extractComposeEnv`), tests, `RCA-094`.
- **Result**: `go test ./...` (11/11), `go vet`, `mdb lint` (70 scripts, 21 compose) pass.

### ACT-111 -- Deduplicate `pb_run_opt`, `conv_chk_opt`, Container Checks & Pre-Drain `pg18-birep` (`#426`)
- **Timestamp / Issue / Branch**: `2026-11-22T01:12Z` | Issue `#426` | `fix/issue-426-opt-common-dedup`
- **Request**: Remove duplicate `pb_run_opt`, `conv_chk_opt`, `assert_zero_opt_containers`, and `ref_sub` logic in `scripts/bench_pg_opt_common.py`, add shared `tc_netem` in `scripts/bench_pg_lib.py`, and cover `pg18-birep` pre-drain/reset in `reset_ds`.
- **Changes**: Added `assert_zero_containers`, `tc_netem`, `ref_sub`, parameterized `conv_chk`, and `pg18-birep` `reset_ds` drain/reset to `scripts/bench_pg_lib.py`; delegated `scripts/bench_pg_opt_common.py`; logged `RCA-093`.
- **Result**: Verified Windows + WSL Python `unittest`, `go test -count=1 ./...`, `tests/test_config.sh`, and diff `< 14,800` B.

### ACT-110 -- Fail on Crashed `pgbench`, Drain/Reset `pg-birep` & Quote `run_sb` (`#424`)
- **Timestamp / Issue / Branch**: `2026-11-22T01:08Z` | Issue `#424` | `fix/issue-424-pb-exit-checks-birep-reset-drain`
- **Request**: Capture `pgbench` exit codes and abort strings instead of `||true`, lower `C_multinode_ro` logging with `--sampling-rate=0.05` and clean `/tmp/pb_*`, drain/reset `pg-birep` in `reset_ds`, and quote `run_sb` password via `PGPASSWORD`.
- **Changes**: Updated `scripts/bench_pg_lib.py` (`pb_run`, `reset_ds`, `run_sb`); logged `RCA-092`.
- **Result**: Verified Windows + WSL Python `unittest`, `go test -count=1 ./...`, `tests/test_config.sh`, and diff `< 14,800` B.

### ACT-109 -- Deduplicate `YT_RETRY_PY`/CSV Helpers, Close YT Handle & Quote YT `sysbench` Password (`#422`)
- **Timestamp / Issue / Branch**: `2026-11-22T01:02Z` | Issue `#422` | `fix/issue-422-yt-opt-retry-csv-dedup`
- **Request**: Deduplicate `YT_RETRY_PY`, `wcnt_opt`, and CSV writers across `bench_yt_runner.sh` and `bench_pg_opt_common.py`, quote YT `sysbench` password via `PGPASSWORD`, close YT resume handle, and write YT CSV atomically.
- **Changes**: Updated `scripts/bench_yt_runner.sh` and `scripts/bench_pg_opt_common.py` to reuse `YT_RETRY_PY`, `write_csv_atomic`, `upsert_csv`, and `wcnt` from `scripts/bench_pg_lib.py`; logged `RCA-091`.
- **Result**: Verified Windows + WSL Python `unittest`, `go test -count=1 ./...`, `bash -n`, `tests/test_config.sh`, and diff `< 14,800` B.

### ACT-108 -- Missing V2 CSV Header, Atomic Closed CSV I/O, `wcnt` Timeout & `YT_RETRY_PY` Hardening (`#420`)
- **Timestamp / Issue / Branch**: `2026-11-22T00:58Z` | Issue `#420` | `fix/issue-420-csv-atomic-wcnt-yt-retry`
- **Request**: Fix missing CSV `FileNotFoundError` in `append_summary_preserving`, close/atomize CSV I/O in V2/PG18 libs, raise `RuntimeError` on `wcnt` timeout, and add shared `YT_RETRY_PY` (kwargs connect + guarded `rollback()`/reconnect) and `write_csv_atomic`/`upsert_csv` to `scripts/bench_pg_lib.py`.
- **Changes**: Updated `scripts/bench_pg_lib.py`, `scripts/bench_pg_v2_lib.py`, and `scripts/bench_pg18_lib.py`; logged `RCA-090`.
- **Result**: Verified Windows + WSL Python `unittest` (`0` ResourceWarnings), `go test -count=1 ./...`, `tests/test_config.sh`, and diff `< 14,800` B.

### ACT-107 -- Benchmark Runner `.env` Sourcing, `BENCH_OUT_DIR` Parity & Windows Temp Fix (`#418`)
- **Timestamp / Issue / Branch**: `2026-11-22T00:54Z` | Issue `#418` | `fix/issue-418-bench-env-csv-retry`
- **Request**: Fix `.env` sourcing across V1/V2/PG18/YT/extended runners, honor `BENCH_OUT_DIR` in V1 and optimized runners, close/atomize V1 CSV I/O, and fix Windows `TemporaryDirectory` cleanup error.
- **Changes**: Updated `scripts/bench_pg_multimaster.sh` (`.env` sourcing, remove `--env-file .env.example`, `BENCH_OUT_DIR`, closed read + atomic `.csv.tmp` rename), `scripts/bench_pg_{v2_runner,pg18_runner,optimized_runner}.sh`, `scripts/bench_yt_runner.sh`, `scripts/test_pg_extended_matrix.sh`, and `tests/test_pg_libs.py` (`ignore_cleanup_errors=True`); logged `RCA-089`.
- **Result**: Verified Windows + WSL Python `unittest`, `go test -count=1 ./...`, `bash -n`, `tests/test_config.sh`, and diff `< 14,800` B.

### ACT-106 -- Sync EN/FR Supported Products Matrices & `Changelog` FIFO for Phase 16 (`#410`)
- **Timestamp / Issue / Branch**: `2026-11-22T00:11Z` | Issue `#410` | `docs/issue-410-products-changelog`
- **Request**: Update `documentation/supported_products{,_fr}.md` for self-contained Patroni Dockerfiles, pinned `etcd:v3.5.17` / `PgPool 4.4.3`, 31-image E2E inventory, and 31/31 live E2E coverage, and update `Changelog` synced with `VERSION` (`2.6.1`) within `<= 600` lines FIFO.
- **Changes**: Updated `documentation/supported_products.md`, `documentation/supported_products_fr.md`, `Changelog` (597 lines FIFO, trimmed `1.0.7`, prioritized `feat:`/`fix:`/`doc:`/`test:` under `2.6.1`), and `docs/ACTION_LOGBOOK.md` (`ACT-106`).
- **Result**: Completes Phase 16 across merged PRs `#398` (`#397`), `#400` (`#396`), `#403` (`#399`), `#404` (`#401`), `#405` (`#402`), `#407` (`#406`), and `#409` (`#408`): `31/31` E2E images PRESENT (`7` custom + `24` upstream) and `31/31` active topologies verified live E2E; verified `go test -count=1 ./...`, `mdb lint`, `mdb images check`, `release_notes.py --tag v2.6.1 --check`, and Python tests.

### ACT-105 -- Update Patroni Cluster Guide & Close Missing-Image Gap in RCA Register (`#408`)
- **Timestamp / Issue / Branch**: `2026-11-22T00:06Z` | Issue `#408` | `docs/issue-408-patroni-guide-rca`
- **Request**: Update `documentation/patroni_cluster.md` for self-contained non-root Patroni Dockerfiles, mTLS HAProxy, and 11-group/14-assertion E2E coverage, and update `docs/RCA_REGISTER.md` to close the external Patroni image gap and record the 31-image E2E architecture.
- **Changes**: Updated `documentation/patroni_cluster.md` (Dockerfile matrix, `./mdb up patroni`/`./mdb images build patroni`, HTTPS stats `7000`, mTLS REST `8008`, `DB_ROOT_PASSWORD:-rootpass`, 11 test groups + `test_failover.sh`), `docs/RCA_REGISTER.md` (`APP-018`, `IMP-017`, `APP-030`), and `docs/ACTION_LOGBOOK.md` (`ACT-105`).
- **Result**: Verified `go test -count=1 ./...` (11/11), `mdb lint` (70 scripts + 21 compose files), `mdb images check` (31/31 PRESENT), Python governance/static/unit suite, and diff `< 15,000` B.

### ACT-104 -- Document `mdb images` CLI, Self-Contained Patroni & 31/31 E2E Status in EN/FR READMEs (`#406`)
- **Timestamp / Issue / Branch**: `2026-11-21T23:57Z` | Issue `#406` | `docs/issue-406-images-patroni-docs`
- **Request**: Document `./mdb images list|build|pull|check` (and `Makefile` wrappers `build-images`/`pull-images`/`check-images`), self-contained Patroni Dockerfiles, and 31/31 live E2E coverage in `README.md` and `README_fr.md`.
- **Changes**: Updated `README.md`, `README_fr.md` (Verification Status table, General Commands table, thin `Makefile` wrappers note, and self-contained Patroni ports/Dockerfiles note), and `docs/ACTION_LOGBOOK.md` (Phase 16 + `ACT-104`).
- **Result**: Consolidates merged PRs `#398` (`#397`), `#400` (`#396`), `#403` (`#399`), `#404` (`#401`), and `#405` (`#402`) (`31/31` E2E images PRESENT: `7` custom incl. Patroni `131MB`/`513MB`/`117MB` + `24` upstream; `31/31` active topologies live E2E PASS); verified `go test -count=1 ./...`, `python -m unittest discover -s tests -v`, `mdb lint`, and `mdb images check`.

### ACT-103 -- Patroni 4.x Verifier (`streaming`/`Primary`), E2E Suites & Static Tests (`#402`)
- **Timestamp / Issue / Branch**: `2026-11-21T22:49Z` | Issue `#402` | `fix/issue-402-patroni-verifier-tests`
- **Request**: Support Patroni 3.x/4.x `streaming` and `Primary` states in `PostgresVerifier`, fix live E2E bugs in `tests/test_patroni.sh` and `tests/test_failover.sh`, and add static regression coverage in `tests/test_repo_static.py`.
- **Changes**: Extended `pkg/dbclient/postgres.go` (`verifyPatroni`) and `pkg/dbclient/postgres_mongo_test.go`; updated `tests/test_patroni.sh` (dynamic `PATRONI_NET`, `PGPASSWORD`, `Leader|Primary`, POSIX `awk` version check, HTTPS stats `https://127.0.0.1:7000/`) and `tests/test_failover.sh`; added `test_patroni_self_contained_dockerfiles_and_mtls` in `tests/test_repo_static.py`; logged `RCA-088`.
- **Result**: Verified live Patroni E2E (`mdb test patroni` HEALTHY `3/3`, `--suite` `14/14`, `test_failover.sh patroni` `1/1`, `mdb client patroni` PG `17.12`, `mdb down patroni` 0 leftovers), `go test -count=1 ./...` (11/11), `mdb lint`, and static Python tests.

### ACT-102 -- Patroni Compose `build:`/`service_healthy` Wiring & HAProxy mTLS Checks (`#401`)
- **Timestamp / Issue / Branch**: `2026-11-21T22:38Z` | Issue `#401` | `feat/issue-401-patroni-compose-mtls`
- **Request**: Wire `build:` sections, `DB_ROOT_PASSWORD:-rootpass` parity, and `service_healthy` startup ordering into `docker-compose-patroni.yml`, and enable true mTLS health checks + Docker DNS resolution in `conf/haproxy-patroni.cfg`.
- **Changes**: Added `build:` blocks and `condition: service_healthy` dependencies (`etcd1..3` -> `node1..3` -> `haproxy`) plus `rootpass` default in `docker-compose-patroni.yml`; updated `conf/haproxy-patroni.cfg` with stdout logging, `resolvers docker` (`127.0.0.11:53`), symmetric 3-node backends, and mTLS checks (`crt /certs/haproxy.pem ca-file /certs/ca.crt verify required`); logged `RCA-087`.
- **Result**: Verified live `docker compose -f docker-compose-patroni.yml build`, `mdb up patroni` (7/7 healthy, HAProxy Layer7 mTLS 200 OK in 4-7ms, 0 ECONNREFUSED alerts), `go test -count=1 ./...`, and `mdb lint`.

### ACT-101 -- `mdb images` CLI (`list|build|pull|check`) & Thin `Makefile` Wrappers (`#399`)
- **Timestamp / Issue / Branch**: `2026-11-21T23:22Z` | Issue `#399` | `feat/issue-399-mdb-images-cli`
- **Request**: Implement `mdb images` (`list [--json]`, `build`, `pull`, `check`), thin `Makefile` wrappers (`build-images`, `pull-images`, `check-images`), and 21-compose parity tests covering all 31 E2E images.
- **Changes**: Added `cmd/mdb/commands_images{,_test}.go`, wired `images` in `cmd/mdb/{main,commands_lifecycle}.go`, and added thin wrappers in `Makefile`.
- **Result**: Verified `go test -count=1 ./...` (11/11), `python -m unittest discover -s tests -v`, `mdb lint`, `mdb images check` (31/31 PRESENT), and diff `< 15,000` B.

### ACT-100 -- Self-Contained Patroni Dockerfiles, Config, Supervisor & Entrypoint (`#396`)
- **Timestamp / Issue / Branch**: `2026-11-21T22:25Z` | Issue `#396` | `feat/issue-396-patroni-dockerfiles`
- **Request**: Author missing Patroni Dockerfiles (`etcd`, `postgresql`, `haproxy`), `conf/patroni.yml`, non-root supervisor config, and non-root entrypoint support.
- **Changes**: Added `scripts/patroni/Dockerfile.{etcd,postgresql,haproxy}` (pinned bases, non-root `USER`, 0 HIGH/WARN/INFO lint, 0 baked secrets/SSH keys) and `conf/patroni.yml`; updated `conf/supervisord-patroni.conf`, `scripts/patroni/entrypoint_node.sh`, and `docs/RCA_REGISTER.md` (`RCA-086`).
- **Result**: Built `patroni-rhel8-etcd:latest` (`130MB`), `patroni-rhel8-postgresql:latest` (`513MB`), and `patroni-rhel8-haproxy:latest` (`117MB`); verified `go test -count=1 ./...`, `unittest`, `mdb lint`, and `lint_dockerfile.py`.

### ACT-099 -- Reproducible `scripts/Dockerfile.bench`, Docker Image APIs & Patroni Auto-Build (`#397`)
- **Timestamp / Issue / Branch**: `2026-11-21T23:16Z` | Issue `#397` | `feat/issue-397-mdb-images-cli`
- **Request**: Add reproducible `scripts/Dockerfile.bench` for `multi-db-pgbench-sysbench:latest`, extend `pkg/docker` with `BuildImageFile`/`PullImage`/`ListLocalImages`, and add Patroni image auto-build in `pkg/topology/patroni.go`.
- **Changes**: Added `scripts/Dockerfile.bench` (non-root `USER postgres` + `setcap cap_net_admin+ep` on `tc`), `pkg/docker/client.go` + `docker_test.go`, `pkg/topology/{galera,patroni,topology_test}.go`, and `APP-029` in `docs/RCA_REGISTER.md`.
- **Result**: Verified `go test -count=1 ./...` (11/11), `python -m unittest discover -s tests -v` (61 ran: 55 ok, 6 skipped), `mdb lint`, `lint_dockerfile.py` (0 HIGH / 0 WARN), live `Dockerfile.bench` build + `tc netem` probe, and diff `< 15,000` B.

### ACT-098 -- Hotfix Release `v2.6.1`: Bucardo `sbtest4` Wait Skip & Runner `.env` Sourcing (`#394`)
- **Timestamp / Issue / Branch**: `2026-11-21T21:58Z` | Issue `#394` | `fix/issue-394-bucardo-env-v261`
- **Request**: Fix Bucardo `_sb_prepare` timeout on `bucardo_node2` `sbtest4`, align `.env` credential sourcing in `scripts/bench_pg_optimized_runner.sh`, add regression tests, update governance registers, and release `v2.6.1`.
- **Changes**: Excluded `"bucardo"` from `hs[1:]` `wcnt_opt` in `scripts/bench_pg_opt_workloads.py`; added `cd "$BENCH_ROOT"` and `.env` sourcing before `PG_PASS` in `scripts/bench_pg_optimized_runner.sh`; added unit tests in `tests/test_pg_libs.py`; bumped `VERSION`, `cmd/mdb/{main,main_test}.go`, and `Changelog` (trimmed `1.0.6`, `<= 600` lines); logged `RCA-085`.
- **Result**: Verified `go test -count=1 ./...` (11/11), `python3 -m unittest discover -s tests -v` (61 ran: 55 ok, 6 skipped), `bash -n`, `bash ./tests/test_config.sh`, `release_notes.py --tag v2.6.1 --check`, and diff `< 14,800` B.

### ACT-097 -- E2E Fixes: `mdb inject` `/var/tmp` & `haproxy_galera` `--no-deps` (`#392`)
- **Timestamp / Issue / Branch**: `2026-11-21T21:02Z` | Issue `#392` | `fix/issue-392-galera-nodeps-inject-vartmp`
- **Request**: Fix `mdb inject employees galera` under Galera's `/tmp` `tmpfs` mount and prevent `mdb up galera` from recreating `galera_01` when starting `haproxy_galera`.
- **Changes**: Updated `cmd/mdb/commands_admin.go`, `pkg/topology/{galera,topology_test}.go`, `tests/test_python_audit_fixes.py`, and `docs/RCA_REGISTER.md` (`RCA-084`).
- **Result**: Verified `go test ./...` (11/11), `unittest` (59 ran: 53 ok, 6 skipped), `mdb lint`, diff `< 15,000` B, and CI `test-and-validate` green.

### ACT-096 -- Documentation Sync, `v2.6.0` Release Bump & Governance Registers (`#386`)
- **Timestamp / Issue / Branch**: `2026-11-21T20:51Z` | Issue `#386` | `docs/issue-386-v260-docs`, `chore/issue-386-release-v260`, `docs/issue-386-governance-v260`
- **Request**: Document all durable `v2.6.0` Compose optimizations and 18-topology benchmark behavior in EN/FR guides, bump version to `2.6.0`, and synchronize governance registers.
- **Changes**: Updated `documentation/pg_multimaster{,_fr}.md` (PR `#388`), `VERSION`, `cmd/mdb/{main,main_test}.go`, `Changelog`, `ROADMAP.md` (PR `#390`), `docs/ACTION_LOGBOOK.md`, and `docs/RCA_REGISTER.md` (`RCA-083`, `IMP-016`, `APP-028`, `IDEA-014`).
- **Result**: Verified `release_notes.py --tag v2.6.0 --check`, `test_config.sh`, `unittest` (59 ran: 53 ok, 6 skipped), and `go test -count=1 ./...` (11/11).

### ACT-095 -- Unified 18-Topology Optimized Runner, Live Smoke Test & Regression Suite (`#380`, `#384`)
- **Timestamp / Issue / Branch**: `2026-11-21T20:41Z` | Issues `#380`, `#384` | `feat/issue-380-bench-optimized-runner`, `test/issue-384-optimized-bench-tests`
- **Request**: Implement `scripts/bench_pg_optimized_runner.sh` (`--resume`, `PG_SCALE=20`, `make bench-pg-optimized`) and comprehensive unit/static tests for optimized libs and compose tunings.
- **Changes**: Added `scripts/bench_pg_optimized_runner.sh` + `Makefile` target (PR `#383`); added `TestBenchPgOptimizedLib` (`tests/test_pg_libs.py`) and `test_pg_compose_durable_tunings_and_haproxy_ram_caps` (`tests/test_repo_static.py`) (PR `#385`).
- **Result**: Verified live `pg18-standalone` smoke test (`15/15` suites, `drift=0`, `--resume` skip, `0` residual containers), `unittest` (59 ran: 53 ok, 6 skipped), and `go test -count=1 ./...` (11/11).

### ACT-094 -- Unified Optimized Benchmark Python Libraries (`#372`)
- **Timestamp / Issue / Branch**: `2026-11-21T20:29Z` | Issue `#372` | `feat/issue-372-bench-optimized-lib`, `feat/issue-372-bench-opt-workloads`, `feat/issue-372-bench-optimized-lib-ops`
- **Request**: Build modular Python libraries supporting `fillfactor=90`, `5s` warmup, `/tmp/sb_wrap.lua` `55409`/`40001`/`40P01` retries, Citus co-location, `yb`/`crdb` chunked loading, `pgedge` `delta_apply`, `bucardo` `quick_delta_check`, and `yt-cluster` parallel configs (`CgPIAQE=`/`CgcSAhACyAEB`).
- **Changes**: Added `scripts/bench_pg_opt_common.py` (PR `#374`), `scripts/bench_pg_opt_workloads.py` (PR `#377`), and `scripts/bench_pg_optimized_lib.py` (PR `#379`), leaving legacy runners untouched.
- **Result**: Verified via `py_compile`, live CRDB `v25.4` SQL/Lua probes, `test_config.sh`, `unittest`, and `go test -count=1 ./...`.

### ACT-093 -- Multi-Master / Distributed Compose Tunings, RAM Caps & YB/CRDB HAProxy LBs (`#368`)
- **Timestamp / Issue / Branch**: `2026-11-21T20:05Z` | Issue `#368` | `feat/issue-368-mm-dist-compose-haproxy`
- **Request**: Apply durable tuned env-var defaults and 15 GiB host `mem_limit` caps across `pgedge`, `bucardo`, `citus`, `yugabyte`, `cockroach`, and `yt-cluster`, and add HAProxy TCP load balancers for 3-node YB and CRDB.
- **Changes**: Updated 6 multi-master/distributed Compose files (`YT_MAX_PREPARED=300`, Citus `2048m`, YB/CRDB `3072m`) and created `scripts/{yugabyte,cockroach}/haproxy.cfg` (`15470`/`15480`, Docker `127.0.0.11:53` resolver) (PR `#371`).
- **Result**: Verified `haproxy -c -f` (`haproxy:lts-alpine`), `test_config.sh`, `unittest`, and `go test -count=1 ./...`.

### ACT-092 -- Durable Production-Tuned PG 17 & PG 18 Native Compose Defaults (`#361`)
- **Timestamp / Issue / Branch**: `2026-11-21T19:55Z` | Issue `#361` | `feat/issue-361-pg17-pg18-compose-tunings`, `feat/issue-361-pg18-compose-tunings`
- **Request**: Parameterize durable tuned defaults (`wal_compression=lz4`, `jit=off`, `checkpoint_completion_target=0.9`, `random_page_cost=1.1`, `logical_decoding_work_mem=256MB`, PG 18-only `io_method=worker`/`io_workers=4`) across PG 17 and PG 18 Compose stacks.
- **Changes**: Updated `docker-compose-{pg17-baseline,pg-streaming,pg-logical,pg-birep}.yml` (PR `#364`) and `docker-compose-pg18-{streaming,logical,birep}.yml` (PR `#367`), keeping `fsync=on` and `full_page_writes=on`.
- **Result**: Verified `test_config.sh`, `unittest`, and `go test -count=1 ./...` (11/11).

### ACT-091 -- E2E Fixes: Standalone PFS CLI Flags & Galera Named Volumes / `gcache.size=128M` (`#387`)
- **Timestamp / Issue / Branch**: `2026-11-21T20:45Z` | Issue `#387` | `fix/issue-387-pfs-cli-galera-volumes`
- **Request**: Replace standalone `pfs.cnf` bind mounts with CLI flags to eliminate Windows `drvfs` `0777` ignores, and switch Galera to named Docker volumes with `gcache.size=128M`.
- **Changes**: Updated `docker-compose.yml`, `docker-compose-galera.yml`, `conf/gcustom_{1,2,3}.cnf`, `tests/test_python_audit_fixes.py`, and `docs/RCA_REGISTER.md` (`RCA-082`).
- **Result**: Verified `go test ./...` (11/11), `unittest`, `mdb lint`, diff `< 15,000` B, and CI `test-and-validate` green.

### ACT-090 -- E2E Fixes: Windows `docker` `WSLENV` & `pgpool` Exact Resolution / Clean Replication Setup (`#381`)
- **Timestamp / Issue / Branch**: `2026-11-21T20:38Z` | Issue `#381` | `fix/issue-381-pfs-wslenv-pgpool-galera`
- **Request**: Extend `WSLENV` forwarding to `docker` shims on Windows, prefer exact container match for `pgpool`, align `pgpool` `rootpass` default, and eliminate `pg_node2..3` `PANIC` during replication setup.
- **Changes**: Updated `pkg/docker/{client,docker_test}.go`, `cmd/mdb/{main,commands_ops,main_test}.go`, `docker-compose-pgpool.yml`, `tests/test_pgpool.sh`, `scripts/pgpool/setup_replication.sh`, and `docs/RCA_REGISTER.md` (`RCA-081`).
- **Result**: Verified `go test ./...` (11/11), `unittest` (54 ran: 48 ok, 6 skipped), `mdb lint`, diff `< 15,000` B, and CI `test-and-validate` green.

### ACT-089 -- E2E Fixes: `mdb report` Catalog Resolution, `mdb bench` MySQL/PG Execution & `mdb inject` Guard (`#376`)
- **Timestamp / Issue / Branch**: `2026-11-21T20:27Z` | Issue `#376` | `fix/issue-376-pfs-report-bench-wslenv`
- **Request**: Fix `mdb report` standalone catalog resolution, `mdb bench` standalone MySQL/MariaDB/Percona (`sysbench`) and PostgreSQL (`pgbench`) failures, and `mdb inject` MySQL warning.
- **Changes**: Updated `cmd/mdb/{commands_admin,commands_bench,commands_lint,main,main_test}.go` and `docs/RCA_REGISTER.md` (`RCA-080`).
- **Result**: Verified `go test ./...` (11/11), `unittest` (54 ran: 48 ok, 6 skipped), `mdb lint`, diff `< 15,000` B, and CI `test-and-validate` green.

### ACT-088 -- E2E Fixes: InnoDB `0644` Config Copy, Idempotent Bucardo Setup, YT `t16` Retry & pgEdge Reload (`#373`)
- **Timestamp / Issue / Branch**: `2026-11-21T20:16Z` | Issue `#373` | `fix/issue-373-innodb-bucardo-yt-pgedge`
- **Request**: Fix Windows `drvfs` `0777` `group_replication.cnf` ignore, `setup_bucardo.sh` restart race, `test_yt_cluster.sh` post-SIGKILL WAL reload race + `.env` sourcing, and `pgedge` `logging_collector` reload warning.
- **Changes**: Updated `docker-compose-innodb-cluster.yml`, `conf/innodb-cluster/setup_cluster.sh`, `scripts/bucardo/setup_bucardo.sh`, `scripts/yt_cluster/setup_yt_cluster.sh`, `tests/test_yt_cluster.sh`, `scripts/pgedge/setup_pgedge.sh`, `tests/test_python_audit_fixes.py`, and `docs/RCA_REGISTER.md` (`RCA-079`).
- **Result**: Verified `go test ./...` (11/11), `unittest` (54 ran: 48 ok, 6 skipped), `mdb lint`, diff `< 15,000` B, and CI `test-and-validate` green.

### ACT-087 -- E2E Fixes: `pgpool:4.4.3` + `0600` SSL Copy, `pgpool`/`cockroach`/`yugabyte` Verifiers & `yb_node3` Join Serialization (`#369`)
- **Timestamp / Issue / Branch**: `2026-11-21T20:09Z` | Issue `#369` | `fix/issue-369-pgpool-crdb-yb`
- **Request**: Fix `pgpool` broken tag & Windows `0777` SSL keys, `pgpool`/`cockroach`/`yugabyte` Go verifiers, and `yb_node3` join race crash.
- **Changes**: Updated `docker-compose-pgpool.yml`, `documentation/pgpool_cluster.md`, `docker-compose-yugabyte.yml`, `pkg/dbclient/{postgres,postgres_mongo_test}.go`, and `docs/RCA_REGISTER.md` (`RCA-078`).
- **Result**: Verified `go test ./...` (11/11), `unittest` (53 ran: 47 ok, 6 skipped), `mdb lint`, diff `< 15,000` B, and CI `test-and-validate` green.

### ACT-086 -- E2E Fixes: `repli`/`galera` Container Resolution, Vertical `\G` Queries & Windows `mdb clean` Mount (`#365`)
- **Timestamp / Issue / Branch**: `2026-11-21T20:02Z` | Issue `#365` | `fix/issue-365-repli-galera-clean`
- **Request**: Resolve Compose container names for `repli`/`galera`, remove `-sN` on `\G` replication queries, and fix Windows `mdb clean` alpine bind-mount path handling.
- **Changes**: Updated `pkg/topology/{topology,galera,topology_test}.go`, `pkg/dbclient/{mysql,dbclient_test}.go`, `tests/test_repli.sh`, `cmd/mdb/{commands_admin,main_test}.go`, and `docs/RCA_REGISTER.md` (`RCA-077`).
- **Result**: Verified `go test ./...` (11/11), `unittest` (53 ran: 47 ok, 6 skipped), `mdb lint`, diff `< 15,000` B, and CI `test-and-validate` green.

### ACT-085 -- Parameterizable Traefik & Galera Host Ports + `mycnf`/`doctor` Port Hints (`#362`)
- **Timestamp / Issue / Branch**: `2026-11-21T19:55Z` | Issue `#362` | `feat/issue-362-configurable-host-ports`
- **Request**: Parameterize Traefik (`3306`/`5432`) and Galera (`3306`) host ports with defaults preserved, wire `TRAEFIK_MYSQL_PORT` into `mdb mycnf`, and add localhost port-in-use warnings to `mdb doctor`.
- **Changes**: Updated `docker-compose.yml`, `docker-compose-galera.yml`, `tests/{test_galera,test_haproxy_galera,test_lb_galera}.sh`, `tests/{test_lab,test_python_audit_fixes}.py`, `cmd/mdb/{commands_ops,main_test}.go`, and `docs/RCA_REGISTER.md` (`RCA-076`).
- **Result**: Verified `go test ./...` (11/11), `unittest` (53 ran: 47 ok, 6 skipped), `mdb lint`, diff `< 15,000` B, and CI `test-and-validate` green.

### ACT-084 -- E2E Fixes: Setup/Suite `DB_ROOT_PASSWORD`, `test_mongo_rs.sh` Args, `test_lab.py` Timeouts & `DefaultService` (`#359`)
- **Timestamp / Issue / Branch**: `2026-11-21T19:47Z` | Issue `#359` | `fix/issue-359-env-timeouts-defaults`
- **Request**: Propagate `DB_ROOT_PASSWORD` to setup/`--suite` scripts when unset, accept positional node args in `tests/test_mongo_rs.sh`, bound `tests/test_lab.py` query timeouts, and align `DefaultService` to `mariadb114`.
- **Changes**: Updated `pkg/topology/{topology,topology_test}.go`, `cmd/mdb/{commands_lint,main_test}.go`, `pkg/config/{config,config_test}.go`, `tests/{test_mongo_rs.sh,test_lab.py,test_python_audit_fixes.py}`, and `docs/RCA_REGISTER.md` (`RCA-075`).
- **Result**: Verified `go test ./...` (11/11), `unittest` (53 ran: 47 ok, 6 skipped), `mdb lint`, diff `< 15,000` B, and CI `test-and-validate` green.

### ACT-083 -- E2E Fixes: Compose Orphan Isolation & Windows `WSLENV` Forwarding (`#357`)
- **Timestamp / Issue / Branch**: `2026-11-21T19:35Z` | Issue `#357` | `fix/issue-357-e2e-compose-env-timeouts`
- **Request**: Fix cross-topology `ComposePS` orphan leakage and Windows->WSL `bash.exe` `extraEnv` stripping.
- **Changes**: Updated `pkg/docker/{client,compose,docker_test}.go`, `cmd/mdb/{commands_inspect,main_test}.go`, and `docs/RCA_REGISTER.md` (`RCA-074`).
- **Result**: Verified `go test ./...` (11/11), `unittest` (52 ran: 46 ok, 6 skipped), `mdb lint`, diff `< 15,000` B, and CI `test-and-validate` green.

### ACT-082 -- Governance & Roadmap Sync for `v2.5.0` (`#355`)
- **Timestamp / Issue / Branch**: `2026-11-21T01:03Z` | Issue `#355` | `docs/issue-355-governance-v250`
- **Request**: Record the 12 Usability Audit RCAs, `./mdb` architecture decision, YT Cluster caveats, Phase 14, and PR metrics across governance files.
- **Changes**: Updated [`ROADMAP.md`](../ROADMAP.md) (Phases 1–14, `IDEA-001`–`IDEA-013`, `APP-001`–`APP-027`), [`docs/RCA_REGISTER.md`](RCA_REGISTER.md) (`RCA-072`–`073`, `IMP-015`, `APP-025`–`027`, `IDEA-012`–`013`), and [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) (Phase 14 + `ACT-080`–`082`).
- **Result**: Verified `test_project_governance_rules.py`, `unittest` (52 ran: 46 ok, 6 skipped), `go test ./...` (11/11), `release_notes.py`, and `< 15K` B diff.

### ACT-081 -- EN/FR Docs Sync, Rules, PG Stacks & `v2.5.0` Release (`#339`, `#348`, `#351`, `#353`)
- **Timestamp / Issue / Branch**: `2026-11-21T00:58Z` | Issues `#339`, `#348`, `#351`, `#353` | PRs `#340`, `#341`, `#346`, `#349`, `#350`, `#352`, `#354`
- **Request**: Establish `./mdb` (`mdb.cmd`) as unified entry point in EN/FR docs & rules, sync 13 PG stacks/YT Cluster 1.21.3/license/Jepsen notes, and release `v2.5.0`.
- **Changes**:
  - PR `#340` (`03eca84`, `13,974` B, CI `2m55s`): `README.md` (`./mdb`, Win/macOS, `pg17-baseline`, `yt-cluster`).
  - PR `#341` (`53012c2`, `9,591` B, CI `3m19s`): `AGENTS.md`, `00_constitution.md`, `PREREQUISITES.txt`, `INDEX.md`, `architecture.md`.
  - PR `#346` (`df06f6b`, `13,270` B, CI `2m47s`, Closes `#339`): `makefile.md`, `scripts.md`.
  - PR `#349` (`b693234`, `13,565` B, CI `2m19s`) & `#350` (`1121270`, `13,799` B, CI `2m49s`, Closes `#348`): EN/FR `pg_multimaster` & `supported_products` (`haproxy:lts-alpine`, `cockroachdb:latest-v25.4`, 13 PG stacks, MIT vs PolyForm, Jepsen 49/49).
  - PR `#352` (`663307d`, `13,034` B, CI `1m58s`) & `#354` (`449b6a8`, `12,685` B, CI `2m35s`, Closes `#351`, `#353`): `README_fr.md`, `INDEX_fr.md`, `makefile_fr.md`, `VERSION`/`main.go`/`main_test.go`/`Changelog` -> `2.5.0` (592 lines).
- **Result**: All 7 PRs `< 15K` B passed CI `test-and-validate`, `@verifier-3` (WSL `go test -race -count=1 ./...` 11/11, `unittest`, `make lint`), and `release_notes.py --tag v2.5.0 --check`.

### ACT-080 -- Environment Catalog, Unified `./mdb` CLI & 12 Usability Fixes (`#302`–`#337`)
- **Timestamp / Issue / Branch**: `2026-11-20T22:05Z`–`2026-11-21T00:16Z` | 18 Issues (`#302`–`#337`) | 18 PRs
- **Request**: Build queryable catalog, unify `./mdb`/`mdb.cmd` across engines + bilingual wizard, and resolve Usability Audit `#1`–`#12`.
- **Changes**:
  - **Catalog & Docker** (`#303` `dd1e30e`, `#305` `9487ebd`, `#307` `0116e61`, `#309` `e66e018`): `pkg/catalog`, `pkg/docker` profile/multi-compose/image helpers, auto-PKI, readiness polling, `MONGO_NODES` in `setup_rs.sh`, standalone/galera/repli hardening.
  - **Unified `./mdb` & Wizard** (`#311` `6c31520`, `#313` `3dbc7c1`, `#315` `0816553`, `#317` `93df3d3`, `#320` `3461dd8`, `#324` `5392365`, `#329` `36b02ac`, `#333` `65325bb`, `#335` `19352ad`): unified `./mdb`/`mdb.cmd`, multi-engine `client`/`bench`, `status`/`info`/`logs`, `0600` `mycnf`, `doctor`, bilingual Go wizard (`html.EscapeString`), unconditional `yt-cluster`, `pg17-baseline`, `setup`/`lint`/`test --suite`.
  - **Makefile & Python UX** (`#322` `3075581`, `#325` `9b3013e`, `#330` `80c23b2`, `#332` `6c41ee5`, `#338` `3d0d05d`): `./mdb` wrappers, `galera-*/repli-*` & 13 PG stack targets, `seq 1 60`, `docker exec` `pgpool-status`, `rootpass` fallback, Python UX fixes & deprecation warnings.
- **Result**: All 18 PRs `< 15K` B merged (`dd1e30e`..`3d0d05d`) with CI `test-and-validate` green and verified on `origin/main` via `unittest` and `go test`.

### ACT-079 -- EN/FR Multi-Master Guide Sync for Full YT Async Matrix (`#345`)
- **Date**: `2026-11-21T00:34+01:00` | **Status**: `COMPLETED` | **Issues / PRs**: `#345`
- **Request**: Update `documentation/pg_multimaster{,_fr}.md` with `v2.4.1`, 18-suite `yt-cluster-async` benchmarks, non-Leader WAN methodology, and `SQLSTATE 55000` `recon` quarantine notes.
- **Changes**: Updated `documentation/pg_multimaster.md`, `documentation/pg_multimaster_fr.md`, and `RCA-071` reference.
- **Result**: Diff `< 14,500` B; `test_config.sh`, `unittest`, and `go test` pass cleanly prior to tagging `v2.4.1`.

### ACT-078 -- Release `v2.4.1` Version Bump & EN/FR YT Async Matrix Docs (Issue `#343`)
- **Date**: `2026-11-21T00:32+01:00` | **Status**: `COMPLETED` | **Issues / PRs**: `#343`
- **Request**: Bump `multi-db-docker-env` to `v2.4.1` and document the complete 18-suite `yt-cluster-async` benchmarks and `SQLSTATE 55000` `recon` quarantine finding.
- **Changes**: Bumped `VERSION`, `cmd/mdb/main.go`, `cmd/mdb/main_test.go`, `Makefile` to `2.4.1`; prepended `2.4.1` to `Changelog` (trimmed <= 600 lines); updated `documentation/pg_multimaster{,_fr}.md`, `Phase 13`, and `RCA-071`.
- **Result**: Diff `< 14,500` B; `release_notes.py --tag v2.4.1 --check`, `test_config.sh`, `unittest`, and `go test` pass.

### ACT-077 -- 18-Suite `yt-cluster-async` Runner (`#336`)
- **Date**: `2026-11-21T00:25+01:00` | **Status**: `COMPLETED` | **Issues / PRs**: `#336`
- **Request**: Complete 18-suite `yt-cluster-async` runner and fix WAN/E3 issues.
- **Changes**: `scripts/bench_yt_runner.sh` (`set_async()`, `YT_ASYNC_MISSING_ONLY=1`, non-Leader WAN, `prep_sb()` before `E3`), `RCA-071`.
- **Result**: Diff `< 14,500` B; `test_config.sh`, `unittest`, `go test` pass; 36/36 rows (`E3=133.55`, `WAN 8.47->2.90`).

---

### ACT-076 -- YT Cluster 1.21.3 (PG 18.7) Active-Active Topology, Benchmark Suite & `v2.4.0` Release (Issues `#288`, `#290`, `#292`, `#294`, `#296`, `#298`, `#300`)
- **Date**: `2026-11-20T20:05+01:00` | **Status**: `COMPLETED` | **Issues / PRs**: `#288`/`#289`, `#290`/`#291`, `#292`/`#293`, `#294`/`#295`, `#296`/`#297`, `#298`/`#299`, `#300`
- **Request**: Land the live-verified 3-node YT Cluster 1.21.3 (`dbinvent/yt:1.21.3`, PG 18.7 + `yt_cluster 1.21` / `ytserv`) active-active Docker Compose stack, setup script, functional/limits/reversibility test suite, sequential benchmark runner, Makefile & Go `mdb` CLI integration (20 topologies), EN/FR documentation, governance registers, and annotated release tag `v2.4.0` via atomic `< 15K` PRs.
- **Changes**: Added `docker-compose-yt-cluster.yml`, `scripts/yt_cluster/setup_yt_cluster.sh`, `tests/test_yt_cluster.sh`, and `scripts/bench_yt_runner.sh`; wired `Makefile` (`yt-cluster-*`, `bench-yt-cluster`, `clean-pg18`), `pkg/topology/` (20 topologies), `pkg/dbclient/`, and `cmd/mdb/`; bumped `VERSION` to `2.4.0` and prepended `2.4.0` to `Changelog` (597 lines <= 600); synchronized `documentation/pg_multimaster{,_fr}.md`, `README{,_fr}.md`, `docs/ACTION_LOGBOOK.md` (`Phase 13`, `ACT-076`), and `docs/RCA_REGISTER.md` (`RCA-068`–`RCA-070`, `IMP-014`, `APP-024`, `IDEA-011`).
- **Result**: All 7 atomic PRs strictly `< 14,800` B; `docker compose -f docker-compose-yt-cluster.yml config -q`, `bash ./tests/test_config.sh`, `PGCONNECT_TIMEOUT=2 python3 -m unittest discover -s tests -v` (48 tests, 0 failures), `go test -count=1 ./...` (9/9), and `python3 scripts/release_notes.py --tag v2.4.0 --check` pass; `./bin/mdb version` prints `mdb version 2.4.0` and `./bin/mdb topologies` lists all 20 topologies; annotated tag `v2.4.0` pushed to `origin`.

---

### ACT-075 -- Database & Proxy Version Upgrades and Official EOL Decommissioning (Issues `#274`, `#275`, `#276`, `#279`, `#280`, `#284`, `#286`)
- **Date**: `2026-11-20T18:45+01:00`
- **Status**: `COMPLETED`
- **Issues / PRs**: `#275`/PR `#277` (Compose & Cluster Configs, 10,438 chars), `#280`/PR `#282` (`Makefile` upgrades & EOL notices, 13,070 chars), `#276`/PR `#283` (Python runner & static EOL tests, 8,709 chars), `#274`/PR `#278` (EN supported products & EOL matrix, 12,198 bytes), `#279`/PR `#281` (FR supported products & EOL matrix, 12,535 bytes), `#284`/PR `#285` (EN/FR Makefile, PG, Architecture guides, 13,082 bytes), `#286` (Governance registers & `Changelog`).
- **Request**: Audit all database and proxy versions against official community EOL dates (as of `2026-11-20`), upgrade to active LTS/current releases, and cleanly decommission all End-of-Life versions across Compose stacks, `Makefile`, Python runner, tests, EN/FR documentation, and governance registers.
- **Changes**:
  - Upgraded `docker-compose.yml` (`traefik:v3`, added `mysql97`, `mariadb123`, `percona84`, `postgres18` mounting `/var/lib/postgresql`, removed EOL `mysql57`/`mysql80`/`mysql96`/`mariadb106`/`percona80`), InnoDB Cluster (`mysql:8.4` + removed `transaction-write-set-extraction=XXHASH64` + `RESET BINARY LOGS AND GTIDS;`), CockroachDB (`latest-v25.4`), and HAProxy (`haproxy:lts-alpine` in PG clusters).
  - Updated `Makefile` with active targets and explicit EOL decommissioning notices (`exit 1` with official EOL date + replacement), updated `interactive_runner.py` and `tests/test_lab.py` (`is_mysql97`), and added static regression test `test_no_eol_images_and_pg18_volume_mount` in `tests/test_repo_static.py`.
  - Updated EN/FR supported products matrices (`documentation/supported_products{,_fr}.md`), `README{,_fr}.md`, technical guides (`makefile{,_fr}.md`, `postgresql_support{,_fr}.md`, `architecture.md`), `Changelog`, `ROADMAP.md`, `docs/RCA_REGISTER.md` (`RCA-067`, `IMP-013`, `APP-023`), and `docs/ACTION_LOGBOOK.md` (`Phase 12`, `ACT-075`).
- **Result**: `python -m unittest discover -s tests -v` (`48` ran, `42` ok, `6` live-DB skipped), `go test ./...` (`9/9` packages ok), `bash tests/test_config.sh` (ok), CI `test-and-validate` green on every PR; all PR diffs strictly `< 15,000` characters.

---

### ACT-074 -- PostgreSQL 18.6 Native Clustering Topologies, Benchmark Suite & `v2.3.0` Release (Issues `#252`, `#254`, `#256`, `#258`, `#260`, `#262`, `#264`, `#266`, `#268`, `#270`, `#272`)
- **Date**: `2026-11-20T15:55+01:00` | **Status**: `COMPLETED` | **Issues / PRs**: `#252`/`#253`, `#254`/`#255`, `#256`/`#257`, `#258`/`#259`, `#260`/`#261`, `#262`/`#263`, `#264`/`#265`, `#266`/`#267`, `#268`/`#269`, `#270`/`#271`, `#272`
- **Request**: Land all live-verified PostgreSQL 18.6 native clustering stacks (`pg18-streaming`, `pg18-logical`, `pg18-birep`), functional/limits test suites, sequential benchmark suite (`bench-pg18`), Makefile & Go `mdb` CLI wiring (19 topologies), bilingual documentation, governance updates, and release tag `v2.3.0` via atomic `< 15K` PRs.
- **Changes**: Added `docker-compose-pg18-{streaming,logical,birep}.yml`, `scripts/pg18_*/`, `tests/test_pg18_*.sh`, `scripts/bench_pg18_{runner.sh,lib.py}`; wired `Makefile` (`pg18-*`, `bench-pg18`, `clean-pg18`), `pkg/topology/` (19 topologies), `pkg/dbclient/`, `cmd/mdb/`; bumped `VERSION` to `2.3.0` with FIFO-rotated `Changelog`; documented PG 18.6 stacks and findings in `documentation/pg_multimaster{,_fr}.md`, `README{,_fr}.md`, `docs/ACTION_LOGBOOK.md`, and `docs/RCA_REGISTER.md` (`RCA-064`–`RCA-066`, `IMP-012`, `APP-022`, `IDEA-010`).
- **Result**: All 11 atomic PRs strictly `< 14,800` B; `docker compose config --quiet` passes on all 3 PG 18 stacks; `python3 -m unittest discover -s tests -v` (46 ran, 40 passed, 6 live-DB skipped, 0 failed) and `go test -count=1 ./...` (9/9) pass; `./bin/mdb version` prints `mdb version 2.3.0` and `./bin/mdb topologies` lists all 19 topologies; annotated tag `v2.3.0` pushed to `origin`.

---

### ACT-073 -- Pin MySQLTuner `v2.9.4` in CI & Print Failure Tail in `run_mysqltuner.sh` (Issue `#250`)
- **Date**: `2026-11-20T15:18+01:00` | **Status**: `COMPLETED` | **Issue / Branch**: `#250` (`fix/issue-250-ci-mysqltuner`)
- **Request**: Diagnose and fix `test-and-validate` CI failure in `Run MySQLTuner E2E Integration Audit` (`make mysqltuner-galera`, exit 255 on all 3 Galera nodes) exposed after PR `#240`, and surface `$OUTPUT_FILE` failure diagnostics to stderr.
- **Changes**: Upgraded pinned MySQLTuner download in `.github/workflows/ci.yml` from `v2.6.0` to `v2.9.4` (fixes division by zero on MariaDB 11.8 `innodb_buffer_pool_chunk_size=0`); updated `scripts/run_mysqltuner.sh` to print the last 30 lines of `$OUTPUT_FILE` to stderr on node failure; logged `RCA-063`.
- **Result**: Local `bash -n scripts/run_mysqltuner.sh` and `python -m unittest discover -s tests -v` pass; GitHub Actions `test-and-validate` verified green on PR.

---

### ACT-072 -- Release Pipeline Docs, `Changelog` & Governance Register Consolidation (Issues `#244`, `#245`)
- **Date**: `2026-11-20T15:10+01:00` | **Status**: `COMPLETED` | **Issues / PRs**: `#244`/`#246`, `#245` (`docs/issue-245-governance-consolidation`)
- **Request**: Document `.github/workflows/release.yml`, `scripts/release_notes.py`, and `PREREQUISITES.txt`; update `Changelog`; consolidate `docs/ACTION_LOGBOOK.md`, `docs/RCA_REGISTER.md`, `ROADMAP.md`, and `POTENTIAL_ISSUES.md` with zero drifting tracking lists.
- **Changes**: Updated `README.md`, `README_fr.md`, `documentation/scripts.md`, `Changelog`, `docs/ACTION_LOGBOOK.md`, `docs/RCA_REGISTER.md`, `ROADMAP.md`, and `POTENTIAL_ISSUES.md` across two atomic `< 15K` PRs.
- **Result**: `python -m unittest discover -s tests -v` (46 ran, 40 passed, 6 live-DB skipped, 0 failed) and `go test ./...` (9/9) pass; zero broken links or duplicate trackers.

---

### ACT-071 -- Ponytail Audit Remediation: Go, Python, Makefile, Shell & Docker Hardening (Issues `#225`, `#227`, `#237`, `#242`)
- **Date**: `2026-11-20T15:08+01:00` | **Status**: `COMPLETED` | **Issues / PRs**: `#225`/`#234` (`c519722`), `#227`/`#240` (`4813548`), `#237`/`#241` (`539fe42`), `#242`/`#243` (`52f56cb`)
- **Request**: Remediate all 18 ranked findings + 6 smaller items from the repository-wide Ponytail quality and security audit.
- **Changes**: Fixed expired cert verification (`pkg/pki/cert.go`), 9 missing `NewVerifier` topologies (`pkg/dbclient`), `Seconds_Behind_Source` fallback, sysbench password/error handling (`pkg/bench`), `bench_pg_lib.py` `chk=False` args, `interactive_runner.py` PG target & `html.escape`, `mysql_docker.py` `chmod 600`/CLI/rm fixes, logical backup/restore `pipefail` + positional args, `Makefile` syntax/TLS/exit-code/logs fixes, runtime `ssh-keygen`, removal of `privileged: true` & dead/duplicate files (`setup_rs_mongo8.sh`, `conf/mongo-rs/keyfile`, `.code-workspace.bak`), `requirements.txt` -> `PREREQUISITES.txt`, and `mysql57` Traefik profile.
- **Result**: All 4 atomic PRs (`< 15K` each, `-107` net lines on PR `#243`) verified by `@verifier` and merged onto `main`; `go test ./...` (9/9) and 46 Python tests pass.

---

### ACT-070 -- Expanded Deterministic Test Coverage & Test-Directory Audit Fixes (Issues `#223`, `#228`, `#229`)
- **Date**: `2026-11-20T15:03+01:00` | **Status**: `COMPLETED` | **Issues / PRs**: `#223`/`#226` (`b76748a`), `#228`/`#233` (`cd4dfba`), `#229`/`#238` (`3516eed`)
- **Request**: Validate local tests and broaden deterministic Python, Go, and static repository test coverage plus audit fixes in `tests/`.
- **Changes**: Expanded `tests/test_python_runners.py`, added `tests/test_pg_libs.py` and `tests/test_repo_static.py` (with stdlib fallback when PyYAML is absent), expanded `cmd/mdb/main_test.go` (`cmd/mdb` coverage `13.8%` -> `44.2%`), and fixed `tests/test_failover.sh`, `tests/test_lab.py`, and `tests/test_config.sh`.
- **Result**: Python unit tests doubled from 21 (15 ok) to 46 (40 ok, 6 live-DB skipped, 0 failed); `go test -cover ./...` 9/9 pass; `bash -n` 60/60 pass.

---

### ACT-069 -- Documentation Stack Audit & Bilingual `v2.2.0` Synchronization (Issues `#224`, `#231`, `#232`)
- **Date**: `2026-11-20T15:02+01:00` | **Status**: `COMPLETED` | **Issues / PRs**: `#224`/`#230` (`fb688f3`), `#231`/`#235` (`b445a42`), `#232`/`#236` (`469fd24`)
- **Request**: Audit and synchronize `README.md`, `README_fr.md`, `documentation/INDEX{,_fr}.md`, and technical guides with the `v2.2.0` codebase.
- **Changes**: Fixed stale CLI versions (`2.0.25`/`2.0.2` -> `2.2.0`), topology count (`8` -> `16`), removed phantom targets (`percona84`, `pgpass`, `pgclient`, Percona 8.4), fixed MongoDB TLS flags and `make start` default (`mariadb114`), updated legacy index titles, and added v2.1–v2.2 PostgreSQL & MongoDB 8 docs.
- **Result**: All 3 atomic PRs (`13,332 B`, `11,296 B`, `4,776 B`) passed CI `test-and-validate`, `@verifier` review, and link audit (0 broken links).

---

### ACT-068 -- Automated GitHub Actions Release Pipeline (Issue `#222`)
- **Date**: `2026-11-20T14:59+01:00` | **Status**: `COMPLETED` | **Issue / PR**: `#222` / `#239` (`48e41a4`)
- **Request**: Implement an automated tag-triggered and `workflow_dispatch` GitHub Actions release workflow with version validation, test gate, 6-target `mdb` cross-compilation, checksums, and Changelog extraction.
- **Changes**: Updated `.github/workflows/release.yml`, added stdlib-only `scripts/release_notes.py` and `tests/test_release_workflow.py` (diff `14,960 B` < `15,000`).
- **Result**: Verified by `@verifier`, CI `test-and-validate` green, merged onto `main`.

---

### ACT-067 -- Governance Registers & V2 Empirical RCA Consolidation (Issue `#220`)
- **Date**: `2026-11-19T16:58+01:00` | **Status**: `COMPLETED` | **Issue / Branch**: `#220` (`docs/issue-220-registers-v220`)
- **Request**: Record all `v2.2.0` PostgreSQL streaming, logical, extended matrix, and V2 benchmark actions (`ACT-063`-`ACT-067`), Phase 9 milestone, and verified V2 RCAs (`RCA-054`-`RCA-057`), dead-end (`IMP-010`), approximation (`APP-020`), and idea (`IDEA-008`).
- **Changes**: Updated `docs/ACTION_LOGBOOK.md` and `docs/RCA_REGISTER.md` in pure ASCII English.
- **Result**: `unittest` (21 tests), `go test -count=1 ./...`, and `make build-go` pass.

---

### ACT-066 -- Bilingual V2 Documentation Sync (Issues `#216`, `#218`)
- **Date**: `2026-11-19T16:57+01:00` | **Status**: `COMPLETED` | **Issues / PRs**: `#216`/`#217` (`da8307a`), `#218`/`#219` (`af37c27`)
- **Request**: Document `pg-streaming`, `pg-logical`, `make test-pg-extended` (`T11`-`T18`), `make bench-pg-v2`, and the companion `ClusterPostgreSQL-Series` study in English and French guides.
- **Changes**: Updated `documentation/pg_multimaster.md` (PR `#217`, 8,893 B) and `documentation/pg_multimaster_fr.md` (PR `#219`, 9,248 B).
- **Result**: Both PRs merged onto `main`; all tests pass.

---

### ACT-065 -- Makefile Targets, Go CLI 16-Topology Registry & `v2.2.0` Release (Issue `#214`)
- **Date**: `2026-11-19T16:52+01:00` | **Status**: `COMPLETED` | **Issue / PR**: `#214` / `#215` (`5e2de6c`)
- **Request**: Wire `pg-streaming-{up,down,status,logs,ps,test}`, `pg-logical-{up,down,status,logs,ps,test}`, `test-pg-extended`, and `bench-pg-v2` in `Makefile`, register `pg-streaming` and `pg-logical` in `pkg/topology` and `cmd/mdb`, and release `v2.2.0`.
- **Changes**: Updated `Makefile`, `pkg/topology/pg_multimaster.go`, `pkg/topology/topology.go`, `pkg/topology/topology_test.go`, `cmd/mdb/main.go`, `cmd/mdb/main_test.go`, `VERSION` (`2.2.0`), and `Changelog` (PR `#215`, 14,037 B).
- **Result**: `./bin/mdb version` -> `mdb version 2.2.0`; `./bin/mdb topologies` -> 16 alphabetical topologies; `unittest`, `test_config.sh`, `go test`, and `make build-go` pass.

---

### ACT-064 -- Extended `T11`-`T18` Empirical Matrix & V2 Sequential Benchmark Harness (Issues `#206`, `#208`, `#210`, `#212`)
- **Date**: `2026-11-19T16:48+01:00` | **Status**: `COMPLETED` | **Issues / PRs**: `#206`/`#207` (`ec88a73`), `#208`/`#209` (`ef47255`), `#210`/`#211` (`8113975`), `#212`/`#213` (`1756412`)
- **Request**: Land the sequential `T11`-`T18` extended test matrix and V2 benchmark harness (`E2`-`E4`, `H_append_only_insert`, `G_conc_c1..c32`, WAN `10/25/50ms`) across all 10 PostgreSQL topologies via atomic `< 15K` PRs.
- **Changes**: Added `scripts/test_pg_extended_matrix.sh` (13,161 B), `scripts/test_pg_extended_lib.py` (13,409 B), `scripts/bench_pg_v2_runner.sh` (11,080 B), and `scripts/bench_pg_v2_lib.py` (12,889 B).
- **Result**: All 4 PRs merged onto `main`; all shell scripts declare `set -euo pipefail` (mode `100755`); `unittest`, `go test`, and `make build-go` pass.

---

### ACT-063 -- PostgreSQL 17 Physical Streaming & Native Logical Topologies + Test Suites (Issues `#198`, `#200`, `#202`, `#204`)
- **Date**: `2026-11-19T16:43+01:00` | **Status**: `COMPLETED` | **Issues / PRs**: `#198`/`#199` (`4226130`), `#200`/`#201` (`d93ba3d`), `#202`/`#203` (`d430ee6`), `#204`/`#205` (`31e9f51`)
- **Request**: Land `pg-streaming` (async/sync physical WAL + `pg_promote()`) and `pg-logical` (uni-directional `pub_logical` -> `sub_logical`) compose stacks, setup scripts, and live-verified test suites.
- **Changes**: Added `docker-compose-pg-streaming.yml`, `scripts/pg_streaming/setup_pg_streaming.sh`, `tests/test_pg_streaming.sh`, `docker-compose-pg-logical.yml`, `scripts/pg_logical/setup_pg_logical.sh`, and `tests/test_pg_logical.sh`; purged scratch `reports/test_*_20261119_*` dumps.
- **Result**: All 4 PRs merged cleanly (`< 10 KB` each); `unittest`, `go test`, and `make build-go` pass.

---

### ACT-062 — Governance Registers & Empirical RCA Consolidation (Issue `#196`)
- **Date**: `2026-11-19T13:21+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#196` (`docs/issue-196-registers-v210`)
- **Request**: Record all v2.1.0 PostgreSQL multi-master actions (`ACT-054`–`ACT-062`), Phase 8 milestone, and all empirically verified RCAs (`RCA-049`–`RCA-053`), dead-ends (`IMP-009`), approximations (`APP-019`), and ideas (`IDEA-007`).
- **Changes**: Updated `docs/ACTION_LOGBOOK.md` and `docs/RCA_REGISTER.md`.
- **Result**: `unittest` (21 tests), `test_config.sh`, `go test ./...`, and `make build-go` pass.

---

### ACT-061 — Bilingual Multi-Master Documentation (`documentation/pg_multimaster{,_fr}.md`) (Issues `#192`, `#194`)
- **Date**: `2026-11-19T13:20+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#192`, `#194` (PRs `#193`, `#195`)
- **Request**: Document all 6 multi-master/distributed PostgreSQL topologies, `pg17-baseline`, empirical benchmark tables (`PG_SCALE=2`, Suites A–F), and observed SQLSTATE failure modes in English and French.
- **Changes**: Added `documentation/pg_multimaster.md`, `documentation/pg_multimaster_fr.md`, and links in `documentation/INDEX.md` and `documentation/INDEX_fr.md`.
- **Result**: Merged PRs `#193` (`1c68591`) and `#195` (`a2216e8`). All tests pass.

---

### ACT-060 — Makefile Targets, Go Topology Registry & `v2.1.0` Bump (Issues `#188`, `#190`)
- **Date**: `2026-11-19T13:18+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#188`, `#190` (PRs `#189`, `#191`)
- **Request**: Wire `<topo>-{up,down,status,logs,ps}`, `test-<topo>`, and `bench-pg-multimaster` in `Makefile`, register the 6 new topologies in `pkg/topology`, sync `cmd/mdb`, and release `2.1.0`.
- **Changes**: Updated `Makefile` (PR `#189`, `de204ec`); added `pkg/topology/pg_multimaster.go`, updated `topology.go`, `topology_test.go` (14 topologies), `VERSION` (`2.1.0`), `cmd/mdb/main.go`, `main_test.go`, and `Changelog` (PR `#191`, `3dc1419`).
- **Result**: `mdb version 2.1.0`, 14 topologies listed, `unittest`, `test_config.sh`, `go test`, and `make build-go` pass.

---

### ACT-059 — PG17 Baseline & Sequential Benchmark Harness (`PG_SCALE=2`) (Issues `#184`, `#186`)
- **Date**: `2026-11-19T13:13+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#184`, `#186` (PRs `#185`, `#187`)
- **Request**: Land `scripts/bench_pg_lib.py`, `scripts/bench_pg_multimaster.sh`, and `docker-compose-pg17-baseline.yml` executing Suites A–F (`pgbench`, `sysbench`, `tc netem 25ms`) sequentially across 8 topologies.
- **Changes**: Added `scripts/bench_pg_lib.py` (PR `#185`, `a44f96f`), `docker-compose-pg17-baseline.yml` and `scripts/bench_pg_multimaster.sh` (PR `#187`, `f1f254b`).
- **Result**: 56 empirical benchmark rows validated (`spock.delta_apply` 1,837.64 TPS / 0 drift; `tc netem 25ms` WAN collapse verified).

---

### ACT-054..058 — Six PostgreSQL Multi-Master & Distributed SQL PoCs + Limit Test Suites (Issues `#160`–`#182`)
- **Date**: `2026-11-19T13:11+01:00` · **Status**: `COMPLETED` · **Issues / PRs**: `#160`/`#161`, `#162`/`#163`, `#164`/`#165`, `#166`/`#167`, `#168`/`#169`, `#170`/`#171`, `#172`/`#173`, `#174`/`#175`, `#176`/`#177`, `#178`/`#179`, `#180`/`#181`, `#182`/`#183`
- **Request**: Land compose stacks, setup scripts, and live-verified functional + empirical limit test suites for `pg-birep`, `pgedge`, `bucardo`, `citus`, `cockroach`, and `yugabyte` via atomic `<15K` PRs.
- **Changes**: Added `docker-compose-{pg-birep,pgedge,bucardo,citus,cockroach,yugabyte}.yml`, `scripts/{pg_birep,pgedge,bucardo,citus,cockroach,yugabyte}/*`, and `tests/test_{pg_birep,pgedge,bucardo,citus,cockroach,yugabyte}.sh`.
- **Result**: All 12 PRs merged onto `main` (`0c56c65`), live limit tests captured exact SQLSTATEs (`23505`, `55000`, `0A000`, `40001`, `XCEXF`, `42601`, `57014`, `42501`), and zero orphan containers/scratch dumps left.

---

### ACT-053 — Security Leaks Remediation & Automated Release Distribution (Issue `#156`)
- **Date**: `2026-11-10T00:45+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#156` (`fix/issue-156-security-remediation-and-release-automation`)
- **Request**: Remediate leaked PAT in documentation/sourcery_ai_audit.md, remove hardcoded root password and SSH private key copying in Dockerfile and Makefile, untrack .env and supply .env.example, add .dockerignore, and deploy GitHub Actions release workflow with multi-arch Docker Hub publishing and package archives.
- **Changes**: Redacted 4 occurrences of leaked PAT in `documentation/sourcery_ai_audit.md`; removed `root:rootpass` and `COPY id_rsa*` from `Dockerfile`; removed `id_rsa` key generation in `Makefile`; untracked `.env` via `git rm --cached` and created `.env.example`; created `.dockerignore`; created `.github/workflows/release.yml`; added release & Docker Hub badges in `README.md` and `README_fr.md`.
- **Result**: `test_project_governance_rules.py` (5/5), `unittest` (21/21), `go test` (67/67), and `test_env.sh` passed cleanly. Zero plaintext tokens or hardcoded private keys remaining.

---

### ACT-052 — Enforce Systematic 9-Step GitHub Workflow and English-Only Policy (Issue `#154`)
- **Date**: `2026-11-02T10:10+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#154` (`docs/issue-154-enforce-9step-workflow-english-policy`)
- **Request**: Enforce systematic 9-step GitHub workflow (Steps 0-8) with literal `git add` and `git commit`, plus Section 5 English-only policy in AGENTS.md and .agents/AGENTS.md to satisfy project governance and adversarial tests.
- **Changes**: Updated `AGENTS.md` and `.agents/AGENTS.md` with explicit 9 steps (0 to 8) and strict English-only policy; updated registers.
- **Result**: `unittest` (21/21) and governance rules pass. PR diff strictly < 15,000 characters.

---

### ACT-051 — Patroni & PostgreSQL Docs Sync with CLI and Tests (Issue `#152`)
- **Date**: `2026-11-02T09:15+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#152` (`docs/issue-152-patroni-docs-sync`)
- **Request**: Sync Patroni & PG docs with ports (5000/5001/6432/7000/8008/2379), PGPASSWORD examples, mdb CLI commands, and 8 test groups; bump to 2.0.25.
- **Changes**: Updated `patroni_cluster.md`, `postgresql_support.md`, `README.md`, `Makefile`, `VERSION`, `cmd/mdb`; updated `Changelog` and registers.
- **Result**: `unittest` (21/21), `go test` (67/67), `test_config.sh` pass. Diff < 15k.

---

### ACT-050 — Mongo 8 TLS Parity & Script Resilience (Issue `#150`)
- **Date**: `2026-11-02T08:30+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#150` (`feat/issue-150-mongo8-tls-parity`)
- **Request**: Add Mongo 8 TLS mounts/flags, 3-tier run_mongosh, Makefile prereqs, RequiredCerts, tests.
- **Changes**: Added 3-tier run_mongosh in setup; mounted certs with requireTLS in compose; updated Makefile/Go topology; added tests; bumped to 2.0.24.
- **Result**: `unittest` (21/21), `go test` (67/67), `test_config.sh` pass. Diff < 15k.

---

### ACT-049 — Makefile English Localization, Build-Time Version Injection & Governance Enforcement (Issue `#148`)
- **Date**: `2026-11-02T07:45+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#148` (`feat/issue-148-makefile-version-governance`)
- **Request**: Translate Patroni cluster echoes in Makefile to English; inject main.version at compile-time via ldflags in Makefile build-go; synchronize cmd/mdb/main.go version to 2.0.23; expand governance tests in test_project_governance_rules.py to scan Makefile and conf/ for French strings and verify Go version synchronization.
- **Changes**: Localized 4 Patroni echo messages in `Makefile:21,25,29,33`; added `-X main.version=...` to `Makefile:591` `build-go`; updated `var version = "2.0.23"` in `cmd/mdb/main.go`; updated `TestResolveVersion` in `cmd/mdb/main_test.go`; extended `test_no_french_table_headers_remain` and added `test_version_synchronization_and_ldflags_injection` in `tests/test_project_governance_rules.py`; bumped `VERSION` to `2.0.23`; updated `Changelog`.
- **Result**: `python -m unittest discover -s tests -v` passed (20/20, 6 skipped); `go test -v ./...` passed (66/66); `make build-go` produced `bin/mdb` printing `mdb version 2.0.23`. PR diff size strictly < 15,000 characters.

---

### ACT-048 — Cluster Guides Sync, Mongo 8 PKI & Runner Import Hardening (Issue `#146`)
- **Date**: `2026-11-02T07:15+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#146` (`doc/issue-146-cluster-guides-sync`)
- **Request**: Sync cluster guides (InnoDB, PgPool, Mongo) with tests & TLS; harden `gen_ssl_mongo.sh`, `mysql_docker.py`, and `Makefile`.
- **Changes**: Updated `innodb_cluster.md`, `pgpool_cluster.md`, `mongo_replicaset.md`, `INDEX.md`, `gen_ssl_mongo.sh`, `mysql_docker.py`, `Makefile`, `VERSION` (2.0.22), and `Changelog`.
- **Result**: All tests passed: `go test` (66/66), `unittest` (19/19), `test_config.sh`, `test_secure_password.sh` (34/34), `mdb pki verify all`. Diff < 15K.

---

### ACT-047 — Parameterize Cluster Replication Credentials, Audit Conf Scripts & Enforce Go English Governance (Issue `#144`)
- **Date**: `2026-11-02T06:45+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#144` (`fix/issue-144-cluster-creds-conf-audit`)
- **Request**: Source `.env` and parameterize `REPL_USER`/`REPL_PASS` in `conf/innodb-cluster/setup_cluster.sh` and `scripts/pgpool/setup_replication.sh`; add `conf/**/*.sh` scripts to `tests/test_config.sh` with `set -euo pipefail` checks; extend `tests/test_project_governance_rules.py` to audit `conf/**/*.sh` and assert no French strings remain in Go packages.
- **Changes**: Sourced `.env` and parameterized credentials in `conf/innodb-cluster/setup_cluster.sh` and `scripts/pgpool/setup_replication.sh`; added conf scripts and strict error handling check to `tests/test_config.sh`; added `conf` directory to `test_all_bash_scripts_have_set_euo_pipefail` and added `test_no_french_strings_in_go_packages` in `tests/test_project_governance_rules.py`; bumped `VERSION` to `2.0.21`; updated `Changelog`.
- **Result**: `go test -v ./...` passed (66/66), `python -m unittest discover -s tests -v` passed (19/19, 6 skipped), `bash tests/test_config.sh` passed, `bash tests/test_secure_password.sh` passed (34/34). PR diff size strictly < 15,000 characters.

---

### ACT-046 — Sysbench MYSQL_PWD Env Injection, Go CLI Version Sync & Default Password Alignment (Issue `#142`)
- **Date**: `2026-11-02T06:15+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#142` (`fix/issue-142-sysbench-pwd-version-sync`)
- **Request**: Pass `MYSQL_PWD` via `env` slice in `SysbenchRunner.Run`, replace French fallback password in `pkg/config/config.go` with `"rootpass"`, synchronize `cmd/mdb/main.go` version with `VERSION` via `resolveVersion()`, and add unit tests.
- **Changes**: Injected `MYSQL_PWD` in `env` in `pkg/bench/sysbench.go`; updated `mockExecutor` and added env assertion in `pkg/bench/sysbench_test.go`; replaced default password with `"rootpass"` in `pkg/config/config.go` and asserted in `pkg/config/config_test.go`; bumped `version = "2.0.20"` and added `resolveVersion()` in `cmd/mdb/main.go`; added `TestResolveVersion` in `cmd/mdb/main_test.go`; bumped `VERSION` to `2.0.20`; updated `Changelog`.
- **Result**: `go test -v ./...` passed (66/66), `python -m unittest discover -s tests -v` passed (18/18, 6 skipped), `bash tests/test_config.sh` passed, `bash tests/test_secure_password.sh` passed (34/34). PR diff size strictly < 15,000 characters.

---

### ACT-045 — MongoVerifier TLS Fallback, Mongo8 PKI & Container SANs (Issue `#140`)
- **Date**: `2026-11-02T05:45+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#140` (`fix/issue-140-mongo-tls-pki-mongo8`)
- **Request**: Add TLS fallback in MongoVerifier, add mongo8 and Compose container SANs in PKIEngine and scripts, and add unit tests.
- **Changes**: Added 4-tier TLS fallback in `pkg/dbclient/mongo.go`; decoupled arg check in `postgres_mongo_test.go`; added tests in `dbclient_test.go` and `cert_test.go`; added `mongo8` and container SANs in `cert.go` and `scripts/gen_ssl*.sh`; bumped `VERSION` to `2.0.19`; updated `Changelog`.
- **Result**: `go test` (76/76), `unittest` (18/18), `test_config` pass. PR diff < 15k.

---

### ACT-042 — Go mdb CLI, Automation Scripts Reference & README Governance Sync (Issue `#138`)
- **Date**: `2026-11-02T05:00+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#138` (`doc/issue-138-cli-scripts-readme`)
- **Request**: Fully document the compiled Go `mdb` CLI (v2.0), utility automation scripts (`gen_pki.sh`, `run_mysqltuner.sh`, `aggregate_reports.sh`), and synchronize `README.md` with living governance registers and updated project directory structure.
- **Changes**: Added `make build-go` and `make test-go` to General Commands in `README.md`; added `## 🚀 Go mdb CLI Orchestrator (v2.0)` with commands table and `## 📜 Project Governance & Living Registers` in `README.md`; updated Project Structure tree with `cmd/mdb/`, `pkg/`, `go.mod`, and `docs/`; documented `scripts/gen_pki.sh`, `scripts/run_mysqltuner.sh`, `scripts/aggregate_reports.sh`, and Go CLI command reference in `documentation/scripts.md`; bumped `VERSION` to `2.0.18`; updated `Changelog`.
- **Result**: All test suites pass cleanly (`test_project_governance_rules.py`, `unittest`, `test_secure_password.sh`, `test_config.sh`, `go test -v ./...`). PR diff size strictly < 15,000 characters.

---

### ACT-041 — Architecture Port Reconciliation, Makefile Parity & Governance Index (Issue `#136`)
- **Date**: `2026-11-02T04:55+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#136` (`doc/issue-136-ports-makefile-index`)
- **Request**: Correct documented ports (Galera Node 1 SSH 24001, MariaDB Replication 3411-3413), deduplicate Makefile commands (remove duplicate `make start` and phantom `pgpass`/`pgclient`, add `postgres15`, Go CLI, HA clusters, and E2E targets), and expand Governance table in documentation index.
- **Changes**: Replaced `22001` with `24001` in `documentation/architecture.md`; replaced `3611-3613` with `3411-3413` in `documentation/supported_products.md` and `documentation/supported_products_fr.md`; cleaned `documentation/makefile.md` (removed line 10 duplicate `make start` and phantom `pgpass`/`pgclient`, added `postgres15`, Go CLI, HA cluster targets, and E2E targets); expanded Governance table in `documentation/INDEX.md` with links to `AGENTS.md`, `ACTION_LOGBOOK.md`, `RCA_REGISTER.md`, and project governance rules; bumped `VERSION` to `2.0.17`; updated `Changelog`.
- **Result**: All test suites pass cleanly (`test_project_governance_rules.py`, `unittest`, `test_secure_password.sh`, `test_config.sh`, `go test -v ./...`). PR diff size strictly < 15,000 characters.

---

### ACT-040 — Patroni Scripts, Perf Reports Localization & Governance Rule Expansion (Issue `#134`)
- **Date**: `2026-11-02T04:20+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#134` (`fix/issue-134-patroni-perf-french-cleanup`)
- **Request**: Localize French comments in Patroni scripts and HTML cards in Galera/Replication perf tests; expand governance rule `test_no_french_table_headers_remain`.
- **Changes**: Localized comments in `scripts/patroni/entrypoint_etcd.sh` and `generate_certs.sh`; localized HTML titles and captions in `tests/test_perf_galera.sh` and `test_perf_repli.sh`; expanded `test_no_french_table_headers_remain` regex; bumped `VERSION` to `2.0.16`; updated `Changelog`.
- **Result**: All test suites pass cleanly (`test_project_governance_rules.py`, `unittest`, `test_secure_password.sh`, `test_profiles.sh`, `test_config.sh`, `go test`). PR diff < 15,000 chars.

---

### ACT-039 — Provider Options Pipeline Operator Precedence & Test Suites English Localization (Part 1) (Issue `#132`)
- **Date**: `2026-11-02T04:10+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#132` (`fix/issue-132-complete-english-localization`)
- **Request**: Fix operator precedence in `tests/test_galera.sh:290` and translate French HTML labels in Galera and HAProxy test suites while respecting the strict < 15,000 diff character limit.
- **Changes**: Moved `| xargs` before `|| true` in `tests/test_galera.sh:290`; translated French HTML headers and labels in `tests/test_galera.sh`; translated latency labels in `tests/test_haproxy_galera.sh`; bumped `VERSION` to `2.0.15`; updated `Changelog`.
- **Result**: `tests/test_project_governance_rules.py` (6/6), `unittest discover` (18/18, 6 skipped), `tests/test_secure_password.sh` (34/34), `tests/test_profiles.sh`, `tests/test_config.sh`, and `go test -v ./...` (63/63) passed cleanly. PR diff size < 15,000 characters.

---

### ACT-038 — HAProxy Galera Localization & English Governance Rule (Issue `#130`)
- **Date**: `2026-11-02T03:28+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#130` (`fix/issue-130-haproxy-governance-rule`)
- **Request**: Enforce English-only policy across HAProxy Galera test suite and add automated governance rule `test_no_french_table_headers_remain` (Finding 5 completion).
- **Changes**: Localized Markdown and HTML report table headers, status cards, and comments in `tests/test_haproxy_galera.sh`; added `test_no_french_table_headers_remain` in `tests/test_project_governance_rules.py`; bumped `VERSION` to `2.0.14`; updated `Changelog`.
- **Result**: `tests/test_project_governance_rules.py` (6/6), `unittest discover` (17/17, 6 skipped), `tests/test_secure_password.sh` (34/34), `tests/test_profiles.sh`, `tests/test_config.sh`, and `go test -v ./...` (63/63) passed cleanly. PR diff size < 15,000 characters.

---

### ACT-037 — Galera & Replication Test Suites English Localization (Issue `#128`)
- **Date**: `2026-11-02T03:22+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#128` (`fix/issue-128-galera-repli-localization`)
- **Request**: Enforce English-only policy across Galera and Replication test suites (Finding 5 remediation part 2).
- **Changes**: Localized Markdown and HTML report table headers and section titles in `tests/test_galera.sh`, `tests/test_repli.sh`, and `tests/test_lb_galera.sh`; bumped `VERSION` to `2.0.13`; updated `Changelog`.
- **Result**: `tests/test_project_governance_rules.py` (5/5), `unittest discover` (17/17, 6 skipped), `tests/test_secure_password.sh` (34/34), `tests/test_profiles.sh`, `tests/test_config.sh`, and `go test -v ./...` (63/63) passed cleanly. PR diff size < 15,000 characters.

---

### ACT-036 — Patroni & MariaDB Scripts English Localization (Issue `#126`)
- **Date**: `2026-11-02T03:15+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#126` (`fix/issue-126-english-localization`)
- **Request**: Enforce English-only policy across Patroni and MariaDB startup scripts (Finding 5 remediation part 1).
- **Changes**: Localized French comments and echo messages in `scripts/patroni/entrypoint_etcd.sh`, `scripts/patroni/entrypoint_node.sh`, `scripts/patroni/generate_certs.sh`, `scripts/start_mariadb.sh`; bumped `VERSION` to `2.0.12`; updated `Changelog`.
- **Result**: `tests/test_project_governance_rules.py` (5/5), `unittest discover` (17/17, 6 skipped), `tests/test_secure_password.sh` (34/34), `tests/test_profiles.sh`, `tests/test_config.sh`, and `go test -v ./...` (63/63) passed cleanly. PR diff size < 15,000 characters.

---

### ACT-035 — Test Script Strict Mode Safeguards & Runtime Crash Remediation (Issue `#124`)
- **Date**: `2026-11-02T03:00+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#124` (`fix/issue-124-strict-guards-and-localization`)
- **Request**: Remediate latent script exits under `set -euo pipefail` identified during Milestone 2 gate review (Finding 4 remediation).
- **Changes**: Replaced `((MATCH_COUNT++))` with `MATCH_COUNT=$((MATCH_COUNT + 1))` in `tests/test_galera.sh:80`; guarded duplicate key insert command substitution with `|| true` in `tests/test_galera.sh:250`; guarded provider options grep with `|| true` in `tests/test_galera.sh:290`; guarded pre-flight replication grep checks with `|| true` in `tests/test_repli.sh:82-83`; initialized associative arrays with `declare -A hosts_count=()` in `tests/test_lb_galera.sh:45` and `declare -A FAILOVER_COUNT=()` in `tests/test_haproxy_galera.sh:127`; guarded `get_latency()` in `tests/test_haproxy_galera.sh:81`; bumped `VERSION` to `2.0.11`; updated `Changelog`.
- **Result**: `tests/test_project_governance_rules.py` (5/5), `unittest discover` (17/17, 6 skipped), `tests/test_secure_password.sh` (34/34), `tests/test_profiles.sh`, `tests/test_config.sh`, and `go test -v ./...` (63/63) passed cleanly. PR diff size < 15,000 characters.

---

### ACT-034 — Test Suites Strict Error Handling, Arithmetic Guards & Governance Scanner (Issue `#122`)
- **Date**: `2026-11-02T02:25+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#122` (`fix/issue-122-tests-strict-mode-and-governance`)
- **Request**: Enforce `set -euo pipefail` across remaining test suites (`tests/test_galera.sh`, `tests/test_repli.sh`, `tests/test_lb_galera.sh`, `tests/test_haproxy_galera.sh`, `tests/test_mongo_rs.sh`, `tests/test_perf_galera.sh`, `tests/test_perf_repli.sh`, `tests/test_secure_password.sh`), harden arithmetic increments and associative array lookups under strict mode, and add automated governance rule `test_all_bash_scripts_have_set_euo_pipefail` in `tests/test_project_governance_rules.py`.
- **Changes**: Added `set -euo pipefail` to 8 test suites; guarded associative array lookups `${hosts_count[$host]:-0}` and incremented safely; added `test_all_bash_scripts_have_set_euo_pipefail` asserting 100% shell compliance across `scripts/` and `tests/`; bumped `VERSION` to `2.0.10`; updated `Changelog`.
- **Result**: `tests/test_project_governance_rules.py` (5/5), `unittest discover` (17/17), `tests/test_secure_password.sh` (34/34), `tests/test_profiles.sh`, `tests/test_config.sh`, and `go test -v ./...` (63/63) passed cleanly. PR diff size < 15,000 characters.

---

### ACT-033 — Bash Strict Error Handling, Profiles Quoting & Governance Rule (Issue `#120`)
- **Date**: `2026-11-02T02:00+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#120` (`fix/issue-120-strict-bash-and-profiles-quoting`)
- **Request**: Enforce `set -euo pipefail` across remaining scripts (Finding 4), fix heredoc quoting in `gen_profiles.sh` (M1 remediation), fix arithmetic increments under strict mode, and add governance rule.
- **Changes**: Fixed heredoc unescaping bug in `gen_profiles.sh`; added strict mode across 17 scripts; converted `((var++))` and guarded array indexing in tests; added `test_all_bash_scripts_have_set_euo_pipefail` in `tests/test_project_governance_rules.py`; bumped `VERSION` to `2.0.9`.
- **Result**: `test_project_governance_rules.py` (5/5), `test_config.sh`, `test_profiles.sh`, `test_secure_password.sh` (34/34), `unittest` (17/17), and `go test` (63/63) passed cleanly.

---

### ACT-032 (ACT-015) — Core Test Suite and Script Fixes (Issue `#118`)
- **Date**: `2026-11-02T01:25+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#118` (`fix/issue-118-core-test-script-fixes`)
- **Request**: Remediate Cycle 1 Findings 1, 2A, 3, and 7 across core test suite and scripts (unauthenticated mariadb conflict call, mongo perf TLS fallback, Galera SSH port 24001 and quoted aliases, test_config subshell loss & compose validation, duplicate .env parser).
- **Changes**: Authenticated conflict test and guarded `wait $PID1 || true` in `test_galera.sh`; standard POSIX `.env` sourcing in `test_galera.sh` and `test_repli.sh`; 3-tier TLS fallback in `test_perf_mongo.sh`; synced Galera SSH port 24001 and quoted `MYSQL_PWD` in `gen_profiles.sh` and `docker-compose-galera.yml`; process substitution, `RET=1` on missing scripts, and 8 compose files check in `test_config.sh`; bumped `VERSION` to `2.0.8` and updated `Changelog`.
- **Result**: `tests/test_config.sh` passed (41 checks), `tests/test_profiles.sh` passed, `tests/test_secure_password.sh` passed (34/34), `python -m unittest discover -s tests -v` passed (16/16), `go test -v ./...` passed (63/63), PR diff < 15,000 characters.

---

### ACT-031 — Obsolete Legacy Scripts Cleanup (Issue `#116`)
- **Date**: `2026-11-02T00:45+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#116` (`chore/issue-116-remove-dead-scripts`)
- **Request**: Remove obsolete temporary workaround scripts `scripts/apply_fix_2.sh` and `scripts/fix_issue.sh` (#7B).
- **Changes**: Removed `scripts/apply_fix_2.sh` and `scripts/fix_issue.sh`; bumped `VERSION` to `2.0.7`; updated `Changelog`.
- **Result**: `tests/test_config.sh` passed, `python -m unittest discover -s tests -v` passed (16/16), `go test -v ./...` passed (63/63), PR diff strictly < 15,000 characters.

---

### ACT-030 — Performance/HAProxy Container Resolution & Safe .env Sourcing (Issue `#114`)
- **Date**: `2026-11-02T00:35+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#114` (`fix/issue-114-perf-container-resolution-env`)
- **Request**: Resolve performance/HAProxy container resolution and safe .env sourcing across all remaining scripts (#3, #6).
- **Changes**: Dynamically resolved container names with fallback in `tests/test_perf_galera.sh`, `tests/test_perf_repli.sh`, and `tests/test_haproxy_galera.sh`; replaced fragile `export $(grep ... | xargs)` with safe shell sourcing in `scripts/gen_profiles.sh`, `scripts/setup_repli.sh`, `scripts/patroni/generate_certs.sh`, `tests/test_innodb_cluster.sh`, `tests/test_lb_galera.sh`, `tests/test_patroni.sh`, and `tests/test_pgpool.sh`; bumped `VERSION` to `2.0.6` and updated `Changelog`.
- **Result**: `python -m unittest discover -s tests -v` passed (16/16), `go test -v ./...` passed (63/63), all bash test suites passed, PR diff strictly < 15,000 characters.

---

### ACT-029 — Dynamic Container Resolution, Credential Protection & Python 3.11 CI Compatibility (Issue `#112`)
- **Date**: `2026-11-02T00:20+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#112` (`fix/issue-112-bash-scripts-cleanup`)
- **Request**: Resolve container prefix mismatch, physical backup credential exposure, and Python 3.11 syntax error (#3, #6).
- **Changes**: Dynamically resolved container names with fallback in `scripts/backup_logical.sh`, `scripts/backup_physical.sh`, `scripts/restore_logical.sh`, `scripts/restore_physical.sh`, `tests/test_failover.sh`, and `tests/test_backup_restore.sh`; replaced CLI `--password` with `MYSQL_PWD` in `backup_physical.sh`; fixed f-string syntax in `interactive_runner.py:224`; bumped `VERSION` to `2.0.5` and updated `Changelog`.
- **Result**: `python -m unittest discover -s tests -v` passed (16/16), `go test -v ./...` passed (63/63), all bash test suites passed, PR diff strictly < 15,000 characters.

---

### ACT-028 — Go Sysbench Connection Credentials & Report Wrapper Cleanup (Issue `#110`)
- **Date**: `2026-11-02T00:05+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#110` (`fix/issue-110-go-sysbench-report`)
- **Request**: Resolve Ponytail audit remediation findings for Go packages (#4, #7A).
- **Changes**: Defaulted `cfg.User = "root"` and passed driver/credentials/host/port flags in `pkg/bench/sysbench.go`; supplied `User: "root"` in `cmd/mdb/main.go`; deleted redundant package-level wrappers `AddStepSummary`, `WriteJSONTelemetry`, `RenderHTMLReport` from `pkg/report/report.go`; updated tests in `pkg/bench/sysbench_test.go` and `pkg/report/report_test.go`; bumped `VERSION` to `2.0.4` and updated `Changelog`.
- **Result**: `go test -v ./...` passed (63/63), `python -m unittest discover -s tests -v` passed (16/16), PR diff strictly < 15,000 characters.

---

### ACT-027 — Python Runners Core Fixes: Operator Precedence, Pipe Deadlock, Alias Prefix & CSPRNG (Issue `#108`)
- **Date**: `2026-11-01T23:45+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#108` (`fix/issue-108-runners-cli-fixes`)
- **Request**: Resolve Ponytail audit remediation findings for Python runners (#1, #2, #5, #8).
- **Changes**: Fixed operator precedence & stderr buffer deadlock in `interactive_runner.py`; fixed `UnboundLocalError`, image tags check, alias prefix filtering & CSPRNG in `mysql_docker.py`; added unit test suite in `tests/test_python_runners.py`; bumped `VERSION` to `2.0.3` and updated `Changelog`.
- **Result**: `python -m unittest discover -s tests -v` passed (16/16), `test_secure_password.sh` passed (34/34), PR diff strictly < 15,000 characters.

---

### ACT-026 — Align `start_mariadb.sh` Init User with Root for `0600` Host SSL Keys & Bound Galera CI Startup (Issue `#106`)
- **Date**: `2026-11-01T00:16+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#106` (`fix/issue-106-start-mariadb-ssl-uid-and-galera-ci`)
- **Request**: Fix MariaDB initialization failure when reading host-mounted `0600` `/etc/mysql/ssl/server-key.pem` (`uid=1001`) and bound Galera readiness checks in CI.
- **Changes**: Updated `scripts/start_mariadb.sh` to run `mariadb-install-db` and temporary initialization `mariadbd` with `--user=root --wsrep-provider=none` and `COUNTER=$((COUNTER + 1))`; updated `Makefile` (`up-galera` and `inject-employee-galera`) with bounded 60-attempt readiness checks, supervisor log diagnostics on failure, and fast `employees` schema fixture in CI.
- **Result**: Galera 3-node cluster bootstraps cleanly in CI and `make mysqltuner-galera` completes deterministically; PR diff strictly < 15,000 characters.

---

### ACT-025 — Pre-Chown Temporary CSR/CNF Cleanup in `gen_pki.sh` & Containerized Galera CLI Calls (Issue `#104`)
- **Date**: `2026-11-01T00:09+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#104` (`fix/issue-104-gen-pki-cleanup-and-galera-ci`)
- **Request**: Fix `rm: cannot remove './ssl/pgpool/san.cnf': Permission denied` after Docker `chown 999:999` in `scripts/gen_pki.sh`, and containerize Galera `mariadb` calls and `test_db` submodule init in `Makefile`.
- **Changes**: Moved `rm -f "$CFG" "$DIR"/*.csr "$DIR"/*.srl "$DIR"/t.csr` before the `CHOWN_U` block in `scripts/gen_pki.sh` and added `keyUsage` extensions; updated `up-galera` and `inject-employee-galera` in `Makefile` to run `mariadb` inside `galera_01`/`galera_02`/`galera_03` containers and initialize `test_db` submodule when absent.
- **Result**: `make gen-ssl-all`, `make check-ssl-all`, and CI stages execute cleanly without host permission or missing host binary errors; PR diff strictly < 15,000 characters.

---

### ACT-024 — Resolve POSIX 126 Permission Denied on `scripts/gen_pki.sh` in CI TLS Generation (Issue `#102`)
- **Date**: `2026-11-01T00:04+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#102` (`fix/issue-102-gen-pki-exec-permissions`)
- **Request**: Fix GitHub Actions CI run `41247154340` failing at Step #4 (`Generate and Check TLS Certificates`) with `scripts/gen_pki.sh: Permission denied` (POSIX error 126).
- **Changes**: Updated `scripts/gen_ssl.sh`, `scripts/gen_ssl_innodb.sh`, `scripts/gen_ssl_mongo.sh`, `scripts/gen_ssl_patroni.sh`, and `scripts/gen_ssl_pgpool.sh` to invoke `exec bash "$(dirname "$0")/gen_pki.sh"` explicitly so execution never depends on filesystem executable bits. Updated `docs/ACTION_LOGBOOK.md` (`ACT-024`) and `docs/RCA_REGISTER.md` (`RCA-022`).
- **Result**: `make gen-ssl-all` and `make check-ssl-all` succeed across all 5 database topologies without POSIX 126 errors; PR diff strictly < 15,000 characters.

---

### ACT-023 — Ponytail v2.0.0 Audit Remediation Part 2: Makefile, CI Go Gate, Setup Script & HAProxy Pinning (Issue `#100`)
- **Date**: `2026-10-31T23:10+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#100` (`fix/issue-100-makefile-ci-compose`)
- **Request**: Resolve Ponytail Audit findings #4, #5, #6, #8, and #9 across `Makefile`, `scripts/setup_repli.sh`, and Docker Compose files.
- **Changes**: Fixed `DB_SERVICE`/`DB_CONTAINER` in `Makefile` (`client:`), replaced 7 `-p` flags with `MYSQL_PWD`, wired `mdb pki verify all` into `check-ssl-all` and `test-go`/`unittest` into `test-config` (executed by CI), defined `PASS` in `scripts/setup_repli.sh`, and pinned `haproxy:lts` in `docker-compose-galera.yml`, `docker-compose-repli.yml`, and `docker-compose-pgpool.yml`. Bumped `VERSION` to `2.0.2`.
- **Result**: `go test -v ./...` passed (64/64), Python unit tests passed (10/10), PR diff < 15,000 chars.

---

### ACT-022 — Ponytail v2.0.0 Audit Remediation Part 1: Go Runtime Wiring & Topology Bootstrap (Issue `#98`)
- **Date**: `2026-10-31T23:04+01:00` · **Status**: `COMPLETED` · **Issue / Branch**: `#98` (`fix/issue-98-go-runtime-wiring`)
- **Request**: Resolve Ponytail Audit findings #1, #2, #3, and #7 on the v2.0.0 Go codebase.
- **Changes**: Updated `cmd/mdb/main.go` (`defaultContainer`, `resolveContainer`, `loadPassword`, `runner.NewPipeline` in `report`), `pkg/docker/client.go` (`extractComposeEnv`), `pkg/topology/` (`WithSetupScript` and Galera bootstrap), `VERSION` (`2.0.1`), and `Changelog`.
- **Result**: `go test -v ./...` passed (64/64), Python unit tests passed (10/10), PR diff < 15,000 chars.

---

### ACT-021 — Release v2.0.0: Golang Migration, Makefile Integration & Governance (Issue `#96`)
- **Date**: `2026-10-31T02:30+01:00`
- **Status**: `COMPLETED`
- **Issue / Branch**: Issue `#96` (`feat/issue-96-release-v200-makefile-governance`)
- **Request**: Complete Milestone 4 of the Golang Migration roadmap: Makefile targets (`build-go`, `test-go`), bump `VERSION` to `2.0.0`, write v2.0.0 release notes in `Changelog`, update living registers.
- **Changes**:
  - Added `build-go` and `test-go` targets to [`Makefile`](../Makefile) with help text and `.PHONY` entries.
  - Bumped version in [`cmd/mdb/main.go`](../cmd/mdb/main.go) and [`VERSION`](../VERSION) to `2.0.0`.
  - Added comprehensive v2.0.0 release notes to [`Changelog`](../Changelog).
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) (Phase 7 and `ACT-021`) and [`docs/RCA_REGISTER.md`](RCA_REGISTER.md) (`APP-007`).
- **Result**: `make test-go` passed (63 tests across 9 packages), `wsl go test -race ./...` passed with 0 data races, Python unit tests passed (100%), PR diff strictly < 15,000 characters.

---

### ACT-020 — Embedded HTML Report Template and CLI Subcommand (Issue `#94`)
- **Date**: `2026-10-31T02:26+01:00`
- **Status**: `COMPLETED`
- **Issue / Branch**: Issue `#94` (`feat/issue-94-embedded-html-reporter-cli`)
- **Request**: Embedded HTML template aggregator in `pkg/report` and `mdb report` subcommand in `cmd/mdb/main.go`.
- **Changes**: Created `pkg/report/templates/report.html`; added `RenderHTML` and `SaveHTML` to `pkg/report/report.go`; updated `pkg/report/report_test.go`; added `report` subcommand to `cmd/mdb/main.go`; bumped `VERSION` to `1.3.43`; updated `Changelog`.
- **Result**: `go test -v ./...` passed (63 tests), race detector passed with 0 data races, diff strictly < 15,000 characters.

---

### ACT-019 — Structured JSON Telemetry Engine and Summary Aggregator (Issue `#92`)
- **Date**: `2026-10-31T02:20+01:00`
- **Status**: `COMPLETED`
- **Issue / Branch**: Issue `#92` (`feat/issue-92-structured-telemetry-html-report`)
- **Request**: Structured telemetry model, JSON serialization, and summary calculation in `pkg/report`.
- **Changes**: Created `pkg/report/report.go`, `pkg/report/report_test.go`; bumped `VERSION` to `1.3.42`; updated `Changelog`.
- **Result**: `go test -v ./...` passed (62 tests), race detector passed with 0 data races, diff strictly < 15,000 characters.

---

### ACT-018 — Sysbench Benchmark Runner & CLI Integration (Issue `#90`)
- **Date**: `2026-10-31T02:08+01:00`
- **Status**: `COMPLETED`
- **Issue / Branch**: Issue `#90` (`feat/issue-90-sysbench-runner-cli`)
- **Request**: Sysbench benchmark runner and regex metric parser (`pkg/bench`), CLI `test` and `bench` subcommands in `cmd/mdb/main.go`.
- **Changes**: Created `pkg/bench/sysbench.go`, `pkg/bench/sysbench_test.go`; updated `cmd/mdb/main.go`; bumped `VERSION` to `1.3.41`; updated `Changelog`.
- **Result**: `go test -v ./...` passed (100%), race detector passed with 0 data races, governance tests passed, PR diff strictly < 15,000 characters.

---

### ACT-017 — Concurrent Step Execution Pipeline (Issue `#88`)
- **Date**: `2026-10-31T02:00+01:00`
- **Status**: `COMPLETED`
- **Issue / Branch**: Issue `#88` (`feat/issue-88-concurrent-runner-pipeline`)
- **Request**: Concurrent step execution pipeline with dependency resolution, timeouts, and callbacks.
- **Changes**: Created `pkg/runner/step.go`, `runner.go`, `runner_test.go`; bumped `VERSION` to `1.3.40`; updated `Changelog`.
- **Result**: `go test -v ./...` passed (100%), race detector passed with 0 data races, diff < 15,000 characters.

---

### ACT-016 — PostgreSQL and MongoDB Cluster Verification Drivers (Issue `#86`)
- **Date**: `2026-10-31T01:50+01:00`
- **Status**: `COMPLETED`
- **Issue / Branch**: Issue `#86` (`feat/issue-86-postgres-mongo-verifiers`)
- **Request**: Verification drivers for PostgreSQL (Patroni, PgPool) and MongoDB (ReplicaSet).
- **Changes**: Created `pkg/dbclient/postgres.go`, `mongo.go`, tests; bumped `VERSION` to `1.3.39`; updated `Changelog`.
- **Result**: `go test -v ./...` passed (100%), 0 data races, governance tests passed, PR diff < 15,000 characters.

---

### ACT-015 — Pure-Go Database Verification Drivers (Issue `#84`)
- **Date**: `2026-10-31T01:35+01:00`
- **Status**: `COMPLETED`
- **Issue / Branch**: Issue `#84` (`feat/issue-84-dbclient-verification-drivers`)
- **Request**: Pure-Go database verification drivers (`pkg/dbclient`) for MySQL/MariaDB with `Verifier` interface and hermetic tests.
- **Changes**: Created `pkg/dbclient/dbclient.go`, `mysql.go`, `dbclient_test.go`; bumped `VERSION` to `1.3.38`; updated `Changelog`.
- **Result**: `go test -v ./...` passed (100%), 0 data races, governance tests passed, PR diff strictly < 15,000 characters.

---

### ACT-014 — Declarative Topology Engine & CLI Integration (Issue `#82`)
- **Date**: `2026-10-31T01:15+01:00`
- **Status**: `COMPLETED`
- **Issue / Branch**: Issue `#82` (`feat/issue-82-topology-engine-cli`)
- **Request**: Declarative topology definitions (`pkg/topology`) and CLI lifecycle commands (`up`, `down`, `status`, `topologies`) in `cmd/mdb/main.go`.
- **Changes**: Created `pkg/topology/topology.go`, `standalone.go`, `galera.go`, `repli.go`, `patroni.go`, `pgpool.go`, `innodb.go`, `mongo.go`; wrote tests in `topology_test.go`; updated `cmd/mdb/main.go`; bumped `VERSION` to `1.3.37`; updated `Changelog`.
- **Result**: `go test -v ./...` passed (100%), race detector passed with 0 data races, tests passed, PR diff strictly < 15,000 characters.

---

### ACT-013 — Docker Engine & Compose Wrapper with Mock Runner (Issue `#80`)
- **Date**: `2026-10-31T01:05+01:00`
- **Status**: `COMPLETED`
- **Issue / Branch**: Issue `#80` (`feat/issue-80-docker-wrapper-client`)
- **Request**: Docker Engine and Compose wrapper (`pkg/docker`) with `CommandRunner` and hermetic mock runner.
- **Changes**: Created `pkg/docker/client.go`, `compose.go`, `docker_test.go`; bumped `VERSION` to `1.3.36`; updated `Changelog`.
- **Result**: `go test -v ./...` passed, race detector passed (0 races), PR diff strictly < 15,000 characters.

---

### ACT-012 — Native PKI Engine Error Propagation and Verify All Remediation (Issue `#78`)
- **Date**: `2026-10-31T01:00+01:00`
- **Status**: `COMPLETED`
- **Issue / Branch**: Issue `#78` (`feat/issue-78-docker-wrapper-pki-fixes`)
- **Request**: Fix error shadowing in `GenerateTopologyCerts` and `VerifyTopologyCerts`, add `"all"` topology support to `VerifyTopologyCerts`, add unit tests for corrupted certificates and invalid directories, and add `bin/` to `.gitignore`.
- **Changes**: Updated `pkg/pki/cert.go` to support `VerifyTopologyCerts("all")` and preserve errors from `save` and `VerifyCertBytes`; added test coverage in `pkg/pki/cert_test.go`; added `bin/` and `*.exe` to `.gitignore`; bumped `VERSION` to `1.3.35`; updated `Changelog`.
- **Result**: `go test -v ./...` passed (100%), race detector passed with 0 data races, `python -m unittest discover -s tests -v` passed, PR diff strictly < 15,000 characters.

---

### ACT-011 — Native Pure-Go x509 PKI Engine with SAN and CLI Integration (Issue `#76`)
- **Date**: `2026-10-31T00:35+01:00`
- **Status**: `COMPLETED`
- **Issue / Branch**: Issue `#76` (`feat/issue-76-golang-native-pki`)
- **Request**: Native x509 PKI engine (pkg/pki) with SAN, RSA 2048, combined PEM, and mdb pki CLI.
- **Changes**: Created `pkg/pki/cert.go` for multi-topology cert generation; integrated `pki` in `cmd/mdb/main.go`; added tests in `pkg/pki/cert_test.go`; bumped `VERSION` to `1.3.34`; updated `Changelog`.
- **Result**: `go test -v ./...` passed (100%), `go build ./...` succeeded, `python -m unittest discover -s tests -v` passed, PR diff strictly < 15,000 characters.

---

### ACT-010 — Milestone 1: Golang Scaffolding, CLI Entry Point, and Typed Config Loader (Issue `#74`)
- **Date**: `2026-10-31T00:25+01:00`
- **Status**: `COMPLETED`
- **Issue / Branch**: Issue `#74` (`feat/issue-74-golang-scaffolding-pki`)
- **Request**: Implement Milestone 1 Go scaffolding: go.mod scaffolding, cmd/mdb CLI entry point, and pkg/config typed loader.
- **Changes**: Initialized `go.mod` (module `github.com/jmrenouard/multi-db-docker-env`); created `cmd/mdb/main.go` with `version` and `config` commands; built `pkg/config/config.go` with `.env` parser and validation; added comprehensive unit tests in `pkg/config/config_test.go`; bumped `VERSION` to `1.3.33`; updated `Changelog`.
- **Result**: `go test -v ./...` passed (100%), `go build ./...` succeeded, `python -m unittest discover -s tests -v` passed without regression, PR diff strictly < 15,000 characters.

---

### ACT-009 — Migrate Mongo, PgPool, and Patroni SSL Scripts to Unified PKI Generator (Issue `#72`)
- **Date**: `2026-10-30T23:58+01:00`
- **Status**: `COMPLETED`
- **Issue / Branch**: Issue `#72` (`feat/issue-72-migrate-remaining-ssl-wrappers`)
- **Request**: Migrate `scripts/gen_ssl_mongo.sh`, `scripts/gen_ssl_pgpool.sh`, and `scripts/gen_ssl_patroni.sh` to delegate to unified `scripts/gen_pki.sh` with `--force` bypass, strict `0600` key permissions, and SAN extensions.
- **Changes**: Converted `gen_ssl_mongo.sh` and `gen_ssl_pgpool.sh` to delegate to `gen_pki.sh` with `--force` support; added fallback to `gen_pki.sh` in `gen_ssl_patroni.sh`; updated `VERSION` to `1.3.32`; updated `Changelog`.
- **Result**: `make check-ssl-all` validated all 5 topologies; `make test-config` and unit tests passed; PR diff strictly < 15,000 characters.

---

### ACT-008 — OpenSSL PKI Certificate Generators Consolidation (Issue `#70`)
- **Date**: `2026-10-30T23:50+01:00`
- **Status**: `COMPLETED`
- **Issue / Branch**: Issue `#70` (`feat/issue-70-unified-pki-generator`)
- **Request**: Consolidate five OpenSSL certificate generators (`gen_ssl.sh`, `gen_ssl_innodb.sh`, `gen_ssl_mongo.sh`, `gen_ssl_patroni.sh`, `gen_ssl_pgpool.sh`) into unified `scripts/gen_pki.sh` with Subject Alternative Name (SAN) support and strict `0600` key permissions while preserving existing script entry points as thin wrappers.
- **Changes**: Created `scripts/gen_pki.sh` with SAN extensions, multi-mode certificate topologies (`mariadb`, `standard`, `single`), combined PEM generation, and configurable file ownership/permissions (`0600`/`0644`); converted wrapper scripts into one-line delegators with `--force` bypass; updated `VERSION` to `1.3.31`; updated `Changelog`.
- **Result**: `make check-ssl-all` validated all 5 topologies; `tests/test_security_ssl.sh` passed; `make test-config` passed (100%); PR diff strictly < 15,000 characters.

---

### ACT-007 — Ponytail Audit Remediation across Python, Bash and Test Scripts (Issue `#68`)
- **Date**: `2026-10-30T22:30+01:00`
- **Status**: `COMPLETED`
- **Issue / Branch**: Issue `#68` (`fix/issue-68-ponytail-audit-remediation`)
- **Request**: Resolve 10 Ponytail audit remediation findings across legacy Python, Bash, and test scripts (R1).
- **Changes**: Fixed CLI prompt blocking in `interactive_runner.py`; fixed `except e:`, missing argument, and password exposure in `mysql_docker.py`; improved metric extraction in `scripts/aggregate_reports.sh`; safeguarded `.env` and error handling in `tests/test_galera.sh` and `test_repli.sh`; consolidated PKI generator in `scripts/gen_pki.sh`; bumped `VERSION` to `1.3.30`; updated `Changelog`.
- **Result**: `make test-config`, governance, and security regression tests passed; PR diff strictly < 15,000 characters.

---

### ACT-006 — Add Governance Tests for Consolidated Registers and English Language (Issue `#66`)
- **Date**: `2026-10-30T22:50+01:00`
- **Status**: `COMPLETED`
- **Issue / Branch**: Issue `#66` (`test/issue-66-consolidated-governance-test`)
- **Request**: Add unit test coverage in `tests/test_project_governance_rules.py` asserting that `ROADMAP.md` and `POTENTIAL_ISSUES.md` redirect to living registers and that English language is strictly enforced.
- **Changes**: Added `test_roadmap_and_potential_issues_consolidated_in_english` in [`tests/test_project_governance_rules.py`](../tests/test_project_governance_rules.py); bumped [`VERSION`](../VERSION) to `1.3.29`; updated [`Changelog`](../Changelog).
- **Result**: `python -m unittest discover -s tests -v` passing (100%), PR diff strictly within `< 15,000` characters limit (`~2,400` chars).

---

### ACT-005 — Redirect POTENTIAL_ISSUES.md to Consolidated RCA Register (Issue `#64`)
- **Date**: `2026-10-30T22:48+01:00`
- **Status**: `COMPLETED`
- **Issue / Branch**: Issue `#64` (`docs/issue-64-redirect-potential-issues`)
- **Request**: Replace obsolete root `POTENTIAL_ISSUES.md` with an explicit redirection pointer to `docs/RCA_REGISTER.md`.
- **Changes**: Replaced [`POTENTIAL_ISSUES.md`](../POTENTIAL_ISSUES.md) content with pointer note; bumped [`VERSION`](../VERSION) to `1.3.28`; updated [`Changelog`](../Changelog).
- **Result**: `python -m unittest discover -s tests -v` passing (100%), PR diff strictly within `< 15,000` characters limit (`~8,200` chars).

---

### ACT-004 — Consolidate Potential Issues into RCA Register (Issue `#62`)
- **Date**: `2026-10-30T22:47+01:00`
- **Status**: `COMPLETED`
- **Issue / Branch**: Issue `#62` (`docs/issue-62-consolidate-rca-register`)
- **Request**: Consolidate all historical anomalies, warnings, technical debt, and Sourcery AI resolutions from `POTENTIAL_ISSUES.md` into `docs/RCA_REGISTER.md`.
- **Changes**:
  - Expanded [`docs/RCA_REGISTER.md`](RCA_REGISTER.md) with `RCA-003` to `RCA-014`, `IMP-004` to `IMP-005`, and `APP-003`.
  - Bumped [`VERSION`](../VERSION) to `1.3.27`; updated [`Changelog`](../Changelog).
- **Result**: `python -m unittest discover -s tests -v` passing (100%), PR diff strictly within `< 15,000` characters limit (`~8,500` chars).

---

### ACT-003 — Redirect ROADMAP.md to Consolidated Action Logbook (Issue `#60`)
- **Date**: `2026-10-30T22:46+01:00`
- **Status**: `COMPLETED`
- **Issue / Branch**: Issue `#60` (`docs/issue-60-redirect-roadmap-md`)
- **Request**: Replace obsolete root `ROADMAP.md` with an explicit redirection pointer to `docs/ACTION_LOGBOOK.md`.
- **Changes**: Replaced [`ROADMAP.md`](../ROADMAP.md) content with pointer note; bumped [`VERSION`](../VERSION) to `1.3.26`; updated [`Changelog`](../Changelog).
- **Result**: `python -m unittest discover -s tests -v` passing (100%), PR diff strictly within `< 15,000` characters limit (`~11,540` chars).

---

### ACT-002 — Merge Strategic Roadmap into Unified Action Logbook (Issue `#58`)
- **Date**: `2026-10-30T22:45+01:00`
- **Status**: `COMPLETED`
- **Issue / Branch**: Issue `#58` (`docs/issue-58-merge-roadmap-into-action-logbook`)
- **Request**: Merge `ROADMAP.md` into `docs/ACTION_LOGBOOK.md` to establish a single unified source of truth for roadmap phases, milestones, and living action history.
- **Changes**:
  - Integrated Executive Phase Progress Dashboard (Phases 1-6) and Detailed Milestones into [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md).
  - Replaced [`ROADMAP.md`](../ROADMAP.md) with an explicit redirection pointer to [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md).
  - Updated [`Changelog`](../Changelog) and bumped [`VERSION`](../VERSION) to `1.3.25`.
- **Result**: `python -m unittest discover -s tests -v` passing (100%), PR diff strictly under `< 15,000` characters limit.

---

### ACT-001 — Reintegrate CIS Benchmarks Dev Rules and Governance Framework (Issue `#58` pre-work)
- **Date**: `2026-10-30T22:35+01:00`
- **Status**: `COMPLETED`
- **Issue / Branch**: `main` (commit `b7c664e`)
- **Request**: Reintegrate development and governance rules from the CIS Benchmarks Tools project (`AGENTS.md`, `.agents/AGENTS.md`, `.agents/rules/`, `03_execution_rules.md`, `04_best_practices.md`, `docs/ACTION_LOGBOOK.md`, `docs/RCA_REGISTER.md`, and `tests/test_project_governance_rules.py`).
- **Changes**: Created root [`AGENTS.md`](../AGENTS.md), workspace [`.agents/AGENTS.md`](../.agents/AGENTS.md), rule files in [`.agents/AGENTS.md`](../.agents/AGENTS.md), root `03_execution_rules.md` and `04_best_practices.md` (later consolidated into [`.agent/rules/`](../.agent/rules/03_execution_rules.md)), [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md), [`docs/RCA_REGISTER.md`](RCA_REGISTER.md), and automated test suite [`tests/test_project_governance_rules.py`](../tests/test_project_governance_rules.py).
- **Result**: 3/3 governance unit tests passed, PR diff strictly within `< 15,000` characters.
