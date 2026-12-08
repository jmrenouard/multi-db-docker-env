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
	TLS, InsecureTLS, IsPod, Batch, Header, Commands                              bool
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

func mysqlTLSFlags(fam, ca string) []string {
	if fam == "mariadb" {
		if ca != "" {
			return []string{"--ssl", "--ssl-verify-server-cert", "--ssl-ca=" + ca}
		}
		return []string{"--ssl"}
	}
	if ca != "" {
		return []string{"--ssl-mode=VERIFY_CA", "--ssl-ca=" + ca}
	}
	return []string{"--ssl-mode=REQUIRED"}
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
		cmdArgs = []string{res.Binary, "sql", "--certs-dir=/cockroach/certs", "--host=" + ctr + ":" + strconv.Itoa(intPort)}
		if opts.Batch {
			cmdArgs = append(cmdArgs, "--format=tsv")
		}
		db := opts.DefaultDB
		if db == "" {
			db = "defaultdb"
		}
		if opts.DefaultDB != "" {
			cmdArgs = append(cmdArgs, "-d", opts.DefaultDB)
		}
		if opts.HostPort > 0 {
			res.HostCLICmd = fmt.Sprintf("cockroach sql --certs-dir=ssl/cockroach --host=%s:%d -d %s", host, opts.HostPort, db)
			res.DSNURI = fmt.Sprintf("postgresql://root@%s:%d/%s?sslmode=verify-ca&sslrootcert=ssl/cockroach/ca.crt&sslcert=ssl/cockroach/client.root.crt&sslkey=ssl/cockroach/client.root.key", host, opts.HostPort, db)
		}
		res.DockerExecCmd = fmt.Sprintf("docker exec -it %s %s sql --certs-dir=/cockroach/certs --host=%s:%d -d %s", execCtr, res.Binary, ctr, intPort, db)

	case "yugabytedb":
		if ctr == "" {
			ctr = "yb_node1"
			if execCtr == "" {
				execCtr = ctr
			}
		}
		ybHost := ctr
		if strings.HasPrefix(ctr, "yb_") {
			ybHost = strings.ReplaceAll(ctr, "_", "-")
		}
		res.Binary = "/home/yugabyte/bin/ysqlsh"
		cmdArgs = []string{res.Binary, "-h", ybHost, "-p", strconv.Itoa(intPort), "-U", "yugabyte"}
		db := opts.DefaultDB
		if db == "" {
			db = "labdb"
		}
		cmdArgs = append(cmdArgs, "-d", db)
		if opts.Batch {
			cmdArgs = append(cmdArgs, pgFmt...)
		}
		if opts.TLS {
			if opts.CACert != "" {
				res.ExecEnv = []string{"PGSSLMODE=verify-ca", "PGSSLROOTCERT=/home/yugabyte/certs/ca.crt"}
			} else {
				res.ExecEnv = []string{"PGSSLMODE=require"}
			}
		}
		if opts.HostPort > 0 {
			pfx, q := "", ""
			if opts.TLS {
				if opts.CACert != "" {
					pfx = fmt.Sprintf("PGSSLMODE=verify-ca PGSSLROOTCERT=%s ", opts.CACert)
					q = "?sslmode=verify-ca&sslrootcert=" + opts.CACert
				} else {
					pfx = "PGSSLMODE=require "
					q = "?sslmode=require"
				}
			}
			res.HostCLICmd = fmt.Sprintf("%spsql -h %s -p %d -U yugabyte -d %s", pfx, host, opts.HostPort, db)
			res.DSNURI = fmt.Sprintf("postgresql://yugabyte@%s:%d/%s%s", host, opts.HostPort, db, q)
		}
		ybDex := "docker exec -it "
		for _, e := range res.ExecEnv {
			ybDex += "-e " + e + " "
		}
		res.DockerExecCmd = fmt.Sprintf("%s%s %s -h %s -p %d -U yugabyte -d %s", ybDex, execCtr, res.Binary, ybHost, intPort, db)
	case "mongodb":
		tlsFlags := "--tlsCertificateKeyFile /etc/ssl/mongo/mongodb.pem"
		if opts.TLS && opts.CACert != "" {
			tlsFlags = "--tlsCAFile /etc/ssl/mongo/ca.pem --tlsCertificateKeyFile /etc/ssl/mongo/mongodb.pem"
		} else if opts.InsecureTLS {
			tlsFlags = "--tlsAllowInvalidCertificates --tlsCertificateKeyFile /etc/ssl/mongo/mongodb.pem"
		}
		res.Binary = "mongosh"
		podURI := ""
		if opts.DefaultDB != "" {
			podURI = fmt.Sprintf("mongodb://127.0.0.1:%d/%s?tls=true&directConnection=true", intPort, opts.DefaultDB)
		}
		if !opts.IsPod && ctr != "" && ctr != execCtr {
			uri := fmt.Sprintf("mongodb://%s:%d/%s?tls=true", ctr, intPort, opts.DefaultDB)
			cmdArgs = append([]string{res.Binary, uri}, strings.Split(tlsFlags, " ")...)
		} else if podURI != "" {
			cmdArgs = append([]string{res.Binary, podURI}, strings.Split(tlsFlags, " ")...)
		} else {
			cmdArgs = append([]string{res.Binary, "--tls"}, strings.Split(tlsFlags, " ")...)
		}
		if opts.Batch {
			cmdArgs = append(cmdArgs, "--quiet")
		}
		if opts.HostPort > 0 {
			res.DSNURI = fmt.Sprintf("mongodb://%s:%d/%s?tls=true", host, opts.HostPort, opts.DefaultDB)
			if opts.TLS && opts.CACert != "" {
				res.DSNURI += "&tlsCAFile=" + opts.CACert
			}
			if opts.IsPod {
				res.DSNURI += "&directConnection=true"
			}
			if opts.InsecureTLS && (!opts.TLS || opts.CACert == "") {
				res.DSNURI += "&tlsAllowInvalidCertificates=true"
			}
			res.HostCLICmd = fmt.Sprintf(`mongosh "%s"`, res.DSNURI)
		}
		if opts.IsPod && podURI != "" {
			res.DockerExecCmd = fmt.Sprintf(`docker exec -it %s mongosh "%s" %s`, ctr, podURI, tlsFlags)
		} else if opts.IsPod {
			res.DockerExecCmd = fmt.Sprintf("docker exec -it %s mongosh --tls %s", ctr, tlsFlags)
		} else {
			res.DockerExecCmd = fmt.Sprintf(`docker exec -it %s mongosh "mongodb://%s:%d/%s?tls=true" %s`, execCtr, ctr, intPort, opts.DefaultDB, tlsFlags)
		}
	case "postgres":
		res.Binary, res.ExecEnv = "psql", []string{"PGPASSWORD=" + opts.Password}
		if isPgPool {
			if execCtr == "" {
				execCtr = "pgpool"
			}
			cmdArgs = []string{res.Binary, "-h", "127.0.0.1", "-p", "9999", "-U", "postgres"}
		} else if !opts.IsPod && ctr != "" && ctr != execCtr {
			cmdArgs = []string{res.Binary, "-h", ctr, "-p", strconv.Itoa(intPort), "-U", "postgres"}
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
		// Pod exec uses Unix socket; TLS applies to routed TCP/host CLI.
		var routedTLS []string
		if !opts.IsPod && ctr != "" && ctr != execCtr && opts.TLS {
			routedTLS = mysqlTLSFlags(fam, "")
			if opts.CACert != "" {
				routedTLS = mysqlTLSFlags(fam, "/etc/mysql/ssl/ca-cert.pem")
			}
		}
		if opts.Batch {
			cmdArgs = []string{res.Binary, "--batch", "-uroot", "--connect-timeout=5"}
			if !opts.IsPod && ctr != "" && ctr != execCtr {
				cmdArgs = append(cmdArgs, "-h", ctr, "-P", strconv.Itoa(intPort))
			}
			if opts.Commands && strings.EqualFold(strings.TrimSpace(opts.Engine), "mysql") {
				cmdArgs = append(cmdArgs, "--commands")
			}
			if opts.DefaultDB != "" {
				cmdArgs = append(cmdArgs, "-D", opts.DefaultDB)
			}
			cmdArgs = append(cmdArgs, routedTLS...)
		} else {
			extraArgs := []string{"-uroot"}
			if !opts.IsPod && ctr != "" && ctr != execCtr {
				extraArgs = append(extraArgs, "-h", ctr, "-P", strconv.Itoa(intPort))
			}
			if opts.DefaultDB != "" {
				extraArgs = append(extraArgs, "-D", opts.DefaultDB)
			}
			extraArgs = append(extraArgs, routedTLS...)
			if len(extraArgs) == 1 {
				cmdArgs = []string{"sh", "-c", "if command -v mariadb >/dev/null 2>&1; then exec mariadb -uroot; else exec mysql -uroot; fi"}
			} else {
				cmdArgs = append([]string{"sh", "-c", `if command -v mariadb >/dev/null 2>&1; then exec mariadb "$@"; else exec mysql "$@"; fi`, "_"}, extraArgs...)
			}
		}
		dbFlag := ""
		if opts.DefaultDB != "" {
			dbFlag = " -D " + opts.DefaultDB
		}
		if opts.HostPort > 0 {
			res.HostCLICmd = fmt.Sprintf(`%s -h %s -P %d -u root -p"$DB_ROOT_PASSWORD"%s`, res.Binary, host, opts.HostPort, dbFlag)
			res.DSNURI = fmt.Sprintf("%s://root:$DB_ROOT_PASSWORD@%s:%d/%s", res.Binary, host, opts.HostPort, opts.DefaultDB)
			if opts.TLS {
				res.HostCLICmd += " " + strings.Join(mysqlTLSFlags(fam, opts.CACert), " ")
				if opts.CACert != "" {
					res.DSNURI += "?ssl-ca=" + opts.CACert + "&ssl-mode=VERIFY_CA"
				} else {
					res.DSNURI += "?ssl-mode=REQUIRED"
				}
			}
		}
		const myDex = `docker exec -it -e MYSQL_PWD="$DB_ROOT_PASSWORD" `
		if opts.IsPod {
			res.DockerExecCmd = fmt.Sprintf("%s%s %s -uroot%s", myDex, ctr, res.Binary, dbFlag)
		} else {
			res.DockerExecCmd = fmt.Sprintf("%s%s %s -h %s -P %d -uroot%s%s", myDex, execCtr, res.Binary, ctr, intPort, dbFlag, strings.TrimRight(" "+strings.Join(routedTLS, " "), " "))
		}
	}

	execFlag := "-i"
	if !opts.Batch {
		execFlag = "-it"
	}
	res.ExecArgs = []string{"exec", execFlag}
	if opts.WorkDir != "" {
		res.ExecArgs = append(res.ExecArgs, "-w", opts.WorkDir)
	}
	for _, e := range res.ExecEnv {
		res.ExecArgs = append(res.ExecArgs, "-e", e)
	}
	res.ExecArgs = append(append(res.ExecArgs, execCtr), cmdArgs...)
	return res
}
