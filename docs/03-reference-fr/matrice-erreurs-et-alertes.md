# Matrice des erreurs et des alertes

Erreurs observées et guides d'intervention associés.

| Symptôme / Erreur | Périmètre | Cause | Guide |
|---|---|---|---|
| `decommissioned ... reached EOL` (code `1`) | `./mdb up`, `Makefile` | Fin de vie (`mysql57`, `mysql80`, `mysql96`, `mariadb106`, `percona80`). | [Déploiement](../02-guides-pratiques/deploiement/deployer-standalone-et-clusters.md) |
| Conflit de port `3306` ou `5432` | Autonome | Un conteneur autonome actif occupe le port. | [Sauvegarde et bascule](../02-guides-pratiques/exploitation/sauvegarder-restaurer-et-changer-moteur.md) |
| `suite tests/test_<env>.sh not found` | `./mdb test --suite` | Aucun script de suite pour autonome ou `pg17-baseline`. | [Déploiement](../02-guides-pratiques/deploiement/deployer-standalone-et-clusters.md) |
| `wsrep_cluster_status=Non-Primary` | `galera` | Arrêt total ou coupure avec perte de quorum. | [Bascule et quorum](../02-guides-pratiques/gestion-incidents/remedier-bascule-et-quorum.md) |
| Absence de `Leader` dans `patronictl list` | `patroni` | Leader arrêté ou bail etcd expiré. | [Bascule et quorum](../02-guides-pratiques/gestion-incidents/remedier-bascule-et-quorum.md) |
| `SQLSTATE 57014` ou timeout d'écriture | `cockroach`, `yugabyte`, `mongo` | La perte de `2/3` nœuds `RF=3` bloque les écritures. | [Bascule et quorum](../02-guides-pratiques/gestion-incidents/remedier-bascule-et-quorum.md) |
| `SQLSTATE 23505`, `23503`, `55000` | `pg-birep`, `bucardo`, `pgedge` | Conflit de clé primaire, course FK ou mise à jour sans clé. | [Bascule et quorum](../02-guides-pratiques/gestion-incidents/remedier-bascule-et-quorum.md) |
| Échec `mdb pki verify` ou `openssl verify` | `ssl/`, `certs_patroni/` | Certificat expiré, SAN invalide ou clé hors mode `0600`. | [TLS et TDE](../02-guides-pratiques/securite/configurer-tls-pki-et-limites-tde.md) |
| Volumes Docker non chiffrés | Toutes piles | Aucun KMS externe (`OpenBao`/`KMIP`) ni TDE actif. | [TLS et TDE](../02-guides-pratiques/securite/configurer-tls-pki-et-limites-tde.md) |
| Timeout sur `127.0.0.1:8407` ou `:8410` | Boucle WSL2 Windows | Le TCP hôte bloque sans pont `socat` `/haproxy-stats`. | [Admin Web UI](../02-guides-pratiques/exploitation/administrer-clusters-avec-webui.md) |
| `HTTP 409` sur `POST /api/admin/gr/action` (`stop_gr`) | `innodb`, `innodb97` | Garde quorum (`<= 2` membres en ligne) sans `force=true`. | [Admin Web UI](../02-guides-pratiques/exploitation/administrer-clusters-avec-webui.md) |
| Backend HAProxy `DOWN` (`L7STS` HTTP `503`) | `innodb`, `innodb97` | Nœud `OFFLINE`, `RECOVERING`, `ERROR` ou `super_read_only=1` (`:9200`). | [Admin Web UI](../02-guides-pratiques/exploitation/administrer-clusters-avec-webui.md) |

## Limites empiriques `SQLSTATE` PostgreSQL

| `SQLSTATE` | Piles | Cause empirique et contournement |
|---|---|---|
| `55000` | `pg-birep`, `yt-cluster-async` | `UPDATE`/`DELETE` sans clé (`pgbench_history`) ou verrou `recon` (`sbtest1..4`). |
| `23505` | `pg-birep`, `pgedge`, `bucardo`, `yb`, `crdb` | Collision `SERIAL`/`UNIQUE` (`T18`). Utilisez `uuidv7()`, pas décalés ou `snowflake`. |
| `23503` | `bucardo` | Course FK asynchrone (`T13`). Utilisez une pile synchrone ou Raft. |
| `0A000` | `citus`, `yugabyte`, `yt-cluster` | `ADD PK`/`SERIAL`/`vector` (`citus`), `LISTEN`/`NOTIFY` (`yb`) ou `SAVEPOINT` (`yt`) refusés. |
| `XCEXF` | `cockroach` | `CREATE TEMP TABLE` bloqué sans `experimental_enable_temp_tables='on'`. |
| `42601` | `cockroach`, `pg18-*` | `LISTEN` absent (`crdb`) ou `REFRESH SEQUENCES` invalide avant PG 19. |
| `40001` | `cockroach`, `yt-cluster` | Conflit `WriteTooOldError` ou `UNIQUE`, repris côté client (`--max-tries=200`). |
| `42501` | `pgedge`, `cockroach` | `output_plugin_libraries` manquant (`pgedge`) ou restriction `root` (`cockroach-rc`). |
| `54000` | `pgedge` | Locale `SQL_ASCII` rejetant `chr()` dans `T14` hors UTF-8. |
| `57P03` | `yt-cluster` | La perte de `2/3` nœuds (`YT-E1852`) bloque les écritures sans quorum. |

Consultez [PG Multi-Maître et benchmarks](pg-multimaster-et-benchmarks.md) pour les benchmarks et matrices `T11`–`T18`.
