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
