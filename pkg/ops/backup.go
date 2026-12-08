package ops

import (
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
)

// StreamRunner streams stdin/stdout directly for backup and restore pipelines.
type StreamRunner func(ctx context.Context, stdin io.Reader, stdout io.Writer, name string, args ...string) (stderr []byte, exitCode int, err error)

var validDBNameRe = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_-]{0,63}$`)

// NeedMariaFallback reports whether a MariaDB container lacked mariadb/mariadb-dump and needs mysql/mysqldump.
func NeedMariaFallback(engine string, code int, se []byte) bool {
	return strings.EqualFold(engine, "mariadb") && (code == 126 || code == 127 || strings.Contains(strings.ToLower(string(se)), "not found"))
}

// BuildBackupCmd constructs docker exec arguments, optional stdin SQL, and optional header note for an engine backup.
func BuildBackupCmd(env catalog.Environment, ctr, db, password string, fallback bool) (args []string, stdin []byte, note string, err error) {
	db = strings.TrimSpace(db)
	if db != "" && !validDBNameRe.MatchString(db) {
		return nil, nil, "", errors.New("invalid database name")
	}
	eng := strings.ToLower(strings.TrimSpace(env.Engine))
	switch eng {
	case "mysql", "percona", "mariadb":
		bin := "mysqldump"
		if eng == "mariadb" && !fallback {
			bin = "mariadb-dump"
		}
		a := []string{"exec", "-e", "MYSQL_PWD=" + password, ctr, bin, "-uroot", "--single-transaction", "--routines", "--triggers"}
		if eng != "mariadb" {
			a = append(a, "--set-gtid-purged=OFF")
		}
		if db != "" {
			return append(a, "--databases", db), nil, "", nil
		}
		return append(a, "--all-databases"), nil, "", nil
	case "postgres", "postgresql":
		if db != "" {
			return []string{"exec", "-e", "PGPASSWORD=" + password, ctr, "pg_dump", "-U", "postgres", "-d", db}, nil, "", nil
		}
		return []string{"exec", "-e", "PGPASSWORD=" + password, ctr, "pg_dumpall", "-U", "postgres"}, nil, "", nil
	case "mongodb":
		a := []string{"exec", ctr, "mongodump"}
		if env.TLSDir != "" {
			a = append(a, "--tls", "--tlsAllowInvalidCertificates", "--tlsCertificateKeyFile", "/etc/ssl/mongo/mongodb.pem")
		}
		a = append(a, "--archive")
		if db != "" {
			a = append(a, "--db", db)
		}
		return a, nil, "", nil
	case "yugabytedb":
		target := db
		if target == "" {
			target = env.DefaultDB
		}
		if target == "" {
			target = "labdb"
		}
		a := []string{"exec"}
		if env.TLSDir != "" {
			a = append(a, "-e", "PGSSLMODE=verify-ca", "-e", "PGSSLROOTCERT=/home/yugabyte/certs/ca.crt")
		}
		return append(a, ctr, "/home/yugabyte/bin/ysql_dump", "-h", strings.ReplaceAll(ctr, "_", "-"), "-p", "5433", "-U", "yugabyte", "-d", target), nil, "", nil
	case "cockroachdb":
		sql := "SHOW CREATE ALL TABLES;\n"
		if db != "" {
			sql = fmt.Sprintf("USE \"%s\";\nSHOW CREATE ALL TABLES;\n", db)
		}
		return []string{"exec", "-i", ctr, "/cockroach/cockroach", "sql", "--certs-dir=/cockroach/certs", "--host=" + ctr + ":26257", "--format=raw"},
			[]byte(sql),
			"-- CockroachDB SQL schema export; full cluster dump requires BACKUP INTO 'nodelocal://1/...'",
			nil
	default:
		return nil, nil, "", fmt.Errorf("backup unsupported for engine %q", env.Engine)
	}
}

// BuildRestoreCmd constructs docker exec arguments for restoring a backup file into env's container.
func BuildRestoreCmd(env catalog.Environment, ctr, db, password, filename string, fallback bool) ([]string, error) {
	db = strings.TrimSpace(db)
	if db != "" && !validDBNameRe.MatchString(db) {
		return nil, errors.New("invalid database name")
	}
	eng := strings.ToLower(strings.TrimSpace(env.Engine))
	lowFile := strings.ToLower(strings.TrimSpace(filename))
	isArchive := strings.HasSuffix(lowFile, ".archive")
	isSQL := lowFile == "" || strings.HasSuffix(lowFile, ".sql") || strings.HasSuffix(lowFile, ".sql.gz")

	if lowFile != "" && (eng == "mongodb") != isArchive {
		return nil, errors.New("backup archive format does not match target engine")
	}

	switch eng {
	case "mysql", "percona", "mariadb":
		bin := "mysql"
		if eng == "mariadb" && !fallback {
			bin = "mariadb"
		}
		a := []string{"exec", "-i", "-e", "MYSQL_PWD=" + password, ctr, bin, "-uroot"}
		if db != "" {
			return append(a, db), nil
		}
		return a, nil
	case "postgres", "postgresql":
		a := []string{"exec", "-i", "-e", "PGPASSWORD=" + password, ctr, "psql", "-U", "postgres", "-v", "ON_ERROR_STOP=1"}
		if db != "" {
			return append(a, "-d", db), nil
		}
		return a, nil
	case "mongodb":
		a := []string{"exec", "-i", ctr, "mongorestore"}
		if env.TLSDir != "" {
			a = append(a, "--tls", "--tlsAllowInvalidCertificates", "--tlsCertificateKeyFile", "/etc/ssl/mongo/mongodb.pem")
		}
		return append(a, "--archive", "--drop"), nil
	case "yugabytedb":
		target := db
		if target == "" {
			target = env.DefaultDB
		}
		if target == "" {
			target = "labdb"
		}
		a := []string{"exec", "-i"}
		if env.TLSDir != "" {
			a = append(a, "-e", "PGSSLMODE=verify-ca", "-e", "PGSSLROOTCERT=/home/yugabyte/certs/ca.crt")
		}
		return append(a, ctr, "/home/yugabyte/bin/ysqlsh", "-h", strings.ReplaceAll(ctr, "_", "-"), "-p", "5433", "-U", "yugabyte", "-d", target), nil
	case "cockroachdb":
		if !isSQL {
			return nil, errors.New("cockroachdb restore only supports .sql or .sql.gz schema dumps")
		}
		a := []string{"exec", "-i", ctr, "/cockroach/cockroach", "sql", "--certs-dir=/cockroach/certs", "--host=" + ctr + ":26257"}
		if db != "" {
			a = append(a, "-d", db)
		}
		return a, nil
	default:
		return nil, fmt.Errorf("restore unsupported for engine %q", env.Engine)
	}
}
