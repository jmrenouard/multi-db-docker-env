package webui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
	"pg_node1\tpostgres:17\trunning\tUp 4m\t5611->5432/tcp\tcom.docker.compose.project=multi-db-docker-env,com.docker.compose.service=pg_node1,com.docker.compose.project.config_files=/repo/docker-compose-pgpool.yml\n" +
	"pgpool\tpgpool:4.4\trunning\tUp 4m\t9999->9999/tcp\tcom.docker.compose.project=multi-db-docker-env,com.docker.compose.service=pgpool,com.docker.compose.project.config_files=/repo/docker-compose-pgpool.yml\n" +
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
		if name == "docker" && len(args) > 0 && (args[0] == "start" || args[0] == "stop" || args[0] == "restart" || args[0] == "cp") {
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
			if strings.Contains(in, "currentOp") {
				return []byte(`__MDB__{"sessions":[{"id":"op1","user":"admin","host":"127.0.0.1","db":"app","command":"find","time_sec":1,"state":"active","info":"{}"}],"databases":[{"name":"admin","size_mb":1.2,"tables":0}],"users":[{"name":"root","role":"root"}],"replication":{"mode":"replicaset","set":"rs0","members":"3"}}` + "\n"), nil, 0, nil
			}
			if strings.Contains(in, "db.hello()") {
				return []byte(`__MDB__{"v":"7.0.14","p":true,"s":false,"d":["admin","app"],"r":{"rs_set":"rs0","rs_members":"3"}}` + "\n"), nil, 0, nil
			}
			return []byte("{ ok: 1 }\n"), nil, 0, nil
		}
		if strings.Contains(joined, "/cockroach/cockroach") {
			if strings.Contains(in, "SHOW QUERIES") {
				return []byte("query_id\tuser_name\tclient_address\tcol\tcmd\tsec\tst\tq\nq1\troot\t127.0.0.1\t\tactive\t0\t\tSELECT 1\n"), nil, 0, nil
			}
			if strings.Contains(in, "SHOW USERS") {
				return []byte("username\toptions\nroot\tADMIN\n"), nil, 0, nil
			}
			if strings.Contains(in, "FROM [SHOW DATABASES]") {
				return []byte("database_name\tmb\tt\ndefaultdb\t0\t0\nlabdb\t0\t0\n"), nil, 0, nil
			}
			if strings.Contains(in, "SHOW DATABASES") {
				return []byte("version\nCockroachDB v25.4.0\ndatabase_name\towner\ndefaultdb\troot\nlabdb\troot\nsystem\troot\n"), nil, 0, nil
			}
			return []byte("val\n42\n"), nil, 0, nil
		}
		if strings.Contains(joined, "ysqlsh") || strings.Contains(joined, "psql") {
			if strings.Contains(in, "SHOW pool_nodes") {
				return []byte("node_id\thostname\tstatus\n0\tpg_node1\tup\n1\tpg_node2\tup\n"), nil, 0, nil
			}
			if strings.Contains(in, "pg_stat_activity") {
				return []byte("pid\tu\th\td\ts\tt\tw\tq\n101\tpostgres\tlocal\tpostgres\tactive\t2\t\tSELECT 1\n"), nil, 0, nil
			}
			if strings.Contains(in, "pg_database_size") {
				return []byte("datname\tsz\tt\npostgres\t7.5\t0\n"), nil, 0, nil
			}
			if strings.Contains(in, "pg_roles") {
				return []byte("rolname\tr\npostgres\tsuperuser\n"), nil, 0, nil
			}
			if strings.Contains(in, "pg_is_in_recovery") {
				return []byte("17.4\tf\t2\tpostgres,labdb\n"), nil, 0, nil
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
		if strings.Contains(in, "PROCESSLIST") {
			return []byte("ID\tUSER\tHOST\tDB\tCOMMAND\tTIME\tSTATE\tINFO\n9\troot\tlocalhost\tsakila\tQuery\t1\texecuting\tSELECT 1\n"), nil, 0, nil
		}
		if strings.Contains(in, "DATA_LENGTH") {
			return []byte("SCHEMA_NAME\tMB\tT\nsakila\t3.4\t16\n"), nil, 0, nil
		}
		if strings.Contains(in, "mysql.user") {
			return []byte("u\tp\nroot@%\tcaching_sha2_password\n"), nil, 0, nil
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
		env, ctr, role, query string
	}{
		{"innodb", "mysql_node1", "PRIMARY", "SELECT 1"},
		{"galera", "multi-db-docker-env-galera_01-1", "GALERA", "SELECT 1"},
		{"repli", "mariadb_02", "REPLICA", "SELECT 1"},
		{"percona84", "percona-server-8.4", "STANDALONE", "SELECT 1"},
		{"patroni", "node1", "PRIMARY", "SELECT 1"},
		{"pgpool", "pgpool", "PGPOOL", "SHOW pool_nodes"},
		{"mongo", "mongo1", "PRIMARY", "db.runCommand({ping:1})"},
		{"cockroach", "crdb_node1", "RAFT", "SELECT 1"},
		{"yugabyte", "yb_node1", "RAFT", "SELECT 1"},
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
		qRec := doCatReq(h, http.MethodPost, "/api/solution/"+tc.env+"/query", map[string]string{
			"container": tc.ctr, "query": tc.query,
		})
		if qRec.Code != http.StatusOK {
			t.Fatalf("%s query HTTP %d: %s", tc.env, qRec.Code, qRec.Body.String())
		}
		var qr SolutionQueryResp
		if err := json.Unmarshal(qRec.Body.Bytes(), &qr); err != nil || !qr.OK {
			t.Fatalf("%s query failed: %+v %v", tc.env, qr, err)
		}
	}
	// Verify YugabyteDB translated container underscore to hostname hyphen.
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

func TestSolutionAdminKillLogsNodeAndSwitchover(t *testing.T) {
	r := newMultiEngineMock(t)
	srv := NewServer(Config{Env: "innodb", Password: "supersecret-pw", Runner: r})
	h := srv.Handler()

	// Admin snapshots across MySQL, PostgreSQL, CockroachDB, MongoDB.
	for _, env := range []string{"innodb", "patroni", "cockroach", "mongo"} {
		rec := doCatReq(h, http.MethodGet, "/api/solution/"+env+"/admin", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s admin: %d %s", env, rec.Code, rec.Body.String())
		}
		var adm SolutionAdminResp
		if err := json.Unmarshal(rec.Body.Bytes(), &adm); err != nil || len(adm.Sessions) == 0 || len(adm.Databases) == 0 {
			t.Fatalf("%s admin payload incomplete: %+v", env, adm)
		}
	}

	// Kill query/connection on MySQL & PostgreSQL; reject invalid PID & unsupported engine.
	for _, tc := range []struct {
		env, ctr, mode string
		pid            int
		wantCode       int
	}{
		{"innodb", "mysql_node1", "query", 9, http.StatusOK},
		{"patroni", "node1", "connection", 101, http.StatusOK},
		{"patroni", "node1", "query", 0, http.StatusBadRequest},
		{"mongo", "mongo1", "query", 5, http.StatusBadRequest},
	} {
		rec := doCatReq(h, http.MethodPost, "/api/solution/"+tc.env+"/admin/kill", map[string]any{
			"container": tc.ctr, "pid": tc.pid, "mode": tc.mode,
		})
		if rec.Code != tc.wantCode {
			t.Fatalf("kill %+v: got %d, want %d (%s)", tc, rec.Code, tc.wantCode, rec.Body.String())
		}
	}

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
}

func TestSolutionDatasetsAndSecurityBoundaries(t *testing.T) {
	tmp := t.TempDir()
	writeF := func(rel, data string) {
		p := filepath.Join(tmp, rel)
		_ = os.MkdirAll(filepath.Dir(p), 0755)
		_ = os.WriteFile(p, []byte(data), 0644)
	}
	writeF("sakila/sakila-mv-schema.sql", "CREATE DATABASE sakila;")
	writeF("sakila/sakila-mv-data.sql", "INSERT INTO t VALUES (1);")
	writeF("employees/employees.sql", "SOURCE load_departments.dump;")
	writeF("employees/objects.sql", "CREATE VIEW v AS SELECT 1;")
	for _, d := range []string{"load_departments.dump", "load_employees.dump", "load_dept_emp.dump", "load_dept_manager.dump", "load_titles.dump", "load_salaries1.dump", "load_salaries2.dump", "load_salaries3.dump"} {
		writeF("employees/"+d, "INSERT INTO `t` VALUES (1);")
	}
	writeF("postgresql/employees.sql", "CREATE DATABASE employees;")
	writeF("sirene/load_sirene.sql", "SELECT 1;")

	r := newMultiEngineMock(t)
	srv := NewServer(Config{Env: "innodb", Password: "supersecret-pw", TestDBDir: tmp, Runner: r})
	h := srv.Handler()

	// List compatible datasets for MySQL, PostgreSQL, and MongoDB.
	if rec := doCatReq(h, http.MethodGet, "/api/solution/patroni/datasets", nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"pg_employees"`) || !strings.Contains(rec.Body.String(), `"sirene"`) {
		t.Fatalf("patroni datasets: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doCatReq(h, http.MethodGet, "/api/solution/mongo/datasets", nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"supported":false`) {
		t.Fatalf("mongo datasets must be unsupported: %d %s", rec.Code, rec.Body.String())
	}

	// Inject MySQL sakila & employees (--commands), employees_objects (stdin-only), PG pg_employees (backticks stripped), and sirene.
	for _, tc := range []struct{ env, ds string }{
		{"innodb", "sakila"},
		{"innodb", "employees"},
		{"mysql84", "employees_objects"},
		{"patroni", "pg_employees"},
		{"pgpool", "sirene"},
	} {
		rec := doCatReq(h, http.MethodPost, "/api/solution/"+tc.env+"/datasets/inject", map[string]string{"dataset": tc.ds})
		if rec.Code != http.StatusAccepted {
			t.Fatalf("inject %s/%s: %d %s", tc.env, tc.ds, rec.Code, rec.Body.String())
		}
		var j CatalogJob
		_ = json.Unmarshal(rec.Body.Bytes(), &j)
		if done := waitCatJobDone(t, h, j.ID); done.Status != "succeeded" {
			t.Fatalf("inject %s/%s failed: %+v", tc.env, tc.ds, done)
		}
	}
	sawSakilaCmds := false
	for _, c := range r.snapshotCalls() {
		if strings.Contains(strings.Join(c.args, " "), "--commands") && strings.Contains(c.stdin, "SOURCE sakila-mv-schema.sql;") {
			sawSakilaCmds = true
		}
	}
	if !sawSakilaCmds {
		t.Fatal("expected sakila injection on MySQL to pass --commands for 9.7 compatibility")
	}
	// Reject incompatible dataset (PG dataset on MySQL).
	if rec := doCatReq(h, http.MethodPost, "/api/solution/innodb/datasets/inject", map[string]string{"dataset": "pg_employees"}); rec.Code != http.StatusBadRequest {
		t.Fatalf("incompatible dataset must 400, got %d", rec.Code)
	}
	// Security: reject cross-env container targeting, invalid DB name, and cross-origin requests.
	for _, tc := range []struct {
		method, path string
		body         any
	}{
		{http.MethodPost, "/api/solution/patroni/query", map[string]string{"container": "tradingai", "query": "SELECT 1"}},
		{http.MethodPost, "/api/solution/patroni/query", map[string]string{"container": "mysql_node1", "query": "SELECT 1"}},
		{http.MethodPost, "/api/solution/patroni/query", map[string]string{"container": "node1", "database": "bad;db", "query": "SELECT 1"}},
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
	_, snap, err := zero.catJobs().start("mysql84", "stop", "init")
	if err != nil {
		t.Fatalf("zero-constructed Server catJobs fallback failed: %v", err)
	}
	if got := zero.catJobs().snapshot(); len(got) != 1 || got[0].ID != snap.ID {
		t.Fatalf("zero-constructed Server catJobs persistence failed: %+v", got)
	}
}
