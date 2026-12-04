# Référence des suites de tests

Suites Bash et Python validant configuration, clusters HA, bascule et benchmarks. Les rapports sont écrits dans `reports/test_<type>_<timestamp>.[md|html]`.

## Suites principales (`tests/`)

| Suite / Commande | Périmètre | Contrôles couverts |
|---|---|---|
| `tests/test_lab.py` (`T2`) | Moteurs standalone | Cycle de vie, intégrité `employees`/`sakila`, `DB_ROOT_PASSWORD`, routage Traefik `3306`/`5432`. |
| `tests/test_config.sh` (`make test-config`) | Pré-vol et SSL | Clés `.env`, arborescence, `docker compose config`, `conf/`, permissions, chaîne/expiration SSL, profils. |
| `tests/test_galera.sh` (`make test-galera`) | Galera (9 groupes) | `wsrep_ready=ON` (`3` nœuds), écriture synchrone, auto-incrément, conflit certification, DDL, clé unique, PFS/slow log, SSL `<30j`. |
| `tests/test_repli.sh` (`make test-repli`) | Réplication | Accessibilité Maître/Esclaves, `Ssl_cipher`, `SHOW MASTER/SLAVE STATUS`, réplication Maître -> Esclaves 1/2. |
| `tests/test_haproxy_galera.sh`, `tests/test_lb_galera.sh` | HAProxy Galera | Santé backends, latence LB vs direct, persistance RR/sticky, arrêt conteneur (`docker stop`), rapport HTML. |
| `tests/test_perf_galera.sh`, `tests/test_perf_repli.sh` | Sysbench | TPS, latence `p95` et taux d'erreur en HTML. |

## Patroni (`tests/test_patroni.sh` — 11 groupes, 14 assertions)

Exécuter `./mdb test patroni --suite` (et `bash ./tests/test_failover.sh patroni` pour la bascule) :

1. État du cluster (`patronictl list` : 1 Leader + `>= 2` réplicas)
2. Connectivité HAProxy (RW `5000`, RO `5001`, `resolvers docker`, mTLS)
3. Réplication d'écriture (Primaire -> Réplicas)
4. Isolation d'écriture (`5001` rejette les écritures ; `pg_is_in_recovery()`)
5. Réplication DDL
6. Opérations CRUD (`INSERT`/`UPDATE`/`DELETE`)
7. Cohérence de version (`17.x`)
8. Cohérence de configuration (`max_connections`, `shared_buffers`, `wal_level`)
9. Statistiques HTTPS HAProxy (`https://127.0.0.1:7000/`)
10. Écritures concurrentes (`30/30`)
11. Vérification TLS/SSL (`ssl=on` et chiffrement actif)

## PgPool-II (`tests/test_pgpool.sh` — 18 groupes, 24 contrôles)

Exécuter `make test-pgpool` (ou `./mdb test pgpool --suite`) :

| # | Groupe | Vérification |
|---|---|---|
| 1–3 | Nœuds, PgPool et HAProxy | `3` nœuds PG UP, connexion pool `9999`, HAProxy RW `5100` / RO `5101`. |
| 4–7 | Réplication et LB | Synchro streaming, isolation RO réplicas, DDL, répartition de charge PgPool. |
| 8–10 | Version, WAL et slots | Version PG uniforme, `2` flux WAL, `2` slots de réplication actifs. |
| 11–14 | Concurrence, info, CRUD, stats | `30` lignes concurrentes, info PgPool, CRUD, stats HAProxy `8406`. |
| 15–18 | Pools, processus, TLS, bench | `SHOW pool_pools`/`pool_processes`, `ssl=on` sur primaire, `20/20` requêtes bench. |

Voir [Produits supportés](produits-supportes-et-eol.md) et [Scripts utilitaires](scripts-utilitaires.md).
