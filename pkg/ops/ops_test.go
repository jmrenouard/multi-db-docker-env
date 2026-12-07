package ops

import (
	"context"
	"strings"
	"testing"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
)

type fakeRunner struct {
	fn func(stdin []byte, args []string) ([]byte, []byte, int, error)
}

func (f *fakeRunner) Run(_ context.Context, stdin []byte, _ string, args ...string) ([]byte, []byte, int, error) {
	return f.fn(stdin, args)
}

func mustEnv(t *testing.T, id string) catalog.Environment {
	t.Helper()
	e, ok := catalog.DefaultCatalog().Lookup(id)
	if !ok {
		t.Fatalf("missing catalog env %q", id)
	}
	return e
}

func TestPickPrimaryContainer(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		id, want string
		cands    []string
		fn       func([]byte, []string) ([]byte, []byte, int, error)
	}{
		{"mongo", "mongo2", []string{"mongo1", "mongo2", "mongo3"}, func(_ []byte, a []string) ([]byte, []byte, int, error) {
			j := strings.Join(a, " ")
			if !strings.Contains(j, "--tlsCertificateKeyFile") {
				t.Fatalf("mongo probe missing TLS flags: %s", j)
			}
			if strings.Contains(j, " mongo2 ") {
				return []byte("true\n"), nil, 0, nil
			}
			return []byte("false\n"), nil, 0, nil
		}},
		{"mongo8", "mongo8_n3", []string{"mongo8_n1", "mongo8_n2", "mongo8_n3"}, func(_ []byte, a []string) ([]byte, []byte, int, error) {
			if strings.Contains(strings.Join(a, " "), " mongo8_n3 ") {
				return []byte("true\n"), nil, 0, nil
			}
			return []byte("false\n"), nil, 0, nil
		}},
		{"pgpool", "pg_node2", []string{"pg_node1", "pg_node2", "pg_node3"}, func(_ []byte, a []string) ([]byte, []byte, int, error) {
			if strings.Contains(strings.Join(a, " "), " pgpool ") {
				return []byte("0\tpg_node1\t5432\tdown\tup\t0.5\tprimary\tprimary\t0\t0\t1\n1\tpg_node2\t5432\tup\tup\t0.5\tprimary\tprimary\t0\t0\t1\n"), nil, 0, nil
			}
			return nil, nil, 1, nil
		}},
		{"pgpool", "pg_node3", []string{"pgpool", "pg_node1", "pg_node2", "pg_node3"}, func(_ []byte, a []string) ([]byte, []byte, int, error) {
			j := strings.Join(a, " ")
			if strings.Contains(j, " pgpool ") {
				return nil, []byte("down"), 1, nil
			}
			if strings.Contains(j, " pg_node3 ") {
				return []byte("f\n"), nil, 0, nil
			}
			return []byte("t\n"), nil, 0, nil
		}},
		{"pg18-streaming", "pg18_stream_primary", nil, func(_ []byte, _ []string) ([]byte, []byte, int, error) {
			return []byte("f\n"), nil, 0, nil
		}},
		{"repli", "mariadb_02", []string{"mariadb_01", "mariadb_02", "mariadb_03"}, func(_ []byte, a []string) ([]byte, []byte, int, error) {
			j := strings.Join(a, " ")
			if strings.Contains(j, " mariadb_02 ") && strings.Contains(j, " mariadb ") {
				return nil, []byte("mariadb: not found"), 127, nil
			}
			if strings.Contains(j, " mariadb_02 ") {
				return []byte("0\n"), nil, 0, nil
			}
			return []byte("1\n"), nil, 0, nil
		}},
		{"repli", "mariadb_01", []string{"mariadb_02", "mariadb_01"}, func(_ []byte, _ []string) ([]byte, []byte, int, error) {
			return []byte("1\n"), nil, 0, nil
		}},
		{"repli", "mariadb_02", []string{"mariadb_02", "mariadb_03"}, func(_ []byte, _ []string) ([]byte, []byte, int, error) {
			return []byte("1\n"), nil, 0, nil
		}},
		{"innodb", "mysql_node3", []string{"mysql_node1", "mysql_node2", "mysql_node3"}, func(_ []byte, a []string) ([]byte, []byte, int, error) {
			if strings.Contains(strings.Join(a, " "), " mysql_node3 ") {
				return []byte("0\n"), nil, 0, nil
			}
			return []byte("1\n"), nil, 0, nil
		}},
		{"patroni", "node2", []string{"node1", "node2", "node3"}, func(_ []byte, a []string) ([]byte, []byte, int, error) {
			if strings.Contains(strings.Join(a, " "), " node2 ") {
				return []byte("f\n"), nil, 0, nil
			}
			return []byte("t\n"), nil, 0, nil
		}},
	} {
		if got := PickPrimaryContainer(ctx, &fakeRunner{fn: tc.fn}, mustEnv(t, tc.id), "pw", tc.cands); got != tc.want {
			t.Fatalf("%s: want %q got %q", tc.id, tc.want, got)
		}
	}
	if got := PickPrimaryContainer(ctx, nil, mustEnv(t, "repli"), "pw", nil); got != "mariadb_01" {
		t.Fatalf("nil runner repli fallback: want mariadb_01 got %q", got)
	}
	if EngineFamily("percona") != "mysql" || EngineFamily("postgresql") != "postgres" {
		t.Fatalf("EngineFamily mismatch")
	}
}
