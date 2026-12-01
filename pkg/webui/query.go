package webui

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

const (
	probeHeader = "__mdb_host\t__mdb_ro"
	probeSQL    = "SELECT @@hostname AS __mdb_host, @@read_only AS __mdb_ro;\n"
)

// QueryRequest requests SQL execution against one allowlisted cluster target.
type QueryRequest struct {
	Target   string `json:"target"`
	Database string `json:"database"`
	SQL      string `json:"sql"`
}

// QueryResponse returns structured columns, rows, routing metadata, and errors.
type QueryResponse struct {
	OK        bool       `json:"ok"`
	Target    string     `json:"target"`
	Hostname  string     `json:"hostname"`
	ReadOnly  bool       `json:"read_only"`
	Columns   []string   `json:"columns"`
	Rows      [][]string `json:"rows"`
	RowCount  int        `json:"row_count"`
	Truncated bool       `json:"truncated"`
	ElapsedMS int64      `json:"elapsed_ms"`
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
	if _, ok := s.routes[req.Target]; !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid target"})
		return
	}
	sqlText := strings.TrimSpace(req.SQL)
	if sqlText == "" || len(sqlText) > 64<<10 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "sql must be 1..65536 bytes"})
		return
	}
	db := strings.TrimSpace(req.Database)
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
	out, se, code, err := s.execMySQL(ctx, req.Target, db, payload)
	elapsed := time.Since(start).Milliseconds()
	host, ro, cols, rows, trunc := parseBatchOutput(out, s.cfg.MaxRows)
	resp := QueryResponse{
		OK: err == nil && code == 0, Target: req.Target, Hostname: host, ReadOnly: ro,
		Columns: cols, Rows: rows, RowCount: len(rows), Truncated: trunc, ElapsedMS: elapsed,
	}
	if !resp.OK {
		resp.Error = s.redact(errMsg(se, err))
	}
	writeJSON(w, http.StatusOK, resp)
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
