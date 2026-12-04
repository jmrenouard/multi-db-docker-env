package catalog

import (
	"fmt"
	"strconv"
	"strings"
)

// ClientCmdOptions configures engine client command and DSN resolution.
type ClientCmdOptions struct {
	Engine, EnvID, Container, ExecCtr, Host, DefaultDB, Password, CACert, WorkDir string
	HostPort, InternalPort                                                        int
	TLS, IsPod, Batch, Header, Commands                                           bool
}

// ClientCmdResult holds docker exec args and human-facing CLI/DSN hints.
type ClientCmdResult struct {
	Binary, DockerExecCmd, HostCLICmd, DSNURI, CACert string
	ExecEnv, ExecArgs                                 []string
}

func clientFamily(engine, envID string) string {
	eng, id := normEngine(engine), strings.ToLower(strings.TrimSpace(envID))
	switch {
	case id == "cockroach" || eng == "cockroachdb":
		return "cockroachdb"
	case id == "yugabyte" || eng == "yugabytedb":
		return "yugabytedb"
	case id == "mongo" || id == "mongo8" || eng == "mongodb":
		return "mongodb"
	case eng == "postgres" || strings.HasPrefix(id, "pg") || strings.HasPrefix(id, "postgres") ||
		id == "patroni" || id == "bucardo" || id == "citus" || id == "yt-cluster":
		return "postgres"
	case eng == "mariadb":
		return "mariadb"
	default:
		return "mysql"
	}
}

// ResolveEnginePort returns the default internal TCP port for an engine or environment ID.
func ResolveEnginePort(engine, envID string) int {
	if strings.EqualFold(strings.TrimSpace(envID), "pgpool") {
		return 9999
	}
	return map[string]int{"cockroachdb": 26257, "yugabytedb": 5433, "mongodb": 27017, "postgres": 5432, "mariadb": 3306, "mysql": 3306}[clientFamily(engine, envID)]
}

// ResolveCACert returns the primary CA certificate path configured for an environment.
func ResolveCACert(env Environment) string {
	if len(env.RequiredCerts) > 0 {
		return env.RequiredCerts[0]
	}
	return ""
}

// BuildClientCommand resolves docker exec args, host CLI, and DSN strings for a target.
func BuildClientCommand(opts ClientCmdOptions) ClientCmdResult {
	fam, id := clientFamily(opts.Engine, opts.EnvID), strings.ToLower(strings.TrimSpace(opts.EnvID))
	ctr, execCtr, host := opts.Container, opts.ExecCtr, opts.Host
	lowCtr := strings.ToLower(ctr)
	isPgPool := strings.EqualFold(ctr, "pgpool") || strings.HasSuffix(lowCtr, "-pgpool-1") || (id == "pgpool" && ctr == "")
	if execCtr == "" {
		execCtr = ctr
	}
	if host == "" {
		host = "127.0.0.1"
	}
	intPort := opts.InternalPort
	if intPort <= 0 {
		intPort = ResolveEnginePort(opts.Engine, opts.EnvID)
		if fam == "postgres" && (!isPgPool || (opts.IsPod && strings.Contains(lowCtr, "pg_node"))) {
			intPort = 5432
		}
	}
	var res ClientCmdResult
	if opts.TLS {
		res.CACert = opts.CACert
	}
	pgFmt := []string{"-At", "-F", "\t"}
	if opts.Header {
		pgFmt = []string{"-A", "-F", "\t", "-P", "footer=off"}
	}
	var cmdArgs []string
	switch fam {
	case "cockroachdb":
		if ctr == "" {
			ctr = "crdb_node1"
			if execCtr == "" {
				execCtr = ctr
			}
		}
		res.Binary = "/cockroach/cockroach"
		cmdArgs = []string{res.Binary, "sql", "--insecure", "--host=" + ctr + ":" + strconv.Itoa(intPort)}
		if opts.Batch {
			cmdArgs = append(cmdArgs, "--format=tsv")
		}
		if opts.DefaultDB != "" {
			cmdArgs = append(cmdArgs, "-d", opts.DefaultDB)
		}
		if opts.HostPort > 0 {
			res.HostCLICmd = fmt.Sprintf("cockroach sql --insecure --host=%s:%d", host, opts.HostPort)
			res.DSNURI = fmt.Sprintf("postgresql://root@%s:%d/defaultdb?sslmode=disable", host, opts.HostPort)
		}
		res.DockerExecCmd = fmt.Sprintf("docker exec -it %s %s sql --insecure --host=%s:%d", execCtr, res.Binary, ctr, intPort)

	case "yugabytedb":
		if ctr == "" {
			ctr = "yb_node1"
			if execCtr == "" {
				execCtr = ctr
			}
		}
		ybHost := strings.ReplaceAll(ctr, "_", "-")
		res.Binary = "/home/yugabyte/bin/ysqlsh"
		cmdArgs = []string{res.Binary, "-h", ybHost, "-p", strconv.Itoa(intPort), "-U", "yugabyte"}
		db := opts.DefaultDB
		if !opts.Batch && db == "" {
			db = "labdb"
		}
		if db != "" {
			cmdArgs = append(cmdArgs, "-d", db)
		}
		if opts.Batch {
			cmdArgs = append(cmdArgs, pgFmt...)
		}
		if opts.HostPort > 0 {
			res.HostCLICmd = fmt.Sprintf("psql -h %s -p %d -U yugabyte -d labdb", host, opts.HostPort)
			res.DSNURI = fmt.Sprintf("postgresql://yugabyte@%s:%d/labdb", host, opts.HostPort)
		}
		res.DockerExecCmd = fmt.Sprintf("docker exec -it %s %s -h %s -p %d -U yugabyte -d labdb", execCtr, res.Binary, ybHost, intPort)
	case "mongodb":
		const flags = "--tlsAllowInvalidCertificates --tlsCertificateKeyFile /etc/ssl/mongo/mongodb.pem"
		res.Binary = "mongosh"
		cmdArgs = append([]string{res.Binary, "--tls"}, strings.Split(flags, " ")...)
		if opts.Batch {
			cmdArgs = append(cmdArgs, "--quiet")
			if opts.DefaultDB != "" {
				cmdArgs = append(cmdArgs, opts.DefaultDB)
			}
		}
		if opts.HostPort > 0 {
			res.DSNURI = fmt.Sprintf("mongodb://%s:%d/?tls=true&tlsCAFile=%s", host, opts.HostPort, opts.CACert)
			if opts.IsPod {
				res.DSNURI += "&directConnection=true"
			}
			res.HostCLICmd = fmt.Sprintf(`mongosh "%s&tlsAllowInvalidCertificates=true"`, res.DSNURI)
		}
		if opts.IsPod {
			res.DockerExecCmd = fmt.Sprintf("docker exec -it %s mongosh --tls %s", ctr, flags)
		} else {
			res.DockerExecCmd = fmt.Sprintf(`docker exec -it %s mongosh "mongodb://%s:%d/?tls=true" %s`, execCtr, ctr, intPort, flags)
		}
	case "postgres":
		res.Binary, res.ExecEnv = "psql", []string{"PGPASSWORD=" + opts.Password}
		if isPgPool {
			if execCtr == "" {
				execCtr = "pgpool"
			}
			cmdArgs = []string{res.Binary, "-h", "127.0.0.1", "-p", "9999", "-U", "postgres"}
		} else {
			cmdArgs = []string{res.Binary, "-U", "postgres"}
		}
		if opts.DefaultDB != "" && (!isPgPool || opts.Batch) {
			cmdArgs = append(cmdArgs, "-d", opts.DefaultDB)
		}
		if opts.Batch {
			cmdArgs = append(cmdArgs, pgFmt...)
		}
		db := opts.DefaultDB
		if db == "" {
			db = "postgres"
		}
		if opts.HostPort > 0 {
			pfx, q := `PGPASSWORD="$DB_ROOT_PASSWORD" `, ""
			if opts.TLS && opts.CACert != "" {
				pfx += fmt.Sprintf("PGSSLMODE=verify-ca PGSSLROOTCERT=%s ", opts.CACert)
				q = "?sslmode=verify-ca&sslrootcert=" + opts.CACert
			}
			res.HostCLICmd = fmt.Sprintf("%spsql -h %s -p %d -U postgres -d %s", pfx, host, opts.HostPort, db)
			res.DSNURI = fmt.Sprintf("postgresql://postgres:$DB_ROOT_PASSWORD@%s:%d/%s%s", host, opts.HostPort, db, q)
		}
		const pgDex = `docker exec -it -e PGPASSWORD="$DB_ROOT_PASSWORD" `
		if opts.IsPod {
			res.DockerExecCmd = fmt.Sprintf("%s%s psql -U postgres -d %s", pgDex, ctr, db)
		} else if isPgPool {
			res.DockerExecCmd = fmt.Sprintf("%s%s psql -h 127.0.0.1 -p 9999 -U postgres", pgDex, execCtr)
		} else {
			res.DockerExecCmd = fmt.Sprintf("%s%s psql -h %s -p %d -U postgres -d %s", pgDex, execCtr, ctr, intPort, db)
		}
	default:
		res.Binary, res.ExecEnv = "mysql", []string{"MYSQL_PWD=" + opts.Password}
		if fam == "mariadb" {
			res.Binary = "mariadb"
		}
		if opts.Batch {
			cmdArgs = []string{res.Binary, "--batch", "-uroot", "--connect-timeout=5"}
			if opts.Commands && strings.EqualFold(strings.TrimSpace(opts.Engine), "mysql") {
				cmdArgs = append(cmdArgs, "--commands")
			}
			if opts.DefaultDB != "" {
				cmdArgs = append(cmdArgs, "-D", opts.DefaultDB)
			}
		} else {
			cmdArgs = []string{"sh", "-c", "if command -v mariadb >/dev/null 2>&1; then exec mariadb -uroot; else exec mysql -uroot; fi"}
		}
		if opts.HostPort > 0 {
			res.HostCLICmd = fmt.Sprintf(`%s -h %s -P %d -u root -p"$DB_ROOT_PASSWORD"`, res.Binary, host, opts.HostPort)
			if opts.TLS && opts.CACert != "" {
				res.HostCLICmd += " --ssl-ca=" + opts.CACert
			}
			res.DSNURI = fmt.Sprintf("%s://root:$DB_ROOT_PASSWORD@%s:%d/", res.Binary, host, opts.HostPort)
		}
		const myDex = `docker exec -it -e MYSQL_PWD="$DB_ROOT_PASSWORD" `
		if opts.IsPod {
			res.DockerExecCmd = fmt.Sprintf("%s%s %s -uroot", myDex, ctr, res.Binary)
		} else {
			res.DockerExecCmd = fmt.Sprintf("%s%s %s -h %s -P %d -uroot", myDex, execCtr, res.Binary, ctr, intPort)
		}
	}

	res.ExecArgs = []string{"exec", "-i"}
	if opts.WorkDir != "" {
		res.ExecArgs = append(res.ExecArgs, "-w", opts.WorkDir)
	}
	for _, e := range res.ExecEnv {
		res.ExecArgs = append(res.ExecArgs, "-e", e)
	}
	res.ExecArgs = append(append(res.ExecArgs, execCtr), cmdArgs...)
	return res
}
