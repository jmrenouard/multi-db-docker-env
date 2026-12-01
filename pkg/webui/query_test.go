package webui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestQueryPerNodeErrorsAllowlistAndTruncation(t *testing.T) {
	var lastArgs []string
	var lastStdin string
	r := &mockRunner{fn: func(_ context.Context, stdin []byte, _ string, args ...string) ([]byte, []byte, int, error) {
		lastArgs, lastStdin = args, string(stdin)
		joined := strings.Join(args, " ")
		if strings.HasPrefix(joined, "ps ") {
			return []byte("mysql_node1\trunning\tUp 1h\n"), nil, 0, nil
		}
		if strings.Contains(joined, "6447") {
			return []byte("__mdb_host\t__mdb_ro\nmysql_node2\t1\n"), []byte("ERROR 1290 with topsecret: --super-read-only"), 1, errors.New("exit 1")
		}
		return []byte("__mdb_host\t__mdb_ro\nmysql_node1\t0\ncol1\tcol2\na\\tb\tc\\nd\n2\trow2\n3\trow3\n"), nil, 0, nil
	}}
	h := NewServer(Config{Env: "innodb", Password: "topsecret", MaxRows: 2, Runner: r}).Handler()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/query", strings.NewReader(`{"target":"mysql_node1","database":"sakila","sql":"SELECT 1"}`)))
	var qr QueryResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &qr)
	if !qr.OK || qr.Hostname != "mysql_node1" || qr.ReadOnly || !qr.Truncated || qr.RowCount != 2 || qr.Rows[0][0] != "a\tb" || qr.Rows[0][1] != "c\nd" {
		t.Fatalf("query response: %+v", qr)
	}
	if strings.Contains(strings.Join(lastArgs, " "), "SELECT 1") || !strings.Contains(lastStdin, "SELECT 1") {
		t.Fatalf("SQL must be piped via stdin only: args=%v", lastArgs)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/query", strings.NewReader(`{"target":"haproxy_ro","sql":"CREATE DATABASE x;"}`)))
	_ = json.Unmarshal(rec.Body.Bytes(), &qr)
	if qr.OK || qr.Hostname != "mysql_node2" || !qr.ReadOnly || strings.Contains(qr.Error, "topsecret") || !strings.Contains(qr.Error, "[REDACTED]") {
		t.Fatalf("ro error response: %+v", qr)
	}
	for _, body := range []string{`{"target":"evil;rm","sql":"SELECT 1"}`, `{"target":"mysql_node1","database":"bad;db","sql":"SELECT 1"}`, `{"target":"mysql_node1","sql":"   "}`} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/query", strings.NewReader(body)))
		if rec.Code != 400 {
			t.Fatalf("want 400 for %s, got %d", body, rec.Code)
		}
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/query", nil))
	if rec.Code != 405 {
		t.Fatalf("want 405, got %d", rec.Code)
	}
}
