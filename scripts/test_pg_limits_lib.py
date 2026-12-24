"""PG 18 & PG 19 empirical functional limits runner library (26-column CSV)."""
from __future__ import annotations

import argparse
import csv
import os
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from bench_pg_lib import ensure_pki
from test_pg_extended_lib import (
    init_ext_schema, launch_ext_client, run_t11_bulk, run_t12_tombstone,
    run_t13_fk_race, run_t14_fidelity, sh, wait_ready,
)
from test_pg_limits_probes import probe_limits_l1_l8, probe_pg_features, probe_t15_t18, rsub


def cols_for_version(ver: str) -> list[str]:
    """Return the canonical 26-column CSV header for PG 18 or PG 19."""
    if ver not in ("18", "19"):
        raise ValueError(f"Unsupported PostgreSQL version: {ver}")
    return (
        f"topology,solution_name,nodes,cap_pacelc,pg{ver}_version,pg{ver}_aio_and_checksums,"
        f"pg{ver}_uuidv7_active_active,pg{ver}_conflict_stats,pg{ver}_logical_enhancements,"
        "l1_serial_pk_collision,l2_keyless_table,l3_lost_update_balance,l4_unique_email_conflict,"
        "l5_ddl_and_savepoint,l6_pg_features_extensions,l7_node_outage_wal_backlog,"
        "l8_majority_quorum_loss,t11_bulk_10k_throughput_and_catchup,t12_update_vs_delete_tombstone,"
        "t13_cross_node_fk_race,t14_rich_data_fidelity_md5,t15_raw_visibility_lag_ms,"
        "t16_sigkill_crash_rpo_recovery,t17_long_open_tx_impact,t18_sequence_sync_after_50,verified_sqlstates"
    ).split(",")


def specs_for_version(ver: str, pw: str) -> list[dict]:
    """Return the 5 native topology specs for PG 18 or PG 19."""
    if ver not in ("18", "19"):
        raise ValueError(f"Unsupported PostgreSQL version: {ver}")
    p, s_cf, st = f"PostgreSQL {ver}", f"docker-compose-pg{ver}-streaming.yml", [f"pg{ver}_stream_primary", f"pg{ver}_stream_standby"]
    sp = lambda t, sol, cap, kind, cf, svcs, setup, cts: {
        "topology": t, "solution_name": sol, "nodes_cnt": str(len(cts)), "cap_pacelc": cap, "kind": kind,
        "cf": cf, "svcs": svcs, "setup": setup, "kill_ct": cts[0],
        "nodes": [{"ct": c, "host": c, "port": 5432, "user": "postgres", "pw": pw} for c in cts],
    }
    return [
        sp(f"pg{ver}-standalone", f"{p} Standalone", "CA (Single Node)", "single", s_cf, [f"pg{ver}_standalone"], None, [f"pg{ver}_standalone"]),
        sp(f"pg{ver}-async-streaming", f"{p} Async Physical Streaming", "AP / PC+EL (Async WAL)", "phys_async", s_cf, [], ["bash", f"scripts/pg{ver}_streaming/setup_pg{ver}_streaming.sh", "async"], st),
        sp(f"pg{ver}-sync-streaming", f"{p} Sync Physical Streaming", "CP / PC+EC (Sync WAL)", "phys_sync", s_cf, [], ["bash", f"scripts/pg{ver}_streaming/setup_pg{ver}_streaming.sh", "sync"], st),
        sp(f"pg{ver}-logical", f"{p} Native Uni-Directional Logical", "AP / PA+EL (Logical)", "log_uni", f"docker-compose-pg{ver}-logical.yml", [], ["bash", f"scripts/pg{ver}_logical/setup_pg{ver}_logical.sh"], [f"pg{ver}_logical_pub", f"pg{ver}_logical_sub"]),
        sp(f"pg{ver}-birep", f"{p} Native Bidirectional Logical", "AP / PA+EL (Bidirectional)", "birep", f"docker-compose-pg{ver}-birep.yml", [], ["bash", f"scripts/pg{ver}_birep/setup_pg{ver}_birep.sh"], [f"pg{ver}_birep_node1", f"pg{ver}_birep_node2"]),
    ]


def probe_topology(ver: str, spec: dict, root: Path) -> dict[str, str]:
    """Start one PG 18/19 topology, execute all probes, and tear down cleanly."""
    topo, kind, cf, nodes = spec["topology"], spec["kind"], spec["cf"], spec["nodes"]
    ensure_pki(cf.removeprefix("docker-compose-").removesuffix(".yml"), root)
    sh(["docker", "compose", "-f", str(root / cf), "up", "-d", *spec["svcs"]])
    st: set[str] = set()
    try:
        if spec["setup"]:
            sh([spec["setup"][0], str(root / spec["setup"][1]), *spec["setup"][2:]], to=240)
        net = sh(["docker", "inspect", "-f", "{{range $k,$v := .NetworkSettings.Networks}}{{$k}}{{end}}", nodes[0]["ct"]]).stdout.strip()
        launch_ext_client(net, root, kind)
        for n in nodes: wait_ready(n, 60)
        init_ext_schema(kind, nodes)
        if kind in ("log_uni", "birep"): rsub(kind, nodes, ver)
        pv, aio, u7, cs, en = probe_pg_features(ver, kind, nodes, st)
        lm, tr = probe_limits_l1_l8(ver, kind, nodes, st), probe_t15_t18(ver, kind, nodes, spec["kill_ct"], st)
        t1_4 = (run_t11_bulk(kind, nodes, st), run_t12_tombstone(kind, nodes, st), run_t13_fk_race(kind, nodes, st), run_t14_fidelity(kind, nodes, st))
        vals = (topo, spec["solution_name"], spec["nodes_cnt"], spec["cap_pacelc"], pv, aio, u7, cs, en, *(lm[f"l{i}"] for i in range(1, 9)), *t1_4, *(tr[f"t{i}"] for i in range(15, 19)), ";".join(sorted(st)) if st else "NONE")
        return dict(zip(cols_for_version(ver), vals))
    finally:
        sh(["docker", "rm", "-f", "ext_client"], chk=False, to=30)
        sh(["docker", "compose", "-f", str(root / cf), "down", "-v"], chk=False, to=120)


def write_limits_csv(out_csv: Path, ver: str, rows_by_topo: dict[str, dict[str, str]], specs: list[dict]) -> list[dict[str, str]]:
    """Write ordered 26-column functional limits rows to CSV cleanly."""
    out_csv.parent.mkdir(parents=True, exist_ok=True)
    ordered = [rows_by_topo[s["topology"]] for s in specs if s["topology"] in rows_by_topo]
    with out_csv.open("w", encoding="utf-8", newline="") as f:
        w = csv.DictWriter(f, fieldnames=cols_for_version(ver)); w.writeheader(); w.writerows(ordered)
    return ordered


def main(argv: list[str] | None = None) -> int:
    """CLI entry point for PG 18/19 functional limits validation."""
    root = Path(os.environ.get("LIMITS_ROOT", str(Path(__file__).resolve().parent.parent)))
    ap = argparse.ArgumentParser(description="Run PostgreSQL 18/19 functional limits tests.")
    ap.add_argument("--version", choices=["18", "19"], default="19")
    ap.add_argument("--out-dir", default=os.environ.get("LIMITS_OUT_DIR", str(root / "reports")))
    ap.add_argument("--topologies", default="all")
    args = ap.parse_args(argv)
    pw = os.environ.get("DB_ROOT_PASSWORD") or os.environ.get("PG_LAB_PASSWORD") or "rootpass"
    specs = specs_for_version(args.version, pw)
    wanted = {s["topology"] for s in specs} if args.topologies == "all" else set(args.topologies.split(","))
    out_csv, rows = Path(args.out_dir) / f"functional_limits_pg{args.version}.csv", {}
    if args.topologies != "all" and out_csv.exists():
        with out_csv.open(encoding="utf-8", newline="") as f: rows = {r["topology"]: r for r in csv.DictReader(f)}
    for s in specs:
        if s["topology"] in wanted:
            rows[s["topology"]] = probe_topology(args.version, s, root); write_limits_csv(out_csv, args.version, rows, specs)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
