package webui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const sampleHAProxyCSV = "# pxname,svname,scur,smax,stot,bin,bout,status,downtime,check_status,check_duration,\n" +
	"mysql_rw,FRONTEND,1,4,12,1024,4096,OPEN,,,,\n" +
	"mysql_primary,mysql_node1,1,4,12,1024,4096,UP,0,L4OK,2,\n" +
	"mysql_secondaries,mysql_node2,0,2,5,512,2048,UP,0,L4OK,1,\n"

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
	if !st.Proxy.StatsReachable || len(st.Proxy.Frontends) != 1 || len(st.Proxy.Backends) != 2 || st.Proxy.StatsURL != "/haproxy-stats" {
		t.Fatalf("proxy: %+v", st.Proxy)
	}
	if len(st.Nodes) != 3 || st.Nodes[0].MemberRole != "PRIMARY" || !st.Nodes[1].SuperReadOnly || st.Nodes[2].Reachable {
		t.Fatalf("nodes: %+v", st.Nodes)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/haproxy-stats", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "HAProxy Stats") {
		t.Fatalf("html: %d", rec.Code)
	}
	if s97 := NewServer(Config{Env: "innodb97", Runner: r}); s97.profile.StatsPort != 8410 || s97.profile.RWPort != 6946 || s97.profile.Nodes[0].ID != "mysql97_node1" {
		t.Fatalf("innodb97: %+v", s97.profile)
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
}
