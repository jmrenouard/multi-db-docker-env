<picture>
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/header-banner-light.svg">
  <img src="docs/assets/header-banner.svg" alt="Multi-DB Docker Environment — 32 Topologies, CLI Unifiée ./mdb et Console Web">
</picture>

# Multi-DB Docker Environment

Déployez 32 topologies de bases avec une CLI Go unifiée (`./mdb`) et une console Web (`./mdb ui`).
Exécutez moteurs autonomes, clusters HA et SQL distribué avec Go pur, routage Traefik/HAProxy, PKI TLS et tests E2E.

| MariaDB | MySQL | Percona | PostgreSQL | MongoDB | Traefik | Docker |
| :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/mariadb/mariadb-original.svg" alt="MariaDB" width="60" height="60"> | <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/mysql/mysql-original.svg" alt="MySQL" width="60" height="60"> | <img src="https://static.cdnlogo.com/logos/p/6/percona.svg" alt="Percona" width="60" height="60"> | <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/postgresql/postgresql-original.svg" alt="PostgreSQL" width="60" height="60"> | <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/mongodb/mongodb-original.svg" alt="MongoDB" width="60" height="60"> | <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/traefikproxy/traefikproxy-original.svg" alt="Traefik" width="60" height="60"> | <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/docker/docker-original.svg" alt="Docker" width="60" height="60"> |

[!["Buy Us A Coffee"](https://www.buymeacoffee.com/assets/img/custom_images/orange_img.png)](https://www.buymeacoffee.com/jmrenouard)

[![GitHub Release](https://img.shields.io/github/v/release/jmrenouard/multi-db-docker-env?style=flat-square&logo=github)](https://github.com/jmrenouard/multi-db-docker-env/releases/latest)
[![Docker Image Version](https://img.shields.io/docker/v/jmrenouard/multi-db-docker-env?sort=semver&style=flat-square&logo=docker&logoColor=white)](https://hub.docker.com/r/jmrenouard/multi-db-docker-env)
[![License](https://img.shields.io/badge/license-GPL--3.0-blue.svg?style=flat-square)](LICENSE)
[![Docs](https://img.shields.io/badge/docs-multi--db--docker--env.lightpath.fr-0088cc?style=flat-square)](https://multi-db-docker-env.lightpath.fr/)

Le **proxy inverse Traefik** route le trafic vers les conteneurs autonomes sur `localhost:3306` ou `localhost:5432`.

## 🛰️ État de Vérification

| Niveau | Nom du Niveau | Dernière Vérification | État |
| :--- | :--- | :--- | :--- |
| **T2** | **Matrice Autonome** | 2026-12-06 | ✅ 11/11 Profils Actifs Vérifiés E2E |
| **T3** | **Cluster, HA & Multi-Maître (`v2.6.4`)** | 2026-12-06 | ✅ 21/21 Clusters Actifs Vérifiés E2E (32 Actifs + 5 EOL = 37 Total) |
| **IMG** | **Inventaire Images Docker E2E** | 2026-12-06 | ✅ 31/31 Images (`7` Personnalisées + `24` Amont) avec `./mdb images check` |

## ⚡ Démarrage Rapide en 60 Secondes

Copiez `.env.example` vers `.env`, définissez `DB_ROOT_PASSWORD`, vérifiez les outils hôtes, démarrez InnoDB Cluster puis ouvrez la console Web.

```bash
cp .env.example .env
./mdb doctor
./mdb up innodb
./mdb ui innodb --port 8090
```

> [!NOTE]
> Si `.env` reste absent, `./mdb` utilise `DB_ROOT_PASSWORD=rootpass` avec un avertissement. Tout fichier `~/.my.cnf` actif bascule vers `~/.my.cnf.bak` (`0600`).

## 🖥️ Console Web en Direct (`./mdb ui`)

Changez d'environnement, exécutez SQL multi-moteur, injectez des données et pilotez Group Replication ou les 32 solutions.

| Vue | Capture en Direct | Capacités |
| :--- | :--- | :--- |
| **Vue d'ensemble FR (`#env-select`)** | ![Vue d'ensemble Web UI en français](docs/assets/screenshots/webui-overview-fr.png) | Sondes L7 HAProxy, cartes nœuds, sélecteur `#env-select` et bascule `EN`/`FR`. |
| **Workbench Multi-Moteur** | ![Workbench SQL multi-moteur](docs/assets/screenshots/webui-multi-engine.png) | Passez de MySQL vers PostgreSQL 18, MariaDB ou MongoDB sans coupure. |
| **Workbench SQL** | ![Workbench SQL Web UI](docs/assets/screenshots/webui-workbench.png) | Exécutez SQL sur chaque nœud ou proxy avec badges d'hôte et lecture seule. |
| **Admin GR & Serveur** | ![Vue Admin Group Replication](docs/assets/screenshots/webui-gr-admin.png) | Promouvez un primaire, changez le mode GR, coupez les sessions et éditez `SET GLOBAL`. |
| **Centre de Contrôle 32 Solutions** | ![Gestion des 32 solutions](docs/assets/screenshots/webui-solutions.png) | Démarrez, stoppez, redémarrez, testez, supprimez et examinez les 32 solutions. |

## 📋 Prérequis

Exécutez `./mdb doctor` (`mdb.cmd doctor` sous Windows) pour vérifier vos prérequis :

* [Docker](https://docs.docker.com/get-docker/) & [Docker Compose v2](https://docs.docker.com/compose/install/) (Docker Desktop sous Windows/macOS)
* `./mdb` (`mdb.cmd` sous Windows) : exécute `bin/mdb` si compilé, ou lance [Go](https://go.dev/) (`>= 1.22`)
* **macOS** : Docker Desktop et outils Homebrew (`brew install go bash openssl git python`)
* **Windows** : exécutez `mdb.cmd` dans PowerShell ou utilisez WSL2/Git Bash pour `make`
* Liste complète multi-OS : [`PREREQUISITES.txt`](PREREQUISITES.txt)

## ✨ Point d'Entrée Unique Unifié : `./mdb` (`mdb.cmd` sous Windows)

`./mdb` (`mdb.cmd` sous Windows) fournit le **point d'entrée unique unifié** pour toutes les opérations. Les cibles `Makefile` jouent le rôle de wrappers de compatibilité qui appellent `./mdb`.

### Commandes Générales

| Commande | Description | Exemple |
| :--- | :--- | :--- |
| `./mdb help` | Affiche l'aide CLI (`--help`, `-h`). | `./mdb help` |
| `./mdb catalog` | Liste 32 environnements actifs + 5 EOL (`--category`, `--engine`, `--all`, `--json`). | `./mdb catalog --all` |
| `./mdb up <env>` | Démarre un profil autonome ou cluster (auto-PKI, rejette EOL). | `./mdb up mysql84` |
| `./mdb ui [env]` | Ouvre la console Web à 6 vues sur `127.0.0.1` (`--port 8090`). | `./mdb ui innodb --port 8090` |
| `./mdb setup <env>` | Exécute le script d'installation d'une topologie. | `./mdb setup yt-cluster` |
| `./mdb down [env\|all]` | Arrête l'environnement ciblé ou toutes les piles (`alias` : `stop`). | `./mdb down` |
| `./mdb status` / `info` | Affiche les conteneurs actifs (`--json`), ports et logs. | `./mdb status` |
| `./mdb logs [env\|svc]` | Suit ou affiche les logs des conteneurs (`--tail N`, `-f`). | `./mdb logs galera` |
| `./mdb client` / `mycnf` | Ouvre le shell moteur ou écrit `~/.my.cnf`. | `./mdb client` |
| `./mdb inject` | Charge `sakila` ou `employees` (`pg_employees`/`sirene` avec `./mdb ui`). | `./mdb inject employees` |
| `./mdb backup` / `restore` | Sauvegarde/restaure le volume `/backups` de `<galera\|repli>` (`./backups/` dans `./mdb ui`). | `./mdb backup galera` |
| `./mdb audit` | Exécute les audits MySQLTuner sur les piles actives. | `./mdb audit galera` |
| `./mdb interactive` | Lance l'assistant bilingue (`en`/`fr`) (`-a`, `-i`, `-l fr`). | `./mdb interactive -l fr` |
| `./mdb lint` / `test` | Valide `.sh` + Compose YAML et lance les tests (`--suite`). | `./mdb lint` |
| `./mdb bench` / `doctor` | Exécute les benchmarks multi-moteurs et le diagnostic hôte. | `./mdb doctor` |
| `./mdb pki` / `report` | Génère/vérifie les certificats x509 et rapports JSON/HTML. | `./mdb pki verify all` |
| `./mdb images` | Liste, construit, télécharge et vérifie les 31 images E2E. | `./mdb images check` |

> **Wrappers** : `make help|catalog|status|info|stop|client|mycnf|doctor|interactive|lint` et `make build-images|pull-images|check-images` appellent directement `./mdb`.

### Gestion des Données

Ces commandes permettent d'injecter des exemples de bases de données ou d'exécuter une suite de tests complète.

| Command                 | Icon | Description                                                                                                          | Exemple d'utilisation                            |
| :---------------------- | :--- | :------------------------------------------------------------------------------------------------------------------- | :----------------------------------------------- |
| `make inject`           | 💉   | Alias pour `inject-employees` sur l'environnement actif. Détecte Galera ou Réplication.                              | `make inject`                                   |
| `make inject-employees` | 💉   | Injecte la base `employees` avec auto-détection de l'environnement.                                                 | `make inject-employees`                         |
| `make inject-sakila`    | 💉   | Injecte la base `sakila` avec auto-détection de l'environnement.                                                    | `make inject-sakila`                            |
| `make inject-data`      | 💉   | Injecte une base (`employees` ou `sakila`) dans un service spécifique en cours d'exécution.                         | `make inject-data service=mysql84 db=employees` |
| `make sync-test-db`     | 🔄   | Synchronise le sous-module `test_db` avec la branche master distante.                                               | `make sync-test-db`                             |
| `make test-all`         | 🧪   | Exécute une suite de tests complète : démarre chaque service (MySQL, MariaDB, Percona, PostgreSQL), vérifie la disponibilité et la connectivité. | `make test-all`                                 |

### Démarrage d'une Instance de Base de Données

Pour démarrer une version spécifique, utilisez `make <version_db>`. Le Makefile arrêtera automatiquement toute instance en cours avant de lancer la nouvelle.

### <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/mysql/mysql-original.svg" alt="MySQL" width="25" height="25"> MySQL

| Command        | Icon | Description           |
| :------------- | :--- | :-------------------- |
| `make mysql97` | 🐬   | Démarre MySQL 9.7 LTS |
| `make mysql84` | 🐬   | Démarre MySQL 8.4 LTS |

### <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/mariadb/mariadb-original.svg" alt="MariaDB" width="25" height="25"> MariaDB

| Command            | Icon | Description               |
| :----------------- | :--- | :------------------------ |
| `make mariadb123`  | 🐧   | Démarre MariaDB 12.3 LTS  |
| `make mariadb118`  | 🐧   | Démarre MariaDB 11.8 LTS  |
| `make mariadb114`  | 🐧   | Démarre MariaDB 11.4 LTS  |
| `make mariadb1011` | 🐧   | Démarre MariaDB 10.11 LTS |

### <img src="https://static.cdnlogo.com/logos/p/6/percona.svg" alt="Percona" width="25" height="25"> Percona Server

| Command          | Icon | Description                 |
| :--------------- | :--- | :-------------------------- |
| `make percona84` | ⚡   | Démarre Percona 8.4 LTS     |

### <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/postgresql/postgresql-original.svg" alt="PostgreSQL" width="25" height="25"> PostgreSQL

| Command            | Icon | Description             |
| :----------------- | :--- | :---------------------- |
| `make postgres18`  | 🐘   | Démarre PostgreSQL 18   |
| `make postgres17`  | 🐘   | Démarre PostgreSQL 17   |
| `make postgres16`  | 🐘   | Démarre PostgreSQL 16   |
| `make postgres15`  | 🐘   | Démarre PostgreSQL 15   |

> [!NOTE]
> **Décommissionnement Fin de Vie (EOL)** : MySQL 5.7, MySQL 8.0, MySQL 9.6, MariaDB 10.6, Percona Server 8.0, Traefik v2.11 et HAProxy 2.9 ont atteint leur fin de vie officielle communautaire et ont été décommissionnés. Consultez la [Matrice des Produits Supportés & Versions Décommissionnées](docs/03-reference-fr/produits-supportes-et-eol.md#versions-décommissionnées-fin-de-vie--eol) pour les dates EOL exactes et les remplacements recommandés.

## 🏗️ Environnement Technique

### 🌐 Réseautage

Le projet utilise des sous-réseaux privés standardisés pour l'isolation des clusters :

* **Cluster Galera** : `10.6.0.0/24`
* **Cluster de Réplication** : `10.5.0.0/24`
* **Cluster PgPool-II** : `10.8.0.0/24`
* **InnoDB Cluster** : `10.9.0.0/24`
* **MongoDB ReplicaSet** : `10.10.0.0/24`
* **Cluster Patroni** : Docker bridge (auto-assigné)

Ces plages sont cohérentes entre les configurations `docker-compose` et les scripts d'orchestration internes.

### 🔐 Identifiants

Les identifiants par défaut sont centralisés dans `.env` avec `DB_ROOT_PASSWORD`.

* **Utilisateur par défaut** : `root`
* **Base de données par défaut** : `employees` (après injection)

### Clusters MariaDB (Galera & Réplication)

Architectures MariaDB avancées avec clustering synchrone ou réplication maître/esclave.

| Command            | Icon | Description                                    |
| :----------------- | :--- | :--------------------------------------------- |
| `make up-galera`   | 🌐   | Démarre le cluster Galera (3 nœuds)            |
| `make up-repli`    | 🔄   | Démarre le cluster de Réplication (3 nœuds)    |
| `make test-galera` | 🧪   | Exécute les tests fonctionnels sur Galera      |
| `make test-repli`  | 🧪   | Exécute les tests fonctionnels sur Réplication |

> [!NOTE]
> Les clusters MariaDB utilisent une image personnalisée `mariadb_ssh` et ont des ports dédiés (ex: 3511-3513 pour Galera).

### Clusters PostgreSQL HA (Patroni & PgPool-II)

Architectures PostgreSQL avancées avec failover automatique ou pooling de connexions.

| Commande             | Icon | Description                                            |
| :------------------- | :--- | :----------------------------------------------------- |
| `make patroni-up`    | 🐘   | Démarre le cluster Patroni HA (3 PG + 3 ETCD + HAProxy) |
| `make patroni-status`| 📊   | Affiche le statut du cluster Patroni                    |
| `make test-patroni`  | 🧪   | Exécute les tests fonctionnels Patroni                  |
| `make patroni-down`  | 🛑   | Arrête le cluster Patroni                               |
| `make pgpool-up`     | 🐘   | Démarre le cluster PgPool-II (3 PG + PgPool + HAProxy)  |
| `make pgpool-status` | 📊   | Affiche le statut des nœuds PgPool-II                   |
| `make test-pgpool`   | 🧪   | Exécute les tests PgPool-II (20 tests)                  |
| `make pgpool-down`   | 🛑   | Arrête le cluster PgPool-II                             |

> [!NOTE]
> Patroni construit ses images autonomes non-root depuis `scripts/patroni/Dockerfile.{etcd,postgresql,haproxy}` (construction auto avec `./mdb up patroni` ou `./mdb images build patroni`) et utilise les ports 5000 (RW) / 5001 (RO) / 7000 (Stats HTTPS) / 8008 (REST API mTLS) / 2379 (etcd mTLS). PgPool-II utilise les ports 5100 (RW) / 5101 (RO) / 8406 (Stats).

### MySQL InnoDB Cluster (Group Replication & HAProxy)

Architecture MySQL avancée avec Group Replication et routage transparent.

| Commande             | Icon | Description                                            |
| :------------------- | :--- | :----------------------------------------------------- |
| `make innodb-up`     | 🐬   | Démarre InnoDB Cluster (3 MySQL + HAProxy)              |
| `make innodb-status` | 📊   | Affiche le statut Group Replication                    |
| `make test-innodb`   | 🧪   | Exécute les tests InnoDB Cluster                        |
| `make innodb-down`   | 🛑   | Arrête InnoDB Cluster                                   |

> [!NOTE]
> InnoDB Cluster utilise les ports HAProxy 6446 (RW) et 6447 (RO). Stats : 8407. Accès direct : 4411-4413.

### MongoDB ReplicaSet

Architecture MongoDB avec ReplicaSet et routage HAProxy.

| Commande             | Icon | Description                                            |
| :------------------- | :--- | :----------------------------------------------------- |
| `make mongo-up`      | 🍃   | Démarre MongoDB 7.0 ReplicaSet (3 nœuds + HAProxy)     |
| `make mongo-status`  | 📊   | Affiche le statut du ReplicaSet MongoDB 7.0            |
| `make test-mongo`    | 🧪   | Exécute les tests MongoDB 7.0 ReplicaSet               |
| `make mongo-down`    | 🛑   | Arrête MongoDB 7.0 ReplicaSet                          |
| `make mongo8-up`     | 🍃   | Démarre MongoDB 8.0 ReplicaSet (3 nœuds + HAProxy)     |
| `make test-mongo8`   | 🧪   | Exécute les tests MongoDB 8.0 ReplicaSet               |
| `make mongo8-down`   | 🛑   | Arrête MongoDB 8.0 ReplicaSet                          |

> [!NOTE]
> MongoDB 7.0 utilise le port 27100 (HAProxy), stats 8408, accès direct 27411-27413 (`10.10.0.0/24`). MongoDB 8.0 utilise le port 27200 (HAProxy), stats 8409, accès direct 27511-27513 (`10.11.0.0/24`). Les deux imposent TLS (`requireTLS`).

### PostgreSQL Réplication, Multi-Maître & SQL Distribué (13 Piles Compose, `v2.1.0`–`v2.6.4`)

Les 13 piles PostgreSQL Compose (`pg17-baseline`, `pg-streaming`, `pg-logical`, `pg-birep`, `pg18-streaming`, `pg18-logical`, `pg18-birep`, `yt-cluster`, `pgedge`, `bucardo`, `citus`, `cockroach`, `yugabyte`) exposent `./mdb up|setup|test|down <pile>`, `make up-<pile>|setup-<pile>|test-<pile>|down-<pile>`, `<pile>-{up,down,status,logs,ps,test}`, `make lint`, `make test`, `make test-pg-extended` (T11–T18), `make bench-pg-v2`, `make bench-pg18` et `make bench-yt-cluster`. Pour `yt-cluster` ([`dbinvent/yt:1.21.3`](https://hub.docker.com/r/dbinvent/yt), [Présentation](https://dbinvent.com/30p), [`agent.md`](https://dbinvent.com/agent.md)), notez la séparation MIT ([`DBinvent/yt-cluster-lite`](https://github.com/DBinvent/yt-cluster-lite)) vs PolyForm Noncommercial 1.0.0 / Commercial (`ytserv`, `ytctl`). Consultez le [rapport Jepsen](https://dbinvent.com/cluster/articles/jepsen) (`cursor-stability`, `51` initial -> `49/49` retestées) et [pg-multimaster-et-benchmarks.md](docs/03-reference-fr/pg-multimaster-et-benchmarks.md).

**Exemple : Changer de Base de Données**

```bash
./mdb up mysql84   # Démarre MySQL 8.4 LTS (ou `make mysql84`)
./mdb up percona84 # Arrête automatiquement mysql84 puis démarre Percona 8.4 LTS
./mdb status && ./mdb lint && ./mdb doctor
```

## 🏛️ Architecture

Traefik agit comme proxy inverse sur les ports hôtes `3306` et `5432`. Il redirige le trafic vers l'instance active.

<p align="center">
  <img src="https://raw.githubusercontent.com/devicons/devicon/master/icons/traefikproxy/traefikproxy-original.svg" alt="Traefik" width="100">
</p>

```mermaid
graph TD
    subgraph "💻 Votre Machine Hôte"
        App[Votre App / Client SQL]
    end

    subgraph "🐳 Moteur Docker"
        direction LR
        subgraph "🚪 Points d'Entrée (Proxy)"
            Traefik[traefik-db-proxy<br/>Écoute sur localhost:3306 et 5432]
        end
        subgraph "🚀 Conteneur DB à la Demande"
            ActiveDB["Instance Active<br/>Port Docker Interne"]
        end
    end

    App -- "Connexion à 3306 (MySQL) ou 5432 (PostgreSQL)" --> Traefik
    Traefik -- "Route dynamiquement vers" --> ActiveDB
```

✨ **Tableau de Bord Traefik** : Pour voir ce routage en action, ouvrez votre navigateur sur [http://localhost:8080](http://localhost:8080).

## 📁 Structure du Projet

```
.
├── 📜 .env                 # Fichier des secrets (mot de passe), à créer par vous
├── 🐳 docker-compose.yml  # Définit les services mono-instance (Traefik, DBs)
├── 🐳 docker-compose-galera.yml # Définition du Cluster MariaDB Galera
├── 🐳 docker-compose-repli.yml  # Définition du Cluster MariaDB Réplication
├── 🐳 docker-compose-patroni.yml # Cluster PostgreSQL HA Patroni
├── 🐳 docker-compose-pgpool.yml  # Cluster PostgreSQL PgPool-II
├── 🚀 mdb / mdb.cmd        # Point d'entrée CLI unifié multi-OS (Linux/macOS/Windows)
├── 🚀 cmd/mdb/ & pkg/      # Source Go native (`bench`, `catalog`, `config`, `dbclient`, `docker`, `interactive`, `pki`, `report`, `runner`, `topology`, `webui`)
├── 🛠️ Makefile             # Wrapper de compatibilité déléguant à `./mdb` (plus cibles CI/tests)
├── 📂 docs/               # Portail Diataxis et registres de gouvernance
├── 📂 reports/            # Rapports de performance et de tests
├── 📚 docs/index_fr.md    # Portail de documentation (redirection dans documentation/INDEX_fr.md)
├── 📖 README.md           # Ce fichier (Documentation en anglais)
└── 📖 README_fr.md        # Version française de ce fichier
```

## 📚 Documentation

Consultez la documentation sur [multi-db-docker-env.lightpath.fr](https://multi-db-docker-env.lightpath.fr/) ou ouvrez le [Portail Diataxis](docs/index.md) :

* **[Tutoriels](docs/01-tutorials/index.md)** : Suivez les laboratoires guidés.
* **[Guides Pratiques](docs/02-how-to-guides/index.md)** : Exécutez les procédures opérationnelles et de sécurité.
* **[Référence](docs/03-reference/index.md)** : Consultez les ports, variables `.env`, options CLI et erreurs.
* **[Explications](docs/04-explanation/index.md)** : Lisez l'architecture, les ADR et les compromis.

Pour des informations détaillées, veuillez vous référer aux guides suivants :

* **[Portail Documentation FR](docs/index_fr.md)** : Point d'entrée principal FR (redirection : [INDEX_fr.md](documentation/INDEX_fr.md)).
* **[Architecture Clusters & Routage](docs/04-explications/architecture-clusters-et-routage.md)** : Topologie réseau, routage Traefik/HAProxy et quorum.
* **[Référence CLI & Makefile](docs/03-reference-fr/cli-mdb-et-makefile.md)** : Commandes `./mdb` et cibles `Makefile` (EN : [mdb-cli-and-makefile-reference.md](docs/03-reference/cli-and-scripts/mdb-cli-and-makefile-reference.md)).
* **[Scripts Utilitaires](docs/03-reference-fr/scripts-utilitaires.md)** : Backup, restauration, PKI et scripts utilitaires.
* **[Déployer Standalone & Clusters](docs/02-guides-pratiques/deploiement/deployer-standalone-et-clusters.md)** : Standalone, Patroni HA, PgPool-II, InnoDB Cluster et MongoDB ReplicaSet.
* **[PostgreSQL Multi-Maître & Benchmarks](docs/03-reference-fr/pg-multimaster-et-benchmarks.md)** : 13 piles PostgreSQL, matrice `T11`–`T18` et benchmarks V2.
* **[Suites de Test](docs/03-reference-fr/suites-de-tests.md)** : Cas de test, assertions et rapports.
* **[Produits Supportés & EOL](docs/03-reference-fr/produits-supportes-et-eol.md)** : Matrice complète des moteurs, versions et ports.
* **[Remédier Bascule & Quorum](docs/02-guides-pratiques/gestion-incidents/remedier-bascule-et-quorum.md)** : Bootstrap Galera, bascule Patroni et réparation réplication.
* **[TLS, PKI & Limites TDE](docs/02-guides-pratiques/securite/configurer-tls-pki-et-limites-tde.md)** : Configuration PKI X.509 unifiée et frontières TDE.
* **[TDE & Chiffrement](docs/03-reference-fr/tde-et-chiffrement.md)** : Couches de chiffrement stockage et matrice KMS des cinq familles.
* **[Gouvernance & Registres](AGENTS.md)** : Règles du projet, [Action Logbook](docs/ACTION_LOGBOOK.md) et [RCA Register](docs/RCA_REGISTER.md).

## 💡 Flux de Travail Typique

```mermaid
graph TD
    A[Début] --> B{Choisir Version DB};
    B --> C[Ex: ./mdb up mysql84];
    C --> D{Lancement MySQL 8.4};
    D --> E[Travailler avec la DB];
    subgraph "Actions Possibles"
        direction LR
        F[Utiliser ./mdb client]
        G[Vérifier logs: ./mdb logs]
        H[Vérifier état: ./mdb status]
    end
    E --> F & G & H;
    H --> I[Arrêter l'Environnement];
    I --> J[./mdb down];
    J --> K[Fin];
```

1. **Choisissez et démarrez une version** : `./mdb catalog` puis `./mdb up mysql84` (ou `mdb.cmd up mysql84` sous Windows).
2. **(Optionnel) Générez votre `~/.my.cnf`** (avec sauvegarde `.bak` `0600`) : `./mdb mycnf`.
3. **Connectez-vous avec le shell adaptatif** : `./mdb client` (`mariadb`, `psql`, `mongosh`, `cockroach` ou `ysqlsh`).
4. **Vérifiez les logs ou changez de moteur** : `./mdb logs`, `./mdb status` ou `./mdb up mariadb114`.
5. **Arrêtez tout** : `./mdb down` (ou `make stop`).

## 🚀 Pipeline de Release (GitHub Actions)

Les releases utilisent [`.github/workflows/release.yml`](.github/workflows/release.yml) sur push de tag `v*.*.*` ou `workflow_dispatch`. Le mode dry-run reste actif par défaut (`publish=true` pour publier).

Le workflow `.github/workflows/docker_publish.yml` publie les images Docker Hub multi-arch `linux/amd64` et `linux/arm64` après chaque release. Consultez [Pipeline de release GitHub Actions](docs/04-explications/pipeline-release-github-actions.md) pour les jobs, [`scripts/release_notes.py`](scripts/release_notes.py), les secrets et le déploiement documentaire.

## 🔧 Dépannage & Notes de Performance

### Avertissement et repli `io_uring` EPERM

Si un hôte Linux active `kernel.io_uring_disabled=2`, les logs MySQL ou MariaDB affichent :

```text
io_uring_queue_init() failed with EPERM — kernel has io_uring_disabled=2.
```

- **Impact** : Aucun dysfonctionnement. Le moteur de base de données bascule automatiquement et de manière transparente sur `libaio` pour l'I/O asynchrone.
- **Action requise** : Aucune pour les environnements de développement ou de test.
- **Optimisation des performances (Optionnelle)** : Si vous avez besoin des performances I/O maximales de `io_uring`, activez-le sur votre système hôte :

  ```bash
  sudo sysctl -w kernel.io_uring_disabled=0
  ```

  Pour rendre ce réglage persistant après redémarrage, ajoutez `kernel.io_uring_disabled = 0` dans `/etc/sysctl.conf`.

