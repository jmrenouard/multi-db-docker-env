package dbclient

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type PostgresVerifier struct{ cfg Config }

func NewPostgresVerifier(cfg Config) *PostgresVerifier {
	lower := strings.ToLower(cfg.ClusterType)
	if cfg.User == "" {
		cfg.User = "postgres"
	}
	if cfg.Database == "" {
		switch lower {
		case "pgedge", "bucardo", "citus", "pg-birep", "pg18-birep", "pg19-birep":
			cfg.Database = "labdb"
		default:
			cfg.Database = "postgres"
		}
	}
	if cfg.Port <= 0 {
		if lower == "pgpool" {
			cfg.Port = 9999
		} else {
			cfg.Port = 5432
		}
	}
	if cfg.ExpectedNodes <= 0 {
		switch lower {
		case "patroni", "cockroach", "yugabyte", "pgedge", "citus", "yt-cluster":
			cfg.ExpectedNodes = 3
		case "pgpool", "pg-streaming", "pg18-streaming", "pg19-streaming", "pg-logical", "pg18-logical", "pg19-logical", "pg-birep", "pg18-birep", "pg19-birep", "bucardo":
			cfg.ExpectedNodes = 2
		default:
			cfg.ExpectedNodes = 1
		}
	}
	return &PostgresVerifier{cfg: cfg}
}

func (p *PostgresVerifier) Ping(ctx context.Context) error {
	if p.cfg.Executor != nil && p.cfg.Container != "" {
		out, err := p.cfg.Executor.Exec(ctx, p.cfg.Container, nil, "pg_isready", "-h", "localhost", "-p", strconv.Itoa(p.cfg.Port), "-U", p.cfg.User)
		if err == nil && strings.Contains(strings.ToLower(out), "accepting connections") {
			return nil
		}
		if p.cfg.Host == "" { return fmt.Errorf("postgres ping failed in container %s", p.cfg.Container) }
	}
	if p.cfg.Host != "" && p.cfg.Port > 0 { return tcpPing(ctx, p.cfg.Host, p.cfg.Port, p.cfg.Timeout) }
	return fmt.Errorf("no container or host specified for postgres ping")
}

var tupleHealthQueries = map[string]string{
	"pg-streaming":   "SELECT 1 + count(*) FROM pg_stat_replication WHERE state = 'streaming';",
	"pg18-streaming": "SELECT 1 + count(*) FROM pg_stat_replication WHERE state = 'streaming';",
	"pg19-streaming": "SELECT 1 + count(*) FROM pg_stat_replication WHERE state = 'streaming';",
	"pg-logical":     "SELECT 1 + count(*) FROM pg_stat_replication WHERE state = 'streaming';",
	"pg18-logical":   "SELECT 1 + count(*) FROM pg_stat_replication WHERE state = 'streaming';",
	"pg19-logical":   "SELECT 1 + count(*) FROM pg_stat_replication WHERE state = 'streaming';",
	"pg-birep":       "SELECT (CASE WHEN EXISTS (SELECT 1 FROM pg_stat_replication WHERE state = 'streaming') THEN 1 ELSE 0 END) + (CASE WHEN EXISTS (SELECT 1 FROM pg_stat_subscription WHERE pid IS NOT NULL) THEN 1 ELSE 0 END);",
	"pg18-birep":     "SELECT (CASE WHEN EXISTS (SELECT 1 FROM pg_stat_replication WHERE state = 'streaming') THEN 1 ELSE 0 END) + (CASE WHEN EXISTS (SELECT 1 FROM pg_stat_subscription WHERE pid IS NOT NULL) THEN 1 ELSE 0 END);",
	"pg19-birep":     "SELECT (CASE WHEN EXISTS (SELECT 1 FROM pg_stat_replication WHERE state = 'streaming') THEN 1 ELSE 0 END) + (CASE WHEN EXISTS (SELECT 1 FROM pg_stat_subscription WHERE pid IS NOT NULL) THEN 1 ELSE 0 END);",
	"pgedge":         "SELECT 1 + count(*) FROM spock.sub_show_status() WHERE status = 'replicating';",
	"bucardo":        "SELECT CASE WHEN EXISTS (SELECT 1 FROM information_schema.triggers WHERE trigger_name LIKE 'bucardo_delta%') THEN 2 ELSE 1 END;",
	"citus":          "SELECT 1 + count(*) FROM pg_dist_node WHERE isactive AND shouldhaveshards;",
}

func (p *PostgresVerifier) pgEnv() []string {
	if p.cfg.Password == "" {
		return nil
	}
	return []string{"PGPASSWORD=" + p.cfg.Password}
}

func (p *PostgresVerifier) execQuery(ctx context.Context, q string) (string, error) {
	return p.cfg.Executor.Exec(ctx, p.cfg.Container, p.pgEnv(), "psql", "-U", p.cfg.User, "-d", p.cfg.Database, "-c", q)
}

func (p *PostgresVerifier) execQueryTuples(ctx context.Context, db, q string) (string, error) {
	if db == "" {
		db = p.cfg.Database
	}
	return p.cfg.Executor.Exec(ctx, p.cfg.Container, p.pgEnv(), "psql", "-U", p.cfg.User, "-d", db, "-tAc", q)
}

func (p *PostgresVerifier) verifyPatroni(ctx context.Context, h *ClusterHealth) error {
	out, err := p.cfg.Executor.Exec(ctx, p.cfg.Container, nil, "patronictl", "-c", "/etc/patroni.yml", "list", "-f", "json")
	if err != nil {
		out, err = p.cfg.Executor.Exec(ctx, p.cfg.Container, nil, "patronictl", "-c", "/etc/patroni.yml", "list")
	}
	if err != nil { return fmt.Errorf("patronictl failed: %w", err) }
	var members []struct{ Role, State string }
	hasLeader, active := false, 0
	if json.Unmarshal([]byte(out), &members) == nil && len(members) > 0 {
		for _, m := range members {
			if strings.EqualFold(m.State, "running") || strings.EqualFold(m.State, "streaming") {
				active++
				if strings.EqualFold(m.Role, "Leader") || strings.EqualFold(m.Role, "Primary") { hasLeader = true }
			}
		}
	} else {
		for _, l := range strings.Split(out, "\n") {
			low := strings.ToLower(l)
			if strings.Contains(low, "running") || strings.Contains(low, "streaming") {
				active++
				if strings.Contains(low, "leader") || strings.Contains(low, "primary") { hasLeader = true }
			}
		}
	}
	h.NodesActive = active
	if hasLeader && active >= p.cfg.ExpectedNodes { h.Status = StatusHealthy } else if hasLeader && active > 0 { h.Status = StatusDegraded }
	return nil
}

func (p *PostgresVerifier) verifyPgPool(ctx context.Context, h *ClusterHealth) error {
	out, err := p.cfg.Executor.Exec(ctx, p.cfg.Container, p.pgEnv(), "psql", "-h", "127.0.0.1", "-p", strconv.Itoa(p.cfg.Port), "-U", p.cfg.User, "-d", p.cfg.Database, "-c", "SHOW POOL_NODES;")
	if err != nil { return fmt.Errorf("show pool_nodes failed: %w", err) }
	up := 0
	for _, l := range strings.Split(out, "\n") {
		if parts := strings.Split(l, "|"); len(parts) >= 4 {
			if st := strings.ToLower(strings.TrimSpace(parts[3])); st == "up" || st == "available" { up++ }
		}
	}
	h.NodesActive = up
	if up >= p.cfg.ExpectedNodes { h.Status = StatusHealthy } else if up > 0 { h.Status = StatusDegraded }
	return nil
}

func applyNodeCountHealth(h *ClusterHealth, expected int, out string) {
	active := 0
	for _, l := range strings.Split(out, "\n") {
		if n, convErr := strconv.Atoi(strings.TrimSpace(l)); convErr == nil {
			active = n
		}
	}
	h.NodesActive = active
	if active > 0 && active >= expected {
		h.Status = StatusHealthy
	} else if active > 0 {
		h.Status = StatusDegraded
	}
}

func (p *PostgresVerifier) verifyNodeCount(ctx context.Context, h *ClusterHealth, label string, cmd ...string) error {
	return p.verifyNodeCountEnv(ctx, h, label, nil, cmd...)
}

func (p *PostgresVerifier) verifyNodeCountEnv(ctx context.Context, h *ClusterHealth, label string, env []string, cmd ...string) error {
	out, err := p.cfg.Executor.Exec(ctx, p.cfg.Container, env, cmd...)
	if err != nil {
		return fmt.Errorf("%s query failed: %w", label, err)
	}
	applyNodeCountHealth(h, p.cfg.ExpectedNodes, out)
	return nil
}

func (p *PostgresVerifier) verifyTupleCount(ctx context.Context, h *ClusterHealth, label, q string) error {
	out, err := p.execQueryTuples(ctx, p.cfg.Database, q)
	if err != nil {
		return fmt.Errorf("%s query failed: %w", label, err)
	}
	applyNodeCountHealth(h, p.cfg.ExpectedNodes, out)
	return nil
}

func (p *PostgresVerifier) verifyYTCluster(ctx context.Context, h *ClusterHealth) error {
	out, err := p.execQueryTuples(ctx, "postgres", "SELECT yt_info('o')::text;")
	if err != nil {
		return fmt.Errorf("yt-cluster query failed: %w", err)
	}
	active := 0
	for _, l := range strings.Split(out, "\n") {
		low := strings.ToLower(l)
		if strings.Contains(low, "working") || strings.Contains(low, "leader") {
			active++
		}
	}
	hasLeader := strings.Contains(strings.ToLower(out), "leader")
	h.NodesActive = active
	if hasLeader && active >= p.cfg.ExpectedNodes {
		h.Status = StatusHealthy
	} else if active > 0 {
		h.Status = StatusDegraded
	}
	return nil
}

func (p *PostgresVerifier) VerifyCluster(ctx context.Context) (*ClusterHealth, error) {
	name := p.cfg.Name
	if name == "" { name = p.cfg.ClusterType }
	h := &ClusterHealth{Name: name, Status: StatusUnhealthy, NodesExpected: p.cfg.ExpectedNodes, Details: make(map[string]interface{})}
	if p.cfg.Executor == nil || p.cfg.Container == "" {
		if err := p.Ping(ctx); err != nil { return h, err }
		h.Status, h.NodesActive = StatusHealthy, 1
		return h, nil
	}
	var err error
	topo := strings.ToLower(p.cfg.ClusterType)
	switch topo {
	case "patroni":
		err = p.verifyPatroni(ctx, h)
	case "pgpool":
		err = p.verifyPgPool(ctx, h)
	case "cockroach":
		err = p.verifyNodeCount(ctx, h, "cockroach", "/cockroach/cockroach", "sql", "--certs-dir=/cockroach/certs", "--host="+p.cfg.Container+":26257", "--format=tsv", "-e", "SET allow_unsafe_internals = true; SELECT count(*) FROM crdb_internal.gossip_nodes WHERE is_live;")
	case "yugabyte":
		err = p.verifyNodeCountEnv(ctx, h, "yugabyte", []string{"PGSSLMODE=verify-ca", "PGSSLROOTCERT=/home/yugabyte/certs/ca.crt"}, "/home/yugabyte/bin/ysqlsh", "-h", strings.ReplaceAll(p.cfg.Container, "_", "-"), "-p", "5433", "-U", "yugabyte", "-tAc", "SELECT count(*) FROM yb_servers();")
	case "yt-cluster":
		err = p.verifyYTCluster(ctx, h)
	default:
		if q, ok := tupleHealthQueries[topo]; ok {
			err = p.verifyTupleCount(ctx, h, topo, q)
		} else {
			out, qErr := p.execQuery(ctx, "SELECT 1;")
			if qErr != nil || !strings.Contains(out, "1") {
				return h, fmt.Errorf("standalone check failed: %w", qErr)
			}
			h.Status, h.NodesActive = StatusHealthy, 1
		}
	}
	return h, err
}

func (p *PostgresVerifier) Close() error { return nil }
