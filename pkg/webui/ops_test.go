package webui

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
)

type opsMockRunner struct {
	fn func(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, []byte, int, error)
}

func (m *opsMockRunner) Run(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, []byte, int, error) {
	if m.fn != nil {
		return m.fn(ctx, stdin, name, args...)
	}
	return nil, nil, 0, nil
}

func newOpsTestServer(t *testing.T, r Runner) *Server {
	t.Helper()
	origDir := opsBackupDir
	opsBackupDir = filepath.Join(t.TempDir(), "backups")
	t.Cleanup(func() { opsBackupDir = origDir })
	return NewServer(Config{Env: "innodb", Password: "secret-lab-password", Runner: r})
}

func opsDoReq(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestOpsBackupsListDeleteAndPathSecurity(t *testing.T) {
	srv := newOpsTestServer(t, &opsMockRunner{})
	h := srv.Handler()

	// Missing backup directory returns an empty list without creating the directory.
	rec := opsDoReq(t, h, http.MethodGet, "/api/ops/backups", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on missing dir, got %d: %s", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(opsBackupDir); !os.IsNotExist(err) {
		t.Fatalf("GET /api/ops/backups must not auto-create directory")
	}

	if err := os.MkdirAll(filepath.Join(opsBackupDir, "subdir"), 0755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"innodb_20261201_140000.sql":    "-- sql\n",
		"mongo_20261201_140500.archive": "arc",
		".tmp-backup-123":               "ignore",
		"notes.txt":                     "ignore",
	} {
		if err := os.WriteFile(filepath.Join(opsBackupDir, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	rec = opsDoReq(t, h, http.MethodGet, "/api/ops/backups", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var listResp struct {
		Backups []OpsBackupFile `json:"backups"`
		Jobs    []OpsJob        `json:"jobs"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatal(err)
	}
	if len(listResp.Backups) != 2 {
		t.Fatalf("expected 2 valid backups (ignoring subdir/tmp/txt), got %+v", listResp.Backups)
	}

	// Reject path traversal and bad extensions on delete.
	for _, bad := range []string{"../etc/passwd.sql", `a\b.sql`, "a..b.sql", "bad.txt", ".hidden.sql"} {
		rec = opsDoReq(t, h, http.MethodPost, "/api/ops/backups/delete", map[string]any{"filename": bad, "confirm": true})
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for %q, got %d", bad, rec.Code)
		}
	}
	// Require confirm:true on POST delete.
	rec = opsDoReq(t, h, http.MethodPost, "/api/ops/backups/delete", map[string]any{"filename": "innodb_20261201_140000.sql"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 without confirm, got %d", rec.Code)
	}
	// Delete via REST DELETE and POST delete.
	rec = opsDoReq(t, h, http.MethodDelete, "/api/ops/backups/innodb_20261201_140000.sql", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on DELETE, got %d: %s", rec.Code, rec.Body.String())
	}
	rec = opsDoReq(t, h, http.MethodPost, "/api/ops/backups/delete", map[string]any{"filename": "mongo_20261201_140500.archive", "confirm": true})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on POST delete, got %d: %s", rec.Code, rec.Body.String())
	}
	// Unknown job returns 404.
	rec = opsDoReq(t, h, http.MethodGet, "/api/ops/jobs/ops-999", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown job, got %d", rec.Code)
	}

	// Retry delete succeeds on attempt 3 after 2 transient errors.
	retryFile := "innodb_20261201_141000.sql"
	if err := os.WriteFile(filepath.Join(opsBackupDir, retryFile), []byte("-- retry\n"), 0644); err != nil {
		t.Fatal(err)
	}
	origRemove := opsRemove
	t.Cleanup(func() { opsRemove = origRemove })
	attempts := 0
	opsRemove = func(p string) error {
		attempts++
		if attempts < 3 {
			return errors.New("transient windows lock")
		}
		return origRemove(p)
	}
	rec = opsDoReq(t, h, http.MethodDelete, "/api/ops/backups/"+retryFile, nil)
	if rec.Code != http.StatusOK || attempts != 3 {
		t.Fatalf("expected 200 on retry 3, got %d (attempts=%d): %s", rec.Code, attempts, rec.Body.String())
	}
}

func opsWaitJob(t *testing.T, h http.Handler, id string) OpsJob {
	t.Helper()
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		rec := opsDoReq(t, h, http.MethodGet, "/api/ops/jobs/"+id, nil)
		var j OpsJob
		if rec.Code == http.StatusOK && json.Unmarshal(rec.Body.Bytes(), &j) == nil && j.Status != "running" {
			return j
		}
	}
	t.Fatalf("job %s timed out", id)
	return OpsJob{}
}

func opsPSRunner(psOut string) Runner {
	return &opsMockRunner{fn: func(_ context.Context, _ []byte, name string, args ...string) ([]byte, []byte, int, error) {
		if name == "docker" && len(args) > 0 && args[0] == "ps" {
			return []byte(psOut), nil, 0, nil
		}
		return nil, nil, 0, nil
	}}
}

func TestOpsBackupCreateAllEnginesAndRedaction(t *testing.T) {
	psOut := "mysql_node1\tmysql:8.4\tUp\t\tmysql_node1\tdocker-compose-innodb-cluster.yml\n" +
		"galera_01\tmariadb:11.8\tUp\t\tgalera_01\tdocker-compose-galera.yml\n" +
		"node1\tpatroni\tUp\t\tnode1\tdocker-compose-patroni.yml\n" +
		"mongo1\tmongo:7.0\tUp\t\tmongo1\tdocker-compose-mongo-rs.yml\n" +
		"yb_node1\tyugabyte\tUp\t\tyb_node1\tdocker-compose-yugabyte.yml\n" +
		"crdb_node1\tcockroach\tUp\t\tcrdb_node1\tdocker-compose-cockroach.yml"
	srv := newOpsTestServer(t, opsPSRunner(psOut))
	origStream := opsStreamExec
	t.Cleanup(func() { opsStreamExec = origStream })

	var lastCmd, crdbStdin string
	opsStreamExec = func(_ context.Context, stdin io.Reader, stdout io.Writer, _ string, args ...string) ([]byte, int, error) {
		for _, a := range args {
			if strings.Contains(a, ";") {
				t.Errorf("CLI arg must not contain semicolon: %q", a)
			}
		}
		lastCmd = strings.Join(args, " ")
		if strings.Contains(lastCmd, "mariadb-dump") {
			return []byte("mariadb-dump: not found"), 127, errors.New("exit 127")
		}
		if strings.Contains(lastCmd, "cockroach") && stdin != nil {
			b, _ := io.ReadAll(stdin)
			crdbStdin = string(b)
		}
		_, _ = io.WriteString(stdout, "-- mock backup payload\n")
		return nil, 0, nil
	}
	h := srv.Handler()

	// Validate error cases: EOL env, unsafe db name, stopped env.
	for _, tc := range []struct {
		env, db string
		code    int
	}{{"", "", 400}, {"mysql57", "", 400}, {"innodb", "bad;db", 400}, {"citus", "", 409}} {
		if rec := opsDoReq(t, h, http.MethodPost, "/api/ops/backups/create", map[string]any{"env": tc.env, "database": tc.db}); rec.Code != tc.code {
			t.Fatalf("env=%s db=%s: want %d got %d", tc.env, tc.db, tc.code, rec.Code)
		}
	}

	for _, tc := range []struct{ env, db, wantArg, wantExt string }{
		{"innodb", "sakila", "--set-gtid-purged=OFF", ".sql"},
		{"galera", "", "mysqldump", ".sql"},
		{"patroni", "appdb", "pg_dump", ".sql"},
		{"mongo", "", "--archive", ".archive"},
		{"yugabyte", "", "/home/yugabyte/bin/ysql_dump", ".sql"},
		{"cockroach", "", "/cockroach/cockroach", ".sql"},
	} {
		rec := opsDoReq(t, h, http.MethodPost, "/api/ops/backups/create", map[string]any{"env": tc.env, "database": tc.db})
		if rec.Code != http.StatusAccepted {
			t.Fatalf("env %s: want 202 got %d: %s", tc.env, rec.Code, rec.Body.String())
		}
		var created OpsJob
		_ = json.Unmarshal(rec.Body.Bytes(), &created)
		done := opsWaitJob(t, h, created.ID)
		if done.Status != "succeeded" || !strings.HasSuffix(done.Filename, tc.wantExt) || done.SizeBytes == 0 || !strings.Contains(lastCmd, tc.wantArg) {
			t.Fatalf("env %s: job=%+v cmd=%q", tc.env, done, lastCmd)
		}
		if tc.env == "cockroach" {
			const n = "CockroachDB SQL schema export; full cluster dump requires BACKUP INTO 'nodelocal://1/...'"
			if b, err := os.ReadFile(filepath.Join(opsBackupDir, done.Filename)); err != nil || !strings.Contains(string(b), "-- "+n) || !strings.Contains(strings.Join(done.Logs, "\n"), n) {
				t.Fatalf("crdb note: %v %v", err, done.Logs)
			}
		}
	}
	if !strings.Contains(crdbStdin, "SHOW CREATE ALL TABLES;") {
		t.Fatalf("expected CockroachDB SQL on stdin, got %q", crdbStdin)
	}

	// Verify password redaction on dump failure.
	opsStreamExec = func(_ context.Context, _ io.Reader, _ io.Writer, _ string, _ ...string) ([]byte, int, error) {
		return []byte("denied for secret-lab-password"), 1, errors.New("exit 1")
	}
	var fc OpsJob
	_ = json.Unmarshal(opsDoReq(t, h, http.MethodPost, "/api/ops/backups/create", map[string]any{"env": "innodb"}).Body.Bytes(), &fc)
	if f := opsWaitJob(t, h, fc.ID); f.Status != "failed" || strings.Contains(f.Error, "secret-lab-password") || !strings.Contains(f.Error, "[REDACTED]") {
		t.Fatalf("expected redacted failure, got %+v", f)
	}
}

func TestOpsBackupRestorePrimaryGzipAndGuards(t *testing.T) {
	psOut := "mysql_node1\tmysql:8.4\tUp\t\tmysql_node1\tdocker-compose-innodb-cluster.yml\n" +
		"mysql_node2\tmysql:8.4\tUp\t\tmysql_node2\tdocker-compose-innodb-cluster.yml\n" +
		"galera_01\tmariadb:11.8\tUp\t\tgalera_01\tdocker-compose-galera.yml\n" +
		"mongo1\tmongo:7.0\tUp\t\tmongo1\tdocker-compose-mongo-rs.yml"
	srv := newOpsTestServer(t, &opsMockRunner{fn: func(_ context.Context, stdin []byte, name string, args ...string) ([]byte, []byte, int, error) {
		if name == "docker" && len(args) > 0 && args[0] == "ps" {
			return []byte(psOut), nil, 0, nil
		}
		joined := strings.Join(args, " ")
		if strings.Contains(string(stdin), "@@read_only") {
			if strings.Contains(joined, "mysql_node2") {
				return []byte("@@read_only\n0\n"), nil, 0, nil
			}
			return []byte("@@read_only\n1\n"), nil, 0, nil
		}
		return nil, nil, 0, nil
	}})
	origStream := opsStreamExec
	t.Cleanup(func() { opsStreamExec = origStream })

	if err := os.MkdirAll(opsBackupDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(opsBackupDir, "innodb_20261201_140000.sql"), []byte("CREATE TABLE t(id INT);\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(opsBackupDir, "mongo_20261201_140000.archive"), []byte("bson-archive"), 0644); err != nil {
		t.Fatal(err)
	}
	var gzBuf bytes.Buffer
	gw := gzip.NewWriter(&gzBuf)
	_, _ = gw.Write([]byte("SELECT 42;\n"))
	_ = gw.Close()
	if err := os.WriteFile(filepath.Join(opsBackupDir, "galera_20261201_140000.sql.gz"), gzBuf.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}

	var gotCmd, gotStdin string
	opsStreamExec = func(_ context.Context, stdin io.Reader, stdout io.Writer, _ string, args ...string) ([]byte, int, error) {
		gotCmd = strings.Join(args, " ")
		if strings.Contains(gotCmd, " mariadb ") {
			return []byte("mariadb: not found"), 127, errors.New("exit 127")
		}
		b, _ := io.ReadAll(stdin)
		gotStdin = string(b)
		_, _ = io.WriteString(stdout, "OK\n")
		return nil, 0, nil
	}
	h := srv.Handler()

	// Guard checks: missing confirm, traversal, missing file, archive/engine mismatch.
	for _, tc := range []struct {
		body map[string]any
		code int
	}{
		{map[string]any{"env": "", "filename": "innodb_20261201_140000.sql", "confirm": true}, 400},
		{map[string]any{"env": "innodb", "filename": "innodb_20261201_140000.sql"}, 400},
		{map[string]any{"env": "innodb", "filename": "../x.sql", "confirm": true}, 400},
		{map[string]any{"env": "innodb", "filename": "missing_20261201_140000.sql", "confirm": true}, 404},
		{map[string]any{"env": "innodb", "filename": "mongo_20261201_140000.archive", "confirm": true}, 400},
		{map[string]any{"env": "mongo", "filename": "innodb_20261201_140000.sql", "confirm": true}, 400},
		{map[string]any{"env": "cockroach", "filename": "mongo_20261201_140000.archive", "confirm": true}, 400},
	} {
		if rec := opsDoReq(t, h, http.MethodPost, "/api/ops/backups/restore", tc.body); rec.Code != tc.code {
			t.Fatalf("guard %v: want %d got %d", tc.body, tc.code, rec.Code)
		}
	}

	// InnoDB restore routes to live primary mysql_node2.
	rec := opsDoReq(t, h, http.MethodPost, "/api/ops/backups/restore", map[string]any{"env": "innodb", "filename": "innodb_20261201_140000.sql", "confirm": true})
	var j OpsJob
	_ = json.Unmarshal(rec.Body.Bytes(), &j)
	if done := opsWaitJob(t, h, j.ID); done.Status != "succeeded" || done.Container != "mysql_node2" || !strings.Contains(gotStdin, "CREATE TABLE t") {
		t.Fatalf("innodb restore failed: job=%+v stdin=%q", done, gotStdin)
	}

	// Gzipped SQL restore decompresses cleanly and falls back from mariadb to mysql.
	rec = opsDoReq(t, h, http.MethodPost, "/api/ops/backups/restore", map[string]any{"env": "galera", "filename": "galera_20261201_140000.sql.gz", "confirm": true})
	_ = json.Unmarshal(rec.Body.Bytes(), &j)
	if done := opsWaitJob(t, h, j.ID); done.Status != "succeeded" || !strings.Contains(gotCmd, "mysql -uroot") || gotStdin != "SELECT 42;\n" {
		t.Fatalf("gzip restore failed: job=%+v cmd=%q stdin=%q", done, gotCmd, gotStdin)
	}

	// MongoDB restore pipes .archive into mongorestore --archive --drop.
	rec = opsDoReq(t, h, http.MethodPost, "/api/ops/backups/restore", map[string]any{"env": "mongo", "filename": "mongo_20261201_140000.archive", "confirm": true})
	_ = json.Unmarshal(rec.Body.Bytes(), &j)
	if done := opsWaitJob(t, h, j.ID); done.Status != "succeeded" || !strings.Contains(gotCmd, "mongorestore") || gotStdin != "bson-archive" {
		t.Fatalf("mongo restore failed: job=%+v cmd=%q stdin=%q", done, gotCmd, gotStdin)
	}
}

func TestOpsTopologySpecsAndPortParser(t *testing.T) {
	ports := opsParsePublishedPorts("0.0.0.0:6446->6446/tcp, [::]:6446->6446/tcp, 127.0.0.1:8405->8404/tcp, 33060/tcp")
	if ports[6446] != 6446 || ports[8404] != 8405 || ports[33060] != 0 {
		t.Fatalf("unexpected parsed ports: %+v", ports)
	}
	e97, _ := catalog.DefaultCatalog().Lookup("innodb97")
	e84, _ := catalog.DefaultCatalog().Lookup("innodb")
	if !envMatchesNodeOrProxy(e97, "mysql97_node2", "") || envMatchesNodeOrProxy(e84, "mysql97_node2", "") {
		t.Fatalf("innodb97 container matching failed")
	}
	if pods := NewServer(Config{Env: "innodb", Runner: opsPSRunner("gr_healthcheck_innodb\thc\tUp\t\tgr_healthcheck_innodb\tdocker-compose-innodb-cluster.yml\nhaproxy_innodb\thaproxy\tUp\t\thaproxy_innodb\tdocker-compose-innodb-cluster.yml\nmysql_node1\tmysql:8.4\tUp\t\tmysql_node1\tdocker-compose-innodb-cluster.yml")}).opsEnvPods(context.Background(), e84); len(pods) != 1 || pods[0].Name != "mysql_node1" {
		t.Fatalf("opsEnvPods must exclude proxy/sidecar: %+v", pods)
	}
	if m := matchEnvContainers(catalog.Environment{Category: catalog.CategoryCluster, Nodes: []catalog.NodeSpec{{ID: "c1", Container: "c1"}}, Proxies: []catalog.ProxySpec{{Container: "px1"}}}, []catContainer{{Name: "c1", Kind: "node"}, {Name: "px1", Kind: "proxy"}, {Name: "other", Kind: "node"}}); len(m) != 2 || m[0].Name != "c1" || m[1].Name != "px1" {
		t.Fatalf("custom matchEnvContainers: %+v", m)
	}
	envs := opsCatalogEnvs()
	wantEnvs := catalog.DefaultCatalog().Filter("", "", true, false)
	if len(envs) != 32 || len(envs) != len(wantEnvs) {
		t.Fatalf("expected 32 active catalog solutions matching pkg/catalog, got %d vs %d", len(envs), len(wantEnvs))
	}
	hasInnoDB97 := false
	for i, e := range envs {
		if e.ID != wantEnvs[i].ID {
			t.Fatalf("catalog parity mismatch at %d: got %s want %s", i, e.ID, wantEnvs[i].ID)
		}
		if e.ID == "innodb97" {
			hasInnoDB97 = true
		}
		if len(e.Nodes) == 0 {
			t.Fatalf("env %s missing catalog Nodes", e.ID)
		}
	}
	if !hasInnoDB97 {
		t.Fatal("expected innodb97 in active catalog solutions")
	}
}

func TestOpsClientAccessProxyAndPods(t *testing.T) {
	psOut := "mysql_node1\tmysql:8.4\tUp\t0.0.0.0:4411->3306/tcp\tmysql_node1\tdocker-compose-innodb-cluster.yml\n" +
		"haproxy_innodb\thaproxy:lts\tUp\t0.0.0.0:6446->6446/tcp, 0.0.0.0:6447->6447/tcp, 0.0.0.0:8407->8407/tcp\thaproxy_innodb\tdocker-compose-innodb-cluster.yml\n" +
		"traefik-db-proxy\ttraefik:v3\tUp\t0.0.0.0:3307->3306/tcp, 0.0.0.0:8089->8080/tcp\ttraefik\tdocker-compose.yml\n" +
		"mysql-8.4\tmysql:8.4\tUp\t3306/tcp\tmysql84\tdocker-compose.yml"
	h := newOpsTestServer(t, opsPSRunner(psOut)).Handler()

	if rec := opsDoReq(t, h, http.MethodGet, "/api/ops/access?env=mysql57", nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for EOL env, got %d", rec.Code)
	}

	// Verify active innodb proxy + pod endpoints and zero password leakage.
	rec := opsDoReq(t, h, http.MethodGet, "/api/ops/access", nil)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "secret-lab-password") {
		t.Fatalf("access failed or leaked password: code=%d", rec.Code)
	}
	var resp struct {
		Env           string             `json:"env"`
		Running       bool               `json:"running"`
		WSLHint       string             `json:"wsl_hint"`
		Proxy         []OpsProxyEndpoint `json:"proxy_endpoints"`
		Pods          []OpsPodEndpoint   `json:"pod_endpoints"`
		Environments  []OpsEnvAccess     `json:"environments"`
		AvailableEnvs []OpsAvailEnv      `json:"available_envs"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Env != "innodb" || !resp.Running || len(resp.Proxy) != 3 || len(resp.Pods) != 3 || len(resp.Environments) != 2 || len(resp.AvailableEnvs) < 32 || resp.WSLHint == "" {
		t.Fatalf("unexpected innodb access response: %+v", resp)
	}
	if !strings.Contains(resp.Proxy[0].CLICmd, "$DB_ROOT_PASSWORD") || !strings.Contains(resp.Proxy[0].CLICmd, "--ssl-ca=ssl/innodb/ca-cert.pem") {
		t.Fatalf("expected $DB_ROOT_PASSWORD and CA cert in CLI: %q", resp.Proxy[0].CLICmd)
	}

	// Verify live port override on Traefik standalone mysql84.
	rec = opsDoReq(t, h, http.MethodGet, "/api/ops/access?env=mysql84", nil)
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Proxy[0].HostPort != 3307 || resp.Proxy[1].HostPort != 8089 || resp.Pods[0].HostPort != 0 || resp.Pods[0].DockerExecCmd == "" {
		t.Fatalf("expected live Traefik ports and docker exec fallback: %+v", resp)
	}

	// Verify stopped catalog defaults across all engine families.
	for _, tc := range []struct {
		env      string
		wantPort int
	}{{"innodb97", 6946}, {"pgpool", 9999}, {"mongo", 27100}, {"cockroach", 15480}, {"yugabyte", 15470}} {
		rec = opsDoReq(t, h, http.MethodGet, "/api/ops/access?env="+tc.env, nil)
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		if rec.Code != 200 || resp.Running || len(resp.Proxy) == 0 || resp.Proxy[0].HostPort != tc.wantPort {
			t.Fatalf("env %s: want default port %d, got %+v", tc.env, tc.wantPort, resp)
		}
		if tc.env == "pgpool" {
			if !strings.Contains(resp.Proxy[0].DockerExecCmd, " pgpool psql -h 127.0.0.1 -p 9999") ||
				len(resp.Proxy) < 2 || !strings.Contains(resp.Proxy[1].DockerExecCmd, " pg_node1 psql -h haproxy_pgpool -p 5100") {
				t.Fatalf("unexpected pgpool proxy DockerExecCmds: %+v", resp.Proxy)
			}
		}
	}
}

func TestOpsProxiesInspectorAndRawEndpoint(t *testing.T) {
	psOut := strings.Join([]string{
		"haproxy_innodb\thaproxy:lts\tUp 1h (healthy)\t0.0.0.0:6446->6446/tcp, 0.0.0.0:8407->8407/tcp\thaproxy_innodb\tdocker-compose-innodb-cluster.yml",
		"haproxy-patroni\tpatroni-haproxy\tUp 1h\t0.0.0.0:5000->5000/tcp, 0.0.0.0:7000->7000/tcp\thaproxy\tdocker-compose-patroni.yml",
		"haproxy_pgpool\thaproxy:lts\tUp 1h\t0.0.0.0:5100->5100/tcp, 0.0.0.0:8406->8404/tcp\thaproxy_pgpool\tdocker-compose-pgpool.yml",
		"traefik-db-proxy\ttraefik:v3\tUp 1h\t0.0.0.0:3306->3306/tcp, 0.0.0.0:8089->8080/tcp\ttraefik\tdocker-compose.yml",
		"pgpool\tpgpool/pgpool:4.4.3\tUp 1h\t0.0.0.0:9999->9999/tcp\tpgpool\tdocker-compose-pgpool.yml",
		"mysql_node1\tmysql:8.4\tUp 1h\t0.0.0.0:4411->3306/tcp\tmysql_node1\tdocker-compose-innodb-cluster.yml",
	}, "\n")
	csvSample := "# pxname,svname,scur,smax,stot,bin,bout,status,check_status,downtime,\n" +
		"mysql_rw,FRONTEND,2,5,40,1000,2000,OPEN,,0,\n" +
		"mysql_primary,mysql_node1,2,4,40,1000,2000,UP,L4OK,0,\n" +
		"mysql_primary,BACKEND,2,4,40,1000,2000,UP,,0,\n"

	origHTTP := opsHTTPGet
	t.Cleanup(func() { opsHTTPGet = origHTTP })
	opsHTTPGet = func(_ context.Context, rawURL string) (string, error) {
		switch {
		case strings.Contains(rawURL, ":8089/api/overview"):
			return `{"tcp":{"routers":{"total":1}},"http":{"routers":{"total":1}}}`, nil
		case strings.Contains(rawURL, ":8089/api/tcp/routers"):
			return `[{"name":"db-router@docker","status":"enabled"}]`, nil
		case strings.Contains(rawURL, ":8089/api/tcp/services"):
			return `[{"name":"db-service@docker","status":"enabled"}]`, nil
		case strings.Contains(rawURL, ":8089/api/http/routers"):
			return `[]`, nil
		case strings.Contains(rawURL, ":8406/stats;csv"):
			return csvSample, nil
		default:
			return "", errors.New("wsl2 mirrored loopback timeout")
		}
	}

	runner := &opsMockRunner{fn: func(_ context.Context, stdin []byte, name string, args ...string) ([]byte, []byte, int, error) {
		for _, a := range args {
			if strings.Contains(a, ";") {
				t.Errorf("docker CLI arg must never contain semicolon: %q", a)
			}
		}
		if name == "docker" && len(args) > 0 && args[0] == "ps" {
			return []byte(psOut), nil, 0, nil
		}
		joined := strings.Join(args, " ")
		in := string(stdin)
		switch {
		case strings.Contains(joined, "haproxy_innodb") && strings.Contains(in, "GET /;csv"):
			return []byte("HTTP/1.0 200 OK\r\nContent-Type: text/plain\r\n\r\n" + csvSample), nil, 0, nil
		case strings.Contains(joined, "haproxy_innodb") && strings.Contains(in, "GET / HTTP/1.0"):
			return []byte("HTTP/1.0 200 OK\r\nContent-Type: text/html\r\n\r\n<html>HAProxy Stats</html>"), nil, 0, nil
		case strings.Contains(joined, "haproxy-patroni") && strings.Contains(joined, "UNIX-CONNECT:/tmp/haproxy.sock"):
			return []byte(csvSample), nil, 0, nil
		case strings.Contains(joined, "pgpool") && strings.Contains(in, "SHOW pool_nodes;"):
			return []byte("0|pg_node1|5432|up|up|0.5|primary|primary|12|true|0\n1|pg_node2|5432|up|up|0.5|standby|standby|8|false|0\n"), nil, 0, nil
		case strings.Contains(joined, "pgpool") && strings.Contains(in, "SHOW pool_status;"):
			return []byte("num_init_children|32|number of children\n"), nil, 0, nil
		}
		return nil, []byte("not handled"), 1, errors.New("exit 1")
	}}
	h := newOpsTestServer(t, runner).Handler()

	// Cross-origin request must be rejected with 403.
	req := httptest.NewRequest(http.MethodGet, "/api/ops/proxies", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for untrusted Origin, got %d", rec.Code)
	}

	// Inspect all 5 running proxies (non-proxy mysql_node1 excluded).
	rec = opsDoReq(t, h, http.MethodGet, "/api/ops/proxies", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("/api/ops/proxies: want 200 got %d: %s", rec.Code, rec.Body.String())
	}
	var pResp struct {
		Count   int            `json:"count"`
		Proxies []OpsProxyInfo `json:"proxies"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &pResp); err != nil {
		t.Fatal(err)
	}
	if pResp.Count != 5 {
		t.Fatalf("expected 5 proxies (excluding mysql_node1), got %d", pResp.Count)
	}
	byName := map[string]OpsProxyInfo{}
	for _, p := range pResp.Proxies {
		byName[p.Container] = p
	}
	if p := byName["haproxy_innodb"]; p.Source != "socat" || len(p.Frontends) != 1 || len(p.Backends) != 1 || p.Backends[0].STot != 40 || p.RawStatsURL != "/api/ops/proxies/haproxy_innodb/raw" {
		t.Fatalf("unexpected haproxy_innodb telemetry: %+v", p)
	}
	if p := byName["haproxy-patroni"]; p.Source != "unix_socket" || len(p.Backends) != 1 {
		t.Fatalf("unexpected haproxy-patroni telemetry: %+v", p)
	}
	if p := byName["haproxy_pgpool"]; p.ProxyType != "haproxy" || p.Source != "http" || p.StatsURI != "/stats" {
		t.Fatalf("haproxy_pgpool misclassified: %+v", p)
	}
	if p := byName["traefik-db-proxy"]; p.ProxyType != "traefik" || p.StatsPort != 8089 || p.Traefik == nil || len(p.Frontends) != 1 {
		t.Fatalf("unexpected traefik telemetry: %+v", p)
	}
	if p := byName["pgpool"]; p.ProxyType != "pgpool" || p.PgPool == nil || len(p.PgPool.Nodes) != 2 || len(p.PgPool.Status) != 1 || len(p.Backends) != 2 {
		t.Fatalf("unexpected pgpool telemetry: %+v", p)
	}

	// Raw HTML proxy via socat fallback strips HTTP headers cleanly.
	rec = opsDoReq(t, h, http.MethodGet, "/api/ops/proxies/haproxy_innodb/raw", nil)
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") || rec.Body.String() != "<html>HAProxy Stats</html>" {
		t.Fatalf("unexpected raw HAProxy response: code=%d ct=%q body=%q", rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
	}
	// Raw JSON for Traefik and PgPool.
	if rec = opsDoReq(t, h, http.MethodGet, "/api/ops/proxies/traefik-db-proxy/raw", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), "db-router") {
		t.Fatalf("unexpected raw traefik response: %d %s", rec.Code, rec.Body.String())
	}
	if rec = opsDoReq(t, h, http.MethodGet, "/api/ops/proxies/pgpool/raw", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), "pg_node1") {
		t.Fatalf("unexpected raw pgpool response: %d %s", rec.Code, rec.Body.String())
	}
	// Reject non-proxy containers, missing containers, invalid names, and wrong suffix.
	for _, tc := range []struct {
		path string
		code int
	}{
		{"/api/ops/proxies/mysql_node1/raw", 404},
		{"/api/ops/proxies/nonexistent/raw", 404},
		{"/api/ops/proxies/bad;ctr/raw", 400},
		{"/api/ops/proxies/haproxy_innodb/other", 404},
	} {
		if rec = opsDoReq(t, h, http.MethodGet, tc.path, nil); rec.Code != tc.code {
			t.Fatalf("raw path %s: want %d got %d", tc.path, tc.code, rec.Code)
		}
	}
}

func TestOpsHardeningProxyOwnershipScriptsAndNoRootpass(t *testing.T) {
	psOut := "haproxy_innodb\thaproxy:lts\tUp\t0.0.0.0:8407->8407/tcp\thaproxy_innodb\tdocker-compose-innodb-cluster.yml\n" +
		"other_traefik\ttraefik:v3\tUp\t0.0.0.0:9080->8080/tcp\ttraefik\t/other/docker-compose.yml\n" +
		"other_haproxy\thaproxy:lts\tUp\t0.0.0.0:9404->8404/tcp\thaproxy\t/other/docker-compose.yml"
	origHTTP := opsHTTPGet
	t.Cleanup(func() { opsHTTPGet = origHTTP })
	opsHTTPGet = func(_ context.Context, rawURL string) (string, error) {
		if strings.Contains(rawURL, ";csv") {
			return "# pxname,svname,status,\nmysql_rw,FRONTEND,OPEN,\n", nil
		}
		return "<html><script type=\"text/javascript\">\nalert(1)\n</script><input type=\"checkbox\" onclick=\"selectAll()\" ONLOAD='x()'>OK<SCRIPT>x()</SCRIPT></html>", nil
	}
	h := newOpsTestServer(t, opsPSRunner(psOut)).Handler()
	if r := opsDoReq(t, h, http.MethodGet, "/api/ops/access", nil); r.Code != 200 || strings.Contains(strings.ToLower(r.Body.String()), "rootpass") {
		t.Fatalf("/api/ops/access: %d %s", r.Code, r.Body.String())
	}
	if r := opsDoReq(t, h, http.MethodGet, "/api/ops/proxies", nil); r.Code != 200 || strings.Contains(r.Body.String(), "other_") || !strings.Contains(r.Body.String(), "haproxy_innodb") {
		t.Fatalf("/api/ops/proxies: %d %s", r.Code, r.Body.String())
	}
	for _, ctr := range []string{"other_traefik", "other_haproxy"} {
		if r := opsDoReq(t, h, http.MethodGet, "/api/ops/proxies/"+ctr+"/raw", nil); r.Code != 404 {
			t.Fatalf("%s: want 404 got %d", ctr, r.Code)
		}
	}
	if r := opsDoReq(t, h, http.MethodGet, "/api/ops/proxies/haproxy_innodb/raw", nil); r.Code != 200 || r.Body.String() != "<html><input type=\"checkbox\">OK</html>" {
		t.Fatalf("script/event strip: %d %q", r.Code, r.Body.String())
	}
	opsHTTPGet = func(_ context.Context, _ string) (string, error) {
		return `<html><a href="/stats">s</a><a href="javascript:alert(1)">k</a><a href="java&#x73;cript:alert(1)">e1</a><a href="&#106;avascript:alert(1)">e2</a><img/onload=alert(1)><script>unclosed`, nil
	}
	r2 := opsDoReq(t, h, http.MethodGet, "/api/ops/proxies/haproxy_innodb/raw", nil)
	if b := strings.ToLower(r2.Body.String()); r2.Code != 200 || strings.Contains(b, "alert(1)") || strings.Contains(b, "javascript:") || strings.Contains(b, "onload") || strings.Contains(b, "<script") || !strings.Contains(b, `href="/stats"`) || !strings.Contains(b, `href="#"`) {
		t.Fatalf("raw xss strip: %d %q", r2.Code, r2.Body.String())
	}
}

func TestOpsAccessBilingualHintsAndServerStoreIsolation(t *testing.T) {
	psOut := "mysql_node1\tmysql:8.4\tUp\t0.0.0.0:4411->3306/tcp\tmysql_node1\tdocker-compose-innodb-cluster.yml"
	origDir := opsBackupDir
	opsBackupDir = filepath.Join(t.TempDir(), "backups")
	t.Cleanup(func() { opsBackupDir = origDir })
	origStream := opsStreamExec
	t.Cleanup(func() { opsStreamExec = origStream })
	opsStreamExec = func(_ context.Context, _ io.Reader, stdout io.Writer, _ string, _ ...string) ([]byte, int, error) {
		_, _ = io.WriteString(stdout, "-- ok\n")
		return nil, 0, nil
	}

	s1 := NewServer(Config{Env: "innodb", Password: "secret-lab-password", Runner: opsPSRunner(psOut)})
	s2 := NewServer(Config{Env: "innodb", Password: "secret-lab-password", Runner: opsPSRunner(psOut)})
	h1, h2 := s1.Handler(), s2.Handler()

	// Verify English defaults + *_fr fields and ?lang=fr localization with zero password leak.
	for _, tc := range []struct {
		query, wantPW, wantWSL string
	}{
		{"", opsPasswordHint, opsWSLHint},
		{"?lang=fr", opsPasswordHintFR, opsWSLHintFR},
	} {
		rec := opsDoReq(t, h1, http.MethodGet, "/api/ops/access"+tc.query, nil)
		body := rec.Body.String()
		if rec.Code != http.StatusOK || strings.Contains(body, "secret-lab-password") || strings.Contains(strings.ToLower(body), "rootpass") {
			t.Fatalf("access %s failed or leaked secret: %d %s", tc.query, rec.Code, body)
		}
		var out struct {
			PasswordHint   string `json:"password_hint"`
			PasswordHintFR string `json:"password_hint_fr"`
			WSLHint        string `json:"wsl_hint"`
			WSLHintFR      string `json:"wsl_hint_fr"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		if out.PasswordHint != tc.wantPW || out.WSLHint != tc.wantWSL || out.PasswordHintFR != opsPasswordHintFR || out.WSLHintFR != opsWSLHintFR {
			t.Fatalf("access %s hints mismatch: %+v", tc.query, out)
		}
	}

	// Verify per-Server opsJobStore isolation across two NewServer instances and &Server{} fallback.
	rec := opsDoReq(t, h1, http.MethodPost, "/api/ops/backups/create", map[string]any{"env": "innodb"})
	if rec.Code != http.StatusAccepted {
		t.Fatalf("create backup on s1: want 202 got %d: %s", rec.Code, rec.Body.String())
	}
	var created OpsJob
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if done := opsWaitJob(t, h1, created.ID); done.Status != "succeeded" {
		t.Fatalf("s1 job failed: %+v", done)
	}
	var jobs1, jobs2 struct {
		Jobs []OpsJob `json:"jobs"`
	}
	_ = json.Unmarshal(opsDoReq(t, h1, http.MethodGet, "/api/ops/jobs", nil).Body.Bytes(), &jobs1)
	_ = json.Unmarshal(opsDoReq(t, h2, http.MethodGet, "/api/ops/jobs", nil).Body.Bytes(), &jobs2)
	if len(jobs1.Jobs) != 1 || len(jobs2.Jobs) != 0 {
		t.Fatalf("expected isolated job stores (s1=1, s2=0), got s1=%d s2=%d", len(jobs1.Jobs), len(jobs2.Jobs))
	}
	if rec := opsDoReq(t, h2, http.MethodGet, "/api/ops/jobs/"+created.ID, nil); rec.Code != http.StatusNotFound {
		t.Fatalf("s2 must not see s1 job %s, got %d", created.ID, rec.Code)
	}
	zero := &Server{}
	j, err := opsCreateJob(zero.jobStore(), "backup", "innodb", "mysql", "", "f.sql", "mysql_node1")
	if err != nil {
		t.Fatalf("zero jobStore create: %v", err)
	}
	if got := opsJobList(zero.jobStore()); len(got) != 1 || got[0].ID != j.ID {
		t.Fatalf("zero-constructed Server jobStore fallback failed: %+v", got)
	}
}

func TestOpsJobStoreAtomicRestoreConflict(t *testing.T) {
	st := (&Server{}).jobStore()
	r1, err := opsCreateJob(st, "restore", "innodb", "mysql", "", "a.sql", "mysql_node1")
	if err != nil {
		t.Fatalf("first restore create failed: %v", err)
	}
	if _, err := opsCreateJob(st, "restore", "innodb", "mysql", "", "b.sql", "mysql_node1"); !errors.Is(err, errOpsRestoreBusy) {
		t.Fatalf("expected errOpsRestoreBusy for same env, got %v", err)
	}
	if _, err := opsCreateJob(st, "restore", "galera", "mariadb", "", "c.sql", "galera_01"); err != nil {
		t.Fatalf("different env restore failed: %v", err)
	}
	opsFinishJob(st, r1.ID, 0, 0, "")
	if _, err := opsCreateJob(st, "restore", "innodb", "mysql", "", "d.sql", "mysql_node1"); err != nil {
		t.Fatalf("restore after finish failed: %v", err)
	}
}
