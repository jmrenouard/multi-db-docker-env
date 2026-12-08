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

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
)

type adminCall struct{ ctr, sql string }

type adminMockRunner struct {
	t     *testing.T
	mu    sync.Mutex
	calls []adminCall
	fn    func(ctr, sql string) (string, string, int, error)
}

func (m *adminMockRunner) Run(_ context.Context, stdin []byte, _ string, args ...string) ([]byte, []byte, int, error) {
	ctr := ""
	for i, a := range args {
		if strings.Contains(a, ";") {
			m.t.Errorf("docker CLI arg contains semicolon (Windows docker.cmd hazard): %q", a)
		}
		if a == "mysql" && i > 0 {
			ctr = args[i-1]
		}
	}
	sql := string(stdin)
	m.mu.Lock()
	m.calls = append(m.calls, adminCall{ctr, sql})
	m.mu.Unlock()
	if m.fn != nil {
		out, se, code, err := m.fn(ctr, sql)
		return []byte(out), []byte(se), code, err
	}
	return nil, nil, 0, nil
}

func (m *adminMockRunner) hasSQL(ctr, sub string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, c := range m.calls {
		if (ctr == "" || c.ctr == ctr) && strings.Contains(c.sql, sub) {
			return true
		}
	}
	return false
}

func newAdminTestSrv(t *testing.T, env string, fn func(ctr, sql string) (string, string, int, error)) (*Server, *adminMockRunner) {
	mr := &adminMockRunner{t: t, fn: fn}
	return NewServer(Config{Env: env, Password: "test_secret_pwd", Runner: mr}), mr
}

func adminReq(t *testing.T, h http.Handler, method, path, body string, want int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewReader([]byte(body)))
	req.Header.Set("Origin", "http://127.0.0.1:8090")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if want != 0 && rec.Code != want {
		t.Fatalf("%s %s body=%s: got %d want %d (%s)", method, path, body, rec.Code, want, rec.Body.String())
	}
	return rec
}

func roReply(primary, ctr string) (string, string, int, error) {
	if ctr == primary {
		return "@@read_only\n0\n", "", 0, nil
	}
	return "@@read_only\n1\n", "", 0, nil
}

func TestAdminGRDetailsHealthyAndMismatch(t *testing.T) {
	t.Run("innodb84_healthy", func(t *testing.T) {
		srv, _ := newAdminTestSrv(t, "innodb", func(ctr, sql string) (string, string, int, error) {
			switch {
			case strings.Contains(sql, "SELECT @@read_only;"):
				return roReply("mysql_node1", ctr)
			case strings.Contains(sql, "@@server_uuid"):
				ro := "1\t1"
				if ctr == "mysql_node1" {
					ro = "0\t0"
				}
				return "u\tv\tr\ts\nuuid-" + ctr + "\t8.4.11\t" + ro + "\n", "", 0, nil
			case strings.Contains(sql, "@@group_replication_group_name"):
				return "g\ts\tf\tc\naaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee\t1\tQUOTA\tEVENTUAL\n", "", 0, nil
			case strings.Contains(sql, "replication_group_members m"):
				return "id\th\tp\tst\tr\tv\tq\tc\tcf\trv\tra\n" +
					"11111111-1111-1111-1111-111111111111\tmysql_node1\t3306\tONLINE\tPRIMARY\t8.4.11\t0\t42\t0\t1\t0\n" +
					"22222222-2222-2222-2222-222222222222\tmysql_node2\t3306\tONLINE\tSECONDARY\t8.4.11\t1\t40\t2\t0\t3\n" +
					"33333333-3333-3333-3333-333333333333\tmysql_node3\t3306\tONLINE\tSECONDARY\t8.4.11\t0\t41\t0\t0\t0\n", "", 0, nil
			}
			return "", "", 0, nil
		})
		rec := adminReq(t, srv.Handler(), http.MethodGet, "/api/admin/gr/details", "", http.StatusOK)
		var resp GRDetailsResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if !resp.SinglePrimaryMode || !resp.HAProxyPrimaryMatch || resp.Warning != "" || resp.OnlineMembers != 3 {
			t.Fatalf("unexpected header: %+v", resp)
		}
		if len(resp.Members) != 3 || resp.Members[0].TxChecked != 42 || resp.Members[1].ConflictsDetected != 2 || !resp.Members[1].SuperReadOnly || resp.Members[0].ReadOnly {
			t.Fatalf("unexpected members: %+v", resp.Members)
		}
		adminReq(t, srv.Handler(), http.MethodPost, "/api/admin/gr/details", "", http.StatusMethodNotAllowed)
	})

	t.Run("innodb97_mismatch_and_offline", func(t *testing.T) {
		srv, _ := newAdminTestSrv(t, "innodb97", func(ctr, sql string) (string, string, int, error) {
			switch {
			case strings.Contains(sql, "SELECT @@read_only;"):
				return roReply("mysql97_node2", ctr)
			case strings.Contains(sql, "@@server_uuid"):
				ro := "1\t1"
				if ctr == "mysql97_node2" {
					ro = "0\t0"
				}
				return "u\tv\tr\ts\nuuid-" + ctr + "\t9.7.2\t" + ro + "\n", "", 0, nil
			case strings.Contains(sql, "@@group_replication_group_name"):
				return "g\ts\tf\tc\nbbbbbbbb-9700-4000-8000-000000000097\t1\tQUOTA\tBEFORE_ON_PRIMARY_FAILOVER\n", "", 0, nil
			case strings.Contains(sql, "replication_group_members m"):
				return "id\th\tp\tst\tr\tv\tq\tc\tcf\trv\tra\n" +
					"11111111-1111-1111-1111-111111111111\tmysql97_node1\t3306\tONLINE\tSECONDARY\t9.7.2\t0\t10\t0\t0\t0\n" +
					"22222222-2222-2222-2222-222222222222\tmysql97_node2\t3306\tONLINE\tPRIMARY\t9.7.2\t0\t10\t0\t0\t0\n", "", 0, nil
			}
			return "", "", 0, nil
		})
		rec := adminReq(t, srv.Handler(), http.MethodGet, "/api/admin/gr/details", "", http.StatusOK)
		var resp GRDetailsResponse
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		if resp.Env != "innodb97" || resp.EngineVersion != "9.7" || resp.HAProxyPrimaryMatch || resp.Warning == "" {
			t.Fatalf("expected mismatch warning: %+v", resp)
		}
		if len(resp.Members) != 3 || resp.Members[2].ID != "mysql97_node3" || resp.Members[2].MemberState != "OFFLINE" {
			t.Fatalf("expected offline mysql97_node3: %+v", resp.Members)
		}
	})

	t.Run("custom_profile_details_and_action", func(t *testing.T) {
		ce := catalog.Environment{ID: "custom_gr", Category: catalog.CategoryCluster, Engine: "mysql", Status: catalog.StatusActive, Nodes: []catalog.NodeSpec{{ID: "c1", Container: "c1", HostPort: 4501}}, Proxies: []catalog.ProxySpec{{Name: "HAProxy", Container: "haproxy_custom", Type: "haproxy", StatsPort: 8499}}}
		srv := NewServer(Config{Env: "custom_gr", Password: "test_secret_pwd", CustomEnv: &ce, Runner: &adminMockRunner{t: t}})
		rec := adminReq(t, srv.Handler(), http.MethodGet, "/api/admin/gr/details?env=custom_gr", "", http.StatusOK)
		if !strings.Contains(rec.Body.String(), `"custom_gr"`) || !strings.Contains(rec.Body.String(), `"c1"`) {
			t.Fatalf("unexpected custom details: %s", rec.Body.String())
		}
		adminReq(t, srv.Handler(), http.MethodPost, "/api/admin/gr/action", `{"env":"custom_gr","action":"start_gr","target":"c1","confirm":true}`, http.StatusOK)
		adminReq(t, srv.Handler(), http.MethodGet, "/api/admin/schemas?env=custom_gr", "", http.StatusOK)
	})
}

func TestAdminGRDetailsLiveHAProxyMatch(t *testing.T) {
	newLiveSrv := func(t *testing.T, env, csvBody string, fn func(ctr, sql string) (string, string, int, error)) *Server {
		mr := &adminMockRunner{t: t, fn: fn}
		return NewServer(Config{
			Env:      env,
			Password: "test_secret_pwd",
			Runner:   mr,
			StatsFetcher: func(_ context.Context, _ string) (string, error) {
				return csvBody, nil
			},
		})
	}

	t.Run("single_primary_failover_to_node2_aligned", func(t *testing.T) {
		csv := "# pxname,svname,status,check_status,\n" +
			"mysql_primary,mysql_node1,DOWN,L7STS,\n" +
			"mysql_primary,mysql_node2,UP,L7OK,\n" +
			"mysql_primary,mysql_node3,DOWN,L7STS,\n"
		srv := newLiveSrv(t, "innodb", csv, func(ctr, sql string) (string, string, int, error) {
			switch {
			case strings.Contains(sql, "SELECT @@read_only;"):
				return roReply("mysql_node2", ctr)
			case strings.Contains(sql, "@@server_uuid"):
				ro := "1\t1"
				if ctr == "mysql_node2" {
					ro = "0\t0"
				}
				return "u\tv\tr\ts\nuuid-" + ctr + "\t8.4.11\t" + ro + "\n", "", 0, nil
			case strings.Contains(sql, "@@group_replication_group_name"):
				return "g\ts\tf\tc\naaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee\t1\tQUOTA\tEVENTUAL\n", "", 0, nil
			case strings.Contains(sql, "replication_group_members m"):
				return "id\th\tp\tst\tr\tv\tq\tc\tcf\trv\tra\n" +
					"11111111-1111-1111-1111-111111111111\tmysql_node1\t3306\tONLINE\tSECONDARY\t8.4.11\t0\t10\t0\t0\t0\n" +
					"22222222-2222-2222-2222-222222222222\tmysql_node2\t3306\tONLINE\tPRIMARY\t8.4.11\t0\t10\t0\t0\t0\n" +
					"33333333-3333-3333-3333-333333333333\tmysql_node3\t3306\tONLINE\tSECONDARY\t8.4.11\t0\t10\t0\t0\t0\n", "", 0, nil
			}
			return "", "", 0, nil
		})
		rec := adminReq(t, srv.Handler(), http.MethodGet, "/api/admin/gr/details", "", http.StatusOK)
		var resp GRDetailsResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if !resp.HAProxyPrimaryMatch || resp.HAProxyPrimary != "mysql_node2" || resp.PrimaryHost != "mysql_node2" || resp.Warning != "" {
			t.Fatalf("expected failover aligned to mysql_node2: %+v", resp)
		}
	})

	t.Run("multi_primary_node1_offline_aligned", func(t *testing.T) {
		csv := "# pxname,svname,status,check_status,\n" +
			"mysql_primary,mysql_node1,DOWN,L7STS,\n" +
			"mysql_primary,mysql_node2,UP,L7OK,\n" +
			"mysql_primary,mysql_node3,UP,L7OK,\n"
		srv := newLiveSrv(t, "innodb", csv, func(ctr, sql string) (string, string, int, error) {
			switch {
			case strings.Contains(sql, "SELECT @@read_only;"):
				return roReply("mysql_node2", ctr)
			case strings.Contains(sql, "@@server_uuid"):
				ro := "0\t0"
				if ctr == "mysql_node1" {
					ro = "1\t1"
				}
				return "u\tv\tr\ts\nuuid-" + ctr + "\t8.4.11\t" + ro + "\n", "", 0, nil
			case strings.Contains(sql, "@@group_replication_group_name"):
				return "g\ts\tf\tc\naaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee\t0\tQUOTA\tEVENTUAL\n", "", 0, nil
			case strings.Contains(sql, "replication_group_members m"):
				return "id\th\tp\tst\tr\tv\tq\tc\tcf\trv\tra\n" +
					"22222222-2222-2222-2222-222222222222\tmysql_node2\t3306\tONLINE\tPRIMARY\t8.4.11\t0\t10\t0\t0\t0\n" +
					"33333333-3333-3333-3333-333333333333\tmysql_node3\t3306\tONLINE\tPRIMARY\t8.4.11\t0\t10\t0\t0\t0\n", "", 0, nil
			}
			return "", "", 0, nil
		})
		rec := adminReq(t, srv.Handler(), http.MethodGet, "/api/admin/gr/details", "", http.StatusOK)
		var resp GRDetailsResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if resp.SinglePrimaryMode || !resp.HAProxyPrimaryMatch || resp.HAProxyPrimary != "mysql_node2, mysql_node3" || resp.Warning != "" {
			t.Fatalf("expected multi-primary aligned to node2+node3: %+v", resp)
		}
	})

	t.Run("multi_primary_stale_offline_node1_up_in_haproxy_mismatches", func(t *testing.T) {
		csv := "# pxname,svname,status,check_status,\n" +
			"mysql_primary,mysql_node1,UP,L4OK,\n" +
			"mysql_primary,mysql_node2,DOWN,L7STS,\n" +
			"mysql_primary,mysql_node3,DOWN,L7STS,\n"
		srv := newLiveSrv(t, "innodb", csv, func(ctr, sql string) (string, string, int, error) {
			switch {
			case strings.Contains(sql, "SELECT @@read_only;"):
				return roReply("mysql_node2", ctr)
			case strings.Contains(sql, "@@server_uuid"):
				ro := "0\t0"
				if ctr == "mysql_node1" {
					ro = "1\t1"
				}
				return "u\tv\tr\ts\nuuid-" + ctr + "\t8.4.11\t" + ro + "\n", "", 0, nil
			case strings.Contains(sql, "@@group_replication_group_name"):
				return "g\ts\tf\tc\naaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee\t0\tQUOTA\tEVENTUAL\n", "", 0, nil
			case strings.Contains(sql, "replication_group_members m"):
				return "id\th\tp\tst\tr\tv\tq\tc\tcf\trv\tra\n" +
					"22222222-2222-2222-2222-222222222222\tmysql_node2\t3306\tONLINE\tPRIMARY\t8.4.11\t0\t10\t0\t0\t0\n" +
					"33333333-3333-3333-3333-333333333333\tmysql_node3\t3306\tONLINE\tPRIMARY\t8.4.11\t0\t10\t0\t0\t0\n", "", 0, nil
			}
			return "", "", 0, nil
		})
		rec := adminReq(t, srv.Handler(), http.MethodGet, "/api/admin/gr/details", "", http.StatusOK)
		var resp GRDetailsResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if resp.HAProxyPrimaryMatch || resp.Warning == "" {
			t.Fatalf("expected mismatch warning when offline node1 is UP in HAProxy: %+v", resp)
		}
	})

	t.Run("zero_up_backends_in_haproxy_mismatches", func(t *testing.T) {
		csv := "# pxname,svname,status,check_status,\n" +
			"mysql_primary,mysql_node1,DOWN,L7STS,\n" +
			"mysql_primary,mysql_node2,DOWN,L7STS,\n" +
			"mysql_primary,mysql_node3,DOWN,L7STS,\n"
		srv := newLiveSrv(t, "innodb", csv, func(ctr, sql string) (string, string, int, error) {
			switch {
			case strings.Contains(sql, "SELECT @@read_only;"):
				return roReply("mysql_node1", ctr)
			case strings.Contains(sql, "@@server_uuid"):
				ro := "1\t1"
				if ctr == "mysql_node1" {
					ro = "0\t0"
				}
				return "u\tv\tr\ts\nuuid-" + ctr + "\t8.4.11\t" + ro + "\n", "", 0, nil
			case strings.Contains(sql, "@@group_replication_group_name"):
				return "g\ts\tf\tc\naaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee\t1\tQUOTA\tEVENTUAL\n", "", 0, nil
			case strings.Contains(sql, "replication_group_members m"):
				return "id\th\tp\tst\tr\tv\tq\tc\tcf\trv\tra\n" +
					"11111111-1111-1111-1111-111111111111\tmysql_node1\t3306\tONLINE\tPRIMARY\t8.4.11\t0\t10\t0\t0\t0\n", "", 0, nil
			}
			return "", "", 0, nil
		})
		rec := adminReq(t, srv.Handler(), http.MethodGet, "/api/admin/gr/details", "", http.StatusOK)
		var resp GRDetailsResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if resp.HAProxyPrimaryMatch || resp.HAProxyPrimary != "" || !strings.Contains(resp.Warning, "no UP backend") {
			t.Fatalf("expected no UP backend warning: %+v", resp)
		}
	})
}

func TestAdminGRActionsAndQuorumGuard(t *testing.T) {
	online := "2"
	srv, mr := newAdminTestSrv(t, "innodb", func(ctr, sql string) (string, string, int, error) {
		if strings.Contains(sql, "SELECT @@read_only;") {
			return roReply("mysql_node1", ctr)
		}
		if strings.Contains(sql, "COUNT(*)") {
			return "c\n" + online + "\n", "", 0, nil
		}
		return "ok\n1\n", "", 0, nil
	})
	h := srv.Handler()
	for _, b := range []string{
		`{"action":"mode_multi_primary","confirm":false}`,
		`{"action":"switch_primary","member_uuid":"bad';DROP","confirm":true}`,
		`{"action":"start_gr","target":"haproxy_rw","confirm":true}`,
		`{"action":"drop_all","confirm":true}`,
	} {
		adminReq(t, h, http.MethodPost, "/api/admin/gr/action", b, http.StatusBadRequest)
	}
	uuid := "22222222-2222-2222-2222-222222222222"
	adminReq(t, h, http.MethodPost, "/api/admin/gr/action", `{"action":"switch_primary","member_uuid":"`+uuid+`","confirm":true}`, http.StatusOK)
	if !mr.hasSQL("mysql_node1", "group_replication_set_as_primary('"+uuid+"')") {
		t.Fatal("missing set_as_primary")
	}
	adminReq(t, h, http.MethodPost, "/api/admin/gr/action", `{"action":"mode_multi_primary","confirm":true}`, http.StatusOK)
	adminReq(t, h, http.MethodPost, "/api/admin/gr/action", `{"action":"mode_single_primary","confirm":true}`, http.StatusOK)
	adminReq(t, h, http.MethodPost, "/api/admin/gr/action", `{"action":"mode_single_primary","member_uuid":"`+uuid+`","confirm":true}`, http.StatusOK)
	adminReq(t, h, http.MethodPost, "/api/admin/gr/action", `{"action":"start_gr","target":"mysql_node3","confirm":true}`, http.StatusOK)

	rec := adminReq(t, h, http.MethodPost, "/api/admin/gr/action", `{"action":"stop_gr","target":"mysql_node2","confirm":true}`, http.StatusConflict)
	if !strings.Contains(rec.Body.String(), `"quorum_warning":true`) || mr.hasSQL("mysql_node2", "STOP GROUP_REPLICATION") {
		t.Fatalf("quorum guard failed: %s", rec.Body.String())
	}
	adminReq(t, h, http.MethodPost, "/api/admin/gr/action", `{"action":"stop_gr","target":"mysql_node2","confirm":true,"force":true}`, http.StatusOK)
	if !mr.hasSQL("mysql_node2", "STOP GROUP_REPLICATION;") {
		t.Fatal("missing forced STOP GROUP_REPLICATION")
	}
}

func TestAdminProcesslistAndKill(t *testing.T) {
	srv, mr := newAdminTestSrv(t, "innodb", func(_, sql string) (string, string, int, error) {
		if strings.Contains(sql, "performance_schema.processlist") {
			return "ID\tUSER\tHOST\tDB\tCOMMAND\tTIME\tSTATE\tINFO\n" +
				"42\troot\t10.9.0.1:5000\temployees\tQuery\t5\texecuting\tSELECT 1\n" +
				"43\tapp\t10.9.0.2:5001\t\tSleep\t12\t\t\n", "", 0, nil
		}
		return "", "", 0, nil
	})
	h := srv.Handler()
	rec := adminReq(t, h, http.MethodGet, "/api/admin/processlist?target=mysql_node2", "", http.StatusOK)
	var pl struct {
		Target  string          `json:"target"`
		Threads []ProcessThread `json:"threads"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &pl)
	if pl.Target != "mysql_node2" || len(pl.Threads) != 2 || pl.Threads[1].Command != "Sleep" {
		t.Fatalf("unexpected processlist: %+v", pl)
	}
	adminReq(t, h, http.MethodPost, "/api/admin/kill", `{"target":"mysql_node2","thread_id":42,"mode":"query"}`, http.StatusOK)
	adminReq(t, h, http.MethodPost, "/api/admin/kill", `{"target":"mysql_node2","thread_id":43,"mode":"connection"}`, http.StatusOK)
	if !mr.hasSQL("mysql_node2", "KILL QUERY 42;") || !mr.hasSQL("mysql_node2", "KILL CONNECTION 43;") {
		t.Fatal("missing KILL SQL")
	}
	for _, b := range []string{
		`{"target":"mysql_node2","thread_id":0,"mode":"query"}`,
		`{"target":"mysql_node2","thread_id":-1,"mode":"connection"}`,
		`{"target":"mysql_node2","thread_id":10,"mode":"bad"}`,
		`{"target":"unknown","thread_id":10,"mode":"query"}`,
	} {
		adminReq(t, h, http.MethodPost, "/api/admin/kill", b, http.StatusBadRequest)
	}
}

func TestAdminSchemasUsersAndVariables(t *testing.T) {
	failUser := false
	srv, mr := newAdminTestSrv(t, "innodb", func(ctr, sql string) (string, string, int, error) {
		switch {
		case strings.Contains(sql, "SELECT @@read_only;"):
			return roReply("mysql_node1", ctr)
		case strings.Contains(sql, "information_schema.SCHEMATA"):
			return "s\tc\tt\te\tr\td\ti\nemployees\tutf8mb4\temp\tInnoDB\t1000\t12.50\t2.25\nempty_db\tutf8mb4\t\t\t0\t0.00\t0.00\nmysql\tutf8mb4\tuser\tInnoDB\t6\t0.10\t0.00\n", "", 0, nil
		case strings.Contains(sql, "FROM mysql.user"):
			return "u\th\tp\tl\ts\nroot\t%\tcaching_sha2_password\tN\t\nrepl_user\t%\tcaching_sha2_password\tN\t\nmysql.sys\tlocalhost\tcaching_sha2_password\tY\t\napp_ro\t%\tcaching_sha2_password\tN\tANY\n", "", 0, nil
		case strings.Contains(sql, "CREATE USER") && failUser:
			return "", "ERROR 1819: Secret'Pass\\1 fails policy", 1, nil
		case strings.Contains(sql, "SHOW GLOBAL VARIABLES"):
			return "Variable_name\tValue\ngroup_replication_consistency\tEVENTUAL\nmax_connections\t151\n", "", 0, nil
		}
		return "", "", 0, nil
	})
	h := srv.Handler()

	// Schemas.
	rec := adminReq(t, h, http.MethodGet, "/api/admin/schemas", "", http.StatusOK)
	if !strings.Contains(rec.Body.String(), `"empty_db"`) || !strings.Contains(rec.Body.String(), `"system":true`) {
		t.Fatalf("schemas list: %s", rec.Body.String())
	}
	adminReq(t, h, http.MethodPost, "/api/admin/schemas", `{"action":"create","name":"app_db"}`, http.StatusOK)
	if !mr.hasSQL("mysql_node1", "CREATE DATABASE `app_db`;") {
		t.Fatal("missing default CREATE DATABASE")
	}
	adminReq(t, h, http.MethodPost, "/api/admin/schemas", `{"action":"create","name":"app_cs","charset":"utf8mb4"}`, http.StatusOK)
	if !mr.hasSQL("mysql_node1", "CREATE DATABASE `app_cs` CHARACTER SET utf8mb4;") {
		t.Fatal("missing CHARACTER SET utf8mb4")
	}
	adminReq(t, h, http.MethodPost, "/api/admin/schemas", `{"action":"create","name":"app_cs","charset":"utf8;DROP"}`, http.StatusBadRequest)
	adminReq(t, h, http.MethodPost, "/api/admin/schemas", `{"action":"drop","name":"app_db","confirm":true}`, http.StatusOK)
	adminReq(t, h, http.MethodPost, "/api/admin/schemas", `{"action":"drop","name":"mysql","confirm":true}`, http.StatusForbidden)
	adminReq(t, h, http.MethodPost, "/api/admin/schemas", `{"action":"drop","name":"app_db","confirm":false}`, http.StatusBadRequest)
	adminReq(t, h, http.MethodPost, "/api/admin/schemas", `{"action":"create","name":"bad;drop"}`, http.StatusBadRequest)

	// Users.
	rec = adminReq(t, h, http.MethodGet, "/api/admin/users", "", http.StatusOK)
	if !strings.Contains(rec.Body.String(), `"protected":true`) || !strings.Contains(rec.Body.String(), `"app_ro"`) {
		t.Fatalf("users list: %s", rec.Body.String())
	}
	for _, u := range []string{"root", "repl_user", "mysql.sys"} {
		adminReq(t, h, http.MethodPost, "/api/admin/users", `{"action":"drop","user":"`+u+`","confirm":true}`, http.StatusForbidden)
	}
	createBody := `{"action":"create","user":"app_rw","host":"10.9.0.%","password":"Secret'Pass\\1","role":"readwrite","schema":"employees"}`
	rec = adminReq(t, h, http.MethodPost, "/api/admin/users", createBody, http.StatusOK)
	if strings.Contains(rec.Body.String(), "Secret") || !mr.hasSQL("mysql_node1", `IDENTIFIED BY 'Secret''Pass\\1'`) {
		t.Fatalf("user create failed or leaked password: %s", rec.Body.String())
	}
	adminReq(t, h, http.MethodPost, "/api/admin/users", `{"action":"lock","user":"app_rw","host":"10.9.0.%"}`, http.StatusOK)
	adminReq(t, h, http.MethodPost, "/api/admin/users", `{"action":"unlock","user":"app_rw","host":"10.9.0.%"}`, http.StatusOK)
	adminReq(t, h, http.MethodPost, "/api/admin/users", `{"action":"drop","user":"app_rw","host":"10.9.0.%","confirm":true}`, http.StatusOK)
	failUser = true
	rec = adminReq(t, h, http.MethodPost, "/api/admin/users", createBody, http.StatusInternalServerError)
	if strings.Contains(rec.Body.String(), "Secret") {
		t.Fatalf("password leaked on error: %s", rec.Body.String())
	}

	// Variables.
	rec = adminReq(t, h, http.MethodGet, "/api/admin/variables?prefix=group_replication", "", http.StatusOK)
	if !strings.Contains(rec.Body.String(), `"min":0`) || !mr.hasSQL("mysql_node1", `LIKE 'group\_replication%'`) {
		t.Fatalf("variables list: %s", rec.Body.String())
	}
	adminReq(t, h, http.MethodPost, "/api/admin/variables", `{"target":"mysql_node1","name":"group_replication_consistency","value":"before_on_primary_failover"}`, http.StatusOK)
	adminReq(t, h, http.MethodPost, "/api/admin/variables", `{"target":"mysql_node1","name":"max_connections","value":"500"}`, http.StatusOK)
	if !mr.hasSQL("mysql_node1", "SET GLOBAL group_replication_consistency = 'BEFORE_ON_PRIMARY_FAILOVER';") || !mr.hasSQL("mysql_node1", "SET GLOBAL max_connections = 500;") {
		t.Fatal("missing SET GLOBAL SQL")
	}
	for _, b := range []string{
		`{"target":"mysql_node1","name":"super_read_only","value":"0"}`,
		`{"target":"mysql_node1","name":"group_replication_consistency","value":"INVALID"}`,
		`{"target":"mysql_node1","name":"max_connections","value":"99999"}`,
		`{"target":"mysql_node1","name":"group_replication_member_weight","value":"-1"}`,
	} {
		adminReq(t, h, http.MethodPost, "/api/admin/variables", b, http.StatusBadRequest)
	}
}

func TestAdminGRBootstrapAndPartialDetails(t *testing.T) {
	t.Run("empty_host_offline_row_ignored", func(t *testing.T) {
		srv, _ := newAdminTestSrv(t, "innodb", func(ctr, sql string) (string, string, int, error) {
			switch {
			case strings.Contains(sql, "@@server_uuid"):
				return "u\tv\tr\ts\nuuid-" + ctr + "\t8.4.11\t1\t1\n", "", 0, nil
			case strings.Contains(sql, "@@group_replication_group_name"):
				return "g\ts\tf\tc\naaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee\t1\tQUOTA\tEVENTUAL\n", "", 0, nil
			case strings.Contains(sql, "replication_group_members m"):
				return "id\th\tp\tst\tr\tv\tq\tc\tcf\trv\tra\n" +
					"\t\t3306\tOFFLINE\t\t8.4.11\t0\t0\t0\t0\t0\n", "", 0, nil
			}
			return "", "", 0, nil
		})
		rec := adminReq(t, srv.Handler(), http.MethodGet, "/api/admin/gr/details", "", http.StatusOK)
		var resp GRDetailsResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if len(resp.Members) != 3 || resp.OnlineMembers != 0 {
			t.Fatalf("expected 3 members and 0 online, got %+v", resp.Members)
		}
	})

	t.Run("partial_details_200_when_probes_ok_and_500_when_all_fail", func(t *testing.T) {
		probeOK := true
		srv, _ := newAdminTestSrv(t, "innodb", func(ctr, sql string) (string, string, int, error) {
			if strings.Contains(sql, "@@server_uuid") {
				if probeOK {
					return "u\tv\tr\ts\nuuid-" + ctr + "\t8.4.11\t1\t1\n", "", 0, nil
				}
				return "", "connection refused", 1, errors.New("exit 1")
			}
			if strings.Contains(sql, "@@group_replication_group_name") {
				return "", "ERROR 1193: unknown system variable", 1, errors.New("exit 1")
			}
			return "", "", 0, nil
		})
		rec := adminReq(t, srv.Handler(), http.MethodGet, "/api/admin/gr/details", "", http.StatusOK)
		var resp GRDetailsResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if len(resp.Members) != 3 || !strings.Contains(resp.Warning, "ERROR 1193") {
			t.Fatalf("expected 200 with warning, got %+v", resp)
		}
		probeOK = false
		adminReq(t, srv.Handler(), http.MethodGet, "/api/admin/gr/details", "", http.StatusInternalServerError)
	})

	t.Run("bootstrap_explicit_auto_and_cleanup_on_failure", func(t *testing.T) {
		var failStart bool
		srv, mr := newAdminTestSrv(t, "innodb", func(ctr, sql string) (string, string, int, error) {
			switch {
			case strings.Contains(sql, "SELECT @@read_only;"):
				return roReply("mysql_node1", ctr)
			case strings.Contains(sql, "COUNT(*)"):
				return "c\n0\n", "", 0, nil
			case strings.Contains(sql, "@@server_uuid"):
				return "u\tv\tr\ts\nuuid-" + ctr + "\t8.4.11\t1\t1\n", "", 0, nil
			case failStart && strings.Contains(sql, "group_replication_bootstrap_group=ON"):
				return "", "ERROR 3092: start failed", 1, errors.New("exit 1")
			}
			return "ok\n1\n", "", 0, nil
		})
		h := srv.Handler()

		rec := adminReq(t, h, http.MethodPost, "/api/admin/gr/action", `{"action":"start_gr","target":"mysql_node1","confirm":true,"bootstrap":true}`, http.StatusOK)
		if !strings.Contains(rec.Body.String(), `"GR bootstrapped on mysql_node1"`) || !mr.hasSQL("mysql_node1", "group_replication_bootstrap_group=ON") {
			t.Fatalf("explicit bootstrap failed: %s", rec.Body.String())
		}

		mr.mu.Lock()
		mr.calls = nil
		mr.mu.Unlock()
		rec = adminReq(t, h, http.MethodPost, "/api/admin/gr/action", `{"action":"start_gr","target":"mysql_node2","confirm":true}`, http.StatusOK)
		if !strings.Contains(rec.Body.String(), `"GR bootstrapped on mysql_node2"`) || !mr.hasSQL("mysql_node2", "group_replication_bootstrap_group=ON") {
			t.Fatalf("auto-bootstrap at online==0 failed: %s", rec.Body.String())
		}

		mr.mu.Lock()
		mr.calls = nil
		mr.mu.Unlock()
		failStart = true
		adminReq(t, h, http.MethodPost, "/api/admin/gr/action", `{"action":"bootstrap_gr","target":"mysql_node1","confirm":true}`, http.StatusInternalServerError)
		if !mr.hasSQL("mysql_node1", "SET GLOBAL group_replication_bootstrap_group=OFF;") {
			t.Fatal("missing bootstrap_group=OFF cleanup on failure")
		}
	})
}

func TestAdminGRMultiEnvDetailsAndAction(t *testing.T) {
	srv, mr := newAdminTestSrv(t, "innodb", func(ctr, sql string) (string, string, int, error) {
		switch {
		case strings.Contains(sql, "SELECT @@read_only;"):
			return roReply("mysql97_node1", ctr)
		case strings.Contains(sql, "@@server_uuid"):
			ro := "1\t1"
			if ctr == "mysql97_node1" {
				ro = "0\t0"
			}
			return "u\tv\tr\ts\nuuid-" + ctr + "\t9.7.2\t" + ro + "\n", "", 0, nil
		case strings.Contains(sql, "@@group_replication_group_name"):
			return "g\ts\tf\tc\nbbbbbbbb-9700-4000-8000-000000000097\t1\tQUOTA\tEVENTUAL\n", "", 0, nil
		case strings.Contains(sql, "replication_group_members m"):
			return "id\th\tp\tst\tr\tv\tq\tc\tcf\trv\tra\n" +
				"11111111-1111-1111-1111-111111111111\tmysql97_node1\t3306\tONLINE\tPRIMARY\t9.7.2\t0\t1\t0\t0\t0\n" +
				"22222222-2222-2222-2222-222222222222\tmysql97_node2\t3306\tONLINE\tSECONDARY\t9.7.2\t0\t1\t0\t0\t0\n" +
				"33333333-3333-3333-3333-333333333333\tmysql97_node3\t3306\tONLINE\tSECONDARY\t9.7.2\t0\t1\t0\t0\t0\n", "", 0, nil
		case strings.Contains(sql, "COUNT(*)"):
			return "c\n3\n", "", 0, nil
		}
		return "ok\n1\n", "", 0, nil
	})
	h := srv.Handler()
	for _, tc := range []struct{ path, env, eng string }{
		{"/api/admin/gr/details?env=patroni", "patroni", "postgres"},
		{"/api/admin/gr?env=postgres18", "postgres18", "postgres"},
		{"/api/admin/gr/details?env=mongo", "mongo", "mongodb"},
	} {
		rec := adminReq(t, h, http.MethodGet, tc.path, "", http.StatusOK)
		var resp GRDetailsResponse
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		if resp.Env != tc.env || resp.Engine != tc.eng || resp.Supported || resp.GREnabled || len(resp.Members) != 0 {
			t.Fatalf("%s: unexpected %+v", tc.path, resp)
		}
	}
	adminReq(t, h, http.MethodGet, "/api/admin/gr/details?env=unknown", "", http.StatusBadRequest)
	for _, b := range []string{
		`{"env":"unknown","action":"mode_multi_primary","confirm":true}`,
		`{"env":"patroni","action":"mode_multi_primary","confirm":true}`,
		`{"env":"mongo","action":"start_gr","target":"mongo1","confirm":true}`,
	} {
		adminReq(t, h, http.MethodPost, "/api/admin/gr/action", b, http.StatusBadRequest)
	}
	rec := adminReq(t, h, http.MethodGet, "/api/admin/gr/details?env=innodb97", "", http.StatusOK)
	var gr97 GRDetailsResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &gr97)
	if gr97.Env != "innodb97" || gr97.Engine != "mysql" || !gr97.Supported || !gr97.GREnabled || gr97.OnlineMembers != 3 {
		t.Fatalf("cross-env innodb97: %+v", gr97)
	}
	adminReq(t, h, http.MethodPost, "/api/admin/gr/action", `{"env":"innodb97","action":"start_gr","target":"mysql97_node3","confirm":true}`, http.StatusOK)
	if !mr.hasSQL("mysql97_node3", "START GROUP_REPLICATION;") {
		t.Fatal("missing cross-env innodb97 start_gr")
	}
}

func TestAdminServerMultiEnvProcessKillAndVars(t *testing.T) {
	var mu sync.Mutex
	var cmds []string
	has := strings.Contains
	r := &mockRunner{fn: func(_ context.Context, stdin []byte, name string, args ...string) ([]byte, []byte, int, error) {
		cmd, in := name+" "+strings.Join(args, " "), string(stdin)
		mu.Lock()
		cmds = append(cmds, cmd+"|"+in)
		mu.Unlock()
		switch {
		case has(cmd, "ps -a"):
			return []byte("node1\tpatroni\trunning\tUp 1m\t\tcom.docker.compose.service=node1,com.docker.compose.project.config_files=/repo/docker-compose-patroni.yml\n" +
				"galera_node1\tmariadb:11\trunning\tUp 1m\t\tcom.docker.compose.service=galera_node1,com.docker.compose.project.config_files=/repo/docker-compose-galera.yml\n" +
				"yb_node1\tyb\trunning\tUp\t\tcom.docker.compose.service=yb_node1,com.docker.compose.project.config_files=docker-compose-yugabyte.yml\n" +
				"mongo1\tmongo:7\trunning\tUp\t\tcom.docker.compose.service=mongo1,com.docker.compose.project.config_files=docker-compose-mongo-rs.yml\n" +
				"crdb_node1\tcockroach:25.4\trunning\tUp 1m\t\tcom.docker.compose.service=crdb_node1,com.docker.compose.project.config_files=/repo/docker-compose-cockroach.yml\n"), nil, 0, nil
		case has(in, "SHOW QUERIES"):
			return []byte("query_id\tuser_name\tclient_address\tcol\tcmd\tsec\tst\tq\n55\troot\t127.0.0.1\t\tactive\t2\t\tSELECT 1\n"), nil, 0, nil
		case has(in, "FROM [SHOW DATABASES]"):
			return []byte("database_name\tmb\tt\ndefaultdb\t0\t0\n"), nil, 0, nil
		case has(in, "SHOW USERS"):
			return []byte("username\toptions\nroot\tADMIN\n"), nil, 0, nil
		case has(in, "SHOW DATABASES"):
			return []byte("version\nCockroachDB v25.4.0\ndatabase_name\towner\ndefaultdb\troot\n"), nil, 0, nil
		case has(in, "pg_is_in_recovery"):
			return []byte("16.1\tf\t0\tpostgres\n"), nil, 0, nil
		case has(in, "SELECT ID, IFNULL(USER"):
			return []byte("ID\tUSER\tHOST\tDB\tCOMMAND\tTIME\tSTATE\tINFO\n91\tapp97\t10.0.0.2\tsakila\tQuery\t1\tactive\tSELECT 97\n"), nil, 0, nil
		case has(in, "pg_stat_activity"):
			return []byte("pid\tusename\tclient_addr\tdatname\tstate\tsec\twait\tquery\n77\tpostgres\tlocal\tpostgres\tactive\t3\tClientRead\tSELECT 77\n"), nil, 0, nil
		case has(in, "SHOW GLOBAL VARIABLES"):
			return []byte("Variable_name\tValue\nmax_connections\t250\n"), nil, 0, nil
		case has(in, "pg_settings"):
			return []byte("name\tsetting\nstatement_timeout\t0\nwork_mem\t4MB\n"), nil, 0, nil
		case has(in, "killOp(999)"):
			return []byte("not authorized\n"), nil, 1, errors.New("exit 1")
		case has(in, "SHOW ALL CLUSTER SETTINGS"):
			return []byte("variable\tvalue\nsql.defaults.statement_timeout\t0s\nsql.stats.automatic_collection.enabled\ttrue\n"), nil, 0, nil
		}
		return []byte("OK\n"), nil, 0, nil
	}}
	h := NewServer(Config{Env: "innodb", Runner: r}).Handler()
	for _, tc := range [][4]string{
		{"/api/admin/processlist?env=patroni", `"container":"node1"`, `"id":77`, ""},
		{"/api/admin/processlist?env=cockroach", `"container":"crdb_node1"`, `"supports_kill":false`, `"supports_kill":true`},
		{"/api/admin/variables?env=patroni", `"supported":true`, `"name":"statement_timeout"`, ""},
		{"/api/admin/variables?env=yugabyte", `"supported":true`, `"tunable":[]`, `"tunable":true`},
		{"/api/admin/variables?env=cockroach&prefix=sql.defaults", `"supported":true`, `"sql.defaults.statement_timeout"`, `"name":"variable"`},
		{"/api/admin/variables?env=mongo", `"supported":false`, `"tunable":[]`, ""},
		{"/api/admin/variables?env=galera&target=galera_node1", `"target":"galera_node1"`, `"250"`, "group_replication_"},
		{"/api/admin/processlist?env=innodb97&target=mysql97_node2", `"target":"mysql97_node2"`, `"id":91`, ""},
	} {
		if b := adminReq(t, h, "GET", tc[0], "", 200).Body.String(); !has(b, tc[1]) || !has(b, tc[2]) || (tc[3] != "" && has(b, tc[3])) {
			t.Fatal(tc[0], b)
		}
	}
	adminReq(t, h, "GET", "/api/admin/processlist?env=unknown", "", 400)
	adminReq(t, h, "GET", "/api/admin/variables?env=patroni&prefix=bad'x", "", 400)
	for _, tc := range []struct {
		p, b string
		w    int
	}{
		{"/api/admin/kill", `{"env":"cockroach","target":"crdb_node1","thread_id":1}`, 400},
		{"/api/admin/kill", `{"env":"mongo","target":"mongo1","thread_id":0}`, 400},
		{"/api/admin/kill", `{"env":"mongo","target":"mongo1","thread_id":123}`, 200},
		{"/api/admin/kill", `{"env":"mongo","target":"mongo1","thread_id":999}`, 500},
		{"/api/admin/kill", `{"target":"mysql_node1","thread_id":1,"pid":2}`, 400},
		{"/api/admin/variables", `{"env":"patroni","target":"node1","name":"max_connections","value":"200"}`, 400},
		{"/api/admin/variables", `{"env":"galera","target":"galera_node1","name":"group_replication_consistency","value":"EVENTUAL"}`, 400},
		{"/api/admin/kill", `{"env":"patroni","target":"node1","thread_id":77}`, 200},
		{"/api/admin/variables", `{"env":"galera","target":"galera_node1","name":"max_connections","value":"300"}`, 200},
		{"/api/admin/kill", `{"env":"innodb97","target":"mysql97_node2","thread_id":91,"mode":"connection"}`, 200},
		{"/api/admin/variables", `{"env":"innodb97","target":"mysql97_node2","name":"max_connections","value":"333"}`, 200},
	} {
		adminReq(t, h, "POST", tc.p, tc.b, tc.w)
	}
	for _, vc := range [][4]any{
		{"patroni", "statement_timeout", "-5", 400}, {"patroni", "synchronous_commit", "bogus", 400},
		{"cockroach", "unknown.setting", "1s", 400}, {"mongo", "statement_timeout", "100", 400},
		{"patroni", "statement_timeout", "5000", 200}, {"patroni", "work_mem", "16mb", 200},
		{"yugabyte", "synchronous_commit", "local", 400}, {"cockroach", "sql.defaults.statement_timeout", "30s", 200},
		{"cockroach", "sql.stats.automatic_collection.enabled", "true", 200},
	} {
		b, _ := json.Marshal(map[string]any{"env": vc[0], "name": vc[1], "value": vc[2]})
		adminReq(t, h, "POST", "/api/admin/variables", string(b), vc[3].(int))
	}
	mu.Lock()
	joined := strings.Join(cmds, "\n")
	mu.Unlock()
	for _, w := range []string{"node1 psql", "pg_cancel_backend(77)", "galera_node1 mariadb", "SET GLOBAL max_connections = 300;", "mysql97_node2 mysql", "KILL CONNECTION 91;", "SET GLOBAL max_connections = 333;"} {
		if !has(joined, w) {
			t.Fatal(w)
		}
	}
	if !has(joined, "killOp(123)") {
		t.Fatal("missing killOp(123)")
	}
	for _, w := range []string{`\set ON_ERROR_STOP on`, "ALTER SYSTEM SET statement_timeout = 5000;", "SELECT pg_reload_conf();", "ALTER SYSTEM SET work_mem = '16MB';", "-d yugabyte", "LIKE 'sql.defaults%'", "SET CLUSTER SETTING sql.defaults.statement_timeout = '30s';", "sql.stats.automatic_collection.enabled = true;"} {
		if !has(joined, w) {
			t.Fatal(w)
		}
	}
}

func TestAdminServerMultiEnvSchemasAndUsers(t *testing.T) {
	var mu sync.Mutex
	var cmds []string
	has := strings.Contains
	r := &mockRunner{fn: func(_ context.Context, stdin []byte, name string, args ...string) ([]byte, []byte, int, error) {
		cmd, in := name+" "+strings.Join(args, " "), string(stdin)
		mu.Lock()
		cmds = append(cmds, cmd+"|"+in)
		mu.Unlock()
		switch {
		case has(cmd, "ps -a"):
			return []byte("node1\tpg\trunning\tUp\t\tcom.docker.compose.project.config_files=docker-compose-patroni.yml\n" +
				"crdb_node1\tcrdb\trunning\tUp\t\tcom.docker.compose.project.config_files=docker-compose-cockroach.yml\n" +
				"yb_node1\tyb\trunning\tUp\t\tcom.docker.compose.project.config_files=docker-compose-yugabyte.yml\n" +
				"mongo1\tmg\trunning\tUp\t\tcom.docker.compose.project.config_files=docker-compose-mongo-rs.yml\n" +
				"galera_node1\tma\trunning\tUp\t\tcom.docker.compose.project.config_files=docker-compose-galera.yml\n"), nil, 0, nil
		case has(in, "pg_is_in_recovery"):
			return []byte("17.1\tf\t0\tpostgres\n"), nil, 0, nil
		case has(in, "pg_stat_activity"):
			return []byte("p\tu\th\td\ts\tt\tw\tq\n1\tpostgres\tlocal\tpostgres\tactive\t0\t\tSELECT 1\n"), nil, 0, nil
		case has(in, "pg_database"):
			return []byte("d\ts\tt\nappdb\t12.50\t0\n"), nil, 0, nil
		case has(in, "pg_roles"):
			return []byte("r\tl\npostgres\tsuperuser\n"), nil, 0, nil
		case has(cmd, "mongosh") && has(in, "listDatabases"):
			return []byte(`__MDB__{"databases":[{"name":"shopdb","size_mb":1.5}],"users":[{"name":"madmin","role":"root"}]}` + "\n"), nil, 0, nil
		case has(in, "SCHEMATA"):
			return []byte("s\tc\tt\te\tr\td\ti\ndb1\tutf8mb4\tt1\tInnoDB\t1\t0.5\t0.1\n"), nil, 0, nil
		case has(in, "mysql.user"):
			return []byte("u\th\tp\tl\ts\nu1\t%\ted25519\tY\t\n"), nil, 0, nil
		case has(in, "failsec"):
			return nil, []byte(`ERROR 1396: failsec'\" failsec''\\"`), 1, errors.New("exit 1")
		}
		return []byte("OK\n"), nil, 0, nil
	}}
	h := NewServer(Config{Env: "innodb", Runner: r}).Handler()
	const s, u = "/api/admin/schemas", "/api/admin/users"
	for _, tc := range [][3]string{
		{s + "?env=patroni", `"container":"node1"`, `"name":"appdb"`},
		{u + "?env=patroni", `"user":"postgres"`, `"plugin":"superuser"`},
		{s + "?env=mongo", `"container":"mongo1"`, `"name":"shopdb"`},
		{u + "?env=mongo", `"user":"madmin"`, `"plugin":"root"`},
		{s + "?env=galera&target=galera_node1", `"target":"galera_node1"`, `"name":"db1"`},
		{u + "?env=galera&target=galera_node1", `"user":"u1"`, `"account_locked":true`},
		{s + "?env=innodb97&target=mysql97_node2", `"target":"mysql97_node2"`, `"name":"db1"`},
		{u + "?env=innodb97&target=mysql97_node2", `"env":"innodb97"`, `"user":"u1"`},
	} {
		if b := adminReq(t, h, "GET", tc[0], "", 200).Body.String(); !has(b, tc[1]) || !has(b, tc[2]) {
			t.Fatal(tc[0], b)
		}
	}
	for _, p := range []string{s, u} {
		adminReq(t, h, "GET", p+"?env=unknown", "", 400)
	}
	for _, tc := range []struct {
		p, b string
		w    int
	}{
		{s, `{"env":"patroni","action":"create","name":"1bad"}`, 400},
		{s, `{"env":"patroni","action":"create","name":"a;DROP"}`, 400},
		{s, `{"env":"mongo","action":"create","name":"bad.db"}`, 400},
		{s, `{"env":"patroni","action":"drop","name":"appdb","confirm":false}`, 400},
		{s, `{"env":"patroni","action":"alter","name":"appdb"}`, 400},
		{s, `{"env":"patroni","action":"create","name":"postgres"}`, 403},
		{s, `{"env":"patroni","action":"drop","name":"template0","confirm":true}`, 403},
		{s, `{"env":"cockroach","action":"create","name":"defaultdb"}`, 403},
		{s, `{"env":"yugabyte","action":"drop","name":"yugabyte","confirm":true}`, 403},
		{s, `{"env":"yugabyte","action":"create","name":"system_platform"}`, 403},
		{s, `{"env":"mongo","action":"create","name":"admin"}`, 403},
		{s, `{"env":"mongo","action":"drop","name":"config","confirm":true}`, 403},
		{s, `{"env":"patroni","action":"create","name":"appdb"}`, 200},
		{s, `{"env":"patroni","action":"drop","name":"appdb","confirm":true}`, 200},
		{s, `{"env":"cockroach","action":"create","name":"cr_db"}`, 200},
		{s, `{"env":"yugabyte","action":"drop","name":"yb_db","confirm":true}`, 200},
		{s, `{"env":"mongo","action":"create","name":"shop-db"}`, 200},
		{s, `{"env":"mongo","action":"drop","name":"shop-db","confirm":true}`, 200},
		{s, `{"env":"unknown","action":"create","name":"appdb"}`, 400},
		{s, `{"env":"galera","target":"galera_node1","action":"create","name":"newdb","charset":"utf8mb4"}`, 200},
		{s, `{"env":"galera","target":"galera_node1","action":"drop","name":"newdb","confirm":true}`, 200},
		{u, `{"env":"galera","target":"galera_node1","action":"create","user":"gapp","password":"pw12","role":"readwrite","schema":"newdb"}`, 200},
		{s, `{"env":"innodb97","target":"mysql97_node2","action":"create","name":"db97_new"}`, 200},
		{u, `{"env":"innodb97","target":"mysql97_node2","action":"create","user":"u97_new","password":"pw12","role":"readonly"}`, 200},
	} {
		adminReq(t, h, "POST", tc.p, tc.b, tc.w)
	}
	if b := adminReq(t, h, "POST", u, `{"env":"galera","target":"galera_node1","action":"create","user":"gerr","password":"failsec'\\\"","role":"readonly"}`, 500).Body.String(); has(b, "failsec") {
		t.Fatal(b)
	}
	for _, tc := range []struct {
		e, a, usr, pw, r, sc string
		cf                   bool
		w                    int
	}{
		{"patroni", "create", "bad;u", "pw12", "readonly", "", false, 400}, {"patroni", "create", "1bad", "pw12", "readonly", "", false, 400},
		{"patroni", "create", "app_pg", "", "readonly", "", false, 400}, {"patroni", "create", "app_pg", "pw12", "root", "", false, 400},
		{"mongo", "grant", "m_app", "", "root", "", false, 400}, {"patroni", "drop", "app_pg", "", "", "", false, 400},
		{"patroni", "create", "pg_stat", "pw12", "admin", "", false, 403}, {"yugabyte", "drop", "yb_admin", "", "", "", true, 403},
		{"yugabyte", "create", "yugabyte_fdw", "pw12", "readonly", "", false, 403}, {"cockroach", "grant", "crdb_u", "", "readonly", "", false, 403},
		{"cockroach", "drop", "nodeadmin", "", "", "", true, 403}, {"mongo", "drop", "monitor", "", "", "", true, 403},
		{"patroni", "grant", "app_pg", "", "readwrite", "postgres", false, 403}, {"patroni", "grant", "app_pg", "", "readonly", "postgres", false, 200},
		{"patroni", "create", "app_pg", "O'Pass1", "readwrite", "appdb", false, 200}, {"patroni", "grant", "app_pg", "", "READ ONLY", "appdb", false, 200},
		{"yugabyte", "create", "u_yb", "O'Pass1", "readonly", "", false, 200}, {"yugabyte", "grant", "u_yb", "", "ALL PRIVILEGES", "", false, 200},
		{"yugabyte", "drop", "u_yb", "", "", "", true, 200}, {"cockroach", "create", "cr_nopw", "", "SELECT", "cr_db", false, 400},
		{"cockroach", "create", "cr_u", "O'Pass1", "SELECT", "cr_db", false, 200},
		{"cockroach", "drop", "cr_u", "", "", "", true, 200}, {"mongo", "create", "m_app", `O'Pass"1`, "readWrite", "shop-db", false, 200},
		{"mongo", "grant", "m_app", "", "dbAdmin", "shop-db", false, 200}, {"mongo", "drop", "m_app", "", "", "", true, 200},
		{"patroni", "create", "p_err", `failsec'\"`, "readonly", "", false, 500},
	} {
		b, _ := json.Marshal(map[string]any{"env": tc.e, "action": tc.a, "user": tc.usr, "password": tc.pw, "role": tc.r, "schema": tc.sc, "confirm": tc.cf})
		if resp := adminReq(t, h, "POST", u, string(b), tc.w).Body.String(); tc.w == 500 && has(resp, "failsec") {
			t.Fatal(resp)
		}
	}
	mu.Lock()
	joined := strings.Join(cmds, "\n")
	mu.Unlock()
	for _, w := range []string{
		"node1 psql", "mongo1 mongosh", "galera_node1 mariadb", "CREATE DATABASE `newdb` CHARACTER SET utf8mb4;",
		"DROP DATABASE `newdb`;", "CREATE USER 'gapp'@'%'", "mysql97_node2 mysql", "CREATE DATABASE `db97_new`;",
		`CREATE DATABASE "appdb";`, `DROP DATABASE IF EXISTS "appdb";`, `CREATE DATABASE "cr_db";`,
		"-d yugabyte", `DROP DATABASE IF EXISTS "yb_db";`,
		`db.getSiblingDB("shop-db").createCollection("_init");`, `db.getSiblingDB("shop-db").dropDatabase();`,
		`CREATE USER "app_pg" WITH PASSWORD 'O''Pass1';`, `GRANT CONNECT, TEMP ON DATABASE "appdb" TO "app_pg";`,
		`\c "appdb"`, `GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO "app_pg";`,
		`\set ON_ERROR_STOP on`, `-d appdb`, `GRANT SELECT ON ALL TABLES IN SCHEMA public TO "app_pg";`,
		`CREATE USER "u_yb" WITH PASSWORD 'O''Pass1';`, `ALTER USER "u_yb" WITH SUPERUSER;`, `DROP USER IF EXISTS "u_yb";`,
		`CREATE USER "cr_u" WITH PASSWORD 'O''Pass1';`, `GRANT SELECT ON DATABASE "cr_db" TO "cr_u";`, `DROP USER IF EXISTS "cr_u";`,
		`try{db.getSiblingDB("admin").createUser({user:"m_app",pwd:"O'Pass\"1",roles:[{role:"readWrite",db:"shop-db"}]});}catch(e){print(e);process.exit(1);}`,
		`grantRolesToUser("m_app",[{role:"dbAdmin",db:"shop-db"}])`, `dropUser("m_app")`,
	} {
		if !has(joined, w) {
			t.Fatal(w)
		}
	}
	if has(joined, `CREATE USER "cr_u";`) {
		t.Fatalf("expected WITH PASSWORD on mTLS CRDB: %s", joined)
	}
}
