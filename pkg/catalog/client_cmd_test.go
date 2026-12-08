package catalog

import (
	"slices"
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
			t.Fatalf("%s/%s=%d want %d", tc.e, tc.id, g, tc.w)
		}
	}
	if env, ok := Lookup("innodb"); !ok || ResolveCACert(env) != "ssl/innodb/ca-cert.pem" || ResolveCACert(Environment{}) != "" {
		t.Fatal("ResolveCACert mismatch")
	}
}

func TestBuildClientCommand(t *testing.T) {
	const sec = "supersecret-pw"
	type opt = ClientCmdOptions
	for _, tc := range []struct {
		o       opt
		b, a, e string
	}{
		{opt{Engine: "mysql", Container: "mysql_node1", DefaultDB: "sakila", Password: sec, IsPod: true, Batch: true, Commands: true, WorkDir: "/var/tmp/sakila"}, "mysql", "--commands", "MYSQL_PWD=" + sec},
		{opt{Engine: "percona", Container: "percona-server-8.4", Password: sec, IsPod: true, Batch: true, Commands: true}, "mysql", "--batch", "MYSQL_PWD=" + sec},
		{opt{Engine: "mariadb", Container: "galera_01", Password: sec, IsPod: true, Batch: true}, "mariadb", "--batch", "MYSQL_PWD=" + sec},
		{opt{Engine: "postgres", EnvID: "patroni", Container: "node1", DefaultDB: "appdb", Password: sec, IsPod: true, Batch: true, Header: true}, "psql", "footer=off", "PGPASSWORD=" + sec},
		{opt{Engine: "postgres", EnvID: "pgpool", Container: "multi-db-docker-env-pgpool-1", Password: sec, Batch: true}, "psql", "9999", "PGPASSWORD=" + sec},
		{opt{Engine: "postgres", EnvID: "pgpool", Container: "multi-db-docker-env-pg_node1-1", Password: sec, IsPod: true, Batch: true}, "psql", "pg_node1-1 psql -U postgres", "PGPASSWORD=" + sec},
		{opt{Engine: "yugabytedb", Password: sec, IsPod: true, Batch: true}, "/home/yugabyte/bin/ysqlsh", "yb_node1 /home/yugabyte/bin/ysqlsh -h yb-node1", ""},
		{opt{Engine: "cockroachdb", Container: "crdb_node1", DefaultDB: "labdb", Password: sec, IsPod: true, Batch: true}, "/cockroach/cockroach", "--format=tsv", ""},
		{opt{Engine: "mongodb", Container: "mongo1", DefaultDB: "app", Password: sec, IsPod: true, Batch: true}, "mongosh", "--quiet", ""},
	} {
		r := BuildClientCommand(tc.o)
		j := strings.Join(r.ExecArgs, " ")
		if r.Binary != tc.b || !strings.Contains(j, tc.a) || strings.Contains(r.DockerExecCmd+r.HostCLICmd+r.DSNURI, sec) {
			t.Fatalf("%s: %+v", tc.o.Engine, r)
		}
		if (tc.o.Engine == "percona" && slices.Contains(r.ExecArgs, "--commands")) || (tc.e != "" && !slices.Contains(r.ExecEnv, tc.e)) {
			t.Fatalf("%s flags/env: %v %v", tc.o.Engine, r.ExecArgs, r.ExecEnv)
		}
		for _, a := range r.ExecArgs {
			if strings.ContainsAny(a, `;"`) {
				t.Fatalf("unsafe arg %q", a)
			}
		}
	}
	hp := BuildClientCommand(opt{Engine: "postgres", EnvID: "pgpool", Container: "haproxy_pgpool", ExecCtr: "pg_node1", HostPort: 5100, Password: sec})
	if !strings.Contains(hp.DockerExecCmd, "pg_node1 psql -h haproxy_pgpool -p 5432") || strings.Contains(hp.DockerExecCmd, "9999") {
		t.Fatalf("haproxy_pgpool: %+v", hp)
	}
	my := BuildClientCommand(opt{Engine: "mysql", EnvID: "innodb", Container: "mysql_node1", Password: sec, IsPod: true})
	if !strings.Contains(strings.Join(my.ExecArgs, " "), "command -v mariadb") || my.HostCLICmd != "" || my.DSNURI != "" {
		t.Fatalf("interactive mysql: %+v", my)
	}
	pg := BuildClientCommand(opt{Engine: "postgres", EnvID: "patroni", Container: "haproxy-patroni", ExecCtr: "node1", HostPort: 5000, InternalPort: 5000, Password: sec, TLS: true, CACert: "ssl/patroni/ca.crt"})
	if !strings.Contains(pg.HostCLICmd, "$DB_ROOT_PASSWORD") || !strings.Contains(pg.DSNURI, "sslmode=verify-ca") || !strings.Contains(pg.DockerExecCmd, "node1 psql -h haproxy-patroni -p 5000") || strings.Contains(pg.HostCLICmd+pg.DSNURI+pg.DockerExecCmd, sec) {
		t.Fatalf("proxy pg: %+v", pg)
	}
	mg := BuildClientCommand(opt{Engine: "mongodb", EnvID: "mongo", Container: "mongo1", DefaultDB: "app", HostPort: 27411, InternalPort: 27017, TLS: true, CACert: "ssl/mongo/ca.pem", IsPod: true})
	if !strings.Contains(mg.DSNURI, "directConnection=true") || !strings.Contains(mg.HostCLICmd, "tlsCAFile=ssl/mongo/ca.pem") || strings.Contains(mg.HostCLICmd, "tlsAllowInvalidCertificates") || !strings.Contains(strings.Join(mg.ExecArgs, " "), "--tlsCAFile /etc/ssl/mongo/ca.pem") || !strings.Contains(strings.Join(mg.ExecArgs, " "), "mongodb://127.0.0.1:27017/app?tls=true&directConnection=true") || slices.Contains(mg.ExecArgs, "app") {
		t.Fatalf("mongo pod: %+v", mg)
	}
	for _, r := range []ClientCmdResult{
		BuildClientCommand(opt{Engine: "mongodb", Container: "mongo1", HostPort: 27411, InternalPort: 27017, TLS: true, IsPod: true}),
		BuildClientCommand(opt{Engine: "mongodb", Container: "mongo1", TLS: true, InsecureTLS: true, IsPod: true}),
	} {
		wantBypass := r.HostCLICmd == ""
		if strings.Contains(strings.Join(r.ExecArgs, " ")+r.HostCLICmd, "tlsAllowInvalidCertificates") != wantBypass || !slices.Contains(r.ExecArgs, "--tls") {
			t.Fatal(r)
		}
	}
	for _, c := range [][5]string{
		{"mysql", "haproxy_innodb", "mysql_node1", "ssl/innodb/ca-cert.pem", "--ssl-mode=VERIFY_CA --ssl-ca=/etc/mysql/ssl/ca-cert.pem"},
		{"mariadb", "haproxy_galera", "galera_01", "ssl/ca-cert.pem", "--ssl --ssl-verify-server-cert --ssl-ca=/etc/mysql/ssl/ca-cert.pem"},
	} {
		if r := BuildClientCommand(opt{Engine: c[0], Container: c[1], ExecCtr: c[2], HostPort: 3306, InternalPort: 3306, TLS: true, CACert: c[3], Batch: true}); !strings.Contains(strings.Join(r.ExecArgs, " "), c[4]) || !strings.Contains(r.DockerExecCmd, c[4]) || !strings.Contains(r.DSNURI, "VERIFY_CA") {
			t.Fatal(r)
		}
	}
	for _, tc := range []struct{ o opt; w string }{
		{opt{Engine: "mysql", EnvID: "innodb", Container: "haproxy_innodb", ExecCtr: "mysql_node1", DefaultDB: "appdb", HostPort: 6446, InternalPort: 6446, TLS: true, CACert: "ssl/innodb/ca-cert.pem"}, "haproxy_innodb -P 6446 -D appdb"},
		{opt{Engine: "mongodb", EnvID: "mongo", Container: "haproxy_mongo", ExecCtr: "mongo1", DefaultDB: "app", HostPort: 27100, InternalPort: 27017, Batch: true}, "mongodb://haproxy_mongo:27017/app?tls=true"},
		{opt{Engine: "yugabytedb", IsPod: true, Batch: true}, "-d labdb"},
		{opt{Engine: "yugabytedb", DefaultDB: "mydb", HostPort: 15470, IsPod: true}, "-d mydb"},
		{opt{Engine: "cockroachdb", DefaultDB: "crdb_app", HostPort: 15480, IsPod: true}, "-d crdb_app"},
	} {
		if r := BuildClientCommand(tc.o); !strings.Contains(strings.Join(r.ExecArgs, " ")+" "+r.HostCLICmd+" "+r.DSNURI, tc.w) {
			t.Fatalf("%s missing %q: %+v", tc.o.Engine, tc.w, r)
		}
	}
	cr := BuildClientCommand(opt{Engine: "cockroachdb", Container: "crdb_node1", DefaultDB: "labdb", HostPort: 15481, IsPod: true})
	if !strings.Contains(strings.Join(cr.ExecArgs, " "), "--certs-dir=/cockroach/certs") || !strings.Contains(cr.DockerExecCmd, "--certs-dir=/cockroach/certs") || !strings.Contains(cr.HostCLICmd, "--certs-dir=ssl/cockroach") || !strings.Contains(cr.DSNURI, "sslmode=verify-ca") || !strings.Contains(cr.DSNURI, "sslrootcert=ssl/cockroach/ca.crt") || !strings.Contains(cr.DSNURI, "sslcert=ssl/cockroach/client.root.crt") || !strings.Contains(cr.DSNURI, "sslkey=ssl/cockroach/client.root.key") {
		t.Fatalf("cockroach mTLS cmd mismatch: %+v", cr)
	}
	ybCA := BuildClientCommand(opt{Engine: "yugabytedb", Container: "yb_node1", HostPort: 15471, TLS: true, CACert: "ssl/yugabyte/ca.crt", IsPod: true})
	if !strings.Contains(strings.Join(ybCA.ExecArgs, "|"), "-e|PGSSLMODE=verify-ca|-e|PGSSLROOTCERT=/home/yugabyte/certs/ca.crt|yb_node1") || !strings.Contains(ybCA.HostCLICmd, "PGSSLROOTCERT=ssl/yugabyte/ca.crt") || !strings.Contains(ybCA.DSNURI, "?sslmode=verify-ca&sslrootcert=ssl/yugabyte/ca.crt") || !strings.Contains(ybCA.DockerExecCmd, "-e PGSSLROOTCERT=/home/yugabyte/certs/ca.crt") {
		t.Fatalf("yugabyte TLS+CA cmd mismatch: %+v", ybCA)
	}
	ybProxy := BuildClientCommand(opt{Engine: "yugabytedb", Container: "haproxy_yugabyte", ExecCtr: "yb_node1", HostPort: 15470, InternalPort: 5433, TLS: true, CACert: "ssl/yugabyte/ca.crt"})
	if !strings.Contains(strings.Join(ybProxy.ExecArgs, " "), "-h haproxy_yugabyte -p 5433") || !strings.Contains(ybProxy.DockerExecCmd, "yb_node1 /home/yugabyte/bin/ysqlsh -h haproxy_yugabyte -p 5433") {
		t.Fatalf("yugabyte proxy host rewrite bug: %+v", ybProxy)
	}
	ybReq := BuildClientCommand(opt{Engine: "yugabytedb", Container: "yb_node1", HostPort: 15471, TLS: true, IsPod: true})
	if !slices.Contains(ybReq.ExecEnv, "PGSSLMODE=require") || !strings.Contains(ybReq.DSNURI, "?sslmode=require") || !strings.Contains(ybReq.DockerExecCmd, "-e PGSSLMODE=require") {
		t.Fatalf("yugabyte TLS require cmd mismatch: %+v", ybReq)
	}
}
