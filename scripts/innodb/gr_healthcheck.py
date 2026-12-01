#!/usr/bin/env python3
"""Layer-7 HTTP healthcheck responder for MySQL Group Replication and HAProxy.

Runs with Python 3 stdlib only (using the python3 binary bundled with mysqlsh
inside official mysql:8.4 / mysql:9.7 images) and queries allowlisted cluster
members over TLS via the mysql CLI to report exact RW and RO eligibility.
"""

from __future__ import annotations

import os
import re
import signal
import subprocess
import sys
import threading
import time
from dataclasses import dataclass
from http import HTTPStatus
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from typing import Callable

VALID_NODE_RE = re.compile(r"^[A-Za-z0-9_.-]{1,64}$")
ROUTE_RE = re.compile(r"^/(rw|ro)/([A-Za-z0-9_.-]{1,64})$")

# Single-query GR telemetry that succeeds even before the GR plugin is installed.
GR_PROBE_SQL = (
    "SELECT "
    "IFNULL((SELECT MEMBER_STATE FROM performance_schema.replication_group_members "
    "WHERE MEMBER_ID=@@server_uuid LIMIT 1), 'OFFLINE'), "
    "IFNULL((SELECT MEMBER_ROLE FROM performance_schema.replication_group_members "
    "WHERE MEMBER_ID=@@server_uuid LIMIT 1), ''), "
    "@@read_only, "
    "@@super_read_only, "
    "IFNULL((SELECT VARIABLE_VALUE FROM performance_schema.global_variables "
    "WHERE VARIABLE_NAME='group_replication_single_primary_mode' LIMIT 1), 'ON');"
)


@dataclass(frozen=True)
class ProbeResult:
    """Group Replication state snapshot for one MySQL member."""

    ok: bool
    member_state: str = "UNREACHABLE"
    member_role: str = ""
    read_only: bool = True
    super_read_only: bool = True
    single_primary_mode: bool = True
    error: str = ""


@dataclass(frozen=True)
class HealthcheckConfig:
    """Runtime settings for the GR HTTP healthcheck responder."""

    nodes: tuple[str, ...]
    user: str = "root"
    password: str = "rootpass"
    mysql_port: int = 3306
    listen_host: str = "0.0.0.0"
    listen_port: int = 9200
    ssl_ca: str = "/etc/mysql/ssl/ca-cert.pem"
    connect_timeout: int = 2
    query_timeout: float = 3.0
    cache_ttl: float = 1.0
    mysql_bin: str = "mysql"


def parse_bool(raw: str) -> bool:
    """Parse MySQL boolean representations (1/0, ON/OFF, TRUE/FALSE)."""
    return raw.strip().upper() in {"1", "ON", "TRUE", "YES"}


def redact_secret(text: str, secret: str) -> str:
    """Strip password occurrences from error text before returning or logging."""
    if not secret or not text:
        return text
    return text.replace(secret, "[REDACTED]")


def parse_probe_output(raw: str) -> ProbeResult:
    """Parse tab-separated mysql -N -B output from GR_PROBE_SQL."""
    lines = [line.strip() for line in raw.replace("\r\n", "\n").split("\n") if line.strip()]
    if not lines:
        return ProbeResult(ok=False, error="empty probe output")
    cols = lines[-1].split("\t")
    if len(cols) < 5:
        return ProbeResult(ok=False, error=f"unexpected probe columns ({len(cols)})")
    return ProbeResult(
        ok=True,
        member_state=cols[0].strip().upper() or "OFFLINE",
        member_role=cols[1].strip().upper(),
        read_only=parse_bool(cols[2]),
        super_read_only=parse_bool(cols[3]),
        single_primary_mode=parse_bool(cols[4]),
    )


def evaluate_probe(mode: str, probe: ProbeResult) -> tuple[bool, str]:
    """Return (ready, reason) for 'rw' or 'ro' HAProxy backend checks."""
    if not probe.ok:
        return False, f"probe_error={probe.error or 'unreachable'}"
    detail = (
        f"state={probe.member_state} role={probe.member_role or 'NONE'} "
        f"ro={int(probe.read_only)} sro={int(probe.super_read_only)} "
        f"spm={'ON' if probe.single_primary_mode else 'OFF'}"
    )
    if mode == "rw":
        ready = (
            probe.member_state == "ONLINE"
            and probe.member_role == "PRIMARY"
            and not probe.read_only
            and not probe.super_read_only
        )
        return ready, detail
    if mode == "ro":
        ready = probe.member_state == "ONLINE" and (
            probe.member_role == "SECONDARY" or not probe.single_primary_mode
        )
        return ready, detail
    return False, f"unsupported_mode={mode}"


def build_mysql_cmd(cfg: HealthcheckConfig, node: str) -> list[str]:
    """Construct the mysql CLI invocation with strict TLS and connect timeout."""
    cmd = [
        cfg.mysql_bin,
        f"--host={node}",
        f"--port={cfg.mysql_port}",
        f"--user={cfg.user}",
        f"--connect-timeout={cfg.connect_timeout}",
    ]
    if cfg.ssl_ca and os.path.isfile(cfg.ssl_ca) and os.access(cfg.ssl_ca, os.R_OK):
        cmd.extend(["--ssl-mode=VERIFY_CA", f"--ssl-ca={cfg.ssl_ca}"])
    else:
        cmd.append("--ssl-mode=REQUIRED")
    cmd.extend(["-N", "-B", "-e", GR_PROBE_SQL])
    return cmd


def probe_mysql_node(cfg: HealthcheckConfig, node: str) -> ProbeResult:
    """Query a single MySQL node via subprocess without exposing passwords in argv."""
    env = os.environ.copy()
    env["MYSQL_PWD"] = cfg.password
    try:
        proc = subprocess.run(
            build_mysql_cmd(cfg, node),
            env=env,
            stdin=subprocess.DEVNULL,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            text=True,
            timeout=cfg.query_timeout,
            check=False,
        )
    except subprocess.TimeoutExpired:
        return ProbeResult(ok=False, error="mysql probe timed out")
    except OSError as exc:
        return ProbeResult(ok=False, error=redact_secret(str(exc), cfg.password))

    if proc.returncode != 0:
        err = (proc.stderr or proc.stdout or f"exit {proc.returncode}").strip().splitlines()
        msg = redact_secret(err[-1] if err else f"exit {proc.returncode}", cfg.password)
        return ProbeResult(ok=False, error=msg[:160])
    return parse_probe_output(proc.stdout)


class NodeProbeCache:
    """Thread-safe per-node probe cache coalescing concurrent /rw and /ro checks."""

    def __init__(
        self,
        cfg: HealthcheckConfig,
        prober: Callable[[HealthcheckConfig, str], ProbeResult] = probe_mysql_node,
        clock: Callable[[], float] = time.monotonic,
    ) -> None:
        self._cfg = cfg
        self._allowed = frozenset(n for n in cfg.nodes if VALID_NODE_RE.match(n))
        self._prober = prober
        self._clock = clock
        self._locks = {node: threading.Lock() for node in self._allowed}
        self._cache: dict[str, tuple[float, ProbeResult]] = {}

    def is_allowed(self, node: str) -> bool:
        return node in self._allowed

    def probe(self, node: str) -> ProbeResult:
        lock = self._locks[node]
        with lock:
            if self._cfg.cache_ttl > 0:
                cached = self._cache.get(node)
                if cached is not None and (self._clock() - cached[0]) < self._cfg.cache_ttl:
                    return cached[1]
            result = self._prober(self._cfg, node)
            if self._cfg.cache_ttl > 0:
                self._cache[node] = (self._clock(), result)
            return result


def make_handler(cache: NodeProbeCache) -> type[BaseHTTPRequestHandler]:
    """Bind a NodeProbeCache to an HTTP/1.1 request handler class."""

    class GRHealthcheckHandler(BaseHTTPRequestHandler):
        protocol_version = "HTTP/1.1"
        timeout = 5

        def _respond(self, status: HTTPStatus, body: str, head_only: bool) -> None:
            payload = body.encode("utf-8")
            self.send_response(status)
            self.send_header("Content-Type", "text/plain; charset=utf-8")
            self.send_header("Content-Length", str(len(payload)))
            self.send_header("Cache-Control", "no-store")
            self.send_header("Connection", "close")
            self.end_headers()
            if not head_only:
                self.wfile.write(payload)

        def _handle(self, head_only: bool) -> None:
            path = self.path.split("?", 1)[0]
            if path == "/health":
                self._respond(HTTPStatus.OK, "ok\n", head_only)
                return
            match = ROUTE_RE.match(path)
            if not match:
                self._respond(HTTPStatus.NOT_FOUND, "not found\n", head_only)
                return
            mode, node = match.group(1), match.group(2)
            if not cache.is_allowed(node):
                self._respond(HTTPStatus.NOT_FOUND, f"unknown node: {node}\n", head_only)
                return
            probe = cache.probe(node)
            ready, detail = evaluate_probe(mode, probe)
            status = HTTPStatus.OK if ready else HTTPStatus.SERVICE_UNAVAILABLE
            state_lbl = "up" if ready else "down"
            self._respond(status, f"{mode} {state_lbl}: node={node} {detail}\n", head_only)

        def do_GET(self) -> None:  # noqa: N802
            self._handle(head_only=False)

        def do_HEAD(self) -> None:  # noqa: N802
            self._handle(head_only=True)

        def _method_not_allowed(self) -> None:
            self._respond(HTTPStatus.METHOD_NOT_ALLOWED, "method not allowed\n", False)

        do_POST = do_PUT = do_DELETE = do_PATCH = _method_not_allowed

        def log_message(self, format: str, *args: object) -> None:  # noqa: A002
            # Silence routine per-probe access logs to keep container logs bounded.
            return

    return GRHealthcheckHandler


class GRHealthcheckServer(ThreadingHTTPServer):
    daemon_threads = True
    allow_reuse_address = True


def _clamp_float(raw: str, default: float, low: float, high: float) -> float:
    try:
        return max(low, min(high, float(raw)))
    except (TypeError, ValueError):
        return default


def _clamp_int(raw: str, default: int, low: int, high: int) -> int:
    try:
        return max(low, min(high, int(raw)))
    except (TypeError, ValueError):
        return default


def load_config_from_env(environ: dict[str, str] | None = None) -> HealthcheckConfig:
    """Build HealthcheckConfig from environment variables with safe bounds."""
    env = os.environ if environ is None else environ
    raw_nodes = env.get("GR_NODES", "")
    nodes = tuple(n.strip() for n in raw_nodes.split(",") if VALID_NODE_RE.match(n.strip()))
    password = env.get("DB_ROOT_PASSWORD") or env.get("MYSQL_ROOT_PASSWORD") or "rootpass"
    return HealthcheckConfig(
        nodes=nodes,
        user=env.get("GR_USER", "root").strip() or "root",
        password=password,
        mysql_port=_clamp_int(env.get("GR_MYSQL_PORT", "3306"), 3306, 1, 65535),
        listen_host=env.get("GR_LISTEN_HOST", "0.0.0.0").strip() or "0.0.0.0",
        listen_port=_clamp_int(env.get("GR_PORT", "9200"), 9200, 1, 65535),
        ssl_ca=env.get("GR_SSL_CA", "/etc/mysql/ssl/ca-cert.pem").strip(),
        connect_timeout=_clamp_int(env.get("GR_CONNECT_TIMEOUT", "2"), 2, 1, 5),
        query_timeout=_clamp_float(env.get("GR_QUERY_TIMEOUT", "3.0"), 3.0, 1.0, 10.0),
        cache_ttl=_clamp_float(env.get("GR_CACHE_TTL", "1.0"), 1.0, 0.0, 5.0),
        mysql_bin=env.get("GR_MYSQL_BIN", "mysql").strip() or "mysql",
    )


def main() -> int:
    cfg = load_config_from_env()
    if not cfg.nodes:
        print("gr_healthcheck: GR_NODES must list at least one allowlisted node", file=sys.stderr, flush=True)
        return 2
    cache = NodeProbeCache(cfg)
    server = GRHealthcheckServer((cfg.listen_host, cfg.listen_port), make_handler(cache))

    def _stop(_signum: int, _frame: object) -> None:
        threading.Thread(target=server.shutdown, daemon=True).start()

    signal.signal(signal.SIGTERM, _stop)
    signal.signal(signal.SIGINT, _stop)
    print(
        f"gr_healthcheck: listening on {cfg.listen_host}:{cfg.listen_port} "
        f"for nodes={','.join(cfg.nodes)} (cache_ttl={cfg.cache_ttl}s)",
        file=sys.stderr,
        flush=True,
    )
    try:
        server.serve_forever(poll_interval=0.2)
    finally:
        server.server_close()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
