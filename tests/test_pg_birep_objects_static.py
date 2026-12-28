"""Static tests for PG special-objects suite."""
import shlex, shutil, subprocess, unittest
from pathlib import Path

R = Path(__file__).resolve().parent.parent
N, M = {"N1", "N2", "BOTH"}, {"exec", "query_check", "wait_eq", "expect_err", "expect_sub_err", "skip_err", "recover_sub"}


class TestPgBirepObjectsStatic(unittest.TestCase):
    def test_sql(self) -> None:
        fs = sorted((R / "tests/sql/pg_birep").glob("*.sql"))
        self.assertEqual([p.name[:3] for p in fs], [f"{i:02d}_" for i in range(1, 11)])
        for p in fs:
            raw = p.read_bytes(); self.assertTrue(raw.isascii(), p.name); txt = raw.decode("ascii"); self.assertNotIn("pg_poc_ephemeral", txt); st, d = 0, 0
            for ln, l in enumerate(txt.splitlines(), 1):
                if l.startswith("-- @step"):
                    st += 1; a = dict(t.split("=", 1) for t in shlex.split(l[9:]))
                    self.assertTrue(a.get("node") in N and a.get("mode") in M and a.get("desc"), f"{p.name}:{ln}")
                s = l.strip(); d += 1 if s.startswith("\\if ") else (-1 if s == "\\endif" else 0); self.assertGreaterEqual(d, 0)
            self.assertTrue(st > 0 and d == 0, p.name)

    def test_runner_and_mk(self) -> None:
        sh = R / "tests/test_pg_birep_special_objects.sh"; raw = sh.read_bytes()
        self.assertTrue(raw.isascii() and b"\r\n" not in raw); txt = raw.decode("ascii")
        self.assertTrue(all(k in txt for k in ("set -euo pipefail", "${DB_ROOT_PASSWORD:-rootpass}", "pg-birep", "pg18-birep", "pg19-birep")))
        self.assertNotIn("pg_poc_ephemeral", txt)
        if shutil.which("bash"): self.assertEqual(subprocess.run(["bash", "-n", sh.relative_to(R).as_posix()], cwd=R).returncode, 0)
        mk = (R / "Makefile").read_text(encoding="utf-8")
        self.assertRegex(mk, r"(?m)^test-pg-birep-special-objects:")
        self.assertIn("test-pg-birep-special-objects", mk.split(".PHONY:")[1].split("# --- Paths ---")[0])
        self.assertIn("./tests/test_pg_birep_special_objects.sh", mk)


if __name__ == "__main__":
    unittest.main()
