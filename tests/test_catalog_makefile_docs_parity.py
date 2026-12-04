"""Parity checks across pkg/catalog, Makefile, EN/FR docs, and shortcut debt."""

from __future__ import annotations

import os
import re
import subprocess
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
CATALOG_GO = ROOT / "pkg" / "catalog" / "catalog.go"
MAKEFILE = ROOT / "Makefile"

MARKER_RE = re.compile(
    r"(?:#|//|/\*|--|<!--)\s?(?:short" + r"cut|pony" + r"tail):"
)
TRIGGER_TOKENS = ("upgrade", "v3.0", "use ", "IDEA-")
SKIP_DIRS = {".git", "backups", "bin", "site", "site_dist", "__pycache__", ".worktrees"}


def _parse_active_envs() -> list[dict[str, object]]:
    """Parse active Environment entries from pkg/catalog/catalog.go."""
    src = CATALOG_GO.read_text(encoding="utf-8")
    envs: list[dict[str, object]] = []
    for raw in src.splitlines():
        line = raw.strip()
        if line.startswith("withSetup("):
            line = line[len("withSetup(") :]
        if line.startswith("sEnv("):
            m = re.match(r'sEnv\("([^"]+)",\s*"([^"]+)",\s*"([^"]+)"\)', line)
            if m:
                envs.append({
                    "id": m.group(1),
                    "compose": ["docker-compose.yml"],
                    "setup": "",
                })
        elif line.startswith("cEnv("):
            m = re.match(
                r'cEnv\("([^"]+)",\s*"[^"]+",\s*"[^"]+",\s*"([^"]*)",\s*"[^"]+",\s*"([^"]*)"',
                line,
            )
            if m:
                eid, yml, setup = m.group(1), m.group(2), m.group(3)
                compose = [yml or f"docker-compose-{eid}.yml"]
                if setup and not setup.startswith("conf/"):
                    setup = f"scripts/{setup}"
                envs.append({"id": eid, "compose": compose, "setup": setup})
        elif line.startswith(("pgC(", "pgLab(")):
            m = re.match(
                r'(?:pgC|pgLab)\("([^"]+)",\s*"[^"]+",\s*"[^"]+",\s*"([^"]*)"',
                line,
            )
            if m:
                eid, setup = m.group(1), m.group(2)
                if setup and not setup.startswith("conf/"):
                    setup = f"scripts/{setup}"
                envs.append({
                    "id": eid,
                    "compose": [f"docker-compose-{eid}.yml"],
                    "setup": setup,
                })
    return envs


def _tracked_repo_files() -> list[Path]:
    """List tracked repository files via git, falling back to a pruned walk."""
    res = subprocess.run(
        ["git", "ls-files", "-z"],
        cwd=ROOT,
        capture_output=True,
        check=False,
    )
    if res.returncode == 0:
        paths = []
        for rel in res.stdout.decode("utf-8", errors="ignore").split("\0"):
            if rel:
                p = ROOT / rel
                if p.is_file():
                    paths.append(p)
        return paths
    out: list[Path] = []
    for cur, dirs, files in os.walk(ROOT):
        dirs[:] = [d for d in dirs if d not in SKIP_DIRS]
        for fname in files:
            out.append(Path(cur) / fname)
    return out


def _collect_docs_text(lang: str) -> str:
    """Concatenate EN or FR documentation files for environment coverage checks."""
    if lang == "en":
        files = [ROOT / "README.md"]
        docs_root = ROOT / "docs"
        if docs_root.is_dir():
            for p in docs_root.rglob("*.md"):
                rel = p.relative_to(docs_root).as_posix()
                if not rel.startswith(("01-tutoriels/", "02-guides-pratiques/", "03-reference-fr/", "04-explications/")) and p.name != "index_fr.md":
                    files.append(p)
    else:
        files = [ROOT / "README_fr.md"]
        docs_root = ROOT / "docs"
        if docs_root.is_dir():
            for p in docs_root.rglob("*.md"):
                rel = p.relative_to(docs_root).as_posix()
                if rel.startswith(("01-tutoriels/", "02-guides-pratiques/", "03-reference-fr/", "04-explications/")) or p.name == "index_fr.md":
                    files.append(p)
    return "\n".join(p.read_text(encoding="utf-8", errors="ignore") for p in files if p.is_file())


class TestCatalogMakefileDocsParity(unittest.TestCase):
    """Verify catalog, Makefile, documentation parity, and shortcut debt rules."""

    @classmethod
    def setUpClass(cls) -> None:
        cls.active_envs = _parse_active_envs()
        cls.makefile_text = MAKEFILE.read_text(encoding="utf-8")

    def test_active_catalog_count_is_32(self) -> None:
        self.assertEqual(len(self.active_envs), 32)

    def test_compose_files_exist(self) -> None:
        missing = []
        for env in self.active_envs:
            for rel in env["compose"]:
                if not (ROOT / rel).is_file():
                    missing.append(f"{env['id']}: {rel}")
        self.assertEqual(missing, [], f"Missing Compose files: {missing}")

    def test_setup_scripts_exist_and_strict(self) -> None:
        missing = []
        non_strict = []
        for env in self.active_envs:
            setup = str(env["setup"])
            if not setup:
                continue
            path = ROOT / setup
            if not path.is_file():
                missing.append(f"{env['id']}: {setup}")
                continue
            if "set -euo pipefail" not in path.read_text(encoding="utf-8"):
                non_strict.append(f"{env['id']}: {setup}")
        self.assertEqual(missing, [], f"Missing setup scripts: {missing}")
        self.assertEqual(non_strict, [], f"Setup scripts lacking set -euo pipefail: {non_strict}")

    def test_makefile_covers_all_active_envs(self) -> None:
        pg_stacks_match = re.search(r"^PG_STACKS\s*=\s*(.+)$", self.makefile_text, re.M)
        standalone_match = re.search(r"^STANDALONE_PROFILES\s*=\s*(.+)$", self.makefile_text, re.M)
        var_envs = set(pg_stacks_match.group(1).split() if pg_stacks_match else []) | set(standalone_match.group(1).split() if standalone_match else [])
        uncovered = []
        for env in self.active_envs:
            eid = str(env["id"])
            if eid in var_envs:
                continue
            pat = re.compile(rf"^(?:up-{re.escape(eid)}|{re.escape(eid)}-up|{re.escape(eid)})\s*:", re.M)
            if not pat.search(self.makefile_text) and f"./mdb up {eid}" not in self.makefile_text:
                uncovered.append(eid)
        self.assertEqual(uncovered, [], f"Envs missing Makefile target coverage: {uncovered}")

    def test_docs_en_and_fr_mention_all_active_envs(self) -> None:
        en_text = _collect_docs_text("en")
        fr_text = _collect_docs_text("fr")
        missing_en = [str(e["id"]) for e in self.active_envs if not re.search(rf"\b{re.escape(str(e['id']))}\b", en_text)]
        missing_fr = [str(e["id"]) for e in self.active_envs if not re.search(rf"\b{re.escape(str(e['id']))}\b", fr_text)]
        self.assertEqual(missing_en, [], f"Envs missing from EN docs: {missing_en}")
        self.assertEqual(missing_fr, [], f"Envs missing from FR docs: {missing_fr}")

    def test_shortcut_markers_have_upgrade_triggers(self) -> None:
        offenders: list[str] = []
        for path in _tracked_repo_files():
            if path.suffix.lower() in {".png", ".jpg", ".gif", ".ico", ".pdf", ".gz", ".zip"}:
                continue
            try:
                text = path.read_text(encoding="utf-8")
            except UnicodeDecodeError:
                continue
            for lineno, line in enumerate(text.splitlines(), 1):
                if MARKER_RE.search(line) and not any(tok in line for tok in TRIGGER_TOKENS):
                    rel = path.relative_to(ROOT).as_posix()
                    offenders.append(f"{rel}:{lineno}: {line.strip()}")
        self.assertEqual(
            offenders,
            [],
            "Shortcut markers missing upgrade trigger (upgrade / v3.0 / use  / IDEA-):\n" + "\n".join(offenders),
        )


if __name__ == "__main__":
    unittest.main()
