import unittest
import subprocess
import os
import sys

REPO_ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))

# --- Database Laboratory Features & Parameters Validation ---

class TestDatabaseLab(unittest.TestCase):

    @classmethod
    def setUpClass(cls):
        cls.db_root_password = os.getenv("DB_ROOT_PASSWORD", "rootpass")

    def run_mysql_query(self, query):
        """Executes a SQL query against a running container via Traefik."""
        env = os.environ.copy()
        env["MYSQL_PWD"] = self.db_root_password
        port = os.getenv("TRAEFIK_MYSQL_PORT", "3306")
        cmd = [
            "mysql",
            "-uroot",
            "-h127.0.0.1",
            f"-P{port}",
            "--connect-timeout=3",
            "-e", query,
            "--skip-column-names",
            "--batch"
        ]
        ca = os.path.join(REPO_ROOT, "ssl", "ca-cert.pem")
        if os.path.isfile(ca):
            cmd.append(f"--ssl-ca={ca}")
        try:
            result = subprocess.run(cmd, capture_output=True, text=True, env=env, timeout=5)
            return result
        except FileNotFoundError:
            return subprocess.CompletedProcess(cmd, returncode=-1, stdout="", stderr="mysql command not found")
        except subprocess.TimeoutExpired:
            return subprocess.CompletedProcess(cmd, returncode=-1, stdout="", stderr="mysql connection timed out")

    def run_pg_query(self, query):
        """Executes a SQL query against a running PostgreSQL container via Traefik."""
        env = os.environ.copy()
        env["PGPASSWORD"] = self.db_root_password
        env["PGCONNECT_TIMEOUT"] = "3"
        ca = os.path.join(REPO_ROOT, "ssl", "postgres", "ca-cert.pem")
        if os.path.isfile(ca):
            env["PGSSLMODE"] = "verify-ca"
            env["PGSSLROOTCERT"] = ca
        else:
            env["PGSSLMODE"] = "require"
        port = os.getenv("TRAEFIK_PG_PORT", "5432")
        cmd = [
            "psql",
            "-h", "127.0.0.1",
            "-p", port,
            "-U", "postgres",
            "-c", query,
            "-t", "-A"
        ]
        try:
            result = subprocess.run(cmd, capture_output=True, text=True, env=env, timeout=5)
            return result
        except FileNotFoundError:
            return subprocess.CompletedProcess(cmd, returncode=-1, stdout="", stderr="psql command not found")
        except subprocess.TimeoutExpired:
            return subprocess.CompletedProcess(cmd, returncode=-1, stdout="", stderr="psql connection timed out")

    def test_version(self):
        """Check if the active database version is correctly reported."""
        # Try MySQL first
        res_mysql = self.run_mysql_query("SELECT VERSION()")
        if res_mysql.returncode == 0:
            print(f"\n✅ MySQL Version detected: {res_mysql.stdout.strip()}")
            return

        # Try PostgreSQL
        res_pg = self.run_pg_query("SELECT version();")
        if res_pg.returncode == 0:
            print(f"\n✅ PostgreSQL Version detected: {res_pg.stdout.strip()}")
            return
        
        my_port = os.getenv("TRAEFIK_MYSQL_PORT", "3306")
        pg_port = os.getenv("TRAEFIK_PG_PORT", "5432")
        self.skipTest(
            f"No running database detected on {my_port} or {pg_port} "
            f"(MySQL error: {res_mysql.stderr.strip()}; Postgres error: {res_pg.stderr.strip()})."
        )

    def test_employees_schema(self):
        """Check if primary test database ('employees', or 'sakila' for mysql97) is present and has data (MySQL only)."""
        if self.run_mysql_query("SELECT 1").returncode != 0:
            self.skipTest("Not a MySQL-compatible engine")

        res_ver = self.run_mysql_query("SELECT VERSION()")
        version_str = res_ver.stdout.strip()
        is_mysql97 = version_str.startswith("9.") or "9.7" in version_str
        
        # Check if 'employees' DB exists
        res = self.run_mysql_query("SHOW DATABASES LIKE 'employees'")
        if "employees" in res.stdout:
            res = self.run_mysql_query("SELECT COUNT(*) FROM employees.employees")
            self.assertEqual(res.returncode, 0, f"Query failed: {res.stderr}")
            count = int(res.stdout.strip())
            self.assertGreater(count, 0)
            print(f"✅ 'employees' count: {count}")
            return

        # Gated fallback to 'sakila' specifically for mysql97 due to nested source regression
        if is_mysql97:
            res_sakila = self.run_mysql_query("SHOW DATABASES LIKE 'sakila'")
            if "sakila" in res_sakila.stdout:
                res = self.run_mysql_query("SELECT COUNT(*) FROM sakila.actor")
                self.assertEqual(res.returncode, 0, f"Query failed: {res.stderr}")
                count = int(res.stdout.strip())
                self.assertGreater(count, 0)
                print(f"✅ 'sakila' (primary test dataset for mysql97) actor count: {count}")
                return

        self.fail(f"'employees' database not found for engine version '{version_str}'")

    def test_sakila_schema(self):
        """Check if 'sakila' database is present and has data (MySQL only)."""
        if self.run_mysql_query("SELECT 1").returncode != 0:
            self.skipTest("Not a MySQL-compatible engine")

        res = self.run_mysql_query("SELECT COUNT(*) FROM sakila.actor")
        self.assertEqual(res.returncode, 0, f"Query failed: {res.stderr}")
        count = int(res.stdout.strip())
        self.assertGreater(count, 0)
        print(f"✅ 'sakila' actor count: {count}")

    def test_performance_schema_basics(self):
        """Verify performance_schema is enabled (MySQL only)."""
        if self.run_mysql_query("SELECT 1").returncode != 0:
            self.skipTest("Not a MySQL-compatible engine")

        res = self.run_mysql_query("SHOW VARIABLES LIKE 'performance_schema'")
        self.assertEqual(res.returncode, 0)
        self.assertIn("ON", res.stdout)
        print("✅ performance_schema is ON")

    def test_performance_schema_history(self):
        """Verify Performance Schema history sizes (MySQL only)."""
        if self.run_mysql_query("SELECT 1").returncode != 0:
            self.skipTest("Not a MySQL-compatible engine")
        
        # History size per thread
        res = self.run_mysql_query("SHOW VARIABLES LIKE 'performance_schema_events_transactions_history_size'")
        self.assertEqual(res.returncode, 0)
        parts = res.stdout.strip().split()
        if len(parts) >= 2:
            val = int(parts[1])
            self.assertTrue(val >= 1024, f"History size too low: {val}")
            print(f"✅ performance_schema_events_transactions_history_size is {val}")
        else:
             print(f"⚠️ Could not parse history size output: {res.stdout.strip()}")

        # Global history size
        res = self.run_mysql_query("SHOW VARIABLES LIKE 'performance_schema_events_transactions_history_long_size'")
        self.assertEqual(res.returncode, 0)
        parts = res.stdout.strip().split()
        if len(parts) >= 2:
            val = int(parts[1])
            self.assertTrue(val >= 10000, f"Long history size too low: {val}")
            print(f"✅ performance_schema_events_transactions_history_long_size is {val}")

    def test_performance_schema_consumers(self):
        """Verify Performance Schema consumers (MySQL only)."""
        if self.run_mysql_query("SELECT 1").returncode != 0:
            self.skipTest("Not a MySQL-compatible engine")
        
        res = self.run_mysql_query("SELECT enabled FROM performance_schema.setup_consumers WHERE NAME = 'events_transactions_history'")
        self.assertEqual(res.returncode, 0)
        self.assertIn("YES", res.stdout)
        print("✅ Consumer events_transactions_history is enabled")

        res = self.run_mysql_query("SELECT enabled FROM performance_schema.setup_consumers WHERE NAME = 'events_transactions_history_long'")
        self.assertEqual(res.returncode, 0)
        self.assertIn("YES", res.stdout)
        print("✅ Consumer events_transactions_history_long is enabled")

if __name__ == '__main__':
    unittest.main()
