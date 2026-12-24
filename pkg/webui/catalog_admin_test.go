package webui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type catCall struct {
	name  string
	args  []string
	stdin string
}

type catMockRunner struct {
	mu    sync.Mutex
	t     *testing.T
	calls []catCall
	fn    func(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, []byte, int, error)
}

func (m *catMockRunner) Run(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, []byte, int, error) {
	// Enforce Windows docker.cmd safety: never pass semicolons or double quotes in docker args.
	if name == "docker" {
		for _, a := range args {
			if strings.ContainsAny(a, `;"`) {
				m.t.Errorf("unsafe Windows docker.cmd arg %q in %v", a, args)
			}
		}
	}
	m.mu.Lock()
	m.calls = append(m.calls, catCall{name: name, args: append([]string(nil), args...), stdin: string(stdin)})
	m.mu.Unlock()
	if m.fn != nil {
		return m.fn(ctx, stdin, name, args...)
	}
	return nil, nil, 0, nil
}

func (m *catMockRunner) snapshotCalls() []catCall {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]catCall(nil), m.calls...)
}

const sampleDockerPS = "" +
	"mysql_node1\tmysql:8.4\trunning\tUp 10m\t0.0.0.0:4411->3306/tcp\tcom.docker.compose.project=multi-db-docker-env,com.docker.compose.service=mysql_node1,com.docker.compose.project.config_files=/repo/docker-compose-innodb-cluster.yml\n" +
	"mysql_node2\tmysql:8.4\trunning\tUp 10m\t0.0.0.0:4412->3306/tcp\tcom.docker.compose.project=multi-db-docker-env,com.docker.compose.service=mysql_node2,com.docker.compose.project.config_files=/repo/docker-compose-innodb-cluster.yml\n" +
	"haproxy_innodb\thaproxy:lts\trunning\tUp 10m\t0.0.0.0:6446->6446/tcp\tcom.docker.compose.project=multi-db-docker-env,com.docker.compose.service=haproxy_innodb,com.docker.compose.project.config_files=/repo/docker-compose-innodb-cluster.yml\n" +
	"multi-db-docker-env-galera_01-1\tmariadb_ssh:004\trunning\tUp 5m\t3511->3306/tcp\tcom.docker.compose.project=multi-db-docker-env,com.docker.compose.service=galera_01,com.docker.compose.project.config_files=/repo/docker-compose-galera.yml\n" +
	"mariadb_01\tmariadb_ssh:004\trunning\tUp 5m\t3411->3306/tcp\tcom.docker.compose.project=multi-db-docker-env,com.docker.compose.service=mariadb_01,com.docker.compose.project.config_files=/repo/docker-compose-repli.yml\n" +
	"mariadb_02\tmariadb_ssh:004\trunning\tUp 5m\t3412->3306/tcp\tcom.docker.compose.project=multi-db-docker-env,com.docker.compose.service=mariadb_02,com.docker.compose.project.config_files=/repo/docker-compose-repli.yml\n" +
	"percona-server-8.4\tpercona:8.4\trunning\tUp 3m\t3306/tcp\tcom.docker.compose.project=multi-db-docker-env,com.docker.compose.service=percona84,com.docker.compose.project.config_files=/repo/docker-compose.yml\n" +
	"mysql-8.4\tmysql:8.4\trunning\tUp 3m\t3306/tcp\tcom.docker.compose.project=multi-db-docker-env,com.docker.compose.service=mysql84,com.docker.compose.project.config_files=/repo/docker-compose.yml\n" +
	"node1\tpatroni:17\trunning\tUp 8m\t5432/tcp\tcom.docker.compose.project=multi-db-docker-env,com.docker.compose.service=node1,com.docker.compose.project.config_files=/repo/docker-compose-patroni.yml\n" +
	"node2\tpatroni:17\texited\tExited (0)\t\tcom.docker.compose.project=multi-db-docker-env,com.docker.compose.service=node2,com.docker.compose.project.config_files=/repo/docker-compose-patroni.yml\n" +
	"etcd1\tetcd:3.5\trunning\tUp 8m\t2379/tcp\tcom.docker.compose.project=multi-db-docker-env,com.docker.compose.service=etcd1,com.docker.compose.project.config_files=/repo/docker-compose-patroni.yml\n" +
	"pg_node1\tpostgres:19\trunning\tUp 4m\t5611->5432/tcp\tcom.docker.compose.project=multi-db-docker-env,com.docker.compose.service=pg_node1,com.docker.compose.project.config_files=/repo/docker-compose-pgpool.yml\n" +
	"pg_node2\tpostgres:19\trunning\tUp 4m\t\tcom.docker.compose.service=pg_node2,com.docker.compose.project.config_files=docker-compose-pgpool.yml\n" +
	"pg_node3\tpostgres:19\trunning\tUp 4m\t\tcom.docker.compose.service=pg_node3,com.docker.compose.project.config_files=docker-compose-pgpool.yml\n" +
	"pgpool\tmulti-db-pgpool:latest\trunning\tUp 4m\t9999->9999/tcp\tcom.docker.compose.project=multi-db-docker-env,com.docker.compose.service=pgpool,com.docker.compose.project.config_files=/repo/docker-compose-pgpool.yml\n" +
	"mongo1\tmongo:7.0\trunning\tUp 6m\t27411->27017/tcp\tcom.docker.compose.project=multi-db-docker-env,com.docker.compose.service=mongo1,com.docker.compose.project.config_files=/repo/docker-compose-mongo-rs.yml\n" +
	"crdb_node1\tcockroach:25.4\trunning\tUp 6m\t15481->26257/tcp\tcom.docker.compose.project=multi-db-docker-env,com.docker.compose.service=crdb_node1,com.docker.compose.project.config_files=/repo/docker-compose-cockroach.yml\n" +
	"yb_node1\tyugabyte:2026.1\trunning\tUp 6m\t15471->5433/tcp\tcom.docker.compose.project=multi-db-docker-env,com.docker.compose.service=yb_node1,com.docker.compose.project.config_files=/repo/docker-compose-yugabyte.yml\n" +
	"tradingai\ttradingai:latest\trunning\tUp 1h\t\tcom.docker.compose.project=tradingai,com.docker.compose.service=tradingai,com.docker.compose.project.config_files=/other/TradingAI/docker-compose.yml\n" +
	"pg_formation_bouncer\tpgbouncer\trunning\tUp 1h\t\tcom.docker.compose.project=docker,com.docker.compose.service=pg-bouncer,com.docker.compose.project.config_files=/other/training/docker-compose.yml\n"

func doCatReq(h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	var rBody *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rBody = bytes.NewReader(b)
	} else {
		rBody = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, rBody)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func waitCatJobDone(t *testing.T, h http.Handler, id string) CatalogJob {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		rec := doCatReq(h, http.MethodGet, "/api/catalog/jobs/"+id, nil)
		if rec.Code == http.StatusOK {
			var j CatalogJob
			if json.Unmarshal(rec.Body.Bytes(), &j) == nil && j.Status != "running" {
				return j
			}
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for catalog job %s", id)
	return CatalogJob{}
}

func newMultiEngineMock(t *testing.T) *catMockRunner {
	return &catMockRunner{t: t, fn: func(_ context.Context, stdin []byte, name string, args ...string) ([]byte, []byte, int, error) {
		if name == "docker" && len(args) > 0 && args[0] == "ps" {
			return []byte(sampleDockerPS), nil, 0, nil
		}
		if name == "docker" && len(args) > 0 && args[0] == "logs" {
			return []byte("line1 ok\n"), []byte("warn supersecret-pw detail\n"), 0, nil
		}
		if name == "docker" && len(args) > 0 && (args[0] == "start" || args[0] == "stop" || args[0] == "restart") {
			return []byte(args[len(args)-1] + "\n"), nil, 0, nil
		}
		joined := strings.Join(args, " ")
		in := string(stdin)
		if strings.Contains(joined, "patronictl") {
			return []byte("Successfully switched over to node2\n"), nil, 0, nil
		}
		// Simulate mariadb binary missing on galera fallback test.
		if strings.Contains(joined, "multi-db-docker-env-galera_01-1 mariadb") {
			return nil, []byte("exec: \"mariadb\": executable file not found"), 127, errors.New("exit 127")
		}
		if strings.Contains(joined, "mongosh") {
			if !strings.Contains(joined, "--tlsCAFile /etc/ssl/mongo/ca.pem") {
				t.Fatalf("missing mongo CA: %s", joined)
			}
			if strings.Contains(in, "rs.stepDown") {
				return []byte("{ ok: 1 }\n"), nil, 0, nil
			}
			if strings.Contains(in, "db.hello()") {
				return []byte(`__MDB__{"v":"7.0.14","p":true,"s":false,"d":["admin","app"],"r":{"rs_set":"rs0","rs_members":"3"}}` + "\n"), nil, 0, nil
			}
			return []byte("{ ok: 1 }\n"), nil, 0, nil
		}
		if strings.Contains(joined, "/cockroach/cockroach") {
			if strings.Contains(in, "SHOW DATABASES") {
				return []byte("version\nCockroachDB v25.4.0\ndatabase_name\towner\ndefaultdb\troot\nlabdb\troot\nsystem\troot\n"), nil, 0, nil
			}
			return []byte("val\n42\n"), nil, 0, nil
		}
		if strings.Contains(joined, "ysqlsh") || strings.Contains(joined, "psql") {
			if strings.Contains(in, "SHOW pool_nodes") {
				return []byte("node_id\thostname\tstatus\n0\tpg_node1\tup\n1\tpg_node2\tup\n"), nil, 0, nil
			}
			if strings.Contains(in, "pg_promote") {
				return []byte("t\n"), nil, 0, nil
			}
			if strings.Contains(in, "primary_conninfo") && !strings.Contains(in, "ALTER SYSTEM") {
				return []byte("user=repli_user password=pgpoolpass host=pg_node1 port=5432\n"), nil, 0, nil
			}
			if strings.Contains(in, "pg_is_in_recovery") {
				if strings.Contains(in, "server_version") {
					return []byte("17.4\tf\t2\tpostgres,labdb\n"), nil, 0, nil
				}
				if strings.Contains(joined, "pg_node2") || strings.Contains(joined, "pg_node3") {
					return []byte("t\n"), nil, 0, nil
				}
				return []byte("f\n"), nil, 0, nil
			}
			return []byte("ok\n1\n"), nil, 0, nil
		}
		// MySQL / MariaDB / Percona mock responses.
		if strings.Contains(in, "SELECT @@server_uuid") {
			return []byte("@@server_uuid\n11111111-2222-3333-4444-555555555555\n"), nil, 0, nil
		}
		if strings.Contains(in, "group_replication_set_as_primary") {
			return []byte("res\nPrimary server switched\n"), nil, 0, nil
		}
		if strings.Contains(in, "replication_group_members") {
			if strings.Contains(joined, "mysql_node2") {
				return []byte("MEMBER_ROLE\tMEMBER_STATE\nSECONDARY\tONLINE\n"), nil, 0, nil
			}
			return []byte("MEMBER_ROLE\tMEMBER_STATE\nPRIMARY\tONLINE\n"), nil, 0, nil
		}
		if strings.Contains(in, "wsrep_cluster_size") {
			return []byte("Variable_name\tValue\nwsrep_cluster_size\t3\nwsrep_local_state_comment\tSynced\n"), nil, 0, nil
		}
		if strings.Contains(in, "SHOW REPLICA STATUS") {
			if strings.Contains(joined, "mariadb_02") {
				return []byte("Replica_IO_Running\tReplica_SQL_Running\tSeconds_Behind_Source\nYes\tYes\t0\n"), nil, 0, nil
			}
			return []byte(""), nil, 0, nil
		}
		if strings.Contains(in, "SELECT @@log_slave_updates") {
			return []byte("1\n"), nil, 0, nil
		}
		if strings.Contains(in, "SELECT @@version") {
			return []byte("v\tro\tdbs\n8.4.5\t0\tsakila,app\n"), nil, 0, nil
		}
		return []byte("id\tname\n1\talpha\n2\tbeta\n"), nil, 0, nil
	}}
}

func TestCatalogDiscoveryAndIsolation(t *testing.T) {
	r := newMultiEngineMock(t)
	srv := NewServer(Config{Env: "innodb", Password: "supersecret-pw", Runner: r})
	rec := doCatReq(srv.Handler(), http.MethodGet, "/api/catalog/solutions", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("solutions status: %d %s", rec.Code, rec.Body.String())
	}
	var resp CatalogSolutionsResp
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Total < 31 || len(resp.Engines) != 7 {
		t.Fatalf("unexpected catalog totals: total=%d engines=%v", resp.Total, resp.Engines)
	}
	if resp.RunningCount != 10 {
		t.Fatalf("expected 10 running solutions, got %d", resp.RunningCount)
	}
	// Verify unrelated host containers never leak into any catalog solution.
	for _, sol := range resp.Solutions {
		for _, c := range sol.Containers {
			if c.Name == "tradingai" || c.Name == "pg_formation_bouncer" {
				t.Fatalf("unrelated container %s leaked into %s", c.Name, sol.ID)
			}
		}
		if sol.ID == "innodb" && (!sol.SupportsGRAdmin || !sol.SupportsSwitchover || sol.RunningContainers != 3) {
			t.Fatalf("innodb metadata mismatch: %+v", sol)
		}
		if sol.ID == "patroni" && (len(sol.Containers) != 3 || sol.RunningContainers != 2) {
			t.Fatalf("patroni containers mismatch (must include stopped node2): %+v", sol.Containers)
		}
	}
	// Confirm single docker ps invocation (no N+1 calls).
	if len(r.snapshotCalls()) != 1 {
		t.Fatalf("expected 1 docker ps call, got %d", len(r.snapshotCalls()))
	}
}

func TestSolutionAllSevenEngines(t *testing.T) {
	r := newMultiEngineMock(t)
	srv := NewServer(Config{Env: "innodb", Password: "supersecret-pw", MaxRows: 1, Runner: r})
	h := srv.Handler()

	cases := []struct {
		env, ctr, role string
	}{
		{"innodb", "mysql_node1", "PRIMARY"},
		{"galera", "multi-db-docker-env-galera_01-1", "GALERA"},
		{"repli", "mariadb_02", "REPLICA"},
		{"percona84", "percona-server-8.4", "STANDALONE"},
		{"patroni", "node1", "PRIMARY"},
		{"pgpool", "pgpool", "PGPOOL"},
		{"mongo", "mongo1", "PRIMARY"},
		{"cockroach", "crdb_node1", "RAFT"},
		{"yugabyte", "yb_node1", "RAFT"},
	}
	for _, tc := range cases {
		stRec := doCatReq(h, http.MethodGet, "/api/solution/"+tc.env+"/status", nil)
		if stRec.Code != http.StatusOK {
			t.Fatalf("%s status: %d %s", tc.env, stRec.Code, stRec.Body.String())
		}
		var st SolutionStatusResp
		if err := json.Unmarshal(stRec.Body.Bytes(), &st); err != nil {
			t.Fatalf("%s decode: %v", tc.env, err)
		}
		foundRole := ""
		for _, n := range st.Nodes {
			if n.Container == tc.ctr {
				foundRole = n.Role
			}
		}
		if foundRole != tc.role {
			t.Fatalf("%s/%s role: got %q, want %q", tc.env, tc.ctr, foundRole, tc.role)
		}
	}
	// Verify YugabyteDB translated container underscore to hostname hyphen during status probe.
	sawYBHost := false
	for _, c := range r.snapshotCalls() {
		if strings.Contains(strings.Join(c.args, " "), "ysqlsh -h yb-node1 -p 5433") {
			sawYBHost = true
		}
	}
	if !sawYBHost {
		t.Fatal("expected ysqlsh to target hyphenated host yb-node1")
	}
}

func TestCatalogLifecycleAndJobs(t *testing.T) {
	origBin := catMDBBinary
	catMDBBinary = func() string { return "mdb-test" }
	defer func() { catMDBBinary = origBin }()

	block := make(chan struct{})
	r := &catMockRunner{t: t, fn: func(_ context.Context, _ []byte, name string, args ...string) ([]byte, []byte, int, error) {
		if len(args) >= 2 && args[0] == "up" && args[1] == "galera" {
			<-block
		}
		return []byte("ok supersecret-pw " + name + " " + strings.Join(args, " ") + "\n"), nil, 0, nil
	}}
	srv := NewServer(Config{Env: "innodb", Password: "supersecret-pw", Runner: r})
	h := srv.Handler()

	// Reject EOL, unknown, invalid action, and unconfirmed down/delete.
	for _, body := range []map[string]any{
		{"env": "mysql80", "action": "up"},
		{"env": "nonexistent", "action": "up"},
		{"env": "galera", "action": "explode"},
		{"env": "galera", "action": "down", "confirm": false},
		{"env": "galera", "action": "delete", "confirm": false},
	} {
		if rec := doCatReq(h, http.MethodPost, "/api/catalog/lifecycle", body); rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for %v, got %d", body, rec.Code)
		}
	}
	// Concurrent job lock (409) on same env.
	rec := doCatReq(h, http.MethodPost, "/api/catalog/lifecycle", map[string]any{"env": "galera", "action": "up"})
	if rec.Code != http.StatusAccepted {
		t.Fatalf("up galera: %d %s", rec.Code, rec.Body.String())
	}
	var job1 CatalogJob
	_ = json.Unmarshal(rec.Body.Bytes(), &job1)
	if dup := doCatReq(h, http.MethodPost, "/api/catalog/lifecycle", map[string]any{"env": "galera", "action": "test"}); dup.Code != http.StatusConflict {
		t.Fatalf("expected 409 concurrent lifecycle lock, got %d", dup.Code)
	}
	close(block)
	done1 := waitCatJobDone(t, h, job1.ID)
	if done1.Status != "succeeded" || strings.Contains(strings.Join(done1.Logs, "\n"), "supersecret-pw") {
		t.Fatalf("job1 failed or leaked secret: %+v", done1)
	}

	// Test stop, restart, and confirmed delete on standalone and cluster envs.
	for _, tc := range []map[string]any{
		{"env": "mysql84", "action": "stop"},
		{"env": "mysql84", "action": "restart"},
		{"env": "galera", "action": "delete", "confirm": true},
		{"env": "galera", "action": "down", "confirm": true},
	} {
		rec := doCatReq(h, http.MethodPost, "/api/catalog/lifecycle", tc)
		if rec.Code != http.StatusAccepted {
			t.Fatalf("%v: got %d %s", tc, rec.Code, rec.Body.String())
		}
		var j CatalogJob
		_ = json.Unmarshal(rec.Body.Bytes(), &j)
		if done := waitCatJobDone(t, h, j.ID); done.Status != "succeeded" {
			t.Fatalf("%v job status: %+v", tc, done)
		}
	}
	if rec := doCatReq(h, http.MethodGet, "/api/catalog/jobs/missing", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("missing job must 404, got %d", rec.Code)
	}
	if rec := doCatReq(h, http.MethodGet, "/api/catalog/jobs", nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), job1.ID) {
		t.Fatalf("jobs list mismatch: %d %s", rec.Code, rec.Body.String())
	}
}

func TestSolutionLogsNodeAndSwitchover(t *testing.T) {
	r := newMultiEngineMock(t)
	srv := NewServer(Config{Env: "innodb", Password: "supersecret-pw", Runner: r})
	h := srv.Handler()

	// Logs with tail clamping & secret redaction.
	lRec := doCatReq(h, http.MethodGet, "/api/solution/patroni/logs?container=node1&tail=999", nil)
	if lRec.Code != http.StatusOK || strings.Contains(lRec.Body.String(), "supersecret-pw") || !strings.Contains(lRec.Body.String(), `"tail":300`) {
		t.Fatalf("logs mismatch: %d %s", lRec.Code, lRec.Body.String())
	}

	// Node action: start on stopped container node2, stop requiring confirm.
	if rec := doCatReq(h, http.MethodPost, "/api/solution/patroni/node-action", map[string]any{"container": "node2", "action": "start"}); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok":true`) {
		t.Fatalf("start stopped node2 failed: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doCatReq(h, http.MethodPost, "/api/solution/patroni/node-action", map[string]any{"container": "node1", "action": "stop", "confirm": false}); rec.Code != http.StatusBadRequest {
		t.Fatalf("unconfirmed stop must 400, got %d", rec.Code)
	}

	// Switchover: Patroni, Mongo, InnoDB GR, and unsupported standalone.
	for _, tc := range []struct {
		env, target string
		wantSupp    bool
	}{
		{"patroni", "node1", true},
		{"mongo", "", true},
		{"innodb", "", true},
		{"repli", "mariadb_02", true},
		{"pgpool", "pg_node2", true},
		{"mysql84", "", false},
	} {
		rec := doCatReq(h, http.MethodPost, "/api/solution/"+tc.env+"/switchover", map[string]any{"target": tc.target, "confirm": true})
		if rec.Code != http.StatusOK {
			t.Fatalf("switchover %s: %d %s", tc.env, rec.Code, rec.Body.String())
		}
		var out struct {
			OK        bool `json:"ok"`
			Supported bool `json:"supported"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		if out.Supported != tc.wantSupp || (tc.wantSupp && !out.OK) {
			t.Fatalf("switchover %s unexpected: %+v %s", tc.env, out, rec.Body.String())
		}
	}
	var calls strings.Builder
	for _, c := range r.snapshotCalls() {
		calls.WriteString(strings.Join(c.args, " ") + "|" + c.stdin + "\n")
	}
	for _, w := range []string{"SELECT @@log_slave_updates;", "STOP REPLICA;", "CHANGE MASTER TO MASTER_HOST='mariadb_02'"} {
		if !strings.Contains(calls.String(), w) {
			t.Fatalf("missing %q", w)
		}
	}
	for _, w := range []string{"pg_promote(true, 15)", "ON_ERROR_STOP on", "ALTER SYSTEM SET primary_conninfo", "stop pg_node1", "start pg_node1", "restart pgpool", "standby.signal", "postgres:19", "/var/lib/postgresql/19/docker"} {
		if !strings.Contains(calls.String(), w) {
			t.Fatalf("missing %q", w)
		}
	}
	if rec := doCatReq(h, http.MethodPost, "/api/solution/repli/switchover", map[string]any{"target": "bogus", "confirm": true}); rec.Code != 400 {
		t.Fatalf("repli bogus: %d", rec.Code)
	}
	if rec := doCatReq(h, http.MethodPost, "/api/solution/repli/switchover", map[string]any{"target": "mariadb_01", "confirm": true}); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"ok":false`) {
		t.Fatalf("repli primary: %d %s", rec.Code, rec.Body.String())
	}
	for _, tc := range [][2]string{{"bogus", "400"}, {"pgpool", "400"}, {"pg_node1", "target is already primary"}} {
		rec := doCatReq(h, http.MethodPost, "/api/solution/pgpool/switchover", map[string]any{"target": tc[0], "confirm": true})
		if (tc[1] == "400" && rec.Code != 400) || (tc[1] != "400" && (rec.Code != 200 || !strings.Contains(rec.Body.String(), tc[1]))) {
			t.Fatalf("pgpool %v: %d %s", tc, rec.Code, rec.Body.String())
		}
	}
	orig := r.fn
	lsuOff := true
	r.fn = func(ctx context.Context, in []byte, n string, a ...string) ([]byte, []byte, int, error) {
		if lsuOff && strings.Contains(string(in), "SELECT @@log_slave_updates") {
			return []byte("0\n"), nil, 0, nil
		}
		if !lsuOff && strings.Contains(string(in), "CHANGE MASTER TO") {
			return nil, []byte("err replipass supersecret-pw"), 1, errors.New("exit 1")
		}
		return orig(ctx, in, n, a...)
	}
	for _, mode := range []bool{true, false} {
		lsuOff = mode
		rec := doCatReq(h, http.MethodPost, "/api/solution/repli/switchover", map[string]any{"target": "mariadb_02", "confirm": true})
		if out := rec.Body.String(); rec.Code != 200 || !strings.Contains(out, `"ok":false`) || strings.Contains(out, "replipass") || strings.Contains(out, "supersecret-pw") {
			t.Fatalf("repli fail(%v): %d %s", mode, rec.Code, out)
		}
	}
	rbStart := false
	r.fn = func(ctx context.Context, in []byte, n string, a ...string) ([]byte, []byte, int, error) {
		if n == "docker" && strings.Join(a, " ") == "start pg_node1" {
			rbStart = true
		}
		if strings.Contains(string(in), "pg_promote(") {
			return nil, []byte("err pgpoolpass supersecret-pw"), 1, errors.New("exit 1")
		}
		return orig(ctx, in, n, a...)
	}
	rec := doCatReq(h, http.MethodPost, "/api/solution/pgpool/switchover", map[string]any{"target": "pg_node2", "confirm": true})
	if out := rec.Body.String(); rec.Code != 200 || !strings.Contains(out, `"ok":false`) || strings.Contains(out, "pgpoolpass") || strings.Contains(out, "supersecret-pw") || !rbStart {
		t.Fatalf("pgpool fail/rollback: rb=%v %d %s", rbStart, rec.Code, out)
	}
}

func TestSolutionSecurityBoundaries(t *testing.T) {
	r := newMultiEngineMock(t)
	srv := NewServer(Config{Env: "innodb", Password: "supersecret-pw", Runner: r})
	h := srv.Handler()

	// Verify removed solution query/admin/datasets routes return 404.
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/api/solution/patroni/query"},
		{http.MethodGet, "/api/solution/patroni/admin"},
		{http.MethodPost, "/api/solution/patroni/admin/kill"},
		{http.MethodGet, "/api/solution/patroni/datasets"},
		{http.MethodPost, "/api/solution/patroni/datasets/inject"},
	} {
		if rec := doCatReq(h, tc.method, tc.path, nil); rec.Code != http.StatusNotFound {
			t.Fatalf("removed route %s %s must 404, got %d", tc.method, tc.path, rec.Code)
		}
	}
	// Security: reject cross-env container targeting and cross-origin requests.
	for _, tc := range []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, "/api/solution/patroni/logs?container=mysql_node1", nil},
		{http.MethodPost, "/api/solution/patroni/node-action", map[string]any{"container": "mysql_node1", "action": "restart", "confirm": true}},
	} {
		if rec := doCatReq(h, tc.method, tc.path, tc.body); rec.Code != http.StatusBadRequest {
			t.Fatalf("security boundary %s %s must 400, got %d", tc.method, tc.path, rec.Code)
		}
	}
	req := httptest.NewRequest(http.MethodGet, "/api/catalog/solutions", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-origin must 403, got %d", rec.Code)
	}
}

func TestCatalogJobStoreIsolationPerServer(t *testing.T) {
	origBin := catMDBBinary
	catMDBBinary = func() string { return "mdb-test" }
	t.Cleanup(func() { catMDBBinary = origBin })

	r := &catMockRunner{t: t, fn: func(_ context.Context, _ []byte, _ string, _ ...string) ([]byte, []byte, int, error) {
		return []byte("ok\n"), nil, 0, nil
	}}
	s1 := NewServer(Config{Env: "innodb", Password: "supersecret-pw", Runner: r})
	s2 := NewServer(Config{Env: "innodb", Password: "supersecret-pw", Runner: r})
	h1, h2 := s1.Handler(), s2.Handler()

	rec := doCatReq(h1, http.MethodPost, "/api/catalog/lifecycle", map[string]any{"env": "mysql84", "action": "stop"})
	if rec.Code != http.StatusAccepted {
		t.Fatalf("expected 202 on s1, got %d: %s", rec.Code, rec.Body.String())
	}
	var created CatalogJob
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if done := waitCatJobDone(t, h1, created.ID); done.Status != "succeeded" {
		t.Fatalf("s1 catalog job failed: %+v", done)
	}

	var list1, list2 struct {
		Jobs []CatalogJob `json:"jobs"`
	}
	_ = json.Unmarshal(doCatReq(h1, http.MethodGet, "/api/catalog/jobs", nil).Body.Bytes(), &list1)
	_ = json.Unmarshal(doCatReq(h2, http.MethodGet, "/api/catalog/jobs", nil).Body.Bytes(), &list2)
	if len(list1.Jobs) != 1 || len(list2.Jobs) != 0 {
		t.Fatalf("expected isolated catalog stores (s1=1, s2=0), got s1=%d s2=%d", len(list1.Jobs), len(list2.Jobs))
	}
	if rec := doCatReq(h2, http.MethodGet, "/api/catalog/jobs/"+created.ID, nil); rec.Code != http.StatusNotFound {
		t.Fatalf("s2 must not see s1 catalog job %s, got %d", created.ID, rec.Code)
	}

	zero := &Server{}
	snap, err := zero.jobStore().create("catjob", nil, func(cur *jobEntry) {
		cur.Env, cur.Action, cur.Logs = "mysql84", "stop", []string{"init"}
	})
	if err != nil {
		t.Fatalf("zero-constructed Server jobStore fallback failed: %v", err)
	}
	if got := zero.jobStore().list("catjob"); len(got) != 1 || got[0].ID != snap.ID {
		t.Fatalf("zero-constructed Server jobStore persistence failed: %+v", got)
	}
}
