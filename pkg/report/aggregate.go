package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type SuiteSummary struct {
	Title  string `json:"title"`
	File   string `json:"file"`
	Status string `json:"status"`
	Passed int    `json:"passed"`
	Failed int    `json:"failed"`
}

type AggregateResult struct {
	GeneratedAt time.Time      `json:"generated_at"`
	ReportsDir  string         `json:"reports_dir"`
	TotalPass   int            `json:"total_pass"`
	TotalFail   int            `json:"total_fail"`
	Suites      []SuiteSummary `json:"suites"`
	OutHTML     string         `json:"out_html,omitempty"`
	LatestHTML  string         `json:"latest_html,omitempty"`
}

var (
	titleRe  = regexp.MustCompile(`(?is)<title>([^<]+)</title>`)
	stPassRe = regexp.MustCompile(`status['"]?\s*[:=]\s*['"]?(PASS|PASSED|SUCCESS)\b|badge-(?:PASS|HEALTHY)">(?:PASS|HEALTHY)<`)
	stFailRe = regexp.MustCompile(`status['"]?\s*[:=]\s*['"]?(FAIL|FAILED)\b|badge-(?:FAIL|UNHEALTHY)">(?:FAIL|UNHEALTHY)<`)
	wdPassRe = regexp.MustCompile(`\b(PASSED|SUCCESS)\b`)
	wdFailRe = regexp.MustCompile(`\b(FAILED|FAILURE)\b`)
	aggTmpl  = template.Must(template.New("a").Parse(`<!DOCTYPE html><html lang="en"><head><meta charset="UTF-8"><title>Consolidated Multi-DB Test Report</title></head><body><h1>Consolidated Multi-DB Test Report</h1><p>{{.GeneratedAt.Format "2006-01-02 15:04:05 UTC"}} | Pass: {{.TotalPass}} | Fail: {{.TotalFail}}</p><table><tr><th>Suite</th><th>File</th><th>Pass</th><th>Fail</th><th>Status</th><th>Action</th></tr>{{range .Suites}}<tr><td>{{.Title}}</td><td>{{.File}}</td><td>{{.Passed}}</td><td>{{.Failed}}</td><td>{{.Status}}</td><td><a href="{{.File}}" target="_blank" rel="noopener noreferrer">View</a></td></tr>{{else}}<tr><td colspan="6">No individual reports found.</td></tr>{{end}}</table></body></html>`))
)

// AggregateOffline scans dir without Docker probes and writes consolidated HTML/JSON reports.
func AggregateOffline(dir, htmlOut, jsonOut string) (*AggregateResult, error) {
	if strings.TrimSpace(dir) == "" {
		dir = "reports"
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	abs := func(s string) string {
		if s == "" { return "" }
		p, _ := filepath.Abs(s)
		return p
	}
	absH, absJ := abs(htmlOut), abs(jsonOut)
	if absH != "" && absH == absJ {
		return nil, fmt.Errorf("distinct --html/--json: %s", htmlOut)
	}
	res := &AggregateResult{GeneratedAt: time.Now().UTC(), ReportsDir: dir, Suites: []SuiteSummary{}}
	entries, rErr := os.ReadDir(absDir)
	if rErr != nil && !os.IsNotExist(rErr) {
		return nil, rErr
	}
	if ev, eErr := filepath.EvalSymlinks(absDir); rErr == nil && eErr == nil {
		var htmls, jsons []string
		for _, e := range entries {
			n, full, low := e.Name(), filepath.Join(absDir, e.Name()), strings.ToLower(e.Name())
			if e.IsDir() || e.Type()&os.ModeSymlink != 0 || !inDir(full, ev) || full == absH || full == absJ || strings.Contains(low, "aggregated") {
				continue
			}
			if strings.HasSuffix(low, ".html") { htmls = append(htmls, n) } else if strings.HasSuffix(low, ".json") { jsons = append(jsons, n) }
		}
		sort.Strings(htmls)
		sort.Strings(jsons)
		used := map[string]bool{}
		for _, n := range htmls {
			s, ok := readHTML(filepath.Join(absDir, n), n)
			if !ok { continue }
			pair := strings.TrimSuffix(n, filepath.Ext(n)) + ".json"
			if jp := filepath.Join(absDir, pair); inDir(jp, ev) {
				if js, jOK := readJSON(jp, pair); jOK { s.Passed, s.Failed, used[pair] = js.Passed, js.Failed, true }
			}
			addSuite(res, s)
		}
		for _, n := range jsons {
			if !used[n] {
				if s, ok := readJSON(filepath.Join(absDir, n), n); ok { addSuite(res, s) }
			}
		}
	}
	var buf bytes.Buffer
	if err := aggTmpl.Execute(&buf, res); err != nil { return nil, err }
	targets := []string{htmlOut}
	if htmlOut == "" {
		res.OutHTML = filepath.Join(dir, fmt.Sprintf("test_all_aggregated_%s.html", res.GeneratedAt.Format("20060102_150405")))
		res.LatestHTML = filepath.Join(dir, "latest_aggregated_report.html")
		targets = []string{res.OutHTML, res.LatestHTML}
	} else { res.OutHTML = htmlOut }
	for _, p := range targets {
		if err := saveFile(p, buf.Bytes()); err != nil { return nil, err }
	}
	if jsonOut != "" {
		b, err := json.MarshalIndent(res, "", "  ")
		if err != nil { return nil, err }
		if err := saveFile(jsonOut, b); err != nil { return nil, err }
	}
	return res, nil
}

func inDir(p, ev string) bool {
	fi, err := os.Lstat(p)
	if err != nil || fi.Mode()&os.ModeSymlink != 0 || !fi.Mode().IsRegular() { return false }
	r, err := filepath.EvalSymlinks(p)
	return err == nil && strings.HasPrefix(r, strings.TrimRight(ev, string(filepath.Separator))+string(filepath.Separator))
}

func readCap(p string) ([]byte, error) {
	f, err := os.Open(p)
	if err != nil { return nil, err }
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, 16<<20))
}

func readHTML(p, file string) (SuiteSummary, bool) {
	raw, err := readCap(p)
	if err != nil { return SuiteSummary{}, false }
	txt, title := string(raw), file
	if m := titleRe.FindStringSubmatch(txt); len(m) > 1 {
		if t := strings.TrimSpace(html.UnescapeString(m[1])); t != "" { title = t }
	}
	pf, ff := len(stPassRe.FindAllStringIndex(txt, -1)), len(stFailRe.FindAllStringIndex(txt, -1))
	if pf == 0 && ff == 0 { pf, ff = len(wdPassRe.FindAllStringIndex(txt, -1)), len(wdFailRe.FindAllStringIndex(txt, -1)) }
	return SuiteSummary{Title: title, File: file, Passed: pf, Failed: ff}, true
}

func readJSON(p, file string) (SuiteSummary, bool) {
	raw, err := readCap(p)
	if err != nil { return SuiteSummary{}, false }
	var d map[string]any
	if json.Unmarshal(raw, &d) != nil { return SuiteSummary{}, false }
	if _, s := d["suites"]; s {
		if _, g := d["generated_at"]; g { return SuiteSummary{}, false }
	}
	title := file
	for _, k := range []string{"title", "name", "suite"} {
		if s, _ := d[k].(string); strings.TrimSpace(s) != "" { title = strings.TrimSpace(s); break }
	}
	pf, ff := intAt(d, "passed", "pass"), intAt(d, "failed", "fail")
	if sum, ok := d["summary"].(map[string]any); pf == 0 && ff == 0 && ok {
		if intAt(sum, "total_steps") > 0 || intAt(sum, "passed_steps") > 0 {
			pf, ff = intAt(sum, "passed_steps"), intAt(sum, "failed_steps")
		} else if tot := intAt(sum, "total_clusters"); tot > 0 {
			pf = intAt(sum, "healthy_clusters")
			if tot > pf { ff = tot - pf }
		}
	}
	return SuiteSummary{Title: title, File: file, Passed: pf, Failed: ff}, true
}

func intAt(m map[string]any, keys ...string) int {
	for _, k := range keys {
		if v, ok := m[k].(float64); ok { return int(v) }
	}
	return 0
}

func addSuite(r *AggregateResult, s SuiteSummary) {
	s.Status = "INFO"
	if s.Failed > 0 { s.Status = "FAIL" } else if s.Passed > 0 { s.Status = "PASS" }
	r.TotalPass, r.TotalFail, r.Suites = r.TotalPass+s.Passed, r.TotalFail+s.Failed, append(r.Suites, s)
}

func saveFile(p string, b []byte) error {
	d := filepath.Dir(p)
	if d != "" && d != "." {
		if err := os.MkdirAll(d, 0755); err != nil { return err }
	}
	if fi, err := os.Lstat(p); err == nil && fi.Mode()&os.ModeSymlink != 0 { return fmt.Errorf("symlink: %s", p) }
	t, err := os.CreateTemp(d, ".agg-*")
	if err != nil { return err }
	n := t.Name()
	defer os.Remove(n)
	if _, err = t.Write(b); err == nil {
		if err = t.Chmod(0644); err == nil { err = t.Close() }
	}
	if err != nil { _ = t.Close(); return err }
	return os.Rename(n, p)
}
