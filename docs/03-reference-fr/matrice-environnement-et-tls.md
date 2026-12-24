# Matrice des variables d'environnement et TLS PKI

Clés de configuration chargées depuis [config.go](../../pkg/config/config.go) et certificats gérés dans [cert.go](../../pkg/pki/cert.go).

## Variables d'environnement (`.env`)

| Variable | Défaut | Portée | Rôle |
|---|---|---|---|
| `DB_ROOT_PASSWORD` | `rootpass` | Global | Mot de passe superutilisateur (`ROOT_PASSWORD`). |
| `DEFAULT_SERVICE` | `mariadb114` | `./mdb start` | Cible autonome par défaut (`DEFAULT_DB`). |
| `TRAEFIK_MYSQL_PORT` | `3306` | `docker-compose.yml` | Port hôte MySQL/MariaDB/Percona autonome. |
| `TRAEFIK_PG_PORT` | `5432` | `docker-compose.yml` | Port hôte PostgreSQL 15–19 autonome. |
| `TRAEFIK_DASHBOARD_PORT` | `8088` | `docker-compose.yml` | Port hôte de l'interface Traefik v3. |
| `GALERA_LB_PORT` | `3307` | `docker-compose-galera.yml` | Port hôte HAProxy pour Galera. |
| `HAPROXY_STATS_AUTH` | `admin:adminpass` | `docker-compose-patroni.yml` | Identifiants HTTPS des stats HAProxy Patroni. |
| `SSL_DIR` / `REPORTS_DIR` | `ssl` / `reports` | `./mdb` | Dossiers locaux PKI et rapports. |
| `EXTRA_SANS` | `""` | `./mdb pki gen patroni` | Entrées SAN DNS/IP supplémentaires. |
| `PG_SCALE` / `PG18_IO_METHOD` | `2` / `worker` | PG 18/19 et benchs | Facteur d'échelle et méthode AIO PG 18/19 (`PG19_IO_METHOD`). |

## Matrice des dossiers et fichiers TLS PKI

| Topologie | Dossier et montage | Fichiers CA et certificats (`0644` / `0600`) | Options TLS et cible Make |
|---|---|---|---|
| `galera`, `repli` | `ssl/` (`/etc/mysql/ssl/:ro`) | `ca-cert.pem`, `server-cert.pem`, `server-key.pem`, `client-cert.pem`, `client-key.pem` | `ssl=1`, `ssl-ca`, `ssl-cert`, `ssl-key` (`conf/ssl.cnf`, `make gen-ssl`) |
| `innodb` | `ssl/innodb/` | `ca-cert.pem`, `server-cert.pem`, `server-key.pem` (`mysql_node1`–`3`, `haproxy_innodb`) | `require_secure_transport=ON` (`make gen-ssl-innodb`) |
| `innodb97` | `ssl/innodb97/` | `ca-cert.pem`, `server-cert.pem`, `server-key.pem` (`mysql97_node1`–`3`, `haproxy_innodb97`) | `require_secure_transport=ON` (`make gen-ssl-innodb`) |
| `pgpool` | `ssl/pgpool/` (`/var/lib/pgpool/ssl/:ro`) | `ca-cert.pem`, `server.crt`, `server.key` | `ssl=on`, `PGPOOL_PARAMS_SSL=on` (`make gen-ssl-pgpool`) |
| `patroni` | `ssl/patroni/` (`/etc/patroni/certs/`) | `ca.crt`, `etcd-*.{crt,key}`, `patroni-api.{crt,key}`, `postgresql-*.{crt,key}`, `haproxy.pem` | `PG_HBA_SSL_TYPE=hostssl`, `PGSSLMODE=verify-ca` (`make gen-ssl-patroni`) |
| `mongo`, `mongo8` | `ssl/mongo/`, `ssl/mongo8/` (`/etc/ssl/mongo/:ro`) | `ca.pem`, `server.crt`, `server.key`, `mongodb.pem` | `--tlsMode requireTLS` (`make gen-ssl-mongo`) |

Les commandes `make gen-ssl-all` et `make check-ssl-all` génèrent et vérifient les chaînes CA. Les clés privées (`*.key`, `*-key.pem`, `mongodb.pem`, `haproxy.pem`) exigent le mode `0600` et restent exclues de Git et MkDocs (`exclude_docs`). Consultez [Configurer TLS, PKI et limites TDE](../02-guides-pratiques/securite/configurer-tls-pki-et-limites-tde.md).
