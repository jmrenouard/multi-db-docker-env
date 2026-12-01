"""Unit and HTTP integration tests for scripts/innodb/gr_healthcheck.py."""
from __future__ import annotations

import http.client
import importlib.util
import subprocess
import sys
import tempfile
import threading
import unittest
from pathlib import Path
from unittest import mock

ROOT = Path(__file__).resolve().parent.parent
SCRIPT = ROOT / "scripts" / "innodb" / "gr_healthcheck.py"

_spec = importlib.util.spec_from_file_location("gr_healthcheck", SCRIPT)
assert _spec is not None and _spec.loader is not None
gr_hc = importlib.util.module_from_spec(_spec)
sys.modules["gr_healthcheck"] = gr_hc
_spec.loader.exec_module(gr_hc)


class TestGRHealthcheckLogic(unittest.TestCase):
    def test_parse_probe_output_valid_and_invalid(self):
        p = gr_hc.parse_probe_output("ONLINE\tPRIMARY\t0\t0\tON\n")
        self.assertTrue(p.ok)
        self.assertEqual(p.member_state, "ONLINE")
        self.assertEqual(p.member_role, "PRIMARY")
        self.assertFalse(p.read_only)
        self.assertFalse(p.super_read_only)
        self.assertTrue(p.single_primary_mode)

        mp = gr_hc.parse_probe_output("OFFLINE\t\t1\t1\tOFF\r\n")
        self.assertTrue(mp.ok)
        self.assertEqual(mp.member_state, "OFFLINE")
        self.assertEqual(mp.member_role, "")
        self.assertTrue(mp.read_only)
        self.assertTrue(mp.super_read_only)
        self.assertFalse(mp.single_primary_mode)

        self.assertFalse(gr_hc.parse_probe_output("").ok)
        self.assertFalse(gr_hc.parse_probe_output("ONLINE\tPRIMARY\n").ok)

    def test_evaluate_single_primary_multi_primary_and_fault_states(self):
        # Single-Primary: writable PRIMARY accepts RW only; ONLINE SECONDARY accepts RO only.
        sp_pri = gr_hc.ProbeResult(True, "ONLINE", "PRIMARY", False, False, True)
        self.assertTrue(gr_hc.evaluate_probe("rw", sp_pri)[0])
        self.assertFalse(gr_hc.evaluate_probe("ro", sp_pri)[0])

        sp_sec = gr_hc.ProbeResult(True, "ONLINE", "SECONDARY", True, True, True)
        self.assertFalse(gr_hc.evaluate_probe("rw", sp_sec)[0])
        self.assertTrue(gr_hc.evaluate_probe("ro", sp_sec)[0])

        # PRIMARY with super_read_only=1 must be rejected for RW.
        sp_sro_pri = gr_hc.ProbeResult(True, "ONLINE", "PRIMARY", True, True, True)
        self.assertFalse(gr_hc.evaluate_probe("rw", sp_sro_pri)[0])
        self.assertFalse(gr_hc.evaluate_probe("ro", sp_sro_pri)[0])

        # Multi-Primary: ONLINE writable PRIMARY accepts both RW and RO.
        mp_pri = gr_hc.ProbeResult(True, "ONLINE", "PRIMARY", False, False, False)
        self.assertTrue(gr_hc.evaluate_probe("rw", mp_pri)[0])
        self.assertTrue(gr_hc.evaluate_probe("ro", mp_pri)[0])

        # Multi-Primary with OFFLINE/SRO node (user-reported bug): MUST fail both RW and RO.
        mp_off = gr_hc.ProbeResult(True, "OFFLINE", "", True, True, False)
        self.assertFalse(gr_hc.evaluate_probe("rw", mp_off)[0])
        self.assertFalse(gr_hc.evaluate_probe("ro", mp_off)[0])

        # RECOVERING / ERROR / probe failure MUST fail both RW and RO.
        for bad in (
            gr_hc.ProbeResult(True, "RECOVERING", "SECONDARY", True, True, True),
            gr_hc.ProbeResult(True, "ERROR", "PRIMARY", True, True, False),
            gr_hc.ProbeResult(False, error="connection refused"),
        ):
            self.assertFalse(gr_hc.evaluate_probe("rw", bad)[0])
            self.assertFalse(gr_hc.evaluate_probe("ro", bad)[0])

    def test_build_mysql_cmd_tls_and_no_password_in_argv(self):
        with tempfile.TemporaryDirectory() as tmp:
            ca_file = Path(tmp) / "ca-cert.pem"
            ca_file.write_text("dummy-ca", encoding="utf-8")
            cfg = gr_hc.HealthcheckConfig(
                nodes=("mysql_node1",),
                password="ultra_secret_value",
                ssl_ca=str(ca_file),
            )
            cmd = gr_hc.build_mysql_cmd(cfg, "mysql_node1")
            self.assertIn("--ssl-mode=VERIFY_CA", cmd)
            self.assertIn(f"--ssl-ca={ca_file}", cmd)
            self.assertNotIn("ultra_secret_value", " ".join(cmd))

        cfg_no_ca = gr_hc.HealthcheckConfig(
            nodes=("mysql_node1",),
            password="ultra_secret_value",
            ssl_ca="/nonexistent/ca-cert.pem",
        )
        cmd_fb = gr_hc.build_mysql_cmd(cfg_no_ca, "mysql_node1")
        self.assertIn("--ssl-mode=REQUIRED", cmd_fb)
        self.assertNotIn("ultra_secret_value", " ".join(cmd_fb))

    def test_probe_mysql_node_redacts_secret_and_handles_timeout(self):
        cfg = gr_hc.HealthcheckConfig(nodes=("mysql_node1",), password="s3cr3t_pw")
        failed = subprocess.CompletedProcess(
            args=["mysql"],
            returncode=1,
            stdout="",
            stderr="ERROR 1045: denied with s3cr3t_pw\n",
        )
        with mock.patch.object(gr_hc.subprocess, "run", return_value=failed) as run_mock:
            res = gr_hc.probe_mysql_node(cfg, "mysql_node1")
            self.assertFalse(res.ok)
            self.assertNotIn("s3cr3t_pw", res.error)
            self.assertIn("[REDACTED]", res.error)
            self.assertEqual(run_mock.call_args.kwargs["env"]["MYSQL_PWD"], "s3cr3t_pw")

        with mock.patch.object(
            gr_hc.subprocess,
            "run",
            side_effect=subprocess.TimeoutExpired(cmd=["mysql"], timeout=3.0),
        ):
            res = gr_hc.probe_mysql_node(cfg, "mysql_node1")
            self.assertFalse(res.ok)
            self.assertIn("timed out", res.error)

    def test_probe_cache_coalesces_within_ttl_and_expires(self):
        now = [10.0]
        calls = [0]

        def fake_prober(_cfg, _node):
            calls[0] += 1
            return gr_hc.ProbeResult(True, "ONLINE", "PRIMARY", False, False, True)

        cfg = gr_hc.HealthcheckConfig(nodes=("mysql_node1",), cache_ttl=1.0)
        cache = gr_hc.NodeProbeCache(cfg, prober=fake_prober, clock=lambda: now[0])
        cache.probe("mysql_node1")
        cache.probe("mysql_node1")
        self.assertEqual(calls[0], 1)
        now[0] = 11.5
        cache.probe("mysql_node1")
        self.assertEqual(calls[0], 2)


class TestGRHealthcheckHTTP(unittest.TestCase):
    def test_http_endpoints_and_allowlist(self):
        states = {
            "mysql_node1": gr_hc.ProbeResult(True, "OFFLINE", "", True, True, True),
            "mysql_node2": gr_hc.ProbeResult(True, "ONLINE", "PRIMARY", False, False, False),
            "mysql_node3": gr_hc.ProbeResult(True, "ONLINE", "SECONDARY", True, True, True),
        }
        cfg = gr_hc.HealthcheckConfig(
            nodes=("mysql_node1", "mysql_node2", "mysql_node3"),
            cache_ttl=0.0,
        )
        cache = gr_hc.NodeProbeCache(cfg, prober=lambda _c, n: states[n])
        server = gr_hc.GRHealthcheckServer(("127.0.0.1", 0), gr_hc.make_handler(cache))
        port = server.server_address[1]
        thread = threading.Thread(target=server.serve_forever, kwargs={"poll_interval": 0.05}, daemon=True)
        thread.start()
        try:
            def req(method: str, path: str) -> tuple[int, str]:
                conn = http.client.HTTPConnection("127.0.0.1", port, timeout=3)
                try:
                    conn.request(method, path)
                    resp = conn.getresponse()
                    return resp.status, resp.read().decode("utf-8")
                finally:
                    conn.close()

            self.assertEqual(req("GET", "/health")[0], 200)
            self.assertEqual(req("HEAD", "/health"), (200, ""))

            # OFFLINE node1 must return 503 on both /rw and /ro.
            self.assertEqual(req("GET", "/rw/mysql_node1")[0], 503)
            self.assertEqual(req("GET", "/ro/mysql_node1")[0], 503)

            # Multi-Primary ONLINE node2 must return 200 on both /rw and /ro.
            self.assertEqual(req("GET", "/rw/mysql_node2")[0], 200)
            self.assertEqual(req("GET", "/ro/mysql_node2")[0], 200)

            # Single-Primary ONLINE SECONDARY node3 returns 503 on /rw and 200 on /ro.
            self.assertEqual(req("GET", "/rw/mysql_node3")[0], 503)
            self.assertEqual(req("GET", "/ro/mysql_node3")[0], 200)

            # Reject non-allowlisted nodes, invalid paths, and unsupported HTTP verbs.
            self.assertEqual(req("GET", "/rw/not_in_allowlist")[0], 404)
            self.assertEqual(req("GET", "/rw/../etc/passwd")[0], 404)
            self.assertEqual(req("POST", "/rw/mysql_node2")[0], 405)
        finally:
            server.shutdown()
            server.server_close()
            thread.join(timeout=2)


if __name__ == "__main__":
    unittest.main()
