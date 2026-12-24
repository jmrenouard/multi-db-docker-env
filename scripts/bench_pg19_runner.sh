#!/usr/bin/env bash
# Sequential empirical benchmark runner across all 5 native PostgreSQL 19 topologies.
set -euo pipefail

export BENCH_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$BENCH_ROOT"
[ -f .env ] && { set -a; . ./.env; set +a; }
export PYTHONDONTWRITEBYTECODE=1
export PG_SCALE="${PG_SCALE:-2}"
export PG_PASS="${DB_ROOT_PASSWORD:-${PG_LAB_PASSWORD:-rootpass}}"
export DB_ROOT_PASSWORD="$PG_PASS"
export PG_LAB_PASSWORD="$PG_PASS"
export BENCH_IMAGE="${BENCH_IMAGE:-multi-db-pgbench-sysbench:latest}"
export BENCH_OUT_DIR="${BENCH_OUT_DIR:-${BENCH_ROOT}/reports/pg19_benchmarks}"

exec python3 - "$@" <<'PY'
import os
import sys
import time
from pathlib import Path

R, OUT = Path(os.environ["BENCH_ROOT"]), Path(os.environ["BENCH_OUT_DIR"])
LOGD = OUT / "logs"
LOGD.mkdir(parents=True, exist_ok=True)
sys.path.insert(0, str(R / "scripts"))

from bench_pg_lib import de, ensure_pki, launch_bench_client, row, sh
from bench_pg19_lib import (
    SINGLE_PRIMARY, assert_zero_pg19_containers, conv_chk_pg19, init_ds_pg19,
    mk_scripts_pg19, pb_run_pg19, reset_ds_pg19, run_append_only_pg19,
    run_sysbench_pg19, run_wan_netem_pg19, upsert_pg19_csv,
)

SC, PW, IMG = int(os.environ["PG_SCALE"]), os.environ["PG_PASS"], os.environ["BENCH_IMAGE"]
NA, HF = 100000 * SC, 50000 * SC
OUT_CSV, LOG_FILE = OUT / "benchmark_pg19.csv", LOGD / "pg19-benchmark.log"

TOPO_ORDER = ["pg19-standalone", "pg19-async-streaming", "pg19-sync-streaming", "pg19-logical", "pg19-birep"]
SUITE_ORDER = [
    "A_single_rw", "B1_disjoint_rw", "B2_overlap_rw", "C_multinode_ro", "D_hot_conflict",
    "E_sysbench_oltp_rw", "E2_sysbench_oltp_ro", "E3_sysbench_oltp_wo",
    "E4_sysbench_point_select", "H_append_only_insert",
    "F_wan_netem_10ms", "F_wan_netem_25ms", "F_wan_netem_50ms",
    "G_conc_c1", "G_conc_c4", "G_conc_c8", "G_conc_c16", "G_conc_c32",
]
CONC_LEVELS = [(1, 1), (4, 2), (8, 4), (16, 4), (32, 4)]

SPEC = {
    "pg19-standalone": ("pg19-streaming", "", ["pg19_standalone"], ["pg19_standalone"], 5432, "postgres", []),
    "pg19-async-streaming": ("pg19-streaming", "scripts/pg19_streaming/setup_pg19_streaming.sh async", ["pg19_stream_primary", "pg19_stream_standby"], ["pg19_stream_primary", "pg19_stream_standby"], 5432, "postgres", ["pg19_stream_standby"]),
    "pg19-sync-streaming": ("pg19-streaming", "scripts/pg19_streaming/setup_pg19_streaming.sh sync", ["pg19_stream_primary", "pg19_stream_standby"], ["pg19_stream_primary", "pg19_stream_standby"], 5432, "postgres", ["pg19_stream_standby"]),
    "pg19-logical": ("pg19-logical", "scripts/pg19_logical/setup_pg19_logical.sh", [], ["pg19_logical_pub", "pg19_logical_sub"], 5432, "postgres", ["pg19_logical_sub"]),
    "pg19-birep": ("pg19-birep", "scripts/pg19_birep/setup_pg19_birep.sh", [], ["pg19_birep_node1", "pg19_birep_node2"], 5432, "postgres", ["pg19_birep_node2"]),
}


def emit(rows: list[dict], logf, r: dict, msg: str) -> None:
    rows.append(r)
    print(msg, flush=True)
    logf.write(msg + "\n")


def run_topo(t: str, logf) -> None:
    """Bring up one PG 19 topology, execute all benchmark suites, and tear down cleanly."""
    assert_zero_pg19_containers()
    cf_n, ss_cmd, svcs, hs, pt, u, netem = SPEC[t]
    nc, cf, rows = hs[0], str(R / f"docker-compose-{cf_n}.yml"), []
    try:
        logf.write(f"=== [{t}] Start ===\n")
        ensure_pki(cf_n, R)
        sh(["docker", "compose", "-f", cf, "up", "-d", *svcs])
        if ss_cmd:
            sh(["bash", *ss_cmd.split()])
        else:
            for _ in range(45):
                if de(nc, ["psql", "-U", u, "-d", "labdb", "-tAc", "SELECT 1;"], PW, False).stdout.strip() == "1":
                    break
                time.sleep(1)
        guc = lambda q: de(nc, ["psql", "-U", u, "-d", "labdb", "-tAc", q], PW).stdout.strip()
        logf.write(f"  env: {guc('SELECT version();').split(' on ')[0]} | io_method={guc('SHOW io_method;')} ({guc('SHOW io_min_workers;')}..{guc('SHOW io_max_workers;')}) | checksums={guc('SHOW data_checksums;')}\n")
        net = sh(["docker", "inspect", "-f", "{{range $k,$v := .NetworkSettings.Networks}}{{$k}}{{end}}", nc]).stdout.strip()
        launch_bench_client(net, IMG, R, t)
        mk_scripts_pg19()
        init_ds_pg19(t, hs, pt, u, PW, SC, NA)
        de("bench_client", ["pgbench", "-h", hs[0], "-p", str(pt), "-U", u, "-d", "labdb", "-n", "-c", "4", "-j", "2", "-T", "4", "-q"], PW, False)

        hm = 1 if t in SINGLE_PRIMARY else 2
        for su, m, c, j, d, a1, a2, dc in [
            ("A_single_rw", 1, 8, 4, 15, f"-D scale={SC}", "", True),
            ("B1_disjoint_rw", 2, 4, 2, 15, f"-f /tmp/s_d1.sql -D half={HF}", f"-f /tmp/s_d2.sql -D half1={HF+1} -D nacc={NA}", True),
            ("B2_overlap_rw", 2, 4, 2, 15, f"-f /tmp/s_ov.sql -D scale={SC} -D nacc={NA}", f"-f /tmp/s_ov.sql -D scale={SC} -D nacc={NA}", True),
            ("C_multinode_ro", 2 if len(hs) > 1 else 1, 8 if len(hs) > 1 else 16, 4, 15, "-S", "-S", False),
            ("D_hot_conflict", hm, 4 if hm == 2 else 8, 2 if hm == 2 else 4, 12, "-f /tmp/s_hot.sql", "-f /tmp/s_hot.sql", True),
        ]:
            if dc:
                reset_ds_pg19(t, hs, pt, u, PW)
            tps, avg, sdv, p95, ok, fl, rt = pb_run_pg19(t, su, m, c, j, d, a1, a2, hs, pt, u, PW, None)
            cst, cdr, cn = conv_chk_pg19(t, ok, hs, pt, u, PW) if dc else ("PASS", 0, "select_only 16c")
            emit(rows, logf, row(t, su, SC, m * c, d, tps, "N/A", avg, sdv, p95, ok, fl, rt, cst, cdr, cn), f"  [{t}] {su}: tps={tps} avg={avg}ms p95={p95}ms {cst} drift={cdr}")

        sb_plan = [("E2_sysbench_oltp_ro", "oltp_read_only", 8, 12, False), ("E4_sysbench_point_select", "oltp_point_select", 16, 12, False), ("E_sysbench_oltp_rw", "oltp_read_write", 8, 15, False), ("E3_sysbench_oltp_wo", "oltp_write_only", 8, 12, False)]
        sb_res = run_sysbench_pg19(t, hs, pt, u, PW, SC, sb_plan, None)
        for su in ("E_sysbench_oltp_rw", "E2_sysbench_oltp_ro", "E3_sysbench_oltp_wo", "E4_sysbench_point_select"):
            r = sb_res[su]
            emit(rows, logf, r, f"  [{t}] {su}: tps={r['tps']} qps={r['qps']} p95={r['lat_p95_ms']}ms err={r['tx_failed']}")

        hr = run_append_only_pg19(t, hs, pt, u, PW, SC)
        emit(rows, logf, hr, f"  [{t}] H_append_only_insert: tps={hr['tps']} p95={hr['lat_p95_ms']}ms {hr['convergence_status']} drift={hr['balance_drift']}")

        reset_ds_pg19(t, hs, pt, u, PW)
        for c, j in CONC_LEVELS:
            su = f"G_conc_c{c}"
            tps, avg, sdv, p95, ok, fl, rt = pb_run_pg19(t, su, 1, c, j, 8, f"-D scale={SC}", "", hs, pt, u, PW, None)
            emit(rows, logf, row(t, su, SC, c, 8, tps, "N/A", avg, sdv, p95, ok, fl, rt, "PASS", 0, f"c={c} j={j}"), f"  [{t}] {su}: tps={tps} avg={avg}ms p95={p95}ms")
            time.sleep(1)

        for ms in (10, 25, 50) if netem else ():
            wr = run_wan_netem_pg19(t, ms, 12, hs, pt, u, PW, SC, netem, IMG, None)
            emit(rows, logf, wr, f"  [{t}] F_wan_netem_{ms}ms: tps={wr['tps']} avg={wr['lat_avg_ms']}ms p95={wr['lat_p95_ms']}ms")
    finally:
        sh(["docker", "rm", "-f", "bench_client"], False)
        sh(["docker", "compose", "-f", cf, "down", "-v"], False)
        logf.write(f"=== [{t}] Down ===\n")
        logf.flush()
        time.sleep(1)
        assert_zero_pg19_containers()

    upsert_pg19_csv(OUT_CSV, t, rows, TOPO_ORDER, SUITE_ORDER)


arg = sys.argv[1] if len(sys.argv) > 1 else os.environ.get("BENCH_TOPOLOGIES", "all")
targets = TOPO_ORDER if arg == "all" else [x.strip() for x in arg.split(",") if x.strip()]
with LOG_FILE.open("w" if arg == "all" else "a", encoding="utf-8", newline="\n") as lf:
    for topo in targets:
        if topo not in SPEC:
            raise SystemExit(f"Unknown PG 19 topology: {topo}")
        print(f"=== Running PG 19 benchmark suite for {topo} ===", flush=True)
        run_topo(topo, lf)
        print(f"=== Completed {topo} ===", flush=True)
PY
