# Référence CLI `./mdb` et Makefile (FR)

CLI unifiée (`./mdb`, `mdb.cmd` sous Windows) et wrappers de compatibilité [Makefile](../../Makefile).

## Commandes `./mdb`

| Commande | Options / Arguments | Rôle |
|---|---|---|
| `catalog` | `[--category standalone\|cluster] [--engine <e>] [--eol] [--all] [--json]` | Liste les 36 envs actifs + 5 EOL (`alias` : `list`, `envs`, `environments`, `topologies`). |
| `up` / `start` / `setup` | `<env>` (`mariadb114` par défaut) | Génère PKI, rejette EOL, démarre/configure. |
| `down` / `stop` | `[env\|all]` | Arrête la cible ou toutes les piles Compose actives. |
| `status` / `info` / `logs` | `[env\|svc] [--json] [--tail N] [-f]` | Inspecte conteneurs et journaux. |
| `client` / `mycnf` / `interactive` | `[env]` / `[-a\|-i] [-l en\|fr]` | Shell BDD, `~/.my.cnf` (`~/.my.cnf.bak` `0600`), assistant (`wizard`). |
| `lint` / `doctor` / `config` | `[--env <path>]` | Vérifie `.sh` + Compose, outils hôtes, `.env`. |
| `test <env>` | `[--suite]` | Vérification Go (`--suite` lance `tests/test_<env>.sh`). |
| `bench <env>` | `[--workload <w>] [--threads <n>] [--duration <d>]` | Exécute Sysbench, PG V2/PG18/YT ou MongoDB. |
| `pki` / `images` | `<generate\|verify> [topo] [--dir <d>]` / `<list\|build\|pull\|check>` | Gère PKI x509 et les 32 images E2E. |
| `backup` / `restore` / `clean` | `<galera\|repli> [db\|file] [--physical]` / `<cible>` | Dumps, MariaBackup, nettoyage. |
| `inject` / `audit` / `report` | `<employees\|sakila>` / `<galera\|innodb\|repli\|all>` / `[--json\|--html]` | Injection datasets, MySQLTuner, rapports. |
| `ui` | `[env] [--port 8090] [--stats-port N] [--test-db DIR]` | Console Web locale (`127.0.0.1:8090`). |

## Wrappers de compatibilité `Makefile`

### Cibles globales, build, injection et nettoyage

| Cible | Rôle |
|---|---|
| `make help`, `make catalog`, `make doctor`, `make status`, `make info`, `make logs`, `make client`, `make mycnf`, `make interactive`, `make start`, `make stop` | Délèguent les opérations de base à `./mdb` (`start` utilise `DEFAULT_SERVICE`, `logs` accepte `service=<nom>`). |
| `make lint`, `make test`, `make verify`, `make test-config` | Valident `.sh`, Compose, `.env`, SSL et profils. |
| `make build-go`, `make test-go`, `make build-image`, `make install-client` | Compilent `bin/mdb`, exécutent `go test ./...`, construisent `mariadb_ssh:004` ou installent le client. |
| `make test-all`, `make test-all-topologies`, `make test-all-report`, `make test-failover`, `make test-backup-restore` | Exécutent les suites multi-versions, HA, bascule, sauvegarde/restauration et rapports HTML. |
| `make gen-ssl-all`, `make check-ssl-all`, `make gen-ssl`, `make renew-ssl-galera`, `make renew-ssl-repli`, `make gen-profiles` | Génèrent/vérifient la PKI, renouvellent TLS (`FLUSH SSL`) et créent les profils shell. |
| `make inject`, `make inject-employees`, `make inject-sakila`, `make inject-data`, `make sync-test-db` | Injectent `employees`/`sakila` ou synchronisent `test_db`. |
| `make clean-ssl`, `make clean-reports`, `make clean-galera`, `make clean-repli`, `make clean-data` | Suppriment certificats, rapports, données cluster ou toutes données/sauvegardes/SSL. |

ATTENTION : Sauvegardez les sauvegardes requises avant d'exécuter `make clean-data`, `make clean-galera` ou `make clean-repli`. Ces commandes suppriment définitivement toutes les données, sauvegardes et répertoires SSL.

### Cibles standalone et EOL

- Cibles standalone actives : `make mysql97`, `make mysql84`, `make mariadb123`, `make mariadb118`, `make mariadb114`, `make mariadb1011`, `make percona84`, `make postgres19`, `make postgres18`, `make postgres17`, `make postgres16`, `make postgres15`.
- Anciennes cibles EOL (`mysql57`, `mysql80`, `mysql96`, `mariadb106`, `percona80`) : affichent la date EOL et le remplacement, puis retournent `exit 1` ([Produits supportés](produits-supportes-et-eol.md)).

### Cibles Galera, Réplication et clusters HA

| Topologie | Cibles cycle de vie, tests et exploitation |
|---|---|
| **Galera** | `make up-galera` (`galera-up`), `make bootstrap-galera`, `make emergency-galera` (`NODE=1`), `make down-galera` (`galera-down`), `make galera-status` (`check-galera`), `make logs-galera` (`galera-logs`), `make full-galera`, `make test-galera`, `make test-lb-galera`, `make test-perf-galera` (`PROFILE=light ACTION=run`), `make backup-galera`, `make backup-phys-galera`, `make restore-galera`, `make restore-phys-galera`, `make inject-employee-galera`, `make inject-sakila-galera`, `make logs-error-galera`, `make follow-error-galera`, `make logs-slow-galera`, `make follow-slow-galera` (`NODE=1..3`). |
| **Réplication** | `make up-repli` (`repli-up`), `make setup-repli`, `make emergency-repli` (`NODE=1`), `make down-repli` (`repli-down`), `make repli-status` (`check-repli`), `make logs-repli` (`repli-logs`), `make full-repli`, `make test-repli`, `make test-perf-repli`, `make backup-repli`, `make backup-phys-repli`, `make restore-repli`, `make restore-phys-repli`, `make inject-employee-repli`, `make inject-sakila-repli`, `make logs-error-repli`, `make follow-error-repli`, `make logs-slow-repli`, `make follow-slow-repli`. |
| **Patroni** | `make patroni-up`, `make patroni-down`, `make patroni-status`, `make patroni-logs`, `make patroni-ps`, `make test-patroni`. |
| **PgPool-II** | `make pgpool-up`, `make pgpool-down`, `make pgpool-status`, `make pgpool-logs`, `make pgpool-ps`, `make test-pgpool`. |
| **InnoDB GR** | `make innodb-up`, `make innodb-down`, `make innodb-status`, `make innodb-logs`, `make innodb-ps`, `make test-innodb`, `make innodb97-up`, `make innodb97-down`, `make innodb97-status`, `make innodb97-logs`, `make innodb97-ps`, `make test-innodb97`. |
| **MongoDB** | `make mongo-up`, `make mongo-down`, `make mongo-status`, `make test-mongo`, `make test-perf-mongo`, `make mongo8-up`, `make mongo8-down`, `make mongo8-status`, `make test-mongo8`. |
| **MySQLTuner** | `make mysqltuner-galera`, `make mysqltuner-innodb`, `make mysqltuner-repli`, `make mysqltuner-all`. |

### 16 piles PostgreSQL réplication, multi-maître et SQL distribué

Piles : `pg17-baseline`, `pg-streaming`, `pg-logical`, `pg-birep`, `pgedge`, `bucardo`, `citus`, `cockroach`, `yugabyte`, `pg18-streaming`, `pg18-logical`, `pg18-birep`, `pg19-streaming`, `pg19-logical`, `pg19-birep`, `yt-cluster`.

- Cycle de vie et tests : `make <stack>-up`, `make <stack>-down`, `make up-<stack>`, `make setup-<stack>`, `make down-<stack>`, `make <stack>-status`, `make <stack>-ps`, `make <stack>-logs`, `make test-<stack>` (`<stack>-test`).
- Matrice étendue et benchmarks : `make test-pg-extended` (`T11`–`T18`), `make bench-pg-multimaster`, `make bench-pg-v2`, `make bench-pg18`, `make bench-pg19`, `make bench-yt-cluster`, `make bench-pg-optimized`, `make clean-pg18`, `make clean-pg19`.

## Codes de sortie

| Code | Signification |
|---|---|
| `0` | Succès. |
| `1` | Erreur exécution, EOL, Compose ou test. |
| `2` | Option CLI invalide (`flag.ExitOnError`). |
