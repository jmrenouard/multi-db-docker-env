package webui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
)

const sampleHAProxyCSV = "# pxname,svname,scur,smax,stot,bin,bout,status,downtime,check_status,check_duration,\n" +
	"mysql_rw,FRONTEND,1,4,12,1024,4096,OPEN,,,,\n" +
	"mysql_primary,mysql_node1,1,4,12,1024,4096,UP,0,L7OK,2,\n" +
	"mysql_primary,mysql_node2,0,0,0,0,0,DOWN,10,L7STS,2,\n" +
	"mysql_primary,mysql_node3,0,0,0,0,0,DOWN,10,L7STS,2,\n" +
	"mysql_secondaries,mysql_node1,0,0,0,0,0,DOWN,10,L7STS,2,\n" +
	"mysql_secondaries,mysql_node2,0,2,5,512,2048,UP,0,L7OK,1,\n" +
	"mysql_secondaries,mysql_node3,0,0,0,0,0,DOWN,10,L7STS,1,\n"

func TestStatusHAProxySocatAndInnoDB97(t *testing.T) {
	r := &mockRunner{fn: func(_ context.Context, stdin []byte, _ string, args ...string) ([]byte, []byte, int, error) {
		joined := strings.Join(args, " ")
		if strings.HasPrefix(joined, "ps ") {
			return []byte("haproxy_innodb\trunning\tUp 1h\nmysql_node1\trunning\tUp 1h\nmysql_node2\trunning\tUp 1h\nmysql_node3\texited\tExited (0)\n"), nil, 0, nil
		}
		if strings.Contains(joined, "socat") {
			if strings.Contains(string(stdin), "/;csv") {
				return []byte("HTTP/1.1 200 OK\r\n\r\n" + sampleHAProxyCSV), nil, 0, nil
			}
			return []byte("HTTP/1.1 200 OK\r\n\r\n<html>HAProxy Stats</html>"), nil, 0, nil
		}
		if strings.Contains(joined, "mysql_node1") {
			return []byte("h\nmysql_node1\t0\t0\t8.4.11\tuuid:1-5\tTLS_AES_128_GCM_SHA256\t4\t3600\tPRIMARY\tONLINE\t8.4.11\tsakila,employees\n"), nil, 0, nil
		}
		return []byte("h\nmysql_node2\t1\t1\t8.4.11\tuuid:1-5\tTLS_AES_128_GCM_SHA256\t2\t3590\tSECONDARY\tONLINE\t8.4.11\tsakila\n"), nil, 0, nil
	}}
	srv := NewServer(Config{Env: "innodb", Password: "topsecret", StatsPort: 1, Runner: r})
	h := srv.Handler()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/status", nil))
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "topsecret") {
		t.Fatalf("status: %d %s", rec.Code, rec.Body.String())
	}
	var st StatusResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if !st.SupportsKill || !st.Proxy.StatsReachable || len(st.Proxy.Frontends) != 1 || len(st.Proxy.Backends) != 6 || st.Proxy.StatsURL != "/haproxy-stats" {
		t.Fatalf("proxy: %+v", st.Proxy)
	}
	if len(st.Nodes) != 3 || st.Nodes[0].MemberRole != "PRIMARY" || !st.Nodes[1].SuperReadOnly || st.Nodes[2].Reachable {
		t.Fatalf("nodes: %+v", st.Nodes)
	}
	if st.Nodes[0].ProxyRWStatus != "UP" || st.Nodes[0].ProxyROStatus != "DOWN" || !st.Nodes[0].ProxyRoutable {
		t.Fatalf("node1 proxy status: %+v", st.Nodes[0])
	}
	if st.Nodes[1].ProxyRWStatus != "DOWN" || st.Nodes[1].ProxyROStatus != "UP" || !st.Nodes[1].ProxyRoutable {
		t.Fatalf("node2 proxy status: %+v", st.Nodes[1])
	}
	if st.Nodes[2].ProxyRWStatus != "DOWN" || st.Nodes[2].ProxyROStatus != "DOWN" || st.Nodes[2].ProxyRoutable {
		t.Fatalf("node3 proxy status: %+v", st.Nodes[2])
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/haproxy-stats", nil))
	if rec.Code != 200 || rec.Header().Get("Cache-Control") != "no-store" || !strings.Contains(rec.Body.String(), "HAProxy Stats") {
		t.Fatalf("html: %d cc=%q", rec.Code, rec.Header().Get("Cache-Control"))
	}
	evil := httptest.NewRequest(http.MethodGet, "/haproxy-stats", nil)
	evil.Header.Set("Origin", "https://evil.example")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, evil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("/haproxy-stats origin guard: got %d", rec.Code)
	}
	for _, tc := range []struct {
		m    string
		want int
	}{{http.MethodGet, 204}, {http.MethodHead, 204}, {http.MethodPost, 405}} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(tc.m, "/favicon.ico", nil))
		if rec.Code != tc.want {
			t.Fatalf("%s /favicon.ico: want %d got %d", tc.m, tc.want, rec.Code)
		}
	}
	if s97 := NewServer(Config{Env: "innodb97", Runner: r}); s97.statsPort != 8410 || len(s97.env.Nodes) != 3 || s97.env.Nodes[0].ID != "mysql97_node1" {
		t.Fatalf("innodb97: %+v", s97.env)
	}
	// Stopped HAProxy short-circuits without calling socat.
	stopped := &mockRunner{fn: func(_ context.Context, _ []byte, _ string, a ...string) ([]byte, []byte, int, error) {
		if strings.HasPrefix(strings.Join(a, " "), "ps ") {
			return []byte("haproxy_innodb\texited\tExited\n"), nil, 0, nil
		}
		t.Fatalf("unexpected exec: %v", a)
		return nil, nil, 1, nil
	}}
	rec = httptest.NewRecorder()
	NewServer(Config{Env: "innodb", Runner: stopped}).Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/status", nil))
	var ss StatusResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &ss)
	if ss.Proxy.StatsReachable || ss.Proxy.Error != "container not running" {
		t.Fatalf("stopped: %+v", ss.Proxy)
	}
	if len(ss.Nodes) == 3 && (ss.Nodes[0].ProxyRoutable || ss.Nodes[0].ProxyRWStatus != "" || ss.Nodes[0].ProxyROStatus != "") {
		t.Fatalf("stopped node proxy fields should be empty: %+v", ss.Nodes[0])
	}
}

func TestAnnotateNodeProxyStatusAndHealthcheckKind(t *testing.T) {
	nodes := []NodeStatus{
		{ID: "mysql_node1", Container: "mysql_node1", Reachable: true, MemberState: "OFFLINE"},
		{ID: "mysql_node2", Container: "mysql_node2", Reachable: true, MemberState: "ONLINE"},
		{ID: "mysql_node3", Container: "mysql_node3", Reachable: true, MemberState: "ONLINE"},
	}
	backends := []HAProxyBackend{
		{Proxy: "mysql_primary", Server: "mysql_node1", Status: "DOWN"},
		{Proxy: "mysql_secondaries", Server: "mysql_node1", Status: "DOWN 1/2"},
		{Proxy: "mysql_primary", Server: "mysql_node2", Status: "UP"},
		{Proxy: "mysql_secondaries", Server: "mysql_node2", Status: "UP 1/2"},
		{Proxy: "mysql_primary", Server: "mysql_node3", Status: "DOWN"},
		{Proxy: "mysql_secondaries", Server: "mysql_node3", Status: "UP"},
	}
	innodb, _ := catalog.DefaultCatalog().Lookup("innodb")
	px, _ := catalog.PrimaryProxy(innodb)
	annotateNodeProxyStatus(nodes, backends, px)
	if nodes[0].ProxyRoutable || nodes[0].ProxyRWStatus != "DOWN" || nodes[0].ProxyROStatus != "DOWN 1/2" {
		t.Fatalf("offline node1 must not be routable: %+v", nodes[0])
	}
	if !nodes[1].ProxyRoutable || nodes[1].ProxyRWStatus != "UP" || nodes[1].ProxyROStatus != "UP 1/2" {
		t.Fatalf("multi-primary node2 must be routable: %+v", nodes[1])
	}
	if !nodes[2].ProxyRoutable || nodes[2].ProxyRWStatus != "DOWN" || nodes[2].ProxyROStatus != "UP" {
		t.Fatalf("ro-only node3 must be routable: %+v", nodes[2])
	}
	for _, name := range []string{"gr_healthcheck_innodb", "gr_healthcheck_innodb97"} {
		if got := classifyContainerKind(name, name); got != "infra" {
			t.Fatalf("classifyContainerKind(%q) = %q, want infra", name, got)
		}
	}
}

func TestHAProxySanitizeParseAndFallbackOrder(t *testing.T) {
	c := sanitizeHAProxyHTML(`<a href="javascript:alert(1)" onclick='x()'>k</a><img/onload=alert(1)><SCRIPT>bad()`)
	lc := strings.ToLower(c)
	if strings.Contains(lc, "javascript:") || strings.Contains(lc, "onload") || strings.Contains(lc, "onclick") || strings.Contains(lc, "<script") || !strings.Contains(c, `href="#"`) {
		t.Fatalf("sanitize: %q", c)
	}
	if _, _, err := parseHAProxyCSV("bad,hdr\n"); err == nil {
		t.Fatal("want header err")
	}
	fe, be, err := parseHAProxyCSV("\n# pxname,svname,status,scur,smax,stot,bin,bout,downtime,check_status,check_duration\n" +
		"rw,FRONTEND,OPEN,3,5,9,10,20,,,\nrw,BACKEND,UP,3,5,9,10,20,0,,\nrw,n1,UP,3,5,9,10,20,1,L7OK,7\n")
	if err != nil || len(fe) != 1 || len(be) != 1 || fe[0].Status != "OPEN" || fe[0].SCur != 3 || be[0].CheckStatus != "L7OK" || be[0].CheckDurationMS != 7 {
		t.Fatalf("csv: %+v %+v %v", fe, be, err)
	}
	orig := haHTTPGet
	t.Cleanup(func() { haHTTPGet = orig })
	mk := func(passOn string) (*Server, *[]string) {
		var calls []string
		return NewServer(Config{Env: "innodb", Runner: &mockRunner{fn: func(_ context.Context, _ []byte, _ string, a ...string) ([]byte, []byte, int, error) {
			j := strings.Join(a, " ")
			calls = append(calls, j)
			if passOn != "" && strings.Contains(j, passOn) {
				return []byte("pxname,svname\nrw,n1\n"), nil, 0, nil
			}
			return nil, []byte("boom"), 1, errors.New("exit 1")
		}}}), &calls
	}
	sSF := NewServer(Config{Env: "innodb", StatsFetcher: func(_ context.Context, _ string) (string, error) { return "sf", nil }})
	if b, s, e := sSF.fetchHAProxy(context.Background(), haProxyFetchOpts{hostURL: "http://127.0.0.1:8407/", useStatsFetcher: true}); e != nil || s != "stats_fetcher" || b != "sf" {
		t.Fatalf("sf: %q %q %v", b, s, e)
	}
	haHTTPGet = func(_ context.Context, _ string) (string, error) { return "http-ok", nil }
	sHTTP, cHTTP := mk("")
	if b, s, e := sHTTP.fetchHAProxy(context.Background(), haProxyFetchOpts{ctr: "hp", hostURL: "http://127.0.0.1:8407/", intPort: 8407, path: "/"}); e != nil || s != "http" || b != "http-ok" || len(*cHTTP) != 0 {
		t.Fatalf("http: %q %q %v", b, s, e)
	}
	haHTTPGet = func(_ context.Context, _ string) (string, error) { return "", errors.New("http down") }
	opts := haProxyFetchOpts{ctr: "hp", hostURL: "http://127.0.0.1:8407/;csv", intPort: 8407, path: "/;csv", csvMode: true, useUnix: true, useWget: true}
	sUnix, _ := mk("UNIX-CONNECT:/tmp/haproxy.sock")
	if _, s, e := sUnix.fetchHAProxy(context.Background(), opts); e != nil || s != "unix_socket" {
		t.Fatalf("unix: %q %v", s, e)
	}
	sWget, calls := mk("wget")
	if b, s, e := sWget.fetchHAProxy(context.Background(), opts); e != nil || s != "wget" || !strings.Contains(b, "pxname") || len(*calls) != 3 ||
		!strings.Contains((*calls)[0], "TCP:127.0.0.1:8407,shut-none") || !strings.Contains((*calls)[1], "UNIX-CONNECT:/tmp/haproxy.sock") || !strings.Contains((*calls)[2], "wget") {
		t.Fatalf("wget: %q %q %v %v", b, s, e, *calls)
	}
	sFail, _ := mk("")
	if _, _, e := sFail.fetchHAProxy(context.Background(), opts); e == nil || !strings.Contains(e.Error(), "boom") {
		t.Fatalf("want boom: %v", e)
	}
}

func TestStatusMultiEnvQueryParamAndValidation(t *testing.T) {
	var pgExec string
	r := &mockRunner{fn: func(_ context.Context, _ []byte, _ string, a ...string) ([]byte, []byte, int, error) {
		j := strings.Join(a, " ")
		if strings.Contains(j, "ps -a") {
			return []byte("postgres-18\tpostgres:18\trunning\tUp 2m\t0.0.0.0:5432->5432/tcp\tcom.docker.compose.service=postgres18,com.docker.compose.project.config_files=/repo/docker-compose.yml\n" +
				"etcd1\tetcd\trunning\tUp 2m\t\tcom.docker.compose.service=etcd1,com.docker.compose.project.config_files=/repo/docker-compose-patroni.yml\n" +
				"node1\tpatroni\trunning\tUp 2m\t0.0.0.0:15432->5432/tcp\tcom.docker.compose.service=node1,com.docker.compose.project.config_files=/repo/docker-compose-patroni.yml\n" +
				"haproxy-patroni\thaproxy\trunning\tUp 2m\t\tcom.docker.compose.service=haproxy-patroni,com.docker.compose.project.config_files=/repo/docker-compose-patroni.yml\n"), nil, 0, nil
		}
		if strings.Contains(j, "postgres-18") {
			pgExec = j
		}
		return []byte("18.1\tf\t2\tappdb\n"), nil, 0, nil
	}}
	h := NewServer(Config{Env: "innodb", Runner: r}).Handler()
	get := func(u string, out *StatusResponse) int {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, u, nil))
		if out != nil {
			*out = StatusResponse{}
			_ = json.Unmarshal(rec.Body.Bytes(), out)
		}
		return rec.Code
	}
	var sr StatusResponse
	if c := get("/api/status?env=postgres18", &sr); c != 200 || sr.Env != "postgres18" || sr.Engine != "postgres" || !sr.SupportsKill || len(sr.Nodes) != 1 || sr.Nodes[0].HostPort != 5432 || len(sr.Targets) != 1 || sr.Targets[0].Port != 5432 || !strings.Contains(pgExec, "postgres-18") || !strings.Contains(pgExec, "psql") {
		t.Fatalf("pg18: %d %+v exec=%q", c, sr, pgExec)
	}
	if c := get("/api/status?env=patroni", &sr); c != 200 || !sr.SupportsKill || len(sr.Nodes) != 1 || sr.Nodes[0].Container != "node1" || sr.Nodes[0].HostPort != 15432 || sr.Targets[0].Port != 15432 || sr.Proxy.DirectStatsURL == "" {
		t.Fatalf("patroni: %d %+v", c, sr)
	}
	if c := get("/api/status?env=innodb97", &sr); c != 200 || sr.Env != "innodb97" || !sr.SupportsKill || sr.Proxy.Container != "haproxy_innodb97" {
		t.Fatalf("innodb97: %d %+v", c, sr)
	}
	if c := get("/api/status?env=cockroach", &sr); c != 200 || sr.SupportsKill {
		t.Fatalf("cockroach supports_kill must be false: %d %+v", c, sr)
	}
	if c := get("/api/status?env=yugabyte", &sr); c != 200 || !sr.SupportsKill {
		t.Fatalf("yugabyte supports_kill must be true: %d %+v", c, sr)
	}
	if c := get("/api/status?env=mongo", &sr); c != 200 || !sr.SupportsKill {
		t.Fatalf("mongo supports_kill: %d", c)
	}
	if c := get("/api/status?env=unknown", nil); c != 400 {
		t.Fatalf("unknown: want 400 got %d", c)
	}
	ch := NewServer(Config{
		CustomEnv: &catalog.Environment{ID: "custom_gr", Category: catalog.CategoryCluster, Engine: "mysql", Status: catalog.StatusActive, Nodes: []catalog.NodeSpec{{ID: "c1", Container: "c1", HostPort: 4501}}, Proxies: []catalog.ProxySpec{{Name: "HAProxy", Container: "haproxy_custom", Type: "haproxy", StatsPort: 8499}}},
		Runner: &mockRunner{fn: func(_ context.Context, _ []byte, _ string, _ ...string) ([]byte, []byte, int, error) {
			return nil, nil, 0, nil
		}},
	}).Handler()
	for _, tc := range []struct {
		u    string
		want string
	}{{"/api/status?env=custom_gr", `"haproxy_custom"`}, {"/api/datasets?env=custom_gr", `"custom_gr"`}} {
		rec := httptest.NewRecorder()
		ch.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.u, nil))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), tc.want) {
			t.Fatalf("%s: want 200+%s got %d %s", tc.u, tc.want, rec.Code, rec.Body.String())
		}
	}
}

func TestAnnotateNodeProxyStatusAllCatalogStacks(t *testing.T) {
	cat := catalog.DefaultCatalog()
	for _, tc := range []struct {
		env, ctr, rw, ro string
		up               bool
		bks              []HAProxyBackend
	}{
		{"galera", "multi-db-docker-env-galera_01-1", "UP", "", true, []HAProxyBackend{{Proxy: "galera_nodes", Server: "galera_01", Status: "UP"}}},
		{"repli", "mariadb_01", "UP", "", true, []HAProxyBackend{{Proxy: "repli_master", Server: "mariadb_01", Status: "UP"}, {Proxy: "repli_slaves", Server: "mariadb_02", Status: "UP"}}},
		{"repli", "mariadb_02", "", "UP", true, []HAProxyBackend{{Proxy: "repli_slaves", Server: "mariadb_02", Status: "UP"}}},
		{"patroni", "node1", "UP", "DOWN", true, []HAProxyBackend{{Proxy: "pg_primary", Server: "node1", Status: "UP"}, {Proxy: "pg_replicas", Server: "node1", Status: "DOWN"}}},
		{"pgpool", "pgpool", "UP", "UP", true, []HAProxyBackend{{Proxy: "pgpool_rw", Server: "pgpool", Status: "UP"}, {Proxy: "pgpool_ro", Server: "pgpool", Status: "UP"}}},
		{"pgpool", "pg_node1", "", "", false, []HAProxyBackend{{Proxy: "pgpool_rw", Server: "pgpool", Status: "UP"}}},
		{"mongo", "mongo1", "UP", "", true, []HAProxyBackend{{Proxy: "mongo_primary", Server: "mongo1", Status: "UP"}}},
		{"cockroach", "crdb_node1", "UP", "", true, []HAProxyBackend{{Proxy: "cockroach_nodes", Server: "crdb_node1", Status: "UP"}}},
	} {
		e, _ := cat.Lookup(tc.env)
		px, _ := catalog.PrimaryProxy(e)
		ns := []NodeStatus{{ID: tc.ctr, Container: tc.ctr}}
		annotateNodeProxyStatus(ns, tc.bks, px)
		if ns[0].ProxyRWStatus != tc.rw || ns[0].ProxyROStatus != tc.ro || ns[0].ProxyRoutable != tc.up {
			t.Fatalf("%s/%s: %+v", tc.env, tc.ctr, ns[0])
		}
	}
}

func TestCatalogProxyStatusGaleraCompose(t *testing.T) {
	origHTTP := opsHTTPGet
	opsHTTPGet = func(_ context.Context, _ string) (string, error) { return "", errors.New("no http") }
	t.Cleanup(func() { opsHTTPGet = origHTTP })

	var socatArgs []string
	r := &mockRunner{fn: func(_ context.Context, stdin []byte, _ string, args ...string) ([]byte, []byte, int, error) {
		j, in := strings.Join(args, " "), string(stdin)
		switch {
		case strings.Contains(j, "ps -a"):
			return []byte("multi-db-docker-env-galera_01-1\tmariadb\trunning\tUp\t\tcom.docker.compose.service=galera_01,com.docker.compose.project.config_files=docker-compose-galera.yml\n" +
				"multi-db-docker-env-haproxy_galera-1\thaproxy\trunning\tUp\t\tcom.docker.compose.service=haproxy_galera,com.docker.compose.project.config_files=docker-compose-galera.yml\n" +
				"crdb_node1\tcockroach\trunning\tUp\t\tcom.docker.compose.service=crdb_node1,com.docker.compose.project.config_files=docker-compose-cockroach.yml\n" +
				"haproxy_cockroach\thaproxy\trunning\tUp\t\tcom.docker.compose.service=haproxy_cockroach,com.docker.compose.project.config_files=docker-compose-cockroach.yml\n"), nil, 0, nil
		case strings.Contains(j, "haproxy_galera") && strings.Contains(in, "GET /stats;csv"):
			return []byte("HTTP/1.0 200 OK\r\n\r\n# pxname,svname,status\ngalera_nodes,galera_01,UP\n"), nil, 0, nil
		case strings.Contains(j, "haproxy_cockroach") && strings.Contains(j, "socat"):
			socatArgs = append(socatArgs, j)
			return []byte("HTTP/1.0 200 OK\r\n\r\n# pxname,svname,status\ncockroach_nodes,crdb_node1,UP\n"), nil, 0, nil
		}
		return []byte("v\tro\tdbs\n11.8\t0\tlabdb\n"), nil, 0, nil
	}}
	h := NewServer(Config{Env: "innodb", Runner: r}).Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/status?env=galera", nil))
	var st StatusResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil || rec.Code != 200 || !st.Proxy.StatsReachable || len(st.Nodes) != 1 || st.Nodes[0].ProxyRWStatus != "UP" || !st.Nodes[0].ProxyRoutable {
		t.Fatalf("galera: %d %+v", rec.Code, st)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/status?env=cockroach", nil))
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil || rec.Code != 200 || !st.Proxy.StatsReachable || len(st.Nodes) != 1 || st.Nodes[0].ProxyRWStatus != "UP" || !st.Nodes[0].ProxyRoutable {
		t.Fatalf("cockroach: %d %+v", rec.Code, st)
	}
	if len(socatArgs) == 0 || !strings.Contains(socatArgs[0], "TCP:127.0.0.1:8404,shut-none") || strings.Contains(socatArgs[0], "15489") {
		t.Fatalf("expected internal port 8404 not host 15489: %v", socatArgs)
	}
}

func TestHAProxyStatsEnvRouting(t *testing.T) {
	origHTTP := opsHTTPGet
	opsHTTPGet = func(_ context.Context, _ string) (string, error) { return "", errors.New("no http") }
	t.Cleanup(func() { opsHTTPGet = origHTTP })

	failPatroniSocat := false
	var repliSocat string
	r := &mockRunner{fn: func(_ context.Context, stdin []byte, _ string, args ...string) ([]byte, []byte, int, error) {
		j, in := strings.Join(args, " "), string(stdin)
		switch {
		case strings.Contains(j, "ps -a"):
			return []byte("multi-db-docker-env-haproxy_galera-1\thaproxy\trunning\tUp\t\tcom.docker.compose.service=haproxy_galera,com.docker.compose.project.config_files=docker-compose-galera.yml\n" +
				"haproxy-patroni\thaproxy\trunning\tUp\t\tcom.docker.compose.service=haproxy-patroni,com.docker.compose.project.config_files=docker-compose-patroni.yml\n"), nil, 0, nil
		case strings.Contains(j, "multi-db-docker-env-haproxy_galera-1") && strings.Contains(j, "TCP:127.0.0.1:8404,shut-none") && strings.Contains(in, "GET /stats HTTP/1.0"):
			return []byte("HTTP/1.0 200 OK\r\n\r\n<html><script>x()</script>Galera Stats</html>"), nil, 0, nil
		case strings.Contains(j, "haproxy-patroni") && !failPatroniSocat && strings.Contains(j, "OPENSSL:127.0.0.1:7000,verify=0") && strings.Contains(in, "GET / HTTP/1.0"):
			return []byte("HTTP/1.0 200 OK\r\n\r\n<html>Patroni TLS</html>"), nil, 0, nil
		case strings.Contains(j, "haproxy-patroni") && strings.Contains(j, "wget --no-check-certificate -qO- https://127.0.0.1:7000/"):
			return []byte("<html>Patroni Wget</html>"), nil, 0, nil
		case strings.Contains(j, "haproxy_repli") && strings.Contains(j, "socat"):
			repliSocat = j
			return []byte("HTTP/1.0 200 OK\r\n\r\n<html>Repli Stats</html>"), nil, 0, nil
		case strings.Contains(j, "haproxy_custom") && strings.Contains(j, "socat"):
			return []byte("HTTP/1.0 200 OK\r\n\r\n<html>Custom Stats</html>"), nil, 0, nil
		}
		return nil, []byte("unhandled"), 1, errors.New("exit 1")
	}}
	h := NewServer(Config{Env: "innodb", Runner: r}).Handler()
	for _, tc := range []struct {
		u, want string
		code    int
	}{
		{"/haproxy-stats?env=galera", "Galera Stats", 200},
		{"/haproxy-stats?env=patroni", "Patroni TLS", 200},
		{"/haproxy-stats?env=pg17-baseline", "", 404},
		{"/haproxy-stats?env=postgres17", "", 404},
		{"/haproxy-stats?env=badenv", "", 400},
		{"/haproxy-stats?env=mysql80", "", 400},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.u, nil))
		if b := rec.Body.String(); rec.Code != tc.code || (tc.code == 200 && (rec.Header().Get("Cache-Control") != "no-store" || !strings.Contains(b, tc.want) || strings.Contains(b, "<script"))) {
			t.Fatalf("%s: want %d+%q cc=%q got %d %s", tc.u, tc.code, tc.want, rec.Header().Get("Cache-Control"), rec.Code, b)
		}
	}
	failPatroniSocat = true
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/haproxy-stats?env=patroni", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Patroni Wget") {
		t.Fatalf("patroni wget fallback: %d %s", rec.Code, rec.Body.String())
	}
	rh := NewServer(Config{Env: "repli", StatsPort: 18405, Runner: r}).Handler()
	rec = httptest.NewRecorder()
	rh.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/haproxy-stats", nil))
	if rec.Code != 200 || !strings.Contains(repliSocat, "TCP:127.0.0.1:8404,shut-none") || strings.Contains(repliSocat, "18405") {
		t.Fatalf("repli split port: code=%d socat=%q", rec.Code, repliSocat)
	}
	var sfURLs []string
	sfh := NewServer(Config{Env: "innodb", Runner: r, StatsFetcher: func(_ context.Context, u string) (string, error) {
		sfURLs = append(sfURLs, u)
		return "<html>sf</html>", nil
	}}).Handler()
	for _, u := range []string{"/haproxy-stats?env=patroni", "/haproxy-stats?env=galera"} {
		rec = httptest.NewRecorder()
		sfh.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, u, nil))
		if rec.Code != 200 {
			t.Fatalf("sf %s: %d", u, rec.Code)
		}
	}
	if len(sfURLs) != 2 || sfURLs[0] != "https://127.0.0.1:7000/" || sfURLs[1] != "http://127.0.0.1:8404/stats" {
		t.Fatalf("unexpected StatsFetcher URLs: %v", sfURLs)
	}
	ch := NewServer(Config{CustomEnv: &catalog.Environment{ID: "custom_gr", Category: catalog.CategoryCluster, Engine: "mysql", Status: catalog.StatusActive, Proxies: []catalog.ProxySpec{{Name: "HAProxy", Container: "haproxy_custom", Type: "haproxy", StatsPort: 8499}}}, Runner: r}).Handler()
	for _, u := range []string{"/haproxy-stats", "/haproxy-stats?env=custom_gr"} {
		rec = httptest.NewRecorder()
		ch.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, u, nil))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Custom Stats") {
			t.Fatalf("%s: %d %s", u, rec.Code, rec.Body.String())
		}
	}
}
