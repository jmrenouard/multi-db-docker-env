# Multi-DB Docker Environment

> **Portail français** — Déployez, testez et administrez 32 topologies MySQL,
> MariaDB, Percona, PostgreSQL et MongoDB avec `./mdb` et `./mdb ui`.

## Navigation

| Section | Objectif | Point d'entrée |
| :--- | :--- | :--- |
| **Tutoriels** | Apprendre pas à pas en lab isolé | [Tutoriels guidés](01-tutoriels/index.md) |
| **Guides pratiques** | Procédures d'exploitation et d'astreinte | [Guides pratiques](02-guides-pratiques/index.md) |
| **Référence** | Matrices produits, Makefile et tests | [Référence (FR)](03-reference-fr/index.md) |
| **Explications** | Architecture console Web, sondes GR et clusters | [Explications et architecture](04-explications/index.md) |
| **Présentation** | Vue d'ensemble et scripts | [Aperçu du projet](../README_fr.md) |

```bash
./mdb doctor
./mdb up innodb97
./mdb ui innodb97 --port 8090
./mdb down innodb97
```

Voir aussi [l'index des guides](../documentation/INDEX_fr.md), le
[pipeline de release GitHub Actions](04-explications/pipeline-release-github-actions.md),
[l'architecture des clusters](04-explications/architecture-clusters-et-routage.md) et la
[matrice TDE](03-reference-fr/tde-et-chiffrement.md).
