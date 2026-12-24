package dbclient

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

func TestNewPostgresVerifier_Defaults(t *testing.T) {
	cases := []struct {
		topo     string
		wantDB   string
		wantNode int
	}{
		{"pg-streaming", "postgres", 2},
		{"pg18-streaming", "postgres", 2},
		{"pg19-streaming", "postgres", 2},
		{"pg-logical", "postgres", 2},
		{"pg18-logical", "postgres", 2},
		{"pg19-logical", "postgres", 2},
		{"pg-birep", "labdb", 2},
		{"pg18-birep", "labdb", 2},
		{"pg19-birep", "labdb", 2},
		{"pgedge", "labdb", 3},
		{"bucardo", "labdb", 2},
		{"citus", "labdb", 3},
		{"yt-cluster", "postgres", 3},
		{"patroni", "postgres", 3},
		{"cockroach", "postgres", 3},
		{"yugabyte", "postgres", 3},
		{"pgpool", "postgres", 2},
		{"pg17-baseline", "postgres", 1},
		{"postgres", "postgres", 1},
	}
	for _, tc := range cases {
		v := NewPostgresVerifier(Config{ClusterType: tc.topo})
		if v.cfg.Database != tc.wantDB || v.cfg.ExpectedNodes != tc.wantNode {
			t.Fatalf("%s: got db=%q nodes=%d, want db=%q nodes=%d", tc.topo, v.cfg.Database, v.cfg.ExpectedNodes, tc.wantDB, tc.wantNode)
		}
	}

	custom := NewPostgresVerifier(Config{ClusterType: "pgedge", Database: "customdb", ExpectedNodes: 5})
	if custom.cfg.Database != "customdb" || custom.cfg.ExpectedNodes != 5 {
		t.Fatalf("custom overrides lost: %+v", custom.cfg)
	}
}

func TestPostgresVerifier_TupleTopologies(t *testing.T) {
	ctx := context.Background()
	topos := []struct {
		topo, wantDB, wantSQL, healthyOut, degradedOut, unhealthyOut string
		wantNodes                                                    int
	}{
		{"pg-streaming", "postgres", "pg_stat_replication", "2\n", "1\n", "0\n", 2},
		{"pg18-streaming", "postgres", "pg_stat_replication", "2\n", "1\n", "0\n", 2},
		{"pg19-streaming", "postgres", "pg_stat_replication", "2\n", "1\n", "0\n", 2},
		{"pg-logical", "postgres", "pg_stat_replication", "2\n", "1\n", "0\n", 2},
		{"pg18-logical", "postgres", "pg_stat_replication", "2\n", "1\n", "0\n", 2},
		{"pg19-logical", "postgres", "pg_stat_replication", "2\n", "1\n", "0\n", 2},
		{"pg-birep", "labdb", "pg_stat_subscription", "2\n", "1\n", "0\n", 2},
		{"pg18-birep", "labdb", "pg_stat_subscription", "2\n", "1\n", "0\n", 2},
		{"pg19-birep", "labdb", "pg_stat_subscription", "2\n", "1\n", "0\n", 2},
		{"pgedge", "labdb", "spock.sub_show_status", "3\n", "2\n", "0\n", 3},
		{"bucardo", "labdb", "bucardo_delta%", "2\n", "1\n", "0\n", 2},
		{"citus", "labdb", "pg_dist_node", "3\n", "1\n", "0\n", 3},
		{"yt-cluster", "postgres", "yt_info", "Node 1, Working, Leader\nNode 2, Working\nNode 3, Working\n", "Node 1, Working, Leader\nNode 2, Working\n", "Node 1, Offline\n", 3},
	}

	for _, tc := range topos {
		outcomes := []struct {
			label  string
			out    string
			status HealthStatus
			active int
		}{
			{"healthy", tc.healthyOut, StatusHealthy, tc.wantNodes},
			{"degraded", tc.degradedOut, StatusDegraded, 1},
			{"unhealthy", tc.unhealthyOut, StatusUnhealthy, 0},
		}
		if tc.wantNodes == 3 && tc.topo != "yt-cluster" && tc.topo != "citus" {
			outcomes[1].active = 2
		}
		if tc.topo == "yt-cluster" {
			outcomes[1].active = 2
		}

		for _, oc := range outcomes {
			t.Run(tc.topo+"_"+oc.label, func(t *testing.T) {
				exec := &mockExecutor{response: func(_ context.Context, _ string, env []string, cmd ...string) (string, error) {
					joined := strings.Join(cmd, " ")
					if !strings.Contains(joined, "psql -U postgres -d "+tc.wantDB+" -tAc") {
						t.Fatalf("unexpected psql cmd: %s", joined)
					}
					if !strings.Contains(joined, tc.wantSQL) {
						t.Fatalf("expected SQL %q in %s", tc.wantSQL, joined)
					}
					if len(env) != 1 || env[0] != "PGPASSWORD=secret" {
						t.Fatalf("unexpected env: %v", env)
					}
					return oc.out, nil
				}}
				v := NewPostgresVerifier(Config{ClusterType: tc.topo, Container: "pg1", Password: "secret", Executor: exec})
				h, err := v.VerifyCluster(ctx)
				if err != nil {
					t.Fatalf("unexpected err: %v", err)
				}
				if h.Status != oc.status || h.NodesActive != oc.active || h.NodesExpected != tc.wantNodes {
					t.Fatalf("got status=%s active=%d expected=%d, want status=%s active=%d expected=%d", h.Status, h.NodesActive, h.NodesExpected, oc.status, oc.active, tc.wantNodes)
				}
			})
		}

		t.Run(tc.topo+"_error", func(t *testing.T) {
			exec := &mockExecutor{response: func(_ context.Context, _ string, env []string, _ ...string) (string, error) {
				if len(env) != 0 {
					t.Fatalf("expected empty env without password, got %v", env)
				}
				return "", fmt.Errorf("exec failed")
			}}
			v := NewPostgresVerifier(Config{ClusterType: tc.topo, Container: "pg1", Executor: exec})
			h, err := v.VerifyCluster(ctx)
			if err == nil || h.Status != StatusUnhealthy {
				t.Fatalf("expected error & UNHEALTHY, got h=%+v err=%v", h, err)
			}
		})
	}

	t.Run("yt-cluster_no_leader_degraded", func(t *testing.T) {
		exec := &mockExecutor{response: func(_ context.Context, _ string, _ []string, _ ...string) (string, error) {
			return "Node 1, Working\nNode 2, Working\nNode 3, Working\n", nil
		}}
		v := NewPostgresVerifier(Config{ClusterType: "yt-cluster", Container: "yt1", Executor: exec})
		h, err := v.VerifyCluster(ctx)
		if err != nil || h.Status != StatusDegraded || h.NodesActive != 3 {
			t.Fatalf("expected DEGRADED with 3 active nodes without leader, got h=%+v err=%v", h, err)
		}
	})
}
