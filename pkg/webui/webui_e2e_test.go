package webui_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jmrenouard/multi-db-docker-env/pkg/webui"
)

const e2eHAProxyCSV = "# pxname,svname,qcur,qmax,scur,smax,slim,stot,bin,bout,dreq,dresp,ereq,econ,eresp,wretr,wredis,status,weight,act,bck,chkfail,chkdown,lastchg,downtime,qlimit,pid,iid,sid,throttle,lbtot,tracked,type,rate,rate_lim,rate_max,check_status,check_code,check_duration\n" +
	"mysql_rw,FRONTEND,,,1,4,100,20,1024,4096,,,,,,,,OPEN,,,,,,,,,,,,,,,0,,,,,\n" +
	"mysql_primary,mysql_node1,0,0,1,2,,10,512,2048,,,,,,,,UP,1,1,0,0,0,10,0,,,,0,,,,2,,,,L7OK,200,2\n" +
	"mysql_secondaries,mysql_node2,0,0,0,1,,5,256,1024,,,,,,,,UP,1,1,0,0,0,10,0,,,,0,,,,2,,,,L7OK,200,2\n" +
	"mysql_secondaries,mysql_node3,0,0,0,1,,5,256,1024,,,,,,,,UP,1,1,0,0,0,10,0,,,,0,,,,2,,,,L7OK,200,2\n"

type e2eRunner struct {
	mu       sync.Mutex
	onlineGR string
	calls    []string
}

func (r *e2eRunner) Run(_ context.Context, stdin []byte, name string, args ...string) ([]byte, []byte, int, error) {
	cmdLine := name + " " + strings.Join(args, " ")
	r.mu.Lock()
	r.calls = append(r.calls, cmdLine)
	online := r.onlineGR
	r.mu.Unlock()

	if name == "docker" && len(args) > 0 && args[0] == "cp" {
		return nil, nil, 0, nil
	}
	if name == "docker" && len(args) > 0 && args[0] == "ps" {
		if strings.Contains(cmdLine, "Names}}\t{{.State}}") {
			return []byte("mysql_node1\trunning\tUp 5m\nmysql_node2\trunning\tUp 5m\nmysql_node3\trunning\tUp 5m\nhaproxy_innodb\trunning\tUp 5m\n"), nil, 0, nil
		}
		return []byte(
			"mysql_node1\tmysql:8.4\tUp 5m\t127.0.0.1:4411->3306/tcp\tmysql_node1\tdocker-compose-innodb-cluster.yml\n" +
				"mysql_node2\tmysql:8.4\tUp 5m\t127.0.0.1:4412->3306/tcp\tmysql_node2\tdocker-compose-innodb-cluster.yml\n" +
				"mysql_node3\tmysql:8.4\tUp 5m\t127.0.0.1:4413->3306/tcp\tmysql_node3\tdocker-compose-innodb-cluster.yml\n" +
				"haproxy_innodb\thaproxy:3.0\tUp 5m\t127.0.0.1:6446->6446/tcp,127.0.0.1:8407->8407/tcp\thaproxy_innodb\tdocker-compose-innodb-cluster.yml\n",
		), nil, 0, nil
	}
	if strings.Contains(cmdLine, "socat") {
		return []byte("HTTP/1.0 200 OK\r\n\r\n" + e2eHAProxyCSV), nil, 0, nil
	}
	q := string(stdin)
	switch {
	case strings.Contains(q, "__mdb_host"):
		return []byte("__mdb_host\t__mdb_ro\nmysql_node1\t0\nn\n1\n"), nil, 0, nil
	case strings.Contains(q, "performance_schema.session_status"):
		return []byte("mysql_node1\t0\t0\t8.4.4\t11111111-1111-1111-1111-111111111111:1-5\tTLS_AES_256_GCM_SHA384\t4\t360\tPRIMARY\tONLINE\t8.4.4\tsakila\n"), nil, 0, nil
	case strings.Contains(q, "SHOW DATABASES;"):
		return []byte("Database\ninformation_schema\nsakila\n"), nil, 0, nil
	case strings.Contains(q, "@@server_uuid"):
		ro := "1"
		if strings.Contains(cmdLine, "mysql_node1") {
			ro = "0"
		}
		return []byte("uuid\tver\tro\tsro\n11111111-1111-1111-1111-111111111111\t8.4.4\t" + ro + "\t" + ro + "\n"), nil, 0, nil
	case strings.Contains(q, "group_replication_group_name"):
		return []byte("g\tsp\tfc\tcs\naaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa\t1\tQUOTA\tEVENTUAL\n"), nil, 0, nil
	case strings.Contains(q, "replication_group_member_stats"):
		return []byte("id\thost\tport\tst\trole\tver\tq\tc\td\tv\tap\n" +
			"11111111-1111-1111-1111-111111111111\tmysql_node1\t3306\tONLINE\tPRIMARY\t8.4.4\t0\t12\t0\t0\t0\n" +
			"22222222-2222-2222-2222-222222222222\tmysql_node2\t3306\tONLINE\tSECONDARY\t8.4.4\t0\t12\t0\t0\t0\n" +
			"33333333-3333-3333-3333-333333333333\tmysql_node3\t3306\tONLINE\tSECONDARY\t8.4.4\t0\t12\t0\t0\t0\n"), nil, 0, nil
	case strings.Contains(q, "WHERE MEMBER_STATE='ONLINE'"):
		return []byte("c\n" + online + "\n"), nil, 0, nil
	case strings.Contains(q, "information_schema.SCHEMATA"):
		return []byte("s\tcs\tt\teng\tr\td\ti\nsakila\tutf8mb4\tactor\tInnoDB\t200\t0.02\t0.00\n"), nil, 0, nil
	case strings.Contains(q, "FROM mysql.user"):
		return []byte("user\thost\tplugin\tlocked\tssl\nroot\t%\tcaching_sha2_password\tN\t\napp_ro\t%\tcaching_sha2_password\tN\tANY\n"), nil, 0, nil
	case strings.Contains(q, "SHOW GLOBAL VARIABLES"):
		return []byte("Variable_name\tValue\ngroup_replication_autorejoin_tries\t3\n"), nil, 0, nil
	default:
		return []byte("ok\n1\n"), nil, 0, nil
	}
}

func doReq(t *testing.T, cl *http.Client, method, url, body, origin string) (int, http.Header, []byte) {
	t.Helper()
	var r io.Reader
	if body != "" {
		r = bytes.NewBufferString(body)
	}
	req, err := http.NewRequest(method, url, r)
	if err != nil {
		t.Fatalf("new request %s %s: %v", method, url, err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	resp, err := cl.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read %s %s: %v", method, url, err)
	}
	return resp.StatusCode, resp.Header, b
}

func decodeMap(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode JSON %q: %v", string(raw), err)
	}
	return out
}

func TestWebUIFullStackHTTPE2E(t *testing.T) {
	tmp := t.TempDir()
	dsDir := filepath.Join(tmp, "sakila")
	if err := os.MkdirAll(dsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dsDir, "sakila.sql"), []byte("SELECT 1;\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	runner := &e2eRunner{onlineGR: "3"}
	srv := webui.NewServer(webui.Config{
		Env:          "innodb",
		Version:      "2.8.0-e2e",
		Password:     "E2eTopSecret!99",
		TestDBDir:    tmp,
		QueryTimeout: 5 * time.Second,
		Runner:       runner,
		StatsFetcher: func(_ context.Context, _ string) (string, error) { return e2eHAProxyCSV, nil },
		Datasets:     []webui.DatasetSpec{{ID: "sakila", Name: "Sakila", Schema: "sakila", Dir: "sakila", Description: "E2E", Files: []string{"sakila.sql"}}},
	})
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	cl := ts.Client()

	for _, tc := range []struct {
		path, substr string
		want         int
	}{
		{"/", "Multi-DB Cluster UI", http.StatusOK},
		{"/styles.css", ":root", http.StatusOK},
		{"/app.js", "FR_STATIC", http.StatusOK},
		{"/admin.js", "adm-root", http.StatusOK},
		{"/catalog.js", "cat-root", http.StatusOK},
		{"/ops.js", "ops-root", http.StatusOK},
		{"/favicon.ico", "", http.StatusNoContent},
	} {
		code, hdr, body := doReq(t, cl, http.MethodGet, ts.URL+tc.path, "", "")
		if code != tc.want {
			t.Fatalf("GET %s = %d, want %d", tc.path, code, tc.want)
		}
		if hdr.Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("GET %s missing nosniff header", tc.path)
		}
		if tc.substr != "" && !strings.Contains(string(body), tc.substr) {
			t.Fatalf("GET %s missing %q", tc.path, tc.substr)
		}
		if tc.path == "/" {
			html := string(body)
			for _, want := range []string{`class="brand-mark"`, `id="env-select"`, `id="cat-ws-wb"`, `id="cat-ws-adm"`, `id="cat-ws-ds"`} {
				if !strings.Contains(html, want) {
					t.Fatalf("GET / missing %s", want)
				}
			}
			if strings.Contains(html, `id="cat-pane-console"`) {
				t.Fatalf("GET / should not contain removed #cat-pane-console")
			}
		}
	}

	code, hdr, _ := doReq(t, cl, http.MethodGet, ts.URL+"/api/status", "", "https://evil.example")
	if code != http.StatusForbidden || hdr.Get("Cache-Control") != "no-store" {
		t.Fatalf("cross-origin /api/status = %d, cache=%q", code, hdr.Get("Cache-Control"))
	}

	code, _, body := doReq(t, cl, http.MethodGet, ts.URL+"/api/status", "", "")
	if code != http.StatusOK || len(decodeMap(t, body)["nodes"].([]any)) != 3 {
		t.Fatalf("/api/status failed: %d %s", code, string(body))
	}

	code, _, body = doReq(t, cl, http.MethodPost, ts.URL+"/api/query", `{"target":"mysql_node1","sql":"SELECT 1 AS n"}`, "")
	qResp := decodeMap(t, body)
	if code != http.StatusOK || qResp["ok"] != true || qResp["hostname"] != "mysql_node1" {
		t.Fatalf("/api/query failed: %d %s", code, string(body))
	}

	code, _, body = doReq(t, cl, http.MethodGet, ts.URL+"/api/datasets", "", "")
	if code != http.StatusOK || !strings.Contains(string(body), `"available":true`) {
		t.Fatalf("/api/datasets failed: %d %s", code, string(body))
	}
	code, _, body = doReq(t, cl, http.MethodPost, ts.URL+"/api/datasets/inject", `{"dataset":"sakila"}`, "")
	if code != http.StatusAccepted {
		t.Fatalf("/api/datasets/inject = %d, want 202: %s", code, string(body))
	}
	jobID := decodeMap(t, body)["id"].(string)
	deadline := time.Now().Add(3 * time.Second)
	for {
		c, _, jb := doReq(t, cl, http.MethodGet, ts.URL+"/api/jobs/"+jobID, "", "")
		jm := decodeMap(t, jb)
		if c == http.StatusOK && jm["status"] == "succeeded" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("inject job %s did not succeed: %s", jobID, string(jb))
		}
		time.Sleep(20 * time.Millisecond)
	}

	code, _, body = doReq(t, cl, http.MethodGet, ts.URL+"/api/admin/gr/details", "", "")
	gr := decodeMap(t, body)
	if code != http.StatusOK || gr["online_members"].(float64) != 3 || gr["haproxy_primary_match"] != true {
		t.Fatalf("/api/admin/gr/details failed: %d %s", code, string(body))
	}

	runner.mu.Lock()
	runner.onlineGR = "2"
	runner.mu.Unlock()
	code, _, body = doReq(t, cl, http.MethodPost, ts.URL+"/api/admin/gr/action", `{"action":"stop_gr","target":"mysql_node3","confirm":true}`, "")
	if code != http.StatusConflict || decodeMap(t, body)["quorum_warning"] != true {
		t.Fatalf("expected 409 quorum guard, got %d: %s", code, string(body))
	}

	code, _, body = doReq(t, cl, http.MethodPost, ts.URL+"/api/admin/gr/action", `{"action":"switch_primary","member_uuid":"22222222-2222-2222-2222-222222222222","confirm":true}`, "")
	if code != http.StatusOK || decodeMap(t, body)["ok"] != true {
		t.Fatalf("switch_primary failed: %d %s", code, string(body))
	}

	for _, ep := range []struct {
		method, path, payload, wantKey string
		wantCode                       int
	}{
		{http.MethodGet, "/api/admin/schemas", "", "schemas", http.StatusOK},
		{http.MethodPost, "/api/admin/schemas", `{"action":"create","name":"e2e_db","charset":"utf8mb4"}`, "ok", http.StatusOK},
		{http.MethodGet, "/api/admin/users", "", "users", http.StatusOK},
		{http.MethodPost, "/api/admin/users", `{"action":"create","user":"e2e_u","host":"%","password":"PassE2e!1","role":"readonly","schema":"e2e_db"}`, "ok", http.StatusOK},
		{http.MethodGet, "/api/admin/variables?prefix=group_replication", "", "variables", http.StatusOK},
		{http.MethodPost, "/api/admin/variables", `{"target":"mysql_node1","name":"group_replication_autorejoin_tries","value":"4"}`, "ok", http.StatusOK},
		{http.MethodGet, "/api/catalog/solutions", "", "solutions", http.StatusOK},
		{http.MethodGet, "/api/ops/backups", "", "backups", http.StatusOK},
		{http.MethodGet, "/api/ops/access", "", "proxy_endpoints", http.StatusOK},
		{http.MethodGet, "/api/ops/proxies", "", "proxies", http.StatusOK},
	} {
		c, _, b := doReq(t, cl, ep.method, ts.URL+ep.path, ep.payload, "")
		if c != ep.wantCode {
			t.Fatalf("%s %s = %d, want %d: %s", ep.method, ep.path, c, ep.wantCode, string(b))
		}
		m := decodeMap(t, b)
		if _, ok := m[ep.wantKey]; !ok {
			t.Fatalf("%s %s missing key %q: %s", ep.method, ep.path, ep.wantKey, string(b))
		}
		if strings.Contains(string(b), "E2eTopSecret!99") {
			t.Fatalf("%s %s leaked Config.Password", ep.method, ep.path)
		}
	}
}

type e2eMultiRunner struct{}

func (r *e2eMultiRunner) Run(_ context.Context, stdin []byte, name string, args ...string) ([]byte, []byte, int, error) {
	cmd := name + " " + strings.Join(args, " ")
	q := string(stdin)
	switch {
	case strings.Contains(cmd, "ps -a"):
		return []byte("postgres-18\tpostgres:18\trunning\tUp 2m\t0.0.0.0:5432->5432/tcp\tcom.docker.compose.service=postgres18,com.docker.compose.project.config_files=/repo/docker-compose.yml\n" +
			"node1\tpatroni\trunning\tUp 2m\t0.0.0.0:15432->5432/tcp\tcom.docker.compose.service=node1,com.docker.compose.project.config_files=/repo/docker-compose-patroni.yml\n"), nil, 0, nil
	case strings.Contains(q, "pg_is_in_recovery"):
		return []byte("18.1\tf\t2\tpostgres\n"), nil, 0, nil
	case strings.Contains(q, "__mdb_host"):
		return []byte("__mdb_host\t__mdb_ro\npostgres-18\tf\nPostgreSQL 18.1\n"), nil, 0, nil
	case strings.Contains(q, "pg_stat_activity"):
		return []byte("p\tu\th\td\ts\tt\tw\tq\n42\tpostgres\t127.0.0.1\tpostgres\tactive\t0\t\tSELECT 1\n"), nil, 0, nil
	case strings.Contains(q, "information_schema.schemata"):
		return []byte("sakila\n"), nil, 0, nil
	default:
		return []byte("ok\n1\n"), nil, 0, nil
	}
}

func TestWebUIMultiEnvUnifiedE2E(t *testing.T) {
	tmp := t.TempDir()
	srv := webui.NewServer(webui.Config{
		Env:          "innodb",
		Password:     "MultiEnvPass!1",
		TestDBDir:    tmp,
		QueryTimeout: 5 * time.Second,
		Runner:       &e2eMultiRunner{},
	})
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	cl := ts.Client()

	c, _, b := doReq(t, cl, http.MethodGet, ts.URL+"/api/status?env=postgres18", "", "")
	st := decodeMap(t, b)
	if c != http.StatusOK || st["env"] != "postgres18" || st["engine"] != "postgres" || len(st["nodes"].([]any)) != 1 {
		t.Fatalf("/api/status?env=postgres18 failed: %d %s", c, string(b))
	}
	c, _, b = doReq(t, cl, http.MethodPost, ts.URL+"/api/query", `{"env":"postgres18","target":"postgres-18","sql":"SELECT version();"}`, "")
	qr := decodeMap(t, b)
	if c != http.StatusOK || qr["ok"] != true {
		t.Fatalf("/api/query postgres18 failed: %d %s", c, string(b))
	}
	c, _, b = doReq(t, cl, http.MethodGet, ts.URL+"/api/datasets?env=postgres18", "", "")
	if c != http.StatusOK || decodeMap(t, b)["supported"] != true {
		t.Fatalf("/api/datasets?env=postgres18 failed: %d %s", c, string(b))
	}
	c, _, b = doReq(t, cl, http.MethodGet, ts.URL+"/api/admin/gr?env=patroni", "", "")
	if c != http.StatusOK || decodeMap(t, b)["supported"] != false {
		t.Fatalf("/api/admin/gr?env=patroni failed: %d %s", c, string(b))
	}
	c, _, b = doReq(t, cl, http.MethodGet, ts.URL+"/api/admin/processlist?env=patroni", "", "")
	if c != http.StatusOK || len(decodeMap(t, b)["processes"].([]any)) != 1 {
		t.Fatalf("/api/admin/processlist?env=patroni failed: %d %s", c, string(b))
	}
	if c, _, _ := doReq(t, cl, http.MethodGet, ts.URL+"/api/status?env=unknown", "", ""); c != http.StatusBadRequest {
		t.Fatalf("/api/status?env=unknown = %d, want 400", c)
	}
}
