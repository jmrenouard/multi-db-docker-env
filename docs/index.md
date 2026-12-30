---
title: Multi-DB Docker Environment Documentation
description: Modular Docker database laboratory for MySQL, MariaDB, Percona Server, PostgreSQL 15-19, MongoDB, CockroachDB, and YugabyteDB
hide:
  - navigation
  - toc
---

<div class="mdb-hero">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="assets/header-banner-light.svg" />
    <img src="assets/header-banner.svg" alt="Multi-DB Docker Environment — Unified ./mdb CLI & Multi-Engine HA Laboratory" />
  </picture>
</div>

# Multi-DB Docker Environment

36 production-like database topologies, 1 unified Go CLI (`./mdb`), and 1 live Web UI (`./mdb ui`).
Deploy, benchmark, and administer standalone engines, HA clusters, and distributed SQL stacks on [multi-db-docker-env.lightpath.fr](https://multi-db-docker-env.lightpath.fr/).

<div class="mdb-metrics">
  <div class="mdb-metric">
    <span class="mdb-metric-value">36 Active Topologies</span>
    <span class="mdb-metric-label">12 Standalone + 24 HA Clusters (5 EOL, 41 Total)</span>
  </div>
  <div class="mdb-metric">
    <span class="mdb-metric-value">24 HA Clusters</span>
    <span class="mdb-metric-label">Galera, Patroni, PG 19, InnoDB, MongoDB, 24 TLS Dirs</span>
  </div>
  <div class="mdb-metric">
    <span class="mdb-metric-value">32/32 Pinned Images</span>
    <span class="mdb-metric-label">8 Custom + 24 Upstream Pinned Images</span>
  </div>
  <div class="mdb-metric">
    <span class="mdb-metric-value">4 Documentation Quadrants</span>
    <span class="mdb-metric-label">Tutorials, How-To, Reference, Explanation</span>
  </div>
</div>

<div class="mdb-actions" markdown>
[Start Tutorials](01-tutorials/index.md){ .md-button .md-button--primary }
[Browse How-To Guides](02-how-to-guides/index.md){ .md-button }
[Inspect Reference](03-reference/index.md){ .md-button }
[Read Explanation](04-explanation/index.md){ .md-button }
</div>

## Quick Start with `./mdb`

Run host diagnostics, start an HA cluster, and launch the local Web UI on `127.0.0.1:8090`:

```bash
./mdb doctor
./mdb up innodb
./mdb ui innodb --port 8090
```

## Live Web UI Showcase

Switch active environments, run multi-engine SQL queries, and manage Group Replication or all 36 catalog solutions from `./mdb ui`.

<div class="mdb-gallery">
  <figure class="mdb-shot-card">
    <img src="assets/screenshots/webui-overview.png" alt="Web UI Overview on InnoDB Cluster" />
    <figcaption><strong>Overview and L7 Health Checks:</strong> HAProxy backend probes, node status cards, and the <code>#env-select</code> switcher.</figcaption>
  </figure>
  <figure class="mdb-shot-card">
    <img src="assets/screenshots/webui-multi-engine.png" alt="Web UI Multi-Engine SQL Workbench on PostgreSQL 18" />
    <figcaption><strong>Multi-Engine SQL Workbench:</strong> Execute read/write queries across MySQL, MariaDB, PostgreSQL, and MongoDB stacks.</figcaption>
  </figure>
</div>

---

## Explore Documentation by Quadrant

<div class="grid cards" markdown>

-   :material-school-outline:{ .lg .middle } **1. Tutorials (`01-tutorials/`)**

    ---

    *Practical · Study* — Follow reproducible local labs for standalone setup, Patroni failover, PG 18/19 benchmarks, and Web UI GR labs.

    - [Tutorials Index](01-tutorials/index.md)
    - [1. Local Sandbox Setup](01-tutorials/01-local-sandbox-setup.md)
    - [2. First HA Failover Lab](01-tutorials/02-first-ha-failover-lab.md)
    - [3. PostgreSQL Multi-Master Lab](01-tutorials/03-postgres-multimaster-lab.md)
    - [4. Web UI and MySQL 9.7 GR Lab](01-tutorials/04-webui-and-mysql97-gr-lab.md)

-   :material-wrench-outline:{ .lg .middle } **2. How-To Guides (`02-how-to-guides/`)**

    ---

    *Practical · Work* — Execute ASD-STE100 Issue 9 procedures for deployment, Web UI admin, backup/restore, failover, and TLS/TDE.

    - [How-To Guides Index](02-how-to-guides/index.md)
    - [Deploy Standalone and Clusters](02-how-to-guides/deployment/deploy-standalone-and-clusters.md)
    - [Deploy Distributed PG and NoSQL](02-how-to-guides/deployment/deploy-pg-distributed-and-nosql.md)
    - [Administer Clusters with the Web UI](02-how-to-guides/operations/administer-clusters-with-webui.md)
    - [Back Up, Restore, and Switch Engines](02-how-to-guides/operations/backup-restore-and-switch-engines.md)
    - [Remediate Cluster Failover and Quorum](02-how-to-guides/incident-response/remediate-cluster-failover-and-quorum.md)
    - [Configure TLS PKI and TDE Boundaries](02-how-to-guides/security/configure-tls-pki-and-tde-boundaries.md)

-   :material-table-search:{ .lg .middle } **3. Reference (`03-reference/`)**

    ---

    *Theoretical · Work* — Look up topology ports, `.env` and PKI files, `./mdb` CLI flags, Web UI APIs, and observed errors.

    - [Reference Index](03-reference/index.md)
    - [Topology and Port Matrix](03-reference/architecture-specs/topology-and-port-matrix.md)
    - [Supported Products and EOL Matrix](03-reference/architecture-specs/supported-products-and-eol-matrix.md)
    - [Environment and TLS PKI Matrix](03-reference/configuration/environment-and-tls-matrix.md)
    - [MDB CLI and Makefile Reference](03-reference/cli-and-scripts/mdb-cli-and-makefile-reference.md)
    - [Web UI API and Admin Reference](03-reference/cli-and-scripts/webui-api-and-admin-reference.md)
    - [Error and Alert Matrix](03-reference/troubleshooting-codes/error-and-alert-matrix.md)

-   :material-lightbulb-outline:{ .lg .middle } **4. Explanation (`04-explanation/`)**

    ---

    *Theoretical · Study* — Understand all 8 infrastructure families, Traefik vs HAProxy routing, Web UI internals, and durability limits.

    - [Explanation Index](04-explanation/index.md)
    - [Eight Infrastructure Families](04-explanation/architecture-overview/eight-infrastructure-families.md)
    - [Global Topology and Routing](04-explanation/architecture-overview/global-topology-and-routing.md)
    - [ADR-001: Unified `./mdb` CLI](04-explanation/design-decisions/adr-001-unified-mdb-cli.md)
    - [ADR-002: Structured Portal and Versioned MkDocs](04-explanation/design-decisions/adr-002-diataxis-versioned-mkdocs.md)
    - [ADR-003: Go Web UI and L7 GR Health Checks](04-explanation/design-decisions/adr-003-go-webui-and-gr-healthchecks.md)
    - [Quorum, Replication, and TLS](04-explanation/deep-dives/quorum-replication-and-tls.md)

-   :material-book-open-variant-outline:{ .lg .middle } **Project Overview & Redirects**

    ---

    Review the repository overview, French documentation portal, and legacy redirect index.

    - [Project Overview (EN)](../README.md) · [Legacy Redirect Index](../documentation/INDEX.md)

-   :material-history:{ .lg .middle } **Releases & Governance**

    ---

    Track release history, active actions, root-cause analyses, and live docs at [multi-db-docker-env.lightpath.fr](https://multi-db-docker-env.lightpath.fr/).

    - [Changelog](../Changelog)
    - [Action Logbook](ACTION_LOGBOOK.md)
    - [RCA Register](RCA_REGISTER.md)

</div>
