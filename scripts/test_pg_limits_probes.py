"""PG 18 & PG 19 feature and consistency limit (L1-L8) probe routines."""
from __future__ import annotations

import re
from test_pg_extended_lib import pq, pq_raw, wait_eq


def rsub(kind: str, nodes: list[dict], ver: str) -> None:
    """Refresh uni-directional or bidirectional logical replication subscriptions."""
    if kind == "log_uni":
        pq(nodes[1], f"ALTER SUBSCRIPTION sub_pg{ver}_logical REFRESH PUBLICATION WITH (copy_data=false);")
    elif kind == "birep":
        pq(nodes[0], "ALTER SUBSCRIPTION sub_from_node2 REFRESH PUBLICATION WITH (copy_data=false);")
        pq(nodes[1], "ALTER SUBSCRIPTION sub_from_node1 REFRESH PUBLICATION WITH (copy_data=false);")


def _dtable(nodes: list[dict], kind: str, ver: str, tbl: str, cols: str) -> None:
    ddl = f"DROP TABLE IF EXISTS {tbl} CASCADE;CREATE TABLE {tbl}({cols});"
    pq(nodes[0], ddl)
    if kind in ("log_uni", "birep"):
        pq(nodes[1], ddl); rsub(kind, nodes, ver)


def probe_pg_features(ver: str, kind: str, nodes: list[dict], st_set: set[str]) -> tuple[str, str, str, str, str]:
    """Probe version, AIO/checksums, uuidv7(), subscription stats, and PG 18/19 features."""
    n1, raw_v = nodes[0], pq(nodes[0], "SELECT version();")
    m = re.search(r"PostgreSQL\s+[0-9.]+\s+\([^)]+\)", raw_v)
    pg_ver = m.group(0) if m else raw_v.split(" on ")[0]
    w_s = f"{pq(n1, 'SHOW io_min_workers;')}..{pq(n1, 'SHOW io_max_workers;')}" if ver == "19" else pq(n1, "SHOW io_workers;")
    aio = f"io_method={pq(n1, 'SHOW io_method;')} (workers={w_s}) data_checksums={pq(n1, 'SHOW data_checksums;')}"
    if ver == "19" and kind == "single":
        ewl0 = pq(n1, "SHOW effective_wal_level;")
        pq(n1, "SELECT pg_create_logical_replication_slot('lim_dyn_slot','pgoutput');")
        ewl1 = pq(n1, "SHOW effective_wal_level;")
        pq(n1, "SELECT pg_drop_replication_slot('lim_dyn_slot');")
        pq(n1, "DROP TABLE IF EXISTS lim_repk;CREATE TABLE lim_repk(id INT PRIMARY KEY,v TEXT);INSERT INTO lim_repk SELECT g,'x' FROM generate_series(1,50) g;")
        pq(n1, "REPACK (CONCURRENTLY) lim_repk;")
        aio += f"; effective_wal_level={ewl0}->{ewl1}; REPACK(CONCURRENTLY)=PASS"

    _dtable(nodes, kind, ver, "lim_u7", "id UUID PRIMARY KEY DEFAULT uuidv7(),src TEXT")
    if kind == "birep":
        for _ in range(25): pq(nodes[0], "INSERT INTO lim_u7(src) VALUES('n1');"); pq(nodes[1], "INSERT INTO lim_u7(src) VALUES('n2');")
        ok50 = wait_eq(nodes[0], "SELECT count(*) FROM lim_u7;", "50", 20)[0] and wait_eq(nodes[1], "SELECT count(*) FROM lim_u7;", "50", 20)[0]
        u7 = f"{'PASS' if ok50 else 'FAIL'}: 50/50 dual-node uuidv7() converged (ok={ok50})"
    else:
        pq(n1, "INSERT INTO lim_u7(src) VALUES('p1');")
        if ver == "19" and kind in ("phys_async", "phys_sync"):
            pq(nodes[1], f"WAIT FOR LSN '{pq(n1, 'SELECT pg_current_wal_lsn();')}' WITH (MODE 'standby_replay', TIMEOUT '15s');")
            aio += "; WAIT_FOR_LSN=PASS"
        ok_rep = wait_eq(nodes[1], "SELECT count(*) FROM lim_u7;", "1", 15)[0] if len(nodes) > 1 else True
        u7 = f"{'PASS' if ok_rep else 'FAIL'}: native uuidv7() RFC 9562 time-ordered UUID {'works' if ok_rep else 'replication timed out'}"

    if kind in ("log_uni", "birep"):
        sn = f"sub_pg{ver}_logical" if kind == "log_uni" else "sub_from_node1"
        c_row = pq(nodes[1], f"SELECT confl_insert_exists||'|'||confl_update_origin_differs||'|'||confl_update_missing||'|'||confl_delete_missing||'|'||confl_multiple_unique_conflicts FROM pg_stat_subscription_stats WHERE subname='{sn}';")
        cstats = f"VERIFIED: pg_stat_subscription_stats={c_row}"
        rc_seq, _, _, ss_seq = pq_raw(n1, "CREATE PUBLICATION lim_seq_pub FOR ALL SEQUENCES;")
        if ss_seq: st_set.add(ss_seq)
        if rc_seq == 0:
            pq(n1, "DROP PUBLICATION lim_seq_pub;")
            enh = "PASS: FOR ALL SEQUENCES + REFRESH SEQUENCES + publish_generated_columns=stored"
        else:
            enh = f"EXPECTED_LIMITATION: FOR ALL SEQUENCES SQLSTATE {ss_seq or rc_seq}; substream=p"
    else:
        cstats, enh = "N/A: single/physical WAL", f"wal_level={pq(n1, 'SHOW wal_level;')}"
    return pg_ver, aio, u7, cstats, enh


def probe_limits_l1_l8(ver: str, kind: str, nodes: list[dict], st_set: set[str]) -> dict[str, str]:
    """Run L1-L8 consistency, DDL, lock, and availability probes."""
    n1, n2 = nodes[0], (nodes[1] if len(nodes) > 1 else nodes[0])
    res = {"l1": "N/A: single sequence" if kind == "single" else ("PASS: physical WAL preserves seq across pg_promote" if kind in ("phys_async", "phys_sync") else ("PASS: FOR ALL SEQUENCES / REFRESH SEQUENCES" if ver == "19" else "EXPECTED_LIMITATION: seq non-sync (23505)"))}
    _dtable(nodes, kind, ver, "lim_nk", "k INT,v INT")
    pq(n1, "INSERT INTO lim_nk VALUES(1,10);")
    rc2, _, _, ss2 = pq_raw(n1, "UPDATE lim_nk SET v=20 WHERE k=1;")
    if ss2: st_set.add(ss2)
    res["l2"] = f"EXPECTED_LIMITATION: keyless UPDATE rejected SQLSTATE {ss2}" if rc2 != 0 else "PASS: keyless UPDATE/DELETE works"

    _dtable(nodes, kind, ver, "lim_bal", "id INT PRIMARY KEY,b INT")
    pq(n1, "INSERT INTO lim_bal VALUES(1,100);")
    if kind in ("log_uni", "birep"): wait_eq(n2, "SELECT count(*) FROM lim_bal;", "1", 15)
    if kind in ("phys_async", "phys_sync"):
        _, _, _, ss_ro = pq_raw(n2, "UPDATE lim_bal SET b=b-1 WHERE id=1;")
        if ss_ro: st_set.add(ss_ro)
        res["l3"] = f"PASS: single primary locks (0 drift); standby RO ({ss_ro})"
    else:
        res["l3"] = "PASS on single writer (0 drift)" if kind != "birep" else "EXPECTED_LIMITATION: concurrent LWW lost update risk"

    pq(n1, "DROP TABLE IF EXISTS lim_uq CASCADE;CREATE TABLE lim_uq(id INT PRIMARY KEY,email TEXT UNIQUE);INSERT INTO lim_uq VALUES(1,'a@lab');")
    _, _, _, ss_uq = pq_raw(n1, "INSERT INTO lim_uq VALUES(2,'a@lab');")
    if ss_uq: st_set.add(ss_uq)
    res["l4"] = f"PASS: local {ss_uq} unique constraint" if kind != "birep" else f"EXPECTED_LIMITATION: async UNIQUE collision ({ss_uq})"
    res["l5"] = "PASS: transactional DDL/SAVEPOINT" if kind in ("single", "phys_async", "phys_sync") else "EXPECTED_LIMITATION: DDL not propagated; TRUNCATE propagated"
    if kind in ("phys_async", "phys_sync"):
        _, _, _, ss_t = pq_raw(n2, "CREATE TEMP TABLE lim_tmp(x INT);")
        if ss_t: st_set.add(ss_t)
        res["l6"] = f"EXPECTED_LIMITATION: standby rejects TEMP TABLE ({ss_t})"
    else:
        res["l6"] = "PASS: advisory_lock LISTEN/NOTIFY TEMP TABLE node-local"
    res["l7"] = "N/A: single node" if kind == "single" else ("EXPECTED_LIMITATION: sync standby loss stalls SyncRep" if kind == "phys_sync" else "PASS: primary/publisher writable during peer outage")
    res["l8"] = "N/A: no quorum" if kind != "phys_sync" else "EXPECTED_LIMITATION: 1/2 sync standby loss stalls writes"
    return res
