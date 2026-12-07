// Package ops provides shared container discovery and backup/restore command builders for mdb and webui.
package ops

import (
	"context"
	"strings"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
)

// CommandRunner executes external commands with optional stdin payload.
type CommandRunner interface {
	Run(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, []byte, int, error)
}

// EngineFamily maps engine variants to their operational family.
func EngineFamily(engine string) string {
	switch strings.ToLower(strings.TrimSpace(engine)) {
	case "mysql", "mariadb", "percona":
		return "mysql"
	case "postgresql":
		return "postgres"
	default:
		return strings.ToLower(strings.TrimSpace(engine))
	}
}

// PickPrimaryContainer dynamically probes candidates and returns the active primary/writer.
func PickPrimaryContainer(ctx context.Context, r CommandRunner, env catalog.Environment, password string, candidates []string) string {
	if len(candidates) == 0 {
		for _, n := range env.Nodes {
			if n.Container != "" {
				candidates = append(candidates, n.Container)
			}
		}
		if len(candidates) == 0 {
			return env.Container
		}
	}
	fam, id := EngineFamily(env.Engine), strings.ToLower(strings.TrimSpace(env.ID))
	pickNamed := func(want string) string {
		for _, c := range candidates {
			if c == want || strings.Contains(c, want) {
				return c
			}
		}
		return ""
	}
	if r == nil {
		if id == "repli" {
			if c := pickNamed("mariadb_01"); c != "" {
				return c
			}
		}
		if id == "pgpool" {
			if c := pickNamed("pg_node1"); c != "" {
				return c
			}
		}
		if fam == "postgres" {
			return prioritizeContainer(candidates, env.Container)[0]
		}
		return candidates[0]
	}

	switch {
	case id == "mongo" || id == "mongo8" || fam == "mongodb":
		for _, c := range candidates {
			args := []string{"exec", "-i", c, "mongosh"}
			if env.TLSDir != "" {
				args = append(args, "--tls", "--tlsAllowInvalidCertificates", "--tlsCertificateKeyFile", "/etc/ssl/mongo/mongodb.pem")
			}
			args = append(args, "--quiet", "--eval", "db.hello().isWritablePrimary")
			if out, _, code, err := r.Run(ctx, nil, "docker", args...); err == nil && code == 0 && lastLine(out) == "true" {
				return c
			}
		}
	case id == "pgpool":
		if out, _, code, err := r.Run(ctx, []byte("SHOW pool_nodes;\n"), "docker", "exec", "-i", "-e", "PGPASSWORD="+password, "pgpool", "psql", "-h", "127.0.0.1", "-p", "9999", "-U", "postgres", "-At", "-F", "\t"); err == nil && code == 0 {
			if host := parsePgPoolPrimary(string(out)); host != "" {
				if c := pickNamed(host); c != "" {
					return c
				}
				return host
			}
		}
		var pgNodes []string
		for _, c := range candidates {
			if !strings.EqualFold(c, "pgpool") {
				pgNodes = append(pgNodes, c)
			}
		}
		if len(pgNodes) == 0 {
			pgNodes = []string{"pg_node1", "pg_node2", "pg_node3"}
		}
		if p := pickPGPrimary(ctx, r, password, pgNodes); p != "" {
			return p
		}
		return pgNodes[0]
	case id == "repli" || id == "innodb" || id == "innodb97":
		for _, c := range candidates {
			if probeMySQLWritable(ctx, r, env.Engine, password, c) {
				return c
			}
		}
		if id == "repli" {
			if c := pickNamed("mariadb_01"); c != "" {
				return c
			}
		}
	case fam == "postgres" && len(candidates) > 1:
		ordered := prioritizeContainer(candidates, env.Container)
		if p := pickPGPrimary(ctx, r, password, ordered); p != "" {
			return p
		}
		return ordered[0]
	}
	return candidates[0]
}

func prioritizeContainer(candidates []string, want string) []string {
	if want == "" {
		return candidates
	}
	var front, rest []string
	for _, c := range candidates {
		if c == want || strings.Contains(c, want) {
			front = append(front, c)
		} else {
			rest = append(rest, c)
		}
	}
	return append(front, rest...)
}

func probeMySQLWritable(ctx context.Context, r CommandRunner, engine, password, ctr string) bool {
	bin := "mysql"
	if strings.EqualFold(engine, "mariadb") {
		bin = "mariadb"
	}
	run := func(cli string) (string, bool) {
		out, se, code, err := r.Run(ctx, []byte("SELECT @@read_only;\n"), "docker", "exec", "-i", "-e", "MYSQL_PWD="+password, ctr, cli, "-h", "127.0.0.1", "-P", "3306", "-uroot", "--batch", "--connect-timeout=5")
		if err != nil || code != 0 {
			return strings.ToLower(string(se)), false
		}
		return lastLine(out), true
	}
	v, ok := run(bin)
	if !ok && bin == "mariadb" && strings.Contains(v, "not found") {
		v, ok = run("mysql")
	}
	return ok && v == "0"
}

func pickPGPrimary(ctx context.Context, r CommandRunner, password string, candidates []string) string {
	for _, c := range candidates {
		if out, _, code, err := r.Run(ctx, []byte("SELECT pg_is_in_recovery();\n"), "docker", "exec", "-i", "-e", "PGPASSWORD="+password, c, "psql", "-U", "postgres", "-At"); err == nil && code == 0 && lastLine(out) == "f" {
			return c
		}
	}
	return ""
}

func parsePgPoolPrimary(raw string) string {
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		f := strings.Split(line, "\t")
		if len(f) < 6 || !strings.EqualFold(strings.TrimSpace(f[3]), "up") {
			continue
		}
		for _, col := range f[5:] {
			if strings.EqualFold(strings.TrimSpace(col), "primary") {
				return strings.TrimSpace(f[1])
			}
		}
	}
	return ""
}

func lastLine(b []byte) string {
	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(b), "\r\n", "\n")), "\n")
	if len(lines) == 0 {
		return ""
	}
	return strings.TrimSpace(lines[len(lines)-1])
}
