package webui

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
)

var (
	reAdminUser = regexp.MustCompile(`^[a-zA-Z0-9_.-]{1,32}$`)
	reAdminHost = regexp.MustCompile(`^[a-zA-Z0-9_.:%-]{1,64}$`)
	reSQLIdent  = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]{0,62}$`)
	reMongoDB   = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)
)

// registerAdminServerRoutes mounts MySQL server admin endpoints onto mux.
func (s *Server) registerAdminServerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/admin/processlist", s.guardAPI(s.handleAdminProcesslist))
	mux.HandleFunc("/api/admin/kill", s.guardAPI(s.handleAdminKill))
	mux.HandleFunc("/api/admin/schemas", s.guardAPI(dispatchGetPost(s.handleAdminSchemasList, s.handleAdminSchemasMutate)))
	mux.HandleFunc("/api/admin/users", s.guardAPI(dispatchGetPost(s.handleAdminUsersList, s.handleAdminUsersMutate)))
	mux.HandleFunc("/api/admin/variables", s.guardAPI(dispatchGetPost(s.handleAdminVariablesList, s.handleAdminVariablesSet)))
}

func dispatchGetPost(getFn, postFn http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			getFn(w, r)
		} else if r.Method == http.MethodPost {
			postFn(w, r)
		} else {
			writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}

// ProcessThread represents an active connection from performance_schema.processlist.
type ProcessThread struct {
	ID      int64  `json:"id"`
	User    string `json:"user"`
	Host    string `json:"host"`
	DB      string `json:"db"`
	Command string `json:"command"`
	Time    int64  `json:"time"`
	State   string `json:"state"`
	Info    string `json:"info"`
}

// TableSummary holds table storage metrics from information_schema.TABLES.
type TableSummary struct {
	Name    string  `json:"name"`
	Engine  string  `json:"engine"`
	Rows    int64   `json:"rows"`
	DataMB  float64 `json:"data_mb"`
	IndexMB float64 `json:"index_mb"`
}

// SchemaSummary holds database metadata and its table summaries.
type SchemaSummary struct {
	Name       string         `json:"name"`
	System     bool           `json:"system"`
	Charset    string         `json:"charset"`
	TableCount int            `json:"table_count"`
	DataMB     float64        `json:"data_mb"`
	IndexMB    float64        `json:"index_mb"`
	Tables     []TableSummary `json:"tables"`
}

// MySQLUserInfo represents an account from mysql.user.
type MySQLUserInfo struct {
	User          string `json:"user"`
	Host          string `json:"host"`
	Plugin        string `json:"plugin"`
	AccountLocked bool   `json:"account_locked"`
	SSLType       string `json:"ssl_type"`
	Protected     bool   `json:"protected"`
}

// VariableItem represents one global server variable.
type VariableItem struct {
	Name    string `json:"name"`
	Value   string `json:"value"`
	Tunable bool   `json:"tunable"`
}

// TunableVarSpec defines an allowlisted runtime-modifiable global variable.
type TunableVarSpec struct {
	Name   string   `json:"name"`
	Type   string   `json:"type"`
	Values []string `json:"values,omitempty"`
	Min    *int     `json:"min,omitempty"`
	Max    *int     `json:"max,omitempty"`
}

func intPtr(v int) *int { return &v }

var (
	tunableVariables = []TunableVarSpec{
		{"group_replication_consistency", "enum", []string{"EVENTUAL", "BEFORE_ON_PRIMARY_FAILOVER", "BEFORE", "AFTER", "BEFORE_AND_AFTER"}, nil, nil},
		{"group_replication_flow_control_mode", "enum", []string{"QUOTA", "DISABLED"}, nil, nil},
		{"group_replication_member_expel_timeout", "int", nil, intPtr(0), intPtr(3600)},
		{"group_replication_autorejoin_tries", "int", nil, intPtr(0), intPtr(2016)},
		{"group_replication_member_weight", "int", nil, intPtr(0), intPtr(100)},
		{"max_connections", "int", nil, intPtr(10), intPtr(10000)},
	}
	rolePrivileges = map[string]string{
		"readonly":  "SELECT",
		"readwrite": "SELECT, INSERT, UPDATE, DELETE",
		"admin":     "ALL PRIVILEGES",
	}
	systemSchemas = map[string]bool{
		"mysql": true, "information_schema": true, "performance_schema": true, "sys": true,
		"postgres": true, "template0": true, "template1": true, "defaultdb": true,
		"system": true, "system_platform": true, "yugabyte": true, "admin": true, "local": true, "config": true,
	}
)

func isSystemSchema(name string) bool { return systemSchemas[strings.ToLower(strings.TrimSpace(name))] }

func isProtectedUser(user string) bool {
	u := strings.ToLower(strings.TrimSpace(user))
	switch u {
	case "root", "repl_user", "postgres", "admin", "yugabyte", "yugabyte_fdw", "cockroach", "nodeadmin", "repl", "monitor":
		return true
	}
	return strings.HasPrefix(u, "mysql.") || strings.HasPrefix(u, "pg_") || strings.HasPrefix(u, "yb_") || strings.HasPrefix(u, "crdb_")
}

func validPassword(pwd string) bool {
	return len(pwd) >= 4 && len(pwd) <= 128 && !strings.ContainsFunc(pwd, func(r rune) bool { return r < 0x20 || r == 0x7f })
}

func escapeMySQLString(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `'`, `''`)
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func (s *Server) execOnTargetNode(w http.ResponseWriter, r *http.Request, target, sql string, payload map[string]any) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	s.execAdminMutation(w, ctx, target, sql, "", payload)
}

func reqEnv(raw string, r *http.Request) string {
	if strings.TrimSpace(raw) != "" {
		return raw
	}
	return r.URL.Query().Get("env")
}

func (s *Server) adminCatalogTarget(w http.ResponseWriter, ctx context.Context, env catalog.Environment, reqTarget string) (string, bool) {
	ctrs, ok := s.envContainers(w, ctx, env)
	if !ok {
		return "", false
	}
	target := s.pickDatasetTarget(ctx, env, ctrs, reqTarget)
	if target == "" {
		if strings.TrimSpace(reqTarget) != "" {
			badReq(w, "invalid target node "+reqTarget)
		} else {
			writeJSONError(w, 409, "no running node for "+env.ID)
		}
		return "", false
	}
	return target, true
}

func (s *Server) handleAdminProcesslist(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	env, isInnoDB, ok := s.resolveActiveEnv(r.URL.Query().Get("env"))
	if !ok {
		badReq(w, "unknown or EOL environment")
		return
	}
	if !isInnoDB {
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		target, ok := s.adminCatalogTarget(w, ctx, env, r.URL.Query().Get("target"))
		if !ok {
			return
		}
		adm := s.fetchSolutionAdmin(ctx, env, target)
		if adm.Error != "" && len(adm.Sessions) == 0 {
			serverErr(w, adm.Error)
			return
		}
		threads := make([]ProcessThread, 0, len(adm.Sessions))
		for _, ss := range adm.Sessions {
			threads = append(threads, ProcessThread{parseInt64Val(ss.ID), ss.User, ss.Host, ss.DB, ss.Command, ss.TimeSec, ss.State, ss.Info})
		}
		writeJSON(w, 200, map[string]any{"env": env.ID, "engine": env.Engine, "container": target, "target": target, "supported": true, "supports_kill": adm.SupportsKill, "threads": threads, "processes": threads})
		return
	}
	const q = "SELECT ID, IFNULL(USER,''), IFNULL(HOST,''), IFNULL(DB,''), IFNULL(COMMAND,''), IFNULL(TIME,0), IFNULL(STATE,''), IFNULL(LEFT(INFO,500),'') FROM performance_schema.processlist ORDER BY TIME DESC LIMIT 200;"
	target, rows, ok := s.forEnv(env).queryAdminTarget(w, r, q)
	if !ok {
		return
	}
	threads := make([]ProcessThread, 0, len(rows))
	for _, row := range rows {
		if len(row) >= 5 {
			threads = append(threads, ProcessThread{parseInt64Val(colAt(row, 0)), colAt(row, 1), colAt(row, 2), colAt(row, 3), colAt(row, 4), parseInt64Val(colAt(row, 5)), colAt(row, 6), colAt(row, 7)})
		}
	}
	writeJSON(w, 200, map[string]any{"env": env.ID, "engine": "mysql", "supported": true, "supports_kill": true, "target": target, "threads": threads, "processes": threads})
}

func (s *Server) handleAdminKill(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		Env, Target, Mode string
		ThreadID          int64 `json:"thread_id"`
		PID               int64 `json:"pid"`
	}
	if !decodeJSONBody(w, r, 64<<10, &req) {
		return
	}
	env, isInnoDB, ok := s.resolveActiveEnv(reqEnv(req.Env, r))
	if !ok {
		badReq(w, "unknown or EOL environment")
		return
	}
	if req.ThreadID > 0 && req.PID > 0 && req.ThreadID != req.PID {
		badReq(w, "conflicting thread_id and pid")
		return
	}
	pid := max(req.ThreadID, req.PID)
	mode := strings.TrimSpace(req.Mode)
	if mode == "" {
		mode = "query"
	}
	if !isInnoDB && !engineSupportsKill(env.Engine) {
		badReq(w, "kill not supported for "+env.Engine)
		return
	}
	if pid <= 0 {
		badReq(w, "thread_id must be a positive integer")
		return
	}
	verb, ok := map[string]string{"query": "KILL QUERY", "connection": "KILL CONNECTION"}[mode]
	if !ok {
		badReq(w, "mode must be query or connection")
		return
	}
	if !isInnoDB {
		if strings.TrimSpace(req.Target) == "" {
			badReq(w, "target node is required")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		target, ok := s.adminCatalogTarget(w, ctx, env, req.Target)
		if !ok {
			return
		}
		msg, err := s.execSolutionKill(ctx, env, target, pid, mode)
		if err != nil {
			serverErr(w, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "env": env.ID, "target": target, "thread_id": pid, "mode": mode, "message": msg})
		return
	}
	sc := s.forEnv(env)
	node, ok := sc.resolveAdminNode(w, req.Target, true)
	if !ok {
		return
	}
	sc.execOnTargetNode(w, r, node.ID, fmt.Sprintf("%s %d;", verb, pid), map[string]any{"ok": true, "env": env.ID, "target": node.ID, "thread_id": pid, "mode": mode, "message": fmt.Sprintf("executed %s %d on %s", verb, pid, node.ID)})
}

func (s *Server) resolveMySQLPostEnv(w http.ResponseWriter, r *http.Request, raw string) (catalog.Environment, bool, bool) {
	env, isInnoDB, ok := s.resolveActiveEnv(reqEnv(raw, r))
	if !ok {
		badReq(w, "unknown or EOL environment")
		return env, false, false
	}
	if !isInnoDB && engineFamily(env.Engine) != "mysql" {
		badReq(w, "mysql-family only")
		return env, false, false
	}
	return env, isInnoDB, true
}

func (s *Server) execCatalogMySQL(w http.ResponseWriter, r *http.Request, env catalog.Environment, reqTarget, sql string, raw bool, secret string) (string, []byte, bool) {
	return s.execCatalogDB(w, r, env, reqTarget, "", sql, raw, secret)
}

func (s *Server) execCatalogDB(w http.ResponseWriter, r *http.Request, env catalog.Environment, reqTarget, db, sql string, raw bool, secret string) (string, []byte, bool) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	target, ok := s.adminCatalogTarget(w, ctx, env, reqTarget)
	if !ok {
		return "", nil, false
	}
	out, se, code, err := s.execEngine(ctx, env.Engine, target, db, sql, raw, false, "")
	if err != nil || code != 0 {
		msg := errMsg(se, err)
		if secret != "" {
			jTok := strings.TrimSuffix(strings.TrimPrefix(jsonLit(secret), `"`), `"`)
			for _, tok := range []string{escapeMySQLString(secret), strings.ReplaceAll(secret, "'", "''"), jTok, secret} {
				if tok != "" {
					msg = strings.ReplaceAll(msg, tok, "***")
				}
			}
		}
		serverErr(w, s.redact(msg))
		return "", nil, false
	}
	return target, out, true
}

func (s *Server) fetchCatalogAdmin(w http.ResponseWriter, r *http.Request, env catalog.Environment) (string, SolutionAdminResp, bool) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	target, ok := s.adminCatalogTarget(w, ctx, env, r.URL.Query().Get("target"))
	if !ok {
		return "", SolutionAdminResp{}, false
	}
	return target, s.fetchSolutionAdmin(ctx, env, target), true
}

func (s *Server) queryMySQLFamily(w http.ResponseWriter, r *http.Request, env catalog.Environment, isInnoDB bool, q string) (string, string, string, [][]string, bool) {
	if isInnoDB {
		target, rows, ok := s.forEnv(env).queryAdminTarget(w, r, q)
		return env.ID, "mysql", target, rows, ok
	}
	target, out, ok := s.execCatalogMySQL(w, r, env, r.URL.Query().Get("target"), q, true, "")
	if !ok {
		return "", "", "", nil, false
	}
	_, rows, _ := parseTSVRows(string(out), true, 1000)
	return env.ID, env.Engine, target, rows, true
}

func (s *Server) execMySQLAdminMutation(w http.ResponseWriter, r *http.Request, env catalog.Environment, isInnoDB bool, reqTarget, sql, secret string, mkPayload func(string) map[string]any) {
	if isInnoDB {
		sc := s.forEnv(env)
		if strings.TrimSpace(reqTarget) == "" {
			sc.execOnControlNode(w, r, 15*time.Second, sql, secret, mkPayload)
			return
		}
		if node, ok := sc.resolveAdminNode(w, reqTarget, true); ok {
			ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
			defer cancel()
			sc.execAdminMutation(w, ctx, node.ID, sql, secret, mkPayload(node.ID))
		}
		return
	}
	if target, _, ok := s.execCatalogMySQL(w, r, env, reqTarget, sql, false, secret); ok {
		writeJSON(w, http.StatusOK, mkPayload(target))
	}
}

func (s *Server) handleAdminSchemasList(w http.ResponseWriter, r *http.Request) {
	env, isInnoDB, ok := s.resolveActiveEnv(r.URL.Query().Get("env"))
	if !ok {
		badReq(w, "unknown or EOL environment")
		return
	}
	if !isInnoDB && engineFamily(env.Engine) != "mysql" {
		target, adm, ok := s.fetchCatalogAdmin(w, r, env)
		if !ok {
			return
		}
		if adm.Error != "" && len(adm.Databases) == 0 {
			serverErr(w, adm.Error)
			return
		}
		schemas := make([]SchemaSummary, 0, len(adm.Databases))
		for _, db := range adm.Databases {
			schemas = append(schemas, SchemaSummary{Name: db.Name, System: isSystemSchema(db.Name), TableCount: int(db.Tables), DataMB: db.SizeMB, Tables: []TableSummary{}})
		}
		writeJSON(w, 200, map[string]any{"env": env.ID, "engine": env.Engine, "container": target, "target": target, "supported": true, "schemas": schemas})
		return
	}
	const q = "SELECT s.SCHEMA_NAME,IFNULL(s.DEFAULT_CHARACTER_SET_NAME,''),IFNULL(t.TABLE_NAME,''),IFNULL(t.ENGINE,''),IFNULL(t.TABLE_ROWS,0),ROUND(IFNULL(t.DATA_LENGTH,0)/1048576,2),ROUND(IFNULL(t.INDEX_LENGTH,0)/1048576,2) FROM information_schema.SCHEMATA s LEFT JOIN information_schema.TABLES t ON s.SCHEMA_NAME=t.TABLE_SCHEMA ORDER BY s.SCHEMA_NAME,t.TABLE_NAME;"
	envID, eng, target, rows, ok := s.queryMySQLFamily(w, r, env, isInnoDB, q)
	if !ok {
		return
	}
	schemas := make([]SchemaSummary, 0)
	idx := make(map[string]int)
	for _, row := range rows {
		name := colAt(row, 0)
		if name == "" {
			continue
		}
		pos, exists := idx[name]
		if !exists {
			pos = len(schemas)
			idx[name] = pos
			schemas = append(schemas, SchemaSummary{Name: name, System: isSystemSchema(name), Charset: colAt(row, 1), Tables: make([]TableSummary, 0)})
		}
		if tbl := colAt(row, 2); tbl != "" {
			d, _ := strconv.ParseFloat(strings.TrimSpace(colAt(row, 5)), 64)
			i, _ := strconv.ParseFloat(strings.TrimSpace(colAt(row, 6)), 64)
			sc := &schemas[pos]
			sc.Tables = append(sc.Tables, TableSummary{tbl, colAt(row, 3), parseInt64Val(colAt(row, 4)), round2(d), round2(i)})
			sc.TableCount++
			sc.DataMB, sc.IndexMB = round2(sc.DataMB+d), round2(sc.IndexMB+i)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"env": envID, "engine": eng, "supported": true, "target": target, "schemas": schemas})
}

func (s *Server) handleAdminSchemasMutate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Env     string `json:"env"`
		Target  string `json:"target"`
		Action  string `json:"action"`
		Name    string `json:"name"`
		Charset string `json:"charset"`
		Confirm bool   `json:"confirm"`
	}
	if !decodeJSONBody(w, r, 64<<10, &req) {
		return
	}
	env, isInnoDB, ok := s.resolveActiveEnv(reqEnv(req.Env, r))
	if !ok {
		badReq(w, "unknown or EOL environment")
		return
	}
	if !isInnoDB && engineFamily(env.Engine) != "mysql" {
		s.mutateCatalogSchema(w, r, env, req.Target, req.Action, req.Name, req.Confirm)
		return
	}
	if !validDBName.MatchString(req.Name) {
		badReq(w, "invalid schema name")
		return
	}
	if isSystemSchema(req.Name) {
		writeJSONError(w, http.StatusForbidden, "system schema cannot be modified or dropped")
		return
	}
	if req.Action != "create" && req.Action != "drop" {
		badReq(w, "action must be create or drop")
		return
	}
	if req.Action == "drop" && !req.Confirm {
		badReq(w, "confirmation required")
		return
	}
	var sql string
	if req.Action == "drop" {
		sql = fmt.Sprintf("DROP DATABASE `%s`;", req.Name)
	} else if req.Charset != "" {
		switch req.Charset {
		case "utf8mb4", "utf8mb3", "latin1", "ascii":
			sql = fmt.Sprintf("CREATE DATABASE `%s` CHARACTER SET %s;", req.Name, req.Charset)
		default:
			badReq(w, "invalid charset")
			return
		}
	} else {
		sql = fmt.Sprintf("CREATE DATABASE `%s`;", req.Name)
	}
	s.execMySQLAdminMutation(w, r, env, isInnoDB, req.Target, sql, "", func(t string) map[string]any {
		return map[string]any{"ok": true, "env": env.ID, "action": req.Action, "name": req.Name, "target": t, "message": fmt.Sprintf("schema %s: %s succeeded on %s", req.Name, req.Action, t)}
	})
}

func (s *Server) handleAdminUsersList(w http.ResponseWriter, r *http.Request) {
	env, isInnoDB, ok := s.resolveActiveEnv(r.URL.Query().Get("env"))
	if !ok {
		badReq(w, "unknown or EOL environment")
		return
	}
	if !isInnoDB && engineFamily(env.Engine) != "mysql" {
		target, adm, ok := s.fetchCatalogAdmin(w, r, env)
		if !ok {
			return
		}
		if adm.Error != "" && len(adm.Users) == 0 {
			serverErr(w, adm.Error)
			return
		}
		users := make([]MySQLUserInfo, 0, len(adm.Users))
		for _, u := range adm.Users {
			name, host, _ := strings.Cut(u.Name, "@")
			users = append(users, MySQLUserInfo{User: name, Host: host, Plugin: u.Role, Protected: isProtectedUser(name)})
		}
		writeJSON(w, 200, map[string]any{"env": env.ID, "engine": env.Engine, "container": target, "target": target, "supported": true, "users": users})
		return
	}
	envID, eng, target, rows, ok := s.queryMySQLFamily(w, r, env, isInnoDB, "SELECT user, host, IFNULL(plugin,''), IFNULL(account_locked,'N'), IFNULL(ssl_type,'') FROM mysql.user ORDER BY user, host;")
	if !ok {
		return
	}
	users := make([]MySQLUserInfo, 0, len(rows))
	for _, row := range rows {
		if len(row) < 2 {
			continue
		}
		users = append(users, MySQLUserInfo{colAt(row, 0), colAt(row, 1), colAt(row, 2), parseBoolVal(colAt(row, 3)), colAt(row, 4), isProtectedUser(colAt(row, 0))})
	}
	writeJSON(w, http.StatusOK, map[string]any{"env": envID, "engine": eng, "supported": true, "target": target, "users": users})
}

func (s *Server) handleAdminUsersMutate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Env      string `json:"env"`
		Target   string `json:"target"`
		Action   string `json:"action"`
		User     string `json:"user"`
		Host     string `json:"host"`
		Password string `json:"password"`
		Role     string `json:"role"`
		Schema   string `json:"schema"`
		Confirm  bool   `json:"confirm"`
	}
	if !decodeJSONBody(w, r, 64<<10, &req) {
		return
	}
	env, isInnoDB, ok := s.resolveActiveEnv(reqEnv(req.Env, r))
	if !ok {
		badReq(w, "unknown or EOL environment")
		return
	}
	if !isInnoDB && engineFamily(env.Engine) != "mysql" {
		s.mutateCatalogUser(w, r, env, req.Target, req.Action, req.User, req.Password, req.Role, req.Schema, req.Confirm)
		return
	}
	if req.Host == "" {
		req.Host = "%"
	}
	if !reAdminUser.MatchString(req.User) || !reAdminHost.MatchString(req.Host) {
		badReq(w, "invalid username or host")
		return
	}
	if isProtectedUser(req.User) {
		writeJSONError(w, http.StatusForbidden, "system account is protected")
		return
	}
	var sql string
	switch req.Action {
	case "create":
		if !validPassword(req.Password) {
			badReq(w, "password must be 4-128 printable characters")
			return
		}
		privs, ok := rolePrivileges[req.Role]
		if !ok {
			badReq(w, "role must be readonly, readwrite, or admin")
			return
		}
		schema, scope := strings.TrimSpace(req.Schema), "*.*"
		if schema != "" && schema != "*" {
			if !validDBName.MatchString(schema) {
				badReq(w, "invalid schema")
				return
			}
			if isSystemSchema(schema) && req.Role != "readonly" {
				writeJSONError(w, http.StatusForbidden, "only readonly role allowed on system schemas")
				return
			}
			scope = fmt.Sprintf("`%s`.*", schema)
		}
		sql = fmt.Sprintf("CREATE USER '%s'@'%s' IDENTIFIED BY '%s';\nGRANT %s ON %s TO '%s'@'%s';",
			req.User, req.Host, escapeMySQLString(req.Password), privs, scope, req.User, req.Host)
	case "lock", "unlock":
		sql = fmt.Sprintf("ALTER USER '%s'@'%s' ACCOUNT %s;", req.User, req.Host, strings.ToUpper(req.Action))
	case "drop":
		if !req.Confirm {
			badReq(w, "confirmation required")
			return
		}
		sql = fmt.Sprintf("DROP USER '%s'@'%s';", req.User, req.Host)
	default:
		badReq(w, "unsupported action")
		return
	}
	s.execMySQLAdminMutation(w, r, env, isInnoDB, req.Target, sql, req.Password, func(t string) map[string]any {
		return map[string]any{"ok": true, "env": env.ID, "action": req.Action, "user": req.User, "host": req.Host, "target": t, "message": fmt.Sprintf("user %s@%s %s succeeded", req.User, req.Host, req.Action)}
	})
}

func (s *Server) handleAdminVariablesList(w http.ResponseWriter, r *http.Request) {
	prefix := strings.TrimSpace(r.URL.Query().Get("prefix"))
	env, isInnoDB, ok := s.resolveActiveEnv(r.URL.Query().Get("env"))
	if !ok {
		badReq(w, "unknown or EOL environment")
		return
	}
	if fam := engineFamily(env.Engine); !isInnoDB && fam != "mysql" {
		s.listCatalogVariables(w, r, env, fam, prefix)
		return
	}
	sql := "SHOW GLOBAL VARIABLES;"
	if prefix != "" && prefix != "all" {
		if !validDBName.MatchString(prefix) {
			badReq(w, "invalid prefix")
			return
		}
		sql = fmt.Sprintf("SHOW GLOBAL VARIABLES LIKE '%s%%';", strings.ReplaceAll(prefix, "_", `\_`))
	}
	var target string
	var rows [][]string
	envID, eng := env.ID, env.Engine
	if isInnoDB {
		eng = "mysql"
		if target, rows, ok = s.forEnv(env).queryAdminTarget(w, r, sql); !ok {
			return
		}
	} else {
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		if target, ok = s.adminCatalogTarget(w, ctx, env, r.URL.Query().Get("target")); !ok {
			return
		}
		out, se, code, err := s.execEngine(ctx, env.Engine, target, "", sql, true, false, "")
		if err != nil || code != 0 {
			serverErr(w, s.redact(errMsg(se, err)))
			return
		}
		_, rows, _ = parseTSVRows(string(out), true, 1000)
	}
	vars, allow := make([]VariableItem, 0, len(rows)), tunableVarsFor(isInnoDB)
	for _, row := range rows {
		if name := colAt(row, 0); name != "" {
			_, tunable := findTunableIn(tunableVariables, name)
			vars = append(vars, VariableItem{name, colAt(row, 1), tunable && (isInnoDB || !strings.HasPrefix(name, "group_replication_"))})
		}
	}
	writeJSON(w, 200, map[string]any{"env": envID, "engine": eng, "supported": true, "target": target, "prefix": prefix, "variables": vars, "allowlist": allow, "tunable": allow})
}

func tunableVarsFor(isInnoDB bool) []TunableVarSpec {
	if isInnoDB {
		return tunableVariables
	}
	out := []TunableVarSpec{}
	for _, v := range tunableVariables {
		if !strings.HasPrefix(v.Name, "group_replication_") {
			out = append(out, v)
		}
	}
	return out
}

func (s *Server) handleAdminVariablesSet(w http.ResponseWriter, r *http.Request) {
	var req struct{ Env, Target, Name, Value string }
	if !decodeJSONBody(w, r, 64<<10, &req) {
		return
	}
	env, isInnoDB, ok := s.resolveActiveEnv(reqEnv(req.Env, r))
	if !ok {
		badReq(w, "unknown or EOL environment")
		return
	}
	if !isInnoDB && engineFamily(env.Engine) != "mysql" {
		s.setCatalogVariable(w, r, env, req.Target, req.Name, req.Value)
		return
	}
	spec, ok := findTunableIn(tunableVariables, req.Name)
	if !ok || (!isInnoDB && strings.HasPrefix(spec.Name, "group_replication_")) {
		badReq(w, "variable not allowlisted")
		return
	}
	normalized, isEnum, vErr := validateTunableValue(spec, req.Value)
	if vErr != "" {
		badReq(w, vErr)
		return
	}
	sql := fmt.Sprintf("SET GLOBAL %s = %s;", spec.Name, normalized)
	if isEnum {
		sql = fmt.Sprintf("SET GLOBAL %s = '%s';", spec.Name, normalized)
	}
	if !isInnoDB {
		if strings.TrimSpace(req.Target) == "" {
			badReq(w, "target node is required")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		target, ok := s.adminCatalogTarget(w, ctx, env, req.Target)
		if !ok {
			return
		}
		if _, se, code, err := s.execEngine(ctx, env.Engine, target, "", sql, false, false, ""); err != nil || code != 0 {
			serverErr(w, s.redact(errMsg(se, err)))
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "env": env.ID, "target": target, "name": spec.Name, "value": normalized})
		return
	}
	sc := s.forEnv(env)
	node, ok := sc.resolveAdminNode(w, req.Target, true)
	if !ok {
		return
	}
	sc.execOnTargetNode(w, r, node.ID, sql, map[string]any{"ok": true, "env": env.ID, "target": node.ID, "name": spec.Name, "value": normalized})
}

func jsonLit(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func (s *Server) mutateCatalogSchema(w http.ResponseWriter, r *http.Request, env catalog.Environment, reqTarget, action, name string, confirm bool) {
	if action != "create" && action != "drop" {
		badReq(w, "action must be create or drop")
		return
	}
	if action == "drop" && !confirm {
		badReq(w, "confirmation required")
		return
	}
	fam := engineFamily(env.Engine)
	if fam != "postgres" && fam != "cockroachdb" && fam != "yugabytedb" && fam != "mongodb" {
		badReq(w, "unsupported engine "+env.Engine)
		return
	}
	if (fam == "mongodb" && !reMongoDB.MatchString(name)) || (fam != "mongodb" && !reSQLIdent.MatchString(name)) {
		badReq(w, "invalid database name")
		return
	}
	if isSystemSchema(name) {
		writeJSONError(w, http.StatusForbidden, "system schema cannot be modified or dropped")
		return
	}
	ctrlDB := map[string]string{"yugabytedb": "yugabyte", "postgres": "postgres", "cockroachdb": "defaultdb"}[fam]
	cmd := fmt.Sprintf(`CREATE DATABASE "%s";`, name)
	if fam == "mongodb" {
		arg := jsonLit(name)
		cmd = fmt.Sprintf(`db.getSiblingDB(%s).createCollection("_init");`, arg)
		if action == "drop" {
			cmd = fmt.Sprintf(`db.getSiblingDB(%s).dropDatabase();`, arg)
		}
	} else if action == "drop" {
		cmd = fmt.Sprintf(`DROP DATABASE IF EXISTS "%s";`, name)
	}
	if target, _, ok := s.execCatalogDB(w, r, env, reqTarget, ctrlDB, cmd, false, ""); ok {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "env": env.ID, "action": action, "name": name, "target": target, "message": fmt.Sprintf("schema %s: %s succeeded on %s", name, action, target)})
	}
}

var catalogRoleAliases = map[string]string{
	"readonly": "readonly", "select": "readonly", "read only": "readonly", "read": "readonly", "readanydatabase": "readonly",
	"readwrite": "readwrite", "select, insert, update, delete": "readwrite", "read/write": "readwrite", "readwriteanydatabase": "readwrite",
	"admin": "admin", "all": "admin", "all privileges": "admin", "dbadmin": "admin", "useradmin": "admin",
}

func (s *Server) mutateCatalogUser(w http.ResponseWriter, r *http.Request, env catalog.Environment, reqTarget, action, user, pwd, rawRole, rawSchema string, confirm bool) {
	fam := engineFamily(env.Engine)
	if fam != "postgres" && fam != "cockroachdb" && fam != "yugabytedb" && fam != "mongodb" {
		badReq(w, "unsupported engine "+env.Engine)
		return
	}
	if (fam == "mongodb" && !reAdminUser.MatchString(user)) || (fam != "mongodb" && !reSQLIdent.MatchString(user)) {
		badReq(w, "invalid username")
		return
	}
	if isProtectedUser(user) {
		writeJSONError(w, http.StatusForbidden, "system account is protected")
		return
	}
	schema, role, secret := strings.TrimSpace(rawSchema), "", ""
	switch action {
	case "create", "grant":
		if action == "create" && (!(fam == "cockroachdb" && env.TLSDir == "") || pwd != "") {
			if !validPassword(pwd) {
				badReq(w, "password must be 4-128 printable characters")
				return
			}
			secret = pwd
		}
		var ok bool
		if role, ok = catalogRoleAliases[strings.ToLower(strings.TrimSpace(rawRole))]; !ok {
			badReq(w, "invalid role or privilege")
			return
		}
		if schema != "" && schema != "*" {
			if (fam == "mongodb" && !reMongoDB.MatchString(schema)) || (fam != "mongodb" && !reSQLIdent.MatchString(schema)) {
				badReq(w, "invalid schema")
				return
			}
			if isSystemSchema(schema) && role != "readonly" {
				writeJSONError(w, http.StatusForbidden, "only readonly role allowed on system schemas")
				return
			}
		}
	case "drop":
		if !confirm {
			badReq(w, "confirmation required")
			return
		}
	default:
		badReq(w, "unsupported action")
		return
	}
	ctrlDB, cmd := buildCatalogUserCmd(fam, env.TLSDir != "", action, user, pwd, role, schema)
	if target, _, ok := s.execCatalogDB(w, r, env, reqTarget, ctrlDB, cmd, false, secret); ok {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "env": env.ID, "action": action, "user": user, "target": target, "message": fmt.Sprintf("user %s %s succeeded", user, action)})
	}
}

func pgSchemaGrantSQL(user, role string) string {
	p := map[string][2]string{
		"readonly":  {"USAGE", "SELECT"},
		"readwrite": {"USAGE, CREATE", "SELECT, INSERT, UPDATE, DELETE"},
		"admin":     {"ALL PRIVILEGES", "ALL PRIVILEGES"},
	}[role]
	return fmt.Sprintf(`GRANT %s ON SCHEMA public TO "%s"; GRANT %s ON ALL TABLES IN SCHEMA public TO "%s";`, p[0], user, p[1], user)
}

func buildCatalogUserCmd(fam string, hasTLS bool, action, user, pwd, role, schema string) (string, string) {
	scoped := schema != "" && schema != "*"
	if fam == "mongodb" {
		uLit, js := jsonLit(user), ""
		if action == "drop" {
			js = fmt.Sprintf(`db.getSiblingDB("admin").dropUser(%s);`, uLit)
		} else {
			dbTarget := "admin"
			mRole := map[string]string{"readonly": "readAnyDatabase", "readwrite": "readWriteAnyDatabase", "admin": "userAdminAnyDatabase"}[role]
			if scoped {
				dbTarget = schema
				mRole = map[string]string{"readonly": "read", "readwrite": "readWrite", "admin": "dbAdmin"}[role]
			}
			if action == "grant" {
				js = fmt.Sprintf(`db.getSiblingDB("admin").grantRolesToUser(%s,[{role:%s,db:%s}]);`, uLit, jsonLit(mRole), jsonLit(dbTarget))
			} else {
				js = fmt.Sprintf(`db.getSiblingDB("admin").createUser({user:%s,pwd:%s,roles:[{role:%s,db:%s}]});`, uLit, jsonLit(pwd), jsonLit(mRole), jsonLit(dbTarget))
			}
		}
		return "", "try{" + js + "}catch(e){print(e);process.exit(1);}"
	}
	ctrlDB := map[string]string{"yugabytedb": "yugabyte", "postgres": "postgres", "cockroachdb": "defaultdb"}[fam]
	if action == "drop" {
		sql := fmt.Sprintf(`DROP USER IF EXISTS "%s";`, user)
		if fam != "cockroachdb" {
			sql = "\\set ON_ERROR_STOP on\n" + sql
		}
		return ctrlDB, sql
	}
	var grant string
	switch {
	case fam == "cockroachdb" && scoped:
		grant = fmt.Sprintf(`GRANT %s ON DATABASE "%s" TO "%s";`, map[string]string{"readonly": "SELECT", "readwrite": "SELECT, INSERT, UPDATE, DELETE", "admin": "ALL"}[role], schema, user)
	case fam == "cockroachdb" && role == "admin":
		grant = fmt.Sprintf(`GRANT admin TO "%s";`, user)
	case fam == "cockroachdb":
		grant = fmt.Sprintf(`GRANT %s ON DATABASE "defaultdb" TO "%s";`, map[string]string{"readonly": "SELECT", "readwrite": "SELECT, INSERT, UPDATE, DELETE"}[role], user)
	case action == "grant" && scoped:
		ctrlDB, grant = schema, pgSchemaGrantSQL(user, role)
	case scoped:
		grant = fmt.Sprintf("GRANT %s ON DATABASE \"%s\" TO \"%s\";\n\\c \"%s\"\n%s", map[string]string{"readonly": "CONNECT", "readwrite": "CONNECT, TEMP", "admin": "ALL PRIVILEGES"}[role], schema, user, schema, pgSchemaGrantSQL(user, role))
	case role == "admin":
		grant = fmt.Sprintf(`ALTER USER "%s" WITH SUPERUSER;`, user)
	case role == "readwrite":
		grant = fmt.Sprintf(`GRANT pg_read_all_data, pg_write_all_data TO "%s";`, user)
	default:
		grant = fmt.Sprintf(`GRANT pg_read_all_data TO "%s";`, user)
	}
	if fam == "cockroachdb" {
		if action == "grant" {
			return ctrlDB, grant
		}
		if !hasTLS || pwd == "" {
			return ctrlDB, fmt.Sprintf("CREATE USER \"%s\";\n%s", user, grant)
		}
		return ctrlDB, fmt.Sprintf("CREATE USER \"%s\" WITH PASSWORD '%s';\n%s", user, strings.ReplaceAll(pwd, "'", "''"), grant)
	}
	if action == "grant" {
		return ctrlDB, "\\set ON_ERROR_STOP on\n" + grant
	}
	return ctrlDB, fmt.Sprintf("\\set ON_ERROR_STOP on\nCREATE USER \"%s\" WITH PASSWORD '%s';\n%s", user, strings.ReplaceAll(pwd, "'", "''"), grant)
}

var (
	reCRDBPrefix = regexp.MustCompile(`^[a-zA-Z0-9_.]{1,64}$`)
	catVarSpecs  = map[string]struct {
		db    string
		allow []TunableVarSpec
	}{
		"postgres": {"postgres", []TunableVarSpec{
			{"statement_timeout", "int", nil, intPtr(0), intPtr(3600000)},
			{"lock_timeout", "int", nil, intPtr(0), intPtr(600000)},
			{"log_min_duration_statement", "int", nil, intPtr(-1), intPtr(60000)},
			{"work_mem", "enum", []string{"4MB", "8MB", "16MB", "32MB", "64MB", "128MB"}, nil, nil},
			{"synchronous_commit", "enum", []string{"on", "off", "local", "remote_write", "remote_apply"}, nil, nil},
			{"log_statement", "enum", []string{"none", "ddl", "mod", "all"}, nil, nil},
		}},
		"yugabytedb": {"yugabyte", []TunableVarSpec{}},
		"cockroachdb": {"defaultdb", []TunableVarSpec{
			{"sql.defaults.statement_timeout", "enum", []string{"0s", "5s", "30s", "60s", "300s"}, nil, nil},
			{"sql.stats.automatic_collection.enabled", "enum", []string{"true", "false"}, nil, nil},
			{"server.time_until_store_dead", "enum", []string{"1m", "5m", "10m"}, nil, nil},
		}},
	}
)

func findTunableIn(list []TunableVarSpec, name string) (TunableVarSpec, bool) {
	if i := slices.IndexFunc(list, func(v TunableVarSpec) bool { return v.Name == name }); i >= 0 {
		return list[i], true
	}
	return TunableVarSpec{}, false
}

func validateTunableValue(spec TunableVarSpec, raw string) (string, bool, string) {
	t := strings.TrimSpace(raw)
	if spec.Type == "enum" {
		for _, v := range spec.Values {
			if strings.EqualFold(v, t) {
				return v, true, ""
			}
		}
		return "", true, "invalid value for " + spec.Name
	}
	n, err := strconv.Atoi(t)
	if err != nil || n < *spec.Min || n > *spec.Max {
		return "", false, fmt.Sprintf("%s must be %d..%d", spec.Name, *spec.Min, *spec.Max)
	}
	return strconv.Itoa(n), false, ""
}

func (s *Server) listCatalogVariables(w http.ResponseWriter, r *http.Request, env catalog.Environment, fam, prefix string) {
	cfg, ok := catVarSpecs[fam]
	resp := map[string]any{"env": env.ID, "engine": env.Engine, "supported": ok, "prefix": prefix, "variables": []VariableItem{}, "allowlist": []TunableVarSpec{}, "tunable": []TunableVarSpec{}}
	if !ok {
		writeJSON(w, 200, resp)
		return
	}
	col, valCol, tbl := "name", "setting", "pg_settings"
	if fam == "cockroachdb" {
		col, valCol, tbl = "variable", "value", "[SHOW ALL CLUSTER SETTINGS]"
	}
	where := ""
	if prefix != "" && prefix != "all" {
		re := validDBName
		if col != "name" {
			re = reCRDBPrefix
		}
		if !re.MatchString(prefix) {
			badReq(w, "invalid prefix")
			return
		}
		where = fmt.Sprintf(" WHERE %s LIKE '%s%%'", col, strings.ReplaceAll(prefix, "_", `\_`))
	}
	sql := fmt.Sprintf("SELECT %s, COALESCE(%s,'') FROM %s%s ORDER BY %s;", col, valCol, tbl, where, col)
	target, out, ok := s.execCatalogDB(w, r, env, r.URL.Query().Get("target"), cfg.db, sql, true, "")
	if !ok {
		return
	}
	_, rows, _ := parseTSVRows(string(out), true, 1000)
	vars := make([]VariableItem, 0, len(rows))
	for _, row := range rows {
		if name := colAt(row, 0); name != "" {
			_, tunable := findTunableIn(cfg.allow, name)
			vars = append(vars, VariableItem{name, colAt(row, 1), tunable})
		}
	}
	resp["target"], resp["variables"], resp["allowlist"], resp["tunable"] = target, vars, cfg.allow, cfg.allow
	writeJSON(w, 200, resp)
}

func (s *Server) setCatalogVariable(w http.ResponseWriter, r *http.Request, env catalog.Environment, reqTarget, name, rawVal string) {
	fam := engineFamily(env.Engine)
	cfg, ok := catVarSpecs[fam]
	if !ok {
		badReq(w, "unsupported engine")
		return
	}
	spec, ok := findTunableIn(cfg.allow, name)
	if !ok {
		badReq(w, "variable not allowlisted")
		return
	}
	norm, isEnum, vErr := validateTunableValue(spec, rawVal)
	if vErr != "" {
		badReq(w, vErr)
		return
	}
	sqlLit := norm
	if isEnum && !(fam == "cockroachdb" && (norm == "true" || norm == "false")) {
		sqlLit = "'" + norm + "'"
	}
	sql := fmt.Sprintf("SET CLUSTER SETTING %s = %s;", spec.Name, sqlLit)
	if fam != "cockroachdb" {
		sql = fmt.Sprintf("\\set ON_ERROR_STOP on\nALTER SYSTEM SET %s = %s;\nSELECT pg_reload_conf();", spec.Name, sqlLit)
	}
	if target, _, ok := s.execCatalogDB(w, r, env, reqTarget, cfg.db, sql, false, ""); ok {
		writeJSON(w, 200, map[string]any{"ok": true, "env": env.ID, "target": target, "name": spec.Name, "value": norm})
	}
}
