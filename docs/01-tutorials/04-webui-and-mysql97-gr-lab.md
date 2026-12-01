# Tutorial 4: Web UI and MySQL 9.7 Group Replication Lab

> **Learning Goal:** Deploy a 3-node MySQL 9.7 InnoDB Cluster, open the local
> `./mdb ui` console, run multi-tab SQL, inject `sakila`, and clean up.
>
> **Sandbox Scope:** Run this lab only on an isolated local Docker host.

## Prerequisites

- Completed [Tutorial 1](01-local-sandbox-setup.md)
- Minimum 4 GB free RAM for 5 containers (`mysql97_node1`–`3`,
  `haproxy_innodb97`, `gr_healthcheck_innodb97`)
- Free localhost ports `4911`–`4913`, `6946`, `6947`, `8410`, and `8090`
- Initialized `test_db/` submodule containing `sakila/`

## Step 1: Start the MySQL 9.7 InnoDB Cluster

Generate `ssl/innodb97/` certificates automatically and start the 3-node
cluster defined in `docker-compose-innodb97-cluster.yml`:

```bash
./mdb up innodb97
```

Expected output:

```text
Environment innodb97 up successful
```

## Step 2: Launch the Local Web UI

Start the localhost Go Web UI targeting `innodb97` on port `8090`:

```bash
./mdb ui innodb97 --port 8090
```

Expected output:

```text
Serving mdb Web UI (innodb97) at http://127.0.0.1:8090 (Ctrl+C to stop)
```

Open `http://127.0.0.1:8090/` in your browser. The `Overview` view displays
HAProxy frontends, backend health checks, and all 3 cluster node cards.

![Web UI Overview view](../assets/screenshots/webui-overview.png)

## Step 3: Query Nodes in the Multi-Tab SQL Workbench

1. Click `SQL Workbench` in the top navigation bar.
2. Select the `haproxy_rw` tab and run this query with `Ctrl+Enter`:

```sql
SELECT @@hostname, @@version, @@read_only;
```

Expected output shows `mysql97_node1`, version `9.7`, and `@@read_only = 0`.

3. Switch to the `mysql97_node2` tab and run the same query. Expected output
   shows `mysql97_node2` and `@@read_only = 1`.

![Multi-Tab SQL Workbench view](../assets/screenshots/webui-workbench.png)

## Step 4: Inject the `sakila` Dataset and Verify Replication

1. Click `Test DBs` in the top navigation bar.
2. Click `Inject` on the `Sakila` card to load 16 InnoDB tables onto the
   primary node.
3. Wait for the job console to report `Verified sakila on 3/3 nodes`.
4. Return to `SQL Workbench`, pick the `mysql97_node3` tab, and run:

```sql
SELECT COUNT(*) AS films FROM sakila.film;
```

Expected output:

```text
films
1000
```

## Step 5: Run the Functional Suite and Clean Up

Press `Ctrl+C` in the `./mdb ui` terminal to stop the Web UI server. Run the
automated cluster verification suite:

```bash
./mdb test innodb97 --suite
```

Stop all `innodb97` containers and delete temporary lab volumes:

```bash
./mdb down innodb97
```

Expected output:

```text
Stop completed successfully
```

## Next Steps

- Execute failover, backups, and 32-solution ops:
  [Administer Clusters with the Web UI](../02-how-to-guides/operations/administer-clusters-with-webui.md)
- Look up REST APIs, flags, and `test_db` datasets:
  [Web UI API and Admin Reference](../03-reference/cli-and-scripts/webui-api-and-admin-reference.md)
- Read the Web UI and Layer-7 GR health check design:
  [ADR-003: Go Web UI and L7 GR Health Checks](../04-explanation/design-decisions/adr-003-go-webui-and-gr-healthchecks.md)
