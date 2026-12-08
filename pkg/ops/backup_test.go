package ops

import (
	"strings"
	"testing"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
)

func TestBuildBackupAndRestoreCmd(t *testing.T) {
	args, stdin, note, err := BuildBackupCmd(mustEnv(t, "cockroach"), "crdb_node1", "appdb", "", false)
	if err != nil || !strings.Contains(strings.Join(args, " "), "/cockroach/cockroach sql --certs-dir=/cockroach/certs") || !strings.Contains(string(stdin), `USE "appdb";`) || !strings.Contains(string(stdin), "SHOW CREATE ALL TABLES") || !strings.Contains(note, "nodelocal://1/") {
		t.Fatalf("cockroach backup mismatch: args=%v stdin=%q note=%q err=%v", args, stdin, note, err)
	}
	if _, err := BuildRestoreCmd(mustEnv(t, "cockroach"), "crdb_node1", "", "", "crdb.bin", false); err == nil {
		t.Fatalf("expected cockroach non-sql restore guard")
	}
	if rArgs, err := BuildRestoreCmd(mustEnv(t, "cockroach"), "crdb_node1", "appdb", "", "crdb.sql.gz", false); err != nil || !strings.Contains(strings.Join(rArgs, " "), "--certs-dir=/cockroach/certs") || !strings.Contains(strings.Join(rArgs, " "), "-d appdb") {
		t.Fatalf("cockroach restore mismatch: %v %v", rArgs, err)
	}
	if _, _, _, err := BuildBackupCmd(mustEnv(t, "cockroach"), "crdb_node1", "bad;db", "", false); err == nil {
		t.Fatalf("expected invalid database name error")
	}

	myArgs, _, _, err := BuildBackupCmd(mustEnv(t, "mysql84"), "mysql-8.4", "sakila", "secret", false)
	if err != nil || !strings.Contains(strings.Join(myArgs, " "), "mysqldump -uroot") || !strings.Contains(strings.Join(myArgs, " "), "--databases sakila") {
		t.Fatalf("mysql backup mismatch: %v %v", myArgs, err)
	}
	maArgs, _, _, err := BuildBackupCmd(mustEnv(t, "repli"), "mariadb_01", "", "secret", false)
	if err != nil || !strings.Contains(strings.Join(maArgs, " "), "mariadb-dump") || strings.Contains(strings.Join(maArgs, " "), "--set-gtid-purged") {
		t.Fatalf("mariadb backup mismatch: %v %v", maArgs, err)
	}
	maFb, _, _, err := BuildBackupCmd(mustEnv(t, "repli"), "mariadb_01", "", "secret", true)
	if err != nil || !strings.Contains(strings.Join(maFb, " "), "mysqldump") {
		t.Fatalf("mariadb fallback mismatch: %v %v", maFb, err)
	}
	if !NeedMariaFallback("mariadb", 127, nil) || NeedMariaFallback("mysql", 127, nil) {
		t.Fatalf("NeedMariaFallback mismatch")
	}
	if rMa, err := BuildRestoreCmd(mustEnv(t, "repli"), "mariadb_01", "appdb", "secret", "r.sql", true); err != nil || !strings.Contains(strings.Join(rMa, " "), "mysql -uroot appdb") {
		t.Fatalf("mariadb restore fallback mismatch: %v %v", rMa, err)
	}

	pgArgs, _, _, err := BuildBackupCmd(mustEnv(t, "postgres17"), "postgres-17", "", "secret", false)
	if err != nil || !strings.Contains(strings.Join(pgArgs, " "), "pg_dumpall -U postgres") {
		t.Fatalf("postgres backup mismatch: %v %v", pgArgs, err)
	}
	if rPg, err := BuildRestoreCmd(catalog.Environment{Engine: "postgresql"}, "pg1", "appdb", "secret", "dump.sql", false); err != nil || !strings.Contains(strings.Join(rPg, " "), "-v ON_ERROR_STOP=1 -d appdb") {
		t.Fatalf("postgres restore mismatch: %v %v", rPg, err)
	}
	if _, err := BuildRestoreCmd(mustEnv(t, "postgres17"), "postgres-17", "", "secret", "bad.archive", false); err == nil {
		t.Fatalf("expected postgres .archive restore guard")
	}
	ybArgs, _, _, err := BuildBackupCmd(mustEnv(t, "yugabyte"), "yb_node1", "", "", false)
	if err != nil || !strings.Contains(strings.Join(ybArgs, "|"), "-e|PGSSLMODE=verify-ca|-e|PGSSLROOTCERT=/home/yugabyte/certs/ca.crt|yb_node1") || !strings.Contains(strings.Join(ybArgs, " "), "/home/yugabyte/bin/ysql_dump -h yb-node1 -p 5433 -U yugabyte -d labdb") {
		t.Fatalf("yugabyte backup mismatch: %v %v", ybArgs, err)
	}
	if rYb, err := BuildRestoreCmd(mustEnv(t, "yugabyte"), "yb_node1", "", "", "yb.sql", false); err != nil || !strings.Contains(strings.Join(rYb, "|"), "-e|PGSSLMODE=verify-ca|-e|PGSSLROOTCERT=/home/yugabyte/certs/ca.crt|yb_node1") || !strings.Contains(strings.Join(rYb, " "), "/home/yugabyte/bin/ysqlsh -h yb-node1 -p 5433 -U yugabyte -d labdb") {
		t.Fatalf("yugabyte restore mismatch: %v %v", rYb, err)
	}

	mgArgs, _, _, err := BuildBackupCmd(mustEnv(t, "mongo"), "mongo1", "app", "", false)
	if err != nil || !strings.Contains(strings.Join(mgArgs, " "), "--tlsCertificateKeyFile") || !strings.Contains(strings.Join(mgArgs, " "), "--db app") {
		t.Fatalf("mongo backup mismatch: %v %v", mgArgs, err)
	}
	mgPlain, _, _, err := BuildBackupCmd(catalog.Environment{ID: "m", Engine: "mongodb"}, "m1", "", "", false)
	if err != nil || strings.Contains(strings.Join(mgPlain, " "), "--tlsCertificateKeyFile") {
		t.Fatalf("non-TLS mongo should omit TLS flags: %v %v", mgPlain, err)
	}
	if rMgTLS, err := BuildRestoreCmd(mustEnv(t, "mongo"), "mongo1", "", "", "m.archive", false); err != nil || !strings.Contains(strings.Join(rMgTLS, " "), "--tlsCertificateKeyFile") || !strings.Contains(strings.Join(rMgTLS, " "), "--archive --drop") {
		t.Fatalf("mongo TLS restore mismatch: %v %v", rMgTLS, err)
	}
	if rMgPlain, err := BuildRestoreCmd(catalog.Environment{Engine: "mongodb"}, "m1", "", "", "m.archive", false); err != nil || strings.Contains(strings.Join(rMgPlain, " "), "--tlsCertificateKeyFile") || !strings.Contains(strings.Join(rMgPlain, " "), "--archive --drop") {
		t.Fatalf("mongo plain restore mismatch: %v %v", rMgPlain, err)
	}
	if _, err := BuildRestoreCmd(mustEnv(t, "mongo"), "mongo1", "", "", "bad.sql", false); err == nil {
		t.Fatalf("expected mongo .sql restore guard")
	}
}
