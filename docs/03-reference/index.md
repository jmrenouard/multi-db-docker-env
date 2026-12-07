# Reference

Ports, environment config, CLI flags, and error matrices.

| Area | Document | Contents |
|---|---|---|
| Architecture | [Topology and Port Matrix](architecture-specs/topology-and-port-matrix.md) | 32 envs, ports, subnets, EOL list. |
| Products & EOL | [Supported Products and EOL Matrix](architecture-specs/supported-products-and-eol-matrix.md) | Engine EOL dates, 31 E2E images, decommissioned versions. |
| PG Multi-Master | [PG Multi-Master and Benchmarks](architecture-specs/pg-multimaster-and-benchmarks-reference.md) | 13 PG stacks, `PG_SCALE=2`, `T11`–`T18`, `v2.6.0` tunings. |
| Configuration | [Environment and TLS PKI Matrix](configuration/environment-and-tls-matrix.md) | `.env` keys and X.509 cert layouts. |
| Encryption | [TDE Reference](configuration/tde-and-encryption-reference.md) | 3-layer model, `DEK`/`KEK`, engine TDE matrix. |
| CLI & Scripts | [MDB CLI and Makefile Reference](cli-and-scripts/mdb-cli-and-makefile-reference.md) | `./mdb` flags, targets, exit codes. |
| Utility Scripts | [Utility Scripts Reference](cli-and-scripts/utility-scripts-reference.md) | Backup, PKI, setup, audit, and report scripts. |
| Test Suites | [Test Suites Reference](cli-and-scripts/test-suites-reference.md) | `T2`, `test_config`, Galera, Repli, Patroni, PgPool suites. |
| Release CI | [Release Pipeline Reference](cli-and-scripts/release-pipeline-reference.md) | GitHub Actions release, binaries, Docker Hub, docs. |
| Web UI & API | [Web UI API and Admin Reference](cli-and-scripts/webui-api-and-admin-reference.md) | `./mdb ui` flags, `?env=<id>` APIs, `test_db`, 2-tab workspace, proxies. |
| Troubleshooting | [Error and Alert Matrix](troubleshooting-codes/error-and-alert-matrix.md) | Errors and remediation links. |

See also: [Supported Products](architecture-specs/supported-products-and-eol-matrix.md), [TDE Reference](configuration/tde-and-encryption-reference.md).
