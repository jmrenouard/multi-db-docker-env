# MySQL InnoDB Cluster (8.4 LTS et 9.7 LTS)

Clusters MySQL 8.4 LTS (`innodb`) et MySQL 9.7 LTS (`innodb97`) avec Group
Replication et TLS obligatoire. HAProxy route les connexions avec des sondes de
niveau 7.

## Architecture

```mermaid
graph TD
    Client_W["Client Écriture"] -->|"Port 6446 / 6946"| LB["HAProxy LB\n10.9.0.20 / 10.12.0.20"]
    Client_R["Client Lecture"] -->|"Port 6447 / 6947"| LB
    WebUI["Console Web ./mdb ui\n127.0.0.1:8090"] -->|"/haproxy-stats + SQL"| LB

    subgraph InnoDB_Cluster ["Cluster InnoDB : 10.9.0.0/24 (8.4) ou 10.12.0.0/24 (9.7)"]
        LB -->|"Sondes HTTP /rw et /ro"| HC["Sidecar gr_healthcheck\n.21:9200"]
        LB -->|"Trafic RW / RO"| N1["mysql_node1 / mysql97_node1\n.11:3306"]
        LB -->|"Trafic RW / RO"| N2["mysql_node2 / mysql97_node2\n.12:3306"]
        LB -->|"Trafic RW / RO"| N3["mysql_node3 / mysql97_node3\n.13:3306"]
        HC -->|"TLS VERIFY_CA"| N1
        HC -->|"TLS VERIFY_CA"| N2
        HC -->|"TLS VERIFY_CA"| N3

        N1 <-->|"Group Replication TLS"| N2
        N2 <-->|"Group Replication TLS"| N3
        N3 <-->|"Group Replication TLS"| N1
    end
```

### Comparaison des deux topologies (`innodb` vs `innodb97`)

| Attribut | `innodb` (MySQL 8.4 LTS) | `innodb97` (MySQL 9.7 LTS) |
| :--- | :--- | :--- |
| Fichier Compose | `docker-compose-innodb-cluster.yml` | `docker-compose-innodb97-cluster.yml` |
| Image Docker | `mysql:8.4` | `mysql:9.7` |
| Sous-réseau Docker | `10.9.0.0/24` | `10.12.0.0/24` |
| Nœuds MySQL (IP / Ports) | `mysql_node1..3` (`10.9.0.11..13`, `4411`–`4413`) | `mysql97_node1..3` (`10.12.0.11..13`, `4911`–`4913`) |
| Proxy HAProxy (IP) | `haproxy_innodb` (`10.9.0.20`) | `haproxy_innodb97` (`10.12.0.20`) |
| Sidecar sonde L7 GR (IP:Port) | `gr_healthcheck_innodb` (`10.9.0.21:9200`) | `gr_healthcheck_innodb97` (`10.12.0.21:9200`) |
| Ports HAProxy (RW / RO / Stats) | `6446` / `6447` / `8407` | `6946` / `6947` / `8410` |
| Certificats TLS (SAN dédiés) | `ssl/innodb/` | `ssl/innodb97/` |
| Configuration HAProxy | `conf/haproxy-innodb.cfg` | `conf/haproxy-innodb97.cfg` |

## Démarrage rapide

### 1. Démarrer le cluster MySQL 8.4 ou MySQL 9.7

```bash
# MySQL 8.4 LTS (recommandé avec ./mdb ou Makefile)
./mdb up innodb
make innodb-up

# MySQL 9.7 LTS
./mdb up innodb97
make innodb97-up
```

Le déploiement exécute automatiquement :

- La génération des certificats TLS SAN dans `ssl/innodb/` et `ssl/innodb97/` (`scripts/gen_ssl_innodb.sh`).
- Le démarrage des trois nœuds MySQL, du sidecar de sonde L7 (`gr_healthcheck_*`) et de HAProxy.
- L'initialisation Group Replication (utilisateur de réplication, amorçage du primaire et jonction des secondaires).

### 2. Vérifier le statut et ouvrir la console Web

```bash
# Statut MySQL 8.4
make innodb-status
make innodb-ps
make innodb-logs

# Statut MySQL 9.7
make innodb97-status
make innodb97-ps
make innodb97-logs

# Console Web locale (Vue d'ensemble, Workbench SQL, test_db, Admin GR, Ops)
./mdb ui innodb --port 8090
./mdb ui innodb97 --port 8090
```

Ouvrez `http://127.0.0.1:8090/` dans votre navigateur. Le bouton **Stats**
expose `/haproxy-stats` avec repli automatique `socat`, ce qui évite les
expirations TCP `127.0.0.1:8407` ou `8410` sous Windows WSL2 en mode
`mirrored`.

## Sondes HAProxy de niveau 7 conscientes de Group Replication

Les backends `mysql_primary` (RW) et `mysql_secondaries` (RO) listent les
trois nœuds en `balance roundrobin`. Ils interrogent le sidecar interne
`gr_healthcheck_innodb` (`10.9.0.21:9200`) ou `gr_healthcheck_innodb97`
(`10.12.0.21:9200`) toutes les `2 s` (`rise 2`, `fall 2`,
`on-marked-down shutdown-sessions`) :

- **`GET /rw/<node>` (`mysql_primary`)** : renvoie `HTTP 200` (`L7OK` -> `UP`)
  uniquement si `MEMBER_STATE = 'ONLINE'`, `MEMBER_ROLE = 'PRIMARY'`,
  `@@read_only = 0` et `@@super_read_only = 0`.
- **`GET /ro/<node>` (`mysql_secondaries`)** : renvoie `HTTP 200` (`L7OK` ->
  `UP`) si `MEMBER_STATE = 'ONLINE'` et si le nœud est `SECONDARY` en mode
  Single-Primary ou `PRIMARY` actif en mode Multi-Primary.
- **Exclusion automatique des nœuds `OFFLINE`** : un nœud arrêté côté Group
  Replication (`STOP GROUP_REPLICATION`) ou en `super_read_only = ON` renvoie
  `HTTP 503` (`L7STS` -> `DOWN`) dans les deux backends.
- **`GET /health`** : contrôle la vivacité du sidecar interne sur le port
  `9200` (non publié sur l'hôte).

Consultez [l'architecture de la console Web et des sondes GR](../docs/04-explications/architecture-webui-et-healthchecks-gr.md)
pour l'analyse détaillée et le diagnostic WSL2.

## Détails de connexion

```bash
# MySQL 8.4 — HAProxy Lecture-Écriture (6446) et Lecture Seule (6447)
MYSQL_PWD="$DB_ROOT_PASSWORD" mysql -h 127.0.0.1 -P 6446 -uroot
MYSQL_PWD="$DB_ROOT_PASSWORD" mysql -h 127.0.0.1 -P 6447 -uroot

# MySQL 9.7 — HAProxy Lecture-Écriture (6946) et Lecture Seule (6947)
MYSQL_PWD="$DB_ROOT_PASSWORD" mysql -h 127.0.0.1 -P 6946 -uroot
MYSQL_PWD="$DB_ROOT_PASSWORD" mysql -h 127.0.0.1 -P 6947 -uroot

# Accès direct aux nœuds (8.4 : 4411-4413, 9.7 : 4911-4913)
MYSQL_PWD="$DB_ROOT_PASSWORD" mysql -h 127.0.0.1 -P 4911 -uroot
```

## Configuration Group Replication

| Paramètre | Valeur (`innodb` 8.4) | Valeur (`innodb97` 9.7) |
| :--- | :--- | :--- |
| `gtid-mode` | `ON` | `ON` |
| `enforce-gtid-consistency` | `ON` | `ON` |
| `binlog-format` | `ROW` | `ROW` |
| `require_secure_transport` | `ON` | `ON` |
| `group-replication-group-seeds` | `mysql_node1..3:33061` | `mysql97_node1..3:33061` |

## Tests automatisés

```bash
# Suite fonctionnelle MySQL 8.4
make test-innodb

# Suite fonctionnelle MySQL 9.7
make test-innodb97
./mdb test innodb97 --suite
```

La suite valide les 10 groupes de contrôle (statut des 3 nœuds, 3 membres
`ONLINE`, connectivité HAProxy RW/RO, réplication écriture et DDL, isolation
d'écriture sur secondaires, cohérence de version, écritures concurrentes,
routage primaire et cohérence GTID). Les rapports Markdown et HTML sont écrits
dans `./reports/`.

## Nettoyage

```bash
make innodb-down
make innodb97-down
```

Ces commandes suppriment les conteneurs, les réseaux et les volumes locaux du
cluster ciblé.
