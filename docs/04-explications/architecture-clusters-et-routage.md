# Architecture des clusters, routage et internes

Conception réseau, routage Traefik/HAProxy, amorçage Galera, réplication GTID et sondes L7 InnoDB.
Voir [Produits supportés](../03-reference-fr/produits-supportes-et-eol.md) pour les ports et adresses IP.

## Routage standalone et clusters HA

Traefik v3 (`traefik:v3`) expose un seul profil autonome à la fois sur `3306` (MySQL/MariaDB/Percona) ou `5432` (PostgreSQL).
HAProxy LTS (`mode tcp`) route plusieurs clusters HA simultanément sur des ports dédiés RW/RO.

```mermaid
graph TD
    Client["Client / App"] -->|Port 3307| LB["HAProxy LB 10.6.0.100"]
    subgraph Galera_Cluster ["Cluster Galera 10.6.0.0/24"]
        LB -->|"LB / Sonde"| G1["galera_01 10.6.0.11:3306"]
        LB -->|"LB / Sonde"| G2["galera_02 10.6.0.12:3306"]
        LB -->|"LB / Sonde"| G3["galera_03 10.6.0.13:3306"]
        G1 <-->|"Sync 4567, 4568, 4444"| G2
        G2 <-->|"Sync 4567, 4568, 4444"| G3
        G3 <-->|"Sync 4567, 4568, 4444"| G1
    end
```

```mermaid
graph TD
    Client_W["Client Écriture"] -->|Port 3406| LB["HAProxy LB 10.5.0.100"]
    Client_R["Client Lecture"] -->|Port 3407| LB
    subgraph Replication_Topology ["Réplication GTID 10.5.0.0/24"]
        LB -->|Écritures| M1["mariadb_01 Primaire 10.5.0.11"]
        LB -->|Lectures RR| S1["mariadb_02 Réplica 1 10.5.0.12"]
        LB -->|Lectures RR| S2["mariadb_03 Réplica 2 10.5.0.13"]
        M1 --"Async GTID"--> S1
        M1 --"Async GTID"--> S2
    end
```

- **Patroni & PgPool-II** : Patroni associe `etcd1`–`3` (consensus mTLS `:2379`), `node1`–`3` (PG 19, REST mTLS `:8008`) et `haproxy-patroni` (`resolvers docker`, `5000`/`5001`/`7000` HTTPS).
  PgPool-II `4.7.4` (`10.8.0.20:9999`) ajoute pooling (`num_init_children=32`, `max_pool=4`, `connection_cache=on`) et répartition de charge devant `pg_node1`–`3` (PG 19).
- **InnoDB Cluster & MongoDB RS** : `innodb` (`10.9.0.0/24`) et `innodb97` (`10.12.0.0/24`) combinent Group Replication (`gtid-mode=ON`, `binlog-format=ROW`, `require_secure_transport=ON`) et sidecars L7 (`:9200`).
  `mongo` (`10.10.0.0/24`) et `mongo8` (`10.11.0.0/24`) exécutent un ReplicaSet `rs0` (priorités `2`/`1`, `keyFile`, `majority`).
- **Observabilité** : `conf/gcustom_1.cnf`–`3` et `conf/custom_1.cnf`–`3` activent Performance Schema (`performance_schema = ON`) et les requêtes lentes (`long_query_time = 2.0`, `log_slow_rate_limit = 5`, `/var/lib/mysql/*.slow`).

## Internes d'amorçage Galera, réplication GTID et sondes L7

- **Amorçage Galera (`scripts/start_mariadb.sh`)** : `MARIADB_GALERA_BOOTSTRAP=1` force `safe_to_bootstrap: 1` dans `grastate.dat` et ajoute `--wsrep-new-cluster` sur `galera_01` si aucun pair (`10.6.0.12`, `10.6.0.13`) ne répond sur `4567`, avec `conf/gcustom_*` (`wsrep_on=ON`, `libgalera_smm.so`, `gcomm://10.6.0.11,10.6.0.12,10.6.0.13`).
- **Réplication GTID (`scripts/setup_repli.sh`)** : exécute `STOP SLAVE;` et `RESET SLAVE ALL;`, diffuse `mariadb-dump --all-databases --master-data=1` depuis `10.5.0.11:3411` avec injection `sed`, puis active `read_only=ON` et `gtid_strict_mode=ON` (`binlog_expire_logs_seconds=172800`, `proxy_protocol_networks`, `conf/ssl.cnf` monté sur `/etc/mysql/ssl/:ro`).
- **Sondes L7 InnoDB (`scripts/innodb/gr_healthcheck.py`, `conf/haproxy-innodb.cfg`)** : HAProxy sonde `/rw/%[srv_name]` et `/ro/%[srv_name]` toutes les `2s` (`rise 2`, `fall 2`, `timeout check 4s`, `on-marked-down shutdown-sessions`).
  `/health` vérifie la disponibilité, `/rw/<nœud>` exige `ONLINE` + `PRIMARY` + `@@read_only=0` + `@@super_read_only=0`, et `/ro/<nœud>` exige `ONLINE` + (`SECONDARY` ou `group_replication_single_primary_mode=OFF`).
