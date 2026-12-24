# Produits supportés et matrice EOL

Moteurs actifs, composants d'infrastructure et versions décommissionnées ([catalog.go](../../pkg/catalog/catalog.go)).

## Moteurs standalone et clusters actifs

| Moteur | Version | Image Docker | Port | Fin de support / EOL |
|---|---|---|---|---|
| MySQL | `9.7` LTS | `mysql:9.7` | `3306` / `innodb97` (`4911`–`4913`, LB `6946`/`6947`/`8410`) | `2031-04-30` (Ext. `2034-04-30`) |
| MySQL | `8.4` LTS | `mysql:8.4` | `3306` / `innodb` (`4411`–`4413`, LB `6446`/`6447`/`8407`) | `2029-04-30` (Ext. `2032-04-30`) |
| MariaDB | `12.3` LTS | `mariadb:12.3` | `3306` | `2029-06-12` |
| MariaDB | `11.8` LTS | `mariadb:11.8` | `3306` / `galera` (`3511`–`3513`) / `repli` (`3411`–`3413`) | `2028-06-04` |
| MariaDB | `11.4` LTS | `mariadb:11.4` | `3306` | `2029-05-29` |
| MariaDB | `10.11` LTS | `mariadb:10.11` | `3306` | `2028-02-16` |
| Percona Server | `8.4` LTS | `percona/percona-server:8.4` | `3306` | `2029-04-30` |
| PostgreSQL | `19` | `postgres:19` | `5432` / `pg19-*` / `patroni` / `pgpool` | `2031-11-13` |
| PostgreSQL | `18` | `postgres:18` | `5432` / `pg18-*` / `bucardo` | `2030-11-14` |
| PostgreSQL | `17` | `postgres:17` | `5432` / `pg17-baseline` | `2029-11-08` |
| PostgreSQL | `16` | `postgres:16` | `5432` | `2028-11-09` |
| PostgreSQL | `15` | `postgres:15` | `5432` | `2027-11-11` |
| MongoDB | `8.0` LTS | `mongo:8.0` | `mongo8` (`27200`, `27511`–`27513`, stats `8409`) | `2029-10-31` |
| MongoDB | `7.0` | `mongo:7.0` | `mongo` (`27100`, `27411`–`27413`, stats `8408`) | `2027-08-31` |

- **Piles PG distribuées / multi-maître** : `pg17-baseline`, `pg-streaming`, `pg-logical`, `pg-birep`, `pg18-streaming`, `pg18-logical`, `pg18-birep`, `pg19-streaming`, `pg19-logical`, `pg19-birep`, `yt-cluster` (`dbinvent/yt:1.21.23`, PG `18.7`), `pgedge` (Spock `5.0.15`, PG `19`), `bucardo` (`5.6.0`, PG `18`), `citus` (`15.0.0-pg19`), `cockroach` (`latest-v26.4`), `yugabyte` (`2026.1.3.3-b3`).
- **Licences `yt-cluster`** : cœur MIT [`DBinvent/yt-cluster-lite`](https://github.com/DBinvent/yt-cluster-lite) mono-BDD et `ytserv`/`ytctl` PolyForm Noncommercial `1.0.0` / Commercial ([Jepsen `1.20.1`](https://dbinvent.com/cluster/articles/jepsen) `49/49`, `cursor-stability`).

## Infrastructure et 32 images E2E (`./mdb images`)

| Composant | Image | Rôle | Ports |
|---|---|---|---|
| Traefik | `traefik:v3` | Proxy inverse standalone | `3306`, `5432`, `8088` |
| HAProxy | `haproxy:lts` / `haproxy:lts-alpine` | Répartiteur TCP clusters HA | Selon topologie |
| ETCD | `quay.io/coreos/etcd:v3.5.17` | Consensus Patroni (`scripts/patroni/Dockerfile.etcd`) | `2379`, `2380` |
| Console Web (`./mdb ui`) | Binaire Go (`html/template` + JS natif) | Administration 32 solutions, SQL, Admin GR, Ops | `127.0.0.1:8090` |

`./mdb images list|build|pull|check` (`make build-images`, `make pull-images`, `make check-images`) gère les **32** images E2E (`8` builds personnalisés : `mariadb_ssh:004`, `multi-db-bucardo-pg18:latest`, `multi-db-bucardo-daemon:latest`, `patroni-rhel8-etcd:latest`, `patroni-rhel8-postgresql:latest`, `patroni-rhel8-haproxy:latest`, `multi-db-pgpool:latest`, `multi-db-pgbench-sysbench:latest`, et `24` images upstream épinglées).

## Versions décommissionnées (Fin de vie / EOL)

`./mdb up <eol>` et les cibles `Makefile` retournent `exit 1` avec la date EOL et le remplacement (`./mdb catalog --eol`).

| Produit | Image retirée | Date EOL | Remplacement recommandé |
|---|---|---|---|
| MySQL `5.7` | `mysql:5.7` | `2023-10-31` (Ext. `2026-10-31`) | `make mysql84` ou `make mysql97` |
| MySQL `8.0` | `mysql:8.0` | `2026-04-30` | `make mysql84` (`make innodb-up`) ou `make mysql97` |
| MySQL `9.6` | `mysql:9.6` | `2026-04-21` | `make mysql97` |
| MariaDB `10.6` | `mariadb:10.6` | `2026-07-06` | `make mariadb1011`, `make mariadb114` ou `make mariadb123` |
| Percona `8.0` | `percona/percona-server:8.0` | `2026-04-30` | `make percona84` |
| Traefik `v2.11` | `traefik:v2.11` | `2026-09-07` | `traefik:v3` |
| HAProxy `2.9` | `haproxy:2.9-alpine` | `2025-03-21` | `haproxy:lts-alpine` / `haproxy:lts` |

Voir [Configurer TLS, PKI et limites TDE](../02-guides-pratiques/securite/configurer-tls-pki-et-limites-tde.md) et [Référence (FR)](index.md).
