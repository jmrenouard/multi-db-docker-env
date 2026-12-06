package webui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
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
