package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/jmrenouard/multi-db-docker-env/pkg/bench"
	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
	"github.com/jmrenouard/multi-db-docker-env/pkg/config"
	"github.com/jmrenouard/multi-db-docker-env/pkg/docker"
	"github.com/jmrenouard/multi-db-docker-env/pkg/pki"
)

func TestDefaultAndResolveContainer(t *testing.T) {
	cases := map[string]string{
		"galera": "galera_01", "repli": "mariadb_01", "innodb": "mysql_node1", "innodb97": "mysql97_node1",
		"patroni": "node1", "pgpool": "pgpool", "mongo": "mongo1", "mongo8": "mongo8_n1",
		"pg17-baseline": "pg17_standalone", "pg-streaming": "pg_stream_primary", "pg-logical": "pg_logical_pub",
		"pg-birep": "pg_birep_node1", "pg18-streaming": "pg18_stream_primary",
		"pg18-logical": "pg18_logical_pub", "pg18-birep": "pg18_birep_node1",
		"pg19-streaming": "pg19_stream_primary", "pg19-logical": "pg19_logical_pub",
		"pg19-birep": "pg19_birep_node1", "postgres19": "postgres-19",
		"pgedge": "pgedge_node1", "bucardo": "bucardo_node1",
		"citus": "citus_coord", "cockroach": "crdb_node1", "yugabyte": "yb_node1",
		"yt-cluster": "yt1", "mysql97": "mysql-9.7",
		"x":          "mariadb-11.4",
	}
	for topo, want := range cases {
		if got := defaultContainer(topo); got != want {
			t.Fatalf("%s: got %s, want %s", topo, got, want)
		}
	}
	cat := activeCatalog()
	c := docker.NewClientWithRunner(&docker.MockCommandRunner{Output: []byte("mdb-galera_01-1\n")})
	if got, _, ok := resolveEnvContainer(context.Background(), c, cat, "galera"); !ok || got != "mdb-galera_01-1" {
		t.Fatalf("resolve: %s ok=%v", got, ok)
	}
	pgC := docker.NewClientWithRunner(&docker.MockCommandRunner{Output: []byte("haproxy_pgpool\npgpool\n")})
	if got, _, ok := resolveEnvContainer(context.Background(), pgC, cat, "pgpool"); !ok || got != "pgpool" {
		t.Fatalf("exact env pgpool match failed: %s ok=%v", got, ok)
	}
	// Fallbacks: nil client, empty PS output, runner error
	if got, _, ok := resolveEnvContainer(context.Background(), nil, cat, "patroni"); !ok || got != "node1" {
		t.Fatalf("nil client fallback: %s ok=%v", got, ok)
	}
	emptyC := docker.NewClientWithRunner(&docker.MockCommandRunner{Output: []byte("")})
	if got, _, ok := resolveEnvContainer(context.Background(), emptyC, cat, "mongo"); !ok || got != "mongo1" {
		t.Fatalf("empty output fallback: %s ok=%v", got, ok)
	}
	errC := docker.NewClientWithRunner(&docker.MockCommandRunner{Err: errors.New("daemon down")})
	if got, _, ok := resolveEnvContainer(context.Background(), errC, cat, "citus"); !ok || got != "citus_coord" {
		t.Fatalf("error fallback: %s ok=%v", got, ok)
	}
}

func TestResolveVersion(t *testing.T) {
	orig := version
	defer func() { version = orig }()

	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })

	// Fallback to package-level version when VERSION file is absent
	if got := resolveVersion(); got != orig {
		t.Errorf("expected fallback %s, got %s", orig, got)
	}

	// Reads and trims VERSION file from disk when present
	if err := os.WriteFile("VERSION", []byte("  2.7.0 \n"), 0644); err != nil {
		t.Fatalf("failed to write test VERSION file: %v", err)
	}

	if got := resolveVersion(); got != "2.7.0" {
		t.Errorf("expected 2.7.0 from VERSION file, got %s", got)
	}

	// Trim whitespace / custom release version
	if err := os.WriteFile("VERSION", []byte("\n  2.0.99-custom \r\n"), 0644); err != nil {
		t.Fatalf("failed to write custom test VERSION file: %v", err)
	}
	if got := resolveVersion(); got != "2.0.99-custom" {
		t.Errorf("expected 2.0.99-custom, got %s", got)
	}

	// Fallback to ldflags-injected version when VERSION file is absent
	if err := os.Remove("VERSION"); err != nil {
		t.Fatalf("failed to remove test VERSION file: %v", err)
	}
	version = "2.0.99-injected"
	if got := resolveVersion(); got != "2.0.99-injected" {
		t.Errorf("expected injected version 2.0.99-injected, got %s", got)
	}
}

func TestLoadPassword(t *testing.T) {
	t.Setenv("DB_ROOT_PASSWORD", "")
	wd, _ := os.Getwd()
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(wd) }()

	if got := loadPassword(); got != config.DefaultConfig().RootPassword {
		t.Fatalf("expected default password, got %q", got)
	}
	if err := os.WriteFile(filepath.Join(tmp, ".env"), []byte("DB_ROOT_PASSWORD=custom_secret\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := loadPassword(); got != "custom_secret" {
		t.Fatalf("expected custom_secret, got %q", got)
	}
}

func captureMain(t *testing.T, args ...string) string {
	t.Helper()
	origArgs, origOut := os.Args, os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Args = append([]string{"mdb"}, args...)
	os.Stdout = w
	defer func() {
		os.Args = origArgs
		os.Stdout = origOut
	}()
	main()
	_ = w.Close()
	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	_ = r.Close()
	return buf.String()
}

func TestMain_InProcessSubcommands(t *testing.T) {
	for _, flag := range []string{"version", "--version", "-v"} {
		out := captureMain(t, flag)
		if !strings.Contains(out, "mdb version ") {
			t.Errorf("%s: unexpected output %q", flag, out)
		}
	}

	topoOut := captureMain(t, "topologies")
	for _, want := range []string{"galera", "patroni", "pg17-baseline", "pg-streaming", "pg18-streaming", "pg18-logical", "pg18-birep", "pg19-streaming", "pg19-logical", "pg19-birep", "yt-cluster", "yugabyte"} {
		if !strings.Contains(topoOut, want) {
			t.Errorf("topologies output missing %q", want)
		}
	}

	tmp := t.TempDir()
	envFile := filepath.Join(tmp, "test.env")
	if err := os.WriteFile(envFile, []byte("DB_ROOT_PASSWORD=testpass\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfgOut := captureMain(t, "config", "--env", envFile)
	var parsed map[string]any
	if err := json.Unmarshal([]byte(cfgOut), &parsed); err != nil {
		t.Fatalf("config output invalid JSON: %v\n%s", err, cfgOut)
	}

	sslDir := filepath.Join(tmp, "ssl")
	genOut := captureMain(t, "pki", "generate", "galera", "--dir", sslDir)
	if !strings.Contains(genOut, "generated in") {
		t.Fatalf("unexpected pki generate output: %q", genOut)
	}
	verOut := captureMain(t, "pki", "verify", "galera", "--dir", sslDir)
	if !strings.Contains(verOut, "are valid") {
		t.Fatalf("unexpected pki verify output: %q", verOut)
	}
	var pkiBuf bytes.Buffer
	if err := runPKICmd([]string{"gen", "galera", "--dir", sslDir}, &pkiBuf); err != nil || !strings.Contains(pkiBuf.String(), "already valid") {
		t.Fatalf("expected valid-cert skip for pki gen without --force, got %q, %v", pkiBuf.String(), err)
	}
	// Stale cert missing required SANs must trigger regeneration without --force.
	staleEng := pki.NewPKIEngine(sslDir)
	ca, err := staleEng.GenerateCA(pki.CertSpec{Name: "MariaDB"})
	if err != nil {
		t.Fatal(err)
	}
	staleSrv, err := staleEng.GenerateSignedCert(pki.CertSpec{Name: "MariaDB-Server", DNSNames: []string{"localhost", "mariadb"}}, ca)
	if err != nil {
		t.Fatal(err)
	}
	staleCli, err := staleEng.GenerateSignedCert(pki.CertSpec{Name: "MariaDB-Client", IsClient: true}, ca)
	if err != nil {
		t.Fatal(err)
	}
	if err := staleEng.SaveKeyPair(sslDir, "ca-cert.pem", "ca-key.pem", ca, 0600); err != nil {
		t.Fatal(err)
	}
	if err := staleEng.SaveKeyPair(sslDir, "server-cert.pem", "server-key.pem", staleSrv, 0600); err != nil {
		t.Fatal(err)
	}
	if err := staleEng.SaveKeyPair(sslDir, "client-cert.pem", "client-key.pem", staleCli, 0600); err != nil {
		t.Fatal(err)
	}
	pkiBuf.Reset()
	if err := runPKICmd([]string{"gen", "galera", "--dir", sslDir}, &pkiBuf); err != nil || !strings.Contains(pkiBuf.String(), "Certificates for galera generated") {
		t.Fatalf("expected stale cert regeneration without --force, got %q, %v", pkiBuf.String(), err)
	}
	pkiBuf.Reset()
	if err := runPKICmd([]string{"verify", "galera", "--dir", sslDir}, &pkiBuf); err != nil {
		t.Fatalf("expected verify to succeed after regeneration, got %v", err)
	}
	pkiBuf.Reset()
	owner := "999:999"
	if runtime.GOOS != "windows" {
		owner = fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid())
	}
	if err := runPKICmd([]string{"gen", "pgpool", "--dir", sslDir, "--force", "--chown", owner}, &pkiBuf); err != nil || !strings.Contains(pkiBuf.String(), "Certificates for pgpool generated") {
		t.Fatalf("expected pki gen pgpool --force --chown to succeed, got %q, %v", pkiBuf.String(), err)
	}
	fresh := filepath.Join(tmp, "fresh_ssl")
	for _, bad := range [][]string{{"gen", "galera", "--dir", sslDir, "--unknown"}, {"gen", "galera", "--dir", sslDir, "--chown="}, {"verify", "galera", "--dir", sslDir, "--chown", owner}, {"gen", "galera", "--dir", fresh, "--chown", "bad"}} {
		if err := runPKICmd(bad, &pkiBuf); err == nil {
			t.Fatalf("want err for %v", bad)
		}
	}
	if _, err := os.Stat(fresh); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("%s created despite early --chown err", fresh)
	}
}

func TestHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}
	for i, a := range os.Args {
		if a == "--" {
			os.Args = append([]string{"mdb"}, os.Args[i+1:]...)
			break
		}
	}
	main()
	os.Exit(0)
}

func TestMain_ExitErrors(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"no_args", nil, "Usage: mdb"},
		{"unknown_cmd", []string{"bogus"}, "Unknown command: bogus"},
		{"pki_no_action", []string{"pki"}, "Usage: mdb pki"},
		{"pki_bad_action", []string{"pki", "bogus"}, "Unknown PKI action"},
		{"up_no_topo", []string{"up"}, "Usage: mdb up"},
		{"down_unknown_topo", []string{"down", "doesnotexist"}, "Error:"},
		{"test_no_topo", []string{"test"}, "Usage: mdb test"},
		{"bench_unknown_topo", []string{"bench", "doesnotexist"}, "Error:"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmdArgs := append([]string{"-test.run=TestHelperProcess", "--"}, tc.args...)
			cmd := exec.Command(os.Args[0], cmdArgs...)
			cmd.Env = append(os.Environ(), "GO_WANT_HELPER_PROCESS=1")
			out, err := cmd.CombinedOutput()
			if err == nil {
				t.Fatalf("expected non-zero exit for %v, got 0 (out=%q)", tc.args, string(out))
			}
			if !strings.Contains(string(out), tc.want) {
				t.Errorf("expected output containing %q, got %q", tc.want, string(out))
			}
		})
	}
}

func TestHelpAndCatalogCommands(t *testing.T) {
	for _, h := range []string{"help", "--help", "-h"} {
		cmd := exec.Command(os.Args[0], "-test.run=TestHelperProcess", "--", h)
		cmd.Env = append(os.Environ(), "GO_WANT_HELPER_PROCESS=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s failed err=%v out=%s", h, err, string(out))
		}
		for _, tok := range []string{"catalog", "lint", "setup", "--json", "--suite", "--env", "--test-db"} {
			if !strings.Contains(string(out), tok) {
				t.Fatalf("%s missing %q in output:\n%s", h, tok, string(out))
			}
		}
	}

	cat := activeCatalog()
	var buf bytes.Buffer
	if err := runCatalogCmd([]string{"--category", "standalone", "--engine", "pg", "--json"}, cat, &buf); err != nil {
		t.Fatalf("catalog json: %v", err)
	}
	var envs []catalog.Environment
	if err := json.Unmarshal(buf.Bytes(), &envs); err != nil || len(envs) != 5 {
		t.Fatalf("expected 5 pg envs, got %d err=%v", len(envs), err)
	}

	buf.Reset()
	if err := runCatalogCmd([]string{"--eol"}, cat, &buf); err != nil {
		t.Fatalf("catalog eol: %v", err)
	}
	for _, id := range []string{"mysql57", "mysql80", "mysql96", "mariadb106", "percona80"} {
		if !strings.Contains(buf.String(), id) {
			t.Fatalf("missing EOL %s", id)
		}
	}
}

func TestLifecycleUpAndDown(t *testing.T) {
	cat := activeCatalog()
	mock := &docker.MockCommandRunner{}
	client, ctx := docker.NewClientWithRunner(mock), context.Background()

	for id, date := range map[string]string{
		"mysql57": "2023-10-31", "mysql80": "2026-04-30", "mysql96": "2026-04-21",
		"mariadb106": "2026-07-06", "percona80": "2026-04-30",
	} {
		if err := runUpCmd(ctx, client, cat, id); err == nil || !strings.Contains(err.Error(), date) {
			t.Fatalf("%s: want EOL %s, got %v", id, date, err)
		}
	}

	if err := runUpCmd(ctx, client, cat, "mysql97"); err != nil {
		t.Fatalf("up mysql97: %v", err)
	}
	if got := strings.Join(mock.Calls[len(mock.Calls)-1], " "); !strings.Contains(got, "--profile traefik --profile mysql97") {
		t.Fatalf("unexpected up args: %s", got)
	}
	if err := runDownCmd(ctx, client, cat, "mysql97"); err != nil {
		t.Fatalf("down mysql97: %v", err)
	}
	if err := runDownCmd(ctx, client, cat, "all"); err != nil {
		t.Fatalf("down all: %v", err)
	}
	t.Setenv("DEFAULT_SERVICE", "postgres18")
	if got := resolveDefaultEnv(); got != "postgres18" {
		t.Fatalf("want postgres18, got %s", got)
	}
}

func TestStatusInfoAndLogs(t *testing.T) {
	cat := activeCatalog()
	mock := &docker.MockCommandRunner{
		Custom: func(_ context.Context, name string, args ...string) ([]byte, []byte, int, error) {
			line := strings.Join(args, " ")
			if strings.Contains(line, "ps --orphans=false --format") {
				return []byte("mysql-9.7\tmysql97\trunning\tUp 5s\t3306/tcp\n"), nil, 0, nil
			}
			if len(args) > 0 && args[0] == "logs" {
				return []byte("ready for connections\n"), nil, 0, nil
			}
			return nil, nil, 0, nil
		},
	}
	client, ctx := docker.NewClientWithRunner(mock), context.Background()

	wd, _ := os.Getwd()
	tmp := t.TempDir()
	_ = os.WriteFile(filepath.Join(tmp, "docker-compose.yml"), []byte("services:\n  traefik:\n    image: traefik:v3\n"), 0644)
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(wd) }()

	var out bytes.Buffer
	if err := runStatusCmd(ctx, client, cat, []string{"--json"}, &out); err != nil || !strings.Contains(out.String(), `"service": "mysql97"`) {
		t.Fatalf("status json err=%v out=%s", err, out.String())
	}
	out.Reset()
	if err := runStatusCmd(ctx, client, cat, []string{"mysql97"}, &out); err != nil || !strings.Contains(out.String(), "mysql-9.7") {
		t.Fatalf("status standalone err=%v out=%s", err, out.String())
	}
	out.Reset()
	if err := runInfoCmd(ctx, client, &out); err != nil || !strings.Contains(out.String(), "Active service: mysql97") || !strings.Contains(out.String(), "ready for connections") {
		t.Fatalf("info err=%v out=%s", err, out.String())
	}
	if err := runStatusCmd(ctx, client, cat, []string{"unknown-env"}, &out); err == nil {
		t.Fatalf("expected error for unknown env")
	}
	// Unified status JSON + human output across standalone & cluster environments.
	out.Reset()
	if err := runStatusCmd(ctx, client, cat, []string{"all", "--json"}, &out); err != nil || !strings.Contains(out.String(), `"service": "mysql97"`) {
		t.Fatalf("status all json err=%v out=%s", err, out.String())
	}
	ps := func(names ...string) (s string) {
		for _, n := range names {
			s += n + "\t" + n + "\trunning\tUp\n"
		}
		return s
	}
	stPS := map[string]string{
		"galera":         ps("galera_01", "galera_02", "galera_03", "haproxy_galera"),
		"pgpool":         ps("pg_node1", "pg_node2", "pg_node3", "pgpool", "haproxy_pgpool"),
		"pg17-baseline":  ps("pg17_standalone", "pg17_sync_primary", "pg17_sync_standby"),
		"pg18-streaming": ps("pg18_standalone", "pg18_stream_primary", "pg18_stream_standby"),
		"bucardo":        ps("bucardo_node1", "bucardo_daemon"),
		"pg-streaming":   ps("pg_stream_primary", "pg_stream_standby"),
		"repli":          ps("mariadb_01"),
	}
	stClient := docker.NewClientWithRunner(&docker.MockCommandRunner{Custom: func(_ context.Context, _ string, args ...string) ([]byte, []byte, int, error) {
		l := strings.Join(args, " ")
		switch {
		case strings.Contains(l, "ps --orphans=false"):
			for k, v := range stPS {
				if strings.Contains(l, k+".yml") {
					return []byte(v), nil, 0, nil
				}
			}
			return []byte("traefik\ttraefik\trunning\tUp\npostgres-17\tpostgres17\trunning\tUp\n"), nil, 0, nil
		case strings.Contains(l, "wsrep_%"):
			return []byte("wsrep_cluster_size\t3\nwsrep_ready\tON\nwsrep_cluster_status\tPrimary\n"), nil, 0, nil
		case strings.Contains(l, "SHOW POOL_NODES"):
			return []byte("0|pg_node1|5432|up\n1|pg_node2|5432|up\n2|pg_node3|5432|up\n"), nil, 0, nil
		case strings.Contains(l, "pg_stat_replication") && strings.Contains(l, "pg18_stream"):
			return []byte("2\n"), nil, 0, nil
		case strings.Contains(l, "pg_stat_replication") || strings.Contains(l, "SELECT 1"):
			return []byte("1\n"), nil, 0, nil
		case strings.Contains(l, "bucardo_delta"):
			return []byte("2\n"), nil, 0, nil
		case strings.Contains(l, "REPLICA STATUS"):
			return []byte("Slave_IO_Running: No\nSlave_SQL_Running: Yes\n"), nil, 0, nil
		}
		return nil, nil, 0, nil
	}})
	for _, tc := range []struct {
		env, st     string
		act, exp, c int
	}{
		{"postgres17", "healthy", 1, 1, 2}, {"mysql84", "stopped", 0, 1, 1},
		{"galera", "healthy", 3, 3, 4}, {"pgpool", "healthy", 3, 3, 5},
		{"pg17-baseline", "healthy", 3, 3, 3}, {"pg18-streaming", "healthy", 3, 3, 3},
		{"bucardo", "degraded", 1, 2, 2}, {"pg-streaming", "degraded", 1, 2, 2}, {"repli", "unhealthy", 1, 3, 1},
	} {
		out.Reset()
		if err := runStatusCmd(ctx, stClient, cat, []string{tc.env, "--json"}, &out); err != nil {
			t.Fatalf("%s err=%v", tc.env, err)
		}
		var es EnvironmentStatus
		if err := json.Unmarshal(out.Bytes(), &es); err != nil || es.Status != tc.st || es.NodesActive != tc.act || es.NodesExpected != tc.exp || len(es.Containers) != tc.c {
			t.Fatalf("%s: got %+v err=%v", tc.env, es, err)
		}
		if tc.st == "healthy" && es.Details["verifier"] == nil {
			t.Fatalf("%s missing verifier details", tc.env)
		}
	}
	out.Reset()
	if err := runStatusCmd(ctx, stClient, cat, []string{"galera"}, &out); err != nil || !strings.Contains(out.String(), "Environment: galera (cluster, mariadb)") || !strings.Contains(out.String(), "haproxy_galera") || strings.Contains(out.String(), `"nodes_active"`) {
		t.Fatalf("galera human status err=%v out=%s", err, out.String())
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"mysql97"}, "compose -f docker-compose.yml --profile mysql97 logs --tail 100 mysql97"},
		{[]string{"standalone"}, "compose -f docker-compose.yml --profile * logs --tail 100"},
		{[]string{"galera", "--tail", "25", "-f"}, "compose -f docker-compose-galera.yml logs --tail 25 -f"},
		{nil, "logs --tail 100 mysql-9.7"},
	} {
		got, err := buildLogsArgs(ctx, client, cat, tc.args)
		if err != nil || strings.Join(got, " ") != tc.want {
			t.Fatalf("logs %v: got %q err=%v, want %q", tc.args, strings.Join(got, " "), err, tc.want)
		}
	}
}

func TestClientMyCnfAndDoctor(t *testing.T) {
	cat := activeCatalog()
	t.Setenv("DB_ROOT_PASSWORD", "")
	wd, _ := os.Getwd()
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(wd) }()

	// mycnf backup + warning without .env + TRAEFIK_MYSQL_PORT override
	var warn bytes.Buffer
	home := t.TempDir()
	t.Setenv("TRAEFIK_MYSQL_PORT", "13306")
	_ = os.WriteFile(filepath.Join(home, ".my.cnf"), []byte("old-cnf"), 0600)
	backed, err := writeMyCnf(home, loadPasswordWarn(&warn))
	if err != nil || !backed || !strings.Contains(warn.String(), "rootpass") {
		t.Fatalf("mycnf backed=%v err=%v warn=%q", backed, err, warn.String())
	}
	if bak, err := os.ReadFile(filepath.Join(home, ".my.cnf.bak")); err != nil || string(bak) != "old-cnf" {
		t.Fatalf("backup mismatch: %q err=%v", string(bak), err)
	}
	if cnf, err := os.ReadFile(filepath.Join(home, ".my.cnf")); err != nil || !strings.Contains(string(cnf), "password=rootpass") || !strings.Contains(string(cnf), "port=13306") {
		t.Fatalf("mycnf mismatch: %q err=%v", string(cnf), err)
	}

	// client engine command selection
	for _, tc := range []struct{ eng, id, ctr, want string }{
		{"postgres", "postgres17", "postgres-17", "psql -U postgres"},
		{"postgres", "pgpool", "pgpool", "psql -h 127.0.0.1 -p 9999 -U postgres"},
		{"postgres", "pgpool", "pg_node1", "psql -U postgres"},
		{"mongodb", "mongo8", "mongo8_n1", "mongosh --tls --tlsCAFile /etc/ssl/mongo/ca.pem --tlsCertificateKeyFile /etc/ssl/mongo/mongodb.pem"},
		{"mariadb", "galera", "galera_01", "command -v mariadb"},
		{"mysql", "mysql97", "mysql-9.7", "command -v mariadb"},
		{"cockroachdb", "cockroach", "crdb_node1", "/cockroach/cockroach sql"},
		{"yugabytedb", "yugabyte", "yb_node1", "ysqlsh"},
	} {
		env, cmd := buildClientCommand(tc.eng, tc.id, tc.ctr, "", "rootpass")
		if got := strings.Join(append(env, cmd...), " "); !strings.Contains(got, tc.want) {
			t.Fatalf("%s/%s: got %q, want %q", tc.eng, tc.id, got, tc.want)
		}
	}
	for _, c := range [][4]string{
		{"postgres", "pg-birep", "labdb", "psql -U postgres -d labdb"},
		{"postgres", "postgres17", "", "psql -U postgres"},
		{"cockroachdb", "crdb_node2", "", "--host=crdb_node2:26257"},
		{"yugabytedb", "yb_node2", "", "-h yb-node2"},
	} {
		_, m := buildClientCommand(c[0], c[1], c[1], c[2], "")
		if s := strings.Join(m, " "); !strings.Contains(s, c[3]) || (c[2] == "" && c[0] == "postgres" && s != c[3]) {
			t.Fatal(s)
		}
	}
	if eng, id := inferEngineAndID(cat, docker.ContainerStatus{Service: "pg_node1", Name: "pg_node1", File: "docker-compose-pgpool.yml"}); eng != "postgres" || id != "pgpool" {
		t.Fatalf("infer pgpool: got %s/%s", eng, id)
	}
	if _, hpArgs := buildClientCommand("postgres", "pgpool", "haproxy_pgpool", "", "pw"); !strings.Contains(strings.Join(hpArgs, " "), "psql -h haproxy_pgpool -p 5100 -U postgres") {
		t.Fatalf("expected haproxy_pgpool non-pod psql args on 5100, got %v", hpArgs)
	}
	pgpoolMock := &docker.MockCommandRunner{
		Custom: func(_ context.Context, _ string, args ...string) ([]byte, []byte, int, error) {
			if len(args) > 0 && args[0] == "ps" && strings.Contains(strings.Join(args, " "), "name=pgpool") {
				return []byte("haproxy_pgpool\n"), nil, 0, nil
			}
			return nil, nil, 0, nil
		},
	}
	pgCli := docker.NewClientWithRunner(pgpoolMock)
	if ctr, _, _ := resolveEnvContainer(context.Background(), pgCli, cat, "pgpool"); ctr != "pgpool" {
		t.Fatalf("expected pgpool resolution to avoid haproxy_pgpool, got %q", ctr)
	}
	if _, err := resolveExecContainer(context.Background(), pgCli, catalog.Environment{}, "pgpool", "haproxy_pgpool"); err == nil || !strings.Contains(err.Error(), "not running") {
		t.Fatalf("expected clear error when pg_node1 is stopped, got %v", err)
	}
	if _, err := resolveExecContainer(context.Background(), pgCli, catalog.Environment{}, "unknown", "haproxy_custom"); err == nil || !strings.Contains(err.Error(), "proxy without a database client") {
		t.Fatalf("expected clear error for generic haproxy without node container, got %v", err)
	}
	for _, c := range [][3]string{{"mysql_node1", "mysql", "innodb"}, {"mysql97_node1", "mysql", "innodb97"}, {"node1", "postgres", "postgres"}} {
		if e, id := inferEngineAndID(cat, docker.ContainerStatus{Service: c[0], Name: c[0]}); e != c[1] || id != c[2] {
			t.Fatal(c[0], e, id)
		}
	}

	// doctor healthy & missing docker
	mock := &docker.MockCommandRunner{
		Custom: func(_ context.Context, _ string, args ...string) ([]byte, []byte, int, error) {
			if len(args) > 0 && args[0] == "compose" {
				return []byte("Docker Compose version v2.29.0"), nil, 0, nil
			}
			return []byte("27.0.0"), nil, 0, nil
		},
	}
	client, ctx := docker.NewClientWithRunner(mock), context.Background()
	var out bytes.Buffer
	okLook := func(b string) (string, error) { return "/bin/" + b, nil }
	noEnv := func(p string) (os.FileInfo, error) {
		if p == ".env" {
			return nil, os.ErrNotExist
		}
		return os.Stat(tmp)
	}
	origPortBound := doctorPortBound
	doctorPortBound = func(port string) bool { return port == "3306" }
	defer func() { doctorPortBound = origPortBound }()
	if err := runDoctorCmd(ctx, &out, "windows", okLook, noEnv, client); err != nil || !strings.Contains(out.String(), "mdb.cmd") || !strings.Contains(out.String(), "Docker Compose") || !strings.Contains(out.String(), "TRAEFIK_MYSQL_PORT") {
		t.Fatalf("doctor healthy err=%v out=%s", err, out.String())
	}
	out.Reset()
	if err := runDoctorCmd(ctx, &out, "linux", func(string) (string, error) { return "", errors.New("missing") }, noEnv, client); err == nil {
		t.Fatalf("expected error when docker missing")
	}
}

func TestAdminCommands(t *testing.T) {
	cat := catalog.NewCatalog(true)
	mock := &docker.MockCommandRunner{}
	client, ctx := docker.NewClientWithRunner(mock), context.Background()
	if err := runInjectCmd(ctx, client, cat, []string{"employees", "postgres17"}); err != nil {
		t.Fatalf("postgres inject should skip cleanly, got %v", err)
	}
	if err := runInjectCmd(ctx, client, cat, []string{"bad"}); err == nil {
		t.Fatalf("expected unsupported dataset error")
	}

	if s, a, err := planBackupRestore(false, []string{"galera", "--physical"}); err != nil || s != "./scripts/backup_physical.sh" || a[0] != "galera" {
		t.Fatalf("backup plan: s=%s a=%v err=%v", s, a, err)
	}
	if s, a, err := planBackupRestore(true, []string{"repli", "dump.sql.gz"}); err != nil || s != "./scripts/restore_logical.sh" || len(a) != 2 {
		t.Fatalf("restore plan: s=%s a=%v err=%v", s, a, err)
	}
	if s, a, err := planBackupRestore(false, []string{"galera", "--", "-dash-db"}); err != nil || s != "./scripts/backup_logical.sh" || len(a) != 2 || a[1] != "-dash-db" {
		t.Fatalf("dash backup plan: s=%s a=%v err=%v", s, a, err)
	}
	if s, a, err := planBackupRestore(true, []string{"repli", "--physical", "--", "-dump.sql.gz"}); err != nil || s != "./scripts/restore_physical.sh" || len(a) != 2 || a[1] != "-dump.sql.gz" {
		t.Fatalf("dash restore plan: s=%s a=%v err=%v", s, a, err)
	}
	if _, _, err := planBackupRestore(true, []string{"galera", "--", ""}); err == nil {
		t.Fatalf("expected error on blank restore file")
	}
	if _, _, err := planBackupRestore(true, []string{"galera"}); err == nil {
		t.Fatalf("expected error on missing restore file")
	}
	if tgts, err := auditTargets("all"); err != nil || len(tgts) != 3 {
		t.Fatalf("audit all: %v err=%v", tgts, err)
	}
	if _, err := auditTargets("bad"); err == nil {
		t.Fatalf("expected error on bad audit target")
	}

	wd, _ := os.Getwd()
	tmp := t.TempDir()
	_ = os.MkdirAll(filepath.Join(tmp, "reports"), 0755)
	rpt := filepath.Join(tmp, "reports", "r.html")
	_ = os.WriteFile(rpt, []byte("x"), 0644)
	_ = os.Chdir(tmp)
	defer func() { _ = os.Chdir(wd) }()
	if err := runCleanCmd(ctx, client, cat, []string{"reports"}); err != nil {
		t.Fatalf("clean reports: %v", err)
	}
	if _, err := os.Stat(rpt); !os.IsNotExist(err) {
		t.Fatalf("expected report removed")
	}
	if got := wslMountPath(`C:\Users\dev\repo`); got != "/mnt/c/Users/dev/repo" {
		t.Fatalf("wslMountPath: %q", got)
	}
	var mountCalls []string
	winMock := &docker.MockCommandRunner{Custom: func(_ context.Context, name string, a ...string) ([]byte, []byte, int, error) {
		if name != "docker" {
			return nil, nil, 0, nil
		}
		s := strings.Join(a, " ")
		mountCalls = append(mountCalls, s)
		if strings.Contains(s, `source=C:\repo`) {
			return nil, []byte("invalid mount"), 125, errors.New("win path")
		}
		return nil, nil, 0, nil
	}}
	if err := runAlpineCleanup(ctx, docker.NewClientWithRunner(winMock), `C:\repo`, []string{"datadir_01"}); err != nil || len(mountCalls) != 2 || !strings.Contains(mountCalls[1], "type=bind,source=/mnt/c/repo,target=/workspace") {
		t.Fatalf("alpine cleanup fallback: err=%v calls=%v", err, mountCalls)
	}

	oM, oP, oS := injectMaxAttempts, injectPollInterval, streamCommand
	defer func() { injectMaxAttempts, injectPollInterval, streamCommand = oM, oP, oS }()
	var ex error
	var s string
	mock.Custom = func(_ context.Context, _ string, a ...string) ([]byte, []byte, int, error) {
		if a[0] == "exec" && ex != nil {
			return nil, nil, 1, ex
		}
		return []byte("mariadb_01_x\nmariadb_01\n"), nil, 0, nil
	}
	streamCommand = func(_ context.Context, _ []string, _ io.Reader, _, _ io.Writer, n string, a ...string) error {
		s += n + " " + strings.Join(a, " ") + "\n"
		return nil
	}
	run := func(c context.Context) error { return runInjectCmd(c, client, cat, []string{"employees", "repli"}) }
	injectMaxAttempts, injectPollInterval, ex = 2, time.Millisecond, errors.New("down")
	if err := run(ctx); err == nil || !strings.Contains(err.Error(), "after 2 attempts") {
		t.Fatal(err)
	}
	cc, cancel := context.WithCancel(ctx)
	cancel()
	injectPollInterval = time.Second
	if err := run(cc); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	ex = nil
	customDB := filepath.Join(tmp, "custom_db")
	_ = os.MkdirAll(filepath.Join(customDB, "employees"), 0755)
	_ = os.WriteFile(filepath.Join(customDB, "employees", "employees.sql"), []byte("SELECT 1;"), 0644)
	t.Setenv("TEST_DB_DIR", customDB)
	if err := run(ctx); err != nil || !strings.Contains(s, filepath.ToSlash(filepath.Join(customDB, "employees"))+" mariadb_01:/var/tmp/") {
		t.Fatal(err, s)
	}
	s = ""
	_ = os.MkdirAll(filepath.Join(customDB, "sirene"), 0755)
	_ = os.WriteFile(filepath.Join(customDB, "sirene", "load_sirene.sql"), []byte("SELECT 1;"), 0644)
	mock.Custom = func(_ context.Context, _ string, _ ...string) ([]byte, []byte, int, error) {
		return []byte("postgres-17\n"), nil, 0, nil
	}
	if err := runInjectCmd(ctx, client, cat, []string{"sirene", "postgres17"}); err != nil || !strings.Contains(s, "load_sirene.sql") {
		t.Fatalf("pg sirene inject: err=%v s=%s", err, s)
	}
	s = ""
	for _, f := range []string{"sakila-mv-schema.sql", "sakila-mv-data.sql"} {
		_ = os.MkdirAll(filepath.Join(customDB, "sakila"), 0755)
		_ = os.WriteFile(filepath.Join(customDB, "sakila", f), []byte("SELECT 1;"), 0644)
	}
	mock.Custom = func(_ context.Context, _ string, _ ...string) ([]byte, []byte, int, error) {
		return []byte("mysql-9.7\n"), nil, 0, nil
	}
	if err := runInjectCmd(ctx, client, cat, []string{"employees", "mysql97"}); err != nil || !strings.Contains(s, "/var/tmp/sakila") {
		t.Fatalf("mysql97 sakila sub: err=%v s=%s", err, s)
	}
	s = ""
	_ = os.WriteFile("docker-compose-repli.yml", []byte("services: {}\n"), 0644)
	mock.Custom = func(_ context.Context, _ string, a ...string) ([]byte, []byte, int, error) {
		if strings.Contains(strings.Join(a, " "), "{{.Name}}") {
			return []byte("mariadb_01\tmariadb_01\trunning\tUp 1m\t\n"), nil, 0, nil
		}
		return []byte("mariadb_01\nmariadb_02\n"), nil, 0, nil
	}
	streamCommand = func(_ context.Context, _ []string, _ io.Reader, out, _ io.Writer, n string, a ...string) error {
		j := strings.Join(a, " ")
		s += n + " " + j + "\n"
		if strings.Contains(j, " mariadb_02 ") && out != nil {
			_, _ = io.WriteString(out, "0\n")
		} else if out != nil {
			_, _ = io.WriteString(out, "1\n")
		}
		return nil
	}
	if err := runInjectCmd(ctx, client, cat, []string{"employees"}); err != nil || !strings.Contains(s, "mariadb_02:/var/tmp/") {
		t.Fatalf("repli auto-detect+failover: err=%v s=%s", err, s)
	}
	var bOut, bErr bytes.Buffer
	crdbOut := filepath.Join(tmp, "crdb.sql")
	if err := runBackupCmd(ctx, client, cat, []string{"cockroach", "appdb", "--out", crdbOut}, &bOut, &bErr); err != nil || !strings.Contains(bErr.String(), "nodelocal://1/") {
		t.Fatalf("crdb backup: err=%v stderr=%s", err, bErr.String())
	}
	if raw, err := os.ReadFile(crdbOut); err != nil || !strings.Contains(string(raw), "CockroachDB SQL schema export") {
		t.Fatalf("crdb file: err=%v raw=%q", err, raw)
	}
	if err := runRestoreCmd(ctx, client, cat, []string{"cockroach", crdbOut}, &bOut, &bErr); err != nil {
		t.Fatalf("crdb restore: %v", err)
	}
	s = ""
	repliGz := filepath.Join(tmp, "repli.sql.gz")
	if err := runBackupCmd(ctx, client, cat, []string{"repli", "--out", repliGz}, &bOut, &bErr); err != nil || !strings.Contains(s, "mariadb_02 mariadb-dump") {
		t.Fatalf("repli backup failover: err=%v s=%s", err, s)
	}
	s = ""
	if err := runRestoreCmd(ctx, client, cat, []string{"repli", repliGz}, &bOut, &bErr); err != nil || !strings.Contains(s, "mariadb_02 mariadb -uroot") {
		t.Fatalf("repli restore gz: err=%v s=%s", err, s)
	}
	s = ""
	mgOut := filepath.Join(tmp, "m.archive")
	if err := runBackupCmd(ctx, client, cat, []string{"mongo", "--out", mgOut}, &bOut, &bErr); err != nil || !strings.Contains(s, "--tlsCertificateKeyFile") {
		t.Fatalf("mongo backup: err=%v s=%s", err, s)
	}
	if err := runBackupCmd(ctx, client, cat, []string{"mongo", "--out", mgOut + ".gz"}, &bOut, &bErr); err == nil {
		t.Fatalf("expected mongo .gz error")
	}
	s = ""
	if err := runBackupCmd(ctx, client, cat, []string{"galera", "--physical"}, &bOut, &bErr); err != nil || !strings.Contains(s, "backup_physical.sh galera") {
		t.Fatalf("physical backup: err=%v s=%s", err, s)
	}
	if err := runRestoreCmd(ctx, client, cat, []string{"repli", "f.xb", "--physical"}, &bOut, &bErr); err != nil || !strings.Contains(s, "restore_physical.sh repli f.xb") {
		t.Fatalf("physical restore: err=%v s=%s", err, s)
	}
	origExec := backupStreamExec
	defer func() { backupStreamExec = origExec }()
	var calls []string
	backupStreamExec = func(_ context.Context, _ io.Reader, _ io.Writer, _ string, a ...string) ([]byte, int, error) {
		j := strings.Join(a, " ")
		if strings.Contains(j, "--batch") {
			return nil, 0, nil
		}
		calls = append(calls, j)
		if strings.Contains(j, " mariadb-dump ") || strings.Contains(j, " mariadb ") {
			return nil, 127, errors.New("exit 127")
		}
		return nil, 0, nil
	}
	fbOut := filepath.Join(tmp, "fb.sql")
	if err := runBackupCmd(ctx, client, cat, []string{"repli", "--out", fbOut}, &bOut, &bErr); err != nil || len(calls) != 2 || !strings.Contains(calls[1], " mysqldump ") {
		t.Fatalf("mariadb backup fallback: err=%v calls=%v", err, calls)
	}
	calls = nil
	if err := runRestoreCmd(ctx, client, cat, []string{"repli", fbOut}, &bOut, &bErr); err != nil || len(calls) != 2 || !strings.Contains(calls[1], " mysql ") {
		t.Fatalf("mariadb restore fallback: err=%v calls=%v", err, calls)
	}
	failOut := filepath.Join(tmp, "fail.sql")
	backupStreamExec = func(_ context.Context, _ io.Reader, _ io.Writer, _ string, _ ...string) ([]byte, int, error) {
		return nil, 1, errors.New("boom")
	}
	if err := runBackupCmd(ctx, client, cat, []string{"postgres17", "--out", failOut}, &bOut, &bErr); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("expected boom error, got %v", err)
	}
	if _, err := os.Stat(failOut); !os.IsNotExist(err) {
		t.Fatalf("failOut must not exist")
	}
	if tmps, _ := filepath.Glob(filepath.Join(tmp, ".tmp-backup-*")); len(tmps) != 0 {
		t.Fatalf("leftover tmp backups: %v", tmps)
	}
}

func TestBenchRouting(t *testing.T) {
	cat := catalog.NewCatalog(true)
	for _, tc := range []struct{ id, wantStrat, wantArg, wantEnv string }{
		{"mariadb114", "sysbench", "", ""},
		{"galera", "sysbench", "", ""},
		{"mongo", "mongo-script", "", "MONGO_NODE1=mongo1"},
		{"mongo8", "mongo-script", "", "MONGO_NODE1=mongo8_n1"},
		{"postgres17", "pg-optimized-script", "pg17-standalone", ""},
		{"pg-birep", "pg-optimized-script", "pg-birep", ""},
		{"pg18-streaming", "pg-optimized-script", "pg18-async-streaming", ""},
		{"pg19-streaming", "pg-optimized-script", "pg19-async-streaming", ""},
		{"pg19-logical", "pg-optimized-script", "pg19-logical", ""},
		{"pg19-birep", "pg-optimized-script", "pg19-birep", ""},
		{"yt-cluster", "pg-optimized-script", "yt-cluster,yt-cluster-async", ""},
		{"postgres19", "pgbench", "", ""},
		{"postgres18", "pgbench", "", ""},
		{"pg17-baseline", "pgbench", "", ""},
		{"postgres15", "pgbench", "", ""},
		{"postgres16", "pgbench", "", ""},
		{"pgpool", "pgbench", "", ""},
		{"patroni", "pgbench", "", ""},
	} {
		env, ok := cat.Lookup(tc.id)
		if !ok {
			t.Fatalf("missing %s", tc.id)
		}
		p := planBenchmark(env)
		if p.Strategy != tc.wantStrat || p.Arg != tc.wantArg {
			t.Fatalf("%s: got %s/%s, want %s/%s", tc.id, p.Strategy, p.Arg, tc.wantStrat, tc.wantArg)
		}
		if p.Strategy == "pg-optimized-script" && p.Script != "./scripts/bench_pg_optimized_runner.sh" {
			t.Fatalf("%s: unexpected script %s", tc.id, p.Script)
		}
		if tc.wantEnv != "" && (len(p.Env) == 0 || p.Env[0] != tc.wantEnv) {
			t.Fatalf("%s: got env %v, want %s", tc.id, p.Env, tc.wantEnv)
		}
	}

	client, ctx := docker.NewClientWithRunner(&docker.MockCommandRunner{}), context.Background()
	origStream := streamCommand
	defer func() { streamCommand = origStream }()
	var benchCalls []string
	streamCommand = func(_ context.Context, _ []string, _ io.Reader, _, _ io.Writer, name string, args ...string) error {
		benchCalls = append(benchCalls, name+" "+strings.Join(args, " "))
		return nil
	}
	var out, eb bytes.Buffer
	for _, id := range []string{"yt-cluster", "pg18-streaming", "pg19-streaming"} {
		if err := runBenchCmd(ctx, client, cat, []string{id}, &out, &eb); err != nil {
			t.Fatalf("runBenchCmd %s: %v", id, err)
		}
	}
	if len(benchCalls) != 3 || benchCalls[0] != "bash ./scripts/bench_pg_optimized_runner.sh --topologies yt-cluster,yt-cluster-async" || benchCalls[1] != "bash ./scripts/bench_pg_optimized_runner.sh --topologies pg18-async-streaming" || benchCalls[2] != "bash ./scripts/bench_pg_optimized_runner.sh --topologies pg19-async-streaming" {
		t.Fatalf("unexpected benchCalls: %v", benchCalls)
	}
	if err := runBenchCmd(ctx, client, cat, []string{"mysql80"}, &out, &eb); err == nil || !strings.Contains(err.Error(), "2026-04-30") {
		t.Fatalf("expected EOL error for mysql80 bench, got %v", err)
	}
	if err := runBenchCmd(ctx, client, cat, nil, &out, &eb); err == nil {
		t.Fatalf("expected usage error when env omitted")
	}
	if vt, ctr, err := resolveVerifierTarget(ctx, client, cat, "percona84"); err != nil || vt != "mysql" || ctr != "percona-server-8.4" {
		t.Fatalf("resolveVerifierTarget percona84: vt=%s ctr=%s err=%v", vt, ctr, err)
	}
	repTgts := defaultReportTargets(cat)
	joinedRep := " " + strings.Join(repTgts, " ") + " "
	if len(repTgts) != 36 || !strings.Contains(joinedRep, " mysql97 ") || !strings.Contains(joinedRep, " postgres19 ") || !strings.Contains(joinedRep, " pg19-birep ") || !strings.Contains(joinedRep, " yt-cluster ") || strings.Contains(joinedRep, " mysql80 ") {
		t.Fatalf("defaultReportTargets mismatch: len=%d %v", len(repTgts), repTgts)
	}
	if vt, ctr, err := resolveVerifierTarget(ctx, client, cat, "standalone"); err != nil || vt != "standalone" || ctr == "" {
		t.Fatalf("resolveVerifierTarget standalone: vt=%s ctr=%s err=%v", vt, ctr, err)
	}
	if _, err := runMySQLSysbench(ctx, client, "mysql-9.7", "oltp;rm -rf /", "rootpass", 2, time.Second); err == nil {
		t.Fatalf("expected invalid workload error")
	}
	sbOut := "transactions: 100 (50.00 per sec.)\nqueries: 2000 (1000.00 per sec.)\ntotal time: 2.0000s\ntotal number of events: 100\navg: 2.50\n"
	sbMock := &docker.MockCommandRunner{Custom: func(_ context.Context, _ string, a ...string) ([]byte, []byte, int, error) {
		j := strings.Join(a, " ")
		if strings.Contains(j, "command -v sysbench") {
			return nil, nil, 127, errors.New("missing")
		}
		if strings.Contains(j, "inspect -f") {
			return []byte("multi-db-docker-env_db-network \n"), nil, 0, nil
		}
		if strings.Contains(j, "run --rm") {
			return []byte(sbOut), nil, 0, nil
		}
		return []byte("ok\n"), nil, 0, nil
	}}
	if res, err := runMySQLSysbench(ctx, docker.NewClientWithRunner(sbMock), "mysql-9.7", "oltp_read_write", "rootpass", 2, 2*time.Second); err != nil || res.TPS != 50 {
		t.Fatalf("transient sysbench: res=%+v err=%v", res, err)
	}
	csvFile := filepath.Join(t.TempDir(), "bench.csv")
	_ = os.WriteFile(csvFile, []byte("topology,suite,pg_scale,clients,duration_s,tps,qps,lat_avg_ms,lat_stddev_ms,lat_p95_ms,tx_committed,tx_failed,retries_40001,convergence_status,balance_drift,notes\npg17-standalone,A_single_rw,2,8,10,950.5,N/A,7.2,1.0,14.1,9505,0,0,PASS_SINGLE_PRIMARY,0,ok\n"), 0644)
	t.Setenv("BENCH_OUT_CSV", csvFile)
	streamCommand = func(_ context.Context, _ []string, _ io.Reader, w, _ io.Writer, name string, args ...string) error {
		j := strings.Join(args, " ")
		switch {
		case name == "bash" && strings.Contains(j, "bench_pg_optimized_runner.sh"):
			_, _ = io.WriteString(w, "pg-opt progress\n")
		case name == "bash" && strings.Contains(j, "test_perf_mongo.sh light run"):
			_, _ = io.WriteString(w, "  Total Ops : 1200\n  Elapsed   : 2.00s\n  QPS/OPS   : 600.00 ops/sec\n  Error Count : 1\n")
		case name == "docker" && strings.Contains(j, "-c 4"):
			_, _ = io.WriteString(w, "number of transactions actually processed: 800\nlatency average = 5.0 ms\ntps = 400.0\n")
		}
		return nil
	}
	for _, tc := range []struct {
		env, strat, conv string
		tps              float64
		errs             int64
		lat              bool
	}{
		{"mysql97", "sysbench", "OK", 50, 0, true},
		{"postgres18", "pgbench", "OK", 400, 0, true},
		{"postgres19", "pgbench", "OK", 400, 0, true},
		{"postgres17", "pg-optimized-script", "PASS_SINGLE_PRIMARY", 950.5, 0, true},
		{"mongo", "mongo-script", "OK", 600, 1, false},
	} {
		out.Reset()
		eb.Reset()
		if err := runBenchCmd(ctx, docker.NewClientWithRunner(sbMock), cat, []string{tc.env, "--json"}, &out, &eb); err != nil {
			t.Fatalf("%s: %v", tc.env, err)
		}
		var rep bench.BenchReport
		if err := json.Unmarshal(out.Bytes(), &rep); err != nil || rep.Strategy != tc.strat || rep.TPS != tc.tps ||
			rep.Errors != tc.errs || rep.ConvergenceStatus != tc.conv || rep.RawOutput == "" || rep.TotalEvents <= 0 ||
			(tc.lat && rep.LatencyMS.Avg <= 0) || (tc.env == "postgres17" && (len(rep.Suites) != 1 || !strings.Contains(eb.String(), "pg-opt progress"))) ||
			rep.Timestamp == "" || eb.Len() == 0 {
			t.Fatalf("%s: rep=%+v err=%v eb=%q", tc.env, rep, err, eb.String())
		}
	}
}

func TestSetupLintAndTestSuite(t *testing.T) {
	cat, wd, tmp := activeCatalog(), "", t.TempDir()
	wd, _ = os.Getwd()
	for _, rel := range []string{"scripts/yt_cluster/setup_yt_cluster.sh", "tests/test_yt_cluster.sh", "conf/mongo-rs/setup_rs.sh", "tests/test_mongo_rs.sh", "conf/innodb-cluster/setup_cluster.sh", "tests/test_innodb_cluster.sh", "tests/test_pg17_baseline.sh", ".env.example", "docker-compose-pg17-baseline.yml"} {
		p := filepath.Join(tmp, rel)
		_ = os.MkdirAll(filepath.Dir(p), 0755)
		_ = os.WriteFile(p, []byte("ok\n"), 0644)
	}
	_ = os.Chdir(tmp)
	defer func() { _ = os.Chdir(wd) }()

	var out, errBuf bytes.Buffer
	var ran [][]string
	fx := func(_ context.Context, e []string, _ io.Reader, _, _ io.Writer, n string, a ...string) error {
		ran = append(ran, append([]string{strings.Join(e, ","), n}, a...))
		return nil
	}
	t.Setenv("DB_ROOT_PASSWORD", "")
	if err := runSetupCmd(context.Background(), cat, []string{"pg17-baseline"}, &out, &errBuf, fx); err != nil || !strings.Contains(out.String(), "No setup script") {
		t.Fatalf("pg17 setup: %v %s", err, out.String())
	}
	if err := runSetupCmd(context.Background(), cat, []string{"yt-cluster"}, &out, &errBuf, fx); err != nil || ran[0][2] != "scripts/yt_cluster/setup_yt_cluster.sh" || !strings.Contains(ran[0][0], "DB_ROOT_PASSWORD=rootpass") {
		t.Fatalf("yt setup: %v %v", err, ran)
	}
	ran = nil
	if err := runSetupCmd(context.Background(), cat, []string{"mongo8"}, &out, &errBuf, fx); err != nil || len(ran) != 1 || strings.Join(ran[0][2:], " ") != "conf/mongo-rs/setup_rs.sh mongo8_n1 mongo8_n2 mongo8_n3" || !strings.Contains(ran[0][0], "MONGO_NODES=mongo8_n1 mongo8_n2 mongo8_n3") {
		t.Fatalf("mongo8 setup: %v %v", err, ran)
	}
	ran = nil
	if err := runSetupCmd(context.Background(), cat, []string{"innodb97"}, &out, &errBuf, fx); err != nil || len(ran) != 1 || strings.Join(ran[0][2:], " ") != "conf/innodb-cluster/setup_cluster.sh mysql97_node1 mysql97_node2 mysql97_node3" || !strings.Contains(ran[0][0], "INNODB_NODES=mysql97_node1 mysql97_node2 mysql97_node3") {
		t.Fatalf("innodb97 setup: %v %v", err, ran)
	}
	if err := runSetupCmd(context.Background(), cat, []string{"mysql80"}, &out, &errBuf, fx); err == nil {
		t.Fatal("expected EOL")
	}

	mock := &docker.MockCommandRunner{Custom: func(_ context.Context, _ string, a ...string) ([]byte, []byte, int, error) {
		j := strings.Join(a, " ")
		if strings.Contains(j, "rs.status()") {
			return []byte(`{"members":[{"health":1,"state":1,"stateStr":"PRIMARY"},{"health":1,"state":2},{"health":1,"state":2}]}`), nil, 0, nil
		}
		if strings.Contains(j, "replication_group_members") {
			return []byte("ONLINE 3\n"), nil, 0, nil
		}
		if strings.Contains(j, "yt_info") {
			return []byte("Node 1, Working, Leader\nNode 2, Working\nNode 3, Working\n"), nil, 0, nil
		}
		return []byte("1\n"), nil, 0, nil
	}}
	client := docker.NewClientWithRunner(mock)
	out.Reset()
	if err := runLintCmd(context.Background(), client, &out, &errBuf); err != nil || !strings.Contains(out.String(), "bash -n passed") || !strings.Contains(out.String(), "docker-compose-pg17-baseline.yml") {
		t.Fatalf("lint: %v %s", err, out.String())
	}
	if got := strings.Join(mock.Calls[len(mock.Calls)-1], " "); !strings.Contains(got, "--env-file .env.example -f docker-compose-pg17-baseline.yml config -q") {
		t.Fatalf("lint args: %s", got)
	}

	out.Reset()
	ran = nil
	if err := runTestCmd(context.Background(), client, cat, []string{"yt-cluster", "--suite"}, &out, &errBuf, fx); err != nil || !strings.Contains(out.String(), `"HEALTHY"`) || ran[0][2] != "tests/test_yt_cluster.sh" || !strings.Contains(ran[0][0], "DB_ROOT_PASSWORD=rootpass") {
		t.Fatalf("test --suite: %v %s %v", err, out.String(), ran)
	}
	ran = nil
	if err := runTestCmd(context.Background(), client, cat, []string{"mongo8", "--suite"}, &out, &errBuf, fx); err != nil || len(ran) != 1 || strings.Join(ran[0][2:], " ") != "tests/test_mongo_rs.sh mongo8_n1 mongo8_n2 mongo8_n3" || !strings.Contains(ran[0][0], "MONGO_NODES=mongo8_n1 mongo8_n2 mongo8_n3") {
		t.Fatalf("mongo8 test --suite: %v %v", err, ran)
	}
	ran = nil
	if err := runTestCmd(context.Background(), client, cat, []string{"innodb97", "--suite"}, &out, &errBuf, fx); err != nil || len(ran) != 1 || strings.Join(ran[0][2:], " ") != "tests/test_innodb_cluster.sh mysql97_node1 mysql97_node2 mysql97_node3" || !strings.Contains(ran[0][0], "INNODB_NODES=mysql97_node1 mysql97_node2 mysql97_node3") || !strings.Contains(ran[0][0], "INNODB_PRIMARY=mysql97_node1") {
		t.Fatalf("innodb97 test --suite: %v %v", err, ran)
	}
	out.Reset()
	ran = nil
	if err := runTestCmd(context.Background(), client, cat, []string{"pg17-baseline", "--suite"}, &out, &errBuf, fx); err != nil || len(ran) != 1 || ran[0][2] != "tests/test_pg17_baseline.sh" {
		t.Fatalf("pg17-baseline test --suite: %v %v", err, ran)
	}
	if err := runTestCmd(context.Background(), client, cat, []string{"mysql84", "--suite"}, &out, &errBuf, fx); err == nil {
		t.Fatal("expected missing suite")
	}

	oTM, oTP := testReadyMaxAttempts, testReadyPollInterval
	defer func() { testReadyMaxAttempts, testReadyPollInterval = oTM, oTP }()
	testReadyMaxAttempts, testReadyPollInterval = 3, time.Millisecond
	var attempts int
	readyMock := &docker.MockCommandRunner{Custom: func(_ context.Context, _ string, a ...string) ([]byte, []byte, int, error) {
		if len(a) > 0 && a[0] == "exec" {
			attempts++
			if attempts == 1 {
				return nil, []byte("starting"), 1, errors.New("not ready")
			}
		}
		return []byte("1\n"), nil, 0, nil
	}}
	out.Reset()
	if err := runTestCmd(context.Background(), docker.NewClientWithRunner(readyMock), cat, []string{"mariadb114"}, &out, &errBuf, fx); err != nil || attempts < 2 || !strings.Contains(out.String(), `"HEALTHY"`) {
		t.Fatalf("standalone readiness wait: err=%v attempts=%d out=%s", err, attempts, out.String())
	}
}

func TestRunReportCmd_AggregateOffline(t *testing.T) {
	base := t.TempDir()
	wd, _ := os.Getwd()
	_ = os.Chdir(base)
	t.Cleanup(func() { _ = os.Chdir(wd) })
	b, d := filepath.Join(base, "b"), filepath.Join(base, "r")
	_, _ = os.MkdirAll(b, 0755), os.MkdirAll(d, 0755)
	w := func(p, s string) { _ = os.WriteFile(p, []byte(s), 0755) }
	w(filepath.Join(b, "docker"), "#!/bin/sh\nexit 99\n")
	w(filepath.Join(b, "docker.cmd"), "@exit /b 99\r\n")
	t.Setenv("PATH", b+string(os.PathListSeparator)+os.Getenv("PATH"))
	w(filepath.Join(d, "a.html"), `<title>Suite A</title>status: 'PASS'`)
	w(filepath.Join(d, "b.json"), `{"name":"Suite B","passed":2}`)
	w(filepath.Join(d, "latest_aggregated_report.html"), `FAILED`)
	var out, eb bytes.Buffer
	if ok, err := runReportAggregateCmd([]string{"--aggregate", "--reports-dir", d, "--json", filepath.Join(d, "s.json")}, &out, &eb); !ok || err != nil { t.Fatalf("%v %v", ok, err) }
	if buf, err := os.ReadFile(filepath.Join(d, "latest_aggregated_report.html")); err != nil || !strings.Contains(string(buf), "Suite A") || !strings.Contains(string(buf), "Suite B") { t.Fatal(err) }
	if m, _ := filepath.Glob(filepath.Join(d, "test_all_aggregated_*.html")); len(m) != 1 { t.Fatal(m) }
	if ok, err := runReportAggregateCmd([]string{"--aggregate", "--reports-dir", d, "--html", filepath.Join("out", "r.html")}, &out, &eb); !ok || err != nil { t.Fatal(err) }
	if _, err := os.Stat(filepath.Join(base, "out", "r.html")); err != nil { t.Fatal(err) }
	if ok, err := runReportAggregateCmd([]string{"galera"}, &out, &eb); ok || err != nil { t.Fatalf("%v %v", ok, err) }
	for _, h := range []string{"-h", "--help"} {
		eb.Reset()
		if ok, err := runReportAggregateCmd([]string{h}, &out, &eb); !ok || err != nil || !strings.Contains(eb.String(), "-aggregate") {
			t.Fatalf("help %s: ok=%v err=%v stderr=%s", h, ok, err, eb.String())
		}
	}
}

func TestCLIHelpFlagsReturnNil(t *testing.T) {
	ctx, cat, client := context.Background(), activeCatalog(), docker.NewClientWithRunner(&docker.MockCommandRunner{})
	for _, tc := range []struct {
		name string
		fn   func(io.Writer, io.Writer, string) error
	}{
		{"bench", func(o, e io.Writer, h string) error { return runBenchCmd(ctx, client, cat, []string{h}, o, e) }},
		{"status", func(o, _ io.Writer, h string) error { return runStatusCmd(ctx, client, cat, []string{h}, o) }},
		{"catalog", func(o, _ io.Writer, h string) error { return runCatalogCmd([]string{h}, cat, o) }},
		{"logs", func(o, _ io.Writer, h string) error { return runLogsCmd(ctx, client, cat, []string{h}, o) }},
		{"backup", func(o, e io.Writer, h string) error { return runBackupCmd(ctx, client, cat, []string{h}, o, e) }},
		{"restore", func(o, e io.Writer, h string) error { return runRestoreCmd(ctx, client, cat, []string{h}, o, e) }},
		{"test", func(o, e io.Writer, h string) error { return runTestCmd(ctx, client, cat, []string{h}, o, e, nil) }},
		{"ui", func(o, e io.Writer, h string) error { return runUICmd(ctx, "2.7.0", []string{h}, o, e) }},
		{"images", func(o, _ io.Writer, h string) error { return runImagesCmd(ctx, client, []string{h}, o) }},
		{"images list", func(o, _ io.Writer, h string) error { return runImagesCmd(ctx, client, []string{"list", h}, o) }},
		{"report", func(o, e io.Writer, h string) error { _, err := runReportCmd([]string{h}, o, e); return err }},
	} {
		for _, h := range []string{"--help", "-h"} {
			var o, e bytes.Buffer
			if err := tc.fn(&o, &e, h); err != nil || e.Len() != 0 || !strings.Contains(o.String(), "mdb "+tc.name) {
				t.Fatalf("%s %s: err=%v stderr=%q out=%q", tc.name, h, err, e.String(), o.String())
			}
		}
	}
	var o, e bytes.Buffer
	if err := runBenchCmd(ctx, client, cat, []string{"--bogus"}, &o, &e); err == nil {
		t.Fatal("expected error for --bogus")
	}
}
