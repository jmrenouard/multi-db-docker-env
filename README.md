<picture>
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/header-banner-light.svg">
  <img src="docs/assets/header-banner.svg" alt="Multi-DB Docker Environment — 36 Topologies, Unified ./mdb CLI & Web UI">
</picture>

# Multi-DB Docker Environment

Deploy 36 database topologies with one Go CLI (`./mdb`) and one live Web UI (`./mdb ui`).
Run standalone engines, HA clusters, and distributed SQL stacks with pure Go, Traefik/HAProxy routing, TLS PKI, and E2E tests.

| MariaDB | MySQL | Percona | PostgreSQL | MongoDB | Traefik | Docker |
| :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/mariadb/mariadb-original.svg" alt="MariaDB" width="60" height="60"> | <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/mysql/mysql-original.svg" alt="MySQL" width="60" height="60"> | <img src="https://static.cdnlogo.com/logos/p/6/percona.svg" alt="Percona" width="60" height="60"> | <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/postgresql/postgresql-original.svg" alt="PostgreSQL" width="60" height="60"> | <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/mongodb/mongodb-original.svg" alt="MongoDB" width="60" height="60"> | <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/traefikproxy/traefikproxy-original.svg" alt="Traefik" width="60" height="60"> | <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/docker/docker-original.svg" alt="Docker" width="60" height="60"> |

[!["Buy Us A Coffee"](https://www.buymeacoffee.com/assets/img/custom_images/orange_img.png)](https://www.buymeacoffee.com/jmrenouard)

[![GitHub Release](https://img.shields.io/github/v/release/jmrenouard/multi-db-docker-env?style=flat-square&logo=github)](https://github.com/jmrenouard/multi-db-docker-env/releases/latest)
[![Docker Image Version](https://img.shields.io/docker/v/jmrenouard/multi-db-docker-env?sort=semver&style=flat-square&logo=docker&logoColor=white)](https://hub.docker.com/r/jmrenouard/multi-db-docker-env)
[![License](https://img.shields.io/badge/license-GPL--3.0-blue.svg?style=flat-square)](LICENSE)
[![Docs](https://img.shields.io/badge/docs-multi--db--docker--env.lightpath.fr-0088cc?style=flat-square)](https://multi-db-docker-env.lightpath.fr/)

**Websites:** [Multi-DB Docker Environment Docs (`multi-db-docker-env.lightpath.fr`)](https://multi-db-docker-env.lightpath.fr/) · [PostgreSQL Cluster Study (`postgresql-cluster.lightpath.fr`)](https://postgresql-cluster.lightpath.fr/)

The **Traefik reverse proxy** routes traffic to active standalone containers on `localhost:3306` or `localhost:5432`.

## 🛰️ Verification Status

| Tier | Tier Name | Last Verified | Status |
| :--- | :--- | :--- | :--- |
| **T2** | **Standalone Matrix** | 2026-12-24 | ✅ 12/12 Active Profiles Verified Live E2E |
| **T3** | **Cluster, HA & Multi-Master (`v2.8.0`)** | 2026-12-24 | ✅ 24/24 Active Clusters Verified Live E2E (36 Active + 5 EOL = 41 Total) |
| **IMG** | **E2E Docker Image Inventory** | 2026-12-24 | ✅ 32/32 Images (`8` Custom + `24` Upstream) with `./mdb images check` |

## ⚡ 60-Second Quick Start

Copy `.env.example` to `.env`, set `DB_ROOT_PASSWORD`, verify host tools, start InnoDB Cluster, and open the Web UI.

```bash
cp .env.example .env
./mdb doctor
./mdb up innodb
./mdb ui innodb --port 8090
```

> [!NOTE]
> If `.env` is absent, `./mdb` defaults `DB_ROOT_PASSWORD` to `rootpass` with a warning. Existing `~/.my.cnf` files back up to `~/.my.cnf.bak` (`0600`).

## 🖥️ Live Web UI (`./mdb ui`)

Switch active environments, run multi-engine SQL queries, inject sample datasets, and manage Group Replication or all 36 solutions.

| View | Live Screenshot | Capabilities |
| :--- | :--- | :--- |
| **Overview (`#env-select`)** | ![Web UI Overview](docs/assets/screenshots/webui-overview.png) | Live HAProxy L7 probes, node cards, `#env-select` switcher, and `EN`/`FR` toggle. |
| **Multi-Engine Workbench** | ![Web UI Multi-Engine](docs/assets/screenshots/webui-multi-engine.png) | Switch seamlessly from MySQL to PostgreSQL 18, MariaDB, or MongoDB. |
| **SQL Workbench** | ![Web UI SQL Workbench](docs/assets/screenshots/webui-workbench.png) | Execute SQL against node or proxy endpoints with host and read-only badges. |
| **GR Admin & Server** | ![Web UI GR Admin](docs/assets/screenshots/webui-gr-admin.png) | Promote primary nodes, switch GR modes, kill sessions, and edit `SET GLOBAL`. |
| **Solutions Control Center** | ![Web UI Solutions](docs/assets/screenshots/webui-solutions.png) | Start, stop, restart, test, delete, and inspect all 36 catalog solutions. |

## 📋 Prerequisites

Run `./mdb doctor` (`mdb.cmd doctor` on Windows) to verify workstation prerequisites:

* [Docker](https://docs.docker.com/get-docker/) & [Docker Compose v2](https://docs.docker.com/compose/install/) (Docker Desktop on Windows/macOS)
* `./mdb` (`mdb.cmd` on Windows): runs `bin/mdb` if present, else runs [Go](https://go.dev/) (`>= 1.22`)
* **macOS**: Docker Desktop and Homebrew tools (`brew install go bash openssl git python`)
* **Windows**: Run `mdb.cmd` natively in PowerShell, or use WSL2/Git Bash for `make` wrappers
* Full cross-platform dependency list: [`PREREQUISITES.txt`](PREREQUISITES.txt)

## ✨ Single Unified Entry Point: `./mdb` (`mdb.cmd` on Windows)

`./mdb` (`mdb.cmd` on Windows) is the **single unified entry point** for all operations. `Makefile` targets act as thin compatibility wrappers that delegate to `./mdb`.

### General Commands

| Command | Description | Example |
| :--- | :--- | :--- |
| `./mdb help` | Shows CLI usage (`--help`, `-h`). | `./mdb help` |
| `./mdb catalog` | Lists 36 active + 5 EOL envs (`--category`, `--engine`, `--all`, `--json`). | `./mdb catalog --all` |
| `./mdb up <env>` | Starts standalone or cluster stack (auto-PKI, rejects EOL). | `./mdb up mysql84` |
| `./mdb ui [env]` | Starts 6-view multi-env Web UI on `127.0.0.1` (`--port 8090`). | `./mdb ui innodb --port 8090` |
| `./mdb setup <env>` | Runs topology setup script on demand. | `./mdb setup yt-cluster` |
| `./mdb down [env\|all]` | Stops one environment or all stacks (`alias`: `stop`). | `./mdb down` |
| `./mdb status` / `info` | Shows active containers (`--json`), endpoints, and logs. | `./mdb status` |
| `./mdb logs [env\|svc]` | Streams or tails container logs (`--tail N`, `-f`). | `./mdb logs galera` |
| `./mdb client` / `mycnf` | Opens engine shell or writes `~/.my.cnf`. | `./mdb client` |
| `./mdb inject` | Loads `sakila` or `employees` (`pg_employees`/`sirene` run in `./mdb ui`). | `./mdb inject employees` |
| `./mdb backup` / `restore` | Backs up or restores `<galera\|repli>` `/backups` volume (`./backups/` in `./mdb ui`). | `./mdb backup galera` |
| `./mdb audit` | Runs MySQLTuner audits across active stacks. | `./mdb audit galera` |
| `./mdb interactive` | Starts bilingual (`en`/`fr`) wizard (`-a`, `-i`, `-l en\|fr`). | `./mdb interactive -l en` |
| `./mdb lint` / `test` | Lints `.sh` + compose YAML; runs Go/suite tests (`--suite`). | `./mdb lint` |
| `./mdb bench` / `doctor` | Runs multi-engine benchmarks and host diagnostics. | `./mdb doctor` |
| `./mdb pki` / `report` | Generates/verifies x509 certs and HTML/JSON reports. | `./mdb pki verify all` |
| `./mdb images` | Lists, builds, pulls, and checks all 32 E2E images. | `./mdb images check` |

> **Wrappers**: `make help|catalog|status|info|stop|client|mycnf|doctor|interactive|lint` and `make build-images|pull-images|check-images` delegate directly to `./mdb`.

### Data Management

Use these commands to inject sample databases into an active service or to run tests across all services.

| Command                            | Icon | Description                                                                                                                              | Example Usage                                    |
| :--------------------------------- | :--- | :--------------------------------------------------------------------------------------------------------------------------------------- | :----------------------------------------------- |
| `make inject`                      | 💉   | Alias for `inject-employees` on the active environment. Detects Galera or Replication automatically.                                     | `make inject`                                    |
| `make inject-employees`            | 💉   | Injects `employees` database with auto-detection of environment.                                                                         | `make inject-employees`                          |
| `make inject-sakila`               | 💉   | Injects `sakila` database with auto-detection of environment.                                                                            | `make inject-sakila`                             |
| `make inject-data`                 | 💉   | Injects a sample database (`employees` or `sakila`) into a specified running service.                                                      | `make inject-data service=mysql84 db=employees`  |
| `make sync-test-db`               | 🔄   | Synchronizes the `test_db` submodule with the remote master branch.                                                                       | `make sync-test-db`                             |
| `make test-all`                    | 🧪   | Runs a full test suite: starts each DB service (MySQL, MariaDB, Percona, PostgreSQL), identifies readiness, and verifies connectivity. | `make test-all`                                  |

### Starting a Database Instance

Run `make <database_version>` to start a database instance. The Makefile stops any active database instance before it starts the new one.

### <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/mysql/mysql-original.svg" alt="MySQL" width="25" height="25"> MySQL

| Command         | Icon | Description              |
| :-------------- | :--- | :----------------------- |
| `make mysql97`  | 🐬   | Starts MySQL 9.7 LTS     |
| `make mysql84`  | 🐬   | Starts MySQL 8.4 LTS     |

### <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/mariadb/mariadb-original.svg" alt="MariaDB" width="25" height="25"> MariaDB

| Command            | Icon | Description                |
| :----------------- | :--- | :------------------------- |
| `make mariadb123`  | 🐧   | Starts MariaDB 12.3 LTS    |
| `make mariadb118`  | 🐧   | Starts MariaDB 11.8 LTS    |
| `make mariadb114`  | 🐧   | Starts MariaDB 11.4 LTS    |
| `make mariadb1011` | 🐧   | Starts MariaDB 10.11 LTS   |

### <img src="https://static.cdnlogo.com/logos/p/6/percona.svg" alt="Percona" width="25" height="25"> Percona Server

| Command          | Icon | Description                   |
| :--------------- | :--- | :---------------------------- |
| `make percona84` | ⚡   | Starts Percona Server 8.4 LTS |

### <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/postgresql/postgresql-original.svg" alt="PostgreSQL" width="25" height="25"> PostgreSQL

| Command           | Icon | Description            |
| :---------------- | :--- | :--------------------- |
| `make postgres19` | 🐘   | Starts PostgreSQL 19   |
| `make postgres18` | 🐘   | Starts PostgreSQL 18   |
| `make postgres17` | 🐘   | Starts PostgreSQL 17   |
| `make postgres16` | 🐘   | Starts PostgreSQL 16   |
| `make postgres15` | 🐘   | Starts PostgreSQL 15   |

> [!NOTE]
> **End-of-Life (EOL) Decommissioning**: MySQL 5.7, MySQL 8.0, MySQL 9.6, MariaDB 10.6, Percona Server 8.0, Traefik v2.11, and HAProxy 2.9 have reached official community EOL and have been decommissioned. See the full [Supported Products & Decommissioned EOL Matrix](docs/03-reference/architecture-specs/supported-products-and-eol-matrix.md#decommissioned-versions-end-of-life) for official EOL dates and recommended replacements.

## 🗂️ 8 Infrastructure Families (36 Active Topologies)

All 36 active topologies (12 standalone and 24 HA clusters, plus 5 EOL = 41 total) organize into 8 families:

| Family | Scope | Topologies (`./mdb up <env>`) | Routing & TLS |
| :--- | :--- | :--- | :--- |
| **1. Standalone** | 12 profiles | `mysql97`, `mysql84`, `mariadb123`, `mariadb118`, `mariadb114`, `mariadb1011`, `percona84`, `postgres19`, `postgres18`, `postgres17`, `postgres16`, `postgres15` | `traefik:v3` (`:3306`, `:5432`, `:8088`) |
| **2. MariaDB HA** | 2 clusters | `galera` (`10.6.0.0/24`), `repli` (`10.5.0.0/24`) | `haproxy_galera :3307`, `haproxy_repli :3406`, TLS |
| **3. MySQL InnoDB** | 2 clusters | `innodb` (`8.4`, `10.9.0.0/24`), `innodb97` (`9.7`, `10.12.0.0/24`) | HAProxy `:6446`/`:6946`, sidecar `:9200`, TLS |
| **4. PG HA & Pool** | 2 clusters | `patroni` (PG 19 + etcd mTLS), `pgpool` (PG 19 + `4.7.4`) | HAProxy `:5000`/`:5100`, PgPool `:9999`, mTLS |
| **5. PG Replication** | 10 stacks | `pg17-baseline`, `pg-streaming`, `pg-logical`, `pg-birep`, `pg18-streaming`, `pg18-logical`, `pg18-birep`, `pg19-streaming`, `pg19-logical`, `pg19-birep` | Host ports `:15431`–`:15649` |
| **6. PG Multi-Master** | 6 stacks | `pgedge` (Spock `5.0.15`/PG 19), `bucardo` (PG 18), `citus` (`15.0`/PG 19), `cockroach` (`v26.4`), `yugabyte` (`2026.1.3.3`), `yt-cluster` (`1.21.23`) | Distributed SQL + `make bench-pg*` |
| **7. MongoDB NoSQL** | 2 clusters | `mongo` (`7.0`, `10.10.0.0/24`), `mongo8` (`8.0`, `10.11.0.0/24`) | HAProxy `:27100`/`:27200`, `requireTLS` |
| **8. Control Plane** | Unified CLI | `./mdb` (`12` Go pkgs), `./mdb ui`, `./mdb pki`, `./mdb images` (`32` imgs), `./mdb backup`/`restore`/`audit`/`bench` | Localhost `127.0.0.1` + CI gates |

> [!NOTE]
> Default credentials live in `.env` (`DB_ROOT_PASSWORD`, user `root`, database `employees`). For `yt-cluster` ([`dbinvent/yt:1.21.23`](https://hub.docker.com/r/dbinvent/yt)), note the MIT (`DBinvent/yt-cluster-lite`) vs PolyForm/Commercial license split. See [Eight Infrastructure Families](docs/04-explanation/architecture-overview/eight-infrastructure-families.md) and [PostgreSQL Multi-Master & Benchmarks](docs/03-reference/architecture-specs/pg-multimaster-and-benchmarks-reference.md).

**Example: Switch Databases**

```bash
./mdb up mysql84   # Start MySQL 8.4 LTS (or `make mysql84`)
./mdb up percona84 # Stop mysql84 and start Percona 8.4 LTS
./mdb status && ./mdb lint && ./mdb doctor
```

## 🏛️ Architecture

Traefik acts as a reverse proxy on host ports `3306` and `5432`. It forwards traffic to the active database instance.

<p align="center">
  <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/traefikproxy/traefikproxy-original.svg" alt="Traefik" width="100">
</p>

```mermaid
graph TD
    subgraph "💻 Your Host Machine"
        App[Your App / SQL Client]
    end

    subgraph "🐳 Docker Engine"
        direction LR
        subgraph "🚪 Entrypoints (Proxy)"
            Traefik[traefik-db-proxy<br/>Listens on localhost:3306 & 5432]
        end
        subgraph "🚀 On-Demand Database Container"
            ActiveDB["Active Database Instance<br/>Internal Docker Port"]
        end
    end

    App -- "Connects to 3306 (MySQL) or 5432 (PostgreSQL)" --> Traefik
    Traefik -- "Dynamically routes traffic to" --> ActiveDB
```

✨ **Traefik Dashboard**: To see this routing in action and inspect Traefik's configuration, open your browser and navigate to [http://localhost:8080](http://localhost:8080).

## 📁 Project Structure

```
.
├── 📜 .env                 # Secrets file (password), to be created by you
├── 🐳 docker-compose.yml  # Defines single-instance services (Traefik, DBs)
├── 🐳 docker-compose-galera.yml # MariaDB Galera Cluster definition
├── 🐳 docker-compose-repli.yml  # MariaDB Replication Cluster definition
├── 🐳 docker-compose-patroni.yml # Patroni PostgreSQL HA Cluster
├── 🐳 docker-compose-pgpool.yml  # PgPool-II PostgreSQL Cluster
├── 🐳 docker-compose-innodb-cluster.yml # MySQL InnoDB Cluster
├── 🐳 docker-compose-mongo-rs.yml  # MongoDB 7.0 ReplicaSet
├── 🐳 docker-compose-mongo8-rs.yml # MongoDB 8.0 ReplicaSet
├── 🐳 docker-compose-pg-*.yml      # PostgreSQL streaming, logical, bi-rep, pgEdge, Citus, Bucardo, Cockroach, Yugabyte
├── 🚀 mdb / mdb.cmd        # Single unified cross-platform CLI entrypoint (Linux/macOS/Windows)
├── 🚀 cmd/mdb/             # Native Go CLI source (`main.go`, `commands_*.go`)
├── 📦 pkg/                 # Pure-Go modules (`bench`, `catalog`, `config`, `dbclient`, `docker`, `interactive`, `pki`, `report`, `runner`, `topology`, `webui`)
├── 📜 go.mod               # Go module definition (zero external dependencies)
├── 🏛️ docs/                # Diataxis documentation portal + governance registers
├── 🛠️ Makefile             # Thin compatibility wrapper delegating to `./mdb` (plus CI/test targets)
├── 📂 reports/            # Performance and test reports
├── 📚 docs/index.md       # Documentation Portal (redirect in documentation/INDEX.md)
├── 📖 README.md           # This file (English documentation)
└── 📖 README_fr.md        # French version of this file
```

## 📚 Documentation

Read the published documentation at [multi-db-docker-env.lightpath.fr](https://multi-db-docker-env.lightpath.fr/) or browse the local [Diataxis Portal](docs/index.md):

* **[Tutorials](docs/01-tutorials/index.md)**: Follow guided sandbox labs.
* **[How-To Guides](docs/02-how-to-guides/index.md)**: Run operational and security procedures.
* **[Reference](docs/03-reference/index.md)**: Check ports, `.env` keys, CLI flags, and errors.
* **[Explanation](docs/04-explanation/index.md)**: Read architecture notes, ADRs, and trade-offs.

Use these targeted guides for specific components:

* **[Documentation Portal](docs/index.md)**: Main entry point for all Diataxis quadrants (legacy redirect: [INDEX.md](documentation/INDEX.md)).
* **[Global Topology & Routing](docs/04-explanation/architecture-overview/global-topology-and-routing.md)**: Network layout, Traefik/HAProxy routing, and cluster topology.
* **[MDB CLI & Makefile Reference](docs/03-reference/cli-and-scripts/mdb-cli-and-makefile-reference.md)**: Unified `./mdb` commands and `Makefile` wrapper targets.
* **[Utility Scripts Reference](docs/03-reference/cli-and-scripts/utility-scripts-reference.md)**: Backup, restore, and PKI helper script details.
* **[Deploy Standalone & Clusters](docs/02-how-to-guides/deployment/deploy-standalone-and-clusters.md)**: Standalone engines, Patroni HA, PgPool-II, InnoDB Cluster, and MongoDB ReplicaSet procedures.
* **[PostgreSQL Multi-Master & Benchmarks](docs/03-reference/architecture-specs/pg-multimaster-and-benchmarks-reference.md)**: 16 PostgreSQL stacks, `T11`–`T18` matrix, and `PG_SCALE=2` benchmarks.
* **[Quorum, Replication & TLS Deep Dive](docs/04-explanation/deep-dives/quorum-replication-and-tls.md)**: Consensus trade-offs, Galera/Patroni failover, and replication internals.
* **[Test Suites Reference](docs/03-reference/cli-and-scripts/test-suites-reference.md)**: Automated test tiers, functional checks, and report generation.
* **[Failover & Quorum Remediation](docs/02-how-to-guides/incident-response/remediate-cluster-failover-and-quorum.md)**: Galera bootstrap recovery, Patroni switchover, and replication repair.
* **[TLS, PKI & TDE Boundaries](docs/02-how-to-guides/security/configure-tls-pki-and-tde-boundaries.md)**: Unified X.509 PKI setup and encryption boundaries.
* **[TDE & Encryption Reference](docs/03-reference/configuration/tde-and-encryption-reference.md)**: Storage encryption layers and KMS matrix across all five engine families.
* **[Action Logbook](docs/ACTION_LOGBOOK.md)**: Active register of open actions, completed requests, and phase milestones.
* **[RCA Register](docs/RCA_REGISTER.md)**: Transparent project register of RCAs, dead-ends, approximations, and future roadmap.

## 💡 Typical Workflow

This diagram shows a common workflow:

```mermaid
graph TD
    A[Start] --> B{Choose DB Version};
    B --> C[Ex: ./mdb up mysql84];
    C --> D{Launch MySQL 8.4};
    D --> E[Work with DB];
    subgraph "Possible Actions"
        direction LR
        F[Use ./mdb client]
        G[Check logs with ./mdb logs]
        H[Check status with ./mdb status]
    end
    E --> F & G & H;
    H --> I[Stop Environment];
    I --> J[./mdb down];
    J --> K[End];
```

1. **Choose and start a database version**:

    ```bash
    ./mdb up mysql84
    ```

2. **(Optional but Recommended)** Generate your `~/.my.cnf` for easy client access:

    ```bash
    ./mdb mycnf
    ```

3. **Connect with your preferred SQL client** to `localhost:3306` or use the engine-aware shell:

    ```bash
    ./mdb client
    ```

4. **Develop and test** against the database.
5. **Check logs** if needed:

    ```bash
    ./mdb logs
    ```

6. **Switch to another database version** if required:

    ```bash
    ./mdb up mariadb114
    ```

7. When done, **stop the environment**:

    ```bash
    ./mdb down
    ```

## 🚀 Go `mdb` CLI Build & Testing (`v2.8.0`)

A native CLI (`./mdb`, `mdb.cmd`, `cmd/mdb`, `bin/mdb`) written in pure Go (zero external dependencies). See [General Commands](#general-commands) above for the full subcommand matrix.

```bash
make build-go    # Optional: build bin/mdb (./mdb auto-falls back to go run ./cmd/mdb)
make test-go     # Run Go test suite across all 12 packages
```

## 🤝 Verified Ecosystem & Adopted By

This platform integrates with and supports these verified LightPath and open-source repositories:

* **[`major/MySQLTuner-perl`](https://github.com/major/MySQLTuner-perl)**: Integrated performance and security audits (`./mdb audit`, `scripts/run_mysqltuner.sh`).
* **[`jmrenouard/ClusterPostgreSQL-Series`](https://github.com/jmrenouard/ClusterPostgreSQL-Series)** ([postgresql-cluster.lightpath.fr](https://postgresql-cluster.lightpath.fr/)): Companion PostgreSQL HA and replication architecture series.
* **[`jmrenouard/cis_benchmarks_tools`](https://github.com/jmrenouard/cis_benchmarks_tools)**: Aligned CIS security and governance benchmark suite.
* **[`jmrenouard/jmrenouard`](https://github.com/jmrenouard/jmrenouard)**: Author portfolio and LightPath lab repositories.

## 🚀 Release Pipeline (GitHub Actions)

Automated releases run from [`.github/workflows/release.yml`](.github/workflows/release.yml) on `v*.*.*` tag pushes or manual `workflow_dispatch`. Dry-run mode runs by default, and `publish=true` publishes the GitHub Release.

Dedicated `.github/workflows/docker_publish.yml` builds and pushes multi-arch `linux/amd64` and `linux/arm64` Docker Hub images after release completion. Read the [Release Pipeline Reference](docs/03-reference/cli-and-scripts/release-pipeline-reference.md) for triggers, jobs, [`scripts/release_notes.py`](scripts/release_notes.py) flags, dual secrets, and downstream docs deployment.

## 📜 Project Governance & Active Registers

> [!IMPORTANT]
> **English-Only Policy**: All code comments, configuration files, commits, PRs, issues, and documentation in this project stay in English.

Maintenance follows strict governance rules in [`AGENTS.md`](AGENTS.md):
- **PR Diff Limit**: Strictly under 15,000 characters per PR.
- **Action Logbook ([`docs/ACTION_LOGBOOK.md`](docs/ACTION_LOGBOOK.md))**: Every action tracked under Active or Completed.
- **RCA Register ([`docs/RCA_REGISTER.md`](docs/RCA_REGISTER.md))**: Traceability for Errors (RCA), Dead-Ends (IMP), Approximations (APP), Roadmap (IDEA).

## 🔧 Troubleshooting & Performance Notes

### `io_uring` EPERM Warning Fallback

When MySQL or MariaDB containers start on Linux hosts with `kernel.io_uring_disabled=2`, container logs can show:

```text
io_uring_queue_init() failed with EPERM — kernel has io_uring_disabled=2.
```

- **Impact**: No functional issues or failures occur. Database engines automatically and transparently fall back to `libaio` for asynchronous I/O operations.
- **Action Required**: None required for standard local development or tests.
- **Maximum Performance (Optional)**: If you require `io_uring` I/O performance, enable it on your Linux host:

  ```bash
  sudo sysctl -w kernel.io_uring_disabled=0
  ```

  To make this value persistent across reboots, append `kernel.io_uring_disabled = 0` to `/etc/sysctl.conf`.

