# Environment Variables and TLS PKI Matrix

Configuration keys loaded by [config.go](../../../pkg/config/config.go) and certificate layouts from [cert.go](../../../pkg/pki/cert.go).

## Environment Variables (`.env`)

| Variable | Default | Scope | Purpose |
|---|---|---|---|
| `DB_ROOT_PASSWORD` | `rootpass` | Global | Root/superuser password (`ROOT_PASSWORD` alias). |
| `DEFAULT_SERVICE` | `mariadb114` | `./mdb start` | Default standalone target (`DEFAULT_DB` alias). |
| `TRAEFIK_MYSQL_PORT` | `3306` | `docker-compose.yml` | Host port for standalone MySQL/MariaDB/Percona. |
| `TRAEFIK_PG_PORT` | `5432` | `docker-compose.yml` | Host port for standalone PostgreSQL 15–19. |
| `TRAEFIK_DASHBOARD_PORT` | `8088` | `docker-compose.yml` | Traefik v3 API/UI host port. |
| `GALERA_LB_PORT` | `3307` | `docker-compose-galera.yml` | HAProxy host port for Galera. |
| `HAPROXY_STATS_AUTH` | `admin:adminpass` | `docker-compose-patroni.yml` | Patroni HAProxy HTTPS stats credentials. |
| `SSL_DIR` / `REPORTS_DIR` | `ssl` / `reports` | `./mdb` | Local PKI and telemetry report directories. |
| `EXTRA_SANS` | `""` | `./mdb pki gen patroni` | Comma-separated extra DNS/IP SAN entries. |
| `PG_SCALE` / `PG18_IO_METHOD` | `2` / `worker` | PG 18/19 & benches | Benchmark scale factor and PG 18/19 AIO method (`PG19_IO_METHOD`). |

## TLS PKI Directory and File Matrix

| Topology | Directory & Mount | CA & Leaf Files (`0644` certs / `0600` keys) | Engine TLS Flags & Make Target |
|---|---|---|---|
| `galera`, `repli` | `ssl/` (`/etc/mysql/ssl/:ro`) | `ca-cert.pem`, `server-cert.pem`, `server-key.pem`, `client-cert.pem`, `client-key.pem` | `ssl=1`, `ssl-ca`, `ssl-cert`, `ssl-key` (`conf/ssl.cnf`; `require_secure_transport` optional) (`make gen-ssl`) |
| `innodb` | `ssl/innodb/` | `ca-cert.pem`, `server-cert.pem`, `server-key.pem` (`mysql_node1`–`3`, `haproxy_innodb`) | `require_secure_transport=ON` (`make gen-ssl-innodb`) |
| `innodb97` | `ssl/innodb97/` | `ca-cert.pem`, `server-cert.pem`, `server-key.pem` (`mysql97_node1`–`3`, `haproxy_innodb97`) | `require_secure_transport=ON` (`make gen-ssl-innodb`) |
| `pgpool` | `ssl/pgpool/` (`/var/lib/pgpool/ssl/:ro`) | `ca-cert.pem`, `server.crt`, `server.key` | `ssl=on`, `PGPOOL_PARAMS_SSL=on` (`make gen-ssl-pgpool`) |
| `patroni` | `ssl/patroni/` (`/etc/patroni/certs/`) | `ca.crt`, `etcd-*.{crt,key}`, `patroni-api.{crt,key}`, `postgresql-*.{crt,key}`, `haproxy.pem` | `PG_HBA_SSL_TYPE=hostssl`, `PGSSLMODE=verify-ca` (`make gen-ssl-patroni`) |
| `mongo` / `mongo8` | `ssl/mongo/` / `ssl/mongo8/` (`/etc/ssl/mongo/:ro`) | `ca.pem`, `server.crt`, `server.key`, combined `mongodb.pem` | `--tlsMode requireTLS` (`make gen-ssl-mongo`) |

Run `make gen-ssl-all` to generate all bundles and `make check-ssl-all` to verify CA chains. Private keys (`*.key`, `*-key.pem`, `mongodb.pem`, `haproxy.pem`) require mode `0600` and stay excluded from Git and MkDocs (`exclude_docs`). See [TLS, PKI, and TDE Boundaries](../../02-how-to-guides/security/configure-tls-pki-and-tde-boundaries.md).
