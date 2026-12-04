package catalog

import (
	"strings"
	"testing"
)

func TestResolveEnginePortAndCACert(t *testing.T) {
	for _, tc := range []struct {
		e, id string
		w     int
	}{
		{"mysql", "innodb", 3306}, {"mariadb", "galera", 3306}, {"postgres", "patroni", 5432},
		{"postgres", "pgpool", 9999}, {"mongodb", "mongo8", 27017}, {"cockroachdb", "cockroach", 26257}, {"yugabytedb", "yugabyte", 5433},
	} {
		if g := ResolveEnginePort(tc.e, tc.id); g != tc.w {
			t.Fatalf("ResolveEnginePort(%q,%q)=%d want %d", tc.e, tc.id, g, tc.w)
		}
	}
	if env, ok := Lookup("innodb"); !ok || ResolveCACert(env) != "ssl/innodb/ca-cert.pem" || ResolveCACert(Environment{}) != "" {
		t.Fatal("ResolveCACert mismatch")
	}
}

func TestBuildClientCommand(t *testing.T) {
	sec := "supersecret-pw"
	for _, tc := range []struct {
		o    ClientCmdOptions
		b, a string
	}{
		{ClientCmdOptions{Engine: "mysql", Container: "mysql_node1", DefaultDB: "sakila", Password: sec, IsPod: true, Batch: true, Commands: true, WorkDir: "/var/tmp/sakila"}, "mysql", "--commands"},
		{ClientCmdOptions{Engine: "mariadb", Container: "galera_01", Password: sec, IsPod: true, Batch: true}, "mariadb", "--batch"},
		{ClientCmdOptions{Engine: "postgres", EnvID: "patroni", Container: "node1", DefaultDB: "appdb", Password: sec, IsPod: true, Batch: true, Header: true}, "psql", "footer=off"},
		{ClientCmdOptions{Engine: "postgres", EnvID: "pgpool", Container: "pgpool", Password: sec, Batch: true}, "psql", "9999"},
		{ClientCmdOptions{Engine: "yugabytedb", Container: "yb_node1", Password: sec, IsPod: true, Batch: true}, "/home/yugabyte/bin/ysqlsh", "yb-node1"},
		{ClientCmdOptions{Engine: "cockroachdb", Container: "crdb_node1", DefaultDB: "labdb", Password: sec, IsPod: true, Batch: true}, "/cockroach/cockroach", "--format=tsv"},
		{ClientCmdOptions{Engine: "mongodb", Container: "mongo1", DefaultDB: "app", Password: sec, IsPod: true, Batch: true}, "mongosh", "--quiet"},
	} {
		r := BuildClientCommand(tc.o)
		if r.Binary != tc.b || !strings.Contains(strings.Join(r.ExecArgs, " "), tc.a) || strings.Contains(r.DockerExecCmd+r.HostCLICmd+r.DSNURI, sec) {
			t.Fatalf("unexpected %s result: %+v", tc.o.Engine, r)
		}
		for _, a := range r.ExecArgs {
			if strings.ContainsAny(a, `;"`) {
				t.Fatalf("unsafe arg %q", a)
			}
		}
	}
	my := BuildClientCommand(ClientCmdOptions{Engine: "mysql", EnvID: "innodb", Container: "mysql_node1", Password: sec, IsPod: true})
	if !strings.Contains(strings.Join(my.ExecArgs, " "), "command -v mariadb") || my.HostCLICmd != "" || my.DSNURI != "" {
		t.Fatalf("interactive mysql mismatch: %+v", my)
	}
	pg := BuildClientCommand(ClientCmdOptions{Engine: "postgres", EnvID: "patroni", Container: "haproxy-patroni", ExecCtr: "node1", HostPort: 5000, InternalPort: 5000, Password: sec, TLS: true, CACert: "certs_patroni/ca.crt"})
	if !strings.Contains(pg.HostCLICmd, "$DB_ROOT_PASSWORD") || !strings.Contains(pg.DSNURI, "sslmode=verify-ca") || !strings.Contains(pg.DockerExecCmd, "node1 psql -h haproxy-patroni -p 5000") || strings.Contains(pg.HostCLICmd+pg.DSNURI+pg.DockerExecCmd, sec) {
		t.Fatalf("proxy postgres mismatch: %+v", pg)
	}
	mg := BuildClientCommand(ClientCmdOptions{Engine: "mongodb", EnvID: "mongo", Container: "mongo1", HostPort: 27411, InternalPort: 27017, TLS: true, CACert: "ssl/mongo/ca.pem", IsPod: true})
	if !strings.Contains(mg.DSNURI, "directConnection=true") || !strings.Contains(mg.HostCLICmd, "tlsAllowInvalidCertificates=true") {
		t.Fatalf("mongo pod mismatch: %+v", mg)
	}
}
