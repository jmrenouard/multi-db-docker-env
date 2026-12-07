# Deploy Distributed PostgreSQL and NoSQL Clusters

Refer to the [Topology and Port Matrix](../../03-reference/architecture-specs/topology-and-port-matrix.md) and [Eight Infrastructure Families](../../04-explanation/architecture-overview/eight-infrastructure-families.md) for ports and replication models.

## Preconditions

1. Docker Engine, Compose v2, and `./mdb` (`mdb.cmd`) are active on the host.
2. File `.env` contains a custom `DB_ROOT_PASSWORD` value.
3. Host ports `15434` through `15549`, `5491`, and `27100` through `27513` are free.

## Safety Precautions

> [!CAUTION]
> Run `./mdb down <env>` to remove test containers and volumes cleanly. Do not run `make clean-data` while other stacks hold live data.

> [!CAUTION]
> Generate local TLS certificates for `patroni`, `pgpool`, `mongo`, or `mongo8` before you start those clusters. Missing certificates cause container startup failures.

## Procedure

1. Run the host diagnostic check:

```bash
./mdb doctor
```

2. Deploy a PostgreSQL 17 or 18.6 replication stack (`pg-streaming`, `pg-logical`, `pg-birep`, `pg18-streaming`, `pg18-logical`, or `pg18-birep`):

```bash
./mdb up pg18-birep
```

3. Deploy a PostgreSQL multi-master or sharded SQL stack (`pgedge`, `bucardo`, or `citus`):

```bash
./mdb up pgedge
```

4. Deploy a distributed NewSQL stack (`cockroach`, `yugabyte`, or `yt-cluster`):

```bash
./mdb up cockroach
```

5. Deploy a MongoDB 7 or 8 ReplicaSet (`mongo` or `mongo8`):

```bash
./mdb up mongo8
```

6. Inspect container health and endpoint addresses for the active stack:

```bash
./mdb info <env>
```

**NOTE:** `./mdb up <env>` initializes replication and cluster membership automatically for stacks with setup scripts.

## Verification Check

1. Check container status for the deployed stack:

```bash
./mdb status <env>
```

2. Run the automated validation suite for the active environment:

```bash
./mdb test <env>
```

3. Confirm that every node reports a healthy state and zero replication errors.

## Rollback Procedure

1. Stop and remove containers and volumes for one stack:

```bash
./mdb down <env>
```

2. Verify that no leftover containers hold ports for `<env>`:

```bash
./mdb status
```

## Related Documentation

- Reference: [PG Multi-Master and Benchmarks Reference](../../03-reference/architecture-specs/pg-multimaster-and-benchmarks-reference.md)
- Reference: [Error and Alert Matrix](../../03-reference/troubleshooting-codes/error-and-alert-matrix.md)
- Explanation: [Global Topology and Routing](../../04-explanation/architecture-overview/global-topology-and-routing.md)
