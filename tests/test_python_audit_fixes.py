import io, os, subprocess, sys, unittest
from pathlib import Path
from unittest.mock import MagicMock, patch

sys.path.insert(0, str(Path(__file__).resolve().parent.parent / "scripts"))
sys.path.insert(0, str(Path(__file__).resolve().parent))
import bench_pg_lib, test_lab


class TestPythonAuditFixes(unittest.TestCase):
    def test_bench_pg_lib_passes_chk_false_not_pw(self):
        calls = []
        def fake_de(ct, a, pw="", chk=True):
            calls.append((a, pw, chk))
            return MagicMock(returncode=1 if "prepare" in " ".join(a) else 0, stdout="unsupported")
        with patch.object(bench_pg_lib, "de", side_effect=fake_de):
            out = bench_pg_lib.run_sb("cockroach", "cr1", 26257, "root", "", 10, io.StringIO())
        self.assertEqual(out["convergence_status"], "EXPECTED_LIMITATION_UNSUPPORTED")
        prep = [c for c in calls if "prepare" in " ".join(c[0])]
        self.assertEqual((prep[0][1], prep[0][2]), ("", False))

    def test_lab_query_timeouts(self):
        lab = test_lab.TestDatabaseLab("test_version")
        lab.db_root_password = "rootpass"
        calls = []

        def fake_timeout(cmd, **kw):
            calls.append((cmd, kw))
            raise subprocess.TimeoutExpired(cmd, kw.get("timeout", 5))

        with patch.dict(os.environ, {"TRAEFIK_MYSQL_PORT": "13306", "TRAEFIK_PG_PORT": "15432"}), patch.object(test_lab.subprocess, "run", side_effect=fake_timeout):
            res_my = lab.run_mysql_query("SELECT 1")
            res_pg = lab.run_pg_query("SELECT 1;")
        self.assertEqual((res_my.returncode, res_pg.returncode), (-1, -1))
        self.assertIn("--connect-timeout=3", calls[0][0])
        self.assertIn("-P13306", calls[0][0])
        self.assertEqual(calls[0][1]["timeout"], 5)
        self.assertEqual(calls[1][1]["env"]["PGCONNECT_TIMEOUT"], "3")
        self.assertIn("15432", calls[1][0])
        self.assertEqual(calls[1][1]["timeout"], 5)

    def test_cluster_setup_and_sigkill_guards(self):
        root = Path(__file__).resolve().parent.parent
        innodb = (root / "docker-compose-innodb-cluster.yml").read_text(encoding="utf-8")
        self.assertIn("chmod 0644 /etc/mysql/conf.d/group_replication.cnf", innodb)
        self.assertNotIn(":/etc/mysql/conf.d/group_replication.cnf", innodb)
        buc = (root / "scripts/bucardo/setup_bucardo.sh").read_text(encoding="utf-8")
        self.assertIn("while docker exec bucardo_daemon test -f /var/run/bucardo/bucardo.mcp.pid", buc)
        yt_test = (root / "tests/test_yt_cluster.sh").read_text(encoding="utf-8")
        self.assertIn("[ -f .env ]", yt_test)
        self.assertIn("for i in range(15):", yt_test)
        self.assertIn("[ -f .env ]", (root / "scripts/yt_cluster/setup_yt_cluster.sh").read_text(encoding="utf-8"))
        self.assertIn("logging_collector = off", (root / "scripts/pgedge/setup_pgedge.sh").read_text(encoding="utf-8"))
        standalone = (root / "docker-compose.yml").read_text(encoding="utf-8")
        self.assertIn("x-pfs-command: &pfs-command", standalone)
        self.assertNotIn("pfs.cnf", standalone)
        galera = (root / "docker-compose-galera.yml").read_text(encoding="utf-8")
        self.assertIn("galera_data_01:/var/lib/mysql", galera)
        self.assertNotIn("gdatadir_01", galera)
        for i in (1, 2, 3):
            self.assertIn("gcache.size=128M", (root / f"conf/gcustom_{i}.cnf").read_text(encoding="utf-8"))
        admin = (root / "cmd/mdb/commands_admin.go").read_text(encoding="utf-8") + (root / "pkg/ops/datasets.go").read_text(encoding="utf-8")
        self.assertIn('ctr+":/var/tmp/"', admin)
        self.assertNotIn('ctr+":/tmp/"', admin)


if __name__ == "__main__":
    unittest.main()
