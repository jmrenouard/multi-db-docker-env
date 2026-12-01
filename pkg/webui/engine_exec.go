package webui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
	"github.com/jmrenouard/multi-db-docker-env/pkg/docker"
)

const (
	catDockerPSFormat = "{{.Names}}\t{{.Image}}\t{{.State}}\t{{.Status}}\t{{.Ports}}\t{{.Labels}}"
	catMaxRawOutput   = 256 << 10
	mongoTLSKeyPath   = "/etc/ssl/mongo/mongodb.pem"
)

var (
	validSolDBName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	validSolUUID   = regexp.MustCompile(`^[0-9a-fA-F-]{36}$`)
)

type catContainer struct {
	Name, Image, State, Status, Ports string
	Service, Project, ConfigFiles     string
	Kind                              string
}

// SolutionNode describes one container belonging to a catalog solution.
type SolutionNode struct {
	Container     string            `json:"container"`
	Service       string            `json:"service"`
	Kind          string            `json:"kind"`
	State         string            `json:"state"`
	Status        string            `json:"status"`
	Ports         string            `json:"ports"`
	Reachable     bool              `json:"reachable"`
	Role          string            `json:"role"`
	EngineVersion string            `json:"engine_version"`
	ReadOnly      bool              `json:"read_only"`
	Databases     []string          `json:"databases"`
	Extra         map[string]string `json:"extra"`
	Error         string            `json:"error"`
}

// SolutionQueryResp is the structured response for POST /api/solution/{env}/query.
type SolutionQueryResp struct {
	OK        bool       `json:"ok"`
	Container string     `json:"container"`
	Engine    string     `json:"engine"`
	Columns   []string   `json:"columns"`
	Rows      [][]string `json:"rows"`
	RowCount  int        `json:"row_count"`
	Truncated bool       `json:"truncated"`
	ElapsedMS int64      `json:"elapsed_ms"`
	RawOutput string     `json:"raw_output"`
	Error     string     `json:"error"`
}

// SolutionSession represents an active database session or operation.
type SolutionSession struct {
	ID      string `json:"id"`
	User    string `json:"user"`
	Host    string `json:"host"`
	DB      string `json:"db"`
	Command string `json:"command"`
	TimeSec int64  `json:"time_sec"`
	State   string `json:"state"`
	Info    string `json:"info"`
}

// SolutionDB describes a database schema and its approximate size.
type SolutionDB struct {
	Name   string  `json:"name"`
	SizeMB float64 `json:"size_mb"`
	Tables int64   `json:"tables"`
}

// SolutionUser represents a database account or role.
type SolutionUser struct {
	Name string `json:"name"`
	Role string `json:"role"`
}

// SolutionAdminResp aggregates live administrative telemetry for a solution.
type SolutionAdminResp struct {
	Env          string            `json:"env"`
	Engine       string            `json:"engine"`
	Container    string            `json:"container"`
	SupportsKill bool              `json:"supports_kill"`
	Sessions     []SolutionSession `json:"sessions"`
	Databases    []SolutionDB      `json:"databases"`
	Users        []SolutionUser    `json:"users"`
	Replication  map[string]string `json:"replication"`
	Error        string            `json:"error"`
}

// SolutionDataset describes one test_db dataset compatible with a solution.
type SolutionDataset struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Schema      string `json:"schema"`
	Description string `json:"description"`
	Available   bool   `json:"available"`
	Installed   bool   `json:"installed"`
}

type solDatasetSpec struct {
	id, name, schema, desc, family, dir string
	files, dumps                        []string
	commands, stdinOnly                 bool
}

var solDatasets = []solDatasetSpec{
	{id: "sakila", name: "Sakila", schema: "sakila", desc: "DVD rental schema (16 InnoDB tables, fast)", family: "mysql", dir: "sakila", files: []string{"sakila-mv-schema.sql", "sakila-mv-data.sql"}, commands: true},
	{id: "employees", name: "Employees", schema: "employees", desc: "HR sample DB (300k employees, 2.8M salaries)", family: "mysql", dir: "employees", files: []string{"employees.sql"}, commands: true},
	{id: "employees_partitioned", name: "Employees (Partitioned)", schema: "employees", desc: "Partitioned salaries & titles HR schema", family: "mysql", dir: "employees", files: []string{"employees_partitioned.sql"}, commands: true},
	{id: "employees_objects", name: "Employees Objects", schema: "employees", desc: "Stored functions, views & procedures add-on", family: "mysql", dir: "employees", files: []string{"objects.sql"}, stdinOnly: true},
	{id: "pg_employees", name: "Employees (PostgreSQL)", schema: "employees", desc: "PostgreSQL port of the HR sample database", family: "postgres", dir: "postgresql", files: []string{"employees.sql"}, dumps: []string{"load_departments.dump", "load_employees.dump", "load_dept_emp.dump", "load_dept_manager.dump", "load_titles.dump", "load_salaries1.dump", "load_salaries2.dump", "load_salaries3.dump"}},
	{id: "sirene", name: "SIRENE (PostgreSQL)", schema: "sirene", desc: "Synthetic French business registry 3NF dataset", family: "postgres", dir: "sirene", files: []string{"load_sirene.sql"}},
}

func engineFamily(engine string) string {
	switch strings.ToLower(engine) {
	case "mysql", "mariadb", "percona":
		return "mysql"
	case "postgres":
		return "postgres"
	default:
		return strings.ToLower(engine)
	}
}

func engineSupportsKill(engine string) bool {
	f := engineFamily(engine)
	return f == "mysql" || f == "postgres" || f == "yugabytedb"
}

func envSupportsGRAdmin(id string) bool { return id == "innodb" || id == "innodb97" }

func envSupportsSwitchover(id string) bool {
	return id == "innodb" || id == "innodb97" || id == "patroni" || id == "mongo" || id == "mongo8"
}

func isDockerLabelKey(k string) bool {
	for i := 0; i < len(k); i++ {
		c := k[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '.' || c == '_' || c == '-' || c == '/') {
			return false
		}
	}
	return len(k) > 0
}

func parseDockerLabels(raw string) map[string]string {
	m := make(map[string]string)
	var cur string
	for _, tok := range strings.Split(raw, ",") {
		if k, v, ok := strings.Cut(tok, "="); ok && isDockerLabelKey(k) {
			m[k], cur = v, k
		} else if cur != "" {
			m[cur] += "," + tok
		}
	}
	return m
}

func classifyContainerKind(service, name string) string {
	s, n := strings.ToLower(service), strings.ToLower(name)
	if s == "pgpool" || n == "pgpool" || strings.HasPrefix(s, "haproxy") || strings.HasPrefix(n, "haproxy") || strings.HasPrefix(s, "traefik") || strings.HasPrefix(n, "traefik") {
		return "proxy"
	}
	if strings.HasPrefix(s, "etcd") || strings.HasPrefix(n, "etcd") || strings.Contains(s+" "+n, "bucardo_daemon") {
		return "infra"
	}
	return "node"
}

func isQueryableContainer(c catContainer) bool {
	return c.Kind == "node" || strings.EqualFold(c.Service, "pgpool") || strings.EqualFold(c.Name, "pgpool")
}

func hasComposeFile(configFiles, target string) bool {
	for _, f := range strings.Split(configFiles, ",") {
		if p := strings.ReplaceAll(strings.TrimSpace(f), "\\", "/"); p != "" && path.Base(p) == target {
			return true
		}
	}
	return false
}

func (s *Server) listDockerContainers(ctx context.Context) ([]catContainer, error) {
	out, se, code, err := s.cfg.Runner.Run(ctx, nil, "docker", "ps", "-a", "--format", catDockerPSFormat)
	if err != nil || code != 0 {
		return nil, errors.New(s.redact(errMsg(se, err)))
	}
	var list []catContainer
	for _, line := range splitNonEmptyLines(string(out)) {
		p := strings.SplitN(line, "\t", 6)
		if len(p) < 5 {
			continue
		}
		var lbls map[string]string
		if len(p) == 6 {
			lbls = parseDockerLabels(p[5])
		}
		svc := lbls["com.docker.compose.service"]
		list = append(list, catContainer{
			Name: p[0], Image: p[1], State: p[2], Status: p[3], Ports: p[4],
			Service: svc, Project: lbls["com.docker.compose.project"],
			ConfigFiles: lbls["com.docker.compose.project.config_files"],
			Kind:        classifyContainerKind(svc, p[0]),
		})
	}
	return list, nil
}

func matchEnvContainers(env catalog.Environment, all []catContainer) []catContainer {
	proj := docker.ProjectName()
	var out []catContainer
	for _, c := range all {
		matched := false
		if env.Category == catalog.CategoryStandalone {
			ourProj := c.Project == "" || strings.EqualFold(c.Project, proj) || strings.EqualFold(c.Project, "multi-db-docker-env")
			matched = (env.Container != "" && c.Name == env.Container) ||
				(ourProj && strings.EqualFold(c.Service, env.ID) && hasComposeFile(c.ConfigFiles, "docker-compose.yml"))
		} else {
			for _, cf := range env.ComposeFiles {
				if cf != "docker-compose.yml" && hasComposeFile(c.ConfigFiles, cf) {
					matched = true
					break
				}
			}
			if !matched && c.ConfigFiles == "" && env.Container != "" && c.Name == env.Container {
				matched = true
			}
		}
		if matched {
			out = append(out, c)
		}
	}
	rank := map[string]int{"node": 0, "proxy": 1, "infra": 2}
	sort.Slice(out, func(i, j int) bool {
		if rank[out[i].Kind] != rank[out[j].Kind] {
			return rank[out[i].Kind] < rank[out[j].Kind]
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// buildEngineExecArgs returns docker exec args with zero shell and zero semicolons.
func (s *Server) buildEngineExecArgs(engine, container, db string, header, commands bool, workDir string) []string {
	args := []string{"exec", "-i"}
	if workDir != "" {
		args = append(args, "-w", workDir)
	}
	eng := strings.ToLower(engine)
	switch eng {
	case "mysql", "mariadb", "percona":
		bin := "mysql"
		if eng == "mariadb" {
			bin = "mariadb"
		}
		args = append(args, "-e", "MYSQL_PWD="+s.cfg.Password, container, bin, "--batch", "-uroot", "--connect-timeout=5")
		if commands && eng == "mysql" {
			args = append(args, "--commands")
		}
		if db != "" {
			args = append(args, "-D", db)
		}
	case "postgres", "yugabytedb":
		if eng == "postgres" {
			args = append(args, "-e", "PGPASSWORD="+s.cfg.Password, container, "psql", "-U", "postgres")
			if strings.EqualFold(container, "pgpool") {
				args = append(args, "-h", "127.0.0.1", "-p", "9999")
			}
		} else {
			args = append(args, container, "/home/yugabyte/bin/ysqlsh", "-h", strings.ReplaceAll(container, "_", "-"), "-p", "5433", "-U", "yugabyte")
		}
		if db != "" {
			args = append(args, "-d", db)
		}
		if header {
			args = append(args, "-A", "-F", "\t", "-P", "footer=off")
		} else {
			args = append(args, "-At", "-F", "\t")
		}
	case "cockroachdb":
		args = append(args, container, "/cockroach/cockroach", "sql", "--insecure", "--host="+container+":26257", "--format=tsv")
		if db != "" {
			args = append(args, "-d", db)
		}
	case "mongodb":
		args = append(args, container, "mongosh", "--tls", "--tlsAllowInvalidCertificates", "--tlsCertificateKeyFile", mongoTLSKeyPath, "--quiet")
		if db != "" {
			args = append(args, db)
		}
	}
	return args
}

func (s *Server) execEngine(ctx context.Context, engine, container, db, payload string, header, commands bool, workDir string) ([]byte, []byte, int, error) {
	if !strings.HasSuffix(payload, "\n") {
		payload += "\n"
	}
	args := s.buildEngineExecArgs(engine, container, db, header, commands, workDir)
	out, se, code, err := s.cfg.Runner.Run(ctx, []byte(payload), "docker", args...)
	if strings.EqualFold(engine, "mariadb") && (code == 126 || code == 127 || strings.Contains(strings.ToLower(string(se)), "not found")) {
		fb := s.buildEngineExecArgs("mysql", container, db, header, false, workDir)
		return s.cfg.Runner.Run(ctx, []byte(payload), "docker", fb...)
	}
	return out, se, code, err
}

func splitCommaList(raw string) []string {
	out := []string{}
	for _, p := range strings.Split(raw, ",") {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func parseTSVRows(raw string, hasHeader bool, maxRows int) ([]string, [][]string, bool) {
	cols, rows := []string{}, [][]string{}
	lines := splitNonEmptyLines(raw)
	if len(lines) == 0 {
		return cols, rows, false
	}
	start := 0
	if hasHeader {
		cols, start = splitBatchRow(lines[0]), 1
	}
	for _, l := range lines[start:] {
		if maxRows > 0 && len(rows) >= maxRows {
			return cols, rows, true
		}
		rows = append(rows, splitBatchRow(l))
	}
	return cols, rows, false
}

func (s *Server) probeSolutionNode(ctx context.Context, env catalog.Environment, c catContainer) SolutionNode {
	n := SolutionNode{
		Container: c.Name, Service: c.Service, Kind: c.Kind, State: c.State,
		Status: c.Status, Ports: c.Ports, Databases: []string{}, Extra: map[string]string{},
	}
	if c.State != "running" {
		n.Error = "container not running"
		return n
	}
	if !isQueryableContainer(c) {
		n.Reachable, n.Role = true, strings.ToUpper(c.Kind)
		return n
	}
	switch engineFamily(env.Engine) {
	case "mysql":
		s.probeMySQLFamily(ctx, env, &n)
	case "postgres", "yugabytedb":
		s.probePostgresFamily(ctx, env, &n)
	case "cockroachdb":
		s.probeCockroach(ctx, env, &n)
	case "mongodb":
		s.probeMongo(ctx, env, &n)
	default:
		n.Error = "unsupported engine: " + env.Engine
	}
	return n
}

func (s *Server) probeMySQLFamily(ctx context.Context, env catalog.Environment, n *SolutionNode) {
	q := "SELECT @@version, @@read_only, COALESCE((SELECT GROUP_CONCAT(SCHEMA_NAME ORDER BY SCHEMA_NAME SEPARATOR ',') FROM information_schema.SCHEMATA WHERE SCHEMA_NAME NOT IN ('information_schema','mysql','performance_schema','sys')),'');"
	out, se, code, err := s.execEngine(ctx, env.Engine, n.Container, "", q, true, false, "")
	if err != nil || code != 0 {
		n.Error = s.redact(errMsg(se, err))
		return
	}
	_, rows, _ := parseTSVRows(string(out), true, 10)
	if len(rows) == 0 || len(rows[0]) < 3 {
		n.Error = "empty probe result"
		return
	}
	n.Reachable, n.EngineVersion, n.ReadOnly = true, rows[0][0], rows[0][1] == "1"
	n.Databases, n.Role = splitCommaList(rows[0][2]), "STANDALONE"
	if n.ReadOnly {
		n.Role = "READ_ONLY"
	}
	switch {
	case envSupportsGRAdmin(env.ID):
		if o, _, c, e := s.execEngine(ctx, env.Engine, n.Container, "", "SELECT MEMBER_ROLE, MEMBER_STATE FROM performance_schema.replication_group_members WHERE MEMBER_ID=@@server_uuid LIMIT 1;", true, false, ""); e == nil && c == 0 {
			if _, r, _ := parseTSVRows(string(o), true, 2); len(r) > 0 && len(r[0]) >= 2 {
				n.Role, n.Extra["gr_state"] = r[0][0], r[0][1]
			}
		}
	case env.ID == "galera":
		n.Role = "GALERA"
		if o, _, c, e := s.execEngine(ctx, env.Engine, n.Container, "", "SHOW GLOBAL STATUS WHERE Variable_name IN ('wsrep_cluster_size','wsrep_local_state_comment','wsrep_ready');", true, false, ""); e == nil && c == 0 {
			for _, kv := range func() [][]string { _, r, _ := parseTSVRows(string(o), true, 10); return r }() {
				if len(kv) >= 2 {
					n.Extra[kv[0]] = kv[1]
				}
			}
		}
	case env.ID == "repli":
		n.Role = "PRIMARY"
		if o, _, c, e := s.execEngine(ctx, env.Engine, n.Container, "", "SHOW REPLICA STATUS;", true, false, ""); e == nil && c == 0 {
			cols, r, _ := parseTSVRows(string(o), true, 2)
			if len(r) > 0 {
				n.Role = "REPLICA"
				for i, col := range cols {
					if i < len(r[0]) && (strings.Contains(col, "IO_Running") || strings.Contains(col, "SQL_Running") || strings.Contains(col, "Seconds_Behind")) {
						n.Extra[col] = r[0][i]
					}
				}
			}
		}
	}
}

func (s *Server) probePostgresFamily(ctx context.Context, env catalog.Environment, n *SolutionNode) {
	if strings.EqualFold(n.Container, "pgpool") {
		out, se, code, err := s.execEngine(ctx, "postgres", n.Container, "", "SHOW pool_nodes;", true, false, "")
		if err != nil || code != 0 {
			n.Error = s.redact(errMsg(se, err))
			return
		}
		_, rows, _ := parseTSVRows(string(out), true, 20)
		n.Reachable, n.Role, n.Extra["pool_nodes"] = true, "PGPOOL", strconv.Itoa(len(rows))
		return
	}
	repExpr := "(SELECT count(*) FROM pg_stat_replication)"
	if env.Engine == "yugabytedb" {
		repExpr = "0"
	}
	q := fmt.Sprintf("SELECT current_setting('server_version'), pg_is_in_recovery(), %s, COALESCE((SELECT string_agg(datname, ',' ORDER BY datname) FROM pg_database WHERE NOT datistemplate),'');", repExpr)
	out, se, code, err := s.execEngine(ctx, env.Engine, n.Container, "", q, false, false, "")
	if err != nil || code != 0 {
		n.Error = s.redact(errMsg(se, err))
		return
	}
	_, rows, _ := parseTSVRows(string(out), false, 5)
	if len(rows) == 0 || len(rows[0]) < 4 {
		n.Error = "empty probe result"
		return
	}
	n.Reachable, n.EngineVersion, n.ReadOnly = true, rows[0][0], rows[0][1] == "t"
	n.Databases, n.Extra["replicas"] = splitCommaList(rows[0][3]), rows[0][2]
	switch {
	case env.Engine == "yugabytedb":
		n.Role = "RAFT"
	case n.ReadOnly:
		n.Role = "STANDBY"
	case env.Category == catalog.CategoryCluster:
		n.Role = "PRIMARY"
	default:
		n.Role = "STANDALONE"
	}
}

func (s *Server) probeCockroach(ctx context.Context, env catalog.Environment, n *SolutionNode) {
	out, se, code, err := s.execEngine(ctx, env.Engine, n.Container, "", "SELECT version();\nSHOW DATABASES;", true, false, "")
	if err != nil || code != 0 {
		n.Error = s.redact(errMsg(se, err))
		return
	}
	n.Reachable, n.Role = true, "RAFT"
	lines := splitNonEmptyLines(string(out))
	for i := 0; i < len(lines); i++ {
		if lines[i] == "version" && i+1 < len(lines) {
			n.EngineVersion = lines[i+1]
		} else if strings.HasPrefix(lines[i], "database_name") {
			for _, l := range lines[i+1:] {
				if f := strings.Split(l, "\t"); len(f) > 0 && f[0] != "" && f[0] != "system" {
					n.Databases = append(n.Databases, f[0])
				}
			}
			break
		}
	}
}

func (s *Server) probeMongo(ctx context.Context, env catalog.Environment, n *SolutionNode) {
	js := `(()=>{const h=db.hello();const d=db.adminCommand({listDatabases:1,nameOnly:true}).databases.map(x=>x.name);let r={};try{const st=rs.status();r={rs_set:st.set,rs_members:String(st.members.length)};}catch(e){}print("__MDB__"+JSON.stringify({v:db.version(),p:!!h.isWritablePrimary,s:!!h.secondary,d:d,r:r}));})()`
	out, se, code, err := s.execEngine(ctx, env.Engine, n.Container, "", js, false, false, "")
	if err != nil || code != 0 {
		n.Error = s.redact(errMsg(se, err))
		return
	}
	for _, l := range splitNonEmptyLines(string(out)) {
		raw, ok := strings.CutPrefix(l, "__MDB__")
		if !ok {
			continue
		}
		var p struct {
			V string            `json:"v"`
			P bool              `json:"p"`
			S bool              `json:"s"`
			D []string          `json:"d"`
			R map[string]string `json:"r"`
		}
		if json.Unmarshal([]byte(raw), &p) == nil {
			n.Reachable, n.EngineVersion, n.ReadOnly = true, p.V, !p.P
			if p.D != nil {
				n.Databases = p.D
			}
			if p.R != nil {
				n.Extra = p.R
			}
			n.Role = "STANDALONE"
			if p.P {
				n.Role = "PRIMARY"
			} else if p.S {
				n.Role = "SECONDARY"
			}
			return
		}
	}
	n.Error = "unable to parse mongosh probe"
}

func (s *Server) execSolutionQuery(ctx context.Context, env catalog.Environment, ctr, db, query string) SolutionQueryResp {
	payload := strings.TrimSpace(query)
	if env.Engine != "mongodb" && !strings.HasSuffix(payload, ";") && !strings.HasSuffix(payload, `\G`) && !strings.HasPrefix(payload, `\`) {
		payload += ";"
	}
	if db == "" && env.DefaultDB != "" && env.Engine != "mongodb" {
		db = env.DefaultDB
	}
	start := time.Now()
	out, se, code, err := s.execEngine(ctx, env.Engine, ctr, db, payload, true, false, "")
	elapsed := time.Since(start).Milliseconds()
	raw := s.redact(string(out))
	if len(raw) > catMaxRawOutput {
		raw = raw[:catMaxRawOutput]
	}
	resp := SolutionQueryResp{
		OK: err == nil && code == 0, Container: ctr, Engine: env.Engine,
		Columns: []string{}, Rows: [][]string{}, ElapsedMS: elapsed, RawOutput: raw,
	}
	if !resp.OK {
		resp.Error = s.redact(errMsg(se, err))
		return resp
	}
	if env.Engine == "mongodb" {
		resp.Columns = []string{"output"}
		for _, l := range splitNonEmptyLines(raw) {
			if len(resp.Rows) >= s.cfg.MaxRows {
				resp.Truncated = true
				break
			}
			resp.Rows = append(resp.Rows, []string{l})
		}
		resp.RowCount = len(resp.Rows)
		return resp
	}
	cols, rows, trunc := parseTSVRows(raw, true, s.cfg.MaxRows)
	resp.Columns, resp.Rows, resp.RowCount, resp.Truncated = cols, rows, len(rows), trunc
	return resp
}
