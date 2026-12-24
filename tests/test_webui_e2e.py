"""Static contract and live cluster end-to-end tests for the mdb Web UI."""

from __future__ import annotations

import json
import os
import re
import shutil
import socket
import subprocess
import sys
import time
import unittest
import urllib.error
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
ASSETS = ROOT / "pkg" / "webui" / "assets"
ENV_FILE = ROOT / ".env"


def _find_mdb_bin() -> Path | None:
    """Locate compiled mdb binary in bin/ if present."""
    names = ("mdb.exe", "mdb") if sys.platform == "win32" else ("mdb", "mdb.exe")
    for name in names:
        p = ROOT / "bin" / name
        if p.is_file():
            return p
    return None


def _innodb_cluster_running() -> bool:
    """Return True when all 4 MySQL 8.4 GR + HAProxy containers are running."""
    docker_bin = shutil.which("docker")
    if not docker_bin:
        return False
    try:
        res = subprocess.run([docker_bin, "ps", "--format", "{{.Names}}"], capture_output=True, text=True, check=False)
    except OSError:
        return False
    if res.returncode != 0:
        return False
    return {"mysql_node1", "mysql_node2", "mysql_node3", "haproxy_innodb"}.issubset(res.stdout.splitlines())


def _free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return int(s.getsockname()[1])


def _read_dotenv_password() -> str:
    if ENV_FILE.is_file():
        for line in ENV_FILE.read_text(encoding="utf-8", errors="ignore").splitlines():
            s = line.strip()
            if s.startswith("DB_ROOT_PASSWORD="):
                return s.split("=", 1)[1].strip().strip('"').strip("'")
    return os.environ.get("DB_ROOT_PASSWORD", "")


_DIRECT_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def _http_req(
    base_url: str, path: str, method: str = "GET", payload: dict | None = None,
    headers: dict[str, str] | None = None, timeout: float = 15.0,
) -> tuple[int, str]:
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    req = urllib.request.Request(f"{base_url}{path}", data=data, method=method)
    if payload is not None:
        req.add_header("Content-Type", "application/json")
    for k, v in (headers or {}).items():
        req.add_header(k, v)
    try:
        with _DIRECT_OPENER.open(req, timeout=timeout) as resp:
            return resp.status, resp.read().decode("utf-8", errors="replace")
    except urllib.error.HTTPError as exc:
        with exc:
            return exc.code, exc.read().decode("utf-8", errors="replace")


class TestWebUIStaticContracts(unittest.TestCase):
    """Verify Web UI JS syntax, Go template pairing, i18n coverage, and secret hygiene."""

    def test_js_syntax_when_node_available(self) -> None:
        node_bin = shutil.which("node")
        if not node_bin:
            self.skipTest("node not installed")
        js_files = sorted(ASSETS.glob("*.js"))
        self.assertGreaterEqual(len(js_files), 4)
        for js in js_files:
            res = subprocess.run([node_bin, "--check", str(js)], capture_output=True, text=True, check=False)
            self.assertEqual(res.returncode, 0, f"node --check failed for {js.name}: {res.stderr}")

    def test_js_browser_startup_no_reference_error(self) -> None:
        node = shutil.which("node")
        if not node:
            self.skipTest("node not installed")
        js = (
            "const fs=require('fs'),vm=require('vm'),p=require('path'),f=()=>{},a=()=>[];"
            "const el=new Proxy(f,{get:(_,k)=>k==='classList'?{toggle:f,add:f,remove:f,contains:()=>false}:"
            "k==='dataset'||k==='style'?{}:k==='options'?[]:k==='textContent'||k==='value'?''"
            ":k==='querySelectorAll'?a:k==='closest'?()=>null:el,apply:()=>el});"
            "const c={console,document:el,localStorage:{getItem:()=>null,setItem:f},CustomEvent:function(){},Option:function(){},"
            "fetch:()=>Promise.resolve({ok:true,json:()=>Promise.resolve({})}),location:{pathname:'/'},"
            "setInterval:()=>1,clearInterval:f,setTimeout:()=>1,clearTimeout:f,addEventListener:f,dispatchEvent:f};"
            "c.window=c;c.globalThis=c;for(const n of ['common.js','app.js','admin.js','catalog.js','ops.js'])"
            "{vm.runInNewContext(fs.readFileSync(p.join(process.argv[1],n),'utf8'),c,{filename:n});}"
        )
        r = subprocess.run([node, "-e", js, str(ASSETS)], capture_output=True, text=True, check=False)
        self.assertEqual(r.returncode, 0, r.stderr)

    def test_html_template_blocks_and_defines_pair(self) -> None:
        index_html = (ASSETS / "index.html").read_text(encoding="utf-8")
        blocks = set(re.findall(r'\{\{block\s+"([^"]+)"', index_html))
        self.assertEqual(blocks, {"admin_panel", "catalog_panel", "ops_panel"})
        defined: set[str] = set()
        for html in sorted(ASSETS.glob("*.html")):
            txt = html.read_text(encoding="utf-8")
            defined.update(re.findall(r'\{\{define\s+"([^"]+)"', txt))
            opens = len(re.findall(r"\{\{(?:block|define|if|range|with)\b", txt))
            ends = len(re.findall(r"\{\{end\}\}", txt))
            self.assertEqual(opens, ends, f"Unbalanced Go template directives in {html.name}")
        self.assertTrue(blocks.issubset(defined), f"Missing template defines: {blocks - defined}")

    def test_i18n_attributes_have_fr_translations(self) -> None:
        specs = [
            ("index.html", "data-i18n", "app.js", r"FR_STATIC\s*=\s*\{(.*?)\};"),
            ("admin_panel.html", "data-ai18n", "admin.js", r"const FR\s*=\s*\{(.*?)\};"),
            ("catalog_panel.html", "data-ct", "catalog.js", r"const FR\s*=\s*\{(.*?)\};"),
            ("ops_panel.html", "data-oi18n", "ops.js", r"const FR\s*=\s*\{(.*?)\};"),
        ]
        for html_name, attr, js_name, js_pat in specs:
            html_path = ASSETS / html_name
            if not html_path.is_file():
                continue
            htxt = html_path.read_text(encoding="utf-8")
            hkeys = set(re.findall(rf'{attr}="([^"]+)"', htxt))
            if not hkeys:
                continue
            jtxt = (ASSETS / js_name).read_text(encoding="utf-8")
            m = re.search(js_pat, jtxt, re.S)
            self.assertIsNotNone(m, f"Missing FR dictionary in {js_name}")
            jkeys = set(re.findall(r"(?:^|[,{\s])([A-Za-z0-9_]+)\s*:", m.group(1)))
            missing = sorted(hkeys - jkeys)
            self.assertEqual(missing, [], f"Missing FR keys in {js_name} for {html_name} ({attr}): {missing}")

    def test_no_raw_password_leaks_in_assets(self) -> None:
        secret = _read_dotenv_password()
        for asset in sorted(ASSETS.iterdir()):
            if not asset.is_file() or asset.name == ".keep":
                continue
            txt = asset.read_text(encoding="utf-8", errors="ignore")
            self.assertNotIn("rootpass", txt, f"Hardcoded default password found in {asset.name}")
            if secret and len(secret) >= 6:
                self.assertNotIn(secret, txt, f"Raw .env password leaked in {asset.name}")

    def test_multi_engine_admin_ui_contracts(self) -> None:
        self.assertIn("yugabytedb|mongodb", (ASSETS / "admin.js").read_text(encoding="utf-8"))
        self.assertIn("supports_switchover", (ASSETS / "catalog.js").read_text(encoding="utf-8"))
        node = shutil.which("node")
        if not node:
            return
        scr = (
            "const fs=require('fs'),vm=require('vm'),M={},L={},n=()=>{},e=()=>[],mk=(i)=>M[i]||(M[i]=new Proxy({hidden:false,required:true,pattern:'',value:'',textContent:'',options:[],parentElement:{hidden:false},dataset:{},classList:{toggle:n,add:n}},{get:(o,k)=>k in o?o[k]:k==='querySelectorAll'?e:k==='querySelector'?()=>null:n}));"
            "const c={console,CustomEvent:n,document:{getElementById:mk},addEventListener:(k,f)=>(L[k]=f),dispatchEvent:(x)=>L[x.type]&&L[x.type](x),fetch:()=>Promise.resolve({ok:true,json:()=>Promise.resolve({})}),setTimeout:()=>1};c.window=c;"
            "vm.runInNewContext(fs.readFileSync(process.argv[1],'utf8'),c);"
            "const sw=(x,g)=>c.dispatchEvent({type:'mdb:env-change',detail:{env:x,status:{env:x,engine:g,supports_kill:true}}});"
            "sw('patroni','postgres');if(M['adm-u-host'].required||!M['adm-sch-cs'].hidden||!M['adm-u-pass'].required)throw 1;"
            "sw('cockroach','cockroachdb');if(M['adm-u-pass'].required||!M['adm-u-host'].parentElement.hidden)throw 2;"
            "sw('mongo','mongodb');if(!M['adm-sch-name'].pattern.includes('-')||!M['adm-var-split'].hidden||M['adm-sch-form'].hidden)throw 3;"
        )
        self.assertEqual(subprocess.run([node, "-e", scr, str(ASSETS / "admin.js")], capture_output=True, text=True, check=False).returncode, 0)


class TestWebUILiveClusterE2E(unittest.TestCase):
    """End-to-end HTTP tests against a live mdb ui subprocess and InnoDB Cluster."""

    @classmethod
    def setUpClass(cls) -> None:
        req = os.environ.get("MDB_REQUIRE_LIVE_E2E") == "1"
        cls.mdb_bin = _find_mdb_bin()
        if cls.mdb_bin is None or not _innodb_cluster_running():
            msg = "Live E2E requires bin/mdb(.exe) and running mysql_node1..3 + haproxy_innodb"
            if req:
                raise AssertionError(msg)
            raise unittest.SkipTest(msg)

        cls.port = _free_port()
        cls.base_url = f"http://127.0.0.1:{cls.port}"
        cls.proc = subprocess.Popen(
            [str(cls.mdb_bin), "ui", "innodb", "--port", str(cls.port)],
            cwd=ROOT, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True,
        )
        deadline, raw = time.monotonic() + 20.0, ""
        while time.monotonic() < deadline:
            if cls.proc.poll() is not None:
                out, err = cls.proc.communicate()
                rc = cls.proc.returncode if cls.proc else None
                cls.tearDownClass()
                raise RuntimeError(f"mdb ui exited ({rc}): {out}\n{err}")
            try:
                code, raw = _http_req(cls.base_url, "/api/status", timeout=2.0)
                if code == 200:
                    break
            except Exception:
                pass
            time.sleep(0.25)
        else:
            cls.tearDownClass()
            raise TimeoutError(f"Timed out waiting for mdb ui at {cls.base_url}")

        online = sum(1 for n in json.loads(raw).get("nodes", []) if n.get("member_state") == "ONLINE")
        if online != 3:
            cls.tearDownClass()
            msg = f"InnoDB Cluster GR is not 3/3 ONLINE ({online}/3)"
            if req:
                raise AssertionError(msg)
            raise unittest.SkipTest(msg)

    @classmethod
    def tearDownClass(cls) -> None:
        proc = getattr(cls, "proc", None)
        if proc is None:
            return
        if proc.poll() is None:
            proc.terminate()
            try:
                proc.wait(timeout=5)
            except subprocess.TimeoutExpired:
                proc.kill()
                proc.wait(timeout=5)
        for pipe in (proc.stdout, proc.stderr):
            if pipe is not None:
                pipe.close()
        cls.proc = None

    def test_static_routes_origin_guard_and_live_status(self) -> None:
        for path, code_want in (("/", 200), ("/styles.css", 200), ("/app.js", 200), ("/admin.js", 200), ("/catalog.js", 200), ("/ops.js", 200), ("/favicon.ico", 204)):
            code, body = _http_req(self.base_url, path)
            self.assertEqual(code, code_want, path)
            if path == "/":
                for marker in ('class="brand-mark"', 'id="env-select"', 'id="cat-ws-wb"'):
                    self.assertIn(marker, body)
                self.assertNotIn('id="cat-pane-console"', body)
        code, _ = _http_req(self.base_url, "/api/status", headers={"Origin": "https://evil.example"})
        self.assertEqual(code, 403)
        code, raw = _http_req(self.base_url, "/api/status")
        self.assertEqual(code, 200)
        st = json.loads(raw)
        self.assertEqual(len(st["nodes"]), 3)
        self.assertEqual(sum(1 for n in st["nodes"] if n["member_state"] == "ONLINE"), 3)
        c_in, r_in = _http_req(self.base_url, "/api/status?env=innodb")
        self.assertEqual(c_in, 200, r_in)
        self.assertEqual(json.loads(r_in).get("env"), "innodb")
        c_unk, _ = _http_req(self.base_url, "/api/status?env=unknown")
        self.assertEqual(c_unk, 400)
        c_gr, r_gr = _http_req(self.base_url, "/api/admin/gr?env=innodb")
        self.assertEqual(c_gr, 200, r_gr)
        self.assertTrue(json.loads(r_gr).get("supported"))
        c_ds, r_ds = _http_req(self.base_url, "/api/datasets?env=innodb")
        self.assertEqual(c_ds, 200, r_ds)
        self.assertTrue(json.loads(r_ds).get("supported"))

    def test_sql_workbench_queries_across_nodes_and_haproxy(self) -> None:
        for target in ("mysql_node1", "mysql_node2", "haproxy_rw", "haproxy_ro"):
            code, raw = _http_req(self.base_url, "/api/query", "POST", {"target": target, "sql": "SELECT @@hostname AS h, @@read_only AS ro;"})
            self.assertEqual(code, 200, target)
            data = json.loads(raw)
            self.assertTrue(data["ok"], f"{target}: {data}")
            self.assertTrue(data["hostname"])

    def test_gr_admin_details_schema_user_and_tunable_var(self) -> None:
        code, raw = _http_req(self.base_url, "/api/admin/gr/details")
        self.assertEqual(code, 200)
        gr = json.loads(raw)
        self.assertEqual(gr["online_members"], 3)
        self.assertTrue(gr["haproxy_primary_match"])

        try:
            code, raw = _http_req(self.base_url, "/api/admin/schemas", "POST", {"action": "create", "name": "_e2e_suite_db", "charset": "utf8mb4"})
            self.assertEqual(code, 200, raw)
            self.assertTrue(json.loads(raw)["ok"])
        finally:
            code, raw = _http_req(self.base_url, "/api/admin/schemas", "POST", {"action": "drop", "name": "_e2e_suite_db", "confirm": True})
            self.assertEqual(code, 200, raw)

        try:
            code, raw = _http_req(self.base_url, "/api/admin/users", "POST", {"action": "create", "user": "_e2e_u", "host": "%", "password": "E2eUser!23", "role": "readonly", "schema": "*"})
            self.assertEqual(code, 200, raw)
            for act in ("lock", "unlock"):
                c, r = _http_req(self.base_url, "/api/admin/users", "POST", {"action": act, "user": "_e2e_u", "host": "%"})
                self.assertEqual(c, 200, r)
        finally:
            code, raw = _http_req(self.base_url, "/api/admin/users", "POST", {"action": "drop", "user": "_e2e_u", "host": "%", "confirm": True})
            self.assertEqual(code, 200, raw)

        try:
            c, r = _http_req(self.base_url, "/api/admin/variables", "POST", {"target": "mysql_node1", "name": "group_replication_autorejoin_tries", "value": "4"})
            self.assertEqual(c, 200, r)
        finally:
            c, r = _http_req(self.base_url, "/api/admin/variables", "POST", {"target": "mysql_node1", "name": "group_replication_autorejoin_tries", "value": "3"})
            self.assertEqual(c, 200, r)

    def test_solutions_ops_backup_access_and_proxy_raw(self) -> None:
        code, raw = _http_req(self.base_url, "/api/catalog/solutions")
        self.assertEqual(code, 200)
        cat = json.loads(raw)
        self.assertGreaterEqual(cat["total"], 36)
        c, r = _http_req(self.base_url, "/api/solution/innodb/status")
        self.assertEqual(c, 200)
        self.assertTrue(json.loads(r)["running"])

        code, raw = _http_req(self.base_url, "/api/ops/access")
        self.assertEqual(code, 200)
        self.assertIn("$DB_ROOT_PASSWORD", raw)
        secret = _read_dotenv_password()
        if secret and len(secret) >= 6:
            self.assertNotIn(secret, raw)

        code, raw = _http_req(self.base_url, "/api/ops/proxies/haproxy_innodb/raw")
        self.assertEqual(code, 200)
        self.assertNotRegex(raw, r"(?is)<script\b")
        self.assertNotRegex(raw, r'(?is)\s+on[a-z]+\s*=\s*(?:"[^"]*"|\'[^\']*\')')

        filename = ""
        try:
            c, r = _http_req(self.base_url, "/api/ops/backups/create", "POST", {"env": "innodb", "database": "sakila"})
            self.assertEqual(c, 202, r)
            job = json.loads(r)
            job_id, filename = job["id"], job["filename"]
            deadline = time.monotonic() + 30.0
            while time.monotonic() < deadline:
                jc, jr = _http_req(self.base_url, f"/api/ops/jobs/{job_id}")
                self.assertEqual(jc, 200, jr)
                jdata = json.loads(jr)
                if jdata["status"] in ("succeeded", "failed"):
                    self.assertEqual(jdata["status"], "succeeded", jr)
                    break
                time.sleep(0.3)
            else:
                self.fail(f"Backup job {job_id} timed out")
        finally:
            if filename:
                dc, dr = _http_req(self.base_url, f"/api/ops/backups/{filename}", "DELETE")
                self.assertEqual(dc, 200, dr)


class TestWebUILivePostgres18E2E(unittest.TestCase):
    """Optional live E2E checks against a running postgres-18 container."""

    def test_postgres18_unified_webui_endpoints(self) -> None:
        mdb_bin = _find_mdb_bin()
        docker_bin = shutil.which("docker")
        pg_up = False
        if docker_bin:
            res = subprocess.run([docker_bin, "ps", "--format", "{{.Names}}"], capture_output=True, text=True, check=False)
            pg_up = res.returncode == 0 and "postgres-18" in res.stdout.splitlines()
        if mdb_bin is None or not pg_up:
            if os.environ.get("MDB_LIVE_PG18") == "1":
                self.fail("MDB_LIVE_PG18=1 requires bin/mdb(.exe) and running postgres-18 container")
            self.skipTest("postgres-18 not running (set MDB_LIVE_PG18=1 when running)")
        port = _free_port()
        proc = subprocess.Popen(
            [str(mdb_bin), "ui", "postgres18", "--port", str(port)],
            cwd=ROOT, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True,
        )
        base_url = f"http://127.0.0.1:{port}"
        try:
            deadline = time.monotonic() + 20.0
            while time.monotonic() < deadline:
                if proc.poll() is not None:
                    out, err = proc.communicate()
                    self.fail(f"mdb ui postgres18 exited ({proc.returncode}): {out}\n{err}")
                try:
                    c, _ = _http_req(base_url, "/api/status?env=postgres18", timeout=2.0)
                    if c == 200:
                        break
                except Exception:
                    pass
                time.sleep(0.25)
            else:
                self.fail("Timed out waiting for mdb ui postgres18")

            c, r = _http_req(base_url, "/api/status?env=postgres18")
            self.assertEqual(c, 200, r)
            self.assertEqual(json.loads(r).get("engine"), "postgres")

            c, r = _http_req(base_url, "/api/query", "POST", {"env": "postgres18", "target": "postgres-18", "sql": "SELECT version();"})
            self.assertEqual(c, 200, r)
            self.assertTrue(json.loads(r).get("ok"), r)

            c, r = _http_req(base_url, "/api/datasets?env=postgres18")
            self.assertEqual(c, 200, r)
            self.assertTrue(json.loads(r).get("supported"), r)

            c, r = _http_req(base_url, "/api/admin/processlist?env=postgres18")
            self.assertEqual(c, 200, r)
            self.assertIn("processes", json.loads(r))

            c, r = _http_req(base_url, "/api/admin/gr?env=postgres18")
            self.assertEqual(c, 200, r)
            self.assertFalse(json.loads(r).get("supported"))
        finally:
            if proc.poll() is None:
                proc.terminate()
                try:
                    proc.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    proc.kill()
                    proc.wait(timeout=5)
            for pipe in (proc.stdout, proc.stderr):
                if pipe is not None:
                    pipe.close()


class TestWebUILivePostgres19E2E(unittest.TestCase):
    """Optional live E2E checks against a running postgres-19 container."""

    def test_postgres19_unified_webui_endpoints(self) -> None:
        mdb_bin = _find_mdb_bin()
        docker_bin = shutil.which("docker")
        pg_up = False
        if docker_bin:
            res = subprocess.run([docker_bin, "ps", "--format", "{{.Names}}"], capture_output=True, text=True, check=False)
            pg_up = res.returncode == 0 and "postgres-19" in res.stdout.splitlines()
        if mdb_bin is None or not pg_up:
            if os.environ.get("MDB_LIVE_PG19") == "1":
                self.fail("MDB_LIVE_PG19=1 requires bin/mdb(.exe) and running postgres-19 container")
            self.skipTest("postgres-19 not running (set MDB_LIVE_PG19=1 when running)")
        port = _free_port()
        proc = subprocess.Popen(
            [str(mdb_bin), "ui", "postgres19", "--port", str(port)],
            cwd=ROOT, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True,
        )
        base_url = f"http://127.0.0.1:{port}"
        try:
            deadline = time.monotonic() + 20.0
            while time.monotonic() < deadline:
                if proc.poll() is not None:
                    out, err = proc.communicate()
                    self.fail(f"mdb ui postgres19 exited ({proc.returncode}): {out}\n{err}")
                try:
                    c, _ = _http_req(base_url, "/api/status?env=postgres19", timeout=2.0)
                    if c == 200:
                        break
                except Exception:
                    pass
                time.sleep(0.25)
            else:
                self.fail("Timed out waiting for mdb ui postgres19")

            c, r = _http_req(base_url, "/api/status?env=postgres19")
            self.assertEqual(c, 200, r)
            self.assertEqual(json.loads(r).get("engine"), "postgres")

            c, r = _http_req(base_url, "/api/query", "POST", {"env": "postgres19", "target": "postgres-19", "sql": "SELECT version();"})
            self.assertEqual(c, 200, r)
            self.assertTrue(json.loads(r).get("ok"), r)

            c, r = _http_req(base_url, "/api/datasets?env=postgres19")
            self.assertEqual(c, 200, r)
            self.assertTrue(json.loads(r).get("supported"), r)

            c, r = _http_req(base_url, "/api/admin/processlist?env=postgres19")
            self.assertEqual(c, 200, r)
            self.assertIn("processes", json.loads(r))

            c, r = _http_req(base_url, "/api/admin/gr?env=postgres19")
            self.assertEqual(c, 200, r)
            self.assertFalse(json.loads(r).get("supported"))
        finally:
            if proc.poll() is None:
                proc.terminate()
                try:
                    proc.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    proc.kill()
                    proc.wait(timeout=5)
            for pipe in (proc.stdout, proc.stderr):
                if pipe is not None:
                    pipe.close()


if __name__ == "__main__":
    unittest.main()
