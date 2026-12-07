package webui

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
)

const (
	probeHeader = "__mdb_host\t__mdb_ro"
	probeSQL    = "SELECT @@hostname AS __mdb_host, @@read_only AS __mdb_ro;\n"
)

// QueryRequest requests SQL execution against one allowlisted cluster target.
type QueryRequest struct {
	Env      string `json:"env"`
	Target   string `json:"target"`
	Database string `json:"database"`
	SQL      string `json:"sql"`
}

// QueryResponse returns structured columns, rows, routing metadata, and errors.
type QueryResponse struct {
	OK        bool       `json:"ok"`
	Target    string     `json:"target"`
	Engine    string     `json:"engine,omitempty"`
	Hostname  string     `json:"hostname"`
	ReadOnly  bool       `json:"read_only"`
	Columns   []string   `json:"columns"`
	Rows      [][]string `json:"rows"`
	RowCount  int        `json:"row_count"`
	Truncated bool       `json:"truncated"`
	ElapsedMS int64      `json:"elapsed_ms"`
	RawOutput string     `json:"raw_output,omitempty"`
	Error     string     `json:"error"`
}

func (s *Server) handleQuery(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodPost) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 128<<10)
	var req QueryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	sqlText := strings.TrimSpace(req.SQL)
	if sqlText == "" || len(sqlText) > 64<<10 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "sql must be 1..65536 bytes"})
		return
	}
	reqEnv := strings.TrimSpace(req.Env)
	if reqEnv == "" {
		reqEnv = s.profile.Env
	}
	env, found := catalog.DefaultCatalog().Lookup(reqEnv)
	customProf := s.cfg.Profile != nil && strings.EqualFold(reqEnv, s.profile.Env) && !found
	if !customProf && (!found || env.Status != catalog.StatusActive) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown or EOL environment"})
		return
	}
	db := strings.TrimSpace(req.Database)
	if customProf || env.ID == "innodb" || env.ID == "innodb97" {
		prof, routes := s.profile, s.routes
		if !customProf && !strings.EqualFold(s.profile.Env, env.ID) {
			prof = DefaultProfiles()[env.ID]
			routes = map[string]targetRoute{}
			for _, rt := range prof.routes() {
				routes[rt.ID] = rt
			}
		}
		if _, ok := routes[req.Target]; !ok {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid target"})
			return
		}
		if db != "" && !validDBName.MatchString(db) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid database name"})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), s.cfg.QueryTimeout)
		defer cancel()
		payload := probeSQL + sqlText + "\n"
		if !strings.HasSuffix(sqlText, ";") {
			payload += ";\n"
		}
		start := time.Now()
		out, se, code, err := s.execMySQLRoutes(ctx, prof, routes, req.Target, db, payload)
		elapsed := time.Since(start).Milliseconds()
		host, ro, cols, rows, trunc := parseBatchOutput(out, s.cfg.MaxRows)
		resp := QueryResponse{OK: err == nil && code == 0, Target: req.Target, Engine: "mysql", Hostname: host, ReadOnly: ro, Columns: cols, Rows: rows, RowCount: len(rows), Truncated: trunc, ElapsedMS: elapsed}
		if !resp.OK {
			resp.Error = s.redact(errMsg(se, err))
		}
		writeJSON(w, http.StatusOK, resp)
		return
	}
	if db != "" && !validSolDBName.MatchString(db) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid database name"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), s.cfg.QueryTimeout)
	defer cancel()
	targetCtr := s.resolveCatalogQueryTarget(ctx, env, req.Target)
	if targetCtr == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid target"})
		return
	}
	sq := s.execSolutionQuery(ctx, env, targetCtr, db, sqlText)
	writeJSON(w, http.StatusOK, QueryResponse{OK: sq.OK, Target: targetCtr, Engine: sq.Engine, Hostname: targetCtr, Columns: sq.Columns, Rows: sq.Rows, RowCount: sq.RowCount, Truncated: sq.Truncated, ElapsedMS: sq.ElapsedMS, RawOutput: sq.RawOutput, Error: sq.Error})
}

func (s *Server) resolveCatalogQueryTarget(ctx context.Context, env catalog.Environment, reqTarget string) string {
	t := strings.TrimSpace(reqTarget)
	if t == "" {
		return ""
	}
	all, _ := s.listDockerContainers(ctx)
	if ctrs := matchEnvContainers(env, all); len(ctrs) > 0 {
		if c, ok := findEnvContainer(ctrs, t); ok && c.State == "running" && c.Kind != "infra" && isQueryableContainer(c) {
			return c.Name
		}
		return ""
	}
	if env.Container != "" && t == env.Container {
		return t
	}
	for _, nd := range env.Nodes {
		if nd.Container == t || nd.ID == t {
			return t
		}
	}
	for _, px := range env.Proxies {
		if px.Container == t && strings.EqualFold(px.Container, "pgpool") {
			return t
		}
	}
	return ""
}

func parseBatchOutput(raw []byte, maxRows int) (host string, ro bool, cols []string, rows [][]string, trunc bool) {
	cols, rows = []string{}, [][]string{}
	lines := splitNonEmptyLines(string(raw))
	if len(lines) >= 2 && lines[0] == probeHeader {
		if p := strings.Split(lines[1], "\t"); len(p) >= 2 {
			host, ro = p[0], p[1] == "1"
		}
		lines = lines[2:]
	}
	if len(lines) == 0 {
		return host, ro, cols, rows, false
	}
	cols = splitBatchRow(lines[0])
	for _, line := range lines[1:] {
		if len(rows) >= maxRows {
			trunc = true
			break
		}
		rows = append(rows, splitBatchRow(line))
	}
	return host, ro, cols, rows, trunc
}

func splitBatchRow(line string) []string {
	parts := strings.Split(line, "\t")
	for i, p := range parts {
		parts[i] = unescapeBatchCell(p)
	}
	return parts
}

func unescapeBatchCell(s string) string {
	if !strings.ContainsRune(s, '\\') {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			switch s[i] {
			case 't':
				b.WriteByte('\t')
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case '\\':
				b.WriteByte('\\')
			default:
				b.WriteByte('\\')
				b.WriteByte(s[i])
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
