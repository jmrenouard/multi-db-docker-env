# Référence API Web UI et Administration

Source : [commands_ui.go](../../cmd/mdb/commands_ui.go) et [server.go](../../pkg/webui/server.go).

## Lancement CLI et options

```bash
./mdb ui [env] [--port 8090] [--stats-port N] [--test-db test_db]
```

| Option / Argument | Défaut | Contraintes | Rôle |
| :--- | :--- | :--- | :--- |
| `[env]` | Détection auto (`innodb97` ou `innodb`) | ID actif du catalogue | Profil ciblé au démarrage. |
| `--port` | `8090` | Entier `1`–`65535` | Port HTTP local (`127.0.0.1`). |
| `--stats-port` | Défaut du profil (`8407` / `8410`) | Entier `0`–`65535` | Surcharge du port stats HAProxy. |
| `--test-db` | `test_db` | Chemin local | Dossier des jeux `test_db`. |

## Sécurité et limites d'exécution

| Contrôle | Valeur | Portée |
| :--- | :--- | :--- |
| Adresse d'écoute | `127.0.0.1:<port>` | Boucle locale uniquement. |
| Garde `Origin` | `127.0.0.1`, `localhost`, `::1` | Rejette toute origine externe (`403`). |
| Cache HTTP | `Cache-Control: no-store` | Tous les endpoints `/api/*`. |
| Sniffing MIME | `X-Content-Type-Options: nosniff` | Toutes les réponses HTTP. |
| Limite requête SQL | Corps `64 KB`, `500` lignes, timeout `15s` | `POST /api/query`. |
| Limite tâches | `50` jobs, `200` lignes, `5m`/`10m` | Injection, cycle de vie, sauvegarde. |
| Masquage secrets | Remplace `DB_ROOT_PASSWORD` | Erreurs JSON et journaux de tâches. |

## Vues et contrôles d'en-tête

| Vue / Contrôle | Sélecteur | Capacités |
| :--- | :--- | :--- |
| `#env-select` | `#env-select` | Bascule l'environnement actif sur les vues et API (`?env=<id>`). |
| `Vue d'ensemble` | `view-overview` | Frontends/backends HAProxy ou cartes nœuds, `/haproxy-stats`, TLS, GTID. |
| `Workbench SQL` | `view-workbench` | Onglets par nœud et proxy, base cible, modèles, `Ctrl+Enter`, historique. |
| `Bases test_db` | `view-datasets` | Disponibilité `test_db`, injection et contrôle sur MySQL, MariaDB, Percona, PG. |
| `Admin` (`Admin GR`) | `view-admin` | 5 onglets (`GR Cluster`, `Processlist`, `Schemas`, `Users`, `Variables`) selon moteur. |
| `Solutions` | `view-catalog` | 32 solutions, filtres, jobs et espace à 2 onglets (`Nœuds`, `Logs Direct`). |
| `Ops & Proxies` | `view-ops` | `Sauvegarde`, `Accès client`, `Inspecteur Proxies` et `/api/ops/proxies/{ctr}/raw`. |
| `Auto 5s` / `Actualiser` | `#btn-auto`, `#btn-ref` | Active le rafraîchissement 5s ou lance un appel immédiat. |
| `Aide: ON` / `OFF` | `#btn-help-toggle` | Affiche ou masque les aides `.help-desc` et infobulles `#mdb-tooltip`. |
| `EN` / `FR` | `.seg-b` | Bascule l'interface entre anglais et français. |

## Endpoints API REST

### Télémétrie, Workbench SQL et jeux de test

| Méthode | Chemin | Requête / Paramètre | Réponse / Codes |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/status` | `[?env=<id>]` | Stats proxy, nœuds, cibles SQL (`200`, `400` sur `env` inconnu). |
| `POST` | `/api/query` | `{"env","target","database","sql"}` | Colonnes, lignes, hôte routé, `read_only`, `elapsed_ms` (`200`, `400`). |
| `GET` | `/api/datasets` | `[?env=<id>]` | Compatibilité `test_db`, schémas par nœud, jobs récents (`200`, `400`). |
| `POST` | `/api/datasets/inject` | `{"env","dataset","container"}` | Lance l'injection asynchrone MySQL/MariaDB/Percona/PG (`202`, `400`, `409`). |
| `GET` | `/api/jobs` | `Aucun` | Jobs récents d'injection `test_db` (`200`). |
| `GET` | `/api/jobs/{id}` | `{id}` | État et journaux d'un job d'injection (`200`, `404`). |
| `GET` | `/haproxy-stats` | `Aucun` | HTML HAProxy du profil initial (`200`, `502` ; `/api/ops/proxies/{ctr}/raw` multi-env). |

### Administration Group Replication et multi-moteur

| Méthode | Chemin | Requête / Paramètre | Réponse / Codes |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/admin/gr` | `[?env=<id>]` | Détails GR, membres, alignement HAProxy ou `supported: false` (`200`). |
| `GET` | `/api/admin/gr/details` | `[?env=<id>]` | Alias de `/api/admin/gr` avec files et alignement (`200`). |
| `POST` | `/api/admin/gr/action` | `{"env","action","target","member_uuid","confirm","force"}` | `switch_primary`, `mode_multi_primary`, `mode_single_primary`, `start_gr`, `stop_gr` (`200`, `400`, `409`). |
| `GET` | `/api/admin/processlist` | `[?env=<id>&target=<node>]` | Sessions actives MySQL, PG, YugabyteDB ou MongoDB (`200`). |
| `POST` | `/api/admin/kill` | `{"env","target","thread_id","mode"}` | Annule une requête ou ferme une connexion (`200`, `400`). |
| `GET` | `/api/admin/schemas` | `[?env=<id>&target=<node>]` | Bases, encodage, tables, taille Mo (`200`). |
| `POST` | `/api/admin/schemas` | `{"env","target","action","name","charset","confirm"}` | Crée ou supprime un schéma MySQL/MariaDB/Percona (`400` PG/Mongo, `403` système). |
| `GET` | `/api/admin/users` | `[?env=<id>&target=<node>]` | Comptes, verrous et exigences TLS (`200`). |
| `POST` | `/api/admin/users` | `{"env","target","action","user","host","password","role","schema","confirm"}` | `create`, `lock`, `unlock`, `drop` MySQL (`403` sur `root`, `repl_user`). |
| `GET` | `/api/admin/variables` | `[?env=<id>&target=<node>&prefix=<p>]` | Variables globales et liste modifiable (`200`). |
| `POST` | `/api/admin/variables` | `{"env","target","name","value"}` | Applique `SET GLOBAL` autorisé (`200`, `400`). |

#### Variables `SET GLOBAL` autorisées

| Variable | Type | Valeurs ou bornes autorisées |
| :--- | :--- | :--- |
| `group_replication_consistency` | `enum` | `EVENTUAL`, `BEFORE_ON_PRIMARY_FAILOVER`, `BEFORE`, `AFTER`, `BEFORE_AND_AFTER` |
| `group_replication_flow_control_mode` | `enum` | `QUOTA`, `DISABLED` |
| `group_replication_member_expel_timeout` | `int` | `0`–`3600` |
| `group_replication_autorejoin_tries` | `int` | `0`–`2016` |
| `group_replication_member_weight` | `int` | `0`–`100` |
| `max_connections` | `int` | `10`–`10000` |

### Centre Solutions (32 environnements) et espace à 2 onglets

| Méthode | Chemin | Requête / Paramètre | Réponse / Codes |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/catalog/solutions` | `Aucun` | 32 solutions actives, moteurs, compteurs conteneurs (`200`). |
| `POST` | `/api/catalog/lifecycle` | `{"env","action","confirm"}` | Actions `up`, `stop`, `restart`, `down`, `delete`, `test` (`202`, `400`, `409`). |
| `GET` | `/api/catalog/jobs` | `Aucun` | Jobs récents du catalogue (`200`). |
| `GET` | `/api/catalog/jobs/{id}` | `{id}` | État et journaux d'un job catalogue (`200`, `404`). |
| `GET` | `/api/solution/{env}/status` | `{env}` | Nœuds, conteneurs et capacité switchover (`200`, `404`). |
| `GET` | `/api/solution/{env}/logs` | `?container=<c>&tail=<n>` | Lignes stdout/stderr pour l'onglet `Logs Direct` (`200`). |
| `POST` | `/api/solution/{env}/node-action` | `{"container","action","confirm"}` | Action `start`, `stop`, `restart` sur un conteneur (`200`, `400`). |
| `POST` | `/api/solution/{env}/switchover` | `{"target","confirm"}` | Bascule primaire pour `innodb`, `innodb97`, `patroni`, `mongo`, `mongo8` (`200`, `400`). |

### Opérations, sauvegardes, accès client et proxies

| Méthode | Chemin | Requête / Paramètre | Réponse / Codes |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/ops/backups` | `Aucun` | Archives présentes dans `./backups/` (`200`). |
| `POST` | `/api/ops/backups/create` | `{"env","database"}` | Sauvegarde logique asynchrone (`202`). |
| `POST` | `/api/ops/backups/restore` | `{"filename","env","database","confirm"}` | Restauration asynchrone sur le primaire (`202`, `400`). |
| `POST` | `/api/ops/backups/delete` | `{"filename","confirm"}` | Supprime une archive validée (`200`, `400`, `404`). |
| `DELETE` | `/api/ops/backups/{file}` | `{file}` | Supprime une archive validée (`200`, `404`). |
| `GET` | `/api/ops/jobs` | `Aucun` | Jobs récents de sauvegarde et restauration (`200`). |
| `GET` | `/api/ops/jobs/{id}` | `{id}` | État d'un job Ops (`200`, `404`). |
| `GET` | `/api/ops/access` | `[?env=<id>]` | Commandes CLI, DSN, chemin CA et `docker exec` (`200`). |
| `GET` | `/api/ops/proxies` | `Aucun` | Télémétrie live HAProxy, Traefik et PgPool-II (`200`). |
| `GET` | `/api/ops/proxies/{ctr}/raw` | `{ctr}` | HTML HAProxy nettoyé ou JSON Traefik/PgPool-II (`200`, `404`, `502`). |

## Sondes L7 Group Replication HAProxy

Les conteneurs `gr_healthcheck_innodb` (`10.9.0.21:9200`) et `gr_healthcheck_innodb97` (`10.12.0.21:9200`) exposent `scripts/innodb/gr_healthcheck.py` (cache `1s`, `inter 2s`, `rise 2`, `fall 2`).

| Endpoint | HTTP `200 OK` (`L7OK` -> `UP`) | HTTP `503` (`L7STS` -> `DOWN`) | HTTP `404` |
| :--- | :--- | :--- | :--- |
| `GET /health` | Processus sidecar actif. | — | — |
| `GET /rw/<node>` | `ONLINE`, `PRIMARY`, `@@read_only=0`, `@@super_read_only=0`. | `OFFLINE`, `RECOVERING`, `ERROR`, `SECONDARY` ou lecture seule. | Nœud inconnu. |
| `GET /ro/<node>` | `ONLINE` et (`SECONDARY` ou `single_primary_mode=OFF`). | `OFFLINE`, `RECOVERING`, `ERROR` ou écrivain Single-Primary. | Nœud inconnu. |

Consultez [Matrice des topologies et des ports](matrice-topologies-et-ports.md) et [CLI `./mdb` et Makefile](cli-mdb-et-makefile.md).
