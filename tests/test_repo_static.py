"""Deterministic static repository validation tests (compose, bash, VERSION, Makefile)."""
import re
import shutil
import subprocess
import unittest
from pathlib import Path

try:
    import yaml
except ImportError:  # stdlib fallback when PyYAML is not installed (e.g. bare CI)
    yaml = None

ROOT = Path(__file__).resolve().parent.parent


def _git_ls_files(pattern: str) -> list[Path]:
    out = subprocess.check_output(["git", "ls-files", pattern], cwd=ROOT, text=True)
    return [ROOT / p for p in out.splitlines() if p.strip()]


class TestRepoStaticValidation(unittest.TestCase):
    def test_all_tracked_compose_files_are_valid_yaml(self):
        compose_files = _git_ls_files("docker-compose*.yml")
        self.assertGreaterEqual(len(compose_files), 15)
        for path in compose_files:
            with self.subTest(file=path.name):
                text = path.read_text(encoding="utf-8")
                if yaml is None:
                    self.assertRegex(text, r"(?m)^services:\s*$")
                    self.assertRegex(text, r"(?m)^\s+(?:image|build):")
                    continue
                data = yaml.safe_load(text)
                self.assertIsInstance(data, dict)
                services = data.get("services")
                self.assertIsInstance(services, dict)
                self.assertGreater(len(services), 0)
                for svc_name, svc_cfg in services.items():
                    self.assertIsInstance(svc_cfg, dict, f"{path.name}:{svc_name}")
                    self.assertTrue(
                        "image" in svc_cfg or "build" in svc_cfg,
                        f"{path.name}:{svc_name} must define 'image' or 'build'",
                    )

    def test_all_tracked_shell_scripts_pass_bash_syntax_check(self):
        if not shutil.which("bash"):
            self.skipTest("bash not available on PATH")
        rels = [p.relative_to(ROOT).as_posix() for p in _git_ls_files("*.sh")]
        self.assertGreater(len(rels), 0)
        # Single bash process avoids per-file spawn overhead on Windows
        proc = subprocess.run(
            ["bash", "-c", 'rc=0; for f in "$@"; do bash -n "$f" || rc=1; done; exit $rc', "_", *rels],
            cwd=ROOT,
            capture_output=True,
            text=True,
        )
        self.assertEqual(proc.returncode, 0, f"Bash syntax errors:\n{proc.stderr.strip()}")

    def test_version_semver_and_changelog_sync(self):
        version = (ROOT / "VERSION").read_text(encoding="utf-8").strip()
        self.assertRegex(version, r"^\d+\.\d+\.\d+$")
        first_line = (ROOT / "Changelog").read_text(encoding="utf-8").splitlines()[0].strip()
        self.assertTrue(
            first_line.startswith(f"{version} "),
            f"Top Changelog header '{first_line}' does not start with VERSION '{version}'",
        )

    def test_makefile_referenced_scripts_exist(self):
        makefile = (ROOT / "Makefile").read_text(encoding="utf-8")
        refs = sorted(set(re.findall(r"\./(scripts/[A-Za-z0-9_./-]+\.(?:sh|py))", makefile)))
        self.assertGreater(len(refs), 0)
        missing = [r for r in refs if not (ROOT / r).is_file()]
        self.assertEqual(missing, [], f"Makefile references missing scripts: {missing}")

    def test_test_config_supports_make_pattern_stems(self):
        cfg = (ROOT / "tests/test_config.sh").read_text(encoding="utf-8")
        self.assertIn(r'${s_base//\$\*/*}', cfg)
        self.assertIn("compgen -G", cfg)
        bash = shutil.which("bash")
        if bash:
            ok_proc = subprocess.run(
                [bash, "-s"],
                input=b"s='scripts/gen_ssl_$*.sh'\ncompgen -G \"${s//\\$\\*/*}\" >/dev/null\n",
                cwd=ROOT,
                capture_output=True,
                check=False,
            )
            bad_proc = subprocess.run(
                [bash, "-s"],
                input=b"s='scripts/missing_stem_$*.sh'\ncompgen -G \"${s//\\$\\*/*}\" >/dev/null\n",
                cwd=ROOT,
                capture_output=True,
                check=False,
            )
            self.assertEqual(ok_proc.returncode, 0, "Expected scripts/gen_ssl_$*.sh to match existing scripts")
            self.assertNotEqual(bad_proc.returncode, 0, "Expected missing pattern stem to fail compgen -G")

    def test_setup_repli_is_idempotent_and_uses_container_exec(self):
        src = (ROOT / "scripts/setup_repli.sh").read_text(encoding="utf-8")
        self.assertIn("exec -T", src)
        self.assertNotIn(" -h 127.0.0.1 ", src)
        bash = shutil.which("bash")
        if not bash:
            return
        harness = rb'''
set -euo pipefail
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
cat > "$tmp/docker" <<'EOF'
#!/usr/bin/env bash
echo "$*" >> "${STUB_LOG:?}"
if [[ "$*" == *"SELECT 1"* ]]; then echo 1; exit 0; fi
if [[ "$*" == *"SHOW SLAVE STATUS"* ]]; then
    if [ "${STUB_STATUS_FAIL:-0}" = "1" ]; then exit 1; fi
    svc="unknown"
    for tok in "$@"; do case "$tok" in mariadb_02|mariadb_03) svc="$tok" ;; esac; done
    if [ -f "${STUB_STATE_DIR:?}/started_${svc}" ]; then
        printf "Master_Host: mariadb_01\nSlave_IO_Running: Yes\nSlave_SQL_Running: Yes\n"
    elif [ "${STUB_ACTIVE:-0}" = "1" ]; then
        printf "Master_Host: %s\nSlave_IO_Running: Yes\nSlave_SQL_Running: Yes\n" "${STUB_MASTER_HOST:-mariadb_01}"
    fi
    exit 0
fi
if [[ "$*" == *"START SLAVE"* ]]; then
    for tok in "$@"; do case "$tok" in mariadb_02|mariadb_03) touch "${STUB_STATE_DIR:?}/started_${tok}" ;; esac; done
    exit 0
fi
if [[ "$*" == *"mariadb-dump"* ]]; then
    printf "CHANGE MASTER TO MASTER_LOG_FILE='bin.000001', MASTER_LOG_POS=4;\n"
    exit 0
fi
cat >> "${STUB_SQL_LOG:-/dev/null}" || true
exit 0
EOF
chmod +x "$tmp/docker"
export PATH="$tmp:$PATH" REPLI_WAIT_SECONDS=2 REPLI_STATUS_DELAY=0 STUB_STATE_DIR="$tmp"
# 1. Active replica with matching Master_Host enforces read_only = ON and skips reset/dump.
STUB_ACTIVE=1 STUB_LOG="$tmp/active.log" bash ./scripts/setup_repli.sh >/dev/null
if grep -qE "STOP SLAVE|RESET SLAVE ALL|mariadb-dump" "$tmp/active.log"; then
    echo "Unexpected destructive reset on active cluster" >&2; exit 1
fi
grep -q "SET GLOBAL read_only = ON;" "$tmp/active.log"
# 2. Failed SHOW SLAVE STATUS aborts without STOP SLAVE / RESET SLAVE ALL / dump.
if STUB_STATUS_FAIL=1 STUB_LOG="$tmp/fail.log" bash ./scripts/setup_repli.sh >/dev/null 2>&1; then
    echo "Expected setup_repli.sh to abort on SHOW SLAVE STATUS failure" >&2; exit 1
fi
if grep -qE "STOP SLAVE|RESET SLAVE ALL|mariadb-dump" "$tmp/fail.log"; then
    echo "Destructive reset executed despite SHOW SLAVE STATUS failure" >&2; exit 1
fi
# 3. Special characters in REPLI_PASS are SQL-escaped cleanly with NO_BACKSLASH_ESCAPES cleared.
REPLI_PASS="p'a&s\s/w\$1%d" STUB_ACTIVE=0 STUB_SQL_LOG="$tmp/sql.log" STUB_LOG="$tmp/fresh.log" bash ./scripts/setup_repli.sh >/dev/null
grep -q "exec -T" "$tmp/fresh.log"
grep -q "mariadb-dump" "$tmp/fresh.log"
grep -q "START SLAVE" "$tmp/fresh.log"
grep -qF "NO_BACKSLASH_ESCAPES" "$tmp/sql.log"
grep -qF "MASTER_PASSWORD='p''a&s\\\\s/w\$1%d'" "$tmp/sql.log"
# 4. Mismatched Master_Host triggers re-sync and post-sync converges to mariadb_01.
rm -f "$tmp/started_mariadb_02" "$tmp/started_mariadb_03"
STUB_ACTIVE=1 STUB_MASTER_HOST="wrong_host" STUB_LOG="$tmp/mismatch.log" bash ./scripts/setup_repli.sh >/dev/null
grep -q "mariadb-dump" "$tmp/mismatch.log"
rm -f "$tmp/started_mariadb_02" "$tmp/started_mariadb_03"
STUB_ACTIVE=1 STUB_LOG="$tmp/force.log" bash ./scripts/setup_repli.sh --force >/dev/null
grep -q "mariadb-dump" "$tmp/force.log"
'''
        proc = subprocess.run([bash, "-s"], input=harness, cwd=ROOT, capture_output=True, check=False)
        msg = proc.stdout.decode("utf-8", errors="replace") + proc.stderr.decode("utf-8", errors="replace")
        self.assertEqual(proc.returncode, 0, msg)

    def test_no_eol_images_and_pg18_volume_mount(self):
        eol_images = (
            "mysql:5.7",
            "mysql:8.0",
            "mysql:9.6",
            "mariadb:10.6",
            "percona/percona-server:8.0",
            "traefik:v2.11",
            "haproxy:2.9-alpine",
        )
        for path in _git_ls_files("docker-compose*.yml"):
            text = path.read_text(encoding="utf-8")
            for img in eol_images:
                with self.subTest(file=path.name, image=img):
                    pattern = rf"(?m)^\s*image:\s*['\"]?{re.escape(img)}(?:['\"\s#]|$)"
                    self.assertNotRegex(text, pattern, f"Decommissioned EOL image '{img}' found in {path.name}")

        compose_text = (ROOT / "docker-compose.yml").read_text(encoding="utf-8")
        if yaml is not None:
            services = yaml.safe_load(compose_text).get("services", {})
            self.assertIn("postgres18", services, "postgres18 service missing from docker-compose.yml")
            volumes = [str(v) for v in services["postgres18"].get("volumes", [])]
            self.assertTrue(
                any(v.endswith(":/var/lib/postgresql") for v in volumes),
                f"postgres18 must mount /var/lib/postgresql, got: {volumes}",
            )
            self.assertFalse(
                any("/var/lib/postgresql/data" in v for v in volumes),
                f"postgres18 must not mount /var/lib/postgresql/data, got: {volumes}",
            )
            self.assertIn("postgres19", services, "postgres19 service missing from docker-compose.yml")
            p19_vols = [str(v) for v in services["postgres19"].get("volumes", [])]
            self.assertTrue(any(v.endswith(":/var/lib/postgresql") for v in p19_vols), f"postgres19: {p19_vols}")
            self.assertFalse(any("/var/lib/postgresql/data" in v for v in p19_vols), f"postgres19: {p19_vols}")
        else:
            m = re.search(r"(?ms)^  postgres18:\n(.*?)(?=^  [A-Za-z0-9_-]+:|\Z)", compose_text)
            self.assertIsNotNone(m, "postgres18 service missing from docker-compose.yml")
            block = m.group(1)
            self.assertIn(":/var/lib/postgresql", block)
            self.assertNotIn(":/var/lib/postgresql/data", block)
            m19 = re.search(r"(?ms)^  postgres19:\n(.*?)(?=^  [A-Za-z0-9_-]+:|\Z)", compose_text)
            self.assertIsNotNone(m19, "postgres19 service missing from docker-compose.yml")
            self.assertIn(":/var/lib/postgresql", m19.group(1))
            self.assertNotIn(":/var/lib/postgresql/data", m19.group(1))

        for fname, svcs, req, banned in (
            ("docker-compose-pg19-streaming.yml", ("pg19_standalone", "pg19_stream_primary", "pg19_stream_standby"), ":/var/lib/postgresql", "/var/lib/postgresql/data"),
            ("docker-compose-pg19-logical.yml", ("pg19_logical_pub", "pg19_logical_sub"), ":/var/lib/postgresql", "/var/lib/postgresql/data"),
            ("docker-compose-pg19-birep.yml", ("pg19_birep_node1", "pg19_birep_node2"), ":/var/lib/postgresql", "/var/lib/postgresql/data"),
            ("docker-compose-citus.yml", ("citus_coord", "citus_worker1", "citus_worker2"), ":/var/lib/postgresql", "/var/lib/postgresql/data"),
            ("docker-compose-pgedge.yml", ("pgedge_node1", "pgedge_node2", "pgedge_node3"), ":/var/lib/pgsql/19/data", "/var/lib/pgsql/17/data"),
            ("docker-compose-bucardo.yml", ("bucardo_node1", "bucardo_node2"), ":/var/lib/postgresql", "/var/lib/postgresql/data"),
            ("docker-compose-pgpool.yml", ("pg_node1", "pg_node2", "pg_node3"), ":/var/lib/postgresql", "/var/lib/postgresql/data"),
        ):
            txt = (ROOT / fname).read_text(encoding="utf-8")
            self.assertNotIn(banned, txt, fname)
            self.assertIn(req, txt, fname)
            if yaml is not None:
                c_svcs = yaml.safe_load(txt).get("services", {})
                for svc in svcs:
                    self.assertTrue(any(str(v).endswith(req) for v in c_svcs[svc].get("volumes", [])), f"{fname}:{svc}")

    def test_pg_compose_durable_tunings_and_haproxy_ram_caps(self):
        pg17_files = ("docker-compose-pg17-baseline.yml", "docker-compose-pg-streaming.yml", "docker-compose-pg-logical.yml", "docker-compose-pg-birep.yml")
        pg18_files = ("docker-compose-pg18-streaming.yml", "docker-compose-pg18-logical.yml", "docker-compose-pg18-birep.yml", "docker-compose-yt-cluster.yml")
        pg19_files = ("docker-compose-pg19-streaming.yml", "docker-compose-pg19-logical.yml", "docker-compose-pg19-birep.yml")
        mm_files = ("docker-compose-pgedge.yml", "docker-compose-bucardo.yml", "docker-compose-citus.yml", "docker-compose-yugabyte.yml", "docker-compose-cockroach.yml")
        for fname in pg17_files + pg18_files + pg19_files + mm_files:
            txt = (ROOT / fname).read_text(encoding="utf-8")
            self.assertNotRegex(txt, r"(?i)\b(?:fsync\s*=\s*off|full_page_writes\s*=\s*off|fs_sync\s*=\s*false)\b", fname)
        for fname in pg17_files:
            txt = (ROOT / fname).read_text(encoding="utf-8")
            self.assertNotIn("io_method", txt, fname)
        for fname in pg18_files:
            txt = (ROOT / fname).read_text(encoding="utf-8")
            self.assertIn("io_method", txt, fname)
            self.assertIn("io_workers", txt, fname)
        for fname in pg19_files:
            txt = (ROOT / fname).read_text(encoding="utf-8")
            self.assertIn("io_method", txt, fname)
            self.assertIn("io_min_workers", txt, fname)
            self.assertIn("io_max_workers", txt, fname)
            self.assertNotIn("io_workers", txt, fname)
        yt_txt = (ROOT / "docker-compose-yt-cluster.yml").read_text(encoding="utf-8")
        self.assertIn('YT_MAX_PREPARED: "${YT_MAX_PREPARED:-300}"', yt_txt)
        self.assertNotIn("shared_preload_libraries", yt_txt)
        self.assertIn('mem_limit: ${CITUS_MEM_LIMIT:-2048m}', (ROOT / "docker-compose-citus.yml").read_text(encoding="utf-8"))
        self.assertIn('mem_limit: ${YB_MEM_LIMIT:-3072m}', (ROOT / "docker-compose-yugabyte.yml").read_text(encoding="utf-8"))
        self.assertIn('mem_limit: ${CRDB_MEM_LIMIT:-3072m}', (ROOT / "docker-compose-cockroach.yml").read_text(encoding="utf-8"))
        haproxy_specs = (
            ("pg17_baseline", "docker-compose-pg17-baseline.yml", "option pgsql-check user postgres"),
            ("pg_streaming", "docker-compose-pg-streaming.yml", "option pgsql-check user postgres"),
            ("pg_logical", "docker-compose-pg-logical.yml", "option pgsql-check user postgres"),
            ("pg18_streaming", "docker-compose-pg18-streaming.yml", "option pgsql-check user postgres"),
            ("pg19_streaming", "docker-compose-pg19-streaming.yml", "option pgsql-check user postgres"),
            ("pg18_logical", "docker-compose-pg18-logical.yml", "option pgsql-check user postgres"),
            ("pg19_logical", "docker-compose-pg19-logical.yml", "option pgsql-check user postgres"),
            ("pg_birep", "docker-compose-pg-birep.yml", "option pgsql-check user postgres"),
            ("pg18_birep", "docker-compose-pg18-birep.yml", "option pgsql-check user postgres"),
            ("pg19_birep", "docker-compose-pg19-birep.yml", "option pgsql-check user postgres"),
            ("pgedge", "docker-compose-pgedge.yml", "option pgsql-check user postgres"),
            ("bucardo", "docker-compose-bucardo.yml", "option pgsql-check user postgres"),
            ("citus", "docker-compose-citus.yml", "option pgsql-check user postgres"),
            ("yt_cluster", "docker-compose-yt-cluster.yml", "option pgsql-check user postgres"),
            ("yugabyte", "docker-compose-yugabyte.yml", "option pgsql-check user yugabyte"),
            ("cockroach", "docker-compose-cockroach.yml", "option httpchk"),
        )
        for lb, compose_name, l7_check in haproxy_specs:
            with self.subTest(haproxy=lb):
                compose_txt = (ROOT / compose_name).read_text(encoding="utf-8")
                self.assertIn(f"haproxy_{lb}:", compose_txt, compose_name)
                self.assertNotIn(f"scripts/{lb}/haproxy.cfg", compose_txt, compose_name)
                cfg = (ROOT / "conf" / "haproxy" / f"{lb}.cfg").read_text(encoding="utf-8")
                self.assertIn("nameserver dns 127.0.0.11:53", cfg)
                self.assertIn("init-addr last,libc,none resolvers docker", cfg)
                self.assertIn(l7_check, cfg)
                self.assertNotIn("option tcp-check", cfg)
                m_ha = re.search(rf"(?ms)^  haproxy_{lb}:\n(.*?)(?=^  [A-Za-z0-9_-]+:|\nvolumes:|\Z)", compose_txt)
                self.assertIsNotNone(m_ha, f"haproxy_{lb} block missing in {compose_name}")
                self.assertIn("127.0.0.1:8404/stats", m_ha.group(1), compose_name)

        for cfg_name, nodes in (("conf/haproxy-mongo.cfg", ("mongo1", "mongo2", "mongo3")), ("conf/haproxy-mongo8.cfg", ("mongo8_n1", "mongo8_n2", "mongo8_n3"))):
            m_txt = (ROOT / cfg_name).read_text(encoding="utf-8")
            self.assertIn("nameserver dns 127.0.0.11:53", m_txt, cfg_name)
            self.assertIn("init-addr last,libc,none resolvers docker", m_txt, cfg_name)
            for idx, n in enumerate(nodes):
                self.assertIn(f"server {n} {n}:27017", m_txt, cfg_name)
                has_backup = bool(re.search(rf"(?m)^\s*server\s+{n}\b.*\bbackup\b", m_txt))
                self.assertEqual(has_backup, idx > 0, f"{cfg_name} node {n} backup mismatch")

        yb_txt = (ROOT / "docker-compose-yugabyte.yml").read_text(encoding="utf-8")
        self.assertIn("${BIND_ADDR:-127.0.0.1}:15479:8404", yb_txt)
        m_yb3 = re.search(r"(?ms)^  yb_node3:\n(.*?)(?=^  haproxy_yugabyte:)", yb_txt)
        self.assertIsNotNone(m_yb3)
        self.assertIn("healthcheck:", m_yb3.group(1))
        m_ybh = re.search(r"(?ms)^  haproxy_yugabyte:\n(.*?)(?=\nvolumes:|\Z)", yb_txt)
        self.assertIsNotNone(m_ybh)
        for node in ("yb_node1", "yb_node2", "yb_node3"):
            self.assertRegex(m_ybh.group(1), rf"{node}:.*service_healthy")

        crdb_txt = (ROOT / "docker-compose-cockroach.yml").read_text(encoding="utf-8")
        self.assertIn("${BIND_ADDR:-127.0.0.1}:15489:8404", crdb_txt)
        self.assertIn("/health?ready=1", crdb_txt)
        m_crdbh = re.search(r"(?ms)^  haproxy_cockroach:\n(.*?)(?=\nvolumes:|\Z)", crdb_txt)
        self.assertIsNotNone(m_crdbh)
        self.assertNotIn("service_healthy", m_crdbh.group(1))
        if yaml is not None:
            crdb_svcs = yaml.safe_load(crdb_txt).get("services", {})
            for node in ("crdb_node1", "crdb_node2", "crdb_node3"):
                hc = crdb_svcs[node].get("healthcheck") or crdb_svcs[node].get("<<", {}).get("healthcheck") or {}
                self.assertIn("/health?ready=1", str(hc.get("test", "")), node)

        pgedge_txt = (ROOT / "docker-compose-pgedge.yml").read_text(encoding="utf-8")
        self.assertIn("${BIND_ADDR:-127.0.0.1}:15459:8404", pgedge_txt)

        for rel in (
            "docker-compose-citus.yml",
            "docker-compose-yt-cluster.yml",
            "docker-compose-bucardo.yml",
            "docker-compose-pg18-birep.yml",
            "docker-compose-pg19-streaming.yml",
            "docker-compose-pg19-logical.yml",
            "docker-compose-pg19-birep.yml",
            "docker-compose-pgedge.yml",
            "scripts/citus/setup_citus.sh",
            "scripts/yt_cluster/setup_yt_cluster.sh",
            "scripts/bucardo/setup_bucardo.sh",
            "scripts/pgedge/setup_pgedge.sh",
            "scripts/pg_common/lib.sh",
            "tests/test_citus.sh",
            "tests/test_yt_cluster.sh",
            "tests/test_bucardo.sh",
            "tests/test_pg18_birep.sh",
            "tests/test_pgedge.sh",
            "tests/test_pg_birep.sh",
            "tests/test_pg_logical.sh",
            "tests/test_pg_streaming.sh",
            "tests/test_pg18_logical.sh",
            "tests/test_pg18_streaming.sh",
            "tests/test_pg19_streaming.sh",
            "tests/test_pg19_logical.sh",
            "tests/test_pg19_birep.sh",
        ):
            txt = (ROOT / rel).read_text(encoding="utf-8")
            self.assertIn("${DB_ROOT_PASSWORD:-rootpass}", txt, rel)
            self.assertNotIn("pg_poc_ephemeral", txt, rel)

        for rel in (
            "scripts/bench_pg18_runner.sh",
            "scripts/bench_pg_multimaster.sh",
            "scripts/bench_pg_optimized_runner.sh",
            "scripts/bench_pg_v2_runner.sh",
            "scripts/bench_yt_runner.sh",
            "scripts/test_pg_extended_matrix.sh",
        ):
            self.assertIn("${PG_LAB_PASSWORD:-rootpass}", (ROOT / rel).read_text(encoding="utf-8"), rel)

        for p in (
            list(ROOT.glob("docker-compose*.yml"))
            + [f for f in (ROOT / "scripts").rglob("*") if f.is_file() and "__pycache__" not in f.parts and f.suffix != ".pyc"]
            + list((ROOT / "tests").glob("*.sh"))
        ):
            self.assertNotIn("pg_poc_ephemeral", p.read_text(encoding="utf-8"), str(p.relative_to(ROOT)))

    def test_patroni_self_contained_dockerfiles_and_mtls(self):
        for name, base, user in (
            ("Dockerfile.etcd", "quay.io/coreos/etcd:v3.5.17", "USER etcd"),
            ("Dockerfile.postgresql", "postgres:19-trixie", "USER postgres"),
            ("Dockerfile.haproxy", "haproxy:lts", "USER haproxy"),
        ):
            txt = (ROOT / "scripts" / "patroni" / name).read_text(encoding="utf-8")
            self.assertIn(base, txt, name)
            self.assertIn(user, txt, name)
            self.assertNotIn("ssh-keygen", txt, name)
        patroni_yml = (ROOT / "conf" / "patroni.yml").read_text(encoding="utf-8")
        self.assertIn("verify_client: required", patroni_yml)
        self.assertNotIn("password:", patroni_yml)
        compose = (ROOT / "docker-compose-patroni.yml").read_text(encoding="utf-8")
        for df in ("Dockerfile.etcd", "Dockerfile.postgresql", "Dockerfile.haproxy"):
            self.assertIn(f"dockerfile: scripts/patroni/{df}", compose)
        self.assertIn("POSTGRES_PASSWORD=${DB_ROOT_PASSWORD:-rootpass}", compose)
        self.assertNotIn("POSTGRES_PASSWORD=${DB_ROOT_PASSWORD:-postgres}", compose)
        ha = (ROOT / "conf" / "haproxy-patroni.cfg").read_text(encoding="utf-8")
        self.assertIn("crt /certs/haproxy.pem", ha)
        self.assertIn("ca-file /certs/ca.crt", ha)
        self.assertIn("resolvers docker", ha)
        self.assertIn('"$HAPROXY_STATS_AUTH"', ha)
        self.assertNotIn("adminpass", ha)
        self.assertIn("HAPROXY_STATS_AUTH=${HAPROXY_STATS_AUTH:-admin:adminpass}", compose)
        self.assertFalse((ROOT / "scripts" / "patroni" / "generate_certs.sh").exists())
        pki_go = (ROOT / "pkg" / "pki" / "cert.go").read_text(encoding="utf-8")
        for tok in ('"patroni"', "0600", '"Patroni-Cluster-CA"', '"etcd-server"'):
            self.assertIn(tok, pki_go)
        test_patroni_sh = (ROOT / "tests" / "test_patroni.sh").read_text(encoding="utf-8")
        self.assertIn('${HAPROXY_STATS_AUTH:-admin:adminpass}', test_patroni_sh)
        self.assertNotIn('-u "admin:adminpass"', test_patroni_sh)

    def test_innodb_haproxy_l7_gr_healthchecks(self):
        self.assertTrue((ROOT / "scripts" / "innodb" / "gr_healthcheck.py").is_file())
        specs = (
            ("innodb", "docker-compose-innodb-cluster.yml", "conf/haproxy-innodb.cfg", "gr_healthcheck_innodb", "10.9.0.21", "mysql:8.4", ("mysql_node1", "mysql_node2", "mysql_node3")),
            ("innodb97", "docker-compose-innodb97-cluster.yml", "conf/haproxy-innodb97.cfg", "gr_healthcheck_innodb97", "10.12.0.21", "mysql:9.7", ("mysql97_node1", "mysql97_node2", "mysql97_node3")),
        )
        for name, compose_rel, cfg_rel, hc_svc, hc_ip, img, nodes in specs:
            with self.subTest(cluster=name):
                compose = (ROOT / compose_rel).read_text(encoding="utf-8")
                self.assertIn(f"{hc_svc}:", compose)
                self.assertIn(hc_ip, compose)
                self.assertIn(f"image: {img}", compose)
                self.assertIn("user: mysql", compose)
                self.assertIn("./scripts/innodb/gr_healthcheck.py:/usr/local/bin/gr_healthcheck.py:ro", compose)
                self.assertIn(",".join(nodes), compose)

                cfg = (ROOT / cfg_rel).read_text(encoding="utf-8")
                self.assertIn("resolvers docker", cfg)
                self.assertIn("option httpchk", cfg)
                self.assertIn("uri-lf /rw/%[srv_name]", cfg)
                self.assertIn("uri-lf /ro/%[srv_name]", cfg)
                self.assertIn("http-check expect status 200", cfg)
                self.assertIn(f"addr {hc_ip} port 9200", cfg)
                self.assertIn("on-marked-down shutdown-sessions", cfg)
                self.assertNotIn("option tcp-check", cfg)
                for node in nodes:
                    self.assertGreaterEqual(cfg.count(f"server {node} {node}:3306"), 2)

    def test_makefile_pg_stacks_quoting(self):
        mk = (ROOT / "Makefile").read_text(encoding="utf-8")
        self.assertRegex(mk, r"(?ms)up-%:\n\t@?\./mdb up \$\*")
        for s in ("Q = '$(subst ','\\'',$(1))'", "./mdb inject $(call Q,$(db)) $(call Q,$(service))", 'logs -f "$$DB_SERVICE"', 'service="$$DB_SERVICE"'):
            self.assertIn(s, mk)
        for k, v in (("CG", "COMPOSE_GALERA"), ("CR", "COMPOSE_REPLI"), ("CQ", "COMPOSE_$*")):
            self.assertIn(f"{k} = $(call Q,$({v}))", mk)
        s = re.sub(r"COMPOSE_(?:galera|repli) = \$\(COMPOSE_(?:GALERA|REPLI)\)|\$\(if \$\(\w+\),|\$\(call Q,\$\((?:or \$\()?[\w$*]+(?:\),all)?\)\)", "", mk)
        for v in ("COMPOSE_GALERA", "COMPOSE_REPLI", "COMPOSE_$*", "TARGET", "DB", "FILE", "NODE", "service", "db"):
            self.assertNotIn(f"$({v})", s, v)

    def test_pg_streaming_preserves_sync_and_bucardo_err_trap(self):
        st = (ROOT / "scripts" / "pg_common" / "setup_streaming.sh").read_text(encoding="utf-8")
        self.assertIn("SHOW synchronous_standby_names;", st)
        bc = (ROOT / "scripts" / "bucardo" / "setup_bucardo.sh").read_text(encoding="utf-8")
        self.assertIn("trap cleanup_bucardo EXIT", bc)
        bash = shutil.which("bash")
        if not bash:
            return
        harness = rb'''
set -euo pipefail
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
cat > "$tmp/docker" <<'EOF'
#!/usr/bin/env bash
echo "$*" >> "${STUB_LOG:?}"
case "$*" in
  *"SELECT 1;"*) echo 1 ;;
  *"pg_is_in_recovery()"*) [[ "$*" == *" pri "* ]] && echo f || echo t ;;
  *"count(*) FROM pg_stat_replication"*|*"information_schema.tables"*) echo 1 ;;
  *"SHOW synchronous_standby_names;"*) echo "${STUB_SYNC_NAME:-}" ;;
  *"SELECT sync_state FROM pg_stat_replication"*) echo "${STUB_WANT_STATE:-async}" ;;
  *"pg_replication_slots"*) echo t ;;
  *"bucardo list dbs"*) echo "Database: db1" ;;
  *"bucardo list dbgroup"*) echo "dbgroup: grp_mm" ;;
  *"bucardo list sync"*) echo 'Sync "sync_mm"' ;;
  *"test -f /var/run/bucardo/bucardo.mcp.pid"*) exit 1 ;;
  *"bucardo status sync_mm"*) [ "${STUB_FAIL_STATUS:-0}" = "1" ] && exit 1 || exit 0 ;;
  *) exit 0 ;;
esac
EOF
chmod +x "$tmp/docker"
export PATH="$tmp:$PATH" PG_LABEL=pgtest PRI=pri STB=stb SLOT=slot
STUB_SYNC_NAME="custom_sync" STUB_WANT_STATE=sync STUB_LOG="$tmp/s1.log" bash ./scripts/pg_common/setup_streaming.sh | grep -q "mode=sync sync_state=sync"
if grep -q "ALTER SYSTEM SET synchronous_standby_names" "$tmp/s1.log"; then
  echo "Unexpected overwrite of custom synchronous_standby_names" >&2; exit 1
fi
grep -q "pg_reload_conf" "$tmp/s1.log"
STUB_SYNC_NAME="" STUB_WANT_STATE=async STUB_LOG="$tmp/s2.log" bash ./scripts/pg_common/setup_streaming.sh | grep -q "mode=async sync_state=async"
grep -q "ALTER SYSTEM SET synchronous_standby_names = '';" "$tmp/s2.log"
PG_STREAM_MODE=sync STUB_WANT_STATE=sync STUB_LOG="$tmp/s3.log" bash ./scripts/pg_common/setup_streaming.sh >/dev/null
grep -q "ALTER SYSTEM SET synchronous_standby_names = 'stb';" "$tmp/s3.log"
if STUB_FAIL_STATUS=1 STUB_LOG="$tmp/b1.log" bash ./scripts/bucardo/setup_bucardo.sh >/dev/null 2>&1; then
  echo "Expected setup_bucardo.sh to fail when bucardo status fails" >&2; exit 1
fi
[ "$(grep -c "bucardo start" "$tmp/b1.log")" -eq 2 ]
'''
        proc = subprocess.run([bash, "-s"], input=harness, cwd=ROOT, capture_output=True, check=False)
        msg = proc.stdout.decode("utf-8", errors="replace") + proc.stderr.decode("utf-8", errors="replace")
        self.assertEqual(proc.returncode, 0, msg)

    def test_aggregate_reports_delegates_from_outside_repo_root(self):
        script = (ROOT / "scripts" / "aggregate_reports.sh").read_text(encoding="utf-8")
        self.assertIn('report --aggregate "${ARGS[@]}"', script)
        self.assertIn('REPORT_DIR="$(cd "$REPORT_DIR" && pwd)"', script)
        self.assertNotIn("mdb.exe", script)
        bash = shutil.which("bash")
        if not bash:
            return
        harness = rb'''
set -euo pipefail
repo="$(pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
# -h must not create ./reports in caller cwd.
(cd "$tmp" && bash "$repo/scripts/aggregate_reports.sh" -h >/dev/null 2>&1)
[ ! -e "$tmp/reports" ]
mkdir -p "$tmp/rel_reports" "$tmp/pos_reports"
printf "<title>OutsideCwd</title>status: 'PASS'" > "$tmp/rel_reports/sample.html"
printf "<title>PositionalDir</title>status: 'PASS'" > "$tmp/pos_reports/p.html"
(cd "$tmp" && REPORT_DIR="rel_reports" bash "$repo/scripts/aggregate_reports.sh")
grep -q "OutsideCwd" "$tmp/rel_reports/latest_aggregated_report.html"
(cd "$tmp" && bash "$repo/scripts/aggregate_reports.sh" "pos_reports" --html=out/custom.html)
grep -q "PositionalDir" "$tmp/out/custom.html"
'''
        proc = subprocess.run([bash, "-s"], input=harness, cwd=ROOT, capture_output=True, check=False)
        msg = proc.stdout.decode("utf-8", errors="replace") + proc.stderr.decode("utf-8", errors="replace")
        self.assertEqual(proc.returncode, 0, msg)

    def test_bench_makefile_and_mdb_topologies_match_optimized_spec(self):
        opt = (ROOT / "scripts" / "bench_pg_optimized_runner.sh").read_text(encoding="utf-8")
        spec_m = re.search(r"(?ms)^SPEC = \{\n(.*?)\n\}", opt)
        self.assertIsNotNone(spec_m)
        spec_keys = set(re.findall(r'^    "([^"]+)":', spec_m.group(1), re.M))
        mk = (ROOT / "Makefile").read_text(encoding="utf-8")
        for target in ("bench-pg-multimaster", "bench-pg-v2", "bench-pg18", "bench-pg19", "bench-yt-cluster"):
            m = re.search(rf"(?m)^{target}:.*\n\t@bash \./scripts/bench_pg_optimized_runner\.sh --topologies ([A-Za-z0-9_,-]+)$", mk)
            self.assertIsNotNone(m, f"{target} must route to bench_pg_optimized_runner.sh --topologies")
            topos = [t for t in m.group(1).split(",") if t]
            self.assertGreater(len(topos), 0)
            self.assertEqual([t for t in topos if t not in spec_keys], [], target)
        go_bench = (ROOT / "cmd" / "mdb" / "commands_bench.go").read_text(encoding="utf-8")
        m_go = re.search(r"(?ms)var pgOptimizedBenchMap = map\[string\]string\{\n(.*?)\n\}", go_bench)
        self.assertIsNotNone(m_go)
        go_vals = [t for v in re.findall(r':\s*"([^"]+)"', m_go.group(1)) for t in v.split(",") if t]
        self.assertGreater(len(go_vals), 0)
        self.assertEqual(sorted(v for v in go_vals if v not in spec_keys), [])

    def test_wrappers_check_embedded_assets_and_version_staleness(self):
        for rel in ("mdb", "mdb.cmd", "scripts/aggregate_reports.sh"):
            txt = (ROOT / rel).read_text(encoding="utf-8")
            for tok in ("pkg/webui/assets", "pkg/report/templates", "go.sum", "VERSION"):
                norm = tok.replace("/", "\\") if rel == "mdb.cmd" else tok
                self.assertIn(norm, txt, f"{rel} missing staleness check for {norm}")

    def test_makefile_usability_fixes_and_delegation(self):
        mk = (ROOT / "Makefile").read_text(encoding="utf-8")
        self.assertNotIn("timeout 120s", mk)
        self.assertNotIn("pg_poc_ephemeral", mk)
        self.assertIn('docker exec -e PGPASSWORD="$${DB_ROOT_PASSWORD:-rootpass}" pgpool psql -h 127.0.0.1 -p 9999 -U postgres -c "SHOW pool_nodes;"', mk)
        for alias in ("galera-up: up-galera", "galera-down: down-galera", "galera-status: check-galera", "galera-logs: logs-galera", "repli-up: up-repli", "repli-down: down-repli", "repli-status: check-repli", "repli-logs: logs-repli"):
            self.assertIn(alias, mk)
        for sub in ("help", "catalog", "status", "info", "client", "mycnf", "stop", "doctor", "interactive", "lint"):
            self.assertIn(f"./mdb {sub}", mk)
        for fixed_sleep in ("sleep 20", "sleep 30", "sleep 15"):
            self.assertNotIn(fixed_sleep, mk)
        self.assertNotIn('if [ -f "$(YT_CLUSTER_COMPOSE)" ]', mk)
        self.assertIn("PG_STACKS =", mk)
        for st in ("pg17-baseline", "pg-streaming", "pg-logical", "pg-birep", "pgedge", "bucardo", "citus", "cockroach", "yugabyte", "pg18-streaming", "pg18-logical", "pg18-birep", "pg19-streaming", "pg19-logical", "pg19-birep", "yt-cluster"):
            self.assertIn(st, mk)
        self.assertIn("test: test-config", mk)
        self.assertIn(".my.cnf.bak", mk)
        self.assertIn("docker compose -f $(CQ) down -v --remove-orphans", mk)
        repli = (ROOT / "docker-compose-repli.yml").read_text(encoding="utf-8")
        self.assertTrue(all(f"repli_data_0{i}:/var/lib/mysql" in repli for i in (1, 2, 3)) and "./datadir_0" not in repli)
        self.assertIn("${GALERA_LB_PORT:-3307}:3306", (ROOT / "docker-compose-galera.yml").read_text(encoding="utf-8"))

    def test_no_github_pat_or_legacy_audit_leaks(self):
        """Verify legacy secret-exposing files stay absent and tracked files contain no GitHub tokens."""
        for rel in ("scripts/fix_issue.sh", "documentation/sourcery_ai_audit.md"):
            self.assertFalse(
                (ROOT / rel).exists(),
                f"Legacy secret-exposing file must remain absent: {rel}",
            )

        token_patterns = (
            re.compile(r"\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{36}\b"),
            re.compile(r"\bgithub_pat_[A-Za-z0-9_]{20,}\b"),
        )
        raw = subprocess.check_output(["git", "ls-files", "-z"], cwd=ROOT)
        tracked = [p.decode("utf-8") for p in raw.split(b"\x00") if p]
        self.assertGreater(len(tracked), 0)

        hits = []
        for rel in tracked:
            path = ROOT / rel
            if not path.is_file():
                continue
            data = path.read_bytes()
            # Skip binary assets (e.g. PNG screenshots) containing NUL bytes.
            if b"\x00" in data:
                continue
            text = data.decode("utf-8", errors="ignore")
            if any(pat.search(text) for pat in token_patterns):
                # Record paths only so failure messages never echo secret material.
                hits.append(rel)

        self.assertEqual(hits, [], f"GitHub token pattern matched tracked files: {hits}")


if __name__ == "__main__":
    unittest.main()
