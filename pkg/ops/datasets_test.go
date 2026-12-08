package ops

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDatasetsForFamilyAndInject(t *testing.T) {
	if got := DatasetsForFamily("mariadb"); len(got) != 4 {
		t.Fatalf("want 4 mysql datasets got %d", len(got))
	}
	if got := DatasetsForFamily("postgresql"); len(got) != 2 {
		t.Fatalf("want 2 postgres datasets got %d", len(got))
	}
	tmp := t.TempDir()
	for _, rel := range []string{"sakila/sakila-mv-schema.sql", "sakila/sakila-mv-data.sql", "employees/objects.sql", "postgresql/employees.sql", "employees/load_departments.dump", "sirene/load_sirene.sql"} {
		p := filepath.Join(tmp, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("SELECT `1`;\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	sp, ok := LookupDataset("mysql", "sakila")
	if !ok || !DatasetAvailable(tmp, sp) {
		t.Fatalf("sakila should be available")
	}

	var calls []string
	var lastStdin string
	r := &fakeRunner{fn: func(stdin []byte, a []string) ([]byte, []byte, int, error) {
		j := strings.Join(a, " ")
		calls, lastStdin = append(calls, j), string(stdin)
		if strings.Contains(j, " mariadb ") {
			return nil, []byte("mariadb: not found"), 127, nil
		}
		return nil, nil, 0, nil
	}}
	if err := InjectDataset(context.Background(), r, mustEnv(t, "repli"), "mariadb_01", tmp, "pw", sp, nil); err != nil || len(calls) != 5 || strings.Contains(strings.Join(calls, "\n"), "--commands") {
		t.Fatalf("mariadb inject err=%v calls=%v", err, calls)
	}
	calls = nil
	if err := InjectDataset(context.Background(), r, mustEnv(t, "percona84"), "percona-8.4", tmp, "pw", sp, nil); err != nil || strings.Contains(strings.Join(calls, "\n"), "--commands") {
		t.Fatalf("percona inject err=%v calls=%v", err, calls)
	}
	calls = nil
	if err := InjectDataset(context.Background(), r, mustEnv(t, "innodb"), "mysql_node1", tmp, "pw", sp, nil); err != nil || !strings.Contains(calls[1], "--commands") {
		t.Fatalf("mysql inject err=%v calls=%v", err, calls)
	}

	obj, _ := LookupDataset("mysql", "employees_objects")
	calls = nil
	if err := InjectDataset(context.Background(), r, mustEnv(t, "innodb"), "mysql_node1", tmp, "pw", obj, nil); err != nil || len(calls) != 1 || !strings.Contains(lastStdin, "SELECT `1`;") {
		t.Fatalf("pipe stdin inject err=%v calls=%v", err, calls)
	}

	pgSp := DatasetSpec{ID: "pg_employees", Schema: "employees", Dir: "postgresql", Family: "postgres", Files: []string{"employees.sql"}, Dumps: []string{"load_departments.dump"}}
	calls = nil
	if err := InjectDataset(context.Background(), r, mustEnv(t, "postgres17"), "postgres-17", tmp, "pw", pgSp, nil); err != nil || len(calls) != 3 || strings.Contains(lastStdin, "`") || !strings.Contains(calls[2], "ON_ERROR_STOP=1") {
		t.Fatalf("pg_employees inject err=%v calls=%v stdin=%q", err, calls, lastStdin)
	}

	sir, _ := LookupDataset("postgres", "sirene")
	calls = nil
	if err := InjectDataset(context.Background(), r, mustEnv(t, "postgres17"), "postgres-17", tmp, "pw", sir, nil); err != nil || len(calls) != 3 || !strings.Contains(calls[2], "load_sirene.sql") {
		t.Fatalf("sirene inject err=%v calls=%v", err, calls)
	}

	for _, bad := range []DatasetSpec{
		{ID: "bad", Schema: "ok", Dir: "../etc", Files: []string{"a.sql"}},
		{ID: "dot", Schema: "ok", Dir: ".", Files: []string{"a.sql"}},
		{ID: "badf", Schema: "bad;schema", Dir: "sakila", Files: []string{"a.sql"}},
	} {
		if err := InjectDataset(context.Background(), r, mustEnv(t, "innodb"), "mysql_node1", tmp, "pw", bad, nil); err == nil {
			t.Fatalf("expected validation error for %+v", bad)
		}
	}
	if err := InjectDataset(context.Background(), r, mustEnv(t, "postgres17"), "postgres-17", tmp, "pw", sp, nil); err == nil {
		t.Fatalf("expected cross-family error")
	}
}
