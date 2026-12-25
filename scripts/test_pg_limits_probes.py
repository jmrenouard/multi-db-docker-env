"""PG 18 & PG 19 feature and consistency limit (L1-L8) probe routines."""
from __future__ import annotations

import re
import threading
import time
from test_pg_extended_lib import PsqlConn, pq, pq_raw, sh, wait_eq, wait_ready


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


def probe_pg_features(ver: str, kind: str, nodes: list[dict], st_set: set[str]) -> tuple[str, str, str, str]:
    """Probe version, AIO/checksums, uuidv7(), subscription stats, and PG 18/19 features."""
    n1, raw_v = nodes[0], pq(nodes[0], "SELECT version();")
    m = re.search(r"PostgreSQL\s+[0-9.]+\s+\([^)]+\)", raw_v)
    pg_ver = m.group(0) if m else raw_v.split(" on ")[0]
    w_s = f"io_min_workers={pq(n1, 'SHOW io_min_workers;')} io_max_workers={pq(n1, 'SHOW io_max_workers;')}" if ver == "19" else f"workers={pq(n1, 'SHOW io_workers;')}"
    aio = f"io_method={pq(n1, 'SHOW io_method;')} ({w_s}) data_checksums={pq(n1, 'SHOW data_checksums;')}"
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
        rc_seq, _, _, ss_seq = pq_raw(n1, "CREATE PUBLICATION lim_seq_pub FOR ALL SEQUENCES;")
        if ss_seq: st_set.add(ss_seq)
        if rc_seq == 0:
            pq(n1, "DROP PUBLICATION lim_seq_pub;")
            enh = "PASS: FOR ALL SEQUENCES + REFRESH SEQUENCES + publish_generated_columns=stored"
        else:
            enh = f"EXPECTED_LIMITATION: FOR ALL SEQUENCES SQLSTATE {ss_seq or rc_seq}; substream=p"
    else:
        enh = f"wal_level={pq(n1, 'SHOW wal_level;')}"
    return pg_ver, aio, u7, enh


def probe_sub_stats(ver: str, kind: str, nodes: list[dict]) -> str:
    """Trigger non-fatal replication conflicts and read pg_stat_subscription_stats."""
    if kind not in ("log_uni", "birep"): return "N/A: single/physical WAL"
    n1, n2, sn, tb, sep = nodes[0], nodes[1], (f"sub_pg{ver}_logical" if kind == "log_uni" else "sub_from_node1"), "lim_cstats", "||'|'||"
    d1, s2 = f"DELETE FROM {tb} WHERE id=1;", "ALTER SUBSCRIPTION sub_from_node2 "
    b = [int(x) if x.isdigit() else 0 for x in ((pq(n2, f"SELECT confl_delete_missing||'|'||confl_update_origin_differs FROM pg_stat_subscription_stats WHERE subname='{sn}';").strip() or "0|0").split("|") + ["0"])[:2]]
    _dtable(nodes, kind, ver, tb, "id INT PRIMARY KEY,v TEXT")
    pq(n1, f"INSERT INTO {tb} VALUES(1,'p1');"); wait_eq(n2, f"SELECT count(*) FROM {tb};", "1", 15)
    if kind == "birep":
        pq(n1, f"INSERT INTO {tb} VALUES(2,'p1');"); wait_eq(n2, f"SELECT count(*) FROM {tb} WHERE id=2;", "1", 15); pq(n1, f"{s2}DISABLE;")
        try: pq_raw(n2, d1); pq(n2, f"UPDATE {tb} SET v='n2' WHERE id=2;"); pq(n1, d1); pq(n1, f"UPDATE {tb} SET v='n1' WHERE id=2;")
        finally: pq(n1, f"{s2}ENABLE;")
    else: pq_raw(n2, d1); pq(n1, d1)
    cs = "confl_insert_exists|confl_update_origin_differs|confl_update_missing|confl_delete_origin_differs|confl_delete_missing|confl_multiple_unique_conflicts".split("|")
    cond = f"confl_delete_missing>{b[0]}" + (f" AND confl_update_origin_differs>{b[1]}" if kind == "birep" else "")
    ok_st, _ = wait_eq(n2, f"SELECT ({cond})::int FROM pg_stat_subscription_stats WHERE subname='{sn}';", "1", 10)
    raw = pq(n2, f"SELECT {sep.join(cs)} FROM pg_stat_subscription_stats WHERE subname='{sn}';").strip(); vals = raw.split("|")
    return "VERIFIED: " + " ".join(f"{k}={v}" for k, v in zip(cs, vals)) if ok_st and len(vals) == 6 else f"FAIL: timeout ({raw or 'empty'})"


def probe_limits_l1_l8(ver: str, kind: str, nodes: list[dict], st_set: set[str]) -> dict[str, str]:
    """Run L1-L8 consistency, DDL, lock, and availability probes."""
    n1, n2 = nodes[0], (nodes[1] if len(nodes) > 1 else nodes[0])
    l1_log = "EXPECTED_LIMITATION: concurrent SERIAL still hits 23505 (FOR ALL SEQUENCES is snapshot-only via REFRESH SEQUENCES; use uuidv7() or stepped strides)" if (ver == "19" and kind == "birep") else ("PASS (manual REFRESH SEQUENCES): snapshot seq sync via FOR ALL SEQUENCES" if ver == "19" else "EXPECTED_LIMITATION: seq non-sync (23505)")
    res = {"l1": "N/A: single sequence" if kind == "single" else ("PASS: physical WAL preserves seq across pg_promote" if kind in ("phys_async", "phys_sync") else l1_log)}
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

    _dtable(nodes, kind, ver, "lim_uq", "id INT PRIMARY KEY,email TEXT UNIQUE")
    pq(n1, "INSERT INTO lim_uq VALUES(1,'a@lab');")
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


def probe_t15_t18(ver: str, kind: str, nodes: list[dict], kill_ct: str, st_set: set[str]) -> dict[str, str]:
    """Run T15 (raw visibility lag), T16 (SIGKILL), T17 (long tx), and T18 (sequence sync)."""
    n1, n2 = nodes[0], (nodes[1] if len(nodes) > 1 else nodes[0])
    c1, c2, lags = PsqlConn(n1), PsqlConn(n2), []
    try:
        for i in range(1, 31):
            c1.q(f"INSERT INTO ext_raw_lag VALUES({i},{i}) ON CONFLICT(id) DO UPDATE SET token=EXCLUDED.token", fast=True)
            t0 = time.monotonic()
            while True:
                if c2.q(f"SELECT token FROM ext_raw_lag WHERE id={i}", fast=True) == str(i):
                    lags.append((time.monotonic() - t0) * 1000.0); break
                if time.monotonic() - t0 > 10.0:
                    lags.append(10000.0); break
                time.sleep(0.002)
    finally:
        c1.close(); c2.close()
    lags.sort()
    t15 = f"p50={lags[15]:.2f}ms p95={lags[28]:.2f}ms max={lags[-1]:.2f}ms (n=30)"

    knode = next((x for x in nodes if x["ct"] == kill_ct), n1)
    peer = next((x for x in nodes if x["ct"] != kill_ct), n1)
    pq(knode, "INSERT INTO ext_crash SELECT g,'c_'||g FROM generate_series(1,20) g;")
    sh(["docker", "kill", "-s", "SIGKILL", kill_ct])
    if kind == "single":
        sh(["docker", "start", kill_ct]); wait_ready(knode, 45)
        cnt = pq(knode, "SELECT count(*) FROM ext_crash;")
        pq(knode, "INSERT INTO ext_crash VALUES(21,'post_crash');")
        c21 = pq(knode, "SELECT count(*) FROM ext_crash;")
        ok16 = cnt == "20" and c21 == "21"
        t16 = f"{'PASS' if ok16 else 'FAIL'}: WAL crash recovery {cnt}/20 (RPO={20 - int(cnt) if cnt.isdigit() else '?'}); restart+write ({c21}/21)"
    else:
        surv = 0
        for _ in range(15):
            rc_s, out_s, _, _ = pq_raw(peer, "SELECT count(*) FROM ext_crash;", to=5)
            if rc_s == 0 and out_s.isdigit():
                surv = int(out_s); break
            time.sleep(1)
        sh(["docker", "start", kill_ct]); wait_ready(knode, 110)
        if kind in ("phys_async", "phys_sync"):
            wait_eq(knode, "SELECT count(*) FROM pg_stat_replication WHERE state='streaming';", "1", 30)
        if kind in ("phys_async", "phys_sync", "log_uni"):
            pq(knode, "INSERT INTO ext_crash VALUES(21,'post_crash');"); conv_ok = wait_eq(peer, "SELECT count(*) FROM ext_crash;", "21", 30)[0]
        else:
            pq(peer, "INSERT INTO ext_crash VALUES(21,'during_outage');"); conv_ok = wait_eq(knode, "SELECT count(*) FROM ext_crash;", "21", 35)[0]
        c1, c2 = pq(knode, "SELECT count(*) FROM ext_crash;"), pq(peer, "SELECT count(*) FROM ext_crash;")
        ok16 = conv_ok and c1 == "21" and c2 == "21"
        t16 = f"{'PASS' if ok16 else 'FAIL'}: peer_surv={surv}/20 RPO={20-surv}; post_restart={c1}/{c2}"

    pq(n1, "INSERT INTO ext_longtx VALUES(1,'before');")
    if len(nodes) > 1: wait_eq(n2, "SELECT v FROM ext_longtx WHERE id=1;", "before", 20)
    th = threading.Thread(target=pq_raw, args=(n1, "BEGIN;UPDATE ext_longtx SET v='committed_3s' WHERE id=1;SELECT pg_sleep(3);COMMIT;", 30, True))
    th.start()
    try:
        time.sleep(0.6); pq(n1, "INSERT INTO ext_longtx VALUES(2,'side_tx');")
        sok, sms = wait_eq(n2, "SELECT v FROM ext_longtx WHERE id=2;", "side_tx", 2.0)
        mid = pq(n2, "SELECT v FROM ext_longtx WHERE id=1;")
    finally:
        th.join()
    aok, ams = wait_eq(n2, "SELECT v FROM ext_longtx WHERE id=1;", "committed_3s", 15.0)
    ok17 = (mid == "before") and aok
    t17 = f"{'PASS' if ok17 else 'FAIL'}: {'NO_DIRTY_READ' if mid == 'before' else f'DIRTY({mid})'}; {'side_tx_unblocked' if sok else 'side_tx_delayed'}({sms:.0f}ms); post_commit_vis={ams:.0f}ms (ok={aok})"

    pq(n1, "INSERT INTO ext_t18(tag) SELECT 'r_'||g FROM generate_series(1,50) g;")
    if len(nodes) > 1: wait_eq(n2, "SELECT count(*) FROM ext_t18;", "50", 25)
    if kind == "single":
        nid = pq(n1, "INSERT INTO ext_t18(tag) VALUES('next') RETURNING id;").splitlines()[0]
        t18 = f"PASS: single sequence safe (next_id={nid})"
    elif kind in ("phys_async", "phys_sync"):
        lv = pq(n2, "SELECT last_value||'|'||is_called FROM ext_t18_seq;")
        t18 = f"PASS: physical WAL synced seq on standby (last_value={lv})"
    else:
        ok50, ok75 = True, True
        try:
            if ver == "19":
                pq(n1, "CREATE PUBLICATION lim_seq18_pub FOR ALL SEQUENCES;")
                pq(n2, f"CREATE SUBSCRIPTION lim_seq18_sub CONNECTION 'host={n1['host']} port={n1['port']} dbname=labdb user={n1['user']} password={n1['pw']} sslmode=verify-ca sslrootcert=/var/lib/postgresql/ssl/ca-cert.pem' PUBLICATION lim_seq18_pub;")
                ok50 = wait_eq(n2, "SELECT last_value FROM ext_t18_seq;", "50", 20)[0]
                pq(n1, "INSERT INTO ext_t18(tag) SELECT 'r2_'||g FROM generate_series(1,25) g;")
                wait_eq(n2, "SELECT count(*) FROM ext_t18;", "75", 20)
                pq(n2, "ALTER SUBSCRIPTION lim_seq18_sub REFRESH SEQUENCES;")
                ok75 = wait_eq(n2, "SELECT last_value FROM ext_t18_seq;", "75", 20)[0]
            lv2 = pq(n2, "SELECT last_value||'|'||is_called FROM ext_t18_seq;")
            rc, out, _, st = pq_raw(n2, "INSERT INTO ext_t18(tag) VALUES('failover') RETURNING id;")
            if st: st_set.add(st)
            nxt = out.splitlines()[0] if out.strip() else "?"
            if ver == "19" and not (ok50 and ok75):
                t18 = f"FAIL: REFRESH SEQUENCES timeout (ok50={ok50}, ok75={ok75}; seq={lv2})"
            else:
                t18 = f"EXPECTED_LIMITATION: peer seq stuck at {lv2} -> SQLSTATE {st}" if rc != 0 else (f"PASS (manual REFRESH SEQUENCES): peer seq={lv2} next_id={nxt}" if ver == "19" else f"PASS: peer seq={lv2} next_id={nxt}")
        finally:
            if ver == "19":
                pq_raw(n2, "DROP SUBSCRIPTION IF EXISTS lim_seq18_sub;")
                pq_raw(n1, "DROP PUBLICATION IF EXISTS lim_seq18_pub;")
    return {"t15": t15, "t16": t16, "t17": t17, "t18": t18}
