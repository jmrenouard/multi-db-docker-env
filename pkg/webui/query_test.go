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

func TestQueryMultiEnvCatalogAndCrossEnvRouting(t *testing.T) {
	r := &mockRunner{fn: func(_ context.Context, _ []byte, _ string, a ...string) ([]byte, []byte, int, error) {
		j := strings.Join(a, " ")
		if strings.Contains(j, "ps -a") {
			return []byte("postgres-18\tpostgres:18\trunning\tUp 2m\t\tcom.docker.compose.service=postgres18,com.docker.compose.project.config_files=/repo/docker-compose.yml\n" +
				"node1\tpatroni\trunning\tUp 2m\t\tcom.docker.compose.service=node1,com.docker.compose.project.config_files=/repo/docker-compose-patroni.yml\n" +
				"mongo1\tmongo:7\trunning\tUp 2m\t\tcom.docker.compose.service=mongo1,com.docker.compose.project.config_files=/repo/docker-compose-mongo-rs.yml\n" +
				"crdb_node1\tcockroach:25.4\trunning\tUp 2m\t\tcom.docker.compose.service=crdb_node1,com.docker.compose.project.config_files=/repo/docker-compose-cockroach.yml\n" +
				"yb_node1\tyugabyte:2026.1\trunning\tUp 2m\t\tcom.docker.compose.service=yb_node1,com.docker.compose.project.config_files=/repo/docker-compose-yugabyte.yml\n"), nil, 0, nil
		}
		if strings.Contains(j, "/cockroach/cockroach") {
			return []byte("val\n42\n"), nil, 0, nil
		}
		if strings.Contains(j, "mongosh") {
			return []byte("{ ok: 1 }\n"), nil, 0, nil
		}
		if strings.Contains(j, "ysqlsh") && (!strings.Contains(j, "PGSSLMODE=verify-ca") || !strings.Contains(j, "PGSSLROOTCERT=/home/yugabyte/certs/ca.crt")) {
			return nil, []byte("missing yugabyte TLS env: " + j), 1, errors.New("missing TLS env")
		}
		if strings.Contains(j, "mysql97_node1") {
			return []byte("__mdb_host\t__mdb_ro\nmysql97_node1\t0\nv\n9.7\n"), nil, 0, nil
		}
		if strings.Contains(j, "-h haproxy") {
			if !strings.Contains(j, " mysql_node1 ") {
				return nil, []byte("missing node container"), 1, errors.New("empty container")
			}
			return []byte("__mdb_host\t__mdb_ro\nmysql_node1\t0\nv\n8.4\n"), nil, 0, nil
		}
		return []byte("id\tname\n1\tok\n"), nil, 0, nil
	}}
	h := NewServer(Config{Env: "patroni", Runner: r}).Handler()
	for _, tc := range []struct {
		body, eng, tgt string
		code           int
	}{
		{`{"target":"node1","sql":"SELECT 1"}`, "postgres", "node1", 200},
		{`{"env":"postgres18","target":"postgres-18","sql":"SELECT 1"}`, "postgres", "postgres-18", 200},
		{`{"env":"mongo","target":"mongo1","sql":"db.runCommand({ping:1})"}`, "mongodb", "mongo1", 200},
		{`{"env":"cockroach","target":"crdb_node1","sql":"SELECT 1"}`, "cockroachdb", "crdb_node1", 200},
		{`{"env":"yugabyte","target":"yb_node1","sql":"SELECT 1"}`, "yugabytedb", "yb_node1", 200},
		{`{"env":"innodb97","target":"mysql97_node1","sql":"SELECT @@version"}`, "mysql", "mysql97_node1", 200},
		{`{"env":"innodb","target":"haproxy_rw","sql":"SELECT @@version"}`, "mysql", "haproxy_rw", 200},
		{`{"env":"postgres18","target":"mongo1","sql":"SELECT 1"}`, "", "", 400},
		{`{"env":"unknown","target":"postgres-18","sql":"SELECT 1"}`, "", "", 400},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/query", strings.NewReader(tc.body)))
		if rec.Code != tc.code {
			t.Fatalf("%s: %d %s", tc.body, rec.Code, rec.Body.String())
		}
		if tc.code == 200 {
			var qr QueryResponse
			_ = json.Unmarshal(rec.Body.Bytes(), &qr)
			if !qr.OK || qr.Engine != tc.eng || qr.Target != tc.tgt || qr.RowCount != 1 {
				t.Fatalf("%s: %+v", tc.body, qr)
			}
		}
	}
}
