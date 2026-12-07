# Explications et architecture

Cette section présente la conception globale et les choix techniques du
laboratoire `multi-db-docker-env`.

## Notes d'architecture

- [Architecture des clusters, routage et internes](architecture-clusters-et-routage.md) — Topologies Galera, GTID, Patroni, PgPool-II, InnoDB GR, MongoDB, PFS et sondes L7.
- [Huit familles d'infrastructure et 37 topologies](huit-familles-infrastructure.md) — Taxonomie des 8 familles, 32 piles actives et 5 garde-fous EOL.
- [Architecture de la console Web et des sondes GR](architecture-webui-et-healthchecks-gr.md) — Serveur Go `html/template`, JS natif, sondes HAProxy L7 Group Replication et pont `socat` WSL2.
- [Pipeline de release et publication Docker Hub (GitHub Actions)](pipeline-release-github-actions.md) — Workflows `release.yml`, `docker_publish.yml`, `docs-publish.yml`, `release_notes.py` et matrice des secrets.

## Références associées

- [Produits supportés et EOL](../03-reference-fr/produits-supportes-et-eol.md) — Moteurs actifs, dates EOL, 31 images E2E.
- [Référence PostgreSQL multi-maître](../03-reference-fr/pg-multimaster-et-benchmarks.md) — 13 piles PG, benchmarks `PG_SCALE=2`, `T11`–`T18`, `SQLSTATE`.
- [Référence TDE et chiffrement](../03-reference-fr/tde-et-chiffrement.md) — Portée des tests PKI et chiffrement au repos.
