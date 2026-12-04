# Référence des scripts utilitaires

Scripts shell, Python et PKI sous `scripts/` (privilégier `./mdb` pour l'orchestration unifiée).

## Sauvegarde et restauration

| Script | Signature | Comportement |
|---|---|---|
| `scripts/backup_logical.sh` | `[galera\|repli] [base\|--all-databases]` | Dump SQL compressé (`pigz`) avec routines, triggers et événements. |
| `scripts/restore_logical.sh` | `[galera\|repli] [archive.sql.gz]` | Restaure un dump logique depuis `/backups` dans le conteneur. |
| `scripts/backup_physical.sh` | `[galera\|repli]` | Snapshot `mariabackup` à chaud préparé et archivé en `.tar.gz`. |
| `scripts/restore_physical.sh` | `[galera\|repli] [archive.tar.gz]` | Arrête MariaDB sur `galera_01` / `mariadb_01` et remplace `/var/lib/mysql`. |

**ATTENTION :** Sauvegarder les bases critiques avant d'exécuter `restore_physical.sh`. Ce script arrête MariaDB et écrase `/var/lib/mysql`.

## Sécurité et PKI

- **`scripts/gen_pki.sh`** : générateur X.509/SAN unifié (clés `0600`, certificats `0644`).
  - Options : `--dir PATH`, `--cn NAME`, `--san SAN_LIST`, `--mode mariadb|single|standard`, `--combine FILE`, `--chown UID:GID`, `--force`.
- **Scripts par topologie** : `scripts/gen_ssl.sh` (`ssl/`), `scripts/gen_ssl_innodb.sh`, `scripts/gen_ssl_pgpool.sh`, `scripts/gen_ssl_mongo.sh`, `scripts/patroni/generate_certs.sh` (`certs_patroni/`).

## Configuration, audit et publication

| Script | Options / Entrées | Rôle et sorties |
|---|---|---|
| `scripts/setup_repli.sh` | `.env`, `REPLI_USER`/`REPLI_PASS` | `mariadb-dump --master-data=1`, `START SLAVE`, `read_only=ON`, `gtid_strict_mode=ON`. |
| `scripts/gen_profiles.sh` | — | Génère `profile_galera` et `profile_repli` (alias conteneurs). |
| `scripts/start_mariadb.sh` | `MARIADB_GALERA_BOOTSTRAP` | `mariadb-install-db`, `/docker-entrypoint-initdb.d/`, garde `--wsrep-new-cluster`. |
| `scripts/run_mysqltuner.sh` | `--topology|-t`, `--port|-p`, `MYSQLTUNER_PATH` | Audit MySQL/MariaDB vers `reports/mysqltuner_<topo>_<ts>.txt`. |
| `scripts/aggregate_reports.sh` | `reports/*.html` / `*.json` | Produit `reports/test_all_aggregated_<ts>.html` et `latest_aggregated_report.html`. |
| `scripts/release_notes.py` | `--tag`, `--check` | Valide `VERSION`, `Changelog` et tags pour `.github/workflows/release.yml`. |
| `interactive_runner.py`, `mysql_docker.py` | `-i, -a, -l en\|fr` / `list\|start\|stop\|rm\|info` | Helpers Python dépréciés `v3.0` (préférer `./mdb interactive`). |

Voir [Sauvegarder et restaurer](../02-guides-pratiques/exploitation/sauvegarder-restaurer-et-changer-moteur.md) et [Référence (FR)](index.md).
