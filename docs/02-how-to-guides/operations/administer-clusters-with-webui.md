# Administer Clusters with the Web UI

Refer to the
[Web UI API and Admin Reference](../../03-reference/cli-and-scripts/webui-api-and-admin-reference.md)
for CLI flags, endpoints, and parameter limits.

## Preconditions

1. Docker Engine and Compose v2 are active on the host.
2. One target cluster such as `innodb` or `innodb97` is active.
3. File `.env` holds the active `DB_ROOT_PASSWORD` value.
4. Localhost port `8090` is free.

## Safety Precautions

**CAUTION:** Check the online member count before you stop Group Replication on
a node. Quorum loss blocks writes on the cluster.

**CAUTION:** Make a verified backup before you restore an archive or delete a
solution stack. Restore overwrites target schemas and delete removes volumes.

## Start the Web UI and Switch Environments

![Web UI Overview on InnoDB Cluster](../../assets/screenshots/webui-overview.png)

1. Start the local Web UI server for your primary environment:

```bash
./mdb ui innodb --port 8090
```

2. Open `http://127.0.0.1:8090/` in a local browser.
3. Check `Overview` for HAProxy backend status, node cards, and the `#env-select` switcher.
4. Select another active stack in `#env-select` to switch all views to `?env=<id>`.

![Web UI Multi-Engine SQL Workbench on PostgreSQL 18](../../assets/screenshots/webui-multi-engine.png)

5. If `127.0.0.1:8407` times out on Windows WSL2, click `Stats`.
6. Use `/haproxy-stats` to inspect native HAProxy stats through the server bridge.
7. Click `EN` or `FR` in the header to switch interface labels immediately.

![French Web UI Overview](../../assets/screenshots/webui-overview-fr.png)

8. Click `Help: ON` to hide or show inline help banners and tooltips.

**NOTE:** The `./mdb ui` server binds only to `127.0.0.1` and blocks external
origins.

## Run SQL and Inject Sample Datasets

![Web UI SQL Workbench](../../assets/screenshots/webui-workbench.png)

1. Open the `SQL Workbench` view.
2. Select a node tab or a HAProxy endpoint tab (`haproxy_rw` or `haproxy_ro`).
3. Select a schema in the database selector.
4. Type a SQL statement in the editor and press `Ctrl+Enter`.
5. Open the `Test DBs` view to load sample data from `test_db`.

![Web UI Test DBs](../../assets/screenshots/webui-datasets.png)

6. Click `Inject` next to `sakila`, `employees`, `pg_employees`, or `sirene`.
7. Wait for the job log to show verification across active nodes.

## Administer Group Replication and Server State

![Group Replication Admin view](../../assets/screenshots/webui-gr-admin.png)

1. Open the `Admin` (`GR Admin`) view and select `GR Cluster` on InnoDB stacks.
2. Click `Promote` next to a secondary node to switch the primary role.
3. Confirm the inline prompt to execute the switchover.
4. Click `Multi-Primary` or `Single-Primary` to change the replication mode.
5. Click `Stop GR` or `Start GR` next to a member to change membership.
6. If the API returns `HTTP 409`, do not force the stop unless quorum loss
   is acceptable.
7. Select `Processlist`, pick a node, and click `Kill Query` or `Kill Conn`
   on a target thread.
8. Select `Schemas` to inspect table sizes or create and drop user schemas.
9. Select `Users` to create accounts, lock accounts, or drop user accounts.
10. Select `Variables` to filter parameters and update allowlisted
    `SET GLOBAL` values.

**NOTE:** System schemas and protected accounts (`root`, `repl_user`,
`mysql.*`) stay locked against drop actions. Non-GR stacks hide `GR Cluster`.

## Control All 32 Solutions

![Solutions Control Center view](../../assets/screenshots/webui-solutions.png)

1. Open the `Solutions` view to inspect all 32 active catalog environments.
2. Filter the catalog by engine, category, active state, or search text.
3. Click `Start`, `Stop`, `Restart`, or `Test` on a solution card.
4. If you want to remove containers and volumes, click `Delete` and confirm.
5. Click `Manage` on a solution card to open its 2-tab workspace.
6. Select `Nodes & Containers` to start, stop, or restart one container.
7. If the solution supports switchover, click `Switchover` and confirm.
8. Select `Live Logs` to inspect redacted container stdout and stderr output.
9. Use the quick action buttons to jump to `SQL Workbench`, `Admin`, or `Test DBs`.

## Manage Backups, Client Access, and Proxies

![Web UI Ops and Proxies](../../assets/screenshots/webui-ops.png)

1. Open the `Ops & Proxies` view and select `Backup & Restore`.
2. Select an active environment and an optional database name.
3. Click `Create Backup` to write a logical archive into `./backups/`.
4. Click `Restore` on an archive row, select the target environment, and
   confirm.
5. Select `Client Access` to copy CLI, DSN URI, or `docker exec` commands for
   proxies and pods.
6. Select `Proxies Inspector` to check live HAProxy, Traefik, and PgPool-II
   backends.
7. Click `Raw Stats` on a proxy card to view native proxy telemetry.

## Verification Check

1. Confirm in `Overview` that healthy primary and secondary nodes show `UP`
   in `BACKENDS & HEALTH CHECKS`.
2. Confirm that any `OFFLINE` or read-only node shows `DOWN` in the write
   backend.
3. Run the cluster status check from the terminal:

```bash
./mdb status innodb
```

4. Make sure that all expected containers and Group Replication members are
   `ONLINE`.

## Rollback Procedure

1. If a Group Replication member stops, click `Start GR` in `GR Admin` to
   rejoin the group.
2. If you switched to `Multi-Primary` mode, click `Single-Primary` to restore
   single-writer routing.
3. If a `SET GLOBAL` change causes errors, reset the variable in `Variables`
   to its prior value.
4. If a restore causes data errors, restore the previous archive from
   `./backups/`.
5. Stop the Web UI process with `Ctrl+C` when administration finishes.

## Related Documentation

- Reference:
  [Web UI API and Admin Reference](../../03-reference/cli-and-scripts/webui-api-and-admin-reference.md)
- Reference:
  [Error and Alert Matrix](../../03-reference/troubleshooting-codes/error-and-alert-matrix.md)
- Explanation:
  [Global Topology and Routing](../../04-explanation/architecture-overview/global-topology-and-routing.md)
