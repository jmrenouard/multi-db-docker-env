# Explications et architecture

Cette section présente la conception globale et les choix techniques du
laboratoire `multi-db-docker-env`.

## Notes d'architecture

- [Architecture de la console Web et des sondes GR](architecture-webui-et-healthchecks-gr.md) — Serveur Go `html/template`, JS natif, sondes HAProxy L7 Group Replication et pont `socat` WSL2.
- [Pipeline de release et publication Docker Hub (GitHub Actions)](pipeline-release-github-actions.md) — Workflows `release.yml`, `docker_publish.yml`, `docs-publish.yml`, `release_notes.py` et matrice des secrets.

## Guides d'architecture français

- [Support PostgreSQL et Patroni](../../documentation/postgresql_support_fr.md) — Comparaison autonome, Patroni HA et PgPool-II.
- [Réplication PostgreSQL multimaître](../../documentation/pg_multimaster_fr.md) — Topologies BDR/logique, Bucardo et Citus.
- [Cluster InnoDB MySQL 8.4 et 9.7](../../documentation/innodb_cluster_fr.md) — Group Replication, sondes HAProxy L7 et console Web `./mdb ui`.
- [Replica Set MongoDB](../../documentation/mongo_replicaset_fr.md) — Quorum à trois nœuds et bascule primaire.
- [Limites du chiffrement TDE](../../documentation/tde_encryption_fr.md) — Portée des tests PKI et chiffrement en laboratoire.
