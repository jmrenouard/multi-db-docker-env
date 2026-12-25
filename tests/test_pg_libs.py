"""Deterministic unit tests for PG benchmark and extended test libraries."""
import csv
import gc
import io
import os
import re
import shutil
import subprocess as sp
import sys
import tempfile
import types
import unittest
import warnings
from contextlib import redirect_stdout
from pathlib import Path
from unittest.mock import patch

SCRIPTS_DIR = str(Path(__file__).resolve().parent.parent / "scripts")
if SCRIPTS_DIR not in sys.path:
    sys.path.insert(0, SCRIPTS_DIR)

import bench_pg18_lib as b18
import bench_pg19_lib as b19
import bench_pg_lib as b1
import bench_pg_opt_common as boc
import bench_pg_opt_workloads as bow
import bench_pg_optimized_lib as bopt
import bench_pg_v2_lib as b2
import test_pg_extended_lib as ext
import test_pg_limits_lib as ll
import test_pg_limits_probes as lp


class TestBenchPgLib(unittest.TestCase):
    def test_row_and_sh(self):
        vals = list(range(len(b1.COLS)))
        r = b1.row(*vals)
        self.assertEqual(len(r), len(b1.COLS))
        self.assertEqual(r["topology"], 0)
        self.assertEqual(r["notes"], len(b1.COLS) - 1)

        ok_cp = sp.CompletedProcess(["echo"], 0, stdout="hi", stderr="")
        fail_cp = sp.CompletedProcess(["false"], 1, stdout="", stderr="boom")
        with patch("bench_pg_lib.sp.run", return_value=ok_cp):
            self.assertEqual(b1.sh(["echo"]).stdout, "hi")
        with patch("bench_pg_lib.sp.run", return_value=fail_cp):
            self.assertEqual(b1.sh(["false"], chk=False).returncode, 1)
            with self.assertRaises(RuntimeError):
                b1.sh(["false"], chk=True)

    def test_wlog_deduplicates_notice_and_strips_latencies(self):
        raw = "\n".join([
            "NOTICE:  No license is installed",
            "NOTICE:  No license is installed",
            "NOTICE:  No license is installed",
            "NOTICE:  No license is installed",
            "statement latencies in milliseconds:",
            "   0.123  10  0  SELECT 1;",
            "tps = 420.50",
        ])
        buf = io.StringIO()
        b1.wlog(buf, raw)
        out = buf.getvalue()
        self.assertEqual(out.count("NOTICE:  No license is installed"), 2)
        self.assertIn("[... repeated NOTICE lines omitted ...]", out)
        self.assertNotIn("statement latencies", out)
        self.assertNotIn("SELECT 1;", out)
        self.assertIn("tps = 420.50", out)

    def test_conv_chk_states(self):
        # Converged multi-node (exp=100, both nodes acc=100)
        with patch.object(b1, "pq", side_effect=["100", "100", "100", "5", "100", "100", "5"]):
            st, dr, note = b1.conv_chk("citus", 5, ["n1", "n2"], 5432, "u", "p")
        self.assertEqual((st, dr), ("PASS_CONVERGED", 0))
        self.assertIn("exp_delta=100", note)

        # Single-primary convergence label
        with patch.object(b1, "time"), patch.object(b1, "pq", side_effect=["50", "50", "50", "3"]):
            st, dr, _ = b1.conv_chk("pg17-sync-streaming", 3, ["n1"], 5432, "u", "p")
        self.assertEqual((st, dr), ("PASS_SINGLE_PRIMARY", 0))

        # Lost-update drift (nodes agree on 80, expected 100)
        with patch.object(b1, "pq", side_effect=["100", "80", "80", "5", "80", "80", "5"]):
            st, dr, _ = b1.conv_chk("citus", 5, ["n1", "n2"], 5432, "u", "p")
        self.assertEqual((st, dr), ("EXPECTED_LIMITATION_LOST_UPDATE", -20))

        # Diverged nodes
        with patch.object(b1, "pq", side_effect=["100", "90", "90", "5", "70", "70", "5"]):
            st, _, _ = b1.conv_chk("citus", 5, ["n1", "n2"], 5432, "u", "p")
        self.assertEqual(st, "EXPECTED_LIMITATION_DIVERGED")

    def test_run_sb_parsing_and_fallback(self):
        sb_out = (
            "    transactions:                        1200   (60.00 per sec.)\n"
            "    queries:                             24000  (1200.00 per sec.)\n"
            "    ignored errors:                      3      (0.15 per sec.)\n"
            "         avg:                                   133.25\n"
            "         95th percentile:                       210.50\n"
        )
        # Prepare failure -> EXPECTED_LIMITATION_UNSUPPORTED
        with patch.object(b1, "bc", side_effect=[
            sp.CompletedProcess([], 0, "", ""),
            sp.CompletedProcess([], 1, "", ""),
            sp.CompletedProcess([], 0, "err line1\nerr line2", ""),
        ]):
            r = b1.run_sb("yugabyte", "h1", 5433, "u", "p", 10, io.StringIO())
        self.assertEqual(r["convergence_status"], "EXPECTED_LIMITATION_UNSUPPORTED")
        self.assertIn("prepare:", r["notes"])

        # Auto ps fails, --db-ps-mode=disable succeeds -> parsed metrics
        with patch.object(b1, "bc", side_effect=[
            sp.CompletedProcess([], 0, "", ""),  # cleanup
            sp.CompletedProcess([], 0, "", ""),  # prepare
            sp.CompletedProcess([], 1, "", ""),  # run auto ps fails
            sp.CompletedProcess([], 0, "", ""),  # run ps disable ok
            sp.CompletedProcess([], 0, sb_out, ""),  # cat output
            sp.CompletedProcess([], 0, "", ""),  # final cleanup
        ]):
            r = b1.run_sb("cockroach", "h1", 26257, "root", "", 10, io.StringIO())
        self.assertEqual(r["convergence_status"], "PASS")
        self.assertEqual(r["tps"], 60.0)
        self.assertEqual(r["qps"], 1200.0)
        self.assertEqual(r["tx_committed"], 1200)
        self.assertEqual(r["tx_failed"], 3)
        self.assertEqual(r["lat_p95_ms"], 210.5)
        self.assertIn("--db-ps-mode=disable", r["notes"])

        # CockroachDB init_ds uses batched SQL generate_series without pgbench -i
        sqls = []
        with patch.object(b1, "pq", side_effect=lambda *a: sqls.append(a[4])), patch.object(b1, "bc") as m_bc:
            b1.init_ds("cockroach", ["crdb1", "crdb2"], 26257, "root", "", 2, 120000)
        m_bc.assert_not_called()
        joined = "\n".join(sqls)
        self.assertTrue(all(x in joined for x in ("unique_rowid()", "(g-1)//10+1", "(g-1)//100000+1", "generate_series(1,50000)", "generate_series(50001,100000)", "generate_series(100001,120000)", "ANALYZE pgbench_accounts;")))

        # pg-birep run_sb syncs sbtest* schema across hs and guards subscriptions
        bcmds = []
        def fake_birep_bc(a, pw="", chk=True):
            bcmds.append(" ".join(a))
            return sp.CompletedProcess(a, 0, sb_out if a == ["cat", "/tmp/sb_r.out"] else "", "")
        with patch.object(b1, "bc", side_effect=fake_birep_bc), \
             patch.object(b1, "drop_sb_sub") as m_drop, \
             patch.object(b1, "ref_sub") as m_ref, \
             patch.object(b1, "wait_sub_ready") as m_wsr, \
             patch.object(b1, "wait_wal_replay") as m_wwr:
            rb = b1.run_sb("pg-birep", "n1", 5432, "u", "pw", 2, io.StringIO(), hs=["n1", "n2"])
        self.assertEqual((rb["convergence_status"], m_drop.call_count), ("PASS", 2))
        self.assertEqual(m_drop.call_args_list[0].kwargs, {"birep": True})
        self.assertTrue(any("set -o pipefail; pg_dump" in c and "-s -t 'sbtest*'" in c and "-h n2" in c for c in bcmds))
        self.assertEqual([c.args for c in m_ref.call_args_list], [("n2", 5432, "u", "pw", "sub_from_node1", "true"), ("n1", 5432, "u", "pw", "sub_from_node2")])
        m_wsr.assert_called_once_with("n2", 5432, "u", "pw", "sub_from_node1")
        m_wwr.assert_called_once_with("n1", 5432, "u", "pw")

        # pg-birep run_sb still cleans up and drops subscriptions when both run calls fail
        fcmds = []
        def fail_run_bc(a, pw="", chk=True):
            s = " ".join(a)
            fcmds.append(s)
            return sp.CompletedProcess(a, 1 if " run " in s else 0, "err" if a[:1] == ["tail"] else "", "")
        with patch.object(b1, "bc", side_effect=fail_run_bc), \
             patch.object(b1, "drop_sb_sub") as m_drop2, \
             patch.object(b1, "ref_sub"), patch.object(b1, "wait_sub_ready"), \
             patch.object(b1, "wait_wal_replay", side_effect=RuntimeError("lag")):
            rf = b1.run_sb("pg-birep", "n1", 5432, "u", "pw", 2, io.StringIO(), hs=["n1", "n2"])
        self.assertEqual((rf["convergence_status"], m_drop2.call_count), ("EXPECTED_LIMITATION_UNSUPPORTED", 2))
        self.assertEqual(sum(1 for c in fcmds if " cleanup " in c), 2)

    def test_pb_run_abort_sampling_cleanup_and_dual_rc(self):
        cmds = []
        cp = sp.CompletedProcess
        def fake_bc(a, pw="", chk=True):
            cmds.append(" ".join(a))
            return cp(a, 0, "450.00|2.100|0.300|3.500|900|0|1" if a[:1] == ["python3"] else "tps = 450.0\n", "")
        with patch.object(b1, "bc", side_effect=fake_bc):
            self.assertEqual(b1.pb_run("pg-birep", "C_multinode_ro", 2, 4, 2, 10, "", "", ["n1", "n2"], 5432, "u", "p$1")[0], 450.0)
        self.assertTrue(any("--sampling-rate=0.05" in c and 'r1=0; wait "$p1"' in c for c in cmds))
        self.assertEqual(cmds.count("bash -c rm -f /tmp/pb_*.out /tmp/pbl_*"), 2)
        for out_txt, rc in (("Run was aborted\n", 1), ("", 0)):
            with patch.object(b1, "bc", side_effect=[cp([], 0, "", ""), cp([], rc, "", ""), cp([], 0, out_txt, ""), cp([], 0, "0.00|0|0|0|0|0|0", ""), cp([], 0, "", "")]):
                with self.assertRaises(RuntimeError):
                    b1.pb_run("citus", "A_single_rw", 1, 4, 2, 5, "", "", ["n1"], 5432, "u", "pw")

    def test_wcnt_wait_sub_wal_replay_and_reset_ds(self):
        with patch.object(b1, "pq", return_value="0"), patch.object(b1.time, "sleep"):
            with self.assertRaises(RuntimeError): b1.wcnt("n1", 5432, "u", "pw", "pgbench_accounts", 10, to_s=2)
            with self.assertRaises(RuntimeError): b1.wait_sub_ready("n2", 5432, "u", "pw", "sub_x", to_s=2)
        with patch.object(b1, "pq", side_effect=["0/100", "1", "0"]), patch.object(b1.time, "sleep"):
            b1.wait_wal_replay("n1", 5432, "u", "pw", to_s=3)
        with patch.object(b1, "pq", side_effect=["0/100", "1", "1"]), patch.object(b1.time, "sleep"):
            with self.assertRaises(RuntimeError): b1.wait_wal_replay("n1", 5432, "u", "pw", to_s=2)
        seen = []
        with patch.object(b1, "pq", side_effect=lambda *a: (seen.append((a[0], a[4])), "1")[1]), patch.object(b1, "wcnt"), patch.object(b1.time, "sleep"):
            b1.reset_ds("pg-birep", ["n1", "n2"], 5432, "u", "pw")
            self.assertTrue(any(h == "n2" and "UPDATE pgbench_accounts" in q for h, q in seen))
            seen.clear()
            b1.reset_ds("pgedge", ["n1", "n2"], 5432, "u", "pw")
            self.assertFalse(any(h == "n2" and "UPDATE pgbench_accounts" in q for h, q in seen))


class TestBenchPgV2Lib(unittest.TestCase):
    def test_assert_zero_poc_containers(self):
        with patch.object(b2, "sh", return_value=sp.CompletedProcess([], 0, "other_app\n", "")):
            b2.assert_zero_poc_containers()
        with patch.object(b2, "sh", return_value=sp.CompletedProcess([], 0, "pg17_primary\nbench_client\n", "")):
            with self.assertRaises(RuntimeError) as ctx:
                b2.assert_zero_poc_containers()
            self.assertIn("pg17_primary", str(ctx.exception))

    def test_pb_run_v2_single_primary_routing(self):
        with patch.object(b2, "pb_run", return_value=(1.0, 2.0, 0.5, 3.0, 10, 0, 0)) as m_pb:
            b2.pb_run_v2("pg17-sync-streaming", "B_disjoint_rw", 2, 4, 2, 5, "a1", "a2", ["n1", "n2"], 5432, "u", "p")
            self.assertEqual(m_pb.call_args.args[8], ["n1", "n1"])
            b2.pb_run_v2("pg17-sync-streaming", "C_multinode_ro", 2, 4, 2, 5, "a1", "a2", ["n1", "n2"], 5432, "u", "p")
            self.assertEqual(m_pb.call_args.args[8], ["n1", "n2"])

    def test_csv_append_preserving_and_upsert_modular(self):
        r_a = b1.row("topoA", "S1", 10, 8, 20, 100, 0, 1, 0, 2, 10, 0, 0, "PASS", 0, "a")
        r_b1 = b1.row("topoB", "S2", 10, 8, 20, 200, 0, 1, 0, 2, 20, 0, 0, "PASS", 0, "b2")
        r_b2 = b1.row("topoB", "S1", 10, 8, 20, 250, 0, 1, 0, 2, 25, 0, 0, "PASS", 0, "b1")
        with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as tmp:
            p = Path(tmp) / "summary.csv"
            b2.upsert_modular_csv(p, "topoB", [r_b1], ["topoA", "topoB"], ["S1", "S2"])
            b2.upsert_modular_csv(p, "topoA", [r_a], ["topoA", "topoB"], ["S1", "S2"])
            b2.upsert_modular_csv(p, "topoB", [r_b1, r_b2], ["topoA", "topoB"], ["S1", "S2"])
            with p.open(encoding="utf-8") as fh:
                rows = list(csv.DictReader(fh))
            self.assertEqual([(r["topology"], r["suite"]) for r in rows], [("topoA", "S1"), ("topoB", "S1"), ("topoB", "S2")])

            b2.append_summary_preserving(p, "topoB", [r_b2])
            with p.open(encoding="utf-8") as fh:
                rows2 = list(csv.DictReader(fh))
            self.assertEqual([(r["topology"], r["suite"]) for r in rows2], [("topoA", "S1"), ("topoB", "S1")])

    def test_append_summary_preserving_missing_file_writes_header(self):
        r1 = b1.row("pg17-async-streaming", "A_single_rw", 2, 8, 20, 310, "N/A", 1.5, 0.2, 2.5, 6000, 0, 0, "PASS_SINGLE_PRIMARY", 0, "ok")
        with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as tmp:
            p = Path(tmp) / "missing" / "benchmark_summary.csv"
            b2.append_summary_preserving(p, "pg17-async-streaming", [r1])
            with p.open(encoding="utf-8", newline="") as fh:
                rows = list(csv.DictReader(fh))
            self.assertEqual([r["topology"] for r in rows], ["pg17-async-streaming"])
            self.assertFalse(p.with_suffix(".csv.tmp").exists())


class TestPgExtendedLib(unittest.TestCase):
    def setUp(self):
        self.node = {"ct": "n1", "host": "h1", "port": 5432, "user": "u", "pw": "secret"}

    def test_dexec_pq_raw_and_pq(self):
        self.assertEqual(ext._dexec(self.node, ["psql"], True), ["docker", "exec", "-i", "-e", "PGPASSWORD=secret", "ext_client", "psql"])
        nopw = {**self.node, "pw": ""}
        self.assertNotIn("-e", ext._dexec(nopw, ["psql"], False))

        with patch("test_pg_extended_lib.sp.run", return_value=sp.CompletedProcess([], 1, "", "ERROR:  23503: fk violation")):
            rc, out, err, ss = ext.pq_raw(self.node, "INSERT 1")
        self.assertEqual((rc, ss), (1, "23503"))

        with patch("test_pg_extended_lib.sp.run", side_effect=sp.TimeoutExpired(["psql"], 5)):
            self.assertEqual(ext.pq_raw(self.node, "SELECT 1", to=5), (124, "", "TIMEOUT", "TIMEOUT"))

        with patch.object(ext, "pq_raw", return_value=(1, "", "bad sql", "42601")):
            with self.assertRaises(RuntimeError):
                ext.pq(self.node, "BAD")

    def test_wait_eq_wait_ready_and_probes(self):
        with patch.object(ext, "pq_raw", side_effect=[(0, "0", "", ""), (0, "1", "", "")]), patch("test_pg_extended_lib.time.sleep"):
            ok, _ = ext.wait_eq(self.node, "SELECT 1", "1", to_s=5.0)
        self.assertTrue(ok)

        with patch.object(ext, "pq_raw", return_value=(0, "1", "", "")):
            ext.wait_ready(self.node, to_s=5.0)

        with patch.object(ext, "pq", return_value=""):
            res = ext.run_t11_bulk("single", [self.node], set())
        self.assertIn("PASS:", res)
        self.assertIn("single-view", res)

        with patch.object(ext, "pq_raw", return_value=(0, "", "", "")), \
             patch.object(ext, "pq", side_effect=["65536|abcdef123456", "65536|abcdef123456"]), \
             patch.object(ext, "wait_eq", return_value=(True, 1.0)):
            fid = ext.run_t14_fidelity("birep", [self.node, {**self.node, "ct": "n2"}], set())
        self.assertIn("PASS: 2/2 identical md5=abcdef12", fid)


class TestBenchPgOptimizedLib(unittest.TestCase):
    def test_expected_suites_405_and_zero_containers(self):
        self.assertEqual((len(bopt.TOPO_ORDER), sum(len(bopt.expected_suites(t)) for t in bopt.TOPO_ORDER)), (23, 405))
        self.assertEqual((len(bopt.expected_suites("pg18-standalone")), len(bopt.expected_suites("pg19-standalone"))), (15, 15))
        with patch.object(boc, "sh", return_value=sp.CompletedProcess([], 0, "lp_pg18_user_1\ntradingai\n", "")):
            bopt.assert_zero_opt_containers()
        for bad in ("haproxy_yugabyte\n", "crdb_node1\n", "yt2\n", "bench_client\n", "pg19_stream_primary\n"):
            with patch.object(boc, "sh", return_value=sp.CompletedProcess([], 0, bad, "")):
                with self.assertRaises(RuntimeError):
                    bopt.assert_zero_opt_containers()

    def test_pg19_opt_dispatch_and_workloads(self):
        for tp in ("pg19-standalone", "pg19-async-streaming", "pg19-sync-streaming", "pg19-logical"):
            self.assertIn(tp, boc.SINGLE_PRIMARY); self.assertNotIn(tp, boc.MULTI_WRITER)
        self.assertIn("pg19-birep", boc.MULTI_WRITER); self.assertIn("pg19_", boc.OPT_PFX)
        self.assertEqual((boc.LOGICAL_SUB["pg19-logical"], boc.LOGICAL_SUB["pg19-birep"]), ("sub_pg19_logical", "sub_from_node1"))
        hs, sqls, subs, wc, seen, ps, drops = ["n1", "n2"], [], [], [], [], [], []
        with patch.object(bopt, "pq", side_effect=lambda *a: (sqls.append(a[4]), "1")[1]), \
             patch.object(bopt, "ref_sub", side_effect=lambda *a: subs.append(a[4])), \
             patch.object(bopt, "bc"), patch.object(bopt, "time"), \
             patch.object(bopt, "wcnt_opt", side_effect=lambda *a, **_k: wc.append(a[0])):
            for tp in ("pg19-birep", "pg19-logical", "pg19-async-streaming", "pg19-sync-streaming"):
                bopt.init_ds_opt(tp, hs, 5432, "u", "pw", 20, 2000000)
            self.assertTrue(any("DEFAULT uuidv7()" in q for q in sqls) and any("BIGSERIAL PRIMARY KEY" in q for q in sqls))
            self.assertEqual((subs, wc), (["sub_from_node2", "sub_from_node1", "sub_pg19_logical"], ["n2"] * 4))
        with patch.object(bow, "pq", side_effect=lambda *a: (seen.append((a[0], a[4])), "10")[1]), \
             patch.object(bow, "wcnt_opt"), patch.object(bow, "time"), patch.object(bow, "bc", return_value=sp.CompletedProcess([], 0, "", "")), \
             patch.object(bow, "de", return_value=sp.CompletedProcess([], 0, "", "")), patch.object(bow.sp, "run"), \
             patch.object(bow, "wait_sub_ready"), patch.object(bow, "_sb_cleanup"), \
             patch.object(bow, "ref_sub", side_effect=lambda *a: ps.append((a[0], a[4]))), \
             patch.object(bow, "drop_sb_sub", side_effect=lambda *a, **_k: drops.append(a[4:])), \
             patch.object(bow, "pb_run_opt", return_value=(125.0, 2.0, 0.2, 3.0, 10, 0, 0)) as m_pb:
            bow.reset_ds_opt("pg19-birep", hs, 5432, "u", "pw")
            self.assertTrue(any(h == "n2" and "UPDATE pgbench_accounts" in q for h, q in seen))
            self.assertEqual((bow._sb_prepare("pg19-logical", hs, 5432, "u", "pw", "--tables=4", 25000, False), bow._sb_prepare("pg19-birep", hs, 5432, "u", "pw", "--tables=4", 25000, False)), (0, 0))
            bow._drop_sb_sub("pg19-birep", hs, 5432, "u", "pw"); bow._drop_sb_sub("pg19-logical", hs, 5432, "u", "pw")
            self.assertEqual(drops, [("sub_from_node1", True), ("sub_pg19_logical", False)])
            rb, rl = bow.run_append_only_opt("pg19-birep", hs, 5432, "u", "pw", 20), bow.run_append_only_opt("pg19-logical", hs, 5432, "u", "pw", 20)
            self.assertEqual((rb["convergence_status"], rl["convergence_status"], m_pb.call_args_list[0].args[2], m_pb.call_args_list[1].args[2]), ("PASS_CONVERGED", "PASS_SINGLE_PRIMARY", 2, 1))
            self.assertEqual(ps, [("n2", "sub_pg19_logical"), ("n2", "sub_from_node1"), ("n1", "sub_from_node2"), ("n2", "sub_from_node1"), ("n1", "sub_from_node2"), ("n2", "sub_pg19_logical")])

    def test_completed_topologies_and_upsert_opt_csv(self):
        with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as tmp:
            p = Path(tmp) / "benchmark_optimized.csv"
            self.assertEqual(bopt.completed_topologies(p), set())
            bopt.upsert_opt_csv(p, "cockroach-rc", [bopt.row("cockroach-rc", s, 20, 8, 15, 10, "N/A", 1, 0, 2, 100, 0, 0, "PASS", 0, "ok") for s in bopt.expected_suites("cockroach-rc")[:-1]])
            self.assertEqual(bopt.completed_topologies(p), set())
            bopt.upsert_opt_csv(p, "pg18-standalone", [bopt.row("pg18-standalone", s, 20, 8, 15, 500, "N/A", 2, 0, 4, 5000, 0, 0, "PASS", 0, "ok") for s in bopt.expected_suites("pg18-standalone")])
            self.assertEqual(bopt.completed_topologies(p), {"pg18-standalone"})
            bopt.upsert_opt_csv(p, "pg17-standalone", [bopt.row("pg17-standalone", "A_single_rw", 20, 8, 15, 400, "N/A", 2, 0, 4, 4000, 0, 0, "PASS", 0, "ok")])
            with p.open(encoding="utf-8", newline="") as fh:
                rows = list(csv.DictReader(fh))
            self.assertEqual(rows[0]["topology"], "pg17-standalone")
            self.assertEqual(rows[-1]["topology"], "cockroach-rc")

    def test_init_ds_opt_engine_specific_paths(self):
        calls = []
        with patch.object(bopt, "pq", side_effect=lambda *a: (calls.append(("pq", a[0], a[4])), "1")[1]), \
             patch.object(bopt, "bc", side_effect=lambda *a: calls.append(("bc", a[0]))), \
             patch.object(bopt, "sh", side_effect=lambda *a: calls.append(("sh", a[0]))), \
             patch.object(bopt, "bctl"), patch.object(bopt, "wcnt_opt"), \
             patch.object(bow, "pq", side_effect=lambda *a: calls.append(("ypq", a[0], a[4]))), \
             patch.object(bopt, "time") as mt:
            mt.sleep = lambda *_: None
            bopt.init_ds_opt("citus", ["citus_coord"], 5432, "postgres", "pw", 20, 2000000)
            citus_sql = [c[2] for c in calls if c[0] == "pq"]
            self.assertIn("DROP TABLE IF EXISTS pgbench_history CASCADE;", citus_sql)
            self.assertTrue(any("colocate_with=>'pgbench_accounts'" in s for s in citus_sql))
            self.assertTrue(any("fillfactor=90" in s for s in citus_sql))

            calls.clear()
            bopt.init_ds_opt("yugabyte", ["yb-node1"], 5433, "yugabyte", "", 1, 100000)
            yb_sql = "\n".join(c[2] for c in calls if c[0] == "pq")
            self.assertIn("ALTER SEQUENCE pgbench_history_hid_seq CACHE 1000;", yb_sql)
            self.assertIn("ANALYZE pgbench_branches;", yb_sql)
            self.assertFalse(any(c[0] == "bc" for c in calls))

            calls.clear()
            bopt.init_ds_opt("cockroach-rc", ["crdb_node1"], 26257, "bench", "", 1, 100000)
            crdb_sql = "\n".join(c[2] for c in calls if c[0] == "pq")
            self.assertIn("(g-1)//100000+1", crdb_sql)
            self.assertIn("fillfactor=90", crdb_sql)

            calls.clear()
            bopt.init_ds_opt("pgedge", ["pgedge_node1", "pgedge_node2"], 5432, "postgres", "pw", 1, 100000)
            self.assertTrue(any("spock.delta_apply" in c[2] for c in calls if c[0] == "pq"))

            calls.clear()
            bopt.init_ds_opt("bucardo", ["bucardo_node1", "bucardo_node2"], 5432, "postgres", "pw", 1, 100000)
            self.assertTrue(any("quick_delta_check=1" in " ".join(c[1]) for c in calls if c[0] == "sh"))
            self.assertTrue(any("autokick=1" in " ".join(c[1]) for c in calls if c[0] == "sh"))

            calls.clear()
            bopt.init_ds_opt("yt-cluster-async", ["yt1", "yt2", "yt3"], 5432, "postgres", "pw", 1, 100000, yt_am=True)
            self.assertTrue(any("uuidv7()" in c[2] for c in calls if c[0] == "pq"))
            self.assertTrue(any(bow.YT_ASYNC_CFG in c[2] for c in calls if c[0] == "ypq"))

    def test_reset_ds_opt_sysbench_retry_and_wan_netem_cleanup(self):
        rst_calls = []
        with patch.object(bow, "pq", side_effect=lambda *a: (rst_calls.append((a[0], a[4])), "5")[1]), \
             patch.object(bow, "wcnt_opt"), patch.object(bow, "time"):
            bopt.reset_ds_opt("pgedge", ["n1", "n2", "n3"], 5432, "postgres", "pw")
        updates = [q for h, q in rst_calls if "UPDATE pgbench_accounts" in q]
        self.assertEqual(len(updates), 1)
        self.assertEqual(rst_calls[-1][0], "n1")

        sb_out = "transactions: 500 (50.00 per sec.)\nqueries: 10000 (1000.00 per sec.)\nignored errors: 4 (0.40 per sec.)\navg: 20.0\n95th percentile: 45.0\n"
        cmds = []
        def fake_bc(a, pw="", chk=True):
            cmds.append(" ".join(a))
            return sp.CompletedProcess(a, 0, sb_out if a == ["cat", "/tmp/sb_r.out"] else "", "")
        with patch.object(bow, "bc", side_effect=fake_bc), patch.object(bow, "pq", return_value="1"), \
             patch.object(bow, "de", return_value=sp.CompletedProcess([], 0, "", "")), \
             patch.object(bow, "yt_setup_opt"), patch.object(bow.sp, "run"), patch.object(bow, "time"):
            res = bopt.run_sysbench_opt("yt-cluster-async", ["yt1", "yt2"], 5432, "postgres", "pw", 20, [("E_sysbench_oltp_rw", "oltp_read_write", 8, 15, True), ("E3_sysbench_oltp_wo", "oltp_write_only", 8, 12, False)], sb_sz=25000, yt_am=True)
        self.assertEqual(res["E_sysbench_oltp_rw"]["retries_40001"], 4)
        self.assertEqual(sum(1 for c in cmds if "sysbench oltp_read_write" in c and "prepare" in c), 2)
        self.assertTrue(any("/tmp/sb_wrap.lua" in c and "--table-size=25000" in c for c in cmds))

        tc_ops = []
        with patch.object(bow, "reset_ds_opt"), \
             patch.object(bow, "_tc", side_effect=lambda pc, img, args, chk=True: tc_ops.append((pc, args[0]))), \
             patch.object(bow, "pb_run_opt", side_effect=RuntimeError("abort")), patch.object(bow, "time"):
            with self.assertRaises(RuntimeError):
                bopt.run_wan_netem_opt("citus", 25, 12, ["citus_coord"], 5432, "postgres", "pw", 20, ["citus_worker1", "citus_worker2"], "img")
        self.assertEqual(tc_ops, [("citus_worker1", "replace"), ("citus_worker2", "replace"), ("citus_worker1", "del"), ("citus_worker2", "del")])

    def test_sb_prepare_skips_bucardo_slave_wait(self):
        with patch.object(bow, "_sb_cleanup"), \
             patch.object(bow, "bc", return_value=sp.CompletedProcess([], 0, "", "")), \
             patch.object(bow, "wcnt_opt") as m_wcnt:
            for topo, hosts in (
                ("bucardo", ["bucardo_node1", "bucardo_node2"]),
                ("yugabyte", ["yb-node1", "yb-node2", "yb-node3"]),
                ("cockroach-rc", ["crdb_node1", "crdb_node2", "crdb_node3"]),
            ):
                self.assertEqual(bow._sb_prepare(topo, hosts, 5432, "postgres", "pw", "--tables=4", 25000, False), 0)
            m_wcnt.assert_not_called()

            self.assertEqual(bow._sb_prepare("pgedge", ["pgedge_node1", "pgedge_node2", "pgedge_node3"], 5432, "postgres", "pw", "--tables=4", 25000, False), 0)
            self.assertEqual([c.args[0] for c in m_wcnt.call_args_list], ["pgedge_node2", "pgedge_node3"])

    def test_optimized_runner_sources_dotenv_before_pg_pass(self):
        runner = Path(__file__).resolve().parent.parent / "scripts" / "bench_pg_optimized_runner.sh"
        src = runner.read_text(encoding="utf-8")
        dotenv_stmt = "[ -f .env ] && { set -a; . ./.env; set +a; }"
        self.assertIn(dotenv_stmt, src)
        self.assertLess(src.index('cd "$BENCH_ROOT"'), src.index(dotenv_stmt))
        self.assertLess(src.index(dotenv_stmt), src.index("export PG_PASS="))
        if not shutil.which("bash"):
            return
        prologue = "\n".join(src.splitlines()[: src.splitlines().index("exec python3 - \"$@\" <<'PY'")])
        with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as tmp:
            root = Path(tmp)
            (root / "scripts").mkdir()
            (root / "sub").mkdir()
            (root / ".env").write_text("DB_ROOT_PASSWORD=dotenv_secret_check\n", encoding="utf-8", newline="\n")
            (root / "scripts" / "env_probe.sh").write_text(
                prologue + '\nprintf "%s|%s|%s" "$PG_PASS" "$DB_ROOT_PASSWORD" "$PG_LAB_PASSWORD"\n',
                encoding="utf-8",
                newline="\n",
            )
            env = {k: v for k, v in os.environ.items() if k not in ("DB_ROOT_PASSWORD", "PG_LAB_PASSWORD", "PG_PASS")}
            env["PG_LAB_PASSWORD"] = "stale_shell_override"
            res = sp.run(["bash", "../scripts/env_probe.sh"], cwd=root / "sub", env=env, capture_output=True, text=True, check=True)
            self.assertEqual(res.stdout, "dotenv_secret_check|dotenv_secret_check|dotenv_secret_check")

    def test_all_runners_source_dotenv_and_honor_bench_out_dir(self):
        sdir = Path(__file__).resolve().parent.parent / "scripts"
        runners = (
            ("bench_pg_multimaster.sh", "PG_PASS", True),
            ("bench_pg_v2_runner.sh", "PG_PASS", True),
            ("bench_pg18_runner.sh", "PG_PASS", True),
            ("bench_pg19_runner.sh", "PG_PASS", True),
            ("bench_yt_runner.sh", "PG_PASS", False),
            ("bench_pg_optimized_runner.sh", "PG_PASS", True),
            ("test_pg_extended_matrix.sh", "PG_LAB_PASSWORD", False),
        )
        self.assertNotIn("--env-file .env.example", (sdir / "bench_pg_multimaster.sh").read_text(encoding="utf-8"))
        if not shutil.which("bash"):
            return
        with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as tmp:
            root = Path(tmp)
            (root / "scripts").mkdir()
            (root / ".env").write_text("DB_ROOT_PASSWORD=from_dotenv_99\n", encoding="utf-8", newline="\n")
            env = {k: v for k, v in os.environ.items() if k not in ("DB_ROOT_PASSWORD", "PG_LAB_PASSWORD", "PG_PASS", "BENCH_OUT_DIR", "BENCH_OUT_CSV", "BENCH_LOG_DIR")}
            for name, pw_var, has_out in runners:
                with self.subTest(runner=name):
                    src = (sdir / name).read_text(encoding="utf-8")
                    if has_out:
                        self.assertIn("BENCH_OUT_DIR", src)
                    probe = root / "scripts" / f"p_{name}"
                    probe.write_text(src[: src.index("\nexec python3 -")] + f'\nprintf "%s|%s|%s" "${pw_var}" "$DB_ROOT_PASSWORD" "${{BENCH_OUT_DIR:-}}"\n', encoding="utf-8", newline="\n")
                    res = sp.run(["bash", "-c", f"env -u DB_ROOT_PASSWORD -u PG_PASS -u BENCH_OUT_CSV -u BENCH_LOG_DIR PG_LAB_PASSWORD=stale_override BENCH_OUT_DIR=/custom/out_dir bash ./scripts/p_{name}"], cwd=root, env=env, capture_output=True, text=True, check=True)
                    self.assertEqual(res.stdout, "from_dotenv_99|from_dotenv_99|/custom/out_dir")

    def test_pb_run_opt_abort_reset_birep_append_only_and_yt_retry_socket_drop(self):
        with patch.object(boc, "bc", side_effect=[
            sp.CompletedProcess([], 0, "", ""), sp.CompletedProcess([], 0, "", ""),
            sp.CompletedProcess([], 0, "Run was aborted\n", ""), sp.CompletedProcess([], 0, "", ""),
        ]):
            with self.assertRaises(RuntimeError):
                boc.pb_run_opt("pg18-birep", "A_single_rw", 1, 4, 2, 5, "", "", ["n1"], 5432, "u", "pw")
        seen = []
        with patch.object(bow, "pq", side_effect=lambda *a: (seen.append((a[0], a[4])), "2")[1]), \
             patch.object(bow, "wcnt_opt"), patch.object(bow, "time"):
            bow.reset_ds_opt("pg18-birep", ["n1", "n2"], 5432, "postgres", "pw")
        self.assertTrue(any(h == "n2" and "UPDATE pgbench_accounts" in q for h, q in seen))
        with patch.object(bow, "pq", return_value="10"), patch.object(bow, "ref_sub"), patch.object(bow, "time"), \
             patch.object(bow, "pb_run_opt", return_value=(120.0, 2.0, 0.2, 3.0, 10, 0, 0)):
            self.assertEqual(bow.run_append_only_opt("pg18-birep", ["n1", "n2"], 5432, "postgres", "pw", 20)["convergence_status"], "PASS_CONVERGED")
        with patch.object(boc, "pq", side_effect=["20", "20", "20", "2", "20", "2"]):
            self.assertEqual(boc.conv_chk_opt("pg18-standalone", 2, ["n1"], 5432, "postgres", "pw")[:2], ("PASS_SINGLE_PRIMARY", 0))

        class FakeErr(Exception): sqlstate = ""
        class FakeOpErr(FakeErr): pass
        st = {"c": 0, "m": 0}
        class FakeConn:
            def __init__(self):
                st["c"] += 1; self.id = st["c"]; self.closed = self.broken = False
            def cursor(self): return types.SimpleNamespace(execute=lambda *_a: None)
            def commit(self):
                if self.id == 1: self.broken = True; raise FakeOpErr("drop")
            def rollback(self): raise FakeErr("dead")
            def close(self): self.closed = True
        fake_pg = types.SimpleNamespace(Error=FakeErr, OperationalError=FakeOpErr, connect=lambda **_kw: FakeConn())
        def fake_mono():
            st["m"] += 1; return 0.0 if st["m"] <= 80 else 5.0
        buf = io.StringIO()
        with patch.dict(sys.modules, {"psycopg": fake_pg}), \
             patch.object(sys, "argv", ["yt_retry.py", "rw", "1", "2", "100", "p$1", "yt1,yt2"]), \
             patch("time.monotonic", side_effect=fake_mono), redirect_stdout(buf):
            exec(compile(b1.YT_RETRY_PY, "YT_RETRY_PY", "exec"), {"__name__": "__main__"})
        parts = buf.getvalue().strip().split("|")
        self.assertEqual(len(parts), 9)
        self.assertGreaterEqual(int(parts[5]), 1)
        self.assertGreaterEqual(int(parts[4]), 1)

    def test_yt_leader_mk_scripts_and_workload_runners_opt(self):
        with patch.object(bopt, "de", side_effect=[
            sp.CompletedProcess([], 0, "yt1, Follower\n", ""),
            sp.CompletedProcess([], 0, 'yt2, Leader"\n', ""),
        ]):
            self.assertEqual(bopt.yt_leader(["yt1", "yt2", "yt3"], "postgres", "pw"), "yt2")
        with patch.object(bopt, "de", return_value=sp.CompletedProcess([], 0, "Follower\n", "")):
            self.assertEqual(bopt.yt_leader(["yt1", "yt2"], "postgres", "pw"), "yt1")

        seen_files = []
        with patch.object(boc, "mk_scripts"), \
             patch.object(boc.sp, "run", side_effect=lambda cmd, **kw: seen_files.append((cmd[-1], kw["input"]))):
            bopt.mk_scripts_opt()
        self.assertEqual([c for c, _ in seen_files], ["cat>/tmp/s_append.sql", "cat>/tmp/sb_wrap.lua", "cat>/tmp/yt_retry.py"])

        with patch.object(bopt, "reset_ds_opt") as m_rst, \
             patch.object(bopt, "pb_run_opt", return_value=(220.0, 4.1, 0.3, 6.2, 500, 1, 2)) as m_pb, \
             patch.object(bopt, "conv_chk_opt", return_value=("PASS_CONVERGED", 0, "ok")) as m_chk:
            r1 = bopt.run_pb_suite_opt("pg18-birep", "B1_disjoint_rw", 2, 4, 2, 10, "a1", "a2", ["n1", "n2"], 5432, "u", "pw", 20, check_conv=True, warm_s=3)
            self.assertEqual((m_rst.call_count, m_pb.call_count, m_chk.call_count, r1["tps"], r1["convergence_status"]), (2, 2, 1, 220.0, "PASS_CONVERGED"))
            r2 = bopt.run_pb_suite_opt("pg18-standalone", "A_single_rw", 1, 8, 4, 10, "a1", "", ["n1"], 5432, "u", "pw", 20, check_conv=False, warm_s=0)
            self.assertEqual((r2["convergence_status"], r2["notes"]), ("PASS", "m=1 c=8 j=4"))

        with patch.object(bopt, "reset_ds_opt") as m_rst, \
             patch.object(bopt, "bc", side_effect=[sp.CompletedProcess([], 0, "", ""), sp.CompletedProcess([], 0, "310.5|2.2|0.4|4.0|900|1|3|5|2\n", "")]), \
             patch.object(bopt, "conv_chk_opt", return_value=("PASS_CONVERGED", 0, "drift=0")):
            ry = bopt.run_yt_retry_opt("yt-cluster", "D_hot_conflict", "rw", 10, ["yt1", "yt2"], 5432, "postgres", "pw", 20, warm_s=2)
        self.assertEqual((m_rst.call_count, ry["tps"], ry["retries_40001"], ry["notes"]), (2, 310.5, 3, "r40001=5 r55409=2 drift=0"))

        tc_ops = []
        with patch.object(bow, "reset_ds_opt"), \
             patch.object(bow, "_tc", side_effect=lambda pc, img, args, chk=True: tc_ops.append((pc, args[0]))), \
             patch.object(bow, "pb_run_opt", return_value=(88.0, 12.0, 1.0, 18.0, 200, 0, 0)), \
             patch.object(bow, "time"):
            rw = bopt.run_wan_netem_opt("pg18-birep", 25, 10, ["n1", "n2"], 5432, "u", "pw", 20, ["n2"], "img", warm_s=2)
        self.assertEqual((rw["convergence_status"], rw["tps"], tc_ops), ("PASS_NETEM_25MS", 88.0, [("n2", "replace"), ("n2", "del")]))

    def test_completed_topologies_resume_skip_multinode_and_missing(self):
        with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as tmp:
            p = Path(tmp) / "opt.csv"
            self.assertEqual(bopt.completed_topologies(p), set())
            rows = [bopt.row("pg18-birep", s, 20, 8, 10, 100, "N/A", 1, 0, 2, 100, 0, 0, "PASS", 0, "ok") for s in bopt.expected_suites("pg18-birep")]
            bopt.upsert_opt_csv(p, "pg18-birep", rows)
            self.assertEqual(bopt.completed_topologies(p), {"pg18-birep"})


class TestBenchPg18Lib(unittest.TestCase):
    def test_assert_zero_pg18_containers(self):
        with patch.object(b18, "sh", return_value=sp.CompletedProcess([], 0, "other_app\npg17_standalone\n", "")):
            b18.assert_zero_pg18_containers()
        for bad in ("pg18_stream_primary\n", "haproxy_pg18_proxy\n", "bench_client\n"):
            with patch.object(b18, "sh", return_value=sp.CompletedProcess([], 0, bad, "")):
                with self.assertRaises(RuntimeError) as ctx:
                    b18.assert_zero_pg18_containers()
                self.assertIn(bad.strip(), str(ctx.exception))

    def test_pb_run_pg18_routing(self):
        with patch.object(b18, "pb_run", return_value=(1.0, 2.0, 0.5, 3.0, 10, 0, 0)) as m_pb:
            for topo in ("pg18-async-streaming", "pg18-sync-streaming", "pg18-logical"):
                b18.pb_run_pg18(topo, "B1_disjoint_rw", 2, 4, 2, 5, "a1", "a2", ["n1", "n2"], 5432, "u", "p")
                self.assertEqual(m_pb.call_args.args[8], ["n1", "n1"])
                b18.pb_run_pg18(topo, "C_multinode_ro", 2, 4, 2, 5, "a1", "a2", ["n1", "n2"], 5432, "u", "p")
                self.assertEqual(m_pb.call_args.args[8], ["n1", "n2"])
            b18.pb_run_pg18("pg18-birep", "B1_disjoint_rw", 2, 4, 2, 5, "a1", "a2", ["n1", "n2"], 5432, "u", "p")
            self.assertEqual(m_pb.call_args.args[8], ["n1", "n2"])
            b18.pb_run_pg18("pg18-birep", "C_multinode_ro", 2, 4, 2, 5, "a1", "a2", ["n1", "n2"], 5432, "u", "p")
            self.assertEqual(m_pb.call_args.args[8], ["n1", "n2"])

    def test_upsert_pg18_csv_ordering_and_idempotency(self):
        topos = ["pg18-standalone", "pg18-birep"]
        suites = ["S1", "S2"]
        r_sa = b1.row("pg18-standalone", "S1", 2, 8, 20, 100, "N/A", 1, 0, 2, 10, 0, 0, "PASS_SINGLE_PRIMARY", 0, "sa")
        r_b2 = b1.row("pg18-birep", "S2", 2, 8, 20, 200, "N/A", 1, 0, 2, 20, 0, 0, "PASS_CONVERGED", 0, "b2")
        r_b1 = b1.row("pg18-birep", "S1", 2, 8, 20, 250, "N/A", 1, 0, 2, 25, 0, 0, "PASS_CONVERGED", 0, "b1")
        r_b1_new = b1.row("pg18-birep", "S1", 2, 8, 20, 300, "N/A", 1, 0, 2, 30, 0, 0, "PASS_CONVERGED", 0, "b1_updated")
        with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as tmp:
            p = Path(tmp) / "benchmark_pg18.csv"
            b18.upsert_pg18_csv(p, "pg18-birep", [r_b2, r_b1], topos, suites)
            b18.upsert_pg18_csv(p, "pg18-standalone", [r_sa], topos, suites)
            b18.upsert_pg18_csv(p, "pg18-birep", [r_b1_new, r_b2], topos, suites)
            with p.open(encoding="utf-8", newline="") as fh:
                rows = list(csv.DictReader(fh))
            self.assertEqual(
                [(r["topology"], r["suite"], r["notes"]) for r in rows],
                [
                    ("pg18-standalone", "S1", "sa"),
                    ("pg18-birep", "S1", "b1_updated"),
                    ("pg18-birep", "S2", "b2"),
                ],
            )

    def test_run_sysbench_pg18_quoting_and_wan_netem_cleanup(self):
        cmds, tc_ops = [], []
        sb_out = "transactions: 100 (10.00 per sec.)\nqueries: 2000 (200.00 per sec.)\nignored errors: 0 (0.00 per sec.)\navg: 5.0\n95th percentile: 9.0\n"
        def fake_bc(a, pw="", chk=True):
            cmds.append(" ".join(a))
            return sp.CompletedProcess(a, 0, sb_out if a == ["cat", "/tmp/sb_r.out"] else "", "")
        with patch.object(b18, "bc", side_effect=fake_bc), patch.object(b18, "de", return_value=sp.CompletedProcess([], 0, "", "")), \
             patch.object(b18.sp, "run"), patch.object(b18, "pq", return_value="1"), patch.object(b18, "wait_sub_ready"), \
             patch.object(b18, "wait_wal_replay"), patch.object(b18, "_drop_sb_sub") as m_drop:
            res = b18.run_sysbench_pg18("pg18-birep", ["n1", "n2"], 5432, "u", "p$1", 2, [("E_sysbench_oltp_rw", "oltp_read_write", 8, 20, False)])
        self.assertEqual((res["E_sysbench_oltp_rw"]["tps"], m_drop.call_count), (10.0, 2))
        self.assertTrue(any('--pgsql-password="$PGPASSWORD"' in c for c in cmds))
        with patch.object(b18, "reset_ds_pg18"), patch.object(b18, "_tc", side_effect=lambda pc, img, args, chk=True: tc_ops.append((pc, args[0]))), \
             patch.object(b18, "pb_run_pg18", return_value=(50.0, 2.0, 0.1, 3.0, 100, 0, 0)), patch("bench_pg_lib.time.sleep"):
            self.assertEqual(b18.run_wan_netem_pg18("pg18-birep", 10, 10, ["n1", "n2"], 5432, "u", "pw", 2, ["n2"], "img")["convergence_status"], "PASS_NETEM_10MS")
        self.assertEqual(tc_ops, [("n2", "replace"), ("n2", "del")])

    def test_pg18_cols_row_mk_scripts_init_reset_and_conv(self):
        self.assertEqual(len(b18.COLS), 16)
        self.assertEqual((b18.COLS[0], b18.COLS[-1]), ("topology", "notes"))
        r = b18.row("pg18-birep", "A_single_rw", 2, 8, 20, 150, "N/A", 1.2, 0.1, 2.0, 300, 0, 0, "PASS", 0, "ok")
        self.assertEqual(set(r.keys()), set(b18.COLS))

        with patch.object(b18, "mk_scripts") as m_base, patch.object(b18.sp, "run") as m_sp:
            b18.mk_scripts_pg18()
        m_base.assert_called_once()
        self.assertIn("bench_append_events", m_sp.call_args.kwargs["input"])

        sqls, subs = [], []
        with patch.object(b18, "pq", side_effect=lambda *a: sqls.append((a[0], a[4]))), \
             patch.object(b18, "_ref", side_effect=lambda *a: subs.append((a[0], a[4]))), \
             patch.object(b18, "bc") as m_bc, patch.object(b18, "wcnt") as m_wc, patch.object(b18.time, "sleep"):
            b18.init_ds_pg18("pg18-birep", ["n1", "n2"], 5432, "u", "pw", 2, 200000)
            self.assertEqual(subs, [("n1", "sub_from_node2"), ("n2", "sub_from_node1")])
            self.assertTrue(all("DEFAULT uuidv7()" in q for _, q in sqls))
            sqls.clear(); subs.clear()
            b18.init_ds_pg18("pg18-logical", ["n1", "n2"], 5432, "u", "pw", 2, 200000)
            self.assertEqual(subs, [("n2", "sub_pg18_logical")])
            sqls.clear()
            b18.init_ds_pg18("pg18-async-streaming", ["n1", "n2"], 5432, "u", "pw", 2, 200000)
            self.assertEqual(len(sqls), 1)
            self.assertGreaterEqual(m_bc.call_count, 3)
            self.assertEqual(m_wc.call_count, 3)

        with patch.object(b18, "reset_ds"), patch.object(b18, "wcnt") as m_wc, patch.object(b18.time, "sleep"):
            b18.reset_ds_pg18("pg18-sync-streaming", ["n1", "n2"], 5432, "u", "pw")
            b18.reset_ds_pg18("pg18-birep", ["n1", "n2"], 5432, "u", "pw")
        self.assertEqual(m_wc.call_count, 1)

        with patch.object(b18, "conv_chk", return_value=("PASS_CONVERGED", 0, "ok")) as m_chk:
            self.assertEqual(b18.conv_chk_pg18("pg18-birep", 10, ["n1", "n2"], 5432, "u", "pw")[0], "PASS_CONVERGED")
        self.assertEqual(m_chk.call_args.kwargs["wait_s"], 35)

    def test_pg18_append_only_sysbench_fallbacks_and_csv_header(self):
        with patch.object(b18, "pq", side_effect=["", "", "120", "120", "120", "120"]), \
             patch.object(b18, "_ref") as m_ref, \
             patch.object(b18, "pb_run_pg18", return_value=(400.0, 2.0, 0.2, 3.5, 120, 0, 0)), \
             patch.object(b18.time, "sleep"):
            row_ok = b18.run_append_only_pg18("pg18-birep", ["n1", "n2"], 5432, "u", "pw", 2)
        self.assertEqual((row_ok["convergence_status"], m_ref.call_count), ("PASS_CONVERGED", 2))
        self.assertIn("uuidv7 2n", row_ok["notes"])

        with patch.object(b18, "pq", side_effect=lambda *a: "50" if "count(*)" in a[4] else ""), \
             patch.object(b18, "_ref"), \
             patch.object(b18, "pb_run_pg18", return_value=(200.0, 3.0, 0.2, 4.0, 80, 0, 0)), \
             patch.object(b18.time, "sleep"):
            row_div = b18.run_append_only_pg18("pg18-logical", ["n1", "n2"], 5432, "u", "pw", 2)
        self.assertEqual((row_div["convergence_status"], row_div["balance_drift"]), ("DIVERGED", -30))

        # Sysbench prepare failure -> EXPECTED_LIMITATION_UNSUPPORTED
        with patch.object(b18, "_sb_cmd", side_effect=[0, 1]), \
             patch.object(b18, "bc", return_value=sp.CompletedProcess([], 0, "prep error\nline2", "")), \
             patch.object(b18, "_drop_sb_sub"):
            prep_fail = b18.run_sysbench_pg18("pg18-standalone", ["n1"], 5432, "u", "pw", 2, [("E_sysbench_oltp_rw", "oltp_read_write", 8, 10, False)])
        self.assertEqual(prep_fail["E_sysbench_oltp_rw"]["convergence_status"], "EXPECTED_LIMITATION_UNSUPPORTED")
        self.assertIn("prep:", prep_fail["E_sysbench_oltp_rw"]["notes"])

        # Sysbench run + ps=off fallback failure -> EXPECTED_LIMITATION_UNSUPPORTED
        with patch.object(b18, "_sb_cmd", side_effect=[0, 0, 1, 1, 0]), \
             patch.object(b18, "bc", return_value=sp.CompletedProcess([], 0, "run boom", "")):
            run_fail = b18.run_sysbench_pg18("pg18-standalone", ["n1"], 5432, "u", "pw", 2, [("E_sysbench_oltp_rw", "oltp_read_write", 8, 10, False)])
        self.assertEqual(run_fail["E_sysbench_oltp_rw"]["convergence_status"], "EXPECTED_LIMITATION_UNSUPPORTED")
        self.assertIn("run:", run_fail["E_sysbench_oltp_rw"]["notes"])

        with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as tmp:
            p = Path(tmp) / "pg18_hdr.csv"
            b18.upsert_pg18_csv(p, "pg18-birep", [row_ok], ["pg18-birep"], ["H_append_only_insert"])
            with p.open(encoding="utf-8", newline="") as fh:
                reader = csv.reader(fh)
                self.assertEqual(next(reader), b18.COLS)


    def test_ensure_pki_and_pg19_birep_reset(self):
        with self.assertRaises(ValueError):
            b1.ensure_pki("../bad", Path("/tmp"))
        with self.assertRaises(ValueError):
            b1.ensure_pki("", Path("/tmp"))

        rq = []
        with patch.object(b1, "pq", side_effect=lambda *a: (rq.append((a[0], a[4])), "1")[1]), \
             patch.object(b1, "wcnt"), patch.object(b1.time, "sleep"):
            b1.reset_ds("pg19-birep", ["n1", "n2"], 5432, "u", "pw")
            self.assertTrue(any(h == "n2" and "UPDATE pgbench_accounts" in q for h, q in rq))

        with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as tmp:
            root = Path(tmp)
            # Missing mdb and missing go -> RuntimeError
            with patch.object(b1.shutil, "which", return_value=None):
                with self.assertRaises(RuntimeError):
                    b1.ensure_pki("pg19-streaming", root)

            # Submodule env/multi-db-docker-env resolution + go run fallback + non-zero rc check
            sub = root / "env" / "multi-db-docker-env"
            (sub / "cmd" / "mdb").mkdir(parents=True)
            calls = []
            with patch.object(b1.shutil, "which", return_value="/usr/bin/go"):
                b1.ensure_pki("pg19-streaming", root, sh_fn=lambda c: calls.append(c) or sp.CompletedProcess(c, 0, "", ""))
                self.assertEqual(calls, [["go", "-C", str(sub), "run", "./cmd/mdb", "pki", "gen", "pg19-streaming", "--dir", str(sub / "ssl")]])
                with self.assertRaises(RuntimeError):
                    b1.ensure_pki("pg19-streaming", root, sh_fn=lambda c: sp.CompletedProcess(c, 1, "", "gen fail"))

            # Direct root mdb happy path + missing post-generation certs check when sh_fn is None
            (root / "mdb2").mkdir()
            r2 = root / "mdb2"
            (r2 / "mdb").write_text("#!/bin/sh\n", encoding="utf-8")
            mdb_calls = []
            b1.ensure_pki("pg19-birep", r2, sh_fn=mdb_calls.append)
            self.assertEqual(mdb_calls, [[str(r2 / "mdb"), "pki", "gen", "pg19-birep", "--dir", str(r2 / "ssl")]])
            with patch.object(b1, "sh", return_value=sp.CompletedProcess([], 0, "", "")):
                with self.assertRaises(RuntimeError):
                    b1.ensure_pki("pg19-birep", r2)

            # Existing certs short-circuit without calling sh_fn
            cdir = r2 / "ssl" / "pg19-birep"
            cdir.mkdir(parents=True)
            (cdir / "ca-cert.pem").write_text("CA", encoding="utf-8")
            (cdir / "server.crt").write_text("SRV", encoding="utf-8")
            called = []
            b1.ensure_pki("pg19-birep", r2, sh_fn=called.append)
            self.assertEqual(called, [])


class TestBenchPg19Lib(unittest.TestCase):
    def test_pg19_lib_full(self):
        hs = ["n1", "n2"]
        with patch.object(b19, "sh", return_value=sp.CompletedProcess([], 0, "pg18_standalone\n", "")): b19.assert_zero_pg19_containers()
        with patch.object(b19, "sh", return_value=sp.CompletedProcess([], 0, "pg19_stream_primary\n", "")):
            with self.assertRaises(RuntimeError): b19.assert_zero_pg19_containers()
        with patch.object(b19, "pb_run", return_value=(1.0, 2.0, 0.5, 3.0, 10, 0, 0)) as mp:
            for tp, exp in (("pg19-logical", ["n1", "n1"]), ("pg19-birep", hs)):
                b19.pb_run_pg19(tp, "B1_disjoint_rw", 2, 4, 2, 5, "a1", "a2", hs, 5432, "u", "p"); self.assertEqual(mp.call_args.args[8], exp)
        sqls, subs = [], []
        with patch.object(b19, "pq", side_effect=lambda *a: sqls.append(a[4])), patch.object(b19, "ref_sub", side_effect=lambda *a, **_k: subs.append(a[4])), \
             patch.object(b19, "bc"), patch.object(b19, "wcnt") as mw, patch.object(b19.time, "sleep"):
            for tp in ("pg19-birep", "pg19-logical", "pg19-async-streaming"): b19.init_ds_pg19(tp, hs, 5432, "u", "pw", 2, 200000)
            self.assertTrue(any("uuidv7()" in q for q in sqls) and any("BIGSERIAL" in q for q in sqls) and subs == ["sub_from_node2", "sub_from_node1", "sub_pg19_logical"] and mw.call_count == 3)
        with patch.object(b19, "reset_ds"), patch.object(b19, "wcnt") as mw, patch.object(b19.time, "sleep"):
            b19.reset_ds_pg19("pg19-sync-streaming", hs, 5432, "u", "pw"); b19.reset_ds_pg19("pg19-birep", hs, 5432, "u", "pw"); self.assertEqual(mw.call_count, 1)
        with patch.object(b19, "conv_chk", return_value=("PASS_CONVERGED", 0, "ok")) as mc:
            self.assertEqual((b19.conv_chk_pg19("pg19-birep", 10, hs, 5432, "u", "pw")[0], mc.call_args.kwargs["wait_s"]), ("PASS_CONVERGED", 35))
        with patch.object(b19, "pq", side_effect=["", "", "10", "10", "10", "10"]), patch.object(b19, "ref_sub") as mr, \
             patch.object(b19, "pb_run_pg19", return_value=(420.0, 2.0, 0.2, 3.5, 10, 0, 0)), patch.object(b19.time, "sleep"):
            rk = b19.run_append_only_pg19("pg19-birep", hs, 5432, "u", "pw", 2); self.assertEqual((rk["convergence_status"], mr.call_count, "uuidv7 2n" in rk["notes"]), ("PASS_CONVERGED", 2, True))
        with patch.object(b19, "pq", side_effect=lambda *a: "5" if "count(*)" in a[4] else ""), patch.object(b19, "ref_sub"), \
             patch.object(b19, "pb_run_pg19", return_value=(200.0, 3.0, 0.2, 4.0, 8, 0, 0)), patch.object(b19.time, "sleep"):
            self.assertEqual(b19.run_append_only_pg19("pg19-logical", hs, 5432, "u", "pw", 2)["balance_drift"], -3)
        tc_ops, sb_out = [], "transactions: 100 (10.00 per sec.)\nqueries: 2000 (200.00 per sec.)\nignored errors: 1 (0.10 per sec.)\navg: 5.0\n95th percentile: 9.0\n"
        with patch.object(b19, "reset_ds_pg19"), patch.object(b19, "tc_netem", side_effect=lambda pc, im, args, chk=True, **_k: tc_ops.append((pc, args[0]))), \
             patch.object(b19, "pb_run_pg19", return_value=(50.0, 2.0, 0.1, 3.0, 100, 0, 0)), patch("bench_pg_lib.time.sleep"):
            self.assertEqual((b19.run_wan_netem_pg19("pg19-birep", 10, 10, hs, 5432, "u", "pw", 2, ["n2"], "img")["convergence_status"], tc_ops), ("PASS_NETEM_10MS", [("n2", "replace"), ("n2", "del")]))
        refs, drops, dumps = [], [], []
        fk = lambda a, pw="", chk=True: sp.CompletedProcess(a, 1 if ("run >/tmp/sb_r.out" in " ".join(a) and "--db-ps-mode=disable" not in " ".join(a)) else 0, sb_out if a == ["cat", "/tmp/sb_r.out"] else "", "")
        with patch.object(b19, "bc", side_effect=fk), patch.object(b19, "de", side_effect=lambda *a: (dumps.append(a[0]), sp.CompletedProcess([], 0, "CREATE TABLE sbtest1;", ""))[1]), \
             patch.object(b19.sp, "run"), patch.object(b19, "pq", return_value="1"), patch.object(b19, "ref_sub", side_effect=lambda *a, **_k: refs.append((a[0], a[4], a[5]))), \
             patch.object(b19, "wait_sub_ready") as mw, patch.object(b19, "wait_wal_replay") as mr, patch.object(b19, "drop_sb_sub", side_effect=lambda *a, **_k: drops.append((a[4], a[5]))):
            res = b19.run_sysbench_pg19("pg19-birep", hs, 5432, "u", "pw", 2, [("E_sysbench_oltp_rw", "oltp_read_write", 8, 15, False)])
        self.assertEqual((res["E_sysbench_oltp_rw"]["tps"], res["E_sysbench_oltp_rw"]["notes"], dumps, refs, mw.call_count, mr.call_count, drops), (10.0, "oltp_read_write ps=off", ["n1"], [("n2", "sub_from_node1", "true"), ("n1", "sub_from_node2", "false")], 1, 1, [("sub_from_node1", True), ("sub_from_node1", True)]))
        with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as tmp:
            p = Path(tmp) / "pg19.csv"; b19.upsert_pg19_csv(p, "pg19-birep", [rk], ["pg19-birep"], ["H_append_only_insert"])
            with p.open(encoding="utf-8", newline="") as fh: self.assertEqual(next(csv.reader(fh)), b19.COLS)


class TestPgLimitsProbes(unittest.TestCase):
    def test_pg18_and_pg19_probes(self):
        nd = lambda ct: {"ct": ct, "host": ct, "port": 5432, "user": "postgres", "pw": "pw"}
        n1, n2, st19, st18, qlog = nd("n1"), nd("n2"), set(), set(), []
        def q19(_n, q):
            qlog.append(q)
            return "PostgreSQL 19.0 (Debian 19.0) on x" if "version" in q else ("2" if "io_min" in q else ("4" if "io_max" in q else ("replica" if "wal_level" in q else ("0/16B" if "wal_lsn" in q else "1"))))
        with patch.object(lp, "pq", side_effect=q19), patch.object(lp, "pq_raw", return_value=(0, "", "", "")), patch.object(lp, "wait_eq", return_value=(True, 1.0)):
            pf = lp.probe_pg_features; v19, a19, u19, _ = pf("19", "single", [n1], st19)
            self.assertIn("REPACK (CONCURRENTLY) lim_repk;", qlog); qlog.clear()
            a19p = pf("19", "phys_async", [n1, n2], st19)[1]
            self.assertLess(next(i for i, q in enumerate(qlog) if "INSERT INTO lim_u7" in q), next(i for i, q in enumerate(qlog) if "WAIT FOR LSN" in q))
            u19b, eb = pf("19", "birep", [n1, n2], st19)[2:]
            self.assertTrue(v19.startswith("PostgreSQL 19.0") and "REPACK(CONCURRENTLY)=PASS" in a19 and "WAIT_FOR_LSN=PASS" in a19p and "uuidv7()" in u19 and "50/50" in u19b and "FOR ALL SEQUENCES" in eb)
        with patch.object(lp, "pq", side_effect=q19), patch.object(lp, "pq_raw", return_value=(0, "", "", "")), patch.object(lp, "wait_eq", return_value=(False, 20.0)):
            uf_b, uf_p = pf("19", "birep", [n1, n2], st19)[2], pf("19", "phys_async", [n1, n2], st19)[2]
            self.assertTrue(uf_b.startswith("FAIL:") and uf_p.startswith("FAIL:"))
        q18 = lambda _n, q: "PostgreSQL 18.7 (Debian 18.7) on x" if "version" in q else ("3" if "io_workers" in q else "1")
        with patch.object(lp, "pq", side_effect=q18), patch.object(lp, "pq_raw", return_value=(1, "", "err", "42601")), patch.object(lp, "wait_eq", return_value=(True, 1.0)):
            v18, a18, _, e18 = pf("18", "log_uni", [n1, n2], st18)
            self.assertTrue(v18.startswith("PostgreSQL 18.7") and "workers=3" in a18 and "42601" in e18 and "42601" in st18)
        lq,sn,mc,F5,SN,po,yc,nn,at,ae,cp=[],[],[0],type("F5",(Exception,),{"sqlstate":"55409"}),types.SimpleNamespace,patch.object,"yt-cluster",lambda *_:None,self.assertTrue,self.assertEqual,sp.CompletedProcess([],0,"9|1|0|2|4|0|6|2|4\n","")
        with po(lp,"pq",side_effect=lambda n,q,**_:lq.append((n["ct"],q)) or ""),po(lp,"pq_raw",side_effect=[(1,"","","55000"),(1,"","","23505")]),po(lp,"wait_eq",return_value=(True,1.0)):
            lim=lp.probe_limits_l1_l8("19","birep",[n1,n2],st19); at("FOR ALL SEQUENCES" in lim["l1"] and "55000" in lim["l2"] and "23505" in st19 and [c for c,q in lq if "lim_uq(" in q]==["n1","n2"])
        at("io_min_workers=2 io_max_workers=4" in a19 and lim["l1"].startswith("EXPECTED_LIMITATION:")); lq.clear()
        ps, fps = lp.probe_sub_stats, lambda n, q, **_: (lq.append(q), "2|1" if "differs FROM" in q else "0|2|0|0|3|0")[1]
        with po(lp, "pq", side_effect=fps), po(lp, "pq_raw", return_value=(0, "", "", "")), po(lp, "wait_eq", side_effect=lambda _n, q, *_: (lq.append(q), (True, 1.0))[1]):
            at(lp.probe_limits_l1_l8("19", "log_uni", [n1, n2], st19)["l1"].startswith("PASS (manual REFRESH SEQUENCES):") and ps("19", "single", [n1]).startswith("N/A") and "confl_delete_missing=3" in ps("19", "log_uni", [n1, n2]) and "confl_update_origin_differs=2" in ps("19", "birep", [n1, n2]))
            sq = "\n".join(lq); at("missing>2)::int" in sq and "differs>1" in sq and sq.index("DISABLE;") < sq.index("SET v='n2'") < sq.index("ENABLE;"))
        with po(lp, "pq", return_value=""), po(lp, "pq_raw"), po(lp, "wait_eq", return_value=(False, 10.0)): at(ps("18", "log_uni", [n1, n2]).startswith("FAIL: timeout (empty)"))
        mkc=lambda h:SN(closed=0,broken=0,cursor=lambda:SN(execute=lambda s,p=():(sn.append((h,s,p)),(_ for _ in ()).throw(F5()) if "branches" in s and len(sn)==4 else None)),commit=nn,rollback=nn,close=nn)
        with patch.dict(sys.modules,{"psycopg":SN(Error=F5,connect=lambda **k:mkc(k["host"]))}),patch("threading.Thread",lambda target,args:SN(start=lambda:(mc.__setitem__(0,0),target(*args)),join=nn)),patch("time.monotonic",side_effect=lambda:0.0 if(mc.__setitem__(0,mc[0]+1) or mc[0]<6)else 9.0):
            for md,av in(("a",("yt1","2")),("b1",("yt1,yt2","1","50"))):
                sn.clear();mc[0]=0;om=io.StringIO()
                with po(sys,"argv",["y",md,"2","4","100","p",*av]),redirect_stdout(om): exec(b1.YT_RETRY_PY,{})
                at({h for h,_,_ in sn}==set(av[0].split(",")) and int(om.getvalue().split("|")[8])>0 and(md!="b1" or all((h=="yt1")==(p[-1]<51) for h,s,p in sn if "accounts" in s)))
        ga=lambda t,su,m=1,c=8,ch=0:(t,su,m,c,4,8,"","",["yt1","yt2"][:m],5432,"u","p",20,ch,0)
        with po(bopt,"reset_ds_opt") as mr,po(bopt,"conv_chk_opt",return_value=("PASS",0,"")),po(bopt,"pb_run_opt",side_effect=RuntimeError) as mpb,po(bopt,"bc",return_value=cp) as mb,po(b1,"time"),po(b1,"bc",return_value=cp):
            ae((bopt.run_pb_suite_opt(*ga(yc,"G_conc_c8"))["clients"],mr.call_count,mb.call_args.args[0][-2:]),(8,0,["8","1000000"]))
            bopt.run_pb_suite_opt(*ga(yc,"B1_disjoint_rw",2,4,1)); ae(mb.call_args.args[0][2],"b1")
            for x in((yc,"C_multinode_ro"),("pg18-birep","A_single_rw")): self.assertRaises(RuntimeError,bopt.run_pb_suite_opt,*ga(*x))
            tl=[]; at("r55409=4" in b1.run_wan_netem(yc,25,12,["yt2"],5432,"u","p",2,["yt1"],"i",mpb,nn,tc_fn=lambda *a:tl.append(a))["notes"] and len(tl)==2)

    def test_probe_t15_t18(self):
        nd = lambda ct: {"ct": ct, "host": ct, "port": 5432, "user": "postgres", "pw": "pw"}
        nodes, qlog, rlog = [nd("n1"), nd("n2")], [], []
        fake_c = types.SimpleNamespace(q=lambda q, fast=False: q.split("id=")[-1].split()[0] if "ext_raw_lag" in q and "SELECT" in q else "", close=lambda: None)
        th_c = types.SimpleNamespace(start=lambda: None, join=lambda: None)
        def fpq(_n, q, **_k):
            qlog.append(q)
            return "before" if "ext_longtx" in q else ("21" if "ext_crash" in q else "75|t")
        def fraw(_n, q, **_k):
            rlog.append(q)
            return (1, "", "err", "23505") if ("failover" in q and len(rlog) > 2) else (0, "76", "", "")
        with patch.object(lp, "PsqlConn", return_value=fake_c), patch.object(lp, "pq", side_effect=fpq), patch.object(lp, "pq_raw", side_effect=fraw), patch.object(lp, "wait_eq", return_value=(True, 1.0)), patch.object(lp, "wait_ready"), patch.object(lp, "sh"), patch.object(lp.time, "sleep"), patch.object(lp.threading, "Thread", return_value=th_c):
            r19 = lp.probe_t15_t18("19", "log_uni", nodes, "n1", set())
            self.assertTrue(r19["t18"].startswith("PASS (manual REFRESH SEQUENCES):") and "p50=" in r19["t15"] and r19["t16"].startswith("PASS:") and r19["t17"].startswith("PASS:"))
            self.assertTrue(any("FOR ALL SEQUENCES" in q for q in qlog) and any("sslmode=verify-ca" in q for q in qlog) and "ALTER SUBSCRIPTION lim_seq18_sub REFRESH SEQUENCES;" in qlog and "DROP SUBSCRIPTION IF EXISTS lim_seq18_sub;" in rlog)
            r_s = lp.probe_t15_t18("19", "single", [nodes[0]], "n1", set()); r_p = lp.probe_t15_t18("19", "phys_async", nodes, "n1", set())
            st18 = set(); r18 = lp.probe_t15_t18("18", "birep", nodes, "n1", st18)
            self.assertTrue("single sequence safe" in r_s["t18"] and "physical WAL synced" in r_p["t18"] and r_s["t16"].startswith("FAIL:") and "23505" in r18["t18"] and "23505" in st18)
        with patch.object(lp, "PsqlConn", return_value=fake_c), patch.object(lp, "pq", return_value="dirty"), patch.object(lp, "pq_raw", return_value=(1, "", "", "23505")), patch.object(lp, "wait_eq", return_value=(False, 20.0)), patch.object(lp, "wait_ready"), patch.object(lp, "sh"), patch.object(lp.time, "sleep"), patch.object(lp.threading, "Thread", return_value=th_c):
            rf = lp.probe_t15_t18("19", "birep", nodes, "n1", set())
            self.assertTrue(rf["t16"].startswith("FAIL:") and rf["t17"].startswith("FAIL:") and rf["t18"].startswith("FAIL:"))


class TestPgLimitsLib(unittest.TestCase):
    def test_cols_specs_log_sub_and_cli(self):
        c18, c19, xs = ll.cols_for_version("18"), ll.cols_for_version("19"), ("standalone", "async-streaming", "sync-streaming", "logical", "birep")
        self.assertEqual((len(c18), len(c19), c18[4], c19[8]), (26, 26, "pg18_version", "pg19_logical_enhancements"))
        self.assertRaises(ValueError, ll.cols_for_version, "17")
        s18, s19 = ll.specs_for_version("18", "pw"), ll.specs_for_version("19", "pw")
        self.assertEqual([s["topology"] for s in s18 + s19], [f"pg{v}-{x}" for v in (18, 19) for x in xs])
        self.assertEqual((s18[1]["cap_pacelc"], s19[1]["cap_pacelc"]), ("AP / PA+EL (Async WAL)", "AP / PA+EL (Async WAL)"))
        cmds, eps, icalls, tcalls, sp19_l, ns = [], [], [], [], s19[3], types.SimpleNamespace(stdout="net\n")
        q_ext, nd = [], lambda ct: {"ct": ct, "host": ct, "port": 5432, "user": "postgres", "pw": "pw"}
        with patch.object(ext, "pq", side_effect=lambda _n, q, **_k: q_ext.append(q) or "x"), patch.object(ext, "wait_eq", return_value=(True, 1.0)), patch.object(ext.time, "sleep"):
            ext.init_ext_schema("log_uni", [nd("n1"), nd("n2")], log_sub="sub_pg19_logical")
            ext.run_t12_tombstone("log_uni", [nd("n1"), nd("n2")], set(), log_sub="sub_pg19_logical")
            qs = "\n".join(q_ext); self.assertTrue("sub_pg19_logical REFRESH PUBLICATION" in qs and "sub_pg19_logical DISABLE;" in qs)
        with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as tmp:
            ok_s = dict(ensure_pki=lambda *a: eps.append(a), sh=lambda c, **_k: cmds.append(c) or ns, launch_ext_client=lambda *_: None, wait_ready=lambda *_: None, init_ext_schema=lambda *a, **kw: icalls.append((a, kw)))
            with patch.multiple(ll, **ok_s, probe_pg_features=lambda *_: (_ for _ in ()).throw(RuntimeError("boom"))):
                self.assertRaises(RuntimeError, ll.probe_topology, "19", sp19_l, Path(tmp)); self.assertTrue(eps and any("down" in c and "-v" in c for c in cmds))
            ok_f = lambda *_: "ok"
            with patch.multiple(ll, **ok_s, probe_pg_features=lambda *_: ("v", "a", "u", "e"), probe_limits_l1_l8=lambda *_: {f"l{i}": "ok" for i in range(1, 9)}, run_t11_bulk=ok_f, run_t12_tombstone=lambda *a, **kw: tcalls.append(kw) or "ok", run_t13_fk_race=ok_f, run_t14_fidelity=ok_f, probe_t15_t18=lambda *_: {f"t{i}": "ok" for i in range(15, 19)}, probe_sub_stats=lambda *_: f"VERIFIED:{len(tcalls)}"):
                rk = ll.probe_topology("19", sp19_l, Path(tmp)); self.assertEqual((len(rk), rk["topology"], rk["pg19_conflict_stats"], icalls[-1][1].get("log_sub"), tcalls[-1].get("log_sub")), (26, "pg19-logical", "VERIFIED:1", "sub_pg19_logical", "sub_pg19_logical"))
            with patch.object(ll, "probe_topology", side_effect=lambda v, s, _r: dict(zip(ll.cols_for_version(v), [s["topology"], s["solution_name"], *(["ok"] * 24)]))):
                self.assertEqual([ll.main(["--version", v, "--out-dir", tmp, "--topologies", t]) for v, t in (("19", "pg19-standalone"), ("19", "pg19-logical"), ("18", "pg18-standalone"))], [0, 0, 0])
            with (Path(tmp) / "functional_limits_pg19.csv").open(encoding="utf-8", newline="") as f: r19 = list(csv.DictReader(f))
            with (Path(tmp) / "functional_limits_pg18.csv").open(encoding="utf-8", newline="") as f: r18 = list(csv.DictReader(f))
            self.assertEqual(([r["topology"] for r in r19], len(r19[0]), [r["topology"] for r in r18], len(r18[0])), (["pg19-standalone", "pg19-logical"], 26, ["pg18-standalone"], 26))

    def test_runner_script(self):
        rsh = Path(SCRIPTS_DIR) / "test_pg_limits_runner.sh"
        txt = rsh.read_text(encoding="utf-8")
        self.assertTrue(os.access(rsh, os.X_OK) and "set -euo pipefail" in txt and ". ./.env" in txt and "LIMITS_OUT_DIR" in txt and '"$LIMITS_ROOT/scripts/test_pg_limits_lib.py" "$@"' in txt)


class TestBenchResourceHygiene(unittest.TestCase):
    def test_upsert_csv_emits_no_resource_warnings(self):
        topos = ["topoA", "topoB"]
        suites = ["S1", "S2"]
        r1 = b1.row("topoA", "S1", 2, 8, 20, 100, "N/A", 1, 0, 2, 10, 0, 0, "PASS", 0, "r1")
        r2 = b1.row("topoA", "S2", 2, 8, 20, 150, "N/A", 1, 0, 2, 15, 0, 0, "PASS", 0, "r2")
        with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as tmp:
            p_v2 = Path(tmp) / "v2.csv"
            p_18 = Path(tmp) / "pg18.csv"
            with warnings.catch_warnings(record=True) as caught:
                warnings.simplefilter("always", ResourceWarning)
                b2.upsert_modular_csv(p_v2, "topoA", [r1], topos, suites)
                b2.upsert_modular_csv(p_v2, "topoA", [r1, r2], topos, suites)
                b18.upsert_pg18_csv(p_18, "topoA", [r1], topos, suites)
                b18.upsert_pg18_csv(p_18, "topoA", [r1, r2], topos, suites)
                gc.collect()
        res_warnings = [f"{w.filename}:{w.lineno}: {w.message}" for w in caught if issubclass(w.category, ResourceWarning)]
        self.assertEqual(res_warnings, [])

    def test_scripts_open_calls_use_context_managers(self):
        scripts_dir = Path(__file__).resolve().parent.parent / "scripts"
        targets = sorted(scripts_dir.glob("*.py")) + sorted(scripts_dir.glob("*.sh"))
        self.assertGreater(len(targets), 0)
        offenders = []
        for path in targets:
            for lineno, line in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
                stripped = line.lstrip()
                if stripped.startswith("#") or ".open(" not in line:
                    continue
                if not re.match(r"^with\b", stripped):
                    offenders.append(f"{path.name}:{lineno}: {stripped}")
        self.assertEqual(offenders, [], "Ungoverned .open() calls found:\n" + "\n".join(offenders))

    def test_crdb_mtls_client_launchers(self):
        self.assertIs(bopt.launch_bench_client, b1.launch_bench_client)
        self.assertIs(boc.launch_bench_client, b1.launch_bench_client)
        calls = []
        rec = lambda cmd, chk=True: calls.append((cmd, chk))

        b1.launch_bench_client("net1", "img1", Path("/repo"), "cockroach-rc", sh_fn=rec)
        self.assertEqual(len(calls), 3)
        self.assertEqual(calls[0], (["docker", "rm", "-f", "bench_client"], False))
        run_s = " ".join(calls[1][0])
        for tok in ("--cap-add NET_ADMIN", "/tmp/ssl-src:ro", "PGSSLMODE=verify-ca", "PGSSLROOTCERT=/tmp/crdb-certs/ca.crt", "PGSSLCERT=/tmp/crdb-certs/client.root.crt", "PGSSLKEY=/tmp/crdb-certs/client.root.key"):
            self.assertIn(tok, run_s)
        pg_opt = r"PGOPTIONS=-c default_transaction_isolation=read\ committed"
        self.assertIn(pg_opt, calls[1][0])
        self.assertEqual(calls[1][0][calls[1][0].index(pg_opt) - 1], "-e")
        self.assertIn("chown -R postgres:postgres /tmp/crdb-certs", calls[2][0][-1])
        self.assertIn("chmod 700 /tmp/crdb-certs && chmod 600 /tmp/crdb-certs/*.key", calls[2][0][-1])

        calls.clear()
        b1.launch_bench_client("net1", "img1", Path("/repo"), "cockroach", sh_fn=rec)
        self.assertEqual(len(calls), 3)
        self.assertNotIn("PGOPTIONS", " ".join(calls[1][0]))

        calls.clear()
        b1.launch_bench_client("net1", "img1", Path("/repo"), "pg17-standalone", sh_fn=rec)
        self.assertEqual(len(calls), 2)
        self.assertNotIn("PGSSLMODE", " ".join(calls[1][0]))

        calls.clear()
        ext.launch_ext_client("net2", Path("/repo"), "raft_crdb", sh_fn=rec)
        self.assertEqual(len(calls), 3)
        self.assertIn("--entrypoint sleep postgres:17 infinity", " ".join(calls[1][0]))
        self.assertIn("PGSSLMODE=verify-ca", " ".join(calls[1][0]))
        self.assertNotIn("chown", calls[2][0][-1])

        calls.clear()
        ext.launch_ext_client("net2", Path("/repo"), "single", sh_fn=rec)
        self.assertEqual(len(calls), 2)

    def test_crdb_mtls_runner_wiring_and_rc_root(self):
        sdir = Path(__file__).resolve().parent.parent / "scripts"
        opt_txt = (sdir / "bench_pg_optimized_runner.sh").read_text(encoding="utf-8")
        self.assertIn("opt.launch_bench_client(net, IMG, R, t)", opt_txt)
        self.assertIn('"cockroach-rc": ("cockroach", "scripts/cockroach/setup_cockroach.sh", ["crdb_node1", "crdb_node2", "crdb_node3"], 26257, "root"', opt_txt)
        self.assertIn("SET CLUSTER SETTING sql.txn.read_committed_isolation.enabled = true;", opt_txt)
        self.assertIn("SHOW transaction_isolation;", opt_txt)
        self.assertNotIn("ALTER ROLE root", opt_txt)
        self.assertNotIn("CREATE USER IF NOT EXISTS bench", opt_txt)
        for fn, tok in (
            ("bench_pg_multimaster.sh", "launch_bench_client(net, IMG, R, t)"),
            ("bench_pg_v2_runner.sh", "launch_bench_client(net, IMG, R, t)"),
            ("bench_pg18_runner.sh", "launch_bench_client(net, IMG, R, t)"),
            ("bench_pg19_runner.sh", "launch_bench_client(net, IMG, R, t)"),
            ("bench_pg18_runner.sh", "ensure_pki(cf_n, R)"),
            ("bench_pg19_runner.sh", "ensure_pki(cf_n, R)"),
            ("bench_pg_optimized_runner.sh", "ensure_pki(cf_n, R)"),
            ("bench_pg_v2_runner.sh", "ensure_pki(cf_n, R)"),
            ("bench_pg_multimaster.sh", "ensure_pki(cf_n, R)"),
            ("bench_yt_runner.sh", 'ensure_pki("yt-cluster",R)'),
            ("bench_yt_runner.sh", "YT Cluster 1.21.23"),
            ("test_pg_extended_matrix.sh", 'ensure_pki(cf.removeprefix("docker-compose-").removesuffix(".yml"), ROOT)'),
            ("test_pg_extended_matrix.sh", "launch_ext_client(net, ROOT, kind)"),
        ):
            self.assertIn(tok, (sdir / fn).read_text(encoding="utf-8"))
        self.assertNotIn("1.21.3", (sdir / "bench_yt_runner.sh").read_text(encoding="utf-8"))
        pg19_txt = (sdir / "bench_pg19_runner.sh").read_text(encoding="utf-8")
        self.assertIn("io_min_workers", pg19_txt)
        self.assertIn("io_max_workers", pg19_txt)
        yb_cfg = (sdir.parent / "conf" / "haproxy" / "yugabyte.cfg").read_text(encoding="utf-8")
        self.assertTrue(all(k in yb_cfg for k in ("option httpchk", "http-check connect port 9000", "uri /api/v1/health-check", "http-check expect status 200")))
        self.assertNotIn("option pgsql-check", yb_cfg)
        self.assertNotIn("io_workers", pg19_txt)


if __name__ == "__main__":
    unittest.main()
