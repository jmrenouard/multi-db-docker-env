package webui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
)

type mockRunner struct {
	mu    sync.Mutex
	fn    func(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, []byte, int, error)
	calls [][]string
}

func (m *mockRunner) Run(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, []byte, int, error) {
	m.mu.Lock()
	m.calls = append(m.calls, append([]string{name}, args...))
	m.mu.Unlock()
	if m.fn != nil {
		return m.fn(ctx, stdin, name, args...)
	}
	return nil, nil, 0, nil
}

func TestCoreTemplatesAssetsAndHooks(t *testing.T) {
	fsys := fstest.MapFS{
		"assets/index.html":       {Data: []byte(`<h1>{{.Title}}|{{.Env}}|{{.Version}}|{{.StatsURL}}|{{.HasAdmin}}|{{.HasCatalog}}|{{.HasOps}}</h1>{{block "admin_panel" .}}{{end}}`)},
		"assets/admin_panel.html": {Data: []byte(`{{define "admin_panel"}}<div id="adm">OK</div>{{end}}`)},
		"assets/.keep":            {Data: []byte("")},
	}
	origAdmin, origCat, origOps := adminRouteRegistrar, catalogRouteRegistrar, opsRouteRegistrar
	adminRouteRegistrar, catalogRouteRegistrar = nil, nil
	opsRouteRegistrar = func(s *Server, mux *http.ServeMux) {
		mux.HandleFunc("/api/ops/ping", s.guardAPI(func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, 200, map[string]bool{"ok": true})
		}))
	}
	defer func() {
		adminRouteRegistrar, catalogRouteRegistrar, opsRouteRegistrar = origAdmin, origCat, origOps
	}()

	srv := NewServer(Config{Env: "innodb97", Version: "2.6.4", Port: 8090, Assets: fsys})
	h := srv.Handler()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "innodb97|2.6.4|/haproxy-stats|true|false|true") || !strings.Contains(rec.Body.String(), `id="adm"`) {
		t.Fatalf("index render: %d %s", rec.Code, rec.Body.String())
	}
	for _, p := range []string{"/admin.css", "/admin.js", "/catalog.css", "/catalog.js", "/ops.css", "/ops.js"} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
		if rec.Code != 200 {
			t.Fatalf("%s: want 200, got %d", p, rec.Code)
		}
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/.keep", nil))
	if rec.Code != 404 {
		t.Fatalf("dotfile must return 404, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/ops/ping", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"ok":true`) {
		t.Fatalf("ops hook: %d %s", rec.Code, rec.Body.String())
	}
}

func TestDetectEnvOriginGuardAndRedaction(t *testing.T) {
	r := &mockRunner{fn: func(_ context.Context, _ []byte, _ string, args ...string) ([]byte, []byte, int, error) {
		if len(args) > 0 && args[0] == "ps" {
			return []byte("mysql97_node1\nhaproxy_innodb97\n"), nil, 0, nil
		}
		return []byte("@@read_only\n0\n"), nil, 0, nil
	}}
	if got := DetectEnv(context.Background(), r); got != "innodb97" {
		t.Fatalf("DetectEnv: got %s, want innodb97", got)
	}
	srv := NewServer(Config{Env: "innodb97", Password: "secret-pw", Runner: r})
	if got := srv.redact("failed with secret-pw"); strings.Contains(got, "secret-pw") || !strings.Contains(got, "[REDACTED]") {
		t.Fatalf("redact failed: %q", got)
	}
	if primary := srv.findPrimaryNode(context.Background()); primary != "mysql97_node1" {
		t.Fatalf("findPrimaryNode: got %s", primary)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/test", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()
	srv.guardAPI(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })(rec, req)
	if rec.Code != 403 {
		t.Fatalf("cross-origin must return 403, got %d", rec.Code)
	}
	req.Header.Set("Origin", "http://127.0.0.1:8090")
	rec = httptest.NewRecorder()
	srv.guardAPI(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })(rec, req)
	if rec.Code != 200 {
		t.Fatalf("localhost origin must pass, got %d", rec.Code)
	}
}

func TestNewServerAndDetectEnvMultiCatalog(t *testing.T) {
	pSrv := NewServer(Config{Env: "patroni"})
	if pSrv.env.ID != "patroni" || pSrv.statsPort != 7000 || len(pSrv.env.Nodes) != 3 || envNodeHostPort(pSrv.env, pSrv.env.Nodes[0]) != 5432 {
		t.Fatalf("patroni env mismatch: %+v", pSrv.env)
	}
	pgSrv := NewServer(Config{Env: "postgres18"})
	if pgSrv.env.ID != "postgres18" || len(pgSrv.env.Nodes) != 1 || envNodeHostPort(pgSrv.env, pgSrv.env.Nodes[0]) != 5432 || len(pgSrv.routes) != 1 {
		t.Fatalf("postgres18 env mismatch: %+v routes=%+v", pgSrv.env, pgSrv.routes)
	}
	r := &mockRunner{fn: func(_ context.Context, _ []byte, _ string, a ...string) ([]byte, []byte, int, error) {
		if strings.Contains(strings.Join(a, " "), "-a --format") {
			return []byte("postgres-18\tpostgres:18\trunning\tUp 5m\t0.0.0.0:5432->5432/tcp\tcom.docker.compose.service=postgres18,com.docker.compose.project.config_files=/repo/docker-compose.yml\n"), nil, 0, nil
		}
		return []byte("postgres-18\n"), nil, 0, nil
	}}
	if got := DetectEnv(context.Background(), r); got != "postgres18" {
		t.Fatalf("DetectEnv: got %s, want postgres18", got)
	}
	gal, _ := catalog.DefaultCatalog().Lookup("galera")
	if rs := envRoutes(gal); len(rs) != 4 {
		t.Fatalf("galera ROPort=0 must omit haproxy_ro, got %+v", rs)
	}
	cSrv := NewServer(Config{
		CustomEnv: &catalog.Environment{ID: "custom_gr", Category: catalog.CategoryCluster, Engine: "mysql", Status: catalog.StatusActive, Nodes: []catalog.NodeSpec{{ID: "c1", Container: "c1", HostPort: 4501}}, Proxies: []catalog.ProxySpec{{Name: "HAProxy", Container: "haproxy_custom", Type: "haproxy", StatsPort: 8499}}},
		Runner: &mockRunner{fn: func(_ context.Context, _ []byte, _ string, _ ...string) ([]byte, []byte, int, error) {
			return []byte("ok\n"), nil, 0, nil
		}},
	})
	if px, ok := catalog.PrimaryProxy(cSrv.env); cSrv.env.ID != "custom_gr" || !ok || px.Container != "haproxy_custom" || cSrv.statsPort != 8499 {
		t.Fatalf("custom profile env mismatch: %+v px=%+v", cSrv.env, px)
	}
	qRec := httptest.NewRecorder()
	qReq := httptest.NewRequest(http.MethodPost, "/api/query", strings.NewReader(`{"target":"c1","sql":"SELECT 1"}`))
	cSrv.Handler().ServeHTTP(qRec, qReq)
	if qRec.Code != 200 {
		t.Fatalf("custom profile /api/query want 200 got %d: %s", qRec.Code, qRec.Body.String())
	}
}

func TestWriteJSONErrorAndDecodeJSONBody(t *testing.T) {
	rec := httptest.NewRecorder()
	writeJSONError(rec, http.StatusConflict, "busy")
	if rec.Code != 409 || !strings.Contains(rec.Body.String(), `"ok":false`) || !strings.Contains(rec.Body.String(), `"error":"busy"`) {
		t.Fatalf("writeJSONError: %d %s", rec.Code, rec.Body.String())
	}
	for _, tc := range []struct {
		name  string
		body  string
		nilB  bool
		limit int64
		want  bool
	}{
		{"nil", "", true, 64, false},
		{"eof", "", false, 64, false},
		{"bad", "{", false, 64, false},
		{"oversize", `{"a":"` + strings.Repeat("x", 40) + `"}`, false, 16, false},
		{"ok_extra", `{"a":"ok","extra":1}`, false, 64, true},
	} {
		r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
		if tc.nilB {
			r.Body = nil
		}
		w := httptest.NewRecorder()
		var dst struct {
			A string `json:"a"`
		}
		if got := decodeJSONBody(w, r, tc.limit, &dst); got != tc.want || (!tc.want && w.Code != 400) || (tc.want && dst.A != "ok") {
			t.Fatalf("%s: got=%v code=%d a=%q", tc.name, got, w.Code, dst.A)
		}
	}
}
