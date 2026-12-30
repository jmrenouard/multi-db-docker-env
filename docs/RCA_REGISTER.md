# RCA Register — Errors, Technical Dead-Ends, Approximations & Unimplemented Ideas

> **Governance Rule ([`AGENTS.md`](../AGENTS.md) §4 & [`.agents/rules/project-governance.md`](../.agents/rules/project-governance.md))**:
> This register guarantees full engineering traceability for the **Multi-DB Docker Environment** project. It **MUST be systematically updated on every request, every change, and every result** across its four sections:
> 1. **Errors & Bugs Encountered (Root Cause Analysis — RCA)**
> 2. **Technical Dead-Ends & Abandoned Leads (`IMP`)**
> 3. **Current Approximations & Simplifying Assumptions (`APP`)**
> 4. **Unimplemented Ideas & Future Roadmap (`IDEA`)**

---

## 1. Errors & Bugs Encountered (Root Cause Analysis — RCA)

### RCA-001 — Permission Denied on Directory Cleanup via Makefile (`make clean-galera`, `make clean-repli`)
- **Date / Linked Action**: `2026-08-01` (PR #31)
- **Observed Symptom**: `rm -rf datadir_*` failed with `Permission denied` when executed on the host without `sudo`.
- **Root Cause Analysis (5 Whys)**:
  1. *Why did cleanup fail?* Files inside `datadir_*` are generated and owned by `root` (or container `mysql`/`postgres` UID) inside Docker.
  2. *Why does the host user lack access?* Host user is non-root without direct write access to root-owned files.
  3. *Why not require `sudo`?* Requiring `sudo` breaks automated CI pipelines and unprivileged workstations.
- **Applied Change / Fix**: Wrapped cleanup operations in a lightweight alpine container runner (`docker run --rm -v $(PWD):/work alpine rm -rf /work/datadir_*`).
- **Result & Non-Regression Test**: `make clean-galera` and `make clean-repli` execute cleanly without root permission errors.

### RCA-002 — Subprocess `FileNotFoundError` on Host when Database CLI Binaries are Absent
- **Date / Linked Action**: `2026-10-30` (`ACT-001`)
- **Observed Symptom**: Running `unittest` on Windows hosts without local `mysql` or `psql` clients in PATH crashed with `FileNotFoundError: [WinError 2]`.
- **Root Cause Analysis (5 Whys)**:
  1. *Why did tests crash?* `tests/test_lab.py` called `subprocess.run(["mysql", ...])` unconditionally.
  2. *Why was `mysql` absent?* Workstations running Docker often do not install native database client binaries on the host OS.
  3. *Why did other test scripts not crash?* Shell tests run inside bash or test container scripts.
- **Applied Change / Fix**: Handled `FileNotFoundError` defensively in `run_mysql_query()` and `run_pg_query()` returning a safe failed `CompletedProcess`, allowing tests to skip gracefully when clients are missing.
- **Result & Non-Regression Test**: `python -m unittest discover -s tests -v` runs without unhandled process exceptions.

### RCA-003 — Root Password Mismatch in Galera & Replication Scripts (`init-permissions.sql`)
- **Date / Linked Action**: `2026-08-01` (PR #32)
- **Observed Symptom**: Galera and master-slave replication nodes failed to authenticate during container initialization.
- **Root Cause Analysis**: `init-permissions.sql` hardcoded `rootpass` for `root@'%'`, whereas `.env` defines `DB_ROOT_PASSWORD`.
- **Applied Change / Fix**: Removed hardcoded password; `start_mariadb.sh` sets root password dynamically from `MARIADB_ROOT_PASSWORD`.
- **Result & Non-Regression Test**: Replication nodes bootstrap and authenticate correctly across all topologies.

### RCA-004 — Missing `CREATE USER` for `root@%` in MariaDB Setup
- **Date / Linked Action**: `2026-08-01` (PR #33)
- **Observed Symptom**: `GRANT ... TO 'root'@'%'` failed because `mariadb-install-db` only creates `root@localhost`.
- **Applied Change / Fix**: Added `CREATE USER IF NOT EXISTS 'root'@'%'` before all `GRANT` statements in `init-permissions.sql`.
- **Result & Non-Regression Test**: `test_repli.sh` passes user privilege checks on all replicas.

### RCA-005 — Permissive TLS Key Permissions in `gen_ssl_pgpool.sh`
- **Date / Linked Action**: `2026-08-01` (Sourcery AI alert / PR #56)
- **Observed Symptom**: `gen_ssl_pgpool.sh` applied `chmod 666` on private keys and `777` on directories.
- **Applied Change / Fix**: Enforced `chmod 600` on private keys and `chmod 755` on certificate directories with Docker fallback.
- **Result & Non-Regression Test**: Verified via `test_pgpool.sh` and SSL permission audit.

### RCA-006 — Insecure Password on CLI Warning in Test Logs
- **Date / Linked Action**: `2026-08-01` (PR #25, #26)
- **Observed Symptom**: `[Warning] Using a password on the command line interface can be insecure` polluted test output.
- **Applied Change / Fix**: Switched all test scripts and Make targets to use `MYSQL_PWD` and `PGPASSWORD` environment variables.
- **Result & Non-Regression Test**: Clean test logs across 32/32 tests in `test_secure_password.sh`.

### RCA-007 — Nested Source Regression in `mysql96` with `employees` Schema
- **Date / Linked Action**: `2026-08-01` (PR #28)
- **Observed Symptom**: Data injection skipped on `mysql96` due to schema syntax incompatibilities with `employees`.
- **Applied Change / Fix**: Makefile and tests automatically inject the standard `sakila` dataset for `mysql96`.
- **Result & Non-Regression Test**: `test_lab.py` and `test_employees_schema` validate row counts for either `employees` or `sakila`.

### RCA-008 — Deprecated MariaDB 11.8 Options in Configuration Templates
- **Date / Linked Action**: `2026-08-01` (PR #29)
- **Observed Symptom**: `--innodb-file-per-table` and `--innodb-flush-method` triggered deprecation warnings in MariaDB 11.8.
- **Applied Change / Fix**: Removed obsolete parameters from `gcustom_*.cnf`.
- **Result & Non-Regression Test**: MariaDB 11.8 starts cleanly without warning banners.

### RCA-009 — Missing Error Traps in Makefile SSL Setup Targets
- **Date / Linked Action**: `2026-08-01` (Sourcery AI alert / PR #54)
- **Observed Symptom**: SSL generation failures in `test-all-topologies` were ignored by `make`, continuing with broken certs.
- **Applied Change / Fix**: Appended explicit `|| exit 1` error guards to SSL prerequisite targets in `Makefile`.
- **Result & Non-Regression Test**: Build fails fast if any certificate step exits non-zero.

### RCA-010 — Silent Copy Failures in `scripts/gen_ssl_patroni.sh`
- **Date / Linked Action**: `2026-08-01` (Sourcery AI alert / PR #38)
- **Observed Symptom**: Certificate copy commands had `|| true`, masking file copy errors.
- **Applied Change / Fix**: Removed `|| true` masks and added explicit error verification on all copy steps.
- **Result & Non-Regression Test**: Zero silent copy failures across Patroni certificate setups.

### RCA-011 — Fragile HTML Report Parsing in `scripts/aggregate_reports.sh`
- **Date / Linked Action**: `2026-08-01` (Sourcery AI alert / PR #41)
- **Observed Symptom**: Unquoted paths broke on whitespace, and unconstrained `grep` counts produced false totals.
- **Applied Change / Fix**: Quoted all path variables and used `grep -oiw` with word boundaries.
- **Result & Non-Regression Test**: Accurate pass/fail counters in `make test-all-report`.

### RCA-012 — Masked Failures in MySQLTuner CI Target (`|| true`)
- **Date / Linked Action**: `2026-08-01` (Sourcery AI alert / PR #22)
- **Observed Symptom**: `mysqltuner-all` reported success in CI even when sub-audits failed.
- **Applied Change / Fix**: Removed error masking in Makefile and CI workflow.
- **Result & Non-Regression Test**: CI halts immediately on any tuning test failure.

### RCA-013 — Duplicated InnoDB Group Replication Wait Loop
- **Date / Linked Action**: `2026-08-01` (Sourcery AI alert / PR #55)
- **Observed Symptom**: 60s Group Replication `ONLINE` state polling was duplicated between setup and test scripts.
- **Applied Change / Fix**: Extracted shared `wait_for_innodb_gr_online` helper in `tests/lib/common.sh`.
- **Result & Non-Regression Test**: DRY replication wait loop with unified timeout and diagnostic output.

### RCA-014 — Chained Mongo Exec Fallbacks Duplicating Options
- **Date / Linked Action**: `2026-08-01` (Sourcery AI alert / PR #57)
- **Observed Symptom**: Chained `docker exec` calls in `conf/mongo-rs/setup_rs.sh` duplicated CLI arguments.
- **Applied Change / Fix**: Refactored command dispatch into a clean bash array iteration.
- **Result & Non-Regression Test**: Compact, readable container invocation with zero repetition.

---

### RCA-015 — Syntax Crash and Insecure Password Leakage in Legacy Scripts
- **Date / Linked Action**: `2026-10-30` (`ACT-007` / Issue `#68`)
- **Observed Symptom**: `mysql_docker.py` syntax error on `except e:` and exposed `-p"{password}"` in aliases; `interactive_runner.py` blocked CLI on input.
- **Root Cause Analysis (5 Whys)**:
  1. *Why?* Unbound exception name `e` and inline password flags in shell alias generation.
- **Applied Change / Fix**: Replaced `except e:` with `except Exception as e:`, injected `MYSQL_PWD` in aliases, deferred interactive prompts to `main()`, and improved metric extraction in `scripts/aggregate_reports.sh`.
- **Result & Non-Regression Test**: All tests passed (`test_secure_password.sh`, `test_project_governance_rules.py`, `make test-config`).

---

### RCA-016 — OpenSSL Certificate Generation Fragmentation and Missing SAN Extensions
- **Date / Linked Action**: `2026-10-30` (`ACT-008` / Issue `#70`)
- **Observed Symptom**: Five distinct scripts duplicated OpenSSL certificate generation logic with inconsistent subject naming, missing Subject Alternative Name (SAN) extensions on multi-node topologies, and divergent file permissions.
- **Root Cause Analysis (5 Whys)**:
  1. *Why?* Each database topology was introduced incrementally with its own customized copy of OpenSSL CLI commands.
  2. *Why?* OpenSSL options varied slightly between engines (MongoDB combined PEM, PostgreSQL postgres UID ownership, MySQL client certs).
- **Applied Change / Fix**: Consolidated PKI generator into `scripts/gen_pki.sh` with standard SAN extensions, configurable modes (`mariadb`, `standard`, `single`), combined PEM output, and strict `0600` key permissions, converting existing scripts to lightweight wrappers.
- **Result & Non-Regression Test**: `make check-ssl-all` validated all 5 topologies; `tests/test_security_ssl.sh` passed 100%.

---

### RCA-017 — Incomplete Delegation and Permission Fragmentation in Multi-DB SSL Scripts
- **Date / Linked Action**: `2026-10-30` (`ACT-009` / Issue `#72`)
- **Observed Symptom**: MongoDB, PostgreSQL PgPool-II, and Patroni SSL generator scripts retained legacy OpenSSL code with unaligned flags and skipped `--force` handling.
- **Root Cause Analysis (5 Whys)**:
  1. *Why?* Migration was split atomically to remain strictly under the 15,000 PR diff character limit.
- **Applied Change / Fix**: Migrated `gen_ssl_mongo.sh` and `gen_ssl_pgpool.sh` to delegate to `gen_pki.sh` with `--force` bypass and strict permissions; added fallback in `gen_ssl_patroni.sh`.
- **Result & Non-Regression Test**: `make check-ssl-all` validated all 5 topologies; `tests/test_security_ssl.sh` passed 100%.

---

### RCA-018 — Error Shadowing and Missing "all" Support in Native PKI Engine
- **Date / Linked Action**: `2026-10-31` (`ACT-012` / Issue `#78`)
- **Observed Symptom**: Fuzzing and adversarial stress testing revealed that `mdb pki verify all` returned `unknown topology: all`, write failures in `GenerateTopologyCerts` silently returned nil error, and certificate verification failures returned `Verify failed: <nil>`.
- **Root Cause Analysis (5 Whys)**:
  1. *Why did verify all fail?* `VerifyTopologyCerts` only queried `topoMap` directly and omitted the `"all"` iteration logic present in `GenerateTopologyCerts`.
  2. *Why was the write error masked?* In `GenerateTopologyCerts`, `if err != nil || save(...) != nil { return nil, err }` evaluated `save(...) != nil` as true when `err` was still `nil`, returning `nil, nil`.
  3. *Why was verify error `<nil>`?* In `VerifyTopologyCerts`, `if err != nil || p.VerifyCertBytes(...) != nil { return false, err }` returned `false, nil` because `err` was from `os.ReadFile`.
- **Applied Change / Fix**: Added loop for `"all"` topology verification, uncoupled error evaluations into discrete statements checking and returning the specific non-nil error, and added comprehensive unit test assertions in `pkg/pki/cert_test.go`.
- **Result & Non-Regression Test**: `go test -v ./pkg/pki` passes 100%, and tampered certificates correctly fail with non-nil descriptive error diagnostics.

---

### RCA-019 — Multi-Engine Database Health Verification in Containerized Clusters
- **Date / Linked Action**: `2026-10-31` (`ACT-015` / Issue `#84`)
- **Observed Symptom**: Verifying topologies previously required separate shell scripts or heavy external Go drivers.
- **Root Cause Analysis (5 Whys)**:
  1. *Why?* Engines expose distinct diagnostic commands (`wsrep_%`, replication status).
  2. *Why avoid external SDKs?* Heavy drivers bloat binary size and require live database daemons.
- **Applied Change / Fix**: Unified `Verifier` interface and pure-Go `CommandExecutor` abstraction with structured parsers.
- **Result & Non-Regression Test**: Hermetic unit tests in `pkg/dbclient/dbclient_test.go`.

---

### RCA-020 — Container Name Mismatch, Missing .env Password & Compose --env Flag in Go CLI
- **Date / Linked Action**: `2026-10-31` (`ACT-022` / Issue `#98`)
- **Observed Symptom**: `mdb test`/`report` used placeholder container names without `.env` password, and `RealCommandRunner` passed invalid `--env` flag to `docker compose`.
- **Root Cause Analysis**: Hermetic mocks did not validate live `docker-compose-*.yml` container names or `docker compose` CLI flag syntax.
- **Applied Change / Fix**: Aligned `defaultContainer`, added `resolveContainer`/`loadPassword` and `runner.NewPipeline` in `cmd/mdb/main.go`, extracted `--env` into `cmd.Env` in `pkg/docker/client.go`, and added setup scripts in `pkg/topology`.
- **Result & Non-Regression Test**: Verified via `cmd/mdb/main_test.go`, `pkg/docker/docker_test.go`, and `pkg/topology/topology_test.go` (64/64 Go tests passing).

---

### RCA-021 — Uninitialized Variables in `make client`, Unbound `$PASS` in `setup_repli.sh` & Missing Go CI Step
- **Date / Linked Action**: `2026-10-31` (`ACT-023` / Issue `#100`)
- **Observed Symptom**: `make client` failed because `DB_SERVICE`/`DB_CONTAINER` were not initialized in its subshell; `scripts/setup_repli.sh` referenced `$PASS` under `set -euo pipefail` when only `DB_PASS` was set; `Makefile` `inject-data`/`test-all` used `-p` flags; `test-config` did not invoke Go/Python unit tests in CI.
- **Root Cause Analysis**: Incremental migrations left residual CLI password flags in `Makefile` and a variable rename mismatch (`DB_PASS` vs `PASS`) in `setup_repli.sh`.
- **Applied Change / Fix**: Initialized `DB_SERVICE`/`DB_CONTAINER` in `client:`, replaced all 7 `-p` flags in `Makefile` with `-e MYSQL_PWD`, defined `PASS="$DB_PASS"` in `scripts/setup_repli.sh`, wired `test-go` and `unittest` into `Makefile` `test-config`, and pinned `haproxy:lts` across Compose files.
- **Result & Non-Regression Test**: Verified via `go test -v ./...` (64/64) and `python -m unittest discover -s tests -v` (10/10).

---

### RCA-022 — POSIX 126 `Permission denied` on `scripts/gen_pki.sh` During CI TLS Certificate Generation
- **Date / Linked Action**: `2026-11-01` (`ACT-024` / Issue `#102`)
- **Observed Symptom**: GitHub Actions run `41247154340` failed at Step #4 (`Generate and Check TLS Certificates`) with `./scripts/gen_ssl.sh: line 31: exec: .../scripts/gen_pki.sh: cannot execute: Permission denied` (`make: *** [Makefile:860: gen-ssl] Error 126`).
- **Root Cause Analysis (5 Whys)**:
  1. *Why did `make gen-ssl-all` fail?* Because `gen_ssl.sh` executed `exec "$(dirname "$0")/gen_pki.sh"` directly and Linux returned `EACCES` (POSIX 126).
  2. *Why did Linux return `EACCES`?* Because `scripts/gen_pki.sh` was stored in the Git tree with mode `100644` (non-executable) rather than `100755`.
  3. *Why did all 5 `gen_ssl*.sh` wrappers rely on the executable bit?* Because they invoked `gen_pki.sh` directly via `exec` without prefixing `bash`.
- **Applied Change / Fix**: Updated `scripts/gen_ssl.sh`, `scripts/gen_ssl_innodb.sh`, `scripts/gen_ssl_mongo.sh`, `scripts/gen_ssl_patroni.sh`, and `scripts/gen_ssl_pgpool.sh` to invoke `exec bash "$(dirname "$0")/gen_pki.sh"`, ensuring portable execution regardless of filesystem mode bits, and restored mode `100755` on `scripts/gen_pki.sh` and `scripts/aggregate_reports.sh`.
- **Result & Non-Regression Test**: Verified via `make gen-ssl-all` and `make check-ssl-all` in CI.

---

### RCA-023 — Post-Chown `rm: Permission denied` on `ssl/pgpool` Temporary Files & Host `mariadb` CLI Assumption in CI
- **Date / Linked Action**: `2026-11-01` (`ACT-025` / Issue `#104`)
- **Observed Symptom**: Run `41251104195` failed with `rm: cannot remove './ssl/pgpool/san.cnf': Permission denied` in `gen-ssl-pgpool`, and `up-galera`/`inject-employee-galera` relied on host `mariadb` and pre-initialized `test_db`.
- **Root Cause Analysis (5 Whys)**:
  1. *Why did `rm -f` fail on `./ssl/pgpool/san.cnf`?* Because `scripts/gen_pki.sh` ran `docker run ... chown -R 999:999 /ssl && chmod 755 /ssl` *before* unlinking temporary `.cnf`/`.csr`/`.srl` files, transferring directory write permissions away from the non-root runner (`uid=1001`).
  2. *Why did `up-galera` and `inject-employee-galera` risk failure on CI runners?* Because `ubuntu-latest` does not pre-install `mariadb-client` on the host or check out submodules by default.
- **Applied Change / Fix**: Moved `rm -f "$CFG" "$DIR"/*.csr "$DIR"/*.srl "$DIR"/t.csr` prior to the `CHOWN_U` block in `scripts/gen_pki.sh` and containerized `mariadb` execution in `up-galera` and `inject-employee-galera` with automatic `test_db` submodule initialization in `Makefile`.
- **Result & Non-Regression Test**: Verified via `make gen-ssl-all`, `make check-ssl-all`, and full CI workflow execution.

---

### RCA-024 — MariaDB Init Failure on Host-Mounted `0600` SSL Key (`uid=1001` vs `uid=999`) & Unbounded Wait Loop in `up-galera`
- **Date / Linked Action**: `2026-11-01` (`ACT-026` / Issue `#106`)
- **Observed Symptom**: During `make mysqltuner-galera` in CI, `galera_01` started `supervisord` (`sshd`), but `mariadbd` exited during initialization while `up-galera` waited indefinitely at `Waiting for Node 1 to start...`.
- **Root Cause Analysis (5 Whys)**:
  1. *Why did `up-galera` wait indefinitely?* Because `mariadbd` failed during initial bootstrap inside `scripts/start_mariadb.sh` and `autorestart=false` left `supervisord` running only `sshd`.
  2. *Why did temporary `mariadbd` fail during initialization?* Because `start_mariadb.sh` invoked `mariadbd --user=mysql --wsrep-on=OFF` (`uid=999`), which loaded `/etc/mysql/conf.d/ssl.cnf` (`/etc/mysql/ssl/server-key.pem`, mode `0600` owned by host `runner` `uid=1001`) and `/etc/mysql/mariadb.conf.d/999_custom.cnf` (`wsrep_provider`).
  3. *Why did final startup succeed as `root` while init failed?* Because line 96 used `exec mariadbd --user=root`, whereas lines 18 and 25 used `--user=mysql` without `--wsrep-provider=none`.
- **Applied Change / Fix**: Aligned `scripts/start_mariadb.sh` init commands to `--user=root` with `--wsrep-provider=none` and `COUNTER=$((COUNTER + 1))`, bounded `up-galera` readiness polling to 60 attempts with supervisor log output, and added fast CI fixture injection for `inject-employee-galera`.
- **Result & Non-Regression Test**: Verified via `make mysqltuner-galera` and full GitHub Actions CI pipeline.

---

### RCA-025 — Operator Precedence Bug, Subprocess Deadlock, Variable Unbound & PRNG Insecurity
- **Date / Linked Action**: `2026-11-01` (`ACT-027` / Issue `#108`)
- **Observed Symptom**: (1) `interactive_runner.py` prompt evaluated `cont != 'o' if L == 'fr' else 'y'` as `'y'` in English, ignoring `'n'`; (2) `run_command` deadlocked on >64KB stderr output; (3) `mysql_docker.py` raised `UnboundLocalError`/`IndexError` on missing/untagged containers and wiped `db10` when removing `db1`; (4) `generate_password` used MT19937 PRNG.
- **Root Cause Analysis (5 Whys)**:
  1. *Precedence & Deadlock*: `!=` binds tighter than `if...else`, evaluating to `'y'`; reading stdout to EOF before stderr saturated OS pipe buffers.
  2. *Unbound Variable & Alias Substring*: Missing container left `container` unbound before tag lookup; substring match removed overlapping alias prefixes.
- **Applied Change / Fix**: Fixed precedence to `if cont != ('o' if L == 'fr' else 'y'): return`; drained stderr concurrently via background thread; guarded container/image tags in `remove_environment` and filtered exact alias prefixes; switched to `secrets.choice`; added unit tests in `tests/test_python_runners.py`.
- **Result & Non-Regression Test**: `python -m unittest discover -s tests -v` (16/16), `test_secure_password.sh` (34/34).

---

### RCA-026 — Missing Database Driver/Credentials in Sysbench Invocation & Redundant Report Wrappers
- **Date / Linked Action**: `2026-11-02` (`ACT-028` / Issue `#110`)
- **Observed Symptom**: (1) `sysbench` commands failed when targeting password-protected or custom-port database containers due to missing `--db-driver=mysql`, `--mysql-user`, `--mysql-password`, `--mysql-host`, `--mysql-port`; (2) `pkg/report/report.go` maintained dead package-level functions (`AddStepSummary`, `WriteJSONTelemetry`, `RenderHTMLReport`) duplicating `*Report` methods.
- **Root Cause Analysis (5 Whys)**:
  1. *Why did sysbench fail on authenticated instances?* `SysbenchRunner.Run` only passed `--threads` and `--time`, leaving driver, user, password, host, and port unset.
  2. *Why were redundant report wrappers present?* Early prototype CLI design exposed package-level helpers before the consolidated `Report` struct methods were finalized.
- **Applied Change / Fix**: Defaulted `cfg.User = "root"` in `NewSysbenchRunner`, injected `--db-driver=mysql` and connection flags in `SysbenchRunner.Run`, supplied `User: "root"` in `cmd/mdb/main.go`, removed redundant wrappers from `pkg/report/report.go`, and updated tests.
- **Result & Non-Regression Test**: Verified via `go test -v ./...` (63/63) and `python -m unittest discover -s tests -v` (16/16).

---

### RCA-027 — Hardcoded Backup Container Prefixes, CLI Password Leak & Python 3.11 Syntax Error
- **Date / Linked Action**: `2026-11-02` (`ACT-029` / Issue `#112`)
- **Observed Symptom**: Backup, restore, and failover scripts failed on root Docker Compose runs due to hardcoded container prefixes (`mariadb-`), `backup_physical.sh` exposed passwords in `ps aux`, and `interactive_runner.py:224` crashed on Python <=3.11 with `SyntaxError`.
- **Root Cause Analysis (5 Whys)**:
  1. *Why did container checks fail?* Docker Compose names containers with the directory prefix (`multi-db-docker-env-`) when run from root.
  2. *Why was password exposed on CLI?* `mariabackup` was invoked with `--password` rather than reading `MYSQL_PWD` from the environment.
  3. *Why did Python 3.11 fail?* Python <=3.11 disallows backslashes inside f-string `{...}` expressions.
- **Applied Change / Fix**: Dynamically resolved container names with fallback in `scripts/backup_logical.sh`, `scripts/backup_physical.sh`, `scripts/restore_logical.sh`, `scripts/restore_physical.sh`, `tests/test_failover.sh`, and `tests/test_backup_restore.sh`; passed `-e MYSQL_PWD` to `docker exec` in `backup_physical.sh`; removed escaped quote in `interactive_runner.py:224`.
- **Result & Non-Regression Test**: All tests passed: `python -m unittest discover -s tests -v` (16/16), `go test -v ./...` (63/63), `bash tests/test_secure_password.sh` (34/34), `bash tests/test_backup_restore.sh` (8/8), `bash tests/test_failover.sh`.

---

### RCA-028 — Hardcoded Perf/HAProxy Node Names & Fragile xargs .env Parsing
- **Date / Linked Action**: `2026-11-02` (`ACT-030` / Issue `#114`)
- **Observed Symptom**: `test_perf_galera.sh`, `test_perf_repli.sh`, and `test_haproxy_galera.sh` failed on root Compose deployments due to hardcoded container names (`mariadb-galera_0*-1`, `mariadb-mariadb_0*-1`); 7 remaining scripts used `export $(grep -v '^#' .env | xargs)` which broke on spaces, inline quotes, and empty/comment-only lines.
- **Root Cause Analysis (5 Whys)**:
  1. *Why did node lookups fail?* Compose names containers `multi-db-docker-env-*` from repository root.
  2. *Why did xargs break?* `xargs` splits arguments on whitespace and mishandles quoted strings or comments.
- **Applied Change / Fix**: Dynamically resolved node names with fallback in `test_perf_galera.sh`, `test_perf_repli.sh`, and `test_haproxy_galera.sh`; replaced `xargs` with `if [ -f .env ]; then set -a; . ./.env; set +a; fi` across `gen_profiles.sh`, `setup_repli.sh`, `patroni/generate_certs.sh`, `test_innodb_cluster.sh`, `test_lb_galera.sh`, `test_patroni.sh`, and `test_pgpool.sh`.
- **Result & Non-Regression Test**: All tests pass: `python -m unittest discover -s tests -v` (16/16), `go test -v ./...` (63/63), `bash tests/test_env.sh`, `bash tests/test_config.sh`, `bash tests/test_security_ssl.sh`, `bash tests/test_profiles.sh`.

---

### RCA-029 (RCA-012) — Unauthenticated MariaDB Conflict Call, Missing Mongo Perf TLS Fallback & Config Subshell Loss
- **Date / Linked Action**: `2026-11-02` (`ACT-032` / Issue `#118`)
- **Observed Symptom**: (1) `test_galera.sh:222` omitted credentials/SSL flags, failing with silent `Access denied`; (2) `test_perf_mongo.sh:59` failed on TLS-enabled Mongo; (3) `test_config.sh:105` subshell loop lost `add_result` calls and omitted `RET=1`; (4) `docker-compose-galera.yml:27` mapped SSH to 22001 instead of 24001, and unquoted passwords broke profile aliases.
- **Root Cause Analysis (5 Whys)**:
  1. *Galera conflict failure*: Background `mariadb` lacked credentials, exiting immediately rather than holding an open transaction.
  2. *Mongo perf failure*: `run_mongo_js` lacked the 3-tier fallback chain (cert keyfile -> TLS -> plaintext).
  3. *Config report omission*: Pipeline `awk | while` ran in a subshell, losing results and `RET=1`.
  4. *SSH port mismatch*: Node 1 used 22001 while Nodes 2/3 used 24002/24003.
- **Applied Change / Fix**: Authenticated line 222 in `test_galera.sh` and added `wait $PID1 || true`; added 3-tier TLS fallback to `run_mongo_js` in `test_perf_mongo.sh`; used process substitution and set `RET=1` in `test_config.sh`; validated all 8 compose files; synchronized port 24001 and quoted `MYSQL_PWD` in `gen_profiles.sh` and `docker-compose-galera.yml`; simplified `.env` parsing in `test_galera.sh` and `test_repli.sh`.
- **Result & Non-Regression Test**: `tests/test_config.sh` passed (41 checks); `tests/test_profiles.sh` passed; `tests/test_secure_password.sh` passed (34/34); `python -m unittest discover -s tests -v` (16/16); `go test -v ./...` (63/63).

---

### RCA-030 — Missing Strict Error Handling in Scripts & Profiles Heredoc Quoting Bug
- **Date / Linked Action**: `2026-11-02` (`ACT-033` / Issue `#120`)
- **Observed Symptom**: Shell scripts lacked `set -euo pipefail`; `gen_profiles.sh` heredoc wrote literal backslashes into profile aliases (`\"rootpass\"`), breaking MariaDB client authentication.
- **Root Cause Analysis (5 Whys)**: Unquoted heredoc `\"` retains literal backslashes in POSIX bash; scripts lacked strict flags permitting silent error propagation.
- **Applied Change / Fix**: Replaced `\"` with `"` in `gen_profiles.sh`; added `set -euo pipefail` across 9 shell scripts; added Patroni defaults and sshd guards.
- **Result & Non-Regression Test**: `test_profiles.sh`, `test_secure_password.sh` (34/34), `test_config.sh`, `unittest` (16/16), and `go test` (63/63) pass cleanly.

---

### RCA-031 — Latent Script Crashes under `set -euo pipefail` (Arithmetic, Pipestatus, and Unbound Arrays)
- **Date / Linked Action**: `2026-11-02` (`ACT-035` / Issue `#124`)
- **Observed Symptom**: Adding `set -euo pipefail` to bash scripts without thorough guards introduced latent runtime exits: (1) `tests/test_galera.sh:80` `((MATCH_COUNT++))` returned exit status 1 when `MATCH_COUNT=0`, aborting cluster readiness checks; (2) `tests/test_galera.sh:250` expected duplicate key insert error 1062 to be captured in `ERR_MSG=$(...)`, but non-zero status crashed the script before error validation; (3) `tests/test_galera.sh:290` provider options grep exited with 1 on missing keys, failing the pipeline under `pipefail`; (4) `tests/test_repli.sh:82-83` `grep "Slave_IO_Running:"` failed if replication hadn't initialized yet, killing the wait loop; (5) `tests/test_lb_galera.sh:87` `${#hosts_count[@]}` crashed with `unbound variable` under `set -u` when 0 requests succeeded because `declare -A hosts_count` was uninitialized.
- **Root Cause Analysis (5 Whys)**:
  1. *Arithmetic*: In Bash `((expr))`, if expression evaluates to 0, return status is 1. Under `set -e`, this triggers an immediate script exit.
  2. *Command substitution*: Command substitutions `$(...)` inherit `set -e`; intentional failures must append `|| true`.
  3. *Pipefail*: Under `pipefail`, any non-zero exit in a pipeline causes the entire pipeline to exit non-zero; optional grep matches must be guarded.
  4. *Unbound array*: In Bash 5 under `set -u`, querying the length of an associative array declared with bare `declare -A arr` before adding keys raises an unbound variable error.
- **Applied Change / Fix**: Replaced `((var++))` with `var=$((var + 1))`; appended `|| true` to command substitutions and pipeline greps; initialized associative arrays as `declare -A arr=()`; added `|| true` to `get_latency()` ping.
- **Result & Non-Regression Test**: All tests pass cleanly without latent traps under `set -euo pipefail`; verified via `bash tests/test_config.sh`, `bash tests/test_profiles.sh`, and `go test -v ./...`.

---

### RCA-032 — Operator Precedence in Provider Options Subshell & Incomplete French Localization Scan
- **Date / Linked Action**: `2026-11-02` (`ACT-039` / Issue `#132`)
- **Observed Symptom**: (1) In `tests/test_galera.sh:290`, `current=$(echo "$PROVIDER_OPTS" | grep -oP "$key = \K[^;]+" || true | xargs)` left trailing whitespace untrimmed when `$key` matched; (2) Residual French comments, UI strings, and HTML labels persisted in `scripts/patroni/entrypoint_etcd.sh`, `scripts/patroni/generate_certs.sh`, `tests/test_galera.sh`, `tests/test_perf_galera.sh`, `tests/test_perf_repli.sh`, and `tests/test_haproxy_galera.sh` because `test_no_french_table_headers_remain` only checked 3 hardcoded table header strings.
- **Root Cause Analysis (5 Whys)**:
  1. *Operator Precedence*: In Bash, pipe `|` binds tighter than logical OR `||`. The syntax `grep ... || true | xargs` is parsed as `(grep ...) || (true | xargs)`. When `grep` succeeded, `||` short-circuited and skipped `xargs` completely, leaving extracted values untrimmed.
  2. *Incomplete Governance Scan*: Early localization PRs checked and translated Markdown table headers and log messages, but missed internal bash comments, HTML UI cards, and search placeholders. The unit test `test_no_french_table_headers_remain` was overly specific and did not scan for French accents or common French terms.
- **Applied Change / Fix**: Moved `| xargs` before `|| true` in `tests/test_galera.sh:290` (`grep ... | xargs || true`); translated all 26 residual French lines across the 6 affected scripts into English; expanded `test_no_french_table_headers_remain` with regex covering accented characters and French tokens.
- **Result & Non-Regression Test**: All tests pass cleanly: `tests/test_project_governance_rules.py` (6/6), `bash tests/test_config.sh`, `bash tests/test_secure_password.sh` (34/34), `bash tests/test_profiles.sh`, and `go test -v ./...` (63/63).

### RCA-042 — MongoVerifier TLS Fallback & PKIEngine Container SANs
- **Date / Linked Action**: `2026-11-02` (`ACT-045` / Issue `#140`)
- **Observed Symptom**: `mdb test mongo` failed on TLS ReplicaSets; `mdb pki` rejected `mongo8`; Compose container names (`mysql_node1-3`, `mongo_n1-3`, `pg_node1-3`, `galera_01-03`) were missing from SANs.
- **Root Cause Analysis**: `MongoVerifier.execEval` lacked TLS flags; `topoMap`/`allTopos` lacked `mongo8`; PKIEngine SANs only had user aliases.
- **Applied Change / Fix**: Added 4-tier TLS fallback in `MongoVerifier.execEval`; added `mongo8` and container SANs in `pkg/pki/cert.go` and `scripts/gen_ssl*.sh`; added tests in `dbclient_test.go` and `cert_test.go`.
- **Result & Non-Regression Test**: `go test` (76/76 pass), `unittest` (18/18), `test_config.sh` pass.

---

### RCA-043 — Sysbench Executor Missing MYSQL_PWD Environment, CLI Version Drift & French Default Password
- **Date / Linked Action**: `2026-11-02` (`ACT-046` / Issue `#142`)
- **Observed Symptom**: (1) `SysbenchRunner.Run` passed `nil` for `env` to `Executor.Exec`, preventing container environments from receiving `MYSQL_PWD`; (2) `cmd/mdb/main.go` hardcoded `var version = "2.0.2"`, drifting from project `VERSION` (`2.0.19`); (3) `pkg/config/config.go` defaulted `RootPassword` to French `"votre_mot_de_passe_super_secret"`, violating project English and standard `"rootpass"` credentials.
- **Root Cause Analysis (5 Whys)**:
  1. *Why did Sysbench lack MYSQL_PWD in env?* Early implementation passed credentials solely via CLI arguments (`--mysql-password`) without populating container process environment slice.
  2. *Why did mdb version drift?* `cmd/mdb/main.go` initialized a static string constant from early v2.0 development without reading dynamic repository release tags or `VERSION` file.
  3. *Why was French default password present?* Legacy prototype configuration originated from initial French proof-of-concept before English-only standardization.
- **Applied Change / Fix**: Injected `MYSQL_PWD` in the `env` slice when `r.cfg.Password != ""` in `pkg/bench/sysbench.go:102`; implemented `resolveVersion()` in `cmd/mdb/main.go` reading and trimming `VERSION` from disk with fallback to `version = "2.0.20"`; updated `pkg/config/config.go` default to `"rootpass"`; expanded test suites in `pkg/bench/sysbench_test.go`, `cmd/mdb/main_test.go`, and `pkg/config/config_test.go`.
- **Result & Non-Regression Test**: Verified via `go test -v ./...` (66/66 pass across 9 packages), `python -m unittest discover -s tests -v` (18/18), `bash tests/test_config.sh`, and `bash tests/test_secure_password.sh` (34/34).

---

### RCA-044 — Hardcoded Replication Credentials in Cluster Scripts & Omission of Conf Scripts from Governance Audits
- **Date / Linked Action**: `2026-11-02` (`ACT-047` / Issue `#144`)
- **Observed Symptom**: `conf/innodb-cluster/setup_cluster.sh` and `scripts/pgpool/setup_replication.sh` hardcoded replication credentials (`'replpass'`, `'replipass'`), preventing custom `.env` overrides; `tests/test_config.sh` did not validate `conf/**/*.sh` scripts; `tests/test_project_governance_rules.py` only scanned `scripts/` and `tests/` for `set -euo pipefail` and did not verify absence of residual French strings in Go packages (`votre_mot_de_passe_super_secret`).
- **Root Cause Analysis (5 Whys)**:
  1. *Why were replication passwords hardcoded?* Initial setup scripts were created as standalone bootstrapping PoCs without sourcing `.env` or parameterizing replication variables.
  2. *Why were `conf/**/*.sh` scripts omitted from configuration validation?* `tests/test_config.sh` only listed files under `scripts/` in `SCRIPTS_TO_CHECK`.
  3. *Why did governance tests not scan `conf/`?* `test_all_bash_scripts_have_set_euo_pipefail` targeted `scripts/` and `tests/`, assuming `conf/` only contained static `.cnf` and `.sql` configuration files.
  4. *Why did Go packages lack a French string governance test?* `test_no_french_table_headers_remain` only inspected shell scripts.
- **Applied Change / Fix**: Sourced `.env` at startup and parameterized `REPL_USER` and `REPL_PASS` with default fallbacks in `conf/innodb-cluster/setup_cluster.sh` and `scripts/pgpool/setup_replication.sh`; added `conf/innodb-cluster/setup_cluster.sh`, `conf/mongo-rs/setup_rs.sh`, and `conf/mongo-rs/setup_rs_mongo8.sh` to `tests/test_config.sh` with `set -euo pipefail` verification; extended `test_all_bash_scripts_have_set_euo_pipefail` in `tests/test_project_governance_rules.py` to scan `conf/**/*.sh`; added `test_no_french_strings_in_go_packages` asserting absence of `votre_mot_de_passe_super_secret` across `pkg/` and `cmd/`.
- **Result & Non-Regression Test**: Verified via `go test -v ./...` (66/66), `python -m unittest discover -s tests -v` (19/19, 6 skipped), `bash tests/test_config.sh`, and `bash tests/test_secure_password.sh` (34/34).

---

### RCA-045 — Cluster Guides Test Drift, CLI Credentials, Mongo 8 PKI & Docker Fallback
- **Date / Linked Action**: `2026-11-02` (`ACT-048` / Issue `#146`)
- **Observed Symptom**: (1) Cluster guides lagged behind 14/18/12 test groups; (2) `mdb pki` lacked `ssl/certs/mongo8`; (3) `mysql_docker.py` lacked `ImportError` guard; (4) `Makefile` omitted `export DB_ROOT_PASSWORD`.
- **Root Cause Analysis (5 Whys)**: Guides drifted from test suites; Mongo 8 PKI target lacked generator coverage; top-level python imports failed without docker.
- **Applied Change / Fix**: Synchronized InnoDB, PgPool, and Mongo guides; updated `gen_ssl_mongo.sh`; added `ImportError` fallback in `mysql_docker.py`; exported `DB_ROOT_PASSWORD` in `Makefile`.
- **Result & Non-Regression Test**: Verified via `go test -v ./...` (66/66), `unittest` (19/19), `test_config.sh`, `test_secure_password.sh` (34/34), and `mdb pki verify all`.

---

### RCA-046 — Residual French Patroni Echoes, Go Binary Version Drift & Missing Ldflags Injection
- **Date / Linked Action**: `2026-11-02` (`ACT-049` / Issue `#148`)
- **Observed Symptom**: (1) `Makefile:21,25,29,33` contained French echo messages in Patroni cluster targets; (2) `Makefile` `build-go` target lacked `-X main.version=...` link flag; (3) `cmd/mdb/main.go` `var version` was frozen at `"2.0.20"` instead of tracking the `VERSION` file; (4) `test_no_french_table_headers_remain` did not scan `Makefile` or `conf/`.
- **Root Cause Analysis (5 Whys)**:
  1. *Why were French echoes present in Patroni targets?* When Patroni cluster targets were introduced, UI echo messages were written in French without automated governance linting.
  2. *Why did governance tests miss them?* `test_no_french_table_headers_remain` only checked `scripts/` and `tests/` shell scripts.
  3. *Why was cmd/mdb version out of sync?* Release automation bumped root `VERSION` without updating package-level `var version` in `cmd/mdb/main.go`, and `go build` was invoked without compile-time ldflags.
- **Applied Change / Fix**: Localized Patroni echo strings to English in `Makefile`; updated `build-go` recipe to inject `-X main.version=$$(tr -d '[:space:]' < VERSION)`; synchronized `var version = "2.0.23"` in `cmd/mdb/main.go`; extended `test_no_french_table_headers_remain` to scan `Makefile` and `conf/`; added `test_version_synchronization_and_ldflags_injection` in `tests/test_project_governance_rules.py`.
- **Result & Non-Regression Test**: Verified via `python -m unittest tests/test_project_governance_rules.py -v` (8/8 pass), `go test -v ./...` (66/66 pass), and `make build-go` verifying `./bin/mdb version` prints `mdb version 2.0.23`.

---

### RCA-047 — Mongo 8 TLS Parity & Script Resilience
- **Date / Linked Action**: `2026-11-02` (`ACT-050` / `#150`)
- **Observed Symptom**: Mongo 8 compose/setup lacked TLS; mongo8-up lacked gen-ssl-mongo; NewMongo8Topology lacked certs.
- **Root Cause Analysis (5 Whys)**:
  1. *Why?* Mongo 8 added without TLS parity.
  2. *Why?* Plain mongosh fails on requireTLS.
- **Applied Change / Fix**: Added TLS in compose/setup/Makefile/Go topology, tests.
- **Result & Non-Regression Test**: `unittest`, `go test`, `test_config.sh` pass.

---

### RCA-048 — Patroni & PostgreSQL Docs Drift against Topologies and Tests
- **Date / Linked Action**: `2026-11-02` (`ACT-051` / Issue `#152`)
- **Observed Symptom**: Patroni docs lacked ports (6432, 8008, 2379), PGPASSWORD auth, mdb CLI commands, and 8 test groups; postgresql_support.md had outdated test counts (4 vs 11) and missing pooling/TLS; README.md referenced 63+ tests and 2.0.2.
- **Root Cause Analysis (5 Whys)**:
  1. *Why?* Early documentation was authored prior to PgBouncer, REST API, test enrichment, and v2.0 Go CLI.
  2. *Why?* Lacked automated documentation-to-compose port verification.
- **Applied Change / Fix**: Synchronized patroni_cluster.md, postgresql_support.md, README.md, Makefile, VERSION, cmd/mdb.
- **Result & Non-Regression Test**: `unittest` (21/21), `go test` (67/67), `test_config.sh` pass.

---

### RCA-049 — pgEdge Spock 5 `spock_output` `SQLSTATE 42501`, Localhost Binding & `pg_hba.conf` Rejection
- **Date / Linked Action**: `2026-11-19` (`ACT-055` / `#164`, `#166`)
- **Observed Symptom**: `ghcr.io/pgedge/pgedge-postgres:17-spock5-minimal` rejected logical slot creation (`SQLSTATE 42501`) on `spock_output`, bound only to `localhost`, and lacked replication HBA rules.
- **Root Cause Analysis**: Rocky UBI image defaults to `output_plugin_libraries='pgoutput, test_decoding'`, `listen_addresses=localhost`, and `logging_collector=on`.
- **Applied Change / Fix**: Overrode postgres flags (`listen_addresses=*`, `logging_collector=off`, `output_plugin_libraries=pgoutput,spock_output`) in `docker-compose-pgedge.yml` and appended `host replication all all scram-sha-256` in `scripts/pgedge/setup_pgedge.sh`.
- **Result & Non-Regression Test**: `tests/test_pgedge.sh` passed (`11` PASS, `0` FAIL, `6` EXPECTED_LIMITATION) with 3-node full mesh active.

### RCA-050 — Bucardo `db_getconn` `PL/PerlU` Failure on Stock `postgres:17` Image
- **Date / Linked Action**: `2026-11-19` (`ACT-056` / `#168`, `#170`)
- **Observed Symptom**: `bucardo install` failed against stock `postgres:17` because `bucardo.schema` creates `db_getconn()` in `plperlu` using Perl `DBI` / `DBD::Pg`.
- **Applied Change / Fix**: Added `scripts/bucardo/Dockerfile.pg` installing `postgresql-plperl-17`, `libdbi-perl`, and `libdbd-pg-perl` on the database containers alongside `scripts/bucardo/Dockerfile` (`bucardo` 5.6.0-4).
- **Result & Non-Regression Test**: `tests/test_bucardo.sh` passed (`7` PASS, `0` FAIL, `7` EXPECTED_LIMITATION) with `plperlu=1` and `sync_mm` active.

### RCA-051 — Keyless `pgbench_history` `SQLSTATE 55000` / Silent Skip Across Logical & Trigger Replication
- **Date / Linked Action**: `2026-11-19` (`ACT-054..059` / `#162`, `#166`, `#170`, `#184`)
- **Observed Symptom**: `pg-birep` raised `SQLSTATE 55000` on `UPDATE`/`DELETE` of keyless `pgbench_history_nokey`; `pgedge` assigned keyless tables to `default_insert_only` (skipping `UPDATE` silently); `bucardo` `validate_sync` rejected tables without a PK; `citus` blocked post-distribution `ADD PRIMARY KEY` / `SERIAL` with `0A000`.
- **Applied Change / Fix**: Added explicit surrogate PK `hid` (`INCREMENT BY 2` on `pg-birep`/`bucardo`, `snowflake.nextval()` on `pgedge`, `PRIMARY KEY(aid, hid)` on `citus`, `unique_rowid()` on `cockroach`) in `scripts/bench_pg_lib.py` and verified surrogate PK fixes in `tests/test_*.sh`.
- **Result & Non-Regression Test**: Cross-node `UPDATE` convergence passed across all engines.

### RCA-052 — Citus `SQLSTATE 0A000` on Non-Distribution-Key `UNIQUE` Indexes & Missing `pgvector`
- **Date / Linked Action**: `2026-11-19` (`ACT-057` / `#172`, `#174`)
- **Observed Symptom**: Creating `UNIQUE(email)` on distributed `citus_accounts` or `CREATE EXTENSION vector` on `citusdata/citus:14.2.0-pg17` failed with `SQLSTATE 0A000`.
- **Applied Change / Fix**: Documented composite `UNIQUE(tenant_id, email)` requirement in `tests/test_citus.sh` and `documentation/pg_multimaster.md`, and recorded `vector=ERR(0A000)` cleanly.
- **Result & Non-Regression Test**: `tests/test_citus.sh` verified both the `0A000` boundary and composite unique key convergence.

### RCA-053 — Distributed Raft `40001` Serialization Retries, `2/3` Quorum Halt (`57014`), and `TestResolveVersion` File Lock
- **Date / Linked Action**: `2026-11-19` (`ACT-058`, `ACT-060` / `#178`, `#182`, `#190`)
- **Observed Symptom**: (1) Concurrent updates hit `SQLSTATE 40001` (`WriteTooOldError`) on CockroachDB/YugabyteDB; CockroachDB raised `XCEXF` on `TEMP TABLE` and `42601` on `LISTEN`; YugabyteDB raised `0A000` on `LISTEN/NOTIFY`; `2/3` node loss halted both clusters (`cockroach` `57014`, `yugabyte` timeout). (2) `TestResolveVersion` once left a transient `cmd/mdb/VERSION` file under sync-client lock on `/mnt/c`.
- **Applied Change / Fix**: Proved `40001` retry convergence and `1/3` vs `2/3` quorum boundaries in `tests/test_{cockroach,yugabyte}.sh`; documented `685` ignored errors in non-retrying `sysbench` on CockroachDB; removed transient `cmd/mdb/VERSION` and re-verified `go test -v ./cmd/mdb`.
- **Result & Non-Regression Test**: `go test ./...` passes 100%; `tests/test_cockroach.sh` and `tests/test_yugabyte.sh` passed 100%.

### RCA-054 -- `pg-logical` Sequence Non-Synchronization Trap (`SQLSTATE 23505` Post-Failover)
- **Date / Linked Action**: `2026-11-19` (`ACT-063`, `ACT-064` / `#204`, `#206`)
- **Observed Symptom**: After replicating 50 rows into `seq_trap` / `ext_t18` from `pg_logical_pub` (`last_value=50|true`), `pg_logical_sub` sequence state remained stuck at `1|false`, causing the first post-failover `INSERT` on the subscriber to fail with `SQLSTATE 23505`.
- **Root Cause Analysis**: Native PostgreSQL 17 logical replication (`pgoutput`) streams table row changes but does not synchronize sequence state (`nextval` / `setval`), unlike physical WAL streaming (`pg-streaming`), which preserved `last_value=66|true` across `pg_promote()` with zero `23505`.
- **Applied Change / Fix**: Verified both the `23505` trap and manual `SELECT setval('seq_trap_id_seq', (SELECT max(id) FROM seq_trap))` remediation (`next id=51`) in `tests/test_pg_logical.sh` and `scripts/test_pg_extended_matrix.sh` (`T18`).
- **Result & Non-Regression Test**: Reproducibly verified in `tests/test_pg_logical.sh` and across all 10 topologies in `T18`.

### RCA-055 -- `pgedge` Minimal Image `SQL_ASCII` Server Encoding Failure (`SQLSTATE 54000`)
- **Date / Linked Action**: `2026-11-19` (`ACT-064` / `#208`)
- **Observed Symptom**: `T14` rich-data fidelity probe calling `chr(233)||chr(20013)||chr(128640)` failed on `pgedge` with `SQLSTATE 54000` (`requested character too large for encoding`).
- **Root Cause Analysis**: `ghcr.io/pgedge/pgedge-postgres:17-spock5-minimal` initializes `labdb` with `SQL_ASCII` encoding rather than `UTF8`, rejecting multi-byte `chr()` codepoints above 127.
- **Applied Change / Fix**: Added defensive `SQL_ASCII` fallback in `scripts/test_pg_extended_lib.py` (`run_t14_fidelity`) capturing `SQL_ASCII chr()=54000` and inserting escaped UTF-8 bytes via `encode(decode('c3a9e4b8adf09f9a80','hex'),'escape')`.
- **Result & Non-Regression Test**: Verified 3/3 identical MD5 (`f798eb5a`, `65536B BYTEA`) across all 3 pgEdge nodes while recording `54000` in `verified_sqlstates`.

### RCA-056 -- `pg-birep` & `pg-logical` `FOR ALL TABLES` Sysbench Schema Propagation & Refresh
- **Date / Linked Action**: `2026-11-19` (`ACT-064` / `#212`)
- **Observed Symptom**: Running `sysbench prepare` (`sbtest1`..`sbtest4`) on node 1 against `FOR ALL TABLES` logical publications did not create target tables on peer nodes, breaking logical replication apply during `E2`-`E4` sysbench runs.
- **Root Cause Analysis**: Native PostgreSQL logical replication does not auto-propagate DDL (`CREATE TABLE`) and requires explicit `ALTER SUBSCRIPTION ... REFRESH PUBLICATION` once schemas exist on subscribers.
- **Applied Change / Fix**: Implemented `pg_dump -s -t 'sbtest*' | psql` peer schema propagation, `ALTER SUBSCRIPTION ... REFRESH PUBLICATION WITH (copy_data=true)`, `srsubstate='r'` readiness polling, and post-suite `_drop_sb_sub()` cleanup in `scripts/bench_pg_v2_lib.py`.
- **Result & Non-Regression Test**: `E2_sysbench_oltp_ro`, `E3_sysbench_oltp_wo`, and `E4_sysbench_point_select` passed cleanly on `pg17-logical` (`146,564.77 TPS` point-select) and `pg-birep` (`141,203.99 TPS`).

### RCA-057 -- Bucardo 5 `T13` Cross-Node FK Race (`SQLSTATE 23503`) & `T16` Metadata-Node `SIGKILL` Loss
- **Date / Linked Action**: `2026-11-19` (`ACT-064` / `#206`, `#208`)
- **Observed Symptom**: (1) Immediate cross-node child inserts in `T13` failed `0/10` (`23503x10`) on `bucardo`; (2) `SIGKILL` on `bucardo_node1` in `T16` permitted peer write `id=21` on `bucardo_node2`, yet post-restart state remained `20/21` (outage peer row not synchronized back).
- **Root Cause Analysis**: (1) Trigger/daemon async polling introduces `p50=548.74 ms` (`p95=1,275.25 ms`) visibility lag (`T15`), causing cross-node child inserts to precede parent arrival; (2) `bucardo_node1` hosts the `bucardo` metadata database itself, making it a single point of failure for sync coordination under hard `SIGKILL` crashes.
- **Applied Change / Fix**: Documented both operational limits in `scripts/test_pg_extended_lib.py`, `scripts/test_pg_extended_matrix.sh`, and `documentation/pg_multimaster{,_fr}.md`.
- **Result & Non-Regression Test**: Reproducibly verified `23503;23505`, `p50=548.74 ms`, and `post_restart=20/21` in `extended_functional_matrix.csv`.

### RCA-058 -- Go PKI Expiry Bypass, Missing `NewVerifier` Topologies & Sysbench CLI Password Exposure
- **Date / Linked Action**: `2026-11-20` (`ACT-071` / `#225`, PR `#234`)
- **Observed Symptom**: (1) `VerifyCertBytes` passed expired certificates; (2) `mdb test`/`mdb report` rejected `standalone` and all 8 PostgreSQL v2.1–v2.2 topologies; (3) `pkg/dbclient/mysql.go` lacked `Seconds_Behind_Source` fallback; (4) `pkg/bench/sysbench.go` passed `--mysql-password=` on CLI and swallowed errors.
- **Root Cause Analysis**: `VerifyCertBytes` pinned `CurrentTime: cert.NotBefore.Add(time.Minute)` instead of `time.Now()`; `NewVerifier` switch lagged behind `DefaultRegistry()`; MySQL 8.4+ renamed slave status fields; sysbench command builder leaked credentials via argv.
- **Applied Change / Fix**: Removed `CurrentTime` override (`pkg/pki/cert.go`), added `standalone` + 8 Postgres topologies to `NewVerifier` (`pkg/dbclient/dbclient.go`), added `Seconds_Behind_Source` fallback (`pkg/dbclient/mysql.go`), and removed `--mysql-password=` CLI arg & error masking (`pkg/bench/sysbench.go`).
- **Result & Non-Regression Test**: `go test -v ./...` passes 9/9 packages including 4 dedicated regression tests.

### RCA-059 -- Python `bench_pg_lib.py` Positional `chk=False` Password Bug & Runner Hardening
- **Date / Linked Action**: `2026-11-20` (`ACT-071` / `#237`, PR `#241`)
- **Observed Symptom**: (1) Seven `bc([...], False)` calls in `scripts/bench_pg_lib.py` passed `PGPASSWORD=False` with `chk=True`, crashing instead of retrying/logging unsupported topologies; (2) `interactive_runner.py` misrouted `PostgreSQL`, omitted `RUNNING` output, and lacked HTML escaping; (3) `mysql_docker.py` printed passwords to stdout, left `mysql.bashrc` world-readable, and deleted shared images on `rm`.
- **Root Cause Analysis**: Positional argument mismatch in `bc(a, pw="", chk=True)`; missing target mapping and HTML sanitization in `interactive_runner.py`; missing `chmod 600` and overly aggressive image cleanup in `mysql_docker.py`.
- **Applied Change / Fix**: Switched all 7 calls to `chk=False`, mapped `PostgreSQL`->`postgres` with `html.escape`, enforced `chmod 600` on `mysql.bashrc`, suppressed stdout password, fixed `--status stopped` / `Ports or {}`, and preserved shared images on `rm`.
- **Result & Non-Regression Test**: `tests/test_python_audit_fixes.py` + `tests/test_python_runners.py` pass 100%.

### RCA-060 -- Shell Backup `pipefail` Masking, Broken Makefile Syntax & Unchecked Exit Codes
- **Date / Linked Action**: `2026-11-20` (`ACT-071` / `#227`, PR `#240`)
- **Observed Symptom**: (1) `mariadb-dump | pigz` and `unpigz | mariadb` inside `bash -c` returned 0 on dump/decompress failure; (2) `Makefile` `check-galera`/`check-repli` executed `$$( (NODE:-1) )`; (3) `mongo-status`/`mongo8-status` failed against `--tlsMode requireTLS`; (4) `test-all` used `employees` on `mysql96`; (5) `check-ssl-all` and `run_mysqltuner.sh` masked failures; (6) `make logs` ignored `service=`.
- **Root Cause Analysis**: Missing `set -o pipefail` and unquoted interpolation inside inner `bash -c`; typo in Make variable expansion; missing `--tls` flags on `mongosh`; swallowed non-zero statuses.
- **Applied Change / Fix**: Added `set -o pipefail` + positional args in `backup_logical.sh`/`restore_logical.sh`, fixed `$${NODE:-1}`, added TLS flags to Mongo status targets, set `PRIMARY_DB=sakila` for `mysql96`, propagated non-zero exits in `check-ssl-all`/`run_mysqltuner.sh`, and honored `$(service)` in `make logs`.
- **Result & Non-Regression Test**: `bash -n` (all tracked `.sh`) and `make -n` dry-runs pass 100%.

### RCA-061 -- Baked SSH Host Keys, `privileged: true` Containers & Duplicate Scripts/Files
- **Date / Linked Action**: `2026-11-20` (`ACT-071` / `#242`, PR `#243`)
- **Observed Symptom**: `Dockerfile` baked static SSH host keys into image layers; Galera/Replication compose files requested `privileged: true`; `gen_profiles.sh` and `haproxy.pem` lacked `chmod 600`; `setup_rs_mongo8.sh` duplicated `setup_rs.sh`; unused `conf/mongo-rs/keyfile`, `.code-workspace.bak`, and invalid `requirements.txt` polluted the repo; `mysql57` was missing from Traefik profiles.
- **Root Cause Analysis**: Legacy prototype shortcuts carried forward without periodic lean/security audit.
- **Applied Change / Fix**: Moved `ssh-keygen -A` to runtime (`scripts/start_mariadb.sh`), dropped `privileged: true`, enforced `chmod 600`, parameterized `conf/mongo-rs/setup_rs.sh` (`MONGO_NODES`), deleted dead/duplicate files, renamed `requirements.txt` -> `PREREQUISITES.txt`, and added `mysql57` to Traefik profiles (`-107` net lines).
- **Result & Non-Regression Test**: `python -m unittest discover -s tests -v` (46 tests) and `go test ./...` (9/9) pass.

### RCA-062 -- CI `ModuleNotFoundError: yaml` in Static Compose Validation
- **Date / Linked Action**: `2026-11-20` (`ACT-070` / `#228`, PR `#233`)
- **Observed Symptom**: `tests/test_repo_static.py` failed on bare `ubuntu-latest` CI runners without `PyYAML` installed.
- **Root Cause Analysis**: Unconditional `import yaml` assumed `PyYAML` was preinstalled in the CI Python environment.
- **Applied Change / Fix**: Guarded `import yaml` with `try/except ImportError` and added a stdlib regex fallback verifying `services:` and `image:`/`build:` keys when `PyYAML` is absent.
- **Result & Non-Regression Test**: `test_repo_static.py` passes both with `PyYAML` and with `sys.modules['yaml'] = None`.

### RCA-063 -- CI MySQLTuner `v2.6.0` Division by Zero on MariaDB 11.8 Galera (`exit 255`) & Hidden Failure Output
- **Date / Linked Action**: `2026-11-20` (`ACT-073` / Issue `#250`)
- **Observed Symptom**: After PR `#240` removed `|| true` in `scripts/run_mysqltuner.sh`, GitHub Actions `test-and-validate` (run `44750937954`) failed in `make mysqltuner-galera` with `exit code: 255` on all 3 Galera nodes, with no error text printed in CI logs.
- **Root Cause Analysis**: `.github/workflows/ci.yml` pinned `MySQLTuner v2.6.0`, which divides by `innodb_buffer_pool_chunk_size` at line 6547 (`main::mysql_innodb()`). MariaDB >= 10.8 (including Galera MariaDB 11.8.9) defaults `innodb_buffer_pool_chunk_size` to `0` (`autosize`), raising `Illegal division by zero` (`exit 255`). Redirecting stdout/stderr solely to `$OUTPUT_FILE` hid the exception from CI logs.
- **Applied Change / Fix**: Upgraded the pinned MySQLTuner version in `.github/workflows/ci.yml` from `v2.6.0` to `v2.9.4` (which explicitly skips chunk-size division when `innodb_buffer_pool_chunk_size == 0`) and printed the last 30 lines of `$OUTPUT_FILE` to stderr on failure in `scripts/run_mysqltuner.sh`.
- **Result & Non-Regression Test**: `bash -n scripts/run_mysqltuner.sh`, `python -m unittest discover -s tests -v`, and GitHub Actions `test-and-validate` E2E `make mysqltuner-galera` pass green.

### RCA-064 -- PostgreSQL 18 Official Docker Image `PGDATA` Path & Volume Layout Change (`/var/lib/postgresql/18/docker`)
- **Date / Linked Action**: `2026-11-20` (`ACT-074` / `#252`, `#272`)
- **Observed Symptom**: Mounting a named volume at `/var/lib/postgresql/data` or running `pg_basebackup -D /var/lib/postgresql/data` failed on `postgres:18` (`PostgreSQL 18.6 (Debian 18.6-1.pgdg13+2)`).
- **Root Cause Analysis**: Starting with the official `postgres:18` image, `VOLUME` moved to `/var/lib/postgresql` and default `PGDATA` moved to `/var/lib/postgresql/18/docker` to support `pg_upgrade` across major versions.
- **Applied Change / Fix**: Mounted all PG 18 Docker Compose volumes at `/var/lib/postgresql` (`docker-compose-pg18-{streaming,logical,birep}.yml`) and parameterized standby bootstrap via `PGD="${PGDATA:-/var/lib/postgresql/18/docker}"`.
- **Result & Non-Regression Test**: `docker compose -f <file> config --quiet` and live `tests/test_pg18_{streaming,logical,birep}.sh` pass cleanly.

### RCA-065 -- PostgreSQL 18 `io_method=io_uring` Blocked by Default Docker Seccomp (`Operation not permitted`)
- **Date / Linked Action**: `2026-11-20` (`ACT-074` / `#254`, `#272`)
- **Observed Symptom**: Starting `postgres:18` with `-c io_method=io_uring` under default Docker security profiles failed immediately with `Operation not permitted` (`EPERM`).
- **Root Cause Analysis**: Docker's default seccomp profile blocks `io_uring_setup` / `io_uring_enter` syscalls for container isolation, whereas PG 18 defaults to portable `io_method=worker` (`io_workers=3`).
- **Applied Change / Fix**: Kept PG 18 default `io_method=worker` across all PG 18 stacks without relaxing container seccomp (`security_opt: seccomp=unconfined`) and benchmarked `worker` vs `sync` A/B (`-18.5%` cold post-checkpoint seq-scan latency: `829.4 ms` vs `1018.3 ms`).
- **Result & Non-Regression Test**: Verified live in `tests/test_pg18_streaming.sh` (`io_method=worker`, `data_checksums=on`).

### RCA-066 -- PostgreSQL 18.6 Logical Sequence Sync Deferred to PG 19 (`SQLSTATE 42601`)
- **Date / Linked Action**: `2026-11-20` (`ACT-074` / `#256`, `#258`, `#272`)
- **Observed Symptom**: Executing `CREATE PUBLICATION ... FOR ALL SEQUENCES` and `ALTER SUBSCRIPTION ... REFRESH SEQUENCES` on PostgreSQL 18.6 raised `SQLSTATE 42601` (`syntax error`), and `T18` failover left logical subscriber sequences at `1|false` -> `SQLSTATE 23505`.
- **Root Cause Analysis**: Native logical sequence replication was reverted/deferred past PostgreSQL 18 to PostgreSQL 19, while physical streaming replication continues to sync sequence state via WAL (`66|true` -> `next_id=67`).
- **Applied Change / Fix**: Verified and logged `SQLSTATE 42601` explicitly in `tests/test_pg18_logical.sh`, adopted native PG 18 `uuidv7()` primary keys (`id UUID PRIMARY KEY DEFAULT uuidv7()`) for collision-free `pg18-birep` active-active inserts (`50/50` converged, `2,066.70 TPS` on `H_append_only_insert`), and kept stepped sequences (`INCREMENT BY 2`) for integer tables.
- **Result & Non-Regression Test**: Verified live in `tests/test_pg18_logical.sh` and `tests/test_pg18_birep.sh`.

### RCA-067 -- MySQL 8.4 LTS InnoDB Cluster Breaking Configuration & SQL Changes and PG 18 Standalone `PGDATA` Mount
- **Date / Linked Action**: `2026-11-20` (`ACT-075` / `#275`, `#276`, `#286`)
- **Observed Symptom**: Upgrading `docker-compose-innodb-cluster.yml` from EOL `mysql:8.0` to `mysql:8.4` causes fatal startup and bootstrap errors if legacy MySQL 8.0 Group Replication options (`transaction-write-set-extraction=XXHASH64`) and `RESET MASTER;` remain; similarly, adding standalone `postgres18` (`postgres:18`) with `/var/lib/postgresql/data` fails under PG 18's new `PGDATA` layout (see `RCA-064`).
- **Root Cause Analysis**: MySQL 8.4 LTS removed the deprecated `transaction_write_set_extraction` system variable (XXHASH64 is now unconditional) and removed `RESET MASTER` in favor of `RESET BINARY LOGS AND GTIDS`. Official `postgres:18` Docker images require mounting volumes at `/var/lib/postgresql`.
- **Applied Change / Fix**: Removed `transaction-write-set-extraction=XXHASH64` from `conf/innodb-cluster/node{1,2,3}.cnf`, replaced `RESET MASTER;` with `RESET BINARY LOGS AND GTIDS;` in `conf/innodb-cluster/setup_cluster.sh`, and mounted `postgres_18_data` at `/var/lib/postgresql` in `docker-compose.yml` (PR `#277`).
- **Result & Non-Regression Test**: `docker compose config`, `bash -n`, `test_no_eol_images_and_pg18_volume_mount` in `tests/test_repo_static.py` (PR `#283`), and CI `test-and-validate` pass green.

### RCA-068 -- YT Cluster 1.21.3 Default Commit Mode Is Sync-2PC Majority (`cc=half`), Not Async
- **Date / Linked Action**: `2026-11-20` (`ACT-076` / `#288`, `#292`, `#300`)
- **Observed Symptom**: Initial `dbinvent/yt:1.21.3` benchmarks produced `20.63 TPS` (`A_single_rw`) and `10.69 TPS` (`B2_overlap_rw`) with `0` balance drift and `86 rows/s` on 10k bulk inserts (`T11`), matching synchronous 2PC latency rather than asynchronous replication.
- **Root Cause Analysis**: Inspecting `yt_info('d')` revealed `def_cluster_commit={"at_least":0,"mode":1}` (`half` = 2-of-3 synchronous XA 2PC with `NO_SC`), combined with per-row `yt_synchronize()` trigger capture.
- **Applied Change / Fix**: Documented `cc=half` as the default `yt-cluster` profile and added an explicit async comparison mode (`cc=nodes>=0`, `yt-cluster-async`) in `scripts/bench_yt_runner.sh` (`A_single_rw=41.45 TPS`, `B2_overlap=55.03 TPS`, `D_hot=163.01 TPS` with `0` drift, `F_wan25=4.78 TPS`).
- **Result & Non-Regression Test**: Verified live in `scripts/yt_cluster/setup_yt_cluster.sh` and `scripts/bench_yt_runner.sh`.

### RCA-069 -- YT Cluster 1.21.3 `SAVEPOINT` Rollback (`0A000`) & Quorum Halt (`57P03`) Behavior
- **Date / Linked Action**: `2026-11-20` (`ACT-076` / `#290`, `#300`)
- **Observed Symptom**: Rolling back a `SAVEPOINT` over replicated writes failed at `COMMIT` with `SQLSTATE 0A000`, and losing 2 of 3 nodes halted writes with `SQLSTATE 57P03` (`YT-E1852 Not enough working nodes`).
- **Root Cause Analysis**: `yt_cluster 1.21` does not support partial subtransaction rollback over captured write triggers (`0A000`), and `min_cluster_size=2` enforces quorum writes on a 3-node cluster (`57P03`).
- **Applied Change / Fix**: Codified both behaviors as explicit `EXPECTED_LIMITATION` assertions in `tests/test_yt_cluster.sh` (`L5`, `L8`) alongside `55409` lost-update/SERIAL conflict detection (`L1`, `L3`) and `40001` unique-constraint arbitration (`L4`).
- **Result & Non-Regression Test**: Verified live in `tests/test_yt_cluster.sh` (`SQLSTATE`s `0A000;40001;55409;57P03`).

### RCA-070 -- YT Cluster Stale `/var/run/postgresql/.s.YT.5432.pid` `YT-E1104` Crash-Loop Caveat After Unclean Stop
- **Date / Linked Action**: `2026-11-20` (`ACT-076` / `#290`, `#300`)
- **Observed Symptom**: Following an unclean `SIGKILL` crash (`T16`), if the restarted container reuses the PID recorded in `/var/run/postgresql/.s.YT.5432.pid`, `ytserv` can exit in a crash-loop with `YT-E1104`.
- **Root Cause Analysis**: The `dbinvent/yt:1.21.3` entrypoint does not clear a stale `.s.YT.5432.pid` lock file when PID reuse occurs across rapid container restarts.
- **Applied Change / Fix**: Documented the operational caveat in `documentation/pg_multimaster{,_fr}.md` and verified clean `RPO=0` recovery (`20/20`) and `T_REVERT` (`DROP EXTENSION yt_cluster CASCADE;`) in `tests/test_yt_cluster.sh`.
- **Result & Non-Regression Test**: `T16` (`RPO=0`, `post_restart=20/20`) and `T_REVERT` (`5/5` intact -> `6/6` plain PG write) verified in `tests/test_yt_cluster.sh`.

### RCA-071 -- YT Async WAN Leader Bypass & `sbtest` `55000` (`#336`)
- **Date / Linked Action**: `2026-11-21` (`ACT-077` / `#336`)
- **Observed Symptom**: Non-monotonic WAN (`yt1`) and `E3_wo` `55000` after `E_rw`.
- **Root Cause Analysis**: Leader `yt1` bypassed `netem`; async `E_rw` locked `sbtest`.
- **Applied Change / Fix**: `r_wan` hits non-Leader `wn`; `r_sb` retry + `prep_sb()` + `YT_ASYNC_MISSING_ONLY=1`.
- **Result & Non-Regression Test**: WAN `8.47->4.78->2.90`, `E3=133.55`, 36/36 `drift=0`; tagged in `v2.4.1` (`#343`, `#345`).

---

### RCA-072 -- Fragmented CLI, Standalone Lifecycle & Missing Engine Routing (`#302`–`#317`)
- **Date / Linked Action**: `2026-11-21` (`ACT-080` / Audit `#1`–`#4`, `#8`, `#11`)
- **Observed Symptom**: `mdb client` hardcoded `mysql`; standalone up/down omitted `--profile`, `traefik`, auto-PKI, `mariadb_ssh:004`, and EOL rejection; `Status`/`Info` ignored `mdb_*` prefixes/HA files; `mdb logs` dropped `--profile`; `mdb mycnf` overwrote `~/.my.cnf` without backup.
- **Root Cause Analysis**: Legacy subcommands targeted root `docker-compose.yml` and MySQL assumptions instead of a shared registry and uniform profile/compose helpers.
- **Applied Change / Fix**: Added `pkg/catalog`, `pkg/docker` profile/multi-compose/image helpers (`#303`, `#305`), engine-aware `mdb client`, `UpProfile` / `--profile "*"`, dynamic `ProjectName()`, `mdb logs` `--profile`, `0600` `~/.my.cnf.bak`, unified `./mdb`/`mdb.cmd`, `setup`/`lint`/`test`, and `pg17-baseline` (`#310`–`#317`, `#333`, `#335`).
- **Result & Non-Regression Test**: `go test ./...` (11/11) + CI `test-and-validate` pass.

---

### RCA-073 -- Non-Portable Timing, `.env` Fallbacks, Runner UX & Doc Drift (`#318`–`#354`)
- **Date / Linked Action**: `2026-11-21` (`ACT-080`, `ACT-081` / Audit `#5`–`#7`, `#9`–`#10`, `#12`)
- **Observed Symptom**: `mdb bench` skipped PG/Mongo; `Makefile` broke without `.env` `DB_ROOT_PASSWORD`, used GNU `timeout 120s` (non-macOS), required host `psql` in `pgpool-status`, and slept fixed `15–30s`; `interactive_runner.py` had PG `inject`, wrong `make info` check, broken HTML escape, and EN retry text in FR; docs omitted `pg17-baseline`/YT details and listed stale `haproxy:2.9-alpine`/`cockroachdb:v24.3.0`.
- **Root Cause Analysis**: Shell/Python tooling and EN/FR docs diverged from the Go catalog and multi-engine Compose stacks without readiness polling or parity checks.
- **Applied Change / Fix**: Added multi-engine `mdb bench` (`#320`), bilingual Go wizard (`#324`, `#329`), portable `seq 1 60` + `docker exec` polling + `rootpass` fallback + `pgpool-status` `docker exec` + `MONGO_NODES` (`setup_rs.sh`) + 13 PG stack targets (`#307`, `#322`, `#325`, `#330`, `#338`), Python fixes/deprecation (`#332`), and EN/FR docs + `v2.5.0` (`#340`, `#341`, `#346`, `#349`, `#350`, `#352`, `#354`).
- **Result & Non-Regression Test**: `unittest` (52 ran: 46 ok, 6 skipped), `go test ./...` (11/11), `release_notes.py --tag v2.5.0 --check`, and CI `test-and-validate` green.

---

### RCA-074 -- Cross-Topology `ComposePS` Orphan Leak & Windows `WSLENV` Stripping
- **Date / Linked Action**: `2026-11-21` (`ACT-083` / Issue `#357`)
- **Observed Symptom**: `mdb status <topo>` returned sibling-stack containers as running; Windows WSL `bash.exe` dropped `extraEnv` (`MONGO_NODES`, `CERT_DIR`, `DB_ROOT_PASSWORD`).
- **Root Cause Analysis**: Docker Compose v2 `ps` defaults `--orphans=true` and `ComposePS` omitted `profilesFor(files)`; WSL strips Windows env vars absent from `WSLENV`.
- **Applied Change / Fix**: Added `--orphans=false` to `ComposePS`/`ComposePSStatus` (plus `profilesFor(files)` in `ComposePS`) and added `docker.MergeEnv` forwarding `extraEnv` keys via `WSLENV` on Windows `bash`.
- **Result & Non-Regression Test**: Verified in `pkg/docker/docker_test.go` and `cmd/mdb/main_test.go`.

### RCA-075 -- Missing `DB_ROOT_PASSWORD` in Setup/Suite Scripts, `test_lab.py` Hang & `DefaultService` Drift
- **Date / Linked Action**: `2026-11-21` (`ACT-084` / Issue `#359`)
- **Observed Symptom**: Setup/`--suite` scripts defaulted PG passwords to `pg_poc_ephemeral` when `.env` was absent while containers used `rootpass`; `make test` hung on `tests/test_lab.py` under WSL; `mdb config` reported `mariadb118` instead of `mariadb114`.
- **Root Cause Analysis**: `BaseTopology.Up`/`runSetupCmd`/`runTestCmd --suite` omitted `DB_ROOT_PASSWORD` when unset; `test_lab.py` lacked connect/subprocess timeouts; `DefaultConfig().DefaultService` was stale.
- **Applied Change / Fix**: Propagated `DB_ROOT_PASSWORD` when unset, passed positional node args to `tests/test_mongo_rs.sh`, added connect/5s timeouts + `TimeoutExpired` handling in `tests/test_lab.py`, and aligned `DefaultService` to `mariadb114`.
- **Result & Non-Regression Test**: Verified in `pkg/topology/topology_test.go`, `cmd/mdb/main_test.go`, `pkg/config/config_test.go`, and `tests/test_python_audit_fixes.py`.

### RCA-076 -- Hardcoded Host Ports `3306`/`5432` Colliding with Local DB Daemons
- **Date / Linked Action**: `2026-11-21` (`ACT-085` / Issue `#362`)
- **Observed Symptom**: `traefik-db-proxy` (`docker-compose.yml`) and `haproxy_galera` (`docker-compose-galera.yml`) failed to bind `0.0.0.0:3306` when host/WSL `mariadb.service` occupied `3306`.
- **Root Cause Analysis**: Only `TRAEFIK_DASHBOARD_PORT` was parameterized, while `3306` and `5432` were hardcoded across Compose, `mdb mycnf`, `tests/test_lab.py`, and Galera HAProxy tests.
- **Applied Change / Fix**: Parameterized `${TRAEFIK_MYSQL_PORT:-3306}`, `${TRAEFIK_PG_PORT:-5432}`, and `${GALERA_LB_PORT:-3306}` in Compose and tests; updated `mdb mycnf` to write `port=${TRAEFIK_MYSQL_PORT:-3306}` and `mdb doctor` to warn when localhost `3306`/`5432` is already bound with override hints.
- **Result & Non-Regression Test**: Verified in `cmd/mdb/main_test.go`, `tests/test_python_audit_fixes.py`, and `mdb lint`.

### RCA-077 -- Hardcoded `repli`/`galera` Names, `-sN` Stripping `\G` Labels & Windows `mdb clean` Mount Colon Split
- **Date / Linked Action**: `2026-11-21` (`ACT-086` / Issue `#365`)
- **Observed Symptom**: `mdb up repli`/`galera` timed out (`No such container: mariadb_01`), `mdb test repli` always returned `UNHEALTHY`, `tests/test_repli.sh` exited 1 at line 135, and `mdb clean repli` on Windows failed with `invalid mode: /workspace`.
- **Root Cause Analysis**: Compose omits `container_name` on `repli`/`galera` nodes; `-sN` suppresses vertical `\G` column labels; `-v C:\...:/workspace` splits on the Windows drive colon under WSL `docker.cmd`.
- **Applied Change / Fix**: Added `resolveNodeContainer` in `pkg/topology`, surfaced setup `stdout` when `stderr` is empty, added `execVerticalQuery` (no `-sN`) in `pkg/dbclient/mysql.go` and `tests/test_repli.sh`, and switched `removeGlobs` to `--mount` with `/mnt/<drive>` WSL fallback (plus slash normalization in `runInjectCmd`).
- **Result & Non-Regression Test**: Verified in `pkg/topology/topology_test.go`, `pkg/dbclient/dbclient_test.go`, and `cmd/mdb/main_test.go`.

### RCA-078 -- Nonexistent `pgpool:4.6` Image, Windows `0777` SSL Keys, Broken `pgpool`/`cockroach`/`yugabyte` Verifiers & `yb_node3` Join Race
- **Date / Linked Action**: `2026-11-21` (`ACT-087` / Issue `#369`)
- **Observed Symptom**: `mdb up pgpool` failed with `manifest for pgpool/pgpool:4.6 not found` (and Windows drvfs mounts expose `server.key` as `0777` to PostgreSQL); `mdb test pgpool` targeted port `5432` instead of `9999`; `mdb test cockroach`/`yugabyte` exited 127 trying `psql`; `yb_node3` crashed once (`Restarts=1`) racing `yb_node2` on `add_master`.
- **Root Cause Analysis**: Docker Hub only publishes `pgpool/pgpool` up to `4.4.3`; PostgreSQL rejects world-readable keys; `PostgresVerifier` omitted `pgpool` `-h 127.0.0.1 -p 9999` and dedicated `cockroach`/`yugabyte` CLI paths; `yb_node2` lacked a healthcheck gating `yb_node3`.
- **Applied Change / Fix**: Pinned `pgpool/pgpool:4.4.3` (Compose + `documentation/pgpool_cluster.md`), copied `pg_node1..3` SSL keys to container-local `0600` `postgres`-owned files, updated `PostgresVerifier` (`pgpool` `127.0.0.1:9999`, `cockroach`, `yugabyte`), and serialized `yb_node2 -> yb_node3` via healthcheck in `docker-compose-yugabyte.yml`.
- **Result & Non-Regression Test**: Verified in `pkg/dbclient/postgres_mongo_test.go` and `mdb lint`.

### RCA-079 -- InnoDB `drvfs` `0777` `.cnf`, Bucardo Restart Race, YT `t16_sigkill_crash` WAL Reload Window & pgEdge Reload Warning
- **Date / Linked Action**: `2026-11-21` (`ACT-088` / Issue `#373`)
- **Observed Symptom**: `mdb up innodb` ignored world-writable `group_replication.cnf` on Windows/WSL2 `drvfs` (`@@gtid_mode=OFF`); `mdb setup bucardo` failed (`bucardo.mcp.pid exists`) leaving the daemon stopped; `tests/test_yt_cluster.sh:149` failed `57P03`/`YT-E1465` right after restarting `yt2`; `pgedge` logged `55P02`/`F0000` on `pg_reload_conf()`.
- **Root Cause Analysis**: Windows `drvfs` exposes bind mounts as `0777`; `bucardo stop` is asynchronous; `yt2` needs 2-3s after `wcl()` to reload WAL files; `pgedge`'s image `postgresql.conf` sets `logging_collector = on` while compose runs `off`.
- **Applied Change / Fix**: Mounted InnoDB `.cnf` to `.src:ro` + copied with `chmod 0644` and exposed `START GROUP_REPLICATION` stderr; waited up to 15s for `bucardo.mcp.pid` removal; added a 15-attempt retry in `t16_sigkill_crash` + `.env` sourcing in YT scripts; aligned `logging_collector = off` in `setup_pgedge.sh`.
- **Result & Non-Regression Test**: Verified in `tests/test_python_audit_fixes.py` (`test_cluster_setup_and_sigkill_guards`) and `mdb lint`.

### RCA-080 -- `mdb report` Standalone Resolution, `mdb bench` MySQL/PG Failures & `mdb inject` MySQL Warning
- **Date / Linked Action**: `2026-11-21` (`ACT-089` / Issue `#376`)
- **Observed Symptom**: `mdb report <standalone>` produced `clusters: 0`; `mdb bench` exited 127 on standalone MySQL/MariaDB/Percona and failed `database "root" does not exist` on PG; `mdb inject` printed `mariadb: command not found` on MySQL.
- **Root Cause Analysis**: `mdb report` bypassed `activeCatalog()` engine/container lookup; `mdb bench` ran `sysbench` directly inside upstream DB images without `sysbench` or `sbtest` setup and omitted `postgres` dbname in `pgbench`; `runInjectCmd` invoked `mariadb` without `command -v`.
- **Applied Change / Fix**: Shared `resolveVerifierTarget` between `mdb test` and `mdb report`; added `runMySQLSysbench` (creates `sbtest`, runs `prepare`+`run` in-container or via transient `--network` container with TLS fallback) and `postgres` dbname in `pgbench`; gated `mariadb` in `runInjectCmd`.
- **Result & Non-Regression Test**: Verified in `cmd/mdb/main_test.go`.

### RCA-081 -- Windows `docker` `WSLENV` Stripping, `pgpool` Substring Collision & Replication Setup `PANIC`
- **Date / Linked Action**: `2026-11-21` (`ACT-090` / Issue `#381`)
- **Observed Symptom**: `mdb.cmd up galera`/`pgpool` dropped `MARIADB_GALERA_BOOTSTRAP=1`/`DB_ROOT_PASSWORD` via WSL `docker.cmd`; `mdb test`/`client pgpool` matched `haproxy_pgpool` (exit 127); `setup_replication.sh` caused `PANIC: pg_control Permission denied` leaving `pg_node2` down.
- **Root Cause Analysis**: `MergeEnv` only set `WSLENV` for `bash`; `docker ps --filter name=pgpool` returned `haproxy_pgpool` first; `setup_replication.sh` wiped live PGDATA and ran `pg_basebackup` as `root`; `docker-compose-pgpool.yml` defaulted password to `postgres` instead of `rootpass`.
- **Applied Change / Fix**: Added `docker`/`docker.exe`/`docker.cmd` to `MergeEnv` `WSLENV` (and `RunCombined`); added exact-match `pickContainerName` in `resolveContainer`/`resolveEnvContainer`; aligned `pgpool` `rootpass` default and switched `setup_replication.sh` to clean `docker stop` + `gosu postgres pg_basebackup` + `docker restart pgpool`.
- **Result & Non-Regression Test**: Verified in `pkg/docker/docker_test.go`, `cmd/mdb/main_test.go`, and `mdb lint`.

### RCA-082 -- Standalone `pfs.cnf` `drvfs` Ignore & Galera 9P NTFS `galera.cache` I/O Timeout
- **Date / Linked Action**: `2026-11-21` (`ACT-091` / Issue `#387`)
- **Observed Symptom**: Standalone MySQL/MariaDB/Percona ignored `0777` bind-mounted `pfs.cnf` on Windows/WSL2 (`@@performance_schema=0` on MariaDB, default `history_size=10` on MySQL); `galera_01` stalled `>120s` in kernel disk I/O allocating 512MB `galera.cache` over 9P drvfs NTFS and logged `lower_case_table_names=2`.
- **Root Cause Analysis**: Windows `drvfs` exposes bind-mounted files as world-writable `0777` and incurs heavy 9P latency for database data directories (`./gdatadir_01..03`); `conf/gcustom_{1,2,3}.cnf` set `gcache.size=512M` vs `tests/test_galera.sh`'s expected `128M`.
- **Applied Change / Fix**: Replaced all 14 standalone `pfs.cnf` bind mounts in `docker-compose.yml` with shared `x-pfs-command: &pfs-command` CLI flags; switched `docker-compose-galera.yml` to named Docker volumes (`galera_data_01..03`) and set `gcache.size=128M` in `conf/gcustom_{1,2,3}.cnf`.
- **Result & Non-Regression Test**: Verified in `tests/test_python_audit_fixes.py` (`test_cluster_setup_and_sigkill_guards`) and `mdb lint`.

### RCA-083 -- Citus Scatter/Deadlock, CRDB `root` `ALTER ROLE` Bypass, Yugabyte `COPY` OOM & pgEdge Pre-Reset Drain
- **Date / Linked Action**: `2026-11-21` (`ACT-093`–`ACT-095` / Issues `#368`, `#372`, `#380`)
- **Observed Symptom**: Citus scattered single-key `pgbench` across 32 shards (`40.56 TPS`) and hit distributed deadlocks on multi-table `DROP`; CRDB `ALTER ROLE ALL SET default_transaction_isolation='read committed'` failed silently for `root` (`42501`); Yugabyte `pgbench -i` `COPY` risked OOM at `PG_SCALE=20`; `pgedge` delta-apply resets diverged if run before peer drain; `sysbench` crashed on YT `55409`.
- **Root Cause Analysis**: `bid`-distributed `pgbench_accounts`/`tellers` prevented single-shard pushdown on `WHERE aid=:aid`/`tid=:tid`; CRDB blocks `ALTER ROLE` on `root` and has no cluster GUC for default isolation; `3072m` Yugabyte containers enforce a `1.5 GiB` tserver hard limit; `spock.delta_apply` computes `-old` deltas relative to local peer state; `sysbench` `drv_pgsql.c` treats only `40001`/`40P01`/`23505` as built-in ignorable errors.
- **Applied Change / Fix**: Switched Citus to 1-shard-per-statement routing + separate autocommit `DROP`s; created dedicated admin role `bench` for `cockroach-rc`; added `batch=50000` chunked `INSERT` loader (`//` for CRDB) + `CACHE 1000` sequences; drained peers before `pgedge` `hs[0]` reset; routed `sysbench` through `/tmp/sb_wrap.lua` `sql_error_ignorable` (`55409`/`40001`/`40P01` + `ROLLBACK`).
- **Result & Non-Regression Test**: Empirically verified on live images and guarded by `TestBenchPgOptimizedLib` (`tests/test_pg_libs.py`).

### RCA-084 -- `mdb inject` `/tmp` `tmpfs` Shadowing & `haproxy_galera` Recreating `galera_01`
- **Date / Linked Action**: `2026-11-21` (`ACT-097` / Issue `#392`)
- **Observed Symptom**: `mdb inject employees galera` failed (`cd: can't cd to /tmp/employees`, exit 2), and `mdb up galera` silently recreated `galera_01` when starting `haproxy_galera`, causing an immediate `mdb test galera` to race and fail exit 127.
- **Root Cause Analysis**: `docker-compose-galera.yml` mounts `tmpfs` at `/tmp` (hiding `docker cp` writes to `/tmp`), and `haproxy_galera` declares `depends_on: [galera_01, galera_02, galera_03]` so `up -d haproxy_galera` without `MARIADB_GALERA_BOOTSTRAP=1` triggered Compose recreation of `galera_01`.
- **Applied Change / Fix**: Switched `runInjectCmd` (`cmd/mdb/commands_admin.go`) to `/var/tmp/` and added `--no-deps` when starting `haproxy_galera` in `pkg/topology/galera.go`.
- **Result & Non-Regression Test**: Verified in `pkg/topology/topology_test.go` and `tests/test_python_audit_fixes.py`.

### RCA-085 -- Bucardo `sbtest4` Peer Wait Timeout & Runner `.env` Credential Precedence (`v2.6.1`)
- **Date / Linked Action**: `2026-11-21` (`ACT-098` / Issue `#394`)
- **Observed Symptom**: (1) `bench_pg_optimized_runner.sh` timed out on `bucardo` during `run_sysbench_opt` (`RuntimeError: Timeout waiting for sbtest4 count=25000 on bucardo_node2`); (2) `pg17-logical` setup failed authentication when a local `.env` existed and credentials were not pre-exported before invoking the runner.
- **Root Cause Analysis**: (1) Trigger-based Bucardo replicates `sync_pgbench` only (`pgbench_*`), does not replicate DDL or `sbtest1..4` to `bucardo_node2`, and `run_sysbench_opt` queries only `hs[0]`, yet `_sb_prepare` waited for `sbtest4` on `hs[1:]`; (2) `bench_pg_optimized_runner.sh` defaulted `PG_PASS`/`DB_ROOT_PASSWORD` to `pg_poc_ephemeral` before sourcing `.env`, causing `docker compose` to receive the fallback while `scripts/*/setup_*.sh` sourced `.env`.
- **Applied Change / Fix**: Excluded `"bucardo"` in `_sb_prepare` (`scripts/bench_pg_opt_workloads.py`), added `cd "$BENCH_ROOT"` + `[ -f .env ] && { set -a; . ./.env; set +a; }` and `DB_ROOT_PASSWORD`-first precedence before `export PG_PASS` in `scripts/bench_pg_optimized_runner.sh`, and released `v2.6.1`.
- **Result & Non-Regression Test**: Verified in `tests/test_pg_libs.py` (`test_sb_prepare_skips_bucardo_slave_wait`, `test_optimized_runner_sources_dotenv_before_pg_pass`), `go test -count=1 ./...`, `bash ./tests/test_config.sh`, and `release_notes.py --tag v2.6.1 --check`.

### RCA-086 -- Missing Self-Contained Patroni Dockerfiles, `conf/patroni.yml` & Root Supervisor Coupling
- **Date / Linked Action**: `2026-11-21` (`ACT-100` / Issue `#396`)
- **Observed Symptom**: `docker-compose-patroni.yml` referenced `patroni-rhel8-{etcd,postgresql,haproxy}:latest` images with no Dockerfiles or `conf/patroni.yml`, while `conf/supervisord-patroni.conf` ran as `root` with an unused `sshd` program and `entrypoint_node.sh` ran unconditional `chown`.
- **Root Cause Analysis**: Patroni originally relied on external RHEL8 builds; running `supervisord` as root violated `IMP-005`, invoking `/usr/sbin/sshd` without `openssh-server` caused crash loops, and Patroni needed `PATRONI_*` env mapping to avoid hardcoded secrets in `/etc/patroni.yml`.
- **Applied Change / Fix**: Added pinned non-root `scripts/patroni/Dockerfile.{etcd,postgresql,haproxy}` and secret-free `conf/patroni.yml`; switched `conf/supervisord-patroni.conf` to `user=postgres` stdout logging without `sshd`; updated `scripts/patroni/entrypoint_node.sh` for non-root cert staging and `PATRONI_*` credential export.
- **Result & Non-Regression Test**: All 3 images built cleanly with 0 HIGH/WARN/INFO on `lint_dockerfile.py`, and `go test`, `unittest`, and `mdb lint` pass.

### RCA-087 -- HAProxy mTLS REST Check Rejection, Startup Race & Default Password Drift in Patroni
- **Date / Linked Action**: `2026-11-21` (`ACT-102` / Issue `#401`)
- **Observed Symptom**: Under `PATRONI_VERIFY_CLIENT=required`, HAProxy health checks without a client certificate fail TLS handshakes; starting `node1..3` and `haproxy` concurrently without `service_healthy` triggered etcd `3.0.0`/`/v3alpha` startup races and HAProxy `ECONNREFUSED` alerts; `POSTGRES_PASSWORD` defaulted to `postgres` instead of repo default `rootpass`.
- **Root Cause Analysis**: `conf/haproxy-patroni.cfg` used `verify none` without `crt /certs/haproxy.pem` or `resolvers docker` and logged to non-existent `/dev/log`; `docker-compose-patroni.yml` omitted `build:` sections and `condition: service_healthy` dependencies.
- **Applied Change / Fix**: Wired `build:`, `condition: service_healthy`, and `POSTGRES_PASSWORD=${DB_ROOT_PASSWORD:-rootpass}` in `docker-compose-patroni.yml`; configured HAProxy stdout logging, `resolvers docker`, and mTLS REST checks (`verify required ca-file /certs/ca.crt crt /certs/haproxy.pem`).
- **Result & Non-Regression Test**: Live `mdb up patroni` reaches 7/7 healthy containers with HAProxy Layer7 mTLS 200 OK checks (`4-7ms`) and zero `ECONNREFUSED` alerts; `mdb lint` and `go test` pass.

### RCA-088 -- Patroni 4.x `streaming`/`Primary` Verifier Gap & Hardcoded Network/HTTP Checks in `test_patroni.sh`
- **Date / Linked Action**: `2026-11-21` (`ACT-103` / Issue `#402`)
- **Observed Symptom**: `mdb test patroni` undercounted Patroni 4.1.5 replicas reporting `State: "streaming"` (degrading 3/3 to 1/3); `tests/test_patroni.sh` hardcoded `multi-db-docker-env_patroni_net`, omitted `PGPASSWORD` in `run_psql`, used GNU-only `grep -oP`, and queried `http://localhost:7000/` against HTTPS+auth HAProxy stats.
- **Root Cause Analysis**: `pkg/dbclient/postgres.go` checked only `running` and `Leader` (omitting Patroni 3.x/4.x `streaming` and `Primary`); `tests/test_patroni.sh` predated worktree compose project names, TLS-authenticated `pg_hba.conf`, and HTTPS HAProxy stats.
- **Applied Change / Fix**: Updated `verifyPatroni` in `pkg/dbclient/postgres.go` for `running`/`streaming` and `Leader`/`Primary` (+ unit tests); updated `tests/test_patroni.sh` and `tests/test_failover.sh` (dynamic network inspection, `PGPASSWORD`, `Leader|Primary`, `awk`, HTTPS stats); added static Patroni Dockerfile/mTLS test in `tests/test_repo_static.py`.
- **Result & Non-Regression Test**: Verified live `mdb test patroni` HEALTHY `3/3`, `--suite` `14/14`, failover `1/1`, `TestPostgresVerifier_VerifyCluster`, and `test_patroni_self_contained_dockerfiles_and_mtls`.

### RCA-089 -- Benchmark Runner `.env` Bypass, Ignored `BENCH_OUT_DIR` & Windows `TemporaryDirectory` Lock
- **Date / Linked Action**: `2026-11-22` (`ACT-107` / Issue `#418`)
- **Observed Symptom**: V1/V2/PG18/YT/extended runners skipped `.env` or passed `.env.example`, causing auth mismatches against `setup_*.sh`; V1 and optimized runners ignored `BENCH_OUT_DIR`; `bench_pg_multimaster.sh` left CSV read handle open; Windows `TemporaryDirectory` cleanup raised `PermissionError`.
- **Root Cause Analysis**: Five runners lacked `cd "$BENCH_ROOT"` + `.env` sourcing + `DB_ROOT_PASSWORD`-first precedence; V1/opt runners lacked `BENCH_OUT_DIR` wiring; WSL `bash.EXE` held `cwd` during temp cleanup on Windows.
- **Applied Change / Fix**: Added `cd` + `.env` sourcing + `DB_ROOT_PASSWORD` precedence across all 5 runners and `test_pg_extended_matrix.sh`, removed `--env-file .env.example` and closed/atomized CSV I/O in `bench_pg_multimaster.sh`, wired `BENCH_OUT_DIR` in V1/optimized runners, and passed `ignore_cleanup_errors=True` in `tests/test_pg_libs.py`.
- **Result & Non-Regression Test**: Verified Windows + WSL Python `unittest` (`0` errors), `go test -count=1 ./...`, `bash -n`, and `tests/test_config.sh`.

### RCA-090 -- Missing V2 Summary CSV `FileNotFoundError`, Unclosed CSV Handles, Silent `wcnt` Timeout & `YT_RETRY_PY` Disconnect Crash
- **Date / Linked Action**: `2026-11-22` (`ACT-108` / Issue `#420`)
- **Observed Symptom**: `append_summary_preserving` crashed with `FileNotFoundError` when `benchmark_summary.csv` did not exist; `upsert_modular_csv`/`upsert_pg18_csv` leaked file handles (`ResourceWarning`) and wrote non-atomically; `wcnt` returned `None` on 45s timeout; `YT_RETRY_PY` crashed worker threads on `c.rollback()` after disconnect and interpolated password in DSN strings.
- **Root Cause Analysis**: V2/PG18 CSV code lacked existence guards, `with` blocks, and `.csv.tmp` rename; `wcnt` omitted a final `RuntimeError`; `YT_RETRY_PY` lacked connection-drop `rollback()`/reconnect handling and kwarg connection arguments.
- **Applied Change / Fix**: Fixed `append_summary_preserving` (missing-file `COLS` header + atomic write), consolidated `write_csv_atomic`, `upsert_csv`, and hardened `YT_RETRY_PY` in `scripts/bench_pg_lib.py`, raised `RuntimeError` in `wcnt`, and delegated `upsert_modular_csv`/`upsert_pg18_csv` to `upsert_csv`.
- **Result & Non-Regression Test**: Verified Windows + WSL Python `unittest` (`0` ResourceWarnings), `go test -count=1 ./...`, and `tests/test_config.sh`.

### RCA-091 -- Duplicated `YT_RETRY_PY`, Unquoted YT `sysbench` Password & Unclosed YT Resume CSV
- **Date / Linked Action**: `2026-11-22` (`ACT-109` / Issue `#422`)
- **Observed Symptom**: `bench_yt_runner.sh` and `bench_pg_opt_common.py` duplicated `YT_RETRY_PY`, `wcnt_opt`, and atomic CSV code; `bench_yt_runner.sh` interpolated `PW` directly in `bash -c` `sysbench` strings and left `ex_path.open()` unclosed.
- **Root Cause Analysis**: YT/Opt runners copied inline `YT_RETRY_PY` and CSV logic instead of importing from `bench_pg_lib.py`.
- **Applied Change / Fix**: Imported `YT_RETRY_PY`, `write_csv_atomic`, `upsert_csv`, and `wcnt` from `bench_pg_lib.py`, passed `--pgsql-password="$PGPASSWORD"` via `bc(..., PW, ...)` in `bench_yt_runner.sh`, and wrapped `ex_path.open()` in `with`.
- **Result & Non-Regression Test**: Verified Windows + WSL Python `unittest`, `go test -count=1 ./...`, `bash -n`, and `tests/test_config.sh`.

### RCA-092 -- Swallowed `pgbench` Exit Codes, Unsampled `C_multinode_ro` Logs & `pg-birep` `reset_ds` Drift Leak
- **Date / Linked Action**: `2026-11-22` (`ACT-110` / Issue `#424`)
- **Observed Symptom**: `pb_run`/`pb_run_opt` masked `pgbench` crashes with `||true` and logged `PASS_CONVERGED` at `0.0` TPS; `C_multinode_ro` wrote ~1M lines without sampling; `reset_ds` skipped `history` drain and `hs[1]` reset on `pg-birep`; `run_sb` left `pw` unquoted.
- **Root Cause Analysis**: Stream exit codes were discarded (`||true`/`wait||true`), `C_multinode_ro` omitted `--sampling-rate`, and `reset_ds` reset only `hs[0]`.
- **Applied Change / Fix**: Hardened `pb_run` in `bench_pg_lib.py` (stream exit capture, abort/`tps==0` `RuntimeError`, `--sampling-rate=0.05` on `C_multinode_ro`, `/tmp/pb_*` `finally` cleanup), added `history` pre-drain + `hs[1:]` balance reset in `reset_ds`, and quoted `run_sb` password via `PGPASSWORD`.
- **Result & Non-Regression Test**: Verified Windows + WSL Python `unittest`, `go test -count=1 ./...`, and `tests/test_config.sh`.

### RCA-093 -- Duplicated `pb_run_opt`/`conv_chk_opt` Loops & Missing `pg18-birep` Pre-Drain in `reset_ds`
- **Date / Linked Action**: `2026-11-22` (`ACT-111` / Issue `#426`)
- **Observed Symptom**: `bench_pg_opt_common.py` still ran its own copy of `pb_run_opt` (`||true`, unsampled `C_multinode_ro`, unclosed handles) and `conv_chk_opt`, while `reset_ds` pre-drain skipped `pg18-birep`.
- **Root Cause Analysis**: Shared helpers were split across `bench_pg_lib.py` and `bench_pg_opt_common.py` without callback injection for unit test patches.
- **Applied Change / Fix**: Added `assert_zero_containers`, `tc_netem`, `ref_sub`, generalized `conv_chk`, and `pg18-birep` pre-drain/reset to `bench_pg_lib.py` with `sh_fn`/`pq_fn`/`bc_fn` hooks, and rewired `bench_pg_opt_common.py` to delegate directly.
- **Result & Non-Regression Test**: Verified Windows + WSL Python `unittest`, `go test -count=1 ./...`, and `tests/test_config.sh`.

### RCA-094 -- Fake `--env` Compose Flag & Missing `wsl` `WSLENV`
- **Date / Action**: `2026-11-21` (`ACT-112` / `#412`)
- **Symptom**: `ComposeUpProfiles` used `--env` stripped by `extractComposeEnv`; `mergeEnv` missed `wsl`/`wsl.exe`; `*Client` lacked `ResolveContainer`.
- **5 Whys**: (1) `runCompose` used `Run` vs `RunWithEnv`. (2) Tests checked `--env` in `Calls`. (3) `mergeEnv` missed `wsl`.
- **Fix**: `runCompose` (`compose.go`); drop `extractComposeEnv`, `wsl`/`wsl.exe`, `ResolveContainer` (`client.go`); tests.
- **Test**: `docker_test.go`, `topology_test.go`, `go test ./...` (11/11), `mdb lint` pass.

### RCA-095 -- Unclosed `bench_pg_v2_runner.sh` Log Handle & Missing `bench_pg18_lib` / `ResourceWarning` Coverage
- **Date / Linked Action**: `2026-11-22` (`ACT-113` / Issue `#413`)
- **Observed Symptom**: `scripts/bench_pg_v2_runner.sh` opened `(LOGD / f"{t}.log").open(...)` manually outside a `with` context manager (risking leaked descriptors if `run_topo` failed before or inside `finally` cleanup), `scripts/bench_pg18_lib.py` lacked dedicated unit tests in `tests/test_pg_libs.py`, and no static guard enforced `.open(` context-manager usage across `scripts/*.py` and `scripts/*.sh`.
- **Root Cause Analysis**: Conditional logging in `run_topo` used `... if is_new else None` with manual `logf.close()` instead of `contextlib.nullcontext()`, while unclosed `.open(` handles escaped CI without `-W error::ResourceWarning` and static `.open(` checks.
- **Applied Change / Fix**: Imported `nullcontext` in `scripts/bench_pg_v2_runner.sh` and wrapped `run_topo(topo, logf)` in a `with` block in the topology loop; added `TestBenchPg18Lib` (`assert_zero_pg18_containers`, `pb_run_pg18`, `upsert_pg18_csv`) and `TestBenchResourceHygiene` (`ResourceWarning` check on `upsert_modular_csv`/`upsert_pg18_csv` + static `.open(` `with`-guard scan) in `tests/test_pg_libs.py`.
- **Result & Non-Regression Test**: Verified `python -W error::ResourceWarning -m unittest discover -s tests -v` (`67` ran: `61` OK, `6` skipped in `test_lab.py`), `go test -count=1 ./...` (`11/11`), and `go run ./cmd/mdb lint` (`70` scripts, `21` compose files).

### RCA-096 -- Hardcoded HAProxy Stats Credentials & Unquoted Paths / `700` Cert Dir in Patroni `generate_certs.sh`
- **Date / Linked Action**: `2026-11-22` (`ACT-114` / Issue `#414`)
- **Observed Symptom**: `conf/haproxy-patroni.cfg` and `tests/test_patroni.sh` hardcoded `admin:adminpass` for the HAProxy HTTPS stats endpoint without Compose/`.env.example` parameterization, while `scripts/patroni/generate_certs.sh` left `$CERT_DIR`, `$name`, `$cn`, and `$1` unquoted and used `chmod 700 "$CERT_DIR"` instead of `755` (`IMP-003` / `04_best_practices.md`).
- **Root Cause Analysis**: HAProxy stats auth was originally authored before `.env` credential decoupling, and `generate_certs.sh` omitted quotes around path expansions while tightening the parent certificate directory to `700` rather than restricting only private keys (`*.key`, `haproxy.pem`) to `600`.
- **Applied Change / Fix**: Parameterized HAProxy stats auth via `"$HAPROXY_STATS_AUTH"` in `conf/haproxy-patroni.cfg`, `docker-compose-patroni.yml` (`${HAPROXY_STATS_AUTH:-admin:adminpass}`), `tests/test_patroni.sh`, and `.env.example`; quoted all variable expansions and aligned `chmod 755 "$CERT_DIR"` in `scripts/patroni/generate_certs.sh`; added static assertions in `tests/test_repo_static.py`.
- **Result & Non-Regression Test**: Verified live `haproxy -c -V` and Basic Auth enforcement (`200`/`401`) inside `patroni-rhel8-haproxy:latest`, live `generate_certs.sh` execution with spaces in `CERT_DIR`, `python -W error::ResourceWarning -m unittest discover -s tests -v` (`67` ran: `61` OK, `6` skipped), `go test -count=1 ./...` (`11/11`), and `go run ./cmd/mdb lint` (`70` scripts, `21` compose files).

### RCA-097 -- Premature `sbtest1..4` Drop, Silent `srsubstate='r'` Timeout & Opt Bi-Dir Drift Leak
- **Date / Linked Action**: `2026-11-22` (`ACT-115` / Issue `#428`)
- **Observed Symptom**: `_sb_cleanup` slept a fixed 2s before dropping `sbtest1..4`; `_sb_prepare` exited the `srsubstate='r'` loop silently on timeout; `reset_ds_opt` skipped `history` drain and peer resets on `pg-birep`/`pg18-birep`; `sysbench` interpolated `pw` unquoted.
- **Root Cause Analysis**: Logical cleanup relied on wall-clock sleeps instead of `pg_stat_replication` `replay_lsn`, subscription prep omitted a timeout exception, and `reset_ds_opt` handled `pgedge` only.
- **Applied Change / Fix**: Added `wait_wal_replay`, `wait_sub_ready`, and `drop_sb_sub` in `bench_pg_lib.py`; updated `bench_pg_opt_workloads.py` to pass `pw` via `PGPASSWORD` with `shlex.quote`, pre-drain/reset `pg-birep`/`pg18-birep` peers, and enforce WAL/subscription readiness.
- **Result & Non-Regression Test**: Verified Windows + WSL Python `unittest` (`-W error::ResourceWarning`), `go test -count=1 ./...`, and `tests/test_config.sh`.

### RCA-098 -- Split Hardcoded Catalog Metadata & Inline Container Resolution into Atomic Slice 4A (`#415`)
- **Date / Linked Action**: `2026-11-22` (`ACT-116` / Issue `#415`)
- **Observed Symptom**: `pkg/catalog.Environment` lacked `SetupArgs`, `SetupEnv`, and `DefaultDB` fields (forcing hardcoded `mongo8` overrides and missing `labdb` defaults downstream), `pkg/interactive.VerifyEnvironment` duplicated `client.PS` resolution without exact-match preference or nil/empty guards, and combining all 5 cleanup slices produced `25,260` diff bytes (`> 15,000` `IMP-001` limit).
- **Root Cause Analysis**: Setup arguments/env and `POSTGRES_DB` defaults evolved per caller before `catalog.Environment` carried them, `interactive` predated `Client.ResolveContainer`, and multi-package dead-code deletion plus catalog refactoring exceeded a single `< 15,000`-byte PR.
- **Applied Change / Fix**: Executed sequential 3-PR split (`#415` -> `#432` -> `#433`); in Slice 4A (`#415`), added `DefaultDB`/`SetupArgs`/`SetupEnv` + `cloneEnv` copies + `mongo8` & 10 PG `labdb` entries in `pkg/catalog/catalog.go`, unit tests in `pkg/catalog/catalog_test.go`, and `client.ResolveContainer` in `pkg/interactive/steps.go`.
- **Result & Non-Regression Test**: Verified `go test -count=1 ./...` (`11/11`), `go vet ./...`, `go run ./cmd/mdb lint` (`70` scripts + `21` Compose files), and `python -W error::ResourceWarning -m unittest discover -s tests -v` (`67` ran: `61` OK, `6` skipped in `test_lab.py`).

### RCA-099 -- Duplicated `run_wan_netem`/Logical Sysbench Loops & Unquoted Passwords in V2 Lib
- **Date / Linked Action**: `2026-11-22` (`ACT-117` / Issue `#434`)
- **Observed Symptom**: `bench_pg_v2_lib.py` duplicated `assert_zero_containers`, `_ref`, `_drop_sb_sub`, `_tc`, and `run_wan_netem`, interpolated `pw` in sysbench commands, slept 3s before dropping `sbtest1..4`, and ignored `srsubstate='r'` timeouts.
- **Root Cause Analysis**: V2 harness predated shared `bench_pg_lib` primitives and `PGPASSWORD` env injection.
- **Applied Change / Fix**: Added `run_wan_netem` in `bench_pg_lib.py`; delegated `bench_pg_opt_workloads.py` and `bench_pg_v2_lib.py` wrappers while passing `pw` via `PGPASSWORD` and enforcing `wait_wal_replay`/`wait_sub_ready`.
- **Result & Non-Regression Test**: Verified Windows + WSL Python `unittest` (`-W error::ResourceWarning`), `go test -count=1 ./...`, and `tests/test_config.sh`.

### RCA-100 -- Duplicated PG 18 Helpers, Fixed `sleep 2` Teardown & Unquoted `sysbench` Credentials
- **Date / Linked Action**: `2026-11-22` (`ACT-118` / Issue `#437`)
- **Observed Symptom**: `bench_pg18_lib.py` duplicated `assert_zero_containers`, `_ref`, `conv_chk`, `_drop_sb_sub`, `_tc`, `run_wan_netem`, and `pg18-birep` peer reset, passed `pw` unquoted in `sysbench` commands, slept 2s before dropping `sbtest1..4`, and ignored `srsubstate='r'` timeouts.
- **Root Cause Analysis**: `bench_pg18_lib.py` copied V2 patterns instead of delegating to `bench_pg_lib.py` and using `PGPASSWORD` + `pg_stat_replication` / subscription checks.
- **Applied Change / Fix**: Rewired `bench_pg18_lib.py` wrappers to `bench_pg_lib.py`, removed redundant `pg18-birep` reset SQL, passed `pw` via `PGPASSWORD` + `shlex.quote`, and enforced `wait_sub_ready` and `wait_wal_replay`.
- **Result & Non-Regression Test**: Verified Windows + WSL Python `unittest` (`-W error::ResourceWarning`), `go test -count=1 ./...`, and `tests/test_config.sh`.

### RCA-101 -- Duplicate Setup Maps, Inline Node Resolution & Dead `SysbenchRunner` (`#432`)
- **Date / Linked Action**: `2026-11-22` (`ACT-119` / Issue `#432`)
- **Observed Symptom**: `pkg/topology` duplicated 17 setup entries, `mongo8` args/env, and `resolveNodeContainer`, while `pkg/bench/sysbench.go` kept unused `CommandExecutor`/`SysbenchConfig`/`SysbenchRunner`.
- **Root Cause Analysis**: Topology predated `catalog` SSOT fields and `ResolveContainer`, and `SysbenchRunner` remained after benchmarks moved to Python/shell runners.
- **Applied Change / Fix**: Wired `BaseTopology.Up` to `catalog.DefaultCatalog().Lookup`, replaced `resolveNodeContainer` in `topology.go`/`galera.go` with `client.ResolveContainer`, and deleted dead `SysbenchRunner`/`mockExecutor` code in `pkg/bench/sysbench*.go`.
- **Result & Non-Regression Test**: Verified zero callers via `git grep`, `go test -count=1 ./...` (`11/11`), `go vet ./...`, `go run ./cmd/mdb lint` (`70` shell scripts + `21` Compose files), and `python -W error::ResourceWarning -m unittest discover -s tests -v` (`67` ran: `61` OK, `6` skipped).

### RCA-102 -- Unbounded `pg_basebackup` Partial-Dir Loops, Unescaped `conninfo` & Reversed Password Order
- **Date / Linked Action**: `2026-11-22` (`ACT-120` / Issue `#440`)
- **Observed Symptom**: Streaming standbys wiped `PGDATA` once outside `until pg_basebackup`, risking infinite failure after partial clones; `primary_conninfo` left special password chars unescaped; Citus/YT prioritized `PG_LAB_PASSWORD` before `DB_ROOT_PASSWORD`.
- **Root Cause Analysis**: Standby entrypoints lacked per-attempt wipe, retry caps, and two-level libpq/GUC escaping; Citus/YT compose and scripts inverted repo fallback precedence.
- **Applied Change / Fix**: Moved `rm -rf` inside bounded 30-attempt `pg_basebackup` loops and escaped `primary_conninfo` via `esc_lp`/`esc_guc`; aligned `DB_ROOT_PASSWORD`-first order in `citus`/`yt-cluster`.
- **Result & Non-Regression Test**: Verified `docker compose config -q`, `bash -n`, Win/WSL `unittest`, `go test -count=1 ./...`, and `tests/test_config.sh`.

### RCA-103 -- Duplicate `mdb` Container Switch, `pickContainerName`, and Hardcoded `mongo8` Setup (`#433`)
- **Date / Linked Action**: `2026-11-22` (`ACT-121` / Issue `#433`)
- **Observed Symptom**: `cmd/mdb/main.go` kept a 45-line `defaultContainer` switch (missing standalone IDs and defaulting to `mariadb-11.8`), `pickContainerName`/`resolveContainer` duplicated `Client.ResolveContainer`, and `cmd/mdb/commands_lint.go` hardcoded `mongo8` `SetupArgs`/`SetupEnv`.
- **Root Cause Analysis**: CLI helpers predated `pkg/catalog` SSOT fields (`SetupArgs`, `SetupEnv`, standalone `Container` entries) and `docker.Client.ResolveContainer`.
- **Applied Change / Fix**: Delegated `defaultContainer` to `activeCatalog().Lookup` (fallback `mariadb-11.4`), deleted `pickContainerName`/`resolveContainer`, wired `resolveEnvContainer` to `client.ResolveContainer`, read `SetupArgs`/`SetupEnv` from `pkg/catalog` in `planSetup`/`runTestCmd`, and added unit checks in `cmd/mdb/main_test.go`.
- **Result & Non-Regression Test**: Verified zero callers via `git grep`, `go test -count=1 ./...` (`11/11`), `go vet ./...`, `go run ./cmd/mdb lint` (`70 shell scripts + 21 Compose files`), and `python -W error::ResourceWarning -m unittest discover -s tests -v` (`67` ran: `61` OK, `6` skipped).

### RCA-104 -- Unchecked YB/CRDB Quorum Timeouts, Exposed `.bucardorc` & Mutating `test_config.sh`
- **Date / Linked Action**: `2026-11-22` (`ACT-122` / Issue `#443`)
- **Observed Symptom**: `setup_cockroach.sh`/`setup_yugabyte.sh` continued after cluster timeout; `setup_bucardo.sh` left `/root/.bucardorc` mode `644` and expanded `$PG_PASS` unquoted; `setup_replication.sh` left SQL/shell creds unescaped; `test_pgpool.sh` hardcoded network + unbounded `curl`; `test_config.sh` called `chmod +x` during lint.
- **Root Cause Analysis**: Quorum loops lacked post-loop `exit 1` checks, setup scripts interpolated raw secrets, and `test_pgpool.sh`/`test_config.sh` used static names and side-effecting permission fixes.
- **Applied Change / Fix**: Added `INIT_OK`/`LIVE=3`/`TS_CNT=3` `exit 1` guards, `mktemp` + `v25.4`, `<<'EOF'` + `chmod 600` + `-e PGPASSWORD`, SQL/env escaping, `docker inspect` network + `--max-time 5`, and non-mutating `test_config.sh` check.
- **Result & Non-Regression Test**: Verified `bash -n`, `tests/test_config.sh`, Windows + WSL Python `unittest`, and `go test -count=1 ./...`.

### RCA-105 -- Halted `sub_from_node2` After Dual Conflicts, Fixed `/tmp/lb18.out`, `v24.3.0` Labels & Citus/YT Order
- **Date / Linked Action**: `2026-11-22` (`ACT-123` / Issue `#445`)
- **Observed Symptom**: `test_pg18_birep.sh` disabled `sub_from_node2` across both `9101` and `9201` blocks with one `skerr`, halting `N2->N1` apply on the second `23505`; it also wrote fixed `/tmp/lb18.out`, Citus/YT tests reversed `DB_ROOT_PASSWORD` fallback order, and Cockroach labels still said `v24.3.0`.
- **Root Cause Analysis**: Conflict skip lacked intermediate recovery before `9201`, `/tmp/lb18.out` lacked `mktemp` + `trap`, and test strings drifted after `v25.4`.
- **Applied Change / Fix**: Recovered and verified `sub_from_node2` after `9102` and `9201`, replaced `/tmp/lb18.out` with `mktemp` + `trap`, updated `v25.4` labels in `test_cockroach.sh`/`test_pg_extended_matrix.sh`, and aligned `DB_ROOT_PASSWORD`-first order in `test_citus.sh`/`test_yt_cluster.sh`. Remaining 7 fixed-`/tmp` test scripts split to a follow-up PR to stay `< 14,800` B.
- **Result & Non-Regression Test**: Verified `bash -n`, `tests/test_config.sh`, Windows + WSL `-W error::ResourceWarning` `unittest`, and `go test -count=1 ./...`.

### RCA-106 -- Concurrent Fixed `/tmp/*.out` Collisions Across Seven PG Bash Test Suites
- **Date / Linked Action**: `2026-11-22` (`ACT-124` / Issue `#447`)
- **Observed Symptom**: Seven PG functional test scripts wrote host temporary logs to hardcoded `/tmp/{lb,lbuc,ll,ll18,ls,pg_sync_stall,pg18_sync_stall}.out` paths without `EXIT` cleanup traps.
- **Root Cause Analysis**: Ad-hoc output redirections omitted `mktemp` and `trap`, leaving stale artifacts on interruption and risking races across concurrent runs.
- **Applied Change / Fix**: Replaced all 7 hardcoded `/tmp/*.out` paths with `mktemp` variables guarded by `trap 'rm -f ...' EXIT`.
- **Result & Non-Regression Test**: Verified `bash -n`, `tests/test_config.sh`, Windows + WSL `-W error::ResourceWarning` `unittest`, and `go test -count=1 ./...`.

### RCA-107 -- Duplicated PG 17/18 Physical Streaming Setup Scripts Across Directories
- **Date / Linked Action**: `2026-11-22` (`ACT-125` / Issue `#449`)
- **Observed Symptom**: `scripts/pg18_streaming/setup_pg18_streaming.sh` duplicated `scripts/pg_streaming/setup_pg_streaming.sh` verbatim apart from container, slot, and `io_method` output names.
- **Root Cause Analysis**: Separate PG 17 and PG 18 setup files lacked a shared helper library and parameterized runner, causing fixes to drift across versions.
- **Applied Change / Fix**: Extracted `scripts/pg_common/lib.sh` and `scripts/pg_common/setup_streaming.sh`, replacing both setup scripts with thin wrappers so all `Makefile`/`mdb`/benchmark callers stay compatible. Logical and birep parameterization split to a follow-up PR (`< 14,800` B).
- **Result & Non-Regression Test**: Verified `bash -n`, mock-docker smoke test, `tests/test_config.sh`, Windows + WSL `-W error::ResourceWarning` `unittest`, and `go test -count=1 ./...`.

### RCA-108 -- `mdb inject` Poll, `mysql_node1` & Client Targets
- **Date / Linked Action**: `2026-11-22` (`ACT-126` / `#416`)
- **Observed Symptom**: `runInjectCmd` skipped timeout/cancel/`ResolveContainer`; `mysql_node1` hit PG; static CRDB/YB/`DefaultDB`.
- **Root Cause Analysis**: Poll lacked `ctx.Done()`/`!ready`; `"node"` before MySQL; static hosts/DB; `streamCommand` `func`.
- **Applied Change / Fix**: `streamCommand` var, `select`/`!ready`/`ResolveContainer`, MySQL-first, dynamic args, `shortcut:`, tests.
- **Result & Non-Regression Test**: `go test`, `go vet`, `mdb lint`, `unittest`, `release_notes.py` OK.

### RCA-109 -- Duplicated PG 17/18 Logical Replication Setup Scripts Across Directories
- **Date / Linked Action**: `2026-11-22` (`ACT-127` / Issue `#451`)
- **Observed Symptom**: `scripts/pg18_logical/setup_pg18_logical.sh` duplicated `scripts/pg_logical/setup_pg_logical.sh` verbatim apart from container, publication/subscription, and `substream` output names, and omitted backslash/space escaping in subscription `conninfo`.
- **Root Cause Analysis**: Separate PG 17 and PG 18 scripts reimplemented `run_sql`, polling loops, and `pg_subscription` creation independently.
- **Applied Change / Fix**: Extracted `scripts/pg_common/setup_logical.sh` backed by `lib.sh` (`wait_pg_nodes`, `esc_conn_val`) and converted both entry points into thin wrappers. Bidirectional birep parameterization follows in the next PR (`< 14,800` B).
- **Result & Non-Regression Test**: Verified `bash -n`, mock-docker smoke test, `tests/test_config.sh`, Windows + WSL `-W error::ResourceWarning` `unittest`, and `go test -count=1 ./...`.

### RCA-110 -- Duplicated PG 17/18 Bidirectional Replication Setup Scripts Across Directories
- **Date / Linked Action**: `2026-11-22` (`ACT-128` / Issue `#454`)
- **Observed Symptom**: `scripts/pg18_birep/setup_pg18_birep.sh` duplicated `scripts/pg_birep/setup_birep.sh` verbatim apart from node and publication names, and omitted full libpq backslash/space escaping for `PG_PASS`.
- **Root Cause Analysis**: Parallel PG 17 and PG 18 bidirectional setups copied the entire sequence/table/subscription script instead of parameterizing a shared runner.
- **Applied Change / Fix**: Extracted `scripts/pg_common/setup_birep.sh` backed by `lib.sh` (`wait_pg_nodes`, `esc_conn_val`) and converted both entry points into thin wrappers, completing `#191.20`.
- **Result & Non-Regression Test**: Verified `bash -n`, mock-docker smoke test, `tests/test_config.sh`, Windows + WSL `-W error::ResourceWarning` `unittest`, and `go test -count=1 ./...`.

### RCA-111 -- Missing HAProxy Docker Resolvers, L7 Checks & Distributed PG Healthchecks
- **Date / Linked Action**: `2026-11-22` (`ACT-129` / Issue `#456`)
- **Observed Symptom**: `pg_birep`, `pg18_birep`, and `pgedge` HAProxy configs lacked `resolvers docker` / `init-addr` (failing offline `-c` resolution and risking stale container IPs) and used raw TCP checks alongside `yugabyte`; `yb_node3`, `crdb_node1..3`, and all 5 HAProxy services lacked `healthcheck`s, `haproxy_yugabyte` waited only on `yb_node1`, and `haproxy_pgedge` omitted stats port `15459:8404`.
- **Root Cause Analysis**: Initial Compose/HAProxy templates omitted Docker DNS resolver stanzas, Layer-7 protocol probes, and uniform health/port definitions across stacks.
- **Applied Change / Fix**: Added `resolvers docker`, `init-addr last,libc,none resolvers docker`, and `option pgsql-check` across all PG/Yugabyte HAProxy configs; added `yb_node3` + `crdb_node1..3` (`/health?ready=1`) + all 5 HAProxy `:8404/stats` healthchecks, `yb_node1..3` `service_healthy` dependencies on `haproxy_yugabyte`, and `127.0.0.1:15459:8404` on `haproxy_pgedge`.
- **Result & Non-Regression Test**: Verified all 5 `haproxy -c -f` checks, `docker compose config -q`, `tests/test_config.sh`, Windows + WSL `-W error::ResourceWarning` `unittest`, and `go test -count=1 ./...`.

### RCA-112 -- Incomplete Static Coverage of HAProxy Configs, Compose Healthchecks & Env Order
- **Date / Linked Action**: `2026-11-22` (`ACT-130` / Issue `#458`)
- **Observed Symptom**: `tests/test_repo_static.py` checked DNS resolvers only on `yugabyte` and `cockroach` HAProxy configs and omitted checks for L7 protocol probes, `yb_node3`/`crdb_node1..3`/HAProxy healthchecks, `15459:8404` on `haproxy_pgedge`, and Citus/YT `DB_ROOT_PASSWORD` precedence.
- **Root Cause Analysis**: Initial static guard asserted only 2 HAProxy stacks and skipped healthcheck/port/env regression assertions.
- **Applied Change / Fix**: Extended `test_pg_compose_durable_tunings_and_haproxy_ram_caps` across all 5 HAProxy PG stacks and Citus/YT files; benchmark library unit test expansion follows in PR 9B (`< 14,800` B).
- **Result & Non-Regression Test**: Verified Windows + WSL `-W error::ResourceWarning` `unittest`, `go test -count=1 ./...`, and `tests/test_config.sh`.

### RCA-113 -- Missing Unit Coverage for Runners, `pb_run` Aborts, `reset_ds`, `YT_RETRY_PY` & PG18
- **Date / Linked Action**: `2026-11-22` (`ACT-131` / Issue `#460`)
- **Observed Symptom**: Only 1 of 6 benchmark/extended runners had `.env` sourcing tests, `bench_pg18_lib` lacked sysbench/WAN netem coverage, and `pb_run`, `wcnt`/`wait_*`, `reset_ds`, `append_summary_preserving` (missing file), and `YT_RETRY_PY` lacked deterministic regression tests.
- **Root Cause Analysis**: Initial benchmark test suite covered happy-path CSV/parsing helpers before bugfixes landed across all 5 harnesses.
- **Applied Change / Fix**: Added deterministic unit tests for all 6 runners, `pb_run`/`pb_run_opt`, `wcnt`/`wait_sub_ready`/`wait_wal_replay`, `reset_ds`/`reset_ds_opt`, missing-file V2 upsert, in-process `YT_RETRY_PY` socket drops, `run_append_only_opt`, and `bench_pg18_lib`, completing `#191.16`.
- **Result & Non-Regression Test**: Verified Windows + WSL `-W error::ResourceWarning` `unittest`, `go test -count=1 ./...`, and `tests/test_config.sh`.

### RCA-114 -- `v2.6.2` Changelog FIFO Window & Release Version Synchronization
- **Date / Linked Action**: `2026-11-22` (`ACT-132` / Issue `#462`)
- **Observed Symptom**: Prepending the `2.6.2` block to the 598-line `Changelog` would exceed the 600-line FIFO limit mandated by `05_memory_protocol.md`.
- **Root Cause Analysis**: Adding cumulative entries since `1.0.8` brought `Changelog` to 598 lines.
- **Applied Change / Fix**: Bumped `VERSION`, `cmd/mdb/main.go`, and `cmd/mdb/main_test.go` to `2.6.2`, prepended the prioritized `2.6.2 2026-11-22` block, and trimmed `1.0.8`-`1.0.14` tail entries cleanly so `Changelog` remains `<= 600` lines.
- **Result & Non-Regression Test**: Verified `python3 scripts/release_notes.py --tag v2.6.2 --check`, `go test -count=1 ./...`, Windows + WSL `-W error::ResourceWarning` `unittest`, and `tests/test_config.sh`.

### RCA-115 -- Duplicate Root Governance Rule Files (`03_execution_rules.md`, `04_best_practices.md`)
- **Date / Linked Action**: `2026-11-22` (`ACT-133` / Issue `#464`)
- **Observed Symptom**: Root `03_execution_rules.md` and `04_best_practices.md` existed as exact duplicates of `.agent/rules/03_execution_rules.md` and `.agent/rules/04_best_practices.md`, while `tests/test_project_governance_rules.py` asserted the root paths.
- **Root Cause Analysis**: Early governance templates were placed at repository root alongside `.agent/rules/`, causing dual maintenance risk; remaining `.agent/` link and rule-drift fixes split to a follow-up atomic PR (`< 14,800` B limit).
- **Applied Change / Fix**: Removed root `03_execution_rules.md` and `04_best_practices.md`, updated `tests/test_project_governance_rules.py` to point to `.agent/rules/`, and removed dead root hyperlinks in `ACT-001`.
- **Result & Non-Regression Test**: Verified Windows + WSL `-W error::ResourceWarning` `unittest`, `go test -count=1 ./...`, `tests/test_config.sh`, and `./mdb lint`.

### RCA-116 -- Broken `file://` Local Workflow Links, Nonexistent Targets/Scripts, and EOL/CLI Drift
- **Date / Linked Action**: `2026-11-22` (`ACT-134` / Issue `#466`)
- **Observed Symptom**: `.agent/workflows/doc-sync.md` used 15 local `file://` workstation paths plus nonexistent filenames (`README.fr.md`, `architecture_fr.md`, `galera_bootstrap_fr.md`, `scripts_fr.md`), while `.agent/` workflows/rules and `AGENTS.md` cited `make clean`, `make check-env`, `scripts/test_runner.sh`, `scripts/verify_data.sh`, MariaDB-11.8-only stack, `Makefile`-exclusive orchestration, and EOL DBMS versions (`MySQL 8.0/9.6`, `MariaDB 10.6`).
- **Root Cause Analysis**: Legacy `.agent/` specs predated `./mdb` CLI unification (`v2.5.0`) and EOL decommissioning (`PR #278`).
- **Applied Change / Fix**: Converted `doc-sync.md` links to relative `../../` paths matching live EN/FR docs and aligned `.agent/` rules, workflows, and `AGENTS.md` with `./mdb`, `make clean-reports`, `./mdb doctor`, existing scripts, and active DBMS versions.
- **Result & Non-Regression Test**: Verified zero `file://` links, resolved `doc-sync.md` targets, Windows + WSL `unittest`, `go test -count=1 ./...`, `tests/test_config.sh`, and `./mdb lint`.

### RCA-117 -- Stale Audit/Plan Files, Dead `tests/README.md` Link, and Directory-Only `ACT-001` Link
- **Date / Linked Action**: `2026-11-22` (`ACT-135` / Issue `#468`)
- **Observed Symptom**: Obsolete `audit_report.md` and `INTEGRAL_TEST_PLAN.md` remained tracked with MariaDB-11.8/EOL tables; `tests/README.md` linked nonexistent `./test_perf_threads.sh`; `ACT-001` linked directory `../.agents/rules/` instead of `.agents/AGENTS.md`.
- **Root Cause Analysis**: Early audit/plan artifacts were superseded by `tests.md` and `docs/RCA_REGISTER.md` without cleanup; 9 GFM `#anchor` fixes split to follow-up PR (`< 14,800` B cap).
- **Applied Change / Fix**: Removed obsolete files, updated `tests/README.md` to active multi-DB suites, and pointed `ACT-001` to `../.agents/AGENTS.md`.
- **Result & Non-Regression Test**: Verified 0 broken paths in edited files, Windows + WSL `unittest`, `go test -count=1 ./...`, `tests/test_config.sh`, and `./mdb lint`.

### RCA-118 -- 9 Broken GitHub GFM Heading Anchors (`<img>` in H2, `U+FE0F`, Emoji Slug Prefix)
- **Date / Linked Action**: `2026-11-22` (`ACT-136` / Issue `#470`)
- **Observed Symptom**: Nine `#anchor` links (`README*.md`, `architecture.md`, `makefile*.md`, `INDEX*.md`) did not resolve on GitHub because `tests*.md` embedded raw `<img>` tags inside H2 headings, `INDEX.md` retained `U+FE0F` selectors in anchors, and EOL section links omitted the leading `-` produced after the stop emoji.
- **Root Cause Analysis**: GFM strips emojis/variation selectors while converting adjacent spaces to `-`, and raw HTML tags in headings distort slug generation.
- **Applied Change / Fix**: Moved H2 icons below headings in `tests.md`/`tests_fr.md`, removed `U+FE0F` and `sourcery_ai_audit.md` row in `INDEX.md`, and aligned all 9 anchors with exact GFM slugs.
- **Result & Non-Regression Test**: Verified 0 broken paths/anchors across tracked `.md` files, Windows + WSL `unittest`, `go test -count=1 ./...`, `tests/test_config.sh`, and `./mdb lint`.

### RCA-119 -- `README.md` Procedural STE Errors and Version Drift (`v2.5.0`/`v2.6.1`)
- **Date / Linked Action**: `2026-11-22` (`ACT-138` / Issue `#474`)
- **Observed Symptom**: `README.md` failed `ste_check.py --mode procedural` (9 errors: 60-word HTML logo block, >20-word sentences, semicolons, `may`/`ensure`/`via`) with stale `v2.5.0`/`v2.6.1` tags.
- **Root Cause Analysis**: Prose additions predated STE checks and `v2.6.2`; `README_fr.md` and `ROADMAP.md` split to next PRs (`< 14,800` B cap).
- **Applied Change / Fix**: Moved logos into table, shortened sentences (`<= 20` words), removed semicolons and non-STE terms, and synced `v2.6.2`.
- **Result & Non-Regression Test**: Verified 0 STE errors, Windows + WSL `unittest`, `go test`, `test_config.sh`, and `./mdb lint`.

### RCA-120 -- Missing ASD-STE100 `CAUTION` Block in `makefile.md` and Remaining `v2.5.0`/`v2.6.0` Tags
- **Date / Linked Action**: `2026-11-22` (`ACT-139` / Issue `#476`)
- **Observed Symptom**: `documentation/makefile.md` used `**DANGER**` on `make clean-data` without Rule 7.1-7.3 `CAUTION:` phrasing and failed STE (`par4` 21 words, `via`/`ensures`/`Perform`/`using`); `ROADMAP.md` and `README.md:215` referenced `v2.6.0`/`v2.5.0`.
- **Root Cause Analysis**: Cleanup target warnings predated ASD-STE100 safety block adoption (`README_fr.md` full STE and `makefile_fr.md` 13-section parity follow in next atomic PRs).
- **Applied Change / Fix**: Replaced `**DANGER**` with `CAUTION:` block covering `clean-data`/`clean-galera`/`clean-repli`, fixed STE wording (`0 errors, 0 warnings`), synced `v2.6.2` tags, and removed `via` at `README_fr.md:148,183,197`.
- **Result & Non-Regression Test**: Verified 0 STE errors/forbidden words on `makefile.md`/`ROADMAP.md`/`README.md`, Windows + WSL `unittest`, `go test`, `test_config.sh`, and `./mdb lint`.

### RCA-121 -- `README_fr.md` Procedural STE Errors and Version Drift (`v2.5.0`/`v2.6.1`)
- **Date / Linked Action**: `2026-11-22` (`ACT-140` / Issue `#478`)
- **Observed Symptom**: `README_fr.md` failed `ste_check.py --mode procedural --lang fr` (9 errors: HTML `<p>` logo/badge blocks, >20-word sentences, semicolons, `via`) with stale `v2.5.0`/`v2.6.1` labels.
- **Root Cause Analysis**: French README layout predated STE checks and `v2.6.2`.
- **Applied Change / Fix**: Replaced HTML `<p>` logo/badge blocks with Markdown table/badges, split >20-word sentences, removed semicolons and `via`, and synced `v2.6.2`.
- **Result & Non-Regression Test**: Verified 0 STE errors/warnings (`ste_check.py`), Windows + WSL `unittest`, `go test`, `test_config.sh`, and `./mdb lint`.

### RCA-122 -- Incomplete `documentation/makefile_fr.md` Sections and Missing `ATTENTION` Safety Block
- **Date / Linked Action**: `2026-11-22` (`ACT-141` / Issue `#480`)
- **Observed Symptom**: `documentation/makefile_fr.md` documented only 6 of 13 sections from `documentation/makefile.md` (missing Data Injection, Troubleshooting, Patroni, PgPool-II, InnoDB, MongoDB, MySQLTuner) and lacked an ASD-STE100 `ATTENTION :` data-loss block for `clean-data`/`clean-galera`/`clean-repli`.
- **Root Cause Analysis**: French Makefile reference trailed multi-engine HA expansions in `makefile.md`.
- **Applied Change / Fix**: Expanded `documentation/makefile_fr.md` to all 13 sections, added Rule 7.1-7.3 `ATTENTION :` block, and kept sentences `<= 20` words without `via` or French weak modals.
- **Result & Non-Regression Test**: Verified 0 STE errors/warnings (`ste_check.py`), valid `Makefile` target names, Windows + WSL `unittest`, `go test`, `test_config.sh`, and `./mdb lint`.

### RCA-123 -- Patroni, PgPool-II, and Galera Runbooks Containing STE Violations and Non-STE Terms
- **Date / Linked Action**: `2026-11-22` (`ACT-142` / Issue `#482`)
- **Observed Symptom**: Three HA cluster guides (`patroni_cluster.md`, `pgpool_cluster.md`, `galera_bootstrap.md`) contained sentences exceeding 20 words, a semicolon, passive voice (`are required`), and non-STE words (`via`, `ensure`, `perform`).
- **Root Cause Analysis**: Cluster topology runbooks predated automated STE procedural checks (`replication_setup.md`, `replication_ssl.md`, and `tls_setup.md` split to the next atomic PR to keep diff `< 14,800` B).
- **Applied Change / Fix**: Rewrote flagged sentences to active imperative STE phrasing (`<= 20` words), removed semicolons and passive constructions, eliminated `via`/`ensure`/`perform`, and cross-linked shared topology design to `architecture.md`.
- **Result & Non-Regression Test**: Verified 0 STE errors across all 3 guides (`ste_check.py --mode procedural --lang en --no-vocab`), 0 forbidden words, Windows + WSL `unittest`, `go test`, `test_config.sh`, and `./mdb lint`.

### RCA-124 -- Replication and TLS Guides Containing STE Passive Voice and Forbidden Modals
- **Date / Linked Action**: `2026-11-22` (`ACT-143` / Issue `#484`)
- **Observed Symptom**: Three operational guides (`replication_setup.md`, `replication_ssl.md`, `tls_setup.md`) failed `ste_check.py --mode procedural` (4 errors: >20-word sentence, `can be encrypted/enabled`, `are performed`, `is encrypted by`) and contained `via`, `ensure`, and `e.g.`.
- **Root Cause Analysis**: MariaDB replication and TLS guides evolved without automated procedural STE checks (`scripts.md` split to the next atomic PR to keep diff `< 14,800` B).
- **Applied Change / Fix**: Rewrote passive sentences and `> 20`-word text into short active imperatives, replaced `via`/`ensure`/`e.g.`, and added cross-links to `architecture.md` and `tls_setup.md`.
- **Result & Non-Regression Test**: Verified 0 STE errors across all 3 guides (`ste_check.py --mode procedural --lang en --no-vocab`), 0 forbidden words, Windows + WSL `unittest`, `go test`, `test_config.sh`, and `./mdb lint`.

### RCA-125 -- `scripts.md` and `architecture.md` STE Word-Count, Semicolon, and Passive Violations
- **Date / Linked Action**: `2026-11-22` (`ACT-144` / Issue `#486`)
- **Observed Symptom**: `documentation/scripts.md` (procedural) and `documentation/architecture.md` (mixed) reported 3 STE errors each (>20/25-word sentences, semicolons, `are automatically used by`, `have been`) plus `via`, `Performs`, and `e.g.`.
- **Root Cause Analysis**: Script reference bullets and standalone routing paragraphs accumulated long parentheticals before STE linting and Diataxis hub linking.
- **Applied Change / Fix**: Split oversized items into active short sentences, removed semicolons/`via`/`Performs`/`e.g.`, updated `restore_physical.sh` caution phrasing, and added Section 6 cross-links in `architecture.md`.
- **Result & Non-Regression Test**: Verified `ste_check.py` (0 errors on both files), 0 forbidden words, Windows + WSL `unittest`, `go test`, `test_config.sh`, and `./mdb lint`.

### RCA-126 -- `tests.md` STE Violations and Missing Test Reports / Architecture Sections in `tests_fr.md`
- **Date / Linked Action**: `2026-11-22` (`ACT-145` / Issue `#488`)
- **Observed Symptom**: `documentation/tests.md` contained passive voice (`is correctly signed by`), `via`/`Ensure/Ensures`/`e.g.`, and contractions/possessives, while `documentation/tests_fr.md` omitted the `Rapports de Tests` and `Informations d'Architecture` sections and used `via` and `etc.`.
- **Root Cause Analysis**: Test documentation predated automated bilingual parity and STE structural enforcement.
- **Applied Change / Fix**: Rewrote flagged bullets to active STE style in `tests.md`, added both missing top sections in `tests_fr.md` matching `tests.md`, and eliminated `via` and `etc.` while keeping existing `#00-*` anchors unchanged.
- **Result & Non-Regression Test**: Verified 0 STE errors across both EN and FR files (`ste_check.py --mode procedural --no-vocab`), Windows + WSL `unittest`, `go test`, `test_config.sh`, and `./mdb lint`.

### RCA-127 -- `supported_products.md` Semicolon and Word-Count STE Violations
- **Date / Linked Action**: `2026-11-22` (`ACT-146` / Issue `#490`)
- **Observed Symptom**: `documentation/supported_products.md` failed `ste_check.py --mode procedural` (4 errors: semicolons inside PostgreSQL bullets and `> 20`-word EOL decommissioning sentences) and used `via` in 12 places.
- **Root Cause Analysis**: Expanded `yt-cluster` license/Jepsen citations and EOL banners grew inline beyond 20 words and retained pre-STE `via` tags (`supported_products_fr.md` split to next atomic PR to keep diff `< 14,800` B).
- **Applied Change / Fix**: Split multi-clause bullets cleanly without semicolons, shortened EOL prose (`have reached` removed), replaced `via`, and preserved existing EOL H2 anchor.
- **Result & Non-Regression Test**: Verified 0 STE errors (`ste_check.py --mode procedural --lang en --no-vocab`), 0 `via`/forbidden words, Windows + WSL `unittest`, `go test`, `test_config.sh`, and `./mdb lint`.

### RCA-128 -- `supported_products_fr.md` Semicolon and Word-Count STE Violations
- **Date / Linked Action**: `2026-11-22` (`ACT-147` / Issue `#492`)
- **Observed Symptom**: `documentation/supported_products_fr.md` failed `ste_check.py --mode procedural --lang fr` (4 errors: semicolons inside PostgreSQL bullets and `> 20`-word EOL decommissioning sentences) and used `via` in 12 places.
- **Root Cause Analysis**: French supported product matrix mirrored the pre-STE multi-clause `yt-cluster` list item and `via` table tags.
- **Applied Change / Fix**: Split PostgreSQL multi-master bullets cleanly without semicolons, rewrote EOL prose to `<= 20`-word sentences, replaced `via`, and preserved the existing French EOL H2 anchor.
- **Result & Non-Regression Test**: Verified 0 STE errors/warnings (`ste_check.py --mode procedural --lang fr --no-vocab`), 0 `via`/forbidden words, Windows + WSL `unittest`, `go test`, `test_config.sh`, and `./mdb lint`.

### RCA-129 -- `INDEX.md` and `INDEX_fr.md` 60-Word HTML Logo Block STE Failure
- **Date / Linked Action**: `2026-11-22` (`ACT-148` / Issue `#494`)
- **Observed Symptom**: Both `documentation/INDEX.md` and `documentation/INDEX_fr.md` failed `ste_check.py --mode mixed` on a 60-word HTML `<p>` logo block, `INDEX.md` emitted `-ing` warnings (`Testing`, `splitting`), and `INDEX_fr.md` lacked a top note for English-only deep guides.
- **Root Cause Analysis**: Raw `<p align="center">` icon strips predate Markdown pipe-table badges; combining full Diataxis quadrant reordering across both index files in one PR exceeded 26 KB (`> 15,000` B cap), so table conversion runs first followed by per-language Diataxis grouping PRs.
- **Applied Change / Fix**: Converted logo blocks to Markdown pipe tables in both index pages, fixed `INDEX.md` `-ing` lines/anchors, and added a concise language note in `INDEX_fr.md`.
- **Result & Non-Regression Test**: Verified 0 STE errors/warnings (`ste_check.py --mode mixed --no-vocab`), all TOC anchors and relative paths resolving, Windows + WSL `unittest`, `go test`, `test_config.sh`, and `./mdb lint`.

### RCA-130 -- `documentation/INDEX.md` Thematic Sections Replaced with Diataxis Quadrants
- **Date / Linked Action**: `2026-11-22` (`ACT-149` / Issue `#496`)
- **Observed Symptom**: `documentation/INDEX.md` mixed tutorials, runbooks, references, and explanations across thematic H2s (`Management`, `Replication`, `Testing`), hiding learning vs operational vs lookup paths.
- **Root Cause Analysis**: Index evolved incrementally per engine stack without Diataxis four-quadrant separation (`INDEX_fr.md` follows in the next atomic PR).
- **Applied Change / Fix**: Grouped all documents under `Tutorials & Quickstart`, `How-To Guides`, `Reference`, and `Explanation` with `U+FE0F`-free GFM TOC anchors.
- **Result & Non-Regression Test**: Verified 0 STE errors/warnings, 0 broken links/anchors, Windows + WSL `unittest`, `go test`, `test_config.sh`, and `./mdb lint`.

### RCA-131 -- `documentation/INDEX_fr.md` Diataxis Quadrant Grouping and English-Only Guide Markers
- **Date / Linked Action**: `2026-11-22` (`ACT-150` / Issue `#498`)
- **Observed Symptom**: `documentation/INDEX_fr.md` mixed documentation genres by component section and lacked explicit `[en anglais]` indicators on English-only operational/governance entries.
- **Root Cause Analysis**: French index predated Diataxis four-quadrant navigation and explicit per-link language tagging (`INDEX.md` completed in `#496`).
- **Applied Change / Fix**: Organized all French and English entries under the 4 Diataxis headings (`U+FE0F`-free) with synced GFM TOC anchors and `[en anglais]` tags on English-only deep guides.
- **Result & Non-Regression Test**: Verified 0 STE errors/warnings (`ste_check.py --mode mixed --lang fr --no-vocab`), 0 broken links/anchors, Windows + WSL `unittest`, `go test`, `test_config.sh`, and `./mdb lint`.

### RCA-132 -- `documentation/pg_multimaster.md` Part 1 (Overview & Empirical Limits) STE Violations
- **Date / Linked Action**: `2026-11-22` (`ACT-151` / Issue `#500`)
- **Observed Symptom**: `documentation/pg_multimaster.md` overview, V1 takeaways, and Empirical SQLSTATE Limits contained 10+ STE errors (37-word intro, semicolons, `> 20`-word bullets, `'s`, `v2.5.0` stale version).
- **Root Cause Analysis**: Dense empirical findings used semicolon-chained clauses; refactoring the entire 21 KB file in one PR exceeds 15,000 B, requiring atomic section PRs (`Overview/Limits`, `V2/PG18`, `YT/v2.6.0`).
- **Applied Change / Fix**: Broke L3, L52, takeaways, and empirical SQLSTATE bullets into short sub-bullets `<= 20` words without semicolons or possessives while preserving every SQLSTATE, port, and TPS metric verbatim.
- **Result & Non-Regression Test**: Verified 0 STE errors across the edited sections, Windows + WSL `unittest`, `go test`, `test_config.sh`, and `./mdb lint`.

### RCA-133 -- `documentation/pg_multimaster.md` Part 2 (V2 Matrix and PG 18.6) Semicolon & Passive Violations
- **Date / Linked Action**: `2026-11-23` (`ACT-152` / Issue `#502`)
- **Observed Symptom**: V2 `T11`-`T18`, `bench-pg-v2`, and PG 18.6 bullets in `documentation/pg_multimaster.md` contained 10+ STE errors (semicolons, `> 20`-word clauses, passive voice).
- **Root Cause Analysis**: Test matrix summaries chained per-engine behavior inside single bullets (`YT Cluster` and `v2.6.0` sections remain isolated for Part 3 to keep each PR `< 14,800` B).
- **Applied Change / Fix**: Split V2 and PG 18.6 clauses into active short sub-bullets `<= 20` words without semicolons while keeping every metric and SQLSTATE exact.
- **Result & Non-Regression Test**: Verified 0 STE errors up to `## YT Cluster`, Windows + WSL `unittest`, `go test`, `test_config.sh`, and `./mdb lint`.

### RCA-134 -- `documentation/pg_multimaster.md` Part 3 (YT Cluster and `v2.6.0`) Completing Full-File STE Cleanliness
- **Date / Linked Action**: `2026-11-23` (`ACT-153` / Issue `#504`)
- **Observed Symptom**: `YT Cluster 1.21.3` and `v2.6.0` optimization sections held the remaining 11 STE errors (semicolons, `> 20`-word paragraphs/bullets, `root`'s possessive) in `documentation/pg_multimaster.md`.
- **Root Cause Analysis**: Dense benchmark and memory-cap clauses grew inline; finishing Part 3 completes the 3-PR split keeping every PR `< 14,800` B.
- **Applied Change / Fix**: Broke YT Cluster sync/async/limits and `bench_pg_optimized` items into `<= 20`-word sub-bullets without semicolons or possessives while keeping all metrics and SQLSTATEs verbatim.
- **Result & Non-Regression Test**: Verified full-file `0 errors` under `ste_check.py --mode procedural --lang en --no-vocab`, Windows + WSL `unittest`, `go test`, `test_config.sh`, and `./mdb lint`.

### RCA-135 -- `documentation/pg_multimaster_fr.md` Part 1 (Overview & Empirical Limits) STE Violations
- **Date / Linked Action**: `2026-11-23` (`ACT-154` / Issue `#506`)
- **Observed Symptom**: `documentation/pg_multimaster_fr.md` overview (L3/L30 `v2.5.0`), V1 takeaways, and Empirical Limits contained 10+ French STE errors (semicolons and `> 20`-word sentences).
- **Root Cause Analysis**: French mirror retained semicolon-chained empirical lists; splitting into Part 1 (`Overview/Limits`), Part 2 (`V2/PG18`), and Part 3 (`YT/v2.6.0`) keeps every PR `< 14,800` B.
- **Applied Change / Fix**: Rewrote L3, L30, L52, takeaways, and empirical SQLSTATE bullets into active `<= 20`-word French sentences without semicolons while keeping every metric and SQLSTATE verbatim.
- **Result & Non-Regression Test**: Verified 0 STE errors up to V2 Matrix (`ste_check.py --mode procedural --lang fr --no-vocab`), Windows + WSL `unittest`, `go test`, `test_config.sh`, and `./mdb lint`.

### RCA-136 -- `documentation/pg_multimaster_fr.md` Part 2 (V2 Matrix and PG 18.6) French STE Violations
- **Date / Linked Action**: `2026-11-23` (`ACT-155` / Issue `#508`)
- **Observed Symptom**: French `Matrice etendue V2 (T11-T18)`, `bench-pg-v2`, and PG 18.6 bullets in `documentation/pg_multimaster_fr.md` contained 10+ STE errors (semicolons and `> 20`-word sentences).
- **Root Cause Analysis**: Mirror sections chained clauses with semicolons (`YT Cluster` and `v2.6.0` follow in Part 3 to keep diff `< 14,800` B).
- **Applied Change / Fix**: Split V2 and PG 18.6 bullets into short active French sub-bullets `<= 20` words without semicolons while keeping all metrics and SQLSTATEs intact.
- **Result & Non-Regression Test**: Verified 0 STE errors up to `## Pile actif-actif YT Cluster`, Windows + WSL `unittest`, `go test`, `test_config.sh`, and `./mdb lint`.

### RCA-137 -- `documentation/pg_multimaster_fr.md` Part 3 (YT Cluster and `v2.6.0`) Full-File STE Cleanliness
- **Date / Linked Action**: `2026-11-23` (`ACT-156` / Issue `#510`)
- **Observed Symptom**: French `YT Cluster` and `v2.6.0` sections held the remaining 13 STE errors (semicolons, `> 20` words, `via` on L141).
- **Root Cause Analysis**: Remaining French benchmark/tuning lists predated STE splits and retained `via`.
- **Applied Change / Fix**: Split into `<= 20`-word French sentences without semicolons, replaced `via` (`avec`), and kept all metrics verbatim.
- **Result & Non-Regression Test**: Verified full-file `0 errors, 0 warnings`, Windows + WSL `unittest`, `go test`, `test_config.sh`, and `./mdb lint`.

### RCA-138 -- Missing Automated Documentation Hygiene Gate in Unit Suite and GitHub CI
- **Date / Linked Action**: `2026-11-23` (`ACT-157` / Issue `#512`)
- **Observed Symptom**: Neither `tests/` nor `.github/workflows/ci.yml` validated Markdown links, GFM anchors, `Makefile` targets, `CAUTION`/`ATTENTION` warnings, or STE rules automatically on PRs.
- **Root Cause Analysis**: Documentation checks relied solely on manual inspection and `test_project_governance_rules.py` rule presence assertions.
- **Applied Change / Fix**: Added stdlib `tests/test_docs_hygiene.py` and integrated `python3 -W error::ResourceWarning -m unittest discover -s tests -v` in `.github/workflows/ci.yml`.
- **Result & Non-Regression Test**: Verified all `TestDocsHygiene` tests passing non-skipped on Windows and WSL alongside `go test`, `test_config.sh`, and `./mdb lint`.

### RCA-139 -- `v2.6.3` Release Synchronization Following Complete Documentation Audit Remediation
- **Date / Linked Action**: `2026-11-23` (`ACT-158` / Issue `#514`)
- **Observed Symptom**: Repository metadata (`VERSION`, `cmd/mdb/main.go`, `cmd/mdb/main_test.go`, `README*.md`, `ROADMAP.md`, `Changelog`) remained at `v2.6.2` after completing all documentation audit fixes (#464-#513).
- **Root Cause Analysis**: Release bump and Changelog FIFO update run atomically as the concluding release PR once all audit remediation PRs land on `main`.
- **Applied Change / Fix**: Bumped version references to `2.6.3`, added priority-ordered `2.6.3 2026-11-22` notes to `Changelog` (`<= 600` lines), and added Phase 17 summary to `docs/ACTION_LOGBOOK.md`.
- **Result & Non-Regression Test**: Verified `release_notes.py --tag v2.6.3 --check`, `go run ./cmd/mdb --version`, Windows + WSL `unittest`, `go test`, `test_config.sh`, and `./mdb lint`.

### RCA-140 -- PR 4a Runbook CLI Scope Fixes and Diff-Cap Split (`#525`)
- **Date / Linked Action**: `2026-11-23` (`ACT-163` / Issue `#525`)
- **Observed Symptom**: Initial PR 4 (`21,828` chars) exceeded 15K; draft guides routed standalone engines to `--suite` and Raft/Mongo8 to `test_failover.sh`.
- **Root Cause Analysis**: `--suite` requires `tests/test_<env>.sh`; `test_failover.sh` only handles `galera|patroni|mongo|all`; `repli` uses `renew-ssl-repli`.
- **Applied Change / Fix**: Split `03-reference/*` to PR 4b, routed standalone/Raft/Mongo8 to `./mdb test`, added `renew-ssl-repli` + `certs_patroni/` rollback.
- **Result & Non-Regression Test**: 0 STE errors, `unittest` 79 OK (6 skipped), `/ponytail-review` `APPROVE`, diff `< 14,500` B.

### RCA-141 -- KaTeX Auto-Render Undefined on Initial Load in PR 1 (`#524`)
- **Date / Linked Action**: `2026-11-23` (`ACT-164` / Issue `#524`)
- **Observed Symptom**: Initial `docs/javascripts/katex.js` bound `DOMContentLoaded` directly to `renderMathInElement` before `auto-render.min.js` loaded.
- **Root Cause Analysis**: `mkdocs.yml` listed `katex.js` first in `extra_javascript` and passed `renderMathInElement` directly (receiving `Event` instead of `document.body`).
- **Applied Change / Fix**: Reordered `extra_javascript` after `auto-render.min.js`, bound `renderMdbMath`, and added `readyState` fallback.
- **Result & Non-Regression Test**: Valid YAML/JSON/SVG XML, `unittest` 79 OK (6 skipped), `/ponytail-review` `APPROVE`, diff `< 14,500` B.

### RCA-142 -- Python 3.12+ PEP 701 F-String Backslash Failure on Python 3.11 CI (`#545`)
- **Date / Linked Action**: `2026-11-23` (`ACT-173` / Issue `#545`)
- **Observed Symptom**: `CI/CD Pipeline` (`python3` 3.11.18) failed on PR `#544` (`SyntaxError: f-string expression part cannot include a backslash` at `scripts/mkdocs_hooks.py:57`), while local Python 3.14 passed.
- **Root Cause Analysis**: `convert_github_alerts()` placed `re.sub(r'^[ \t]*>[ \t]?', '', l)` inside an f-string expression (PEP 701 requires Python >= 3.12).
- **Applied Change / Fix**: Extracted `_QUOTE_PFX_RE` outside f-string formatting and unnested f-string interpolation in `_rw()`.
- **Result & Non-Regression Test**: `test_mkdocs_publishing.py` passes locally (`94` OK / venv `7/7` OK) with zero PEP 701 f-string backslashes or nested f-strings.

### RCA-143 -- IONOS `multi-db-docker-env.lightpath.fr` Parking Page on Smoke Check (`#548`)
- **Date / Linked Action**: `2026-11-23` (`ACT-175` / Issue `#548`)
- **Observed Symptom**: `Publish Documentation` (`45268191290`) SFTP upload succeeded, then `Live smoke checks` failed (`versions.json` returned `605,912`-B IONOS parking HTML; `:443` raised `TLSV1_ALERT_INTERNAL_ERROR`).
- **Root Cause Analysis**: DNS resolves to IONOS parking (`217.160.0.89`), and `217.160.0.252` lacks subdomain vhost/SSL binding to SFTP folder `multi-db-docker-env.ligthpath.fr`.
- **Applied Change / Fix**: Verified all 9 versions, `versions.json`, and `.htaccess` (`26` lines) via SFTP; kept strict smoke checks and escalated IONOS panel binding to operator.
- **Result & Non-Regression Test**: `Documentation CI` (`45268197240`) and `CI/CD Pipeline` (`45268191298`) passed; re-running `docs-publish.yml` after IONOS binding validates live HTTP/HTTPS.

### RCA-144 -- Unquoted Patroni Mermaid Labels, PostgreSQL Box Diagrams & Stale InnoDB/PgPool Versions (`#550`)
- **Date / Linked Action**: `2026-11-24` (`ACT-176` / Issue `#550`)
- **Observed Symptom**: `documentation/patroni_cluster.md` failed `mmdc` compilation (`Parse error` on unquoted `|Writes (Leader)|` parentheses); `documentation/postgresql_support*.md` used fixed-width Unicode box diagrams; `documentation/innodb_cluster*.md` still listed EOL `mysql:8.0` instead of `mysql:8.4`; `documentation/pgpool_cluster.md` mixed `4.6` vs `4.4.3`; `README*.md` had Markdown link syntax inside the tree code block.
- **Root Cause Analysis**: Mermaid labels with parentheses require quotes, and cluster documentation lagged behind `docker-compose-innodb-cluster.yml` (`mysql:8.4`) and `docker-compose-pgpool.yml` (`4.4.3`).
- **Applied Change / Fix**: Quoted edge labels in `patroni_cluster.md`, converted `postgresql_support*.md` boxes to Mermaid, aligned `innodb_cluster*.md` (`mysql:8.4`) and `pgpool_cluster.md` (`4.4.3`), and cleaned `README*.md` tree paths.
- **Result & Non-Regression Test**: `audit_helpers.py` passed (`18` Mermaid blocks, `0` ASCII box diagrams, `0` `mmdc` failures); `unittest`, `go test`, and `mkdocs build --strict` pass.

### RCA-145 -- Mixed FR/EN Navigation and Unfiltered `on_files` Injection (`#552`)
- **Date / Linked Action**: `2026-11-24` (`ACT-177` / Issue `#552`)
- **Observed Symptom**: `mkdocs.yml` mixed 10 FR pages (`language_mix=10`), and `mkdocs_hooks.py` failed FR detection (`Theme` requires mapping `.get`).
- **Root Cause Analysis**: `on_files()` injected all languages unconditionally, and `Theme.language` attribute lookup returned `None`.
- **Applied Change / Fix**: Excluded FR pages and added `extra.alternate` in `mkdocs.yml`; made `scripts/mkdocs_hooks.py` language-aware (`_lang`, `on_config`, `on_files`, `_resolve`).
- **Result & Non-Regression Test**: `audit_helpers.py` `language_mix=0`, `unittest` `95 OK`, `mkdocs build --strict` exit `0`.

### RCA-146 -- Windows `127.0.0.1:8407` Timeout Under WSL2 Mirrored Networking + Docker Bridge DNAT (`#562`)
- **Date / Linked Action**: `2026-12-01` (`ACT-182` / Issue `#562`)
- **Observed Symptom**: `curl.exe http://127.0.0.1:8407/` (and Windows TCP to bridge-published ports `6446`, `6447`, `4411-4413`) times out (`curl: (28)`), while `curl http://127.0.0.1:8407/;csv` inside WSL2 returns `HTTP 200` (`1ms`). Windows excluded port range is only `50000-50059`.
- **Root Cause Analysis (5 Whys)**:
  1. *Why does Windows time out while WSL2 succeeds?* Windows delegates `docker` via `docker.cmd` to snap Docker `29.10.0` inside WSL2 (`Ubuntu-24.04`) with `%USERPROFILE%\.wslconfig` set to `networkingMode=mirrored`.
  2. *Why does mirrored localhost differ from WSL2-local traffic?* Windows `127.0.0.1` packets enter WSL2 on virtual NIC `loopback0` (`route_localnet=1`) and hit `nat/PREROUTING`, whereas WSL2-local traffic hits `nat/OUTPUT`.
  3. *Why does Docker intercept `loopback0` traffic?* Unlike `nat/OUTPUT` (`ip daddr != 127.0.0.0/8`), Docker's `nat/PREROUTING` unconditionally jumps `fib daddr type local -> DOCKER`, DNATing `(src=127.0.0.1, dst=127.0.0.1:8407)` to `10.9.0.20:8407` and bypassing `docker-proxy` (even for `-p 127.0.0.1:...`).
  4. *Why is the source address not translated?* `nat/POSTROUTING` only masquerades container subnets (`10.9.0.0/24`), leaving `src=127.0.0.1` intact onto `br-10edd6c93b10`.
  5. *Why is there no SYN-ACK?* Inside `haproxy_innodb`, `eth0` (`route_localnet=0`) silently drops `src=127.0.0.1` as a martian packet (`/proc/net/nf_conntrack`: `SYN_SENT src=127.0.0.1 dst=127.0.0.1 sport=61827 dport=8407 [UNREPLIED] src=10.9.0.20 dst=127.0.0.1 sport=8407 dport=61827`).
- **Applied Change / Fix**: Hardened `conf/haproxy-innodb.cfg` with `stats socket /tmp/haproxy.sock mode 660 level user` and explicit HTTP timeouts (`10s`), and added a `socat` CSV stats `healthcheck` in `docker-compose-innodb-cluster.yml` so callers can also read HAProxy HTML/CSV via stdin `docker exec -i haproxy_innodb socat - TCP:127.0.0.1:8407` (avoiding `docker.cmd` `;` splitting). Documented host remediation for WSL2 mirrored mode (`sudo iptables -t nat -I PREROUTING 1 -i loopback0 -d 127.0.0.0/8 -j RETURN` to route mirrored Windows loopback to `docker-proxy`, or switch `.wslconfig` to NAT mode).
- **Result & Non-Regression Test**: `haproxy -c -f` exit `0`, `docker compose config -q` exit `0`, live `socat` HTML/CSV `200 OK` via `docker.cmd`, `go test ./...` `11/11 OK`, `python -m unittest discover -s tests -v` `98 OK` (`6` skipped).

### RCA-147 -- HAProxy L4 TCP Healthchecks Routing Traffic to Group Replication `OFFLINE`/`super_read_only` Nodes (`#666`-`#674`)
- **Date / Linked Action**: `2026-12-01` (`ACT-190` / Issues `#666`-`#674`)
- **Observed Symptom**: When `mysql_node1` left Group Replication (`MEMBER_STATE=OFFLINE`, `super_read_only=ON`) while `mysqld` kept listening on TCP `:3306`, HAProxy `mysql_primary` (`:6446`) kept reporting `UP (L4OK)` and routing writes to the read-only offline node, and `GET /api/admin/gr/details` relied on a static `Nodes[0]` check.
- **Root Cause Analysis (5 Whys)**:
  1. *Why did HAProxy keep the offline node `UP`?* `conf/haproxy-innodb.cfg` and `conf/haproxy-innodb97.cfg` used bare L4 TCP `check` probes against `:3306`, which succeed whenever `mysqld` accepts TCP sockets.
  2. *Why could `mysql_primary` not fail over to `node2`/`node3`?* `mysql_primary` only listed `node1` statically instead of probing all 3 GR members for writable `ONLINE` `PRIMARY` role.
  3. *Why did `GET /api/admin/gr/details` miss the drift?* `haproxy_primary_match` checked a static `Nodes[0]` heuristic rather than live HAProxy `mysql_primary` `UP` servers.
- **Applied Change / Fix**: Added a non-root Python 3 stdlib L7 HTTP healthcheck sidecar (`scripts/innodb/gr_healthcheck.py` on bridge-internal `:9200` using existing `mysql:8.4`/`9.7` images) returning `HTTP 200` (`L7OK`) only for `ONLINE` eligible `/rw/<node>` or `/ro/<node>` members and `HTTP 503` (`L7STS`) for `OFFLINE`/`RECOVERING`/`ERROR`/`SRO` nodes; listed all 3 nodes in both HAProxy backends with `on-marked-down shutdown-sessions`; exposed `proxy_rw_status`/`proxy_ro_status`/`proxy_routable` in `GET /api/status` and live HAProxy matching in `GET /api/admin/gr/details`.
- **Result & Non-Regression Test**: `tests/test_gr_healthcheck.py`, `tests/test_repo_static.py`, `pkg/webui/{status_test.go,admin_test.go}` (`go test -count=1 ./...` `12/12 OK`, `unittest` `105 OK`, live sidecar probe confirmed `503` on `OFFLINE` `mysql_node1` and `200` on `ONLINE` `mysql_node2`/`node3`).

### RCA-148 -- Live Chrome E2E & Negative-Path Security API Web UI Findings (`#712`, `#714`)
- **Date / Linked Action**: `2026-12-01` (`ACT-193` / Issues `#712`, `#714` / PR `#713` `d5cbf28`)
- **Observed Symptom**: Live interactive Chrome E2E and negative-path security API testing against `mdb ui innodb` surfaced 7 findings: `/api/ops/access` leaked literal `rootpass` in `password_hint`; `/haproxy-stats` accepted untrusted `Origin` without `Cache-Control: no-store`; `/favicon.ico` logged `404` console noise; `opsClassifyProxy` matched any host container by substring and `/raw` HTML kept HAProxy `<script>` blocks triggering sandboxed-iframe console warnings; Chrome `/v` RegExp raised `SyntaxError` on unescaped `-` in `#adm-u-name`; `#adm-confirm` stretched vertically to `~340px`; `Solutions -> Sessions & Admin` rendered empty `role=`; `#adm-refresh` lacked an in-flight busy indicator.
- **Root Cause Analysis (5 Whys)**:
  1. *Why did `/api/ops/access` leak `rootpass`?* `opsPasswordHint` hardcoded `(default: rootpass in local lab)`.
  2. *Why did `/haproxy-stats` accept foreign `Origin`?* `server.go` registered `s.handleHAProxyHTML` directly instead of wrapping it with `s.guardAPI(...)`.
  3. *Why did foreign proxies risk exposure and sandboxed previews log errors?* `opsClassifyProxy` used substring checks (`haproxy`/`traefik`/`pgpool`) instead of the catalog allowlist, and `/raw` returned HAProxy `<script>` tags verbatim inside `<iframe sandbox="">`.
  4. *Why did Chrome throw a RegExp error and stretch `#adm-confirm`?* Chrome compiles HTML5 `pattern` attributes with the `/v` flag (requiring `\-` inside character classes), and `.adm-confirm` inherited `flex-direction: column` from `.card` (making `.adm-cfm-body`'s `flex: 1 1 260px` apply vertically).
  5. *Why did `role=` appear empty and `#adm-refresh` discard rapid clicks silently?* `catalog.js` rendered empty `replication` map values, and `admin.js` `load()` lacked an in-flight counter toggling `disabled` / `aria-busy`.
- **Applied Change / Fix**: Scrubbed `opsPasswordHint`, wrapped `/haproxy-stats` in `guardAPI`, added `204` `GET/HEAD /favicon.ico` (`405` other methods) + inline SVG `<link rel="icon">`, allowlisted all 15 catalog/project proxies via `opsAllProxyContainers()` / `opsClassifyProxy()`, stripped `<script>` tags in `/raw` HTML, escaped `\-` in `#adm-u-name`, added `flex-direction: row` on `.adm-confirm`, filtered blank `replication` entries in `catalog.js`, and added `#adm-refresh` `disabled` / `aria-busy` tracking in `admin.js` (PR `#713`, `d5cbf28`).
- **Result & Non-Regression Test**: `TestOpsHardeningProxyOwnershipScriptsAndNoRootpass` (`pkg/webui/ops_test.go`), `TestStatusHAProxySocatAndInnoDB97` (`pkg/webui/status_test.go`), `go test -count=1 ./...` (`12/12` PASS), `python -m unittest discover -s tests -v` (`105` OK, `6` skipped), Node `/v` pattern verification (`2/2` PASS).

### RCA-149 -- HAProxy Stats Inline `onclick` Attributes Triggering Chrome Sandboxed-Iframe Console Errors (`#716`)
- **Date / Linked Action**: `2026-12-01` (`ACT-194` / Issue `#716`)
- **Observed Symptom**: After PR `#713` stripped `<script>` blocks from `/api/ops/proxies/{container}/raw`, live Chrome re-verification still logged 2 `Blocked script execution ... because the document's frame is sandboxed` console errors when opening `Preview Inline` for `haproxy_innodb`.
- **Root Cause Analysis**: Live HAProxy 3.x stats HTML contained zero `<script>` tags and instead emitted 2 inline `onclick="for(c in document.getElementsByClassName(...))..."` attributes on backend checkbox header inputs, which Chromium attempts to compile at parse time inside `<iframe sandbox="">`.
- **Applied Change / Fix**: Added `opsInlineEventRe` (`(?is)\s+on[a-z]+\s*=\s*(?:"[^"]*"|'[^']*')`) in `pkg/webui/ops_access_proxy.go` to strip quoted inline event attributes alongside `<script>` blocks in `handleOpsProxyRaw`, and extended `TestOpsHardeningProxyOwnershipScriptsAndNoRootpass` (`pkg/webui/ops_test.go`).
- **Result & Non-Regression Test**: `go test -count=1 ./...` (`12/12` PASS), `unittest` (`105` OK), and live Chrome re-verification confirming `0` console errors across the entire Web UI including Ops Proxy `Preview Inline`.

### RCA-150 -- Broken Percona Server and Traefik SVG Logo URLs in `README.md` and `README_fr.md` (`#718`)
- **Date / Linked Action**: `2026-12-01` (`ACT-195` / Issue `#718`)
- **Observed Symptom**: On the GitHub repository home page (`https://github.com/jmrenouard/multi-db-docker-env`), the Percona Server section icon and the Architecture Traefik diagram icon failed to render (`HTTP 404`), while the top header table icons rendered cleanly.
- **Root Cause Analysis (5 Whys)**:
  1. *Why did the Percona Server section icon fail?* `README.md:107` and `README_fr.md:106` pointed to `https://raw.githubusercontent.com/simple-icons/simple-icons/develop/icons/percona.svg`, which returns `HTTP 404 Not Found` after `simple-icons` removed the icon upstream.
  2. *Why did the Traefik architecture icon fail?* `README.md:227` and `README_fr.md:226` pointed to `.../icons/traefik/traefik-original.svg`, which returns `HTTP 404 Not Found` because `devicon` stores Traefik under `traefikproxy/traefikproxy-original.svg`.
  3. *Why did the top header icons still work?* Line 5 of both READMEs already used `https://static.cdnlogo.com/logos/p/6/percona.svg` (`HTTP 200`, `928` B SVG) and `https://raw.githubusercontent.com/devicons/devicon/master/icons/traefikproxy/traefikproxy-original.svg` (`HTTP 200`, `1,407` B SVG).
- **Applied Change / Fix**: Updated `README.md` (`L107`, `L227`) and `README_fr.md` (`L106`, `L226`) to use the verified `HTTP 200` Percona and Traefik SVG URLs, and added `test_readme_percona_and_traefik_logos_valid_urls` in `tests/test_docs_hygiene.py`.
- **Result & Non-Regression Test**: `python -m unittest discover -s tests -v` (`106` OK, `6` skipped) and `go test -count=1 ./...` (`12/12` PASS).

### RCA-151 -- Package-Baked SSH Host Keys in Root `Dockerfile` & Unpinned Inline Docker Hub Publish Job (`#721`, `#723`, `#725`)
- **Date / Linked Action**: `2026-12-01` (`ACT-196` / Issues `#721`, `#723`, `#725`)
- **Observed Symptom**: Installing `openssh-server` in root `Dockerfile` left shared `/etc/ssh/ssh_host_*_key*` private keys baked into the published image layer; `.github/workflows/release.yml` contained an inline unpinned `publish-docker-hub` job without multi-arch manifest checks, dual secret fallback, or prerelease `:latest` protection; and repository Docker Hub secrets (`DOCKERHUB_USERNAME`/`DOCKERHUB_TOKEN` or legacy `DOCKER_USER_LOGIN`/`DOCKER_USER_PASSWORD`) are not yet configured in GitHub Actions settings.
- **Root Cause Analysis (5 Whys)**:
  1. *Why were SSH host keys shared across all containers built from the image?* `apt-get install openssh-server` runs its Debian/Ubuntu postinst hook, generating `/etc/ssh/ssh_host_*_key*` inside the build layer before `start_mariadb.sh` can generate per-container keys at startup.
  2. *Why was Docker Hub publishing brittle and risky?* Publishing lived inline in `release.yml` using unpinned mutable tags (`@v3`/`@v6`), lacked `workflow_run` / `workflow_dispatch` dry-run testing, had no fallback for legacy secret names, and lacked a `HEALTHCHECK` or tight `.dockerignore` build context.
  3. *Why can automated pushes fail until secrets are provisioned?* GitHub repository secrets are intentionally never stored in Git; maintainers must configure a Read & Write Docker Hub PAT as `DOCKERHUB_USERNAME` + `DOCKERHUB_TOKEN` (or `DOCKER_USER_LOGIN` + `DOCKER_USER_PASSWORD`).
- **Applied Change / Fix**: Extracted `.github/workflows/docker_publish.yml` with 6 SHA-pinned Actions, dual secret fallback (warning + dry-run fallback on missing secrets for tag/release events, fail-fast on manual publish), prerelease `:latest` guard, GHA cache, OCI labels, `imagetools inspect`, and fence-safe overview sync (PR `#722`); removed baked `/etc/ssh/ssh_host_*_key*` inside the same `RUN apt-get` layer in `Dockerfile`, added `COPY --chmod=0755`, OCI `LABEL`s, and `HEALTHCHECK`, expanded `.dockerignore`, and added `tests/test_docker_publish_workflow.py` (PR `#724`).
- **Result & Non-Regression Test**: `python -m unittest discover -s tests -v` (`111` OK, `6` skipped), `go test -count=1 ./...` (`12/12` PASS), live `docker buildx` multi-arch build (`linux/amd64,linux/arm64`) confirming 0 baked SSH host keys and fresh runtime keygen.

### RCA-152 -- Web UI GR Admin Bootstrap/Sync, Multi-Primary Grid, Windows Delete Retry, Inline Preview & FR i18n Audit (`#730`-`#741`, `#750`)
- **Date / Linked Action**: `2026-12-02` (`ACT-198` / Issues `#730`-`#736`, `#738`, `#740`, `#741`, `#750`)
- **Observed Symptom**: Full Web UI audit uncovered 6 defect clusters: (1) `GR Admin` displayed phantom `0/4 ONLINE` rows on `OFFLINE` nodes, failed with `HTTP 500` during partial node bootstrap, lacked an explicit/auto GR bootstrap path when `0` members were online, and drifted out of sync with HAProxy L7 transitions; (2) Multi-Primary `.nodes.uniform` cards rendered uneven widths and overflowed narrow viewports alongside Processlist/Client Access clipping and light browser scrollbars; (3) Windows backup deletion failed intermittently on transient file locks; (4) `Preview Inline` HAProxy iframe was destroyed every 5s by `renderProxiesList` auto-refresh and kept stale frame state on close; (5) French (`FR`) localization missed dynamic badges, tooltips, `Admin GR`, `Ops & Proxies`, and UTF-8 accents; and (6) sticky `#mdb-tooltip` lingered after clicks, duplicate `PROXY`/`INFRA` badges appeared, and `Catalog` lacked a workspace `Test` button.
- **Root Cause Analysis (5 Whys)**:
  1. *Why did GR Admin fail and desync during bootstrap?* `mergeGRMembers` kept rows with empty `MEMBER_HOST`, `probeNodes` lacked per-node timeouts under the request budget, `handleAdminGRDetails` returned `500` even when reachable nodes existed, `start_gr` never enabled `group_replication_bootstrap_group=ON` at `0` online, and `admin.js` did not re-poll `loadGr()` after actions/status ticks.
  2. *Why did Multi-Primary and responsive tables overflow?* `.nodes.uniform` inherited odd-last-child full-span rules, `.card` lacked `min-width: 0`, topbar/Processlist/Client Access paddings lacked compact wrapping rules, and `color-scheme: dark` was unset.
  3. *Why did Windows `deleteOpsBackupFile` and `Preview Inline` fail?* Windows transient file locks rejected single-shot `os.Remove`, while `renderProxiesList` cleared the container holding `#ops-raw-drawer` instead of updating only the proxy cards fragment.
  4. *Why was FR i18n incomplete?* `app.js`, `admin.js`, and `ops.js` left dynamic badges, tooltips, and `ops_panel.html` static labels untranslated, while `catalog.js` used unaccented strings.
- **Applied Change / Fix**: Merged 10 atomic sub-15K PRs (`#737`, `#739`, `#742`-`#749`): empty-host row filter + 5s/20s GR timeouts + bootstrap/cleanup + schema `charset` allowlist (`admin_gr.go`, `admin_server.go`); `opsRemove` 5x80ms retry + dataset metadata (`ops_backup.go`, `datasets.go`); CSS dark scrollbars, `.card { min-width: 0 }`, `.nodes.uniform`, 2x2 `.ds-grid`, and compact topbar/Processlist/Client Access (`styles.css`, `admin.css`, `ops.css`); `#cat-ws-test`, badge dedup, and accented FR (`catalog_panel.html`, `catalog.js`); `pointerdown` tooltip dismiss, `FRONTEND NOT ROUTABLE`, and full `app.js` FR badges/tooltips; GR bootstrap CTA + HAProxy sync + `#adm-sch-cs` (`admin_panel.html`, `admin.js`); and `DocumentFragment.replaceChildren` + `about:blank` unmount + full Ops FR i18n (`ops_panel.html`, `ops.js`).
- **Result & Non-Regression Test**: `node --check` (`4/4` JS files exit `0`), `go vet ./...` (`0`), `go test -count=1 ./...` (`12/12` PASS), `python -m unittest discover -s tests -v` (`111` OK, `6` skipped), and `/ponytail-review` PASS (`@verifier-5`).

### RCA-153 -- CLI/Topology/Web UI Technical Debt, PG Verifier Gaps & E2E Test Coverage (`#752`-`#758`, `#760`, `#763`, `#770`)
- **Date / Linked Action**: `2026-12-03` (`ACT-199` / Issues `#752`-`#758`, `#760`, `#763`, `#770`)
- **Observed Symptom**: Six debt and coverage gaps remained: (1) `cmd/mdb/commands_admin.go` held a hardcoded `/mnt/<drive>` shortcut comment and `pkg/topology/topology.go` duplicated `certFileChecks` from `pkg/catalog`; (2) `pkg/dbclient/postgres.go` lacked native `VerifyCluster` checks for 10 PG topologies (`IDEA-007`, `IDEA-008`, `IDEA-011`); (3) `pkg/webui` retained global `opsJobStores`/`catStores` maps, redundant route/matcher helpers, and EN-only `/api/ops/access` hints; (4) Web UI JS duplicated `esc`/`fmtBytes`/`fmtDur`/`applyI18nAttrs`, `ops.js` lacked live EN/FR hint switching, and GR Processlist overflowed; (5) catalog/Makefile/docs parity (`IDEA-006`, `IDEA-013`) and `bench_pg18_lib`/`bench_pg_optimized_lib` (`IDEA-010`) lacked regression tests; and (6) `pkg/webui` lacked Go `httptest.Server` and Python static/live-cluster E2E tests.
- **Root Cause Analysis**: Path resolution and cert checks bypassed `wsl.exe wslpath -u` and `catalog.DefaultCatalog()`; newer PG topologies relied on generic fallbacks; Web UI handlers used package-level maps and per-file JS helpers prior to `common.js`; and parity/E2E gates were not yet encoded as automated tests.
- **Applied Change / Fix**: Merged 9 atomic sub-15K PRs (`#759`, `#761`, `#762`, `#764`-`#769`): `resolveWSLPath` + `requiredCertPaths` (`#762`), native `PostgresVerifier` checks for 10 PG topologies (`#759`), per-`Server` `opsStore`/`catStore` + bilingual `/api/ops/access` (`#765`, `#767`), `common.js` + `ops.js` EN/FR hint caching + compact Processlist (`#764`), parity & shortcut linter (`#761`), expanded `test_pg_libs.py` (`#766`), and `pkg/webui/webui_e2e_test.go` + `tests/test_webui_e2e.py` (`#768`, `#769`).
- **Result & Non-Regression Test**: `node --check` (`5/5` exit `0`), `go vet ./...` (`0`), `go test -count=1 ./...` (`12/12` PASS), `python -m unittest discover -s tests -v` (`125` OK, `7` skipped), and `/ponytail-review` PASS (`@verifier-6`) on all 9 PRs.

### RCA-154 -- Lot 1 EN Docs Consolidation Diff Budget Split (`#772`)
- **Date / Linked Action**: `2026-12-04` (`ACT-200` / `#772`)
- **Observed Symptom**: Migrating all 10 EN guides across `02-how-to-guides/`, `03-reference/`, and `04-explanation/` produced `17,659` diff chars before governance updates (`> 15,000`).
- **Root Cause Analysis**: Reference table expansions plus `04-explanation/` Mermaid diagrams exceeded one atomic PR budget.
- **Applied Change / Fix**: Scoped PR-1 (`#772`/`#773`) to `02-how-to-guides/` + `03-reference/`, deferring `04-explanation/` to `PR-1b` and test tables to `PR-2`.
- **Result & Non-Regression Test**: `ste_check.py` (`0`), `unittest` (`129` OK), and strict MkDocs EN/FR pass under `< 15,000` diff chars.

### RCA-155 -- `tests/test_config.sh` False Failure on `Makefile` Pattern Stem `$*` (CI Run `47396247119`, `#876`)
- **Date / Linked Action**: `2026-12-04` (`ACT-252` / `#876`)
- **Observed Symptom**: `CI/CD Pipeline` `make test-config` (run `47396247119`) exited `1` with `Makefile references missing script: scripts/gen_ssl_$*.sh`.
- **Root Cause Analysis (5 Whys)**:
  1. *Why did `test_config.sh` fail?* Section 5 (`tests/test_config.sh:122-136`) checked `[ ! -f "$s_base" ]` literally on `scripts/gen_ssl_$*.sh`.
  2. *Why was `$*` present in `Makefile`?* `PR #867` compacted `gen-ssl-*` targets into a static pattern rule `$(addprefix gen-ssl-,$(SSL_TOPOS)): gen-ssl-%: ; bash ./scripts/gen_ssl_$*.sh`.
  3. *Why was `$*` not stripped or expanded?* `sed 's/\$(.*)//g'` only removes `$(VAR)` expressions, leaving Make automatic stem `$*` intact.
- **Applied Change / Fix**: Updated `tests/test_config.sh` to resolve `$*` stems via `compgen -G "${s_base//\$\*/*}" >/dev/null` when `$*` is present (failing when zero files match) and added `test_test_config_supports_make_pattern_stems` in `tests/test_repo_static.py`.
- **Result & Non-Regression Test**: `wsl bash ./tests/test_config.sh` exits `0`, `go test -count=1 ./...` (`199` passed), and `unittest` (`131` OK, `6` skipped) pass.

### RCA-156 -- Destructive & Host-Dependent `setup_repli.sh` on Re-Run (`#878`)
- **Date / Linked Action**: `2026-12-04` (`ACT-253` / `#878`)
- **Observed Symptom**: `./mdb up repli` invoked `scripts/setup_repli.sh`, which required host `mariadb`/`mariadb-dump` binaries and unconditionally ran `STOP SLAVE; RESET SLAVE ALL;` + full `mariadb-dump` on already-initialized replicas.
- **Root Cause Analysis (5 Whys)**:
  1. *Why did `up-repli` fail on hosts without `mariadb` or overwrite active replicas?* `scripts/setup_repli.sh` called `mariadb -h 127.0.0.1` on the host and never checked `SHOW SLAVE STATUS\G` before resetting replicas.
- **Applied Change / Fix**: Refactored `scripts/setup_repli.sh` to execute all SQL and `mariadb-dump` inside containers via `docker compose -f docker-compose-repli.yml exec -T` and skip re-sync when `Slave_IO_Running=Yes` and `Slave_SQL_Running=Yes` (unless `--force`); added `test_setup_repli_is_idempotent_and_uses_container_exec`. (`bucardo --build` split to `PR-B1b` for `< 15K` diff.)
- **Result & Non-Regression Test**: `test_config.sh` (exit `0`), `go test -count=1 ./...`, and `unittest` (`132` OK, `6` skipped) pass.

### RCA-157 -- Missing `bucardo --build` on Topology Up & Unchecked `test-all-topologies` Teardown (`#880`)
- **Date / Linked Action**: `2026-12-04` (`ACT-254` / `#880`)
- **Observed Symptom**: `BucardoTopology` inherited `BaseTopology.Up` without `--build`, `Makefile` `up-bucardo` omitted `--build`, and `test-all-topologies` ignored non-zero teardown exits in its topology loops.
- **Root Cause Analysis (5 Whys)**:
  1. *Why did `bucardo` omit `--build`?* `BaseTopology.Up` only exposed `ComposeUp` (no `--build` flag), and `Makefile` `up-%` passed identical flags for all `PG_STACKS`.
  2. *Why were teardown failures masked?* `test-all-topologies` chained `make "$$t-down"` without `|| exit 1`.
- **Applied Change / Fix**: Added `ComposeUpBuild`, `BaseTopology.upWithOptions`, `BucardoTopology.Up` (`build=true`), `--build` for `up-bucardo` and `|| exit 1` teardown checks in `Makefile`, `TestPGStacks_UpRunsComposeAndSetupWithBucardoBuild`, and `INNODB_PRIMARY` assertion for `innodb97` test routing in `cmd/mdb/main_test.go`.
- **Result & Non-Regression Test**: `wsl bash ./tests/test_config.sh`, `wsl make -n`, `go test -count=1 ./...`, and `unittest` (`132` OK, `6` skipped) pass.

### RCA-158 -- Standalone Test Startup Race, `test-all` Teardown Leak, `TEST_DB_DIR` Override & `--` End-of-Flags (`#882`)
- **Date / Linked Action**: `2026-12-04` (`ACT-255` / `#882`)
- **Observed Symptom**: `./mdb test <standalone>` failed immediately before DB readiness, `Makefile` `test-all` leaked containers on failure, `./mdb inject` ignored `TEST_DB_DIR`, and `splitFlagsAndArgs` rejected dash-leading backup/restore args.
- **Root Cause Analysis (5 Whys)**:
  1. *Why did standalone tests race and leak?* `runTestCmd` invoked `VerifyCluster` once without polling, and `test-all` exited before `./mdb down`.
  2. *Why did `TEST_DB_DIR` and dash args fail?* `runInjectCmd` hardcoded `"test_db"`, and `splitFlagsAndArgs` lacked `--` end-of-flags handling.
- **Applied Change / Fix**: Added standalone readiness polling in `runTestCmd`, guaranteed `./mdb down` with exit propagation in `Makefile` `test-all`, `testDBDir()` in `runInjectCmd`, and `--` separator in `splitFlagsAndArgs` + `Makefile` backup/restore targets.
- **Result & Non-Regression Test**: Added Go unit tests in `cmd/mdb/main_test.go`; `test_config.sh`, `wsl make -n`, `go test -count=1 ./...`, and `unittest` (`132` OK, `6` skipped) pass.

### RCA-159 -- Remaining `Makefile` Fallback, Quoting, Override & Error-Masking Defects (`#884`)
- **Date / Linked Action**: `2026-12-04` (`ACT-256` / `#884`)
- **Observed Symptom**: Sourcery findings flagged unquoted `$(TARGET)` in `%-images`, `MDB_CHECK` fallbacks in `MARIA_TOPOS`, bash-substitution `/workspace/backups_*` risk in `clean-%`, `|| true` masking in `check-repli`/`mysqltuner-all`, missing error checks on `FLUSH SSL`/`docker compose cp`, and ignored `COMPOSE_GALERA`/`COMPOSE_REPLI` overrides in `MARIA_LOG_EXEC`/`down-%`/`logs-%`.
- **Root Cause Analysis**: Incremental compaction preserved legacy `|| true` and unquoted Make variables across `MARIA_TOPOS` targets.
- **Applied Change / Fix**: Removed `MDB_CHECK` and `MARIA_TOPOS` fallbacks, quoted `"$(TARGET)"`/`"$(FILE)"`, fixed `clean-%` explicit `/workspace/...` paths, propagated errors across `check-%`/`renew-ssl-%`/`mysqltuner-all`/`inject-*`, honored `COMPOSE_GALERA`/`COMPOSE_REPLI` via `COMPOSE_galera`/`COMPOSE_repli`, and compacted `Makefile` to `467` lines.
- **Result & Non-Regression Test**: `wsl bash ./tests/test_config.sh`, `wsl make -n`, `go test -count=1 ./...`, and `unittest` (`132` OK, `6` skipped) pass.

### RCA-160 -- `BuildClientCommand` Routing, TLS Verification & DefaultDB (`#886`)
- **Date / Linked Action**: `2026-12-04` (`ACT-257` / `#886`)
- **Observed Symptom**: Non-pod `ExecArgs` omitted host/port, YugabyteDB omitted `labdb` in batch mode, CRDB/YB hints hardcoded DBs, MongoDB enabled `tlsAllowInvalidCertificates=true` despite `CACert`, interactive MySQL/MongoDB ignored `DefaultDB`, and `!Batch` lacked `-it`.
- **Root Cause Analysis**: `BuildClientCommand` hardcoded hints and TLS bypass flags regardless of `IsPod`/`DefaultDB`/`Batch`/`CACert`.
- **Applied Change / Fix**: Routed non-pod `ExecArgs` to `Container:intPort`, defaulted YB `labdb`, honored `DefaultDB`, enforced `tlsCAFile`/`?ssl-ca=`, and used `exec -it` for `!Batch`.
- **Result & Non-Regression Test**: `go test`, `test_config.sh`, and `unittest` (`132` OK) pass.

### RCA-161 -- `pgpool` / `haproxy_pgpool` Client Container Resolution (`#888`)
- **Date / Linked Action**: `2026-12-04` (`ACT-258` / `#888`)
- **Observed Symptom**: `resolveEnvContainer` used substring `name=pgpool` matching via `docker ps`, which resolved to `haproxy_pgpool` when `pgpool` was stopped, causing `runClientCmd` / `buildClientCommand` to run `psql` inside `haproxy_pgpool`.
- **Root Cause Analysis**: `docker.Client.ResolveContainer` falls back to the first substring match when the exact container is absent, and `buildClientCommand` forced `IsPod: true` for all containers.
- **Applied Change / Fix**: Guarded `resolveEnvContainer` against returning `haproxy*` for `pgpool`, routed `haproxy_pgpool` through `pg_node1` (`IsPod: false`, port `5100`) in `buildClientCommand`/`resolveExecContainer`, guarded generic `haproxy*` proxies when no DB node container is running, and verified `pkg/webui/ops_access_proxy.go` `ExecCtr` parity.
- **Result & Non-Regression Test**: `go test -count=1 ./...`, `wsl bash ./tests/test_config.sh`, and `unittest` (`132` OK, `6` skipped) pass.

### RCA-162 -- Docs Hygiene Checks & Missing V1 PG Multi-Master Caveats (`#890`)
- **Date / Linked Action**: `2026-12-04` (`ACT-259` / `#890`)
- **Observed Symptom**: `test_docs_hygiene.py` did not verify redirect file types/links in `documentation/` or strip `.PHONY:` lines before scanning Makefile targets, and the Diataxis PG multi-master EN/FR reference pages omitted V1 Suite E error counts (`112..685`), CockroachDB `B1`/`B2` retry counts (`87`/`96`), WAN RTT percentage drops, and operational container/extension caveats from `ec7b74c:documentation/pg_multimaster.md`.
- **Root Cause Analysis**: Diataxis table condensation dropped Suite E error columns and V1 takeaways, while `_makefile_targets()` scanned raw Makefile lines including `.PHONY:`.
- **Applied Change / Fix**: Strengthened `test_legacy_documentation_dir_only_contains_redirects` and `_makefile_targets()` in `tests/test_docs_hygiene.py`, and restored V1 Suite E errors, CockroachDB retries, and STE-compliant operational caveats in the EN reference page (FR parity queued in follow-up PR).
- **Result & Non-Regression Test**: `wsl bash ./tests/test_config.sh`, `go test -count=1 ./...`, `unittest`, and `mkdocs build --strict` (EN & FR) pass.

### RCA-163 -- `scripts/setup_repli.sh` SQL Escaping, Status Error Masking & `Master_Host` Checks (`#898`)
- **Date / Linked Action**: `2026-12-04` (`ACT-263` / `#898`)
- **Observed Symptom**: `scripts/setup_repli.sh` interpolated `REPLI_PASS` unescaped into `sed`, masked `docker compose exec` errors in `show_slave_status` with `|| true`, omitted `Master_Host` verification and `read_only = ON` enforcement on active skips, and lacked a concurrency lock.
- **Root Cause Analysis**: Legacy `sed` replacement and `|| true` guards prevented error propagation and exposed `CHANGE MASTER TO` injection/delimiter bugs.
- **Applied Change / Fix**: Replaced `sed` with `sql_escape()`, `NO_BACKSLASH_ESCAPES` session clearing, and `awk` `ENVIRON` prefix injection; removed `|| true` in `show_slave_status`; checked strict `Master_Host` and `SET GLOBAL read_only = ON;` with explicit stderr errors; added canonical/private/stale-safe `mkdir` locking with explicit `EXIT`/`INT`/`TERM` traps; and expanded `tests/test_repo_static.py`.
- **Result & Non-Regression Test**: `bash -n scripts/setup_repli.sh`, `test_config.sh`, `go test -count=1 ./...`, and `unittest` (`133` OK, `6` skipped) pass.

### RCA-164 -- `Makefile` `up-bucardo` Bypass & Quoting (`#900`)
- **Date / Linked Action**: `2026-12-06` (`ACT-264` / `#900`)
- **Observed Symptom**: `PG_STACKS` `up-%` skipped `./mdb up $*`; `Makefile` vars unquoted/double-quoted.
- **Root Cause Analysis**: Inline `docker compose up -d` skipped `BucardoTopology.Up`; unquoted vars allowed `$()`.
- **Applied Change / Fix**: Routed `up-%` to `./mdb up $*`, `Q`/`CG`/`CR`/`CQ` (`inject-employee-%` -> `PR-G2`), `test_repo_static.py`.
- **Result & Non-Regression Test**: `make -n`, `test_config.sh`, `go test`, `unittest` pass.

### RCA-165 -- Deferred `Makefile` Quoting & Streaming/Bucardo Re-Setup State Loss (`#902`)
- **Date / Linked Action**: `2026-12-06` (`ACT-265` / `#902`)
- **Observed Symptom**: `inject-employee-%` kept `$(COMPOSE_GALERA)` unquoted, `inject-%` passed unquoted `$$DB_SERVICE`, `setup_streaming.sh` reset `sync` mode to `async` when `PG_STREAM_MODE` was unset, and `setup_bucardo.sh` left Bucardo stopped on mid-setup failure.
- **Root Cause Analysis**: PR #901 deferred `inject-employee-%` for `<15K` diff budget; `setup_streaming.sh` defaulted `MODE` to `async` before inspecting `synchronous_standby_names`; `setup_bucardo.sh` lacked an `ERR` trap after `bucardo stop`.
- **Applied Change / Fix**: Quoted `inject-employee-%` (`$(CG)`), `inject-%` (`"$$DB_SERVICE"`), and `check-%` (`$${n:-1}`); preserved custom `synchronous_standby_names` via `MODE_EXPLICIT` in `setup_streaming.sh`; added `BUCARDO_WAS_STOPPED` + `EXIT`/`INT`/`TERM` trap cleared after `bucardo status sync_mm` in `setup_bucardo.sh`; added stubbed-`docker` behavioral tests in `tests/test_repo_static.py`.
- **Result & Non-Regression Test**: `wsl make -n`, `bash -n`, `test_config.sh`, `go test`, and `unittest` pass.

### RCA-166 -- `client_cmd.go` & `engine_exec.go` TLS (`#905`)
- **Date / Linked Action**: `2026-12-06` (`ACT-266` / `#905`)
- **Observed Symptom**: `mongosh` pod used bare DB; routed MySQL/MariaDB & `engine_exec.go` lacked TLS/CA; host omitted `VERIFY_CA`.
- **Root Cause Analysis**: Missing pod URI, `mysqlTLSFlags`, `InsecureTLS`, and Mongo CA in `buildEngineExecArgs`.
- **Applied Change / Fix**: Pod URI, `InsecureTLS`, `mysqlTLSFlags`, `engine_exec.go` CA, tests (`PR-H2`: SANs).
- **Result & Non-Regression Test**: `go test`, `test_config.sh`, `unittest` pass.

### RCA-167 -- Missing `haproxy_galera`/`haproxy_repli` SANs & Stale Cert Skip (`#907`)
- **Date / Linked Action**: `2026-12-06` (`ACT-267` / `#907`)
- **Observed Symptom**: Routed MariaDB clients via `haproxy_galera`/`haproxy_repli` failed `--ssl-verify-server-cert`, and existing certs on disk skipped regeneration without `--force`.
- **Root Cause Analysis**: `mariadbSpec.dns` and `scripts/gen_ssl.sh` omitted HAProxy SANs, while `VerifyTopologyCerts`, `EnsureCerts`, and `check_certificates` only checked file presence/CA signature without verifying required SANs.
- **Applied Change / Fix**: Added `haproxy_galera`/`haproxy_repli` SANs (`pkg/pki/cert.go`, `scripts/gen_ssl.sh`), added `spec.dns` SAN checks in `VerifyTopologyCerts` + `check_certificates`, switched `EnsureCerts` to `VerifyTopologyCerts`, and added regression tests in `cert_test.go`, `topology_test.go`, and `main_test.go`.
- **Result & Non-Regression Test**: `go test -count=1 ./...`, `bash -n scripts/gen_ssl.sh`, `test_config.sh`, `test_security_ssl.sh`, and `unittest` pass.

### RCA-168 -- WSL `bin/mdb.exe` POSIX Path Mismatch & Relative Flag Resolution (`#911`)
- **Date / Linked Action**: `2026-12-06` (`ACT-269` / `#911`)
- **Observed Symptom**: Executing `bin/mdb.exe` under WSL passed POSIX `/tmp/...` paths to a Windows binary, `-h` created `./reports`, and relative `--html`/`--json`/`--reports-dir` flags broke after `./mdb` switched to `$ROOT_DIR`.
- **Root Cause Analysis**: `scripts/aggregate_reports.sh` preferred `bin/mdb.exe` on `/mnt/c/...`, called `mkdir -p "$REPORT_DIR"` before checking `-h`/`--help`, and forwarded unnormalized flag paths.
- **Applied Change / Fix**: Removed `bin/mdb.exe` selection in favor of `can_run_mdb`, forwarded `-h`/`--help` before `mkdir -p`, normalized relative `--reports-dir`/`--html`/`--json` values against caller `$PWD`, and tested both in `tests/test_repo_static.py`.
- **Result & Non-Regression Test**: `go test -count=1 ./...`, `bash -n scripts/aggregate_reports.sh`, `test_config.sh`, and `unittest` pass.

### RCA-169 -- Web UI TDZ `$` Startup Crash & Opengrep `innerHTML` Flags (`#937`)
- **Date / Linked Action**: `2026-12-07` (`ACT-283`, `ACT-284` / `#937`)
- **Observed Symptom**: `PR-38b` referenced `$` inside `st` before `const $` initialization (TDZ `ReferenceError`) and triggered Opengrep `innerHTML` warnings on added/modified template strings.
- **Applied Change / Fix**: Initialized `st.env` after `const $`, added `el()` + `replaceChildren()` DOM helpers across all new UI code, and added `test_js_browser_startup_no_reference_error` (`vm.runInNewContext`) in `tests/test_webui_e2e.py`.
- **Result & Non-Regression Test**: `test_webui_e2e.py` (9 tests including `vm` startup & live E2E) and `go test -count=1 ./...` pass.

### RCA-170 -- Transient 502 / Truncation on `/api/ops/proxies/<ctr>/raw` via `socat` Fallback (`#949`)
- **Date / Linked Action**: `2026-12-07` (`ACT-291` / `#949`)
- **Observed Symptom**: `test_solutions_ops_backup_access_and_proxy_raw` intermittently received `502 Bad Gateway` (or truncated HTML `26,396` vs `37,397` bytes) when `http://127.0.0.1:8407/` timed out on Docker Desktop and `fetchHAProxy` fell back to `docker exec -i haproxy_innodb socat - TCP:127.0.0.1:8407`.
- **Root Cause Analysis (5 Whys)**: `docker exec -i` closes `socat` stdin immediately after writing `GET / HTTP/1.0`, causing `socat` to send `shutdown(SHUT_WR)` TCP FIN before HAProxy finishes streaming the response (`len: 0` or truncated body -> `invalid HAProxy response` -> `502`).
- **Applied Change / Fix**: Added `Connection: close` to the HTTP/1.0 probe and `,shut-none` to the `socat` TCP address (`pkg/webui/haproxy.go`), plus regression assertion in `pkg/webui/status_test.go`.
- **Result & Non-Regression Test**: 10/10 live `socat` calls return full 37 KB HTML (`</html>` present), `go test -race ./pkg/webui/...` and live `TestWebUILiveClusterE2E` pass.

### RCA-171 -- `TestResolveVersion` Windows/Dropbox CWD Race & `setUpClass` `NoneType` Error (`#983`)
- **Date / Linked Action**: `2026-12-07` (`ACT-314` / `#983`)
- **Observed Symptom**: `TestResolveVersion` (`cmd/mdb/main_test.go`) failed intermittently on Windows/Dropbox with `expected injected version 2.0.99-injected, got 2.0.99-custom`, and `TestWebUILiveClusterE2E.setUpClass` (`tests/test_webui_e2e.py`) raised `AttributeError: 'NoneType' object has no attribute 'returncode'` under WSL when `mdb ui` exited early.
- **Root Cause Analysis**: `TestResolveVersion` mutated `cmd/mdb/VERSION` in the synced workspace and ignored `os.Remove("VERSION")` errors; `setUpClass` called `cls.tearDownClass()` (setting `cls.proc = None`) before formatting `cls.proc.returncode`.
- **Applied Change / Fix**: Isolated `TestResolveVersion` inside `t.TempDir()` (`os.Chdir` + `t.Cleanup`), checked `os.Remove("VERSION")` error, and captured `rc = cls.proc.returncode if cls.proc else None` before `cls.tearDownClass()`.
- **Result & Non-Regression Test**: `go test ./...`, `python -m unittest discover -s tests -v`, and WSL `make test-go` pass.

### RCA-172 -- `repli` Catalog Container & Verifier `ExpectedNodes` Mismatch (`#987`)
- **Date / Linked Action**: `2026-12-07` (`ACT-316` / `#987`)
- **Observed Symptom**: `pkg/catalog` set `repli` `Container` to `mariadb_02` (forcing a special-case override in `cmd/mdb/commands_admin.go`), while `pkg/dbclient/mysql.go` set `ExpectedNodes = 2` despite the 3-node `mariadb_01..03` topology and queried only a single container.
- **Root Cause Analysis**: Catalog entry pointed at a replica to satisfy single-container `SHOW REPLICA STATUS` polling instead of targeting primary `mariadb_01` and probing both replicas.
- **Applied Change / Fix**: Set `repli` `Container: "mariadb_01"`, removed the `commands_admin.go` override, set `ExpectedNodes = 3`, and updated `verifyRepli` to probe `mariadb_01` + `mariadb_02`/`mariadb_03`.
- **Result & Non-Regression Test**: `go test -count=1 ./...` (`repli_primary_probes_both_replicas`), `python -m unittest discover -s tests -v`, and WSL `make test-go` pass.

### RCA-173 -- `VerifyTopologyCerts` Stat-Only Private Key & Combined PEM Check (`#1157`)
- **Date / Linked Action**: `2026-12-08` (`ACT-401` / `#1157`)
- **Observed Symptom**: `PKIEngine.VerifyTopologyCerts` returned `true` even when leaf `.key` files or `spec.combined` bundles (`mongodb.pem`, `haproxy.pem`) contained corrupted data or mismatched RSA keypairs.
- **Root Cause Analysis**: `VerifyTopologyCerts` only checked `os.Stat` non-zero size for key files and combined bundles instead of parsing PEM private key blocks and verifying public-key equality against the signed certificate.
- **Applied Change / Fix**: Added `parsePrivateKeyPEM` + `verifyKeyMatchesCert` in `pkg/pki/cert.go`, validated every leaf key and `spec.combined` certificate/key pair against CA + `Equal(crypto.PublicKey)`, and added mismatched-key and corrupted/mismatched combined PEM tests in `pkg/pki/cert_test.go`. Related WSL follow-up (`#1157`): updated `tests/test_webui_e2e.py:_find_mdb_bin` to prefer `("mdb", "mdb.exe")` when `sys.platform != "win32"`.
- **Result & Non-Regression Test**: `go test -count=1 ./pkg/pki/...` (`TestPKIEngine_VerifyRejectsCorruptedOrMismatchedKey`) and `python -m unittest discover -s tests -v` pass.

### RCA-174 -- `cmd/mdb` Subcommand `--help` Exit 1 (`#1158`)
- **Date / Linked Action**: `2026-12-08` (`ACT-402` / `#1158`)
- **Observed Symptom**: Subcommands exited 1 on `-h`/`--help` with suppressed usage.
- **Root Cause Analysis**: `FlagSet` returned `flag.ErrHelp` unhandled; `report` hit `runReportAggregateCmd` first.
- **Applied Change / Fix**: Added `parseFlagHelp`, `runReportCmd`, and `TestCLIHelpFlagsReturnNil` (`stdout` + `nil`).
- **Result & Non-Regression Test**: `go test -count=1 ./...` and Python `unittest` pass.

### RCA-175 -- Missing CockroachDB mTLS Client Launcher Support (`#1161`)
- **Date / Linked Action**: `2026-12-08` (`ACT-403` / `#1161`)
- **Observed Symptom**: `bench_pg_lib` and `test_pg_extended_lib` lacked a helper to mount `ssl/cockroach` mTLS client certs and `PGSSLMODE=verify-ca` env vars for transient client containers after `#1141`.
- **Root Cause Analysis**: Runners invoked bare `docker run` without `/tmp/crdb-certs` `0600` key setup or `PGSSLROOTCERT`/`PGSSLCERT`/`PGSSLKEY`.
- **Applied Change / Fix**: Added `launch_client_container`, `launch_bench_client`, and `launch_ext_client` with unit tests in `tests/test_pg_libs.py`; `#1162` completed all 4 runner wirings (`bench_pg_{optimized_runner,multimaster,v2_runner}.sh`, `test_pg_extended_matrix.sh`), switched `cockroach-rc` to `root` with `PGOPTIONS=-c default_transaction_isolation=read\ committed` (per `RCA-083`, replacing blocked `ALTER ROLE root`), and added `shlex.quote(owner)`.
- **Result & Non-Regression Test**: `bash -n`, `go test -count=1 ./...`, and `python -m unittest discover -s tests -v` pass.

### RCA-176 -- GitHub Secret Scanning Alert #1 on Historical PAT Exposure (`#1165`)
- **Date / Linked Action**: `2026-12-20` (`ACT-405` / `#1165`)
- **Observed Symptom**: GitHub Secret Scanning alert `#1` (`github_personal_access_token`) remained `open` for a PAT historically introduced in commit `7671c199e0` (`scripts/fix_issue.sh` and `documentation/sourcery_ai_audit.md`) and quoted in Sourcery AI review comments on PR `#25` and PR `#26`.
- **Root Cause Analysis**: Legacy cleanup scripts hardcoded a GitHub PAT instead of reading an environment variable (`IMP-002`), and although the files were later deleted from `main`, the revoked token remained flagged in commit history and unminimized PR review comments without an automated tracked-file regression guard.
- **Applied Change / Fix**: Confirmed HTTP `401` PAT revocation, absence of both legacy files and `ghp_` matches on `main`, and `isMinimized=true` on PR `#25` (`PRR_kwDOO686vM8AAAABIAMzpw`) and PR `#26` (`PRR_kwDOO686vM8AAAABIAU9VQ`) reviews; resolved Secret Scanning alert `#1` (`state="resolved"`, `resolution="revoked"`); added `test_no_github_pat_or_legacy_audit_leaks` to `tests/test_repo_static.py` scanning all `git ls-files -z` readable files against GitHub token patterns.
- **Result & Non-Regression Test**: `GET /repos/jmrenouard/multi-db-docker-env/secret-scanning/alerts?state=open` returns `0` open alerts; `python -W error::ResourceWarning -m unittest discover -s tests -v` and `go test -count=1 ./...` pass 100%.

---

### RCA-177 -- Relative `hreflang`, 85-Char Duplicate Title & Wiped CF Beacon (`#1167`)
- **Date / Action**: `2026-12-21` (`ACT-406` / `#1167`)
- **Symptom**: `multi-db-docker-env.lightpath.fr` lacked root `robots.txt`/`sitemap.xml`/`llms.txt`, emitted relative `./`/`fr/` `hreflang` and 85-char duplicate `<title>`, had no OG/Twitter/JSON-LD or `X-Robots-Tag`, and CI wiped the live CF beacon (`384b21e91c354d0c9758b0694abf2e0c`) on `v2.6.4`.
- **Root Cause**: Material `site_meta` ran `alt.link | url`, `docs/index.md` title matched `site_name`, and the CF beacon was injected post-deploy on IONOS instead of source templates.
- **Fix / Test**: Added `overrides/main.html`, `on_page_context`/`seo_alternates` (`mkdocs_hooks.py`), root crawl manifests + Apache `X-Robots-Tag` (`build_versioned_docs.py`), and E2E assertions (`tests/test_mkdocs_publishing.py`).

### RCA-178 -- Subpage `hreflang` Root Fallback & Missing FR Sitemap (`#1171`)
- **Date / Action**: `2026-12-21` (`ACT-408` / `#1171`) | **Root Cause**: `on_page_context()` emitted `en_root`; `render_root_sitemap_xml()` omitted `/fr/sitemap.xml`.
- **Fix / Test**: Added `_counterpart_uri()` + `_src_to_url()` (`mkdocs_hooks.py`), added FR sitemap entry (`build_versioned_docs.py`), verified via `test_mkdocs_publishing.py`.

### RCA-179 -- Citus 15.0.0 Shard Placement Drift & PG 19 PGDATA Shifts (`#1173`)
- **Date / Action**: `2026-12-24` (`ACT-409` / `#1173`)
- **Root Cause**: PG 18+ Citus moved `PGDATA` to `/var/lib/postgresql/<major>/docker` (`VOLUME /var/lib/postgresql`), pgEdge uses `/var/lib/pgsql/<major>/data`, and Citus 15.0.0 hashed `tenant_id=1` (`balance=1105`) onto `citus_worker2` while `test_citus.sh` hardcoded `REC_BAL="1000"`.
- **Fix / Test**: Updated volume mounts (`citus`, `pgedge`), parameterized `$PGDATA` in `setup_pgedge.sh`, captured `EXP_W2_BAL` pre-outage in `test_citus.sh`, and added static mount guards in `test_repo_static.py`. Live `test_pgedge.sh` (`11/0/6`, PG `19.0`/`spock 5.0.15`), `test_citus.sh` (`9/0`, PG `19.0`/`Citus 15.0.0`), PG 18 smokes (`18-spock5-minimal` PG `18.7`/`5.0.15`, `15.0.0-pg18` PG `18.7`/`15.0.0`), and `make test-config` pass.

### RCA-180 -- CRDB `v26.4` `crdb_internal` (`42501`), YB PG 15 Ceiling & YT `1.21.23` PG 18.7 (`#1175`)
- **Date / Action**: `2026-12-24` (`ACT-410` / `#1175`) | **Root Cause**: `cockroach:latest-v26.4` (`v26.4.3`) restricts `crdb_internal.gossip_nodes` (`42501`); `yugabyte:2026.1.3.3-b3` stays on PG 15 YSQL (`15.12-YB-2026.1.3.3-b0`); `dbinvent/yt:1.21.23` ships PG `18.7` (`yt_cluster 1.21`) with no PG 19 image upstream.
- **Fix / Test**: Added `SET allow_unsafe_internals = true;` (`setup_cockroach.sh`, `test_cockroach.sh`, `pkg/dbclient/postgres.go`), updated Compose/catalog/matrix tags and tests; live `test_cockroach` (`10/0`), `test_yugabyte` (`9/0`), `test_yt_cluster` (`13/0/5`), `make test-config`, `go test -race`, and `unittest` pass.

### RCA-181 -- Bucardo 5.6.0 PG 19 `escape_string_warning` & Patroni/PgPool Probes (`#1177`)
- **Date / Action**: `2026-12-24` (`ACT-411` / `#1177`) | **Root Cause**: `bucardo install` fails on `postgres:19` at `bucardo.schema:41` (`unrecognized configuration parameter "escape_string_warning"`); works on `postgres:18` (`/var/lib/postgresql`). `test_patroni.sh` host `curl https://127.0.0.1:7000/` returned `000` in WSL2 NAT.
- **Fix / Test**: Upgraded `bucardo` to PG 18 (`7/0/7`) & `patroni` to PG 19 + `5.0.0` (`14/0` via `node1 curl` fallback; PG 18 OK); probed `pgpool2 4.7.4` (`25/0` PG 19; PG 18 pkg OK) for follow-up `<15K` PR.

### RCA-182 -- Stale `pgpool/pgpool:4.4.3` Image & Non-Root TLS Key Prep (`#1177`)
- **Date / Action**: `2026-12-24` (`ACT-412` / `#1177`) | **Root Cause**: Upstream `pgpool/pgpool:4.4.3` is unmaintained since 2023 and lacks `PG 19` SCRAM/client parity; mounting `:ro` host `0600` TLS keys directly into `/var/lib/pgpool/ssl` blocks non-root `postgres` UID reads.
- **Fix / Test**: Added `scripts/pgpool/Dockerfile` (`debian:trixie-slim` + PGDG `pgpool2` `4.7.4` + `postgresql-client-19`) and `scripts/pgpool/entrypoint.sh` (`PGPOOL_PARAMS_*` mapper + `/tmp/ssl-src` copy/chown `0600` + `gosu postgres`), alongside `patroni.go` / `test_pg_extended_matrix.sh` cleanup (`make test-config`, `go test ./...`, `unittest` pass).

### RCA-183 -- PgPool-II `PGDATA` Shift (`PG 19`), `switchoverPgPool` & WSL2 Stats (`#1177`)
- **Date / Action**: `2026-12-24` (`ACT-414` / `#1177`) | **Root Cause**: `postgres:19` uses `/var/lib/postgresql/19/docker` (`:/var/lib/postgresql`), breaking `setup_replication.sh` and `switchoverPgPool` (`/var/lib/postgresql/data`, `postgres:17`); `test_pgpool.sh` `curl localhost:8406/stats` returned `000` in WSL2 NAT.
- **Fix / Test**: Switched Compose, `setup_replication.sh`, `engine_exec.go` (`switchoverPgPool` PG 19/17 fallback), `catalog_admin_test.go`, `test_repo_static.py`, and `test_pgpool.sh` (`/dev/tcp` fallback); `test_pgpool.sh` (`25/0`), `postgresql-18-pgpool2 4.7.4`, `go test`, `unittest` pass.

### RCA-184 -- PG 19.0 `io_workers` Removal, `effective_wal_level`, `WAIT FOR LSN` & `REPACK` TX Guard (`#1183`)
- **Date / Action**: `2026-12-24` (`ACT-416` / `#1183`) | **Root Cause**: `postgres:19` replaced `io_workers` with `io_min_workers`/`io_max_workers`, rejects `REPACK (CONCURRENTLY)` inside multi-statement TX blocks, exposes dynamic logical decoding via `effective_wal_level`, and adds `WAIT FOR LSN`.
- **Fix / Test**: Configured `io_min_workers`/`io_max_workers`, added `test_pg19_streaming.sh` (`22/0/5`) + `test_repo_static.py` PG 19 guards; `make test-config`, `go test`, `unittest` pass.

### RCA-185 -- PG 19.0 Logical Sequence Sync (`FOR ALL SEQUENCES` / `REFRESH SEQUENCES`) & Non-TX Guard (`#1187`)
- **Date / Action**: `2026-12-24` (`ACT-417` / `#1187`) | **Root Cause**: PG 19 adds `FOR ALL SEQUENCES` (`puballsequences`) and `ALTER SUBSCRIPTION ... REFRESH SEQUENCES` plus `sync_seq_error_count`/`confl_update_deleted` in `pg_stat_subscription_stats`, syncing sequences on initial subscription creation and explicit `REFRESH SEQUENCES` (must run outside TX blocks) rather than per WAL increment (`is_called` outputs `true`/`false` in `psql`).
- **Fix / Test**: Added `tests/test_pg19_logical.sh` (`23/0/7`) verifying `FOR ALL SEQUENCES`, `REFRESH SEQUENCES`, `origin=none`, `substream=p`, `verify-ca` TLS, `L1-L8`, and `T11-T18`.

### RCA-186 -- PG 19.0 Bidirectional `FOR ALL SEQUENCES` & Conflict Counters (`#1191`)
- **Date / Action**: `2026-12-24` (`ACT-418` / `#1191`) | **Root Cause**: PG 19.0 permits `FOR ALL SEQUENCES` (`puballsequences=t`) and `REFRESH SEQUENCES` on bidirectional meshes, but sync is snapshot-only; active-active writes still need `INCREMENT BY 2` or `uuidv7()`.
- **Fix / Test**: Added `tests/test_pg19_birep.sh` (`21/0/9`: `uuidv7()`, `FOR ALL SEQUENCES`/`REFRESH SEQUENCES`, `pg_stat_subscription_stats`, `verify-ca`, HAProxy RR, `L1-L8`, `T11-T18`).

### RCA-187 -- `lim_uq` (#1228)
- `2026-12-24` (`ACT-437`): DDL on `n1` only; use `_dtable`.

### RCA-188 -- YT `55409` (#1228)
- `2026-12-24` (`ACT-437`): `branches` `55409`; `YT_RETRY_PY` + fallback.

### RCA-189 -- CockroachDB `v26.4.3` `pgbench -i` `COPY WITH (FREEZE ON)` Failure (`#1230`)
- `2026-12-24` (`ACT-438`): `pgbench 17.11 -i -I g` emits `COPY ... WITH (FREEZE ON)`, which CockroachDB `v26.4.3` rejects; `init_ds` now routes `cockroach*` to batched SQL `generate_series` inserts (`//` integer division) + `ANALYZE` via `_sql_seed`.

### RCA-190 -- `pg-birep` `run_sb` Missing Peer Schema Sync (`#1230`)
- `2026-12-24` (`ACT-438`): `run_sb` in `bench_pg_multimaster.sh` created `sbtest1..4` on `node1` only while `pub_birep` publishes `FOR ALL TABLES`, stalling `node2` apply worker and `reset_ds`; extended `run_sb(..., hs=None)` to sync `sbtest*` via `pg_dump -s`, refresh subscriptions, and `wait_wal_replay` + `drop_sb_sub` after cleanup.

### RCA-191 -- PG 18/19 Limits PACELC, `L1`/`T18`, `io_workers`, and Conflict Stats (`#1232`)
- `2026-12-25` (`ACT-439`): Fixed `AP / PA+EL`, `pg19-birep` `L1` (`EXPECTED_LIMITATION` — `REFRESH SEQUENCES` is snapshot-only), `log_uni` `L1`/`T18` labeling, and PG 19 `io_min_workers`/`io_max_workers`; post-conflict `probe_sub_stats` follows in PR 2.

### RCA-192 -- `pg{18,19}_conflict_stats` (`#1232`)
- `2026-12-25` (`ACT-440`): Post-`T12` `probe_sub_stats` (4-tuple, baseline poll, `DISABLE`/`ENABLE`, `FAIL`).

### RCA-193 -- YugabyteDB HAProxy `pgsql-check` Rejected by YSQL TLS (`#1235`)
- `2026-12-25` (`ACT-441`): `docker-compose-yugabyte.yml` enables `use_client_to_server_encryption=true`, rejecting plaintext `option pgsql-check` (`FATAL 28000: no encryption`) and raw `check-ssl` (`UNEXPECTED_EOF_WHILE_READING`); switched `conf/haproxy/yugabyte.cfg` to HTTP `port 9000` `GET /api/v1/health-check` (`200`).

### RCA-194 -- MkDocs `CHANGELOG/` Collapsed Release Blocks & Stripped Inline Tokens (`#1239`)
- **Date / Linked Action**: `2026-12-28` (`ACT-443`)
- **Observed Symptom**: `https://multi-db-docker-env.lightpath.fr/v2.8.0/CHANGELOG/` rendered each release and bullet list inside one `<p>` tag with zero `<h2>`/`<ul>`, turned `galera-*/repli-*` into `<em>/repli-</em>`, and stripped `<id>`/`<env>` tokens.
- **Root Cause Analysis**: `on_files()` in `scripts/mkdocs_hooks.py` prepended only `# Changelog\n\n` to raw `Changelog` lines without Markdown headings, blank lines before lists, or escaping plain-text `*` and `<placeholder>` tokens outside backticks.
- **Applied Change / Fix**: Added `_escape_changelog_inline()` (reusing `_code_end`) and `format_changelog_markdown()` in `scripts/mkdocs_hooks.py`, leaving root `Changelog` intact for `scripts/release_notes.py`; `scripts/build_versioned_docs.py` overlays the hook across all tag snapshots.
- **Result & Non-Regression Test**: Verified by `test_format_changelog_markdown` and `test_live_versioned_mkdocs_e2e` across `main`, `v2.6.4`, and `v2.3.0`.

### RCA-195 -- Apply Worker Empty `search_path` in Triggers (`#1241`)
- `2026-12-28` (`ACT-444`): Apply workers run with `search_path=''`, hitting `42P01` on unqualified trigger tables; qualified `public.specobj_*` in `03_triggers.sql`.

### RCA-196 -- PG 17 vs 18/19 Conflict Log & `psql` Booleans (`#1241`)
- `2026-12-28` (`ACT-444`): PG 18/19 log `conflict=insert_exists` (vs PG 17 `duplicate key`), and `|| bool` renders `true`/`false`; updated `01`/`04` assertions.

### RCA-197 -- PG 17 Generated-Col `42601`, Matview `22023`, and `TRUNCATE` Sync (`#1243`)
- `2026-12-28` (`ACT-445`): PG 17 raises `42601` (not `22023`/`0A000`) for `publish_generated_columns`/`VIRTUAL`, `ADD TABLE specobj_mv` raises `22023` (not `42809`), and `06_truncate` seeds row `2` before `TRUNCATE` error recovery.

### RCA-198 -- Visible `Diátaxis` Leak via `mkdocs.yml` H1 Sidebar Title & FR Secondary TOC Audit (`#1247`)
- `2026-12-30` (`ACT-447`): `mkdocs.yml:94` omits a custom nav label for `adr-002-diataxis-versioned-mkdocs.md`, deriving the sidebar title from its H1; rephrased the H1, portal cards, and `README*.md` prose while keeping filenames/URLs intact, and verified FR `.md-sidebar--secondary` renders (`3..6` TOC links) on FR content pages.

## 2. Technical Dead-Ends & Abandoned Leads (`IMP`)

### IMP-001 — Monolithic Pull Requests Exceeding 15,000 Diff Characters
- **Why It Is a Dead-End**: Automated review bots (Sourcery AI) and CI review gates reject or fail on oversized PRs (`> 15,000` diff characters).
- **Adopted Decision**: Enforce strict `< 15,000` diff character limit (`git diff main...HEAD | wc -c`) via sequential atomic Pull Requests.

### IMP-002 — Hardcoding Credentials and Personal Access Tokens in Scripts
- **Why It Is a Dead-End**: Embedding credentials in compose files or scripts (e.g. `scripts/fix_issue.sh`) triggers security alerts (Sourcery AI PR #24-#26) and risks credential leakage.
- **Adopted Decision**: All credentials must be sourced from `.env` or explicit environment variables (`GITHUB_TOKEN`, `DB_ROOT_PASSWORD`).

### IMP-003 — Permissive File Permissions on SSL/TLS Certificates (`chmod 666` / `777`)
- **Why It Is a Dead-End**: Permissive private key permissions violate database security requirements (PostgreSQL refuses keys with loose permissions).
- **Adopted Decision**: Restrict TLS private key permissions strictly to `600` and directories to `755`.

### IMP-004 — Unpinned Container Image Tags (`:latest`)
- **Why It Is a Dead-End**: Using `:latest` tags makes deployments non-deterministic and can introduce breaking upstream changes silently.
- **Adopted Decision**: Pin all image tags explicitly (e.g. `pgpool/pgpool:4.6`).

### IMP-005 — Running Container Supervisors as Root User
- **Why It Is a Dead-End**: Root process execution inside containers violates container security standards (Sourcery AI PR #53 alert).
- **Adopted Decision**: Configure unprivileged user execution (`postgres`, `mysql`) in supervisor configuration files.

### IMP-006 — External OpenSSL Subprocess Invocation in Golang Architecture
- **Why It Is a Dead-End**: Invoking `openssl` via shell scripts or Go `os/exec` introduces external binary dependencies, cross-platform pathing issues on Windows, and error-masking risks.
- **Adopted Decision**: Utilize native Go `crypto/x509`, `crypto/rsa`, and `encoding/pem` in `pkg/pki` for all CA and SAN certificate generation with programmatic file mode `0600`.

### IMP-007 — Docker Go SDK Dependency Overhead
- **Why It Is a Dead-End**: Importing `github.com/docker/docker/client` introduces massive transitive dependency trees (>25MB overhead, moby conflicts).
- **Adopted Decision**: Wrap `docker` CLI via standard library `os/exec` abstraction (`CommandRunner` interface) allowing hermetic unit testing without live daemons.

### IMP-008 — Direct Modification of `.github/workflows/*.yml` via OAuth Token Without `workflow` Scope
- **Why It Is a Dead-End**: GitHub rejects pushes modifying `.github/workflows/ci.yml` when authenticated via an OAuth App token lacking the `workflow` scope.
- **Adopted Decision**: Wire new CI test suites (`make test-go`, `python3 -m unittest`) directly into the `Makefile` targets (`make test-config`, `make check-ssl-all`) already invoked by `.github/workflows/ci.yml`.

### IMP-009 — Uncoordinated `SERIAL` & LWW for Non-Commutative Balance Increments (`balance = balance + delta`)
- **Why It Is a Dead-End**: Live Suite D hot-row contention proved async LWW loses or diverges balances (`pg-birep` `-71,063` diverged, `pgedge` LWW `-278,698`, `bucardo` `-531,620`).
- **Adopted Decision**: Require `spock.delta_apply` (`log_old_value=true`, achieving `0` drift at `1,837.64 TPS`) or `40001`-retried consensus engines (`yugabyte`, `cockroach`, `citus`).

### IMP-010 -- Promoting a `pg-logical` Subscriber Without `setval()` or Relying on Co-Located Bucardo Metadata for HA
- **Why It Is a Dead-End**: `T18` proved native logical subscribers leave sequences at `1|false` (`SQLSTATE 23505` on first post-failover insert), while `T16` proved `SIGKILL` on the Bucardo metadata-hosting node drops synchronization of peer writes made during the outage (`20/21`).
- **Adopted Decision**: Use physical streaming (`pg-streaming` / `patroni`) or Raft consensus (`yugabyte` / `cockroach`) for transparent HA failover, or enforce scripted `setval()` promotion runbooks for logical replicas.

### IMP-011 -- Image-Baked SSH Host Keys, `privileged: true` Lab Containers & Per-Version Mongo Setup Copies
- **Why It Is a Dead-End**: Baking `ssh-keygen -A` into `Dockerfile` distributes identical private host keys to every image consumer; `privileged: true` over-grants host capabilities to MariaDB containers; duplicating `setup_rs.sh` into `setup_rs_mongo8.sh` caused drift.
- **Adopted Decision**: Generate SSH host keys lazily at container startup (`scripts/start_mariadb.sh`), drop `privileged: true`, and parameterize `conf/mongo-rs/setup_rs.sh` via `MONGO_NODES` (PR `#243`).

### IMP-012 -- Enabling `io_method=io_uring` via Unconfined Docker Seccomp or Relying on PG 18 `FOR ALL SEQUENCES`
- **Why It Is a Dead-End**: Disabling Docker seccomp to expose `io_uring` weakens container isolation (`RCA-065`), and `FOR ALL SEQUENCES` raises `SQLSTATE 42601` in PG 18.6 (`RCA-066`).
- **Adopted Decision**: Use PG 18's default `io_method=worker` under standard seccomp and use native `uuidv7()` or stepped sequences for active-active logical schemas until PG 19 ships logical sequence sync.

### IMP-013 -- Retaining End-of-Life Database and Proxy Images in Active Stacks
- **Why It Is a Dead-End**: Keeping EOL images (`mysql:5.7` EOL 2023-10-31, `mysql:8.0` EOL 2026-04-30, `mysql:9.6` EOL 2026-04-21, `mariadb:10.6` EOL 2026-07-06, `percona/percona-server:8.0` EOL 2026-04-30, `traefik:v2.11` EOL 2026-09-07, `haproxy:2.9-alpine` EOL 2025-03-21) exposes lab users to unpatched CVEs and obsolete configuration patterns.
- **Adopted Decision**: Removed all 7 EOL images from Compose stacks and `interactive_runner.py`, replaced legacy `Makefile` targets with explicit EOL notices + recommended replacements (`exit 1`), documented official EOL dates in EN/FR matrices (PR `#278`, `#281`), and enforced non-regression via `test_no_eol_images_and_pg18_volume_mount` (PR `#283`).

### IMP-014 -- Treating YT Cluster Default Mode as High-Throughput Async or Relying on `SAVEPOINT` Rollbacks
- **Why It Is a Dead-End**: Default `cc=half` sync-2PC caps write throughput near `20.6`–`67.8 TPS` (`86 rows/s` bulk), and `SAVEPOINT` rollbacks over writes fail at `COMMIT` (`SQLSTATE 0A000`).
- **Adopted Decision**: Benchmark both default `cc=half` and async `cc=nodes>=0` explicitly in `scripts/bench_yt_runner.sh` and avoid write-containing `SAVEPOINT`s in YT Cluster workloads.

---

### IMP-015 -- Retaining Python `interactive_runner.py` / `mysql_docker.py` as Primary Entry Points
- **Why It Is a Dead-End**: Dual Python/Go/Makefile paths caused engine drift, missing Windows parity, and duplicated environment lists.
- **Adopted Decision**: Consolidate all operations under `./mdb` (`mdb.cmd` on Windows) and `pkg/catalog`, keeping `Makefile` targets as thin compatibility wrappers and printing deprecation notices in Python runners (`#332`).

### IMP-016 -- Disabling `fsync`/`full_page_writes`, Adding `io_method` on PG 17, or Overriding YT `shared_preload_libraries`
- **Why It Is a Dead-End**: Disabling `fsync`/`full_page_writes` compromises durability (`RPO=0`); `io_method`/`io_workers` fails to boot on PostgreSQL 17; passing `-c shared_preload_libraries=...` on the YT Compose CLI erases `yt_cluster` from `conf.d/yt.conf`.
- **Adopted Decision**: Keep `fsync=on` and `full_page_writes=on` across all 13 PG Compose stacks, restrict `io_method`/`io_workers` strictly to PG 18 and YT Compose files (enforced by static test), and inject YT tuning via `YT_MAX_PREPARED=300` + PostgreSQL GUCs without `-c shared_preload_libraries`.

### IMP-017 -- Relying on External Pre-Built Patroni RHEL 8 Images Without In-Repo Dockerfiles
- **Why It Is a Dead-End**: `docker-compose-patroni.yml` referenced `patroni-rhel8-{etcd,postgresql,haproxy}:latest` with no local build definitions, leaving Patroni the lone skipped topology (30/31) in live E2E suites.
- **Adopted Decision**: Replaced external image reliance with pinned, non-root in-repo Dockerfiles (`scripts/patroni/Dockerfile.{etcd,postgresql,haproxy}`), secret-free `conf/patroni.yml`, Compose `build:` + `service_healthy` ordering, `pkg/topology/patroni.go` auto-build, and unified `mdb images` orchestration (`#396`–`#405`), closing the 31/31 E2E gap.

---

## 3. Current Approximations & Simplifying Assumptions (`APP`)

### APP-001 — Standard Default Passwords for Isolated Laboratory Testing
- **Target Files**: `.env`, `docker-compose*.yml`
- **Nature & Justification**: Local development and PoC tests use standard passwords (`DB_ROOT_PASSWORD=votre_mot_de_passe_super_secret`) for reproducibility.
- **Removal Condition**: Production deployments must inject strong, dynamically generated secrets from a secrets manager (Vault, AWS Secrets Manager, etc.).

### APP-002 — Single-Port Routing via Traefik Reverse Proxy (`3306` / `5432`)
- **Target Files**: `docker-compose.yml`, Traefik configuration
- **Nature & Justification**: Traefik routes port `3306` to the currently active database service for transparent client switching. Only one active MySQL/MariaDB service should bind to port 3306 at a given time.
- **Removal Condition**: Dedicated port ranges used when multiple disparate topologies must run concurrently.

### APP-003 — Standalone Engine & Topology Baseline Verification (2026-08-01)
- **Target Files**: `tests/test_*.sh`, `Makefile`
- **Nature & Justification**: Baseline verified across standalone MySQL (9.6.0, 8.4.8, 8.0.45), MariaDB (11.8.6, 11.4.10, 10.11.16, 10.6.25), Percona (8.0.44), PostgreSQL (17.8, 16.12, 15.16), and all 6 HA topologies (Galera, Replication, Patroni, PgPool-II, InnoDB Cluster, MongoDB RS).
- **Removal Condition**: Continuous CI execution across all standalone versions.

### APP-004 — In-Memory Self-Signed x509 PKI Engine for Laboratory Isolation
- **Target Files**: `pkg/pki/cert.go`, `cmd/mdb/main.go`
- **Nature & Justification**: Hermetic self-signed CA and SAN leaf certificates using Go `crypto/x509` and RSA 2048 without external OpenSSL or public CAs.
- **Removal Condition**: Production deployments using external corporate CA or ACME automation.

### APP-005 — Hermetic CommandRunner Interface for Docker Testing
- **Target Files**: `pkg/docker/client.go`, `pkg/docker/docker_test.go`
- **Nature & Justification**: In-memory `MockCommandRunner` allows unit tests to execute hermetically without requiring a live Docker daemon.
- **Removal Condition**: Live integration tests run against real containers in Phase 3.

### APP-006 — CommandExecutor Pattern for Database Health Drivers
- **Target Files**: `pkg/dbclient/dbclient.go`, `pkg/dbclient/dbclient_test.go`
- **Nature & Justification**: Verification runs via `CommandExecutor` container exec abstraction or TCP ping to maintain zero external SDK bloat.
- **Removal Condition**: Native database drivers adopted if direct connection pooling becomes necessary in production.

### APP-007 — Pure Go Embedded HTML Reporting via Standard Library embed.FS
- **Target Files**: `pkg/report/report.go`, `pkg/report/templates/report.html`
- **Nature & Justification**: Standalone HTML reporting bundles styles and layout into Go binary via `embed.FS` without external node/npm build chains or remote CDN script loading for offline lab reproducibility.
- **Removal Condition**: Standalone SPA front-end if interactive web UI is requested in future phases.

### APP-008 (APP-010) — Static SSH Port Mapping Scheme Across Clustered Topologies
- **Target Files**: `docker-compose-galera.yml`, `scripts/gen_profiles.sh`, `documentation/architecture.md`
- **Nature & Justification**: Clustered topologies assign static host port ranges for node SSH access (Replication: 23001-23003; Galera: 24001-24003) to enable direct container inspection and debugging without collision.
- **Removal Condition**: Dynamic port allocation via SDN or container orchestrator (Kubernetes/Nomad) when deploying in production.

### APP-009 — Sourced Test Library Exemption from Standalone Strict Mode Assertion
- **Target Files**: `tests/lib/common.sh`, `tests/test_project_governance_rules.py`
- **Nature & Justification**: `tests/lib/common.sh` is a sourced helper library that initializes environment, assertions, and reporting functions across test suites. While it sets `set -euo pipefail` at line 5, it is explicitly exempted from standalone script execution requirements.
- **Removal Condition**: Maintained permanently as an explicit architectural design pattern for sourced bash libraries.

### APP-010 — English Localization for Patroni and MariaDB Startup Scripts
- **Target Files**: `scripts/patroni/entrypoint_etcd.sh`, `scripts/patroni/entrypoint_node.sh`, `scripts/patroni/generate_certs.sh`, `scripts/start_mariadb.sh`
- **Nature & Justification**: Standardized comments and startup status logs to English across Patroni cluster orchestrators and MariaDB entrypoint scripts, removing legacy French comments and echo statements.
- **Removal Condition**: Permanent governance requirement for repository standardization.

### APP-011 — English Localization for Galera and Replication Test Reports
- **Target Files**: `tests/test_galera.sh`, `tests/test_repli.sh`, `tests/test_lb_galera.sh`
- **Nature & Justification**: Standardized Markdown table headers, HTML summary cards, and visual architecture diagram labels to English across Galera, Replication, and Load Balancer test suites, replacing legacy French phrases ("Nature du Test", "Résultat Réel", "Attendu", "Statut").
- **Removal Condition**: Permanent governance requirement for repository standardization.

### APP-012 — Automated Verification of English Localization across All Shell Scripts
- **Target Files**: `tests/test_haproxy_galera.sh`, `tests/test_project_governance_rules.py`
- **Nature & Justification**: Standardized HAProxy Galera test script and HTML reporting into English, and implemented permanent automated unit test `test_no_french_table_headers_remain` to mechanically guarantee that no legacy French strings ("Nature du Test", "Résultat Réel", "Génération de l'autorité") are introduced in `scripts/` or `tests/`.
- **Removal Condition**: Permanent governance rule enforcing English-only engineering standards.

### APP-013 — Comprehensive Automated Detection of Residual French Strings
- **Target Files**: `tests/test_project_governance_rules.py`, all `scripts/**/*.sh`, `tests/**/*.sh`
- **Nature & Justification**: Expanded `test_no_french_table_headers_remain` with dual scanning (French accented character set `[éèêëàâçîïôûù...]` and word-bounded regex covering all known French UI, log, and comment patterns).
- **Removal Condition**: Permanent governance rule enforcing English-only repository policy.

### APP-014 — Documentation Parity and Port Reconciliation (Milestone 3 PR 1)
- **Target Files**: `documentation/architecture.md`, `documentation/supported_products.md`, `documentation/supported_products_fr.md`, `documentation/makefile.md`, `documentation/INDEX.md`
- **Nature & Justification**: Reconciled historical documentation drifts against actual Compose port mappings (Galera Node 1 SSH 24001, Replication 3411-3413) and synchronized `makefile.md` to document all HA cluster targets (Patroni, PgPool-II, InnoDB Cluster, MongoDB), Go CLI commands, MySQLTuner targets, and E2E verification suites while removing phantom `pgpass`/`pgclient` targets and duplicate `make start`.
- **Removal Condition**: Permanent documentation baseline aligned with current repository capabilities.

### APP-015 — Go CLI and Automation Scripts Reference (Milestone 3 PR 2)
- **Target Files**: `README.md`, `documentation/scripts.md`
- **Nature & Justification**: Added comprehensive documentation for the Go `mdb` CLI orchestrator (v2.0) commands (`version`, `config`, `topologies`, `up`, `down`, `status`, `test`, `bench`, `pki`, `report`), automation utilities (`gen_pki.sh`, `run_mysqltuner.sh`, `aggregate_reports.sh`), and integrated living governance registers (`docs/ACTION_LOGBOOK.md`, `docs/RCA_REGISTER.md`) into `README.md`.
- **Removal Condition**: Permanent documentation baseline for v2.0 orchestrator and scripts.

### APP-016 — Makefile and Configuration Governance Scanning & Build-Time Injection
- **Target Files**: `Makefile`, `cmd/mdb/main.go`, `tests/test_project_governance_rules.py`
- **Nature & Justification**: Standardized Patroni lifecycle echo statements to English in `Makefile`, implemented automated governance test scanning `Makefile` and `conf/` for French strings, and added compile-time `-X main.version=...` injection in `make build-go` with synchronized fallback in `cmd/mdb/main.go` verified by automated unit tests.
- **Removal Condition**: Permanent governance rule enforcing English localization and version integrity.

### APP-017 — Mongo 8 TLS Fallback & Dedicated PKI
- **Target Files**: `conf/mongo-rs/setup_rs.sh` (unified from `setup_rs_mongo8.sh` in PR `#243`), `docker-compose-mongo8-rs.yml`
- **Nature & Justification**: Added cert mounts and 3-tier fallback in setup.
- **Removal Condition**: Permanent pattern for lab/CI connection resilience.

### APP-018 — Patroni HAProxy Client TLS Termination & TCP Passthrough
- **Target Files**: `docker-compose-patroni.yml`, `conf/haproxy-patroni.cfg`, `documentation/patroni_cluster.md`
- **Nature & Justification**: Mutual TLS (`verify required`) is active across etcd (`:2379`), Patroni REST API (`:8008`), HAProxy stats (`:7000` HTTPS), and PostgreSQL (`hostssl`); HAProxy TCP frontends (`5000`/`5001`) forward PostgreSQL TLS connections to backend nodes without separate PgBouncer deployment.
- **Removal Condition**: Add dedicated PgBouncer service or HAProxy TLS termination if required in production.

### APP-019 — Single-Host `tc netem 25ms` WAN Approximation & `PG_SCALE=2` Lab Scaling
- **Target Files**: `scripts/bench_pg_multimaster.sh`, `scripts/bench_pg_lib.py`
- **Nature & Justification**: Sequential execution on a single 20-vCPU / 16.4 GiB host at `PG_SCALE=2` with `tc netem 25ms` models symmetric WAN RTT without hardware multi-region NIC contention.
- **Removal Condition**: Re-run Suites A–F across dedicated multi-AZ VMs at higher scale factors (`PG_SCALE >= 50`).

### APP-020 -- V2 Extended Matrix (`T11`-`T18`) & V2 Sweep Single-Host Laboratory Execution
- **Target Files**: `scripts/test_pg_extended_matrix.sh`, `scripts/test_pg_extended_lib.py`, `scripts/bench_pg_v2_runner.sh`, `scripts/bench_pg_v2_lib.py`
- **Nature & Justification**: `T11`-`T18` probes, concurrency sweep (`G_conc_c1..c32`), extended sysbench (`E2`-`E4`), append-only inserts (`H`), and WAN sweep (`10/25/50ms` via `tc netem`) execute sequentially on one Docker host for clean cross-engine isolation.
- **Removal Condition**: Re-execute V2 sweeps across dedicated multi-node VMs with physical inter-AZ RTT and NVMe storage.

### APP-021 -- Stdlib Regex Compose Fallback in Bare CI & Dry-Run Release Dispatch Default
- **Target Files**: `tests/test_repo_static.py`, `.github/workflows/release.yml`
- **Nature & Justification**: When `PyYAML` is absent on bare CI runners, `test_repo_static.py` falls back to stdlib regex checks (`services:` + `image:`/`build:`) to keep zero-dependency CI fast; manual `workflow_dispatch` defaults to dry-run (`publish=false`) to prevent accidental releases.
- **Removal Condition**: Install `PyYAML` in CI if deep schema linting is added; keep dry-run default permanently.

### APP-022 -- Single-Host PG 18.6 Sequential Benchmark Execution (`PG_SCALE=2`, `io_method=worker`)
- **Target Files**: `scripts/bench_pg18_runner.sh`, `scripts/bench_pg18_lib.py`
- **Nature & Justification**: PG 18.6 benchmarks (87 rows across 5 topologies) execute sequentially on one Docker host with `PG_SCALE=2`, default `io_method=worker`, `data_checksums=on`, and `tc netem` WAN emulation for controlled PG 17 vs PG 18 comparison.
- **TLS Baseline Invalidation Update (2026-12-08, `#1125`–`#1147`)**: Enabling TLS encryption across all 14 previously plaintext stacks (standalone PG 15–18 + 13 PG/distributed SQL clusters, including `pg18-streaming`, `pg18-logical`, and `pg18-birep`) invalidates prior plaintext PG 17 / PG 18 benchmark baselines until re-measured with TLS active.
- **Removal Condition**: Re-run on dedicated multi-node bare-metal/VM hosts with NVMe and Linux kernel `io_uring` enabled.

### APP-023 -- Retaining Supported `mariadb:11.8` in `Dockerfile` and `postgres:17` in Patroni/PgPool/Citus/pgEdge
- **Target Files**: `Dockerfile`, `docker-compose-patroni.yml`, `docker-compose-pgpool.yml`, `docker-compose-citus.yml`, `docker-compose-pgedge.yml`
- **Nature & Justification**: `mariadb:11.8` (EOL 2028-06-04) and `postgres:17` (EOL 2029-11-08) remain actively supported upstream, so upgrading Galera/Repli base image to `mariadb:12.3` or migrating PG 17 clusters to PG 18 (requiring PgPool-II 4.7) was deferred to avoid unverified live-cluster regressions.
- **Removal Condition**: Upgrade once live E2E cluster tests for `mariadb:12.3` Galera/Repli and PG 18 Citus/pgEdge/PgPool-II 4.7 are verified.

### APP-024 -- Single-Host YT Cluster 1.21.3 Sequential PoC (`dbinvent/yt:1.21.3`, `PG_SCALE=2`)
- **Target Files**: `docker-compose-yt-cluster.yml`, `scripts/bench_yt_runner.sh`, `tests/test_yt_cluster.sh`
- **Nature & Justification**: Evaluates the official prebuilt `dbinvent/yt:1.21.3` (PolyForm Noncommercial / Commercial `ytserv` + MIT `yt_cluster` core) on a single Docker host at `PG_SCALE=2` with `tc netem` WAN emulation and ephemeral lab credentials.
- **Removal Condition**: Re-evaluate on multi-host VMs with production licensing and persistent secret management if deployed beyond PoC evaluation.

---

### APP-025 -- Unset `.env` `DB_ROOT_PASSWORD` Laboratory Fallback (`rootpass`)
- **Target Files**: `Makefile`, `cmd/mdb/`, `pkg/docker/`
- **Nature & Justification**: Falls back to `rootpass` with an explicit warning when `.env` omits `DB_ROOT_PASSWORD`, preventing first-run setup errors in local labs.
- **Removal Condition**: Enforce mandatory secret injection (`.env` / Vault / KeePass) for any shared or non-lab deployment.

---

### APP-026 -- YT Cluster 1.21.3 License Split & Jepsen 1.20.1 `cursor-stability` Caveat
- **Target Files**: `documentation/pg_multimaster.md`, `documentation/pg_multimaster_fr.md`, `documentation/supported_products.md`, `documentation/supported_products_fr.md`
- **Nature & Justification**: `dbinvent/yt:1.21.3` bundles MIT-licensed `yt_cluster` (`DBinvent/yt-cluster-lite`, single-DB leaf rejecting `0A000` on additional DBs) with PolyForm Noncommercial 1.0.0 / Commercial `ytserv` + `ytctl`; Jepsen passed 49/49 nemesis tests under `1.20.1` (`2` of `51` skipped: `cursor-stability` unsupported on `1.20.1`, added in `1.21.0`).
- **Removal Condition**: Re-verify license terms and full-51 `1.21.x` Jepsen results prior to commercial or multi-database adoption.

---

### APP-027 -- Local Windows `go test -race` Requires CGO `gcc` Toolchain
- **Target Files**: `AGENTS.md`, `.github/workflows/`
- **Nature & Justification**: Native Windows hosts run `go test ./...` without `-race` when `gcc` is absent; full `-race` verification executes on Linux CI (`test-and-validate`) and WSL.
- **Removal Condition**: Install MSYS2/mingw64 `gcc` if local Windows `-race` execution is required.

### APP-028 -- Sequential 1-Stack-at-a-Time `PG_SCALE=20` Cap (`15 GiB` Host RAM) & Static Mocked Coverage
- **Target Files**: `docker-compose-{citus,yugabyte,cockroach}.yml`, `scripts/bench_pg_optimized_runner.sh`
- **Nature & Justification**: Host RAM (`15 GiB` total) permits running only one distributed cluster stack at a time (`citus` `2048m` x3, `yugabyte`/`cockroach` `3072m` x3); full 18-topology `PG_SCALE=20` matrix generation (`318` rows) is left to on-demand `make bench-pg-optimized`, while CI verifies `pg18-standalone` live smoke semantics plus deterministic unit mocks.
- **TLS Baseline Invalidation Update (2026-12-08, `#1125`–`#1147`)**: Enabling TLS across all 14 previously plaintext stacks (standalone PG 15–18 + all 13 PG/distributed SQL clusters: `pg17-baseline`, `pg-streaming`, `pg-logical`, `pg-birep`, `pg18-streaming`, `pg18-logical`, `pg18-birep`, `pgedge`, `bucardo`, `citus`, `cockroach`, `yugabyte`, `yt-cluster`) invalidates prior plaintext PG 17 / PG 18 / distributed SQL `PG_SCALE=20` benchmark baselines until re-measured under TLS.
- **Removal Condition**: Execute `make bench-pg-optimized` on a dedicated `>= 16 GiB` Linux/WSL2 host to populate `reports/benchmark_optimized.csv`.

### APP-029 -- Non-Root `tc` File Capability in `scripts/Dockerfile.bench`
- **Target Files**: `scripts/Dockerfile.bench`
- **Nature & Justification**: `scripts/Dockerfile.bench` runs as unprivileged `USER postgres` and grants `cap_net_admin+ep` solely to `tc` so ephemeral benchmark containers (`--cap-add NET_ADMIN`) can inject WAN `netem` latency without running as `root`.
- **Removal Condition**: Permanent least-privilege pattern for containerized `pgbench`/`sysbench`/`tc netem` benchmarking.

### APP-030 -- Self-Contained 31-Image E2E Architecture, Legacy Patroni Tags & Native Linux Cert Ownership
- **Target Files**: `cmd/mdb/commands_images.go`, `scripts/patroni/Dockerfile.{etcd,postgresql,haproxy}`, `scripts/patroni/generate_certs.sh`
- **Nature & Justification**: All 31 E2E images (`7` custom builds + `24` pinned upstream images) are centrally inventoried and verified by `./mdb images` and 21-compose parity tests; Patroni retains legacy `patroni-rhel8-{etcd,postgresql,haproxy}:latest` tags on pinned Debian/upstream bases (`quay.io/coreos/etcd:v3.5.17`, `postgres:17-bookworm`, `haproxy:lts`) for Compose compatibility. On native Linux hosts (non-drvfs), `generate_certs.sh` `0700`/`0600` host-owned keys may require UID/GID alignment for non-root `etcd`/`postgres`/`haproxy` containers.
- **Removal Condition**: Rename Patroni tags only in a breaking `v3.0` release; align host cert group readability if running rootless on native Linux.

### APP-031 -- Single-File Dead Bot Log Deletion Exceeding 15K Diff Cap (`documentation/sourcery_ai_audit.md`)
- **Target Files**: `documentation/sourcery_ai_audit.md` (deleted via `git rm`)
- **Nature & Justification**: Deleting the unreferenced 6,190-line (-374 KB) historical Sourcery AI dump produces a `-374 KB` patch on a single dead file while adding zero code complexity (`POTENTIAL_ISSUES.md` and `docs/RCA_REGISTER.md` already hold all consolidated findings). Splitting a single `git rm` file deletion into line-chunked PRs adds churn with no review benefit, so this atomic deletion is explicitly exempted from the `< 15,000` char diff cap while keeping added governance lines minimal (`< 1,500` B).
- **Removal Condition**: One-time cleanup complete upon merge of the PR closing Issue `#472`; strict `< 15,000` char diff limit remains enforced on all subsequent PRs.

### APP-032 -- Default Compose Stacks Run Without External KMS or Storage TDE
- **Target Files**: `docker-compose*.yml`, `documentation/tde_encryption.md`, `documentation/tls_setup.md`
- **Nature & Justification**: Active Compose stacks protect transport traffic with local OpenSSL PKI (`make gen-ssl-all`) and mount unencrypted local Docker volumes without an external KMS container (`OpenBao`, `KMIP`, cloud KMS) to preserve single-host lab simplicity and reproducible benchmarks.
- **Removal Condition**: Introduce optional opt-in TDE Compose profiles backed by an ephemeral `OpenBao` or `KMIP` service for MySQL/Percona/MariaDB/MongoDB/PG `pg_tde` testing.

### APP-033 -- IONOS Remote Directory Spelling & `--no-enforce-https` Fallback
- **Target Files**: `.github/workflows/docs-publish.yml`, `scripts/build_versioned_docs.py`
- **Nature & Justification**: IONOS SFTP folder uses `multi-db-docker-env.ligthpath.fr` while public URL is `multi-db-docker-env.lightpath.fr`; `docs-publish.yml` uses `--no-enforce-https` until IONOS TLS is active.
- **Removal Condition**: Automatic HTTPS `301` redirect activates once IONOS vhost/SSL are bound and `docs-publish.yml` re-runs.

### APP-034 -- Dual Versioned EN (`<ver>/`) & FR (`<ver>/fr/`) Output Layout
- **Target Files**: `mkdocs.fr.yml`, `scripts/build_versioned_docs.py`, `tests/test_mkdocs_publishing.py`
- **Nature & Justification**: `build_versioned_docs.py` builds EN at `<ver>/` and FR at `<ver>/fr/` using `mkdocs.fr.yml` (`extra.alternate` links rewritten dynamically from `MDB_DOCS_SITE_URL`), while `test_mkdocs_publishing.py` enforces strict FR/EN CI validation without touching `.github/workflows/*.yml` (`IMP-008`).
- **Removal Condition**: Permanent bilingual static hosting pattern; optionally add `mkdocs.fr.yml` to `docs-*.yml` `paths:` with a `workflow`-scoped token.

---

## 4. Unimplemented Ideas & Future Roadmap (`IDEA`)

### IDEA-001 — ClickHouse and Redis Standalone and Cluster Topologies
- **Priority / Target**: `Medium` · `docker-compose-clickhouse.yml`, `docker-compose-redis.yml`
- **Description**: Add lightweight Compose definitions and Makefile targets for columnar analytics (ClickHouse) and in-memory caching (Redis).

### IDEA-002 — Automated Network Partitioning / Chaos Resilience Tests
- **Priority / Target**: `High` · `tests/test_chaos.sh`
- **Description**: Use Toxiproxy or `tc netem` to simulate network lag and split-brain scenarios in Galera, Patroni, and InnoDB Cluster topologies.

### IDEA-003 — Automated Pre-Commit PR Diff Character Count Gate
- **Priority / Target**: `Medium` · `.githooks/pre-commit`
- **Description**: Git hook rejecting commits that exceed 15,000 diff characters relative to `main` without explicit bypass.

### IDEA-004 — Dynamic Topology Manifest Engine via YAML
- **Priority / Target**: `Low` · `pkg/topology/manifest.go`
- **Description**: Allow user-defined database topologies loaded dynamically from external YAML files without Go recompilation.

### IDEA-005 — Automated Performance Regression Gate via Sysbench Metrics
- **Priority / Target**: `High` · `pkg/bench/sysbench.go`, `cmd/mdb`
- **Description**: Automatically compare parsed sysbench TPS and 95th percentile latency against historical baseline thresholds, failing CI on performance degradation.

### IDEA-006 — Documentation-to-Compose Port and Target Drift Linter *(Resolved — PR `#761`)*
- **Priority / Target**: `Medium` · `tests/test_catalog_makefile_docs_parity.py` (`ACT-199`, `RCA-153`)
- **Description**: Static governance test asserting compose files, strict setup scripts, `Makefile` targets, and EN/FR docs coverage across all 32 active catalog environments. *(Implemented in `tests/test_catalog_makefile_docs_parity.py` via Issue `#754` / PR `#761`.)*

### IDEA-007 — Native Go Verifiers for Multi-Master Topologies in `pkg/dbclient/` *(Resolved — PR `#759`)*
- **Priority / Target**: `Medium` · `pkg/dbclient/postgres.go`, `pkg/dbclient/postgres_topologies_test.go` (`ACT-199`, `RCA-153`)
- **Description**: Extend `NewVerifier()` to inspect `spock.sub_show_status()`, `pg_subscription`, `bucardo status`, `pg_dist_node`, CockroachDB `gossip_nodes`, and YugabyteDB `yb_servers()`. *(Implemented in `pkg/dbclient/postgres.go` with unit tests in `pkg/dbclient/postgres_topologies_test.go` via Issue `#752` / PR `#759`.)*

### IDEA-008 -- Native Go Verifiers for `pg-streaming` and `pg-logical` in `pkg/dbclient/` *(Resolved — PR `#759`)*
- **Priority / Target**: `Medium` | `pkg/dbclient/postgres.go`, `pkg/dbclient/postgres_topologies_test.go` (`ACT-199`, `RCA-153`)
- **Description**: Add dedicated verifier branches inspecting `pg_stat_replication` (`state='streaming'`) for `pg-streaming`/`pg18-streaming` and `pg-logical`/`pg18-logical`. *(Implemented in `pkg/dbclient/postgres.go` via Issue `#752` / PR `#759`.)*

### IDEA-009 -- Scheduled Live Multi-Node Docker E2E Matrix on Self-Hosted CI Runners
- **Priority / Target**: `Medium` | `.github/workflows/ci.yml`
- **Description**: Run live cluster E2E suites (`test_lab.py`, `test_failover.sh`, `make test-all-topologies`) on a scheduled self-hosted runner with Docker daemon capacity so live container paths are verified continuously alongside deterministic unit/static tests.

### IDEA-010 -- PostgreSQL 19 Logical Sequence Sync (`FOR ALL SEQUENCES`) & Unit Tests for `bench_pg18_lib.py` *(Unit Tests Resolved — PR `#766`; PG 19 Stack Pending GA)*
- **Priority / Target**: `Medium` | `tests/test_pg_libs.py` *(done)*, `docker-compose-pg19-*.yml` *(pending GA)*
- **Description**: Deterministic unit tests for `scripts/bench_pg18_lib.py` and `scripts/bench_pg_optimized_lib.py` are implemented in `tests/test_pg_libs.py` (Issue `#757` / PR `#766`, `ACT-199`, `RCA-153`); PostgreSQL 19 `FOR ALL SEQUENCES` / `REFRESH SEQUENCES` stack remains pending upstream GA.

### IDEA-011 -- Dedicated Go Verifier Branch for `yt-cluster` (`yt_info('o')`) *(Resolved — PR `#759`)*
- **Priority / Target**: `Low` | `pkg/dbclient/postgres.go`, `cmd/mdb/main_test.go` (`ACT-199`, `RCA-153`)
- **Description**: Extend `PostgresVerifier` to inspect `SELECT yt_info('o');` directly and report active YT Cluster leader and working node count (`3` expected). *(Implemented via `verifyYTCluster` in `pkg/dbclient/postgres.go` and verified in `cmd/mdb/main_test.go` + `pkg/dbclient/postgres_topologies_test.go` via Issue `#752` / PR `#759`.)*

### IDEA-012 -- Retire Legacy `mysql_docker.py` & `interactive_runner.py` in `v3.0`
- **Priority / Target**: `Medium` | `mysql_docker.py`, `interactive_runner.py`
- **Description**: Remove deprecated Python wrappers once external CI pipelines and course materials fully adopt `./mdb` / `mdb.cmd`.

### IDEA-013 -- Full Parity Matrix Automated Drift Check (`pkg/catalog` vs `Makefile` vs Docs) *(Resolved — PR `#761`)*
- **Priority / Target**: `Low` | `tests/test_catalog_makefile_docs_parity.py` (`ACT-199`, `RCA-153`)
- **Description**: Assert every environment key in `pkg/catalog` has matching `Makefile` wrapper targets and EN/FR documentation coverage. *(Implemented in `tests/test_catalog_makefile_docs_parity.py` via Issue `#754` / PR `#761`.)*

### IDEA-014 -- Automated `PG_SCALE=20` Optimized vs Baseline Comparative Report Generator
- **Priority / Target**: `Medium` | `scripts/bench_pg_optimized_runner.sh`, `reports/`
- **Description**: Aggregate `reports/benchmark_optimized.csv` (`318` rows across 18 topologies) into comparative before/after delta tables and charts alongside `make bench-pg-v2` / `bench-pg18` / `bench-yt-cluster` baselines.

### IDEA-015 -- Optional TDE Compose Profile with Ephemeral `OpenBao` / `KMIP` KMS
- **Priority / Target**: `Medium` | `docker-compose.yml`, `documentation/tde_encryption.md`
- **Description**: Add an opt-in TDE lab profile pairing Percona Server for MySQL (`component_keyring_kmip`), MariaDB (`file_key_management`), Percona Server for PostgreSQL (`pg_tde` 2.1 + `pg_tde.wal_encrypt`), and Percona Server for MongoDB with an ephemeral `OpenBao` or `KMIP` container for storage-at-rest benchmarking.



