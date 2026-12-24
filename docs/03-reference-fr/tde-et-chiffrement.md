# Référence TDE et chiffrement au repos

Chiffrement transparent des données (TDE) par famille de moteurs. Voir [Configurer TLS, PKI et limites TDE](../02-guides-pratiques/securite/configurer-tls-pki-et-limites-tde.md) et [Produits supportés](produits-supportes-et-eol.md).

## Modèle de chiffrement à trois couches

| Couche | Périmètre | Modèle de clés | Menace couverte | Défaut du labo |
|---|---|---|---|---|
| **Transport TLS** | Flux clients et inter-nœuds | AC X.509 et clés | Écoute réseau et MITM | PKI locale (`make gen-ssl-all`) |
| **Stockage TDE** | Tablespaces, WAL/redo, backups | `DEK` protégée par `KEK` | Vol de fichiers ou backups | Inactif (sans KMS externe) |
| **OS / Bloc** | Volume ou disque hôte | `dm-crypt`/LUKS, ZFS, KMS cloud | Vol de disque ou snapshot | Dépend du système hôte |

Le moteur chiffre les pages et journaux avec des clés locales (`DEK`), tandis qu'un KMS externe (`OpenBao`, `KMIP`, `AWS KMS`, `GCP Cloud KMS`, `Azure KMS`, `OCI KMS` ou `HSM`) protège chaque `DEK` avec une clé maître (`KEK`).

## Matrice TDE par moteur

| Famille | Images actives | TDE communautaire | Voie Enterprise / Open-Source | Backends KMS et outils |
|---|---|---|---|---|
| **MySQL** | `mysql:8.4`, `9.7` | Fichier local seul (`component_keyring_file`) | Keyring Components Enterprise (`mysqld.my`) | `component_keyring_encrypted_file`, `KMIP`, `AWS`/`OCI` KMS |
| **MariaDB** | `mariadb:10.11`–`12.3` | Oui (InnoDB, Aria, binlogs, rotation `11.8`/`12.3`) | Plugins Community + Enterprise KMS | `file_key_management`, `AWS KMS`, KMS externe |
| **Percona MySQL** | `percona/percona-server:8.4` | Oui (open-source) | Keyring Components (`mysqld.my`) | `component_keyring_file`, `KMIP`, `OpenBao` |
| **PostgreSQL** | `postgres:15`–`19` | Non (LUKS / ZFS) | Percona PG + `pg_tde` `2.1` (`tde_heap`, `pg_tde.wal_encrypt = on`) | `KMIP`, `OpenBao`, fichier clé (`pg_tde_basebackup`, `pg_tde_waldump`, `pg_tde_upgrade`) |
| **SQL distribué** | `yugabyte:2026.1.3.3`, `cockroach:v26.4` | YB oui / CRDB Ent. | KMS DocDB YB / CRDB `--enterprise-encryption` ou CMEK | `KMIP`, `AWS`/`GCP`/`Azure` KMS |
| **MongoDB** | `mongo:7.0`, `8.0` | Non (LUKS / `CSFLE`) | MongoDB Ent. / Percona MongoDB (`--enableEncryption`) | `KMIP`, `AWS KMS`, `Azure KMS` |

## Modèles de configuration minimaux

Manifest Keyring Component MySQL `8.4`/`9.7` et Percona `8.4` (`mysqld.my`) :

```json
{"components": "file://component_keyring_file"}
```

Configuration MariaDB `10.11`–`12.3` (`file_key_management`) :

```ini
[mariadb]
plugin_load_add = file_key_management
file_key_management_filename = /etc/mysql/encryption/keyfile.enc
innodb_encrypt_tables = ON
innodb_encrypt_log = ON
aria_encrypt_tables = ON
```

- Conserver les `KEK` hors conteneurs (`OpenBao`, `KMIP` ou KMS cloud) et tester la restauration chiffrée (`pg_tde_basebackup`, `mariabackup`).
