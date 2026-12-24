# Transparent Data Encryption (TDE) Reference

Storage-at-rest and envelope encryption across all database families. See [Environment and TLS PKI Matrix](environment-and-tls-matrix.md) and [TLS/TDE Runbook](../../02-how-to-guides/security/configure-tls-pki-and-tde-boundaries.md).

## Three-Layer Encryption Model

| Layer | Scope | Key Model | Threat Mitigated | Lab Default |
|---|---|---|---|---|
| **Transport TLS** | Client and node links | X.509 CA and leaf keys | Network sniffing, MITM | Local PKI (`make gen-ssl-all`) |
| **Storage TDE** | Tablespaces, WAL/redo, backups | `DEK` wrapped by `KEK` | Stolen files, snapshots | Off (no external KMS) |
| **OS / Block** | Host disk or volume | `dm-crypt`/LUKS, ZFS, cloud KMS | Physical disk theft | Host OS dependent |

TDE uses two-tier envelope encryption: engines encrypt pages and logs with Data Encryption Keys (`DEK`), while an external KMS (`OpenBao`, `KMIP`, `AWS KMS`, `GCP Cloud KMS`, `Azure KMS`, `OCI KMS`, or `HSM`) wraps each `DEK` under a master Key Encryption Key (`KEK`).

## Engine-by-Engine TDE Matrix

| Family | Active Images | Community TDE | Enterprise / Open-Source Path | Key Backends & Tools |
|---|---|---|---|---|
| **MySQL** | `mysql:8.4`, `9.7` | Local file only (`component_keyring_file`) | Enterprise Keyring Components (`mysqld.my`) | `component_keyring_encrypted_file`, `KMIP`, `AWS`/`OCI` KMS |
| **MariaDB** | `mariadb:10.11`–`12.3` | Yes (InnoDB, Aria, binlogs, `11.8`/`12.3` key rotation) | Community + Enterprise KMS | `file_key_management`, `AWS KMS`, external KMS |
| **Percona MySQL** | `percona/percona-server:8.4` | Yes (open source) | Keyring Components (`mysqld.my`) | `component_keyring_file`, `KMIP`, `OpenBao` |
| **PostgreSQL** | `postgres:15`–`19` | No (LUKS / ZFS) | Percona PG + `pg_tde` `2.1` (`tde_heap`, `pg_tde.wal_encrypt = on`) | `KMIP`, `OpenBao`, keyfile (`pg_tde_basebackup`, `pg_tde_waldump`, `pg_tde_upgrade`) |
| **Distributed SQL** | `yugabyte:2026.1.3.3`, `cockroach:v26.4` | YB yes / CRDB Ent. | YB DocDB envelope KMS / CRDB `--enterprise-encryption` or CMEK | `KMIP`, `AWS`/`GCP`/`Azure` KMS |
| **MongoDB** | `mongo:7.0`, `8.0` | No (LUKS / `CSFLE`) | MongoDB Ent. / Percona MongoDB (`--enableEncryption`) | `KMIP`, `AWS KMS`, `Azure KMS` |

## Minimal Engine Configuration Templates

MySQL `8.4`/`9.7` and Percona `8.4` Keyring Component manifest (`mysqld.my`, replacing legacy keyring plugins):

```json
{"components": "file://component_keyring_file"}
```

MariaDB `10.11`–`12.3` `file_key_management` snippet:

```ini
[mariadb]
plugin_load_add = file_key_management
file_key_management_filename = /etc/mysql/encryption/keyfile.enc
innodb_encrypt_tables = ON
innodb_encrypt_log = ON
aria_encrypt_tables = ON
```

- Keep `KEK` custody outside containers (`OpenBao`, `KMIP`, or cloud KMS).
- Pair storage TDE with transport TLS and test KMS-backed restores (`pg_tde_basebackup`, encrypted `mariabackup`).
