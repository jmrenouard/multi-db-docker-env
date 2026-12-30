# Déployer les profils autonomes et clusters

## Prérequis

- Vérifiez le démon Docker et Docker Compose v2.
- Libérez les ports cibles (`3306`, `5432`, `27017`, `6446`, `6946`).

## Procédure

1. Exécutez la vérification locale avant chaque déploiement.

```bash
./mdb doctor
```

2. Listez les profils actifs pour bloquer les conflits de ports.

```bash
./mdb catalog --all
./mdb status all
```

3. Démarrez une base autonome puis arrêtez ce profil avant Galera.

```bash
./mdb up mariadb114
./mdb down mariadb114
```

4. Démarrez Patroni (`docker-compose-patroni.yml`) ou Galera (`docker-compose-galera.yml`).

```bash
./mdb up patroni
./mdb down patroni
make bootstrap-galera
```

5. Démarrez le cluster MySQL 9.7 (`docker-compose-innodb97-cluster.yml`) avec ses certificats TLS.

```bash
./mdb up innodb97
./mdb status innodb97
```

6. Construisez ou vérifiez les images Patroni et PgPool-II ou MongoDB selon le besoin.

```bash
./mdb images build patroni
./mdb images check
psql -h 127.0.0.1 -p 9999 -U postgres -c "SHOW pool_nodes;"
mongosh --tls --tlsAllowInvalidCertificates --host 127.0.0.1 --port 27100
```

> [!CAUTION]
> Arrêtez tous les services avant le nettoyage des volumes.
> La commande `make clean-data` supprime les répertoires de données locaux.

## Vérification

Exécutez `./mdb status all` et `./mdb test innodb97 --suite`.
Pour `repli`, vérifiez `Slave_IO_Running` et `Slave_SQL_Running` avec `SHOW SLAVE STATUS\G`.
Vérifiez le statut sain de chaque conteneur.

## Retour arrière

Exécutez `./mdb down all` pour arrêter tous les conteneurs du laboratoire.
Consultez [la référence des produits](../../03-reference-fr/produits-supportes-et-eol.md).
