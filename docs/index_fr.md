---
title: Documentation Multi-DB Docker Environment
description: Laboratoire Docker modulaire pour MySQL, MariaDB, Percona Server, PostgreSQL 15-19, MongoDB, CockroachDB et YugabyteDB
hide:
  - navigation
  - toc
---

<div class="mdb-hero">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="assets/header-banner-light.svg" />
    <img src="assets/header-banner.svg" alt="Multi-DB Docker Environment — CLI unifiée ./mdb et laboratoire HA multi-moteur" />
  </picture>
</div>

# Multi-DB Docker Environment

36 topologies de bases de données, 1 CLI Go unifiée (`./mdb`) et 1 console Web en direct (`./mdb ui`).
Déployez, testez et administrez moteurs autonomes, clusters HA et architectures SQL distribuées sur [multi-db-docker-env.lightpath.fr](https://multi-db-docker-env.lightpath.fr/).

<div class="mdb-metrics">
  <div class="mdb-metric">
    <span class="mdb-metric-value">36 Topologies Actives</span>
    <span class="mdb-metric-label">12 Autonomes + 24 Clusters HA (5 EOL / 41 Total)</span>
  </div>
  <div class="mdb-metric">
    <span class="mdb-metric-value">24 Clusters HA</span>
    <span class="mdb-metric-label">Galera, Patroni, PG 19, InnoDB, MongoDB, 24 Dossiers TLS</span>
  </div>
  <div class="mdb-metric">
    <span class="mdb-metric-value">32/32 Images Épinglées</span>
    <span class="mdb-metric-label">8 Personnalisées + 24 Images Amont</span>
  </div>
  <div class="mdb-metric">
    <span class="mdb-metric-value">4 Quadrants Documentaires</span>
    <span class="mdb-metric-label">Tutoriels, Guides pratiques, Référence, Explications</span>
  </div>
</div>

<div class="mdb-actions" markdown>
[Démarrer les tutoriels](01-tutoriels/index.md){ .md-button .md-button--primary }
[Guides pratiques](02-guides-pratiques/index.md){ .md-button }
[Consulter la référence](03-reference-fr/index.md){ .md-button }
[Lire les explications](04-explications/index.md){ .md-button }
</div>

## Démarrage rapide avec `./mdb`

Exécutez le diagnostic hôte, démarrez un cluster HA puis ouvrez la console Web sur `127.0.0.1:8090` :

```bash
./mdb doctor
./mdb up innodb
./mdb ui innodb --port 8090
```

## Vitrine de la console Web en direct

Changez d'environnement actif, exécutez des requêtes SQL multi-moteur et pilotez Group Replication ou les 36 solutions avec `./mdb ui`.

<div class="mdb-gallery">
  <figure class="mdb-shot-card">
    <img src="assets/screenshots/webui-overview-fr.png" alt="Vue d'ensemble Web UI en français" />
    <figcaption><strong>Vue d'ensemble et sondes L7 :</strong> Statut HAProxy, cartes nœuds et sélecteur d'environnement <code>#env-select</code>.</figcaption>
  </figure>
  <figure class="mdb-shot-card">
    <img src="assets/screenshots/webui-multi-engine.png" alt="Workbench SQL multi-moteur sur PostgreSQL 18" />
    <figcaption><strong>Workbench SQL multi-moteur :</strong> Exécutez vos requêtes sur MySQL, MariaDB, PostgreSQL et MongoDB.</figcaption>
  </figure>
</div>

---

## Explorer la documentation par quadrant

<div class="grid cards" markdown>

-   :material-school-outline:{ .lg .middle } **1. Tutoriels (`01-tutoriels/`)**

    ---

    *Pratique · Apprendre* — Suivez des laboratoires guidés pour les bases autonomes, la bascule Patroni, PG 18/19 et la console Web GR.

    - [Index des tutoriels](01-tutoriels/index.md)
    - [1. Bac à sable local](01-tutoriels/01-bac-a-sable-local.md)
    - [2. Premier lab de bascule HA](01-tutoriels/02-premier-lab-bascule-ha.md)
    - [3. Lab PostgreSQL multi-maître](01-tutoriels/03-lab-postgres-multimaster.md)
    - [4. Lab Web UI et MySQL 9.7 GR](01-tutoriels/04-lab-webui-et-mysql97-gr.md)

-   :material-wrench-outline:{ .lg .middle } **2. Guides pratiques (`02-guides-pratiques/`)**

    ---

    *Pratique · Agir* — Appliquez les procédures ASD-STF100 de déploiement, console Web, sauvegarde, reprise HA et TLS/TDE.

    - [Index des guides pratiques](02-guides-pratiques/index.md)
    - [Déployer profils autonomes et clusters](02-guides-pratiques/deploiement/deployer-standalone-et-clusters.md)
    - [Déployer PG distribué et NoSQL](02-guides-pratiques/deploiement/deployer-pg-distribue-et-nosql.md)
    - [Administrer les clusters avec la console Web](02-guides-pratiques/exploitation/administrer-clusters-avec-webui.md)
    - [Sauvegarder, restaurer et changer de moteur](02-guides-pratiques/exploitation/sauvegarder-restaurer-et-changer-moteur.md)
    - [Remédier à une bascule ou perte de quorum](02-guides-pratiques/gestion-incidents/remedier-bascule-et-quorum.md)
    - [Configurer TLS, PKI et limites TDE](02-guides-pratiques/securite/configurer-tls-pki-et-limites-tde.md)

-   :material-table-search:{ .lg .middle } **3. Référence (`03-reference-fr/`)**

    ---

    *Théorique · Agir* — Vérifiez ports, variables `.env`, certificats TLS, CLI `./mdb`, API Web UI et matrice d'erreurs.

    - [Index de la référence](03-reference-fr/index.md)
    - [Matrice topologies et ports](03-reference-fr/matrice-topologies-et-ports.md)
    - [Produits supportés et EOL](03-reference-fr/produits-supportes-et-eol.md)
    - [Matrice environnement et TLS](03-reference-fr/matrice-environnement-et-tls.md)
    - [Référence CLI `./mdb` et Makefile](03-reference-fr/cli-mdb-et-makefile.md)
    - [Référence API Web UI et admin](03-reference-fr/reference-api-webui-et-admin.md)
    - [Matrice erreurs et alertes](03-reference-fr/matrice-erreurs-et-alertes.md)

-   :material-lightbulb-outline:{ .lg .middle } **4. Explications (`04-explications/`)**

    ---

    *Théorique · Comprendre* — Analysez les 8 familles d'infrastructure, le routage Traefik/HAProxy, la console Web et les sondes GR.

    - [Index des explications](04-explications/index.md)
    - [Huit familles d'infrastructure](04-explications/huit-familles-infrastructure.md)
    - [Architecture des clusters et routage](04-explications/architecture-clusters-et-routage.md)
    - [Architecture console Web et sondes GR](04-explications/architecture-webui-et-healthchecks-gr.md)
    - [Pipeline de release GitHub Actions](04-explications/pipeline-release-github-actions.md)

-   :material-book-open-variant-outline:{ .lg .middle } **Présentation et redirections**

    ---

    Consultez la vue d'ensemble du dépôt et l'index des redirections.

    - [Vue d'ensemble (FR)](../README_fr.md) · [Index des redirections (FR)](../documentation/INDEX_fr.md)

-   :material-history:{ .lg .middle } **Releases et gouvernance**

    ---

    Suivez l'historique des versions, les actions et analyses RCA sur [multi-db-docker-env.lightpath.fr](https://multi-db-docker-env.lightpath.fr/).

    - [Changelog](../Changelog)
    - [Journal des actions](ACTION_LOGBOOK.md)
    - [Registre RCA](RCA_REGISTER.md)

</div>
