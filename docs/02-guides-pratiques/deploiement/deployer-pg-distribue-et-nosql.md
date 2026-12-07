# Déployer PostgreSQL distribué et clusters NoSQL

Consultez la [matrice topologies et ports](../../03-reference-fr/matrice-topologies-et-ports.md) et les [huit familles d'infrastructure](../../04-explications/huit-familles-infrastructure.md) pour les ports et modèles.

## Prérequis

1. Vérifiez le démon Docker, Compose v2 et `./mdb` (`mdb.cmd`) sur l'hôte.
2. Définissez `DB_ROOT_PASSWORD` dans le fichier `.env`.
3. Libérez les ports hôte `15434` à `15549`, `5491` et `27100` à `27513`.

> [!CAUTION]
> Exécutez `./mdb down <env>` pour supprimer proprement les conteneurs de test. Ne lancez pas `make clean-data` si d'autres stacks gardent des données actives.

> [!CAUTION]
> Générez les certificats TLS locaux pour `patroni`, `pgpool`, `mongo` ou `mongo8` avant le démarrage. L'absence de certificats bloque le démarrage des conteneurs.

## Procédure

1. Exécutez le diagnostic hôte avant le déploiement.

```bash
./mdb doctor
```

2. Déployez une stack de réplication PostgreSQL 17 ou 18.6 (`pg-streaming`, `pg-logical`, `pg-birep`, `pg18-streaming`, `pg18-logical` ou `pg18-birep`).

```bash
./mdb up pg18-birep
```

3. Déployez une stack PostgreSQL multi-maître ou shardée (`pgedge`, `bucardo` ou `citus`).

```bash
./mdb up pgedge
```

4. Déployez une stack NewSQL distribuée (`cockroach`, `yugabyte` ou `yt-cluster`).

```bash
./mdb up cockroach
```

5. Déployez un ReplicaSet MongoDB 7 ou 8 (`mongo` ou `mongo8`).

```bash
./mdb up mongo8
```

6. Examinez la santé des conteneurs et les adresses de la stack active.

```bash
./mdb info <env>
```

**NOTE :** La commande `./mdb up <env>` initialise la réplication et le cluster automatiquement pour les stacks dotées d'un script de démarrage.

## Vérification

1. Vérifiez le statut des conteneurs de la stack déployée.

```bash
./mdb status <env>
```

2. Exécutez la suite de validation automatique pour l'environnement actif.

```bash
./mdb test <env>
```

3. Confirmez que chaque nœud affiche un état sain sans erreur de réplication.

## Retour arrière

1. Arrêtez et supprimez les conteneurs et volumes d'une stack.

```bash
./mdb down <env>
```

2. Vérifiez qu'aucun conteneur résiduel ne retient les ports de `<env>`.

```bash
./mdb status
```

Consultez la [référence PostgreSQL multi-maître](../../03-reference-fr/pg-multimaster-et-benchmarks.md), la [matrice erreurs et alertes](../../03-reference-fr/matrice-erreurs-et-alertes.md) et [l'architecture clusters et routage](../../04-explications/architecture-clusters-et-routage.md).
