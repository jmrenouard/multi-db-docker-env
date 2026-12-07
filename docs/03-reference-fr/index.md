# Référence (FR)

Matrices produits, chiffrement TDE, CLI `./mdb`, scripts et suites de tests.

| Domaine | Document | Contenu |
|---|---|---|
| Topologies & Ports | [Matrice des topologies et des ports](matrice-topologies-et-ports.md) | 32 environnements actifs, ports, sous-réseaux, 5 EOL. |
| Environnement & TLS | [Matrice variables et TLS PKI](matrice-environnement-et-tls.md) | Clés `.env`, certificats X.509 et modes `0600`. |
| Erreurs & Alertes | [Matrice des erreurs et alertes](matrice-erreurs-et-alertes.md) | Signatures d'incidents, `SQLSTATE` et guides liés. |
| Produits & EOL | [Produits supportés et EOL](produits-supportes-et-eol.md) | Versions actives, dates EOL, 31 images E2E. |
| Chiffrement | [Référence TDE et chiffrement](tde-et-chiffrement.md) | Modèle 3 couches, `DEK`/`KEK`, matrice par moteur. |
| CLI & Makefile | [CLI `./mdb` et Makefile](cli-mdb-et-makefile.md) | Commandes `./mdb`, cibles `Makefile`, codes de sortie. |
| Web UI & API | [Référence API Web UI et Administration](reference-api-webui-et-admin.md) | Options `./mdb ui`, API `?env=<id>`, `test_db`, proxies. |
| PG Multi-Maître | [PG Multi-Maître et benchmarks](pg-multimaster-et-benchmarks.md) | 13 piles PG, `PG_SCALE=2`, `T11`–`T18`, `v2.6.0`, `SQLSTATE`. |
| Scripts | [Scripts utilitaires](scripts-utilitaires.md) | Sauvegarde, PKI, configuration, audit et rapports. |
| Suites de tests | [Suites de tests](suites-de-tests.md) | `T2`, `test_config`, Galera, Repli, Patroni, PgPool. |
| Release CI | [Référence pipeline de release](reference-pipeline-release.md) | Workflows GitHub Actions, binaires Go, Docker Hub, docs. |

Voir aussi [l'accueil français](../index_fr.md), les [guides pratiques](../02-guides-pratiques/index.md) et les [explications](../04-explications/index.md).
