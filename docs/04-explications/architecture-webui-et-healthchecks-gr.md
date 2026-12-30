# Architecture de la console Web et des sondes Group Replication

Cette note explique la conception de la console Web locale `./mdb ui`.
Elle
détaille aussi les sondes HAProxy de niveau 7 pour Group Replication et le pont
`socat` sous Windows WSL2.

## Topologie globale et flux de télémétrie

```mermaid
flowchart LR
  Browser["Navigateur local\n127.0.0.1:8090"] --> WebUI["Serveur Go ./mdb ui\nhtml/template + JS natif"]
  WebUI -->|"API JSON + /haproxy-stats"| DockerExec["Docker CLI / stdin"]
  WebUI -->|"HTTP direct 1s"| HAProxy["HAProxy LTS\nRW 6446/6946 · RO 6447/6947"]
  DockerExec -->|"Repli socat WSL2"| HAProxy
  DockerExec -->|"SQL par stdin"| N1["mysql_node1 / mysql97_node1"]
  HAProxy -->|"GET /rw et /ro :9200"| GRCheck["Sidecar gr_healthcheck\n10.9.0.21 ou 10.12.0.21"]
  GRCheck -->|"SQL TLS VERIFY_CA"| N1
  GRCheck -->|"SQL TLS VERIFY_CA"| N2["mysql_node2 / mysql97_node2"]
  GRCheck -->|"SQL TLS VERIFY_CA"| N3["mysql_node3 / mysql97_node3"]
  N1 <-->|"Group Replication TLS"| N2
  N2 <-->|"Group Replication TLS"| N3
  N3 <-->|"Group Replication TLS"| N1
```

## Console Web Go unifiée (`./mdb ui`)

La commande `./mdb ui [env] [--port 8090]` démarre un serveur HTTP local lié
exclusivement à `127.0.0.1` (`NewServer`).
Le binaire Go embarque les gabarits
`html/template`, les feuilles CSS et le JS natif dans `embed.FS`.
Cette
architecture supprime toute dépendance Node.js ou CDN externe.

`DetectEnv` et le paramètre `?env=<id>` pilotent les gestionnaires unifiés
(`/api/status`, `/api/query`, `/api/datasets`, `/api/admin/*`, `/api/ops/*`) sur
les 36 environnements.
Dans le navigateur, le sélecteur `#env-select` bascule
l'état actif entre moteurs et `jobStore` borne et masque les journaux.

### Couverture fonctionnelle des six vues

| Vue | Rôle principal | Mécanismes clés |
| :--- | :--- | :--- |
| **Vue d'ensemble** | Télémétrie temps réel HAProxy et nœuds | Sondage 5 s, badges 3 couches (`MYSQL UP`, `GR ONLINE`, `FRONTEND RW/RO`), pont `/haproxy-stats` |
| **Workbench SQL** | Console SQL multi-onglets par cible | État isolé par onglet (nœuds et proxys), compatibilité multi-moteur (`?env=<id>`) |
| **Bases test_db** | Injection asynchrone de jeux de données | `sakila`, `employees`, `employees_partitioned`, `employees_objects`, `pg_employees`, `sirene` |
| **Admin** | Administration multi-moteur adaptative | 5 onglets (`GR Cluster` masqué hors InnoDB GR, `Processlist`, `Schemas`, `Users`, `Variables`) |
| **Solutions** | Centre de contrôle des 36 environnements | Filtres sur 7 moteurs, jobs cycle de vie et espace à 2 onglets (`Nœuds`, `Logs Direct`) |
| **Ops & Proxies** | Exploitation transverse et proxys | Sauvegarde/restauration `./backups/`, accès clients (`$DB_ROOT_PASSWORD`), `/api/ops/proxies/<ctr>/raw` |

Un commutateur **Aide: ON/OFF** masque ou rétablit les descriptions
contextuelles et les infobulles flottantes sur chaque métrique, badge et code
de sonde (`L7OK`, `L7STS`, `GTID`, `SRO`).
Un sélecteur **EN/FR** bascule la
langue sans recharger la page.

### Garde-fous de sécurité et choix d'architecture

| Décision | Option retenue | Compromis et justification |
| :--- | :--- | :--- |
| Exposition réseau | Écoute stricte `127.0.0.1` + contrôle `Origin` (`403`) | Bloque tout accès distant ou requête inter-origines vers l'API locale |
| Exécution SQL | Flux `stdin` dans `docker exec -i` + listes blanches | Évite l'interpolation shell et empêche le découpage d'arguments sous Windows |
| Protection quorum GR | Refus `HTTP 409` sur `STOP GR` si `<= 2` membres `ONLINE` | Exige un forçage explicite (`force=true`) pour empêcher une perte de quorum accidentelle |
| Tuning dynamique | Liste blanche stricte de 6 variables `SET GLOBAL` | Autorise le réglage à chaud de Group Replication sans ouvrir toute la configuration |
| Secrets | Variable `$DB_ROOT_PASSWORD` et masquage des journaux | Aucun mot de passe en clair dans les cartes d'accès ni dans les retours d'API |
| Prévisualisation proxy | Iframe `sandbox=""` sur `/api/ops/proxies/<ctr>/raw` | Isole le HTML natif HAProxy tout en conservant son rendu d'origine |

## Sondes HAProxy L7 Group Replication et modèle de statut à 3 couches

### Pourquoi les sondes TCP L4 échouent sur Group Replication

Une sonde HAProxy TCP de niveau 4 (`option tcp-check` sur le port `3306`)
vérifie seulement qu'un processus `mysqld` accepte une connexion TCP.
Dans
MySQL Group Replication, un nœud qui quitte le groupe (`STOP GROUP_REPLICATION`)
passe à l'état `OFFLINE` avec `super_read_only = ON`, mais son port `3306`
continue de répondre.

Avec une sonde L4 statique, HAProxy continue d'afficher ce nœud comme `UP`
(`L4OK`) et y route des écritures qui échouent.
Un routage figé sur le nœud 1
casse également après une promotion primaire ou en mode Multi-Primary.

### Sidecar HTTP L7 sans nouvelle image Docker

Chaque topologie déploie un sidecar interne non-root (`user: mysql`) sur le
port bridge interne `9200`, sans aucune image externe supplémentaire :

| Topologie | Conteneur sidecar | Adresse interne | Image réutilisée | Script monté en lecture seule |
| :--- | :--- | :--- | :--- | :--- |
| `innodb` (8.4) | `gr_healthcheck_innodb` | `10.9.0.21:9200` | `mysql:8.4` | `scripts/innodb/gr_healthcheck.py` |
| `innodb97` (9.7) | `gr_healthcheck_innodb97` | `10.12.0.21:9200` | `mysql:9.7` | `scripts/innodb/gr_healthcheck.py` |

Le sidecar utilise le Python embarqué (`/usr/lib/mysqlsh/bin/python3.*`) et le
client `mysql` avec TLS (`--ssl-mode=VERIFY_CA` sur
`/etc/mysql/ssl/ca-cert.pem`).
Il lit `MYSQL_PWD` depuis `$DB_ROOT_PASSWORD`,
impose `2 s` de connexion, `3 s` de timeout et un cache de `1 s` par nœud
(`GR_CACHE_TTL=1`).

| Endpoint (`:9200`) | Condition `HTTP 200` (`L7OK` -> `UP`) | Condition `HTTP 503` (`L7STS` -> `DOWN`) |
| :--- | :--- | :--- |
| `GET /health` | Processus sidecar actif | Sidecar indisponible (`L4CON` / `L4TOUT`) |
| `GET /rw/<node>` | `MEMBER_STATE='ONLINE'`, `MEMBER_ROLE='PRIMARY'`, `@@read_only=0`, `@@super_read_only=0` | Nœud `OFFLINE`, `RECOVERING`, `SECONDARY` ou en lecture seule (`404` hors liste `GR_NODES`) |
| `GET /ro/<node>` | `MEMBER_STATE='ONLINE'` et (`MEMBER_ROLE='SECONDARY'` ou `group_replication_single_primary_mode=OFF`) | Nœud `OFFLINE`, `RECOVERING`, `ERROR` ou primaire seul en mode Single-Primary (`404` hors liste) |

Dans `conf/haproxy-innodb.cfg` et `conf/haproxy-innodb97.cfg`, les backends
`mysql_primary` (RW) et `mysql_secondaries` (RO) listent les trois nœuds en
`balance roundrobin`.
Ils utilisent `option httpchk`,
`http-check send meth GET uri-lf /rw/%[srv_name]` (ou `/ro/%[srv_name]`),
`http-check expect status 200`, `inter 2s rise 2 fall 2`, `timeout check 4s` et
`on-marked-down shutdown-sessions`.

### Modèle de visibilité 3 couches dans la console Web

L'API `GET /api/status` ajoute `proxy_rw_status`, `proxy_ro_status` et
`proxy_routable` sur chaque nœud.
L'API `GET /api/admin/gr/details` compare
l'ensemble des serveurs `UP` de `mysql_primary` avec l'ensemble exact des
primaires `ONLINE` inscriptibles (`haproxy_primary_match`).

Chaque carte nœud sépare ainsi trois réalités distinctes :

- **Processus serveur** : `MYSQL UP` (port direct `:4411`/`:4911` joignable)
  ou `MYSQL DOWN`.
- **Group Replication et écriture** : `GR ONLINE` / `GR OFFLINE` avec mode
  `RW`, `RO` ou `SRO`.
- **Routabilité frontend HAProxy** : `FRONTEND RW+RO`, `FRONTEND RW`,
  `FRONTEND RO`, `NOT ROUTABLE` ou `PROXY DOWN`, avec bandeau de diagnostic
  lorsqu'un serveur actif reste exclu par HAProxy.

## Diagnostic Windows WSL2 `networkingMode=mirrored` et pont `socat`

Sous Windows avec Docker dans WSL2 et `networkingMode=mirrored` dans
`%USERPROFILE%\.wslconfig`, une connexion TCP directe vers `127.0.0.1:8407`
expire.
Dans WSL2, `curl http://127.0.0.1:8407/;csv` réussit pourtant.

La cause se situe dans le chemin noyau Linux de WSL2 :

1. Les paquets `127.0.0.1` issus de Windows entrent dans WSL2 par l'interface
   virtuelle `loopback0` (`route_localnet=1`) et traversent `nat/PREROUTING`.
2. La règle Docker de `nat/PREROUTING` redirige le paquet vers la chaîne
   `DOCKER`.
   Elle applique un DNAT vers `10.9.0.20:8407` et contourne
   `docker-proxy`.
3. `nat/POSTROUTING` ne masque pas l'adresse source `127.0.0.1`, qui arrive
   telle quelle sur l'interface `eth0` du conteneur (`route_localnet=0`).
4. Le noyau du conteneur rejette silencieusement le paquet comme *martian
   packet*, sans renvoyer de `SYN-ACK`.

La console Web `./mdb ui` (`fetchHAProxy`) contourne ce blocage :

- Elle tente d'abord une requête HTTP directe vers `127.0.0.1:<stats_port>`
  avec un délai maximal court (`1 s`).
- En cas d'échec ou d'expiration, elle bascule sur
  `docker exec -i <proxy> socat - TCP:127.0.0.1:<stats_port>,shut-none` avec
  `Connection: close` (ou `/tmp/haproxy.sock` pour le CSV).
  Maintenir stdin
  ouvert avec `shut-none` empêche la troncature HTTP et les erreurs `502`.
- Les routes locales `/haproxy-stats` et `/api/ops/proxies/<ctr>/raw` exposent
  ainsi la page native HAProxy sur le port `8090` de l'hôte Windows.

## Aperçu visuel de la console unifiée

![Vue d'ensemble console Web en français sur InnoDB Cluster](../assets/screenshots/webui-overview-fr.png)

*Vue d'ensemble française : nœuds `3/3 EN LIGNE` et routage HAProxy.*

![Workbench SQL multi-moteur sur PostgreSQL 18](../assets/screenshots/webui-multi-engine.png)

*Bascule dynamique `#env-select` vers PostgreSQL 18 et requête SQL dans le Workbench.*

## Liens associés

- [Tutoriel console Web et MySQL 9.7 GR](../01-tutoriels/04-lab-webui-et-mysql97-gr.md)
- [Guide d'administration des clusters avec la console Web](../02-guides-pratiques/exploitation/administrer-clusters-avec-webui.md)
- [Déployer les profils autonomes et clusters](../02-guides-pratiques/deploiement/deployer-standalone-et-clusters.md)
- [Matrice des produits supportés et EOL](../03-reference-fr/produits-supportes-et-eol.md)
