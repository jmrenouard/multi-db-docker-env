# Huit familles d'infrastructure et 41 topologies du catalogue

Le catalogue [catalog.go](../../pkg/catalog/catalog.go) classe 36 topologies actives et 5 topologies en fin de vie (EOL) en 8 familles d'infrastructure. Chaque famille arbitre entre simplicité opérationnelle, latence de réplication et bascule automatique.

## Taxonomie architecturale

```mermaid
flowchart TB
    Cat["pkg/catalog: 36 actives + 5 EOL"] --> F1["1. Autonome (12)"]
    Cat --> F2["2. MariaDB HA Sync/Async (2)"]
    Cat --> F3["3. MySQL InnoDB GR HA (2)"]
    Cat --> F4["4. PG HA Classique et Pool (2)"]
    Cat --> F5["5. PG 17-19 Réplication (10)"]
    Cat --> F6["6. PG Multi-Maître et Sharding (3)"]
    Cat --> F7["7. NewSQL Distribué (3)"]
    Cat --> F8["8. ReplicaSets MongoDB (2)"]
```

## Compromis de conception par famille

| Famille | IDs actifs | Routage et isolation | Modèle de cohérence et bascule |
| :--- | :--- | :--- | :--- |
| 1. Autonome | `mysql97`, `mysql84`, `mariadb123`, `mariadb118`, `mariadb114`, `mariadb1011`, `percona84`, `postgres19`, `postgres18`, `postgres17`, `postgres16`, `postgres15` | Traefik v3 partagé `:3306` / `:5432` | Conteneur unique sans bascule automatique. |
| 2. MariaDB HA | `galera`, `repli` | Sous-réseaux `/24` dédiés + HAProxy | `galera` maintient un quorum WSREP synchrone (`3` nœuds). `repli` réplique en GTID asynchrone (`1` primaire, `2` réplicas). |
| 3. MySQL GR HA | `innodb`, `innodb97` | Pont interne + HAProxy + sidecar L7 `:9200` | Group Replication Paxos (`RPO=0`) et sondes HTTP L7. |
| 4. PG HA Classique | `patroni`, `pgpool` | `haproxy-patroni` (`:5000`/`5001`) ou `pgpool` (`:9999`) | `patroni` associe consensus `etcd` et bascule PG 19. `pgpool` (`4.7.4`) ajoute le pooling PG 19 et la répartition RW/RO. |
| 5. PG 17-19 Réplication | `pg17-baseline`, `pg-streaming`, `pg-logical`, `pg-birep`, `pg18-streaming`, `pg18-logical`, `pg18-birep`, `pg19-streaming`, `pg19-logical`, `pg19-birep` | Ports hôtes dédiés (`15431`–`15649`) | Compare streaming WAL, réplication logique (`FOR ALL SEQUENCES` sous PG 19) et piles bidirectionnelles sur PG 17, PG 18.7 AIO et PG 19. |
| 6. PG Multi-Maître | `pgedge`, `bucardo`, `citus` | Ports directs ou HAProxy (`15450`–`15492`) | `pgedge` (Spock `5.0.15`/PG 19) et `bucardo` (`5.6.0`/PG 18, incompatible PG 19 `escape_string_warning`) répliquent en écriture. `citus` (`15.0.0`/PG 19) répartit les tables entre coordinateur et workers. |
| 7. NewSQL Distribué | `cockroach`, `yugabyte`, `yt-cluster` | Ports dédiés + HAProxy (`15470`–`15489`, `5491`–`5493`) | SQL distribué Raft (`cockroach` `26.4`, `yugabyte` `2026.1.3.3`) et PG 18.7 actif-actif (`yt-cluster` `1.21.23`). |
| 8. ReplicaSets MongoDB | `mongo`, `mongo8` | `/24` interne + HAProxy (`:27100` / `:27200`) | ReplicaSet `rs0` à 3 nœuds avec `keyFile`, TLS et `majority`. |

## Garde-fous sur les topologies en fin de vie

Cinq profils autonomes expirés (`mysql57`, `mysql80`, `mysql96`, `mariadb106`, `percona80`) gardent le statut `eol` avec un remplacement explicite. Le résolveur du catalogue bloque le démarrage avec le code de sortie `1`.

## Documentation associée

- Détails des topologies : [Matrice des topologies et des ports](../03-reference-fr/matrice-topologies-et-ports.md)
- Cycle de vie produits : [Produits supportés et EOL](../03-reference-fr/produits-supportes-et-eol.md)
- Internes de routage : [Architecture des clusters et routage](architecture-clusters-et-routage.md)
