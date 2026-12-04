# Quorum, Replication, and TLS Boundaries

Consensus quorum, `RPO=0` durability, and security boundaries between transport TLS and storage TDE.

## Synchronous Quorum vs Asynchronous Replication

| Model | Stacks | Consistency / `RPO` | Trade-Off |
|---|---|---|---|
| Consensus / Sync (`CP` / `PC-EC`) | `galera`, `patroni` (sync), `cockroach`, `yugabyte`, `yt-cluster` (`cc=half`) | `RPO=0` under `2/3` majority | Halts on `2/3` loss; high WAN RTT tax |
| Async / Mesh (`AP` / `PA-EL`) | `repli`, `pg-streaming` (async), `pg-logical`, `pg-birep`, `pgedge`, `bucardo` | `~1–5 ms` lag; crash tail-loss risk | Low WAN latency; concurrent conflicts |

Sync certification (`galera`) and Raft/2PC (`cockroach`, `yugabyte`, `yt-cluster`) enforce `fsync` plus majority ack before commit. Async stacks optimize local latency and rely on resolvers (`pgedge` `delta_apply`, stepped keys).

### Galera Bootstrap and GTID Replication Internals

`make bootstrap-galera` starts `galera_01` with `MARIADB_GALERA_BOOTSTRAP=1` so `scripts/start_mariadb.sh` sets `safe_to_bootstrap: 1` in `grastate.dat` and appends `--wsrep-new-cluster` when no peer (`10.6.0.12`, `10.6.0.13`) answers on port `4567`. It uses `conf/gcustom_1.cnf`–`3` (`wsrep_on=ON`, `/usr/lib/galera/libgalera_smm.so`, `gcomm://10.6.0.11,10.6.0.12,10.6.0.13`). Once `wsrep_local_state_comment` reaches `Synced`, `galera_02` and `galera_03` join with IST/SST before `haproxy_galera` starts.

```mermaid
sequenceDiagram
    participant Make as Makefile
    participant N1 as galera_01 (10.6.0.11)
    participant N2 as galera_02 (10.6.0.12)
    participant N3 as galera_03 (10.6.0.13)
    Make->>N1: Start with --wsrep-new-cluster
    N1-->>N1: Initialize Cluster UUID (Synced)
    Make->>N2: Start (Normal join)
    N2->>N1: Request State Transfer (IST/SST)
    N1-->>N2: Send State (Synced)
    Make->>N3: Start (Normal join)
    N3->>N1: Request State Transfer (IST/SST)
    N1-->>N3: Send State (Synced)
```

For GTID Master/Replica (`repli`), `scripts/setup_repli.sh` runs `STOP SLAVE;` and `RESET SLAVE ALL;`, pipes `mariadb-dump --all-databases --master-data=1` from `10.5.0.11:3411` with `sed`-injected primary credentials, and sets `read_only=ON` and `gtid_strict_mode=ON`. `conf/custom_1.cnf`–`3` configure `gtid_strict_mode=1`, `binlog_expire_logs_seconds=172800`, and `proxy_protocol_networks=10.5.0.0/24,10.6.0.0/24`, while `conf/ssl.cnf` loads `/etc/mysql/ssl/` read-only (`require_secure_transport = ON` commented by default).

## Transport TLS vs Storage TDE and KMS Boundaries

The lab isolates three encryption layers:

1. **Transport TLS**: Local OpenSSL/Go PKI (`ssl/`, `certs_patroni/`) protects links with `0600` keys.
2. **Engine TDE**: Encrypts pages and WAL/redo logs with `DEK`s wrapped by an external `KEK` (`OpenBao`, `KMIP`, cloud KMS).
3. **Host Block**: OS `dm-crypt`/LUKS or ZFS below Docker volumes.

Default Compose stacks enable local transport TLS without an external KMS, keeping volumes strictly for ephemeral lab use.

## Related Documentation

- Engine TDE matrix: [TDE and Encryption Reference](../../03-reference/configuration/tde-and-encryption-reference.md)
- Ports and TLS dirs: [Topology and Port Matrix](../../03-reference/architecture-specs/topology-and-port-matrix.md)
