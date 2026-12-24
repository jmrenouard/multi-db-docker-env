"""Helper routines for the PostgreSQL 19 empirical benchmark suite."""
from __future__ import annotations

import io
import re
import shlex
import subprocess as sp
import time
from pathlib import Path

from bench_pg_lib import (
    B, COLS, assert_zero_containers, bc, conv_chk, de, drop_sb_sub, mk_scripts,
    pb_run, pq, ref_sub, reset_ds, row, run_wan_netem, sh, tc_netem, upsert_csv,
    wait_sub_ready, wait_wal_replay, wcnt, wlog,
)
SINGLE_PRIMARY = {"pg19-standalone", "pg19-async-streaming", "pg19-sync-streaming", "pg19-logical"}
MULTI_WRITER, PG19_PFX = {"pg19-birep"}, ("pg19_", "haproxy_pg19_", "bench_client")
assert_zero_pg19_containers = lambda: assert_zero_containers(PG19_PFX, label="Residual PG 19 PoC containers", sh_fn=sh)


def mk_scripts_pg19() -> None:
    """Generate core pgbench scripts plus append-only insert script."""
    mk_scripts()
    sp.run(["docker", "exec", "-i", "bench_client", "bash", "-c", "cat>/tmp/s_append.sql"], input="\\set payload random(1,100000)\nINSERT INTO bench_append_events(node_id,payload) VALUES(:nid,:payload);\n", text=True, check=True)


def _sub_setup(t: str, hs: list[str], pt: int, u: str, pw: str, cp: str = "false") -> None:
    if t == "pg19-birep":
        ref_sub(hs[0], pt, u, pw, "sub_from_node2", cp, pq_fn=pq); ref_sub(hs[1], pt, u, pw, "sub_from_node1", cp, pq_fn=pq)
    else: ref_sub(hs[1], pt, u, pw, "sub_pg19_logical", cp, pq_fn=pq)


def init_ds_pg19(t: str, hs: list[str], pt: int, u: str, pw: str, sc: int, na: int) -> None:
    """Initialize pgbench tables across all 5 PG 19 topologies."""
    pbi = ["pgbench", "-U", u, "-d", "labdb", "-i", "-s", str(sc), "-I", "g", "-n", "-q", "-h", hs[0], "-p", str(pt)]
    ddl = f"DROP TABLE IF EXISTS {B}history,{B}accounts,{B}tellers,{B}branches CASCADE;CREATE TABLE {B}branches(bid INT PRIMARY KEY,bbalance INT,filler CHAR(88));CREATE TABLE {B}tellers(tid INT PRIMARY KEY,bid INT,tbalance INT,filler CHAR(84));CREATE TABLE {B}accounts(aid INT PRIMARY KEY,bid INT,abalance INT,filler CHAR(84));"
    hc = "tid INT,bid INT,aid INT,delta INT,mtime TIMESTAMP,filler CHAR(22)"
    if t in ("pg19-birep", "pg19-logical"):
        pk = "UUID PRIMARY KEY DEFAULT uuidv7()" if t == "pg19-birep" else "BIGSERIAL PRIMARY KEY"
        for h in hs: pq(h, pt, u, pw, f"{ddl}CREATE TABLE {B}history(hid {pk},{hc});")
        _sub_setup(t, hs, pt, u, pw); time.sleep(2); bc(pbi, pw); wcnt(hs[1], pt, u, pw, f"{B}accounts", na); return
    pq(hs[0], pt, u, pw, f"{ddl}CREATE TABLE {B}history(hid BIGSERIAL PRIMARY KEY,{hc});"); bc(pbi, pw)
    if len(hs) > 1: wcnt(hs[1], pt, u, pw, f"{B}accounts", na)


def reset_ds_pg19(t: str, hs: list[str], pt: int, u: str, pw: str) -> None:
    """Reset pgbench tables and wait for replica catch-up."""
    reset_ds(t, hs, pt, u, pw)
    if t != "pg19-birep" and len(hs) > 1: time.sleep(1); wcnt(hs[1], pt, u, pw, f"{B}history", 0)


def pb_run_pg19(t: str, su: str, m: int, c: int, j: int, d: int, a1: str, a2: str, hs: list[str], pt: int, u: str, pw: str, logf=None):
    """Run pgbench with single-primary or dual-writer routing."""
    return pb_run(t, su, m, c, j, d, a1, a2, [hs[0], hs[0]] if (m > 1 and t in SINGLE_PRIMARY and su != "C_multinode_ro") else hs, pt, u, pw, logf or io.StringIO())


def conv_chk_pg19(t: str, ok: int, hs: list[str], pt: int, u: str, pw: str):
    """Wait for PG 19 replica catch-up and return convergence status and drift."""
    return conv_chk(t, ok, hs, pt, u, pw, single_primary=SINGLE_PRIMARY, wait_s=35, short_notes=True, pq_fn=pq, sh_fn=sh)


def run_sysbench_pg19(t: str, hs: list[str], pt: int, u: str, pw: str, sc: int, suites: list[tuple], logf=None) -> dict:
    """Prepare sysbench once and run requested OLTP suites."""
    h1, pwa = hs[0], ('--pgsql-password="$PGPASSWORD" ' if pw else "")
    cm = f"--db-driver=pgsql --pgsql-host={shlex.quote(str(h1))} --pgsql-port={pt} --pgsql-user={shlex.quote(str(u))} {pwa}--pgsql-db=labdb --tables=4 --table-size=10000"
    sb = lambda lua, tail: bc(["bash", "-c", f"sysbench {lua} {cm} {tail}"], pw, False).returncode
    sub, is_log = ("sub_pg19_logical" if t == "pg19-logical" else "sub_from_node1"), t in ("pg19-logical", "pg19-birep")
    sb("oltp_read_write", "cleanup >/dev/null 2>&1||true")
    if is_log: drop_sb_sub(hs, pt, u, pw, sub, t == "pg19-birep", pq_fn=pq)
    if sb("oltp_read_write", "prepare >/tmp/sb_p.out 2>&1"):
        err = "prep:" + bc(["head", "-n", "2", "/tmp/sb_p.out"], "", False).stdout.replace("\n", " ").strip()[:60]
        return {su: row(t, su, sc, th, dur, 0, 0, 0, 0, 0, 0, 0, 0, "EXPECTED_LIMITATION_UNSUPPORTED", 0, err) for su, _, th, dur, _ in suites}
    if is_log:
        dump = de(h1, ["pg_dump", "-U", u, "-d", "labdb", "-s", "-t", "sbtest*"], pw).stdout
        sp.run(["docker", "exec", "-i", "-e", f"PGPASSWORD={pw}", hs[1], "psql", "-U", u, "-d", "labdb", "-v", "ON_ERROR_STOP=1"], input=dump, text=True, check=True, stdout=sp.DEVNULL)
        ref_sub(hs[1], pt, u, pw, sub, "true", pq_fn=pq); wait_sub_ready(hs[1], pt, u, pw, sub, pq_fn=pq)
        if t == "pg19-birep": ref_sub(hs[0], pt, u, pw, "sub_from_node2", "false", pq_fn=pq)
    elif len(hs) > 1: wcnt(hs[1], pt, u, pw, "sbtest4", 10000)
    pats, res = (r"transactions:\s+(\d+)\s+\(([0-9.]+)", r"queries:\s+\d+\s+\(([0-9.]+)", r"ignored errors:\s+(\d+)", r"avg:\s+([0-9.]+)", r"95th percentile:\s+([0-9.]+)"), {}
    for su, lua, th, dur, wl in suites:
        note = f"{lua} 4x10k"
        if sb(lua, f"--threads={th} --time={dur} run >/tmp/sb_r.out 2>&1"):
            note = f"{lua} ps=off"
            if sb(lua, f"--threads={th} --time={dur} --db-ps-mode=disable run >/tmp/sb_r.out 2>&1"):
                res[su] = row(t, su, sc, th, dur, 0, 0, 0, 0, 0, 0, 0, 0, "EXPECTED_LIMITATION_UNSUPPORTED", 0, "run:" + bc(["tail", "-n", "2", "/tmp/sb_r.out"], "", False).stdout.replace("\n", " ").strip()[:60]); continue
        s = bc(["cat", "/tmp/sb_r.out"]).stdout
        if wl and logf is not None: wlog(logf, s)
        tx, qm, em, am, pm = [re.search(x, s) for x in pats]
        res[su] = row(t, su, sc, th, dur, float(tx.group(2)) if tx else 0, float(qm.group(1)) if qm else 0, float(am.group(1)) if am else 0, 0, float(pm.group(1)) if pm else 0, int(tx.group(1)) if tx else 0, int(em.group(1)) if em else 0, 0, "PASS", 0, note)
    sb("oltp_read_write", "cleanup >/dev/null 2>&1||true")
    if is_log: wait_wal_replay(hs[0], pt, u, pw, pq_fn=pq); drop_sb_sub(hs, pt, u, pw, sub, t == "pg19-birep", pq_fn=pq)
    return res


def run_append_only_pg19(t: str, hs: list[str], pt: int, u: str, pw: str, sc: int) -> dict:
    """Run H_append_only_insert (using native uuidv7() PK on pg19-birep)."""
    tb, cols = "bench_append_events", "node_id INT NOT NULL,payload INT NOT NULL,created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP"
    if t in ("pg19-birep", "pg19-logical"):
        pk = "UUID PRIMARY KEY DEFAULT uuidv7()" if t == "pg19-birep" else "BIGSERIAL PRIMARY KEY"
        for h in hs: pq(h, pt, u, pw, f"DROP TABLE IF EXISTS {tb} CASCADE;CREATE TABLE {tb}(ev_id {pk},{cols});")
        _sub_setup(t, hs, pt, u, pw); time.sleep(2)
    else:
        pq(hs[0], pt, u, pw, f"DROP TABLE IF EXISTS {tb} CASCADE;CREATE TABLE {tb}(ev_id BIGSERIAL PRIMARY KEY,{cols});")
        if len(hs) > 1: wcnt(hs[1], pt, u, pw, f"information_schema.tables WHERE table_name='{tb}'", 1)
    m, (c, j) = (2 if t in MULTI_WRITER else 1), ((4, 2) if t in MULTI_WRITER else (8, 4))
    tps, avg, sdv, p95, ok, fl, rt = pb_run_pg19(t, "H_append_only_insert", m, c, j, 12, "-f /tmp/s_append.sql -D nid=1", "-f /tmp/s_append.sql -D nid=2", hs, pt, u, pw, None)
    for _ in range(60):
        cnts = [int(pq(h, pt, u, pw, f"SELECT count(*) FROM {tb};") or -1) for h in hs]
        if len(set(cnts)) == 1 and cnts[0] >= ok: break
        time.sleep(1)
    cnts = [int(pq(h, pt, u, pw, f"SELECT count(*) FROM {tb};") or -1) for h in hs]; dr = cnts[0] - ok
    cst = ("PASS_CONVERGED" if t in MULTI_WRITER else "PASS_SINGLE_PRIMARY") if (len(set(cnts)) == 1 and dr == 0) else "DIVERGED"
    return row(t, "H_append_only_insert", sc, 8, 12, tps, "N/A", avg, sdv, p95, ok, fl, rt, cst, dr, f"{'uuidv7 2n' if t == 'pg19-birep' else '1n'} rows={'/'.join(str(x) for x in cnts)}")


run_wan_netem_pg19 = lambda t, ms, d, hs, pt, u, pw, sc, ne, im, logf=None: run_wan_netem(t, ms, d, hs, pt, u, pw, sc, ne, im, pb_run_pg19, reset_ds_pg19, logf=logf, note=f"netem {ms}ms", tc_fn=lambda pc, im, args, chk=True: tc_netem(pc, im, args, chk, sh_fn=sh))
upsert_pg19_csv = lambda p, t, r, to, so: upsert_csv(p, t, r, to, so)
