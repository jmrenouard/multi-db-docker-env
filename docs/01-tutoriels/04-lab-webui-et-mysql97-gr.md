# Tutoriel 4 : Console Web locale et MySQL 9.7 Group Replication

Déployez le cluster MySQL 9.7 Group Replication (`innodb97`), ouvrez la console
Web locale `./mdb ui` et injectez la base `sakila`.

## Prérequis

- Docker Engine ou Docker Desktop actif avec Docker Compose v2 et 4 Go de RAM
  libres.
- Ports locaux libres : `4911` à `4913`, `6946`, `6947`, `8090` et `8410`.
- Sous-module `test_db` initialisé dans le dépôt local.

## Étapes

1. Vérifiez l'environnement local et initialisez le sous-module `test_db`.

```bash
./mdb doctor
git submodule update --init test_db
```

Sortie attendue : `./mdb doctor` affiche `OK` pour Docker et Compose. Le
dossier `test_db/sakila` contient les fichiers SQL du jeu de données.

2. Démarrez le cluster MySQL 9.7 (`docker-compose-innodb97-cluster.yml`) et
   vérifiez les conteneurs.

```bash
./mdb up innodb97
./mdb status innodb97
```

Sortie attendue : `./mdb up innodb97` génère les certificats dans
`ssl/innodb97/`, démarre `mysql97_node1`, `mysql97_node2`, `mysql97_node3` et
`haproxy_innodb97`, puis amorce Group Replication. Les trois nœuds affichent
l'état `ONLINE`.

3. Lancez la console Web locale sur `127.0.0.1:8090`.

```bash
./mdb ui innodb97 --port 8090
```

Sortie attendue : le terminal affiche
`Serving mdb Web UI (innodb97) at http://127.0.0.1:8090 (Ctrl+C to stop)`.

4. Ouvrez `http://127.0.0.1:8090/` dans votre navigateur et cliquez sur **FR**
   dans la barre supérieure.

Sortie attendue : la **Vue d'ensemble** affiche HAProxy (RW `6946`, RO `6947`,
Stats `8410`) ainsi que les trois nœuds MySQL 9.7 `ONLINE`. Le bouton **Stats**
ouvre `/haproxy-stats`, même sous Windows WSL2. Le bouton **Aide: ON** masque
ou rétablit les textes d'aide et infobulles.

5. Ouvrez l'onglet **Workbench SQL** pour exécuter une requête sur deux nœuds
   distincts.

- Sélectionnez l'onglet `mysql97_node1` et exécutez `SELECT @@hostname, @@read_only;`
  avec `Ctrl+Enter`.
- Sélectionnez l'onglet `mysql97_node2` et exécutez la même requête.
- Sélectionnez `HAProxy RW` puis `HAProxy RO` pour observer le routage.

Sortie attendue : chaque onglet conserve son propre éditeur, sa base active et
son historique. `mysql97_node1` renvoie `read_only = 0` et `mysql97_node2`
renvoie `read_only = 1`.

6. Ouvrez l'onglet **Bases test_db** et cliquez sur **Inject** pour `sakila`.

Sortie attendue : le serveur copie `test_db/sakila` sur le nœud primaire,
charge le schéma et les données, puis confirme la présence de `sakila` sur les
trois nœuds (`3/3`).

7. Arrêtez le serveur Web avec `Ctrl+C`, lancez la suite de tests puis arrêtez
   le laboratoire.

```bash
./mdb test innodb97 --suite
./mdb down innodb97
```

Sortie attendue : la suite valide Group Replication, le routage HAProxy et
l'isolation d'écriture, puis `./mdb down innodb97` supprime les conteneurs et
volumes.

## Prochaine étape

- Passez au [guide d'administration par console Web](../02-guides-pratiques/exploitation/administrer-clusters-avec-webui.md).
- Consultez [l'architecture de la console Web et des sondes GR](../04-explications/architecture-webui-et-healthchecks-gr.md).
- Parcourez la procédure [Déployer les profils autonomes et clusters](../02-guides-pratiques/deploiement/deployer-standalone-et-clusters.md).
