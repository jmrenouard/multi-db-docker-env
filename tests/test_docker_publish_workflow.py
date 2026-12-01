"""Unit tests for the SHA-pinned Docker Hub publish workflow and Dockerfile hardening."""

from __future__ import annotations

import pathlib
import re
import shlex
import shutil
import subprocess
import unittest

try:
    import yaml
except ImportError:  # stdlib fallback when PyYAML is absent
    yaml = None

ROOT = pathlib.Path(__file__).resolve().parents[1]
WF_PATH = ROOT / ".github" / "workflows" / "docker_publish.yml"
RELEASE_PATH = ROOT / ".github" / "workflows" / "release.yml"
SHA_PIN_RE = re.compile(r"^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+@[0-9a-f]{40}$")


def _load_wf() -> tuple[str, dict]:
    raw = WF_PATH.read_text(encoding="utf-8")
    parsed = yaml.safe_load(raw) if yaml is not None else {}
    return raw, parsed


def _step_by_id(parsed: dict, step_id: str) -> dict:
    return next(s for s in parsed["jobs"]["build-and-push"]["steps"] if s.get("id") == step_id)


def _step_by_uses(parsed: dict, prefix: str) -> dict:
    return next(s for s in parsed["jobs"]["build-and-push"]["steps"] if str(s.get("uses", "")).startswith(prefix))


def _run_bash_step(script: str, env_overrides: dict[str, str], cwd: pathlib.Path = ROOT) -> tuple[subprocess.CompletedProcess, dict[str, str]]:
    marker = "__GH_OUT_7d9f__"
    exports = "\n".join(f"export {k}={shlex.quote(v)}" for k, v in env_overrides.items())
    wrapped = (
        'out_file=$(mktemp)\n'
        'trap \'rm -f "$out_file"\' EXIT\n'
        'export GITHUB_OUTPUT="$out_file"\n'
        f"{exports}\n"
        "set +e\n"
        "(\n"
        f"{script}\n"
        ")\n"
        "rc=$?\n"
        f'printf "\\n{marker}\\n"\n'
        'cat "$out_file"\n'
        'exit "$rc"\n'
    )
    proc = subprocess.run(["bash", "-s"], input=wrapped.replace("\r\n", "\n").encode("utf-8"), cwd=cwd, capture_output=True)
    stdout_text = proc.stdout.decode("utf-8", errors="replace").replace("\r\n", "\n")
    stderr_text = proc.stderr.decode("utf-8", errors="replace")
    stdout, _, out_blob = stdout_text.partition(f"\n{marker}\n")
    outputs = dict(line.split("=", 1) for line in out_blob.splitlines() if "=" in line)
    return subprocess.CompletedProcess(proc.args, proc.returncode, stdout, stderr_text), outputs


class TestDockerPublishWorkflow(unittest.TestCase):
    def test_security_pinning_triggers_and_config(self) -> None:
        raw, parsed = _load_wf()
        self.assertRegex(raw, r"(?m)^permissions:\s*\n\s+contents:\s*read\b")
        self.assertRegex(raw, r"(?m)^concurrency:")
        uses = re.findall(r"(?m)^\s*(?:-\s*)?uses:\s*([^\s#]+)", raw)
        self.assertGreaterEqual(len(uses), 6)
        for u in uses:
            self.assertRegex(u, SHA_PIN_RE, f"Action must be pinned to 40-char SHA: {u}")
        self.assertNotIn("secrets.", "\n".join(re.findall(r"(?m)^\s*if:\s*(.+)$", raw)))
        for token in (
            "secrets.DOCKERHUB_USERNAME || secrets.DOCKER_USER_LOGIN",
            "secrets.DOCKERHUB_TOKEN || secrets.DOCKER_USER_PASSWORD",
            "linux/amd64,linux/arm64",
            "cache-from: type=gha",
            "cache-to: type=gha,mode=max",
            "org.opencontainers.image.source=https://github.com/jmrenouard/multi-db-docker-env",
            "org.opencontainers.image.version=",
            "org.opencontainers.image.revision=",
            "org.opencontainers.image.licenses=GPL-3.0-only",
        ):
            self.assertIn(token, raw)

        if yaml is None:
            return
        rl = yaml.safe_load(RELEASE_PATH.read_text(encoding="utf-8"))
        triggers = parsed.get("on") or parsed.get(True)
        self.assertEqual(parsed["name"], "Docker Publish")
        self.assertEqual(triggers["release"], {"types": ["published"]})
        self.assertEqual(triggers["workflow_run"], {"workflows": [rl["name"]], "types": ["completed"]})
        inputs = triggers["workflow_dispatch"]["inputs"]
        self.assertEqual((inputs["tag"]["default"], inputs["push_latest"]["default"], inputs["dry_run"]["default"]), ("", True, False))

        job = parsed["jobs"]["build-and-push"]
        self.assertIn("github.event.workflow_run.conclusion == 'success'", job["if"])
        self.assertIn("startsWith(github.event.workflow_run.head_branch, 'v')", job["if"])
        self.assertTrue(all("${{" not in s.get("run", "") for s in job["steps"]))
        self.assertIn("github.event.workflow_run.head_sha", _step_by_uses(parsed, "actions/checkout@")["with"]["ref"])
        desc = _step_by_uses(parsed, "peter-evans/dockerhub-description@")
        self.assertTrue(desc.get("continue-on-error"))
        self.assertLessEqual(len(desc["with"]["short-description"]), 100)
        self.assertEqual(desc["with"]["repository"], "jmrenouard/multi-db-docker-env")

    def test_preflight_credentials_and_dry_run_behavior(self) -> None:
        if yaml is None or not shutil.which("bash"):
            self.skipTest("PyYAML and bash required for live step script verification")
        _, parsed = _load_wf()
        script = _step_by_id(parsed, "creds")["run"]

        p, out = _run_bash_step(script, {"EVENT_NAME": "workflow_dispatch", "DRY_RUN": "true", "DOCKERHUB_USERNAME": "", "DOCKERHUB_TOKEN": ""})
        self.assertEqual((p.returncode, out.get("push")), (0, "false"))
        self.assertIn("::notice::", p.stdout)

        p, out = _run_bash_step(script, {"EVENT_NAME": "workflow_dispatch", "DRY_RUN": "false", "DOCKERHUB_USERNAME": "", "DOCKERHUB_TOKEN": ""})
        self.assertEqual((p.returncode, out.get("push")), (1, "false"))
        self.assertIn("::error::", p.stdout)
        self.assertIn("DOCKERHUB_USERNAME", p.stdout)
        self.assertIn("DOCKER_USER_LOGIN", p.stdout)

        p, out = _run_bash_step(script, {"EVENT_NAME": "workflow_run", "DRY_RUN": "", "DOCKERHUB_USERNAME": "", "DOCKERHUB_TOKEN": ""})
        self.assertEqual((p.returncode, out.get("push")), (0, "false"))
        self.assertIn("::warning::", p.stdout)

        p, out = _run_bash_step(script, {"EVENT_NAME": "release", "DRY_RUN": "", "DOCKERHUB_USERNAME": "jmrenouard", "DOCKERHUB_TOKEN": "tok"})
        self.assertEqual((p.returncode, out.get("push")), (0, "true"))

    def test_tag_resolution_and_prerelease_latest_guard(self) -> None:
        if yaml is None or not shutil.which("bash"):
            self.skipTest("PyYAML and bash required for live step script verification")
        _, parsed = _load_wf()
        script = _step_by_id(parsed, "meta")["run"]
        ver = (ROOT / "VERSION").read_text(encoding="utf-8").strip()
        img = "jmrenouard/multi-db-docker-env"
        base = {"EVENT_NAME": "", "INPUT_TAG": "", "PUSH_LATEST": "", "RELEASE_TAG": "", "RELEASE_PRERELEASE": "", "WORKFLOW_RUN_BRANCH": ""}

        cases = [
            ({**base, "EVENT_NAME": "workflow_dispatch", "PUSH_LATEST": "true"}, 0, f"{img}:{ver},{img}:v{ver},{img}:latest", "false"),
            ({**base, "EVENT_NAME": "workflow_dispatch", "INPUT_TAG": "2.7.0", "PUSH_LATEST": "false"}, 0, f"{img}:2.7.0,{img}:v2.7.0", "false"),
            ({**base, "EVENT_NAME": "workflow_dispatch", "INPUT_TAG": "v2.7.0-rc.1", "PUSH_LATEST": "true"}, 0, f"{img}:2.7.0-rc.1,{img}:v2.7.0-rc.1", "true"),
            ({**base, "EVENT_NAME": "release", "RELEASE_TAG": "v2.7.0", "RELEASE_PRERELEASE": "true"}, 0, f"{img}:2.7.0,{img}:v2.7.0", "true"),
            ({**base, "EVENT_NAME": "workflow_run", "WORKFLOW_RUN_BRANCH": "v2.7.0"}, 0, f"{img}:2.7.0,{img}:v2.7.0,{img}:latest", "false"),
            ({**base, "EVENT_NAME": "workflow_run", "WORKFLOW_RUN_BRANCH": "v2.7.0-beta.1"}, 0, f"{img}:2.7.0-beta.1,{img}:v2.7.0-beta.1", "true"),
            ({**base, "EVENT_NAME": "workflow_dispatch", "INPUT_TAG": "bad tag!"}, 1, None, None),
        ]
        for env_map, rc, want_tags, want_pre in cases:
            with self.subTest(event=env_map["EVENT_NAME"], tag=env_map["INPUT_TAG"] or env_map["RELEASE_TAG"] or env_map["WORKFLOW_RUN_BRANCH"]):
                p, out = _run_bash_step(script, env_map)
                self.assertEqual(p.returncode, rc, p.stdout + p.stderr)
                if rc == 0:
                    self.assertEqual(out.get("tags"), want_tags)
                    self.assertEqual(out.get("prerelease"), want_pre)

    def test_overview_preparation_respects_byte_limit(self) -> None:
        if yaml is None or not shutil.which("bash"):
            self.skipTest("PyYAML and bash required for live step script verification")
        _, parsed = _load_wf()
        step = next(s for s in parsed["jobs"]["build-and-push"]["steps"] if "25,000-byte" in s.get("name", ""))
        check_script = step["run"] + '\ncat /tmp/dockerhub_readme.md\nrm -f /tmp/dockerhub_readme.md\n'
        p, _ = _run_bash_step(check_script, {})
        self.assertEqual(p.returncode, 0, p.stderr)
        raw_bytes = p.stdout.encode("utf-8")
        self.assertGreater(len(raw_bytes), 1000)
        self.assertLessEqual(len(raw_bytes), 18500)
        fences = sum(1 for ln in p.stdout.splitlines() if ln.lstrip().startswith("```"))
        self.assertEqual(fences % 2, 0, "Truncated Docker Hub overview has unclosed code fence")

    def test_dockerfile_and_dockerignore_hardening(self) -> None:
        df = (ROOT / "Dockerfile").read_text(encoding="utf-8")
        self.assertIn("FROM mariadb:11.8", df)
        self.assertIn("rm -f /etc/ssh/ssh_host_*_key /etc/ssh/ssh_host_*_key.pub", df)
        self.assertIn("HEALTHCHECK", df)
        self.assertIn("org.opencontainers.image.source=", df)
        di = (ROOT / ".dockerignore").read_text(encoding="utf-8")
        for pat in (".env*", "*.kdbx", "*.keyx", "ssl/", "certs/", "backups/", "dist/"):
            self.assertIn(pat, di)


if __name__ == "__main__":
    unittest.main()
