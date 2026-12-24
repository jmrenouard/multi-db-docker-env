# How-To Guides

Goal-oriented procedures and runbooks in ASD-STE100 Issue 9 Simplified Technical English.

| Area | Guide | Scope |
| :--- | :--- | :--- |
| Deployment | [Deploy Standalone and Clusters](deployment/deploy-standalone-and-clusters.md) | Start engines, set up HA stacks (`innodb97` included), test routing. |
| Deployment | [Deploy Distributed PG and NoSQL](deployment/deploy-pg-distributed-and-nosql.md) | Deploy PG 17/18/19 replication, multi-master, NewSQL, and MongoDB stacks. |
| Operations | [Administer Clusters with the Web UI](operations/administer-clusters-with-webui.md) | Run `./mdb ui`, GR failover, 36-solution lifecycle, backups, proxies. |
| Operations | [Back Up, Restore, and Switch Engines](operations/backup-restore-and-switch-engines.md) | Logical/physical backups and profile changes. |
| Incident | [Remediate Cluster Failover and Quorum](incident-response/remediate-cluster-failover-and-quorum.md) | Galera split-brain, Patroni leader loss, Raft quorum. |
| Security | [Configure TLS PKI and TDE Boundaries](security/configure-tls-pki-and-tde-boundaries.md) | Generate and check X.509 PKI, rotate TLS, TDE scope. |

See [Reference](../03-reference/index.md) and [Explanation](../04-explanation/index.md).
