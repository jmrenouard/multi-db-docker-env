package dbclient

import (
	"context"
	"fmt"
	"net"
	"testing"
	"time"
)

type mockExecutor struct {
	response func(ctx context.Context, c string, env []string, cmd ...string) (string, error)
}

func (m *mockExecutor) Exec(ctx context.Context, c string, env []string, cmd ...string) (string, error) {
	if m.response != nil {
		return m.response(ctx, c, env, cmd...)
	}
	return "", nil
}

func TestMySQLVerifier_VerifyCluster(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name, topo, out string
		expStatus       HealthStatus
		expNodes        int
	}{
		{"galera_healthy", "galera", "wsrep_cluster_size 3\nwsrep_ready ON\nwsrep_connected ON\nwsrep_cluster_status Primary\n", StatusHealthy, 3},
		{"galera_degraded", "galera", "wsrep_cluster_size 2\nwsrep_ready ON\nwsrep_connected ON\nwsrep_cluster_status Primary\n", StatusDegraded, 3},
		{"galera_unhealthy", "galera", "wsrep_cluster_size 0\nwsrep_ready OFF\n", StatusUnhealthy, 3},
		{"repli_healthy", "repli", "Slave_IO_Running: Yes\nSlave_SQL_Running: Yes\nSeconds_Behind_Master: 0\n", StatusHealthy, 2},
		{"repli_degraded", "repli", "Slave_IO_Running: Yes\nSlave_SQL_Running: Yes\nSeconds_Behind_Master: 120\n", StatusDegraded, 2},
		{"repli_source_degraded", "repli", "Replica_IO_Running: Yes\nReplica_SQL_Running: Yes\nSeconds_Behind_Source: 120\n", StatusDegraded, 2},
		{"repli_unhealthy", "repli", "Slave_IO_Running: No\n", StatusUnhealthy, 2},
		{"innodb_healthy", "innodb", "ONLINE 3\n", StatusHealthy, 3},
		{"innodb_degraded", "innodb", "ONLINE 1\n", StatusDegraded, 3},
		{"innodb97_healthy", "innodb97", "ONLINE 3\n", StatusHealthy, 3},
		{"innodb97_degraded", "innodb97", "ONLINE 1\n", StatusDegraded, 3},
		{"standalone_ok", "standalone", "1\n", StatusHealthy, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			exec := &mockExecutor{response: func(ctx context.Context, c string, e []string, cmd ...string) (string, error) {
				if tc.topo == "repli" {
					for _, a := range cmd {
						if a == "-sN" {
							t.Fatalf("repli vertical query must not pass -sN: %v", cmd)
						}
					}
				}
				return tc.out, nil
			}}
			v := NewMySQLVerifier(Config{ClusterType: tc.topo, Container: "db", ExpectedNodes: tc.expNodes, Executor: exec})
			h, err := v.VerifyCluster(ctx)
			if err != nil || h.Status != tc.expStatus {
				t.Fatalf("%s failed: h=%v err=%v", tc.name, h, err)
			}
			_ = v.Close()
		})
	}
	t.Run("query_error", func(t *testing.T) {
		exec := &mockExecutor{response: func(ctx context.Context, c string, e []string, cmd ...string) (string, error) {
			return "", fmt.Errorf("connection failed")
		}}
		v := NewMySQLVerifier(Config{ClusterType: "galera", Container: "db", Executor: exec})
		if h, err := v.VerifyCluster(ctx); err == nil || h.Status != StatusUnhealthy {
			t.Fatalf("expected failure, got h=%v err=%v", h, err)
		}
	})
	t.Run("repli_primary_probes_both_replicas", func(t *testing.T) {
		if def := NewMySQLVerifier(Config{ClusterType: "repli"}); def.cfg.ExpectedNodes != 3 {
			t.Fatalf("repli ExpectedNodes=%d want 3", def.cfg.ExpectedNodes)
		}
		for _, tc := range []struct {
			r2, r3 string
			err3   error
			wantSt HealthStatus
			wantN  int
		}{
			{"Replica_IO_Running: Yes\nReplica_SQL_Running: Yes\nSeconds_Behind_Source: 0\n", "Replica_IO_Running: Yes\nReplica_SQL_Running: Yes\nSeconds_Behind_Source: 0\n", nil, StatusHealthy, 3},
			{"Replica_IO_Running: Yes\nReplica_SQL_Running: Yes\nSeconds_Behind_Source: 0\n", "", fmt.Errorf("down"), StatusDegraded, 2},
			{"Replica_IO_Running: Yes\nReplica_SQL_Running: Yes\nSeconds_Behind_Source: 90\n", "Replica_IO_Running: Yes\nReplica_SQL_Running: Yes\nSeconds_Behind_Source: 0\n", nil, StatusDegraded, 3},
			{"Replica_IO_Running: No\nReplica_SQL_Running: No\n", "Replica_IO_Running: No\nReplica_SQL_Running: No\n", nil, StatusUnhealthy, 1},
		} {
			exec := &mockExecutor{response: func(_ context.Context, c string, _ []string, _ ...string) (string, error) {
				switch c {
				case "mariadb_01":
					return "1\n", nil
				case "mariadb_02":
					return tc.r2, nil
				case "mariadb_03":
					return tc.r3, tc.err3
				default:
					return "", fmt.Errorf("unexpected container %s", c)
				}
			}}
			h, err := NewMySQLVerifier(Config{ClusterType: "repli", Container: "mariadb_01", Executor: exec}).VerifyCluster(ctx)
			if err != nil || h.Status != tc.wantSt || h.NodesActive != tc.wantN || h.NodesExpected != 3 {
				t.Fatalf("repli primary: got %+v err=%v want status=%s active=%d", h, err, tc.wantSt, tc.wantN)
			}
		}
	})
}

func TestMySQLVerifier_Ping(t *testing.T) {
	ctx := context.Background()
	e := &mockExecutor{response: func(ctx context.Context, c string, env []string, cmd ...string) (string, error) {
		return "mysqld is alive\n", nil
	}}
	if err := NewMySQLVerifier(Config{Container: "db", Executor: e}).Ping(ctx); err != nil {
		t.Fatal(err)
	}
	bad := &mockExecutor{response: func(ctx context.Context, c string, env []string, cmd ...string) (string, error) {
		return "", fmt.Errorf("fail")
	}}
	if err := NewMySQLVerifier(Config{Container: "db", Executor: bad}).Ping(ctx); err == nil {
		t.Fatal("expected error")
	}
}

func TestTCPPing(t *testing.T) {
	ctx := context.Background()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if err := tcpPing(ctx, "127.0.0.1", l.Addr().(*net.TCPAddr).Port, time.Second); err != nil {
		t.Fatal(err)
	}
	if err := tcpPing(ctx, "127.0.0.1", 64998, 50*time.Millisecond); err == nil {
		t.Fatal("expected err")
	}
}

func TestNewVerifier_Factory(t *testing.T) {
	for _, vt := range []string{
		"galera", "repli", "mysql", "mariadb", "innodb", "innodb97", "standalone",
		"patroni", "pgpool", "postgres", "postgresql",
		"pg17-baseline", "pg-streaming", "pg-logical", "pg-birep", "pg18-streaming", "pg18-logical", "pg18-birep", "pg19-streaming", "pg19-logical", "pg19-birep", "pgedge", "bucardo", "citus", "cockroach", "yugabyte", "yt-cluster",
	} {
		if v, err := NewVerifier(vt, Config{}); err != nil || v == nil {
			t.Fatalf("%s err: %v", vt, err)
		}
	}
	if _, err := NewVerifier("unknown", Config{}); err == nil {
		t.Fatal("expected err")
	}
}

func TestMongoVerifier_ExecEval_TLSFallback(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		arg   string
		calls int
	}{{"", 1}, {"--tlsCertificateKeyFile", 2}, {"--tls", 3}} {
		calls := 0
		v := NewMongoVerifier(Config{Container: "m", Executor: &mockExecutor{response: func(ctx context.Context, c string, e []string, cmd ...string) (string, error) {
			calls++
			for _, c := range cmd {
				if c == tc.arg {
					return "", fmt.Errorf("fail")
				}
			}
			return "ok\n", nil
		}}})
		if out, err := v.execEval(ctx, "ping"); err != nil || out != "ok\n" || calls != tc.calls {
			t.Fatalf("calls=%d exp=%d", calls, tc.calls)
		}
	}
	v := NewMongoVerifier(Config{Container: "m", Executor: &mockExecutor{response: func(ctx context.Context, c string, e []string, cmd ...string) (string, error) {
		for _, c := range cmd {
			if c == "--tlsCertificateKeyFile" {
				return "", fmt.Errorf("err")
			}
		}
		return "1\n", nil
	}}})
	if err := v.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	bad := NewMongoVerifier(Config{Container: "m", Executor: &mockExecutor{response: func(ctx context.Context, c string, e []string, cmd ...string) (string, error) {
		return "", fmt.Errorf("fail")
	}}})
	if _, err := bad.execEval(ctx, "ping"); err == nil {
		t.Fatal("expected err")
	}
}
