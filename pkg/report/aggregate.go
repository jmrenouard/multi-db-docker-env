package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type SuiteSummary struct {
	Title, File, Status string
	Passed, Failed      int
}

type AggregateResult struct {
	GeneratedAt          time.Time      `json:"generated_at"`
	ReportsDir           string         `json:"reports_dir"`
	TotalPass, TotalFail int
	Suites               []SuiteSummary `json:"suites"`
	OutHTML, LatestHTML  string
}

var (
	titleRe  = regexp.MustCompile(`(?is)<title>([^<]+)</title>`)
	stPassRe = regexp.MustCompile(`status['"]?\s*[:=]\s*['"]?(PASS|PASSED|SUCCESS)\b`)
	stFailRe = regexp.MustCompile(`status['"]?\s*[:=]\s*['"]?(FAIL|FAILED)\b`)
	wdPassRe = regexp.MustCompile(`\b(PASSED|SUCCESS)\b`)
	wdFailRe = regexp.MustCompile(`\b(FAILED|FAILURE)\b`)
	aggTmpl  = template.Must(template.New("a").Parse(`<!DOCTYPE html><html lang="en"><head><meta charset="UTF-8"><title>Consolidated Multi-DB Test Report</title><style>body{font-family:sans-serif;background:#0f172a;color:#f1f5f9}table{width:100%;border-collapse:collapse}th,td{padding:6px;border-bottom:1px solid #334155;text-align:left}.PASS{color:#34d399}.FAIL{color:#f87171}a{color:#38bdf8}</style></head><body><h1>Consolidated Multi-DB Test Report</h1><p>{{.GeneratedAt.Format "2006-01-02 15:04:05 UTC"}} | Pass: <b class="PASS">{{.TotalPass}}</b> | Fail: <b class="FAIL">{{.TotalFail}}</b></p><table><thead><tr><th>Suite</th><th>File</th><th>Pass</th><th>Fail</th><th>Status</th><th>Action</th></tr></thead><tbody>{{range .Suites}}<tr><td>{{.Title}}</td><td>{{.File}}</td><td>{{.Passed}}</td><td>{{.Failed}}</td><td class="{{.Status}}">{{.Status}}</td><td><a href="{{.File}}" target="_blank" rel="noopener noreferrer">View</a></td></tr>{{else}}<tr><td colspan="6">No individual reports found.</td></tr>{{end}}</tbody></table></body></html>`))
)

// AggregateOffline scans reportsDir without Docker probes and writes consolidated HTML/JSON reports.
func AggregateOffline(dir, htmlOut, jsonOut string) (*AggregateResult, error) {
	if strings.TrimSpace(dir) == "" {
		dir = "reports"
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	res := &AggregateResult{GeneratedAt: time.Now().UTC(), ReportsDir: dir, Suites: []SuiteSummary{}}
	absH, _ := filepath.Abs(htmlOut)
	absJ, _ := filepath.Abs(jsonOut)
	entries, rErr := os.ReadDir(absDir)
	if rErr != nil && !os.IsNotExist(rErr) {
		return nil, rErr
	}
	if evalDir, eErr := filepath.EvalSymlinks(absDir); rErr == nil && eErr == nil {
		var htmls, jsons []string
		for _, e := range entries {
			n, full, low := e.Name(), filepath.Join(absDir, e.Name()), strings.ToLower(e.Name())
			if e.IsDir() || e.Type()&os.ModeSymlink != 0 || !inDir(full, evalDir) || (htmlOut != "" && full == absH) || (jsonOut != "" && full == absJ) {
				continue
			}
			if strings.HasSuffix(low, ".html") && !strings.Contains(low, "aggregated") {
				htmls = append(htmls, n)
			} else if strings.HasSuffix(low, ".json") {
				jsons = append(jsons, n)
			}
		}
		sort.Strings(htmls)
		sort.Strings(jsons)
		used := map[string]bool{}
		for _, n := range htmls {
			s, ok := readHTML(filepath.Join(absDir, n), n)
			if !ok {
				continue
			}
			pair := strings.TrimSuffix(n, filepath.Ext(n)) + ".json"
			if inDir(filepath.Join(absDir, pair), evalDir) {
				if js, jOK := readJSON(filepath.Join(absDir, pair), pair); jOK {
					s.Passed, s.Failed, used[pair] = js.Passed, js.Failed, true
				}
			}
			addSuite(res, s)
		}
		for _, n := range jsons {
			if !used[n] {
				if s, ok := readJSON(filepath.Join(absDir, n), n); ok {
					addSuite(res, s)
				}
			}
		}
	}
	var buf bytes.Buffer
	if err := aggTmpl.Execute(&buf, res); err != nil {
		return nil, err
	}
	targets := []string{htmlOut}
	if htmlOut == "" {
		res.OutHTML = filepath.Join(dir, fmt.Sprintf("test_all_aggregated_%s.html", res.GeneratedAt.Format("20060102_150405")))
		res.LatestHTML = filepath.Join(dir, "latest_aggregated_report.html")
		targets = []string{res.OutHTML, res.LatestHTML}
	} else {
		res.OutHTML = htmlOut
	}
	for _, p := range targets {
		if err := saveFile(p, buf.Bytes()); err != nil {
			return nil, err
		}
	}
	if jsonOut != "" {
		b, err := json.MarshalIndent(res, "", "  ")
		if err != nil || saveFile(jsonOut, b) != nil {
			return nil, err
		}
	}
	return res, nil
}

func inDir(p, evalDir string) bool {
	fi, err := os.Lstat(p)
	if err != nil || fi.Mode()&os.ModeSymlink != 0 || !fi.Mode().IsRegular() {
		return false
	}
	r, err := filepath.EvalSymlinks(p)
	return err == nil && strings.HasPrefix(r, strings.TrimRight(evalDir, string(filepath.Separator))+string(filepath.Separator))
}

func readHTML(p, file string) (SuiteSummary, bool) {
	raw, err := os.ReadFile(p)
	if err != nil {
		return SuiteSummary{}, false
	}
	txt, title := string(raw), file
	if m := titleRe.FindStringSubmatch(txt); len(m) > 1 && strings.TrimSpace(html.UnescapeString(m[1])) != "" {
		title = strings.TrimSpace(html.UnescapeString(m[1]))
	}
	pf, ff := len(stPassRe.FindAllStringIndex(txt, -1)), len(stFailRe.FindAllStringIndex(txt, -1))
	if pf == 0 && ff == 0 {
		pf, ff = len(wdPassRe.FindAllStringIndex(txt, -1)), len(wdFailRe.FindAllStringIndex(txt, -1))
	}
	return SuiteSummary{Title: title, File: file, Passed: pf, Failed: ff}, true
}

func readJSON(p, file string) (SuiteSummary, bool) {
	raw, err := os.ReadFile(p)
	if err != nil {
		return SuiteSummary{}, false
	}
	var d map[string]any
	if json.Unmarshal(raw, &d) != nil {
		return SuiteSummary{}, false
	}
	title := file
	for _, k := range []string{"title", "name", "suite"} {
		if s, _ := d[k].(string); strings.TrimSpace(s) != "" {
			title = strings.TrimSpace(s)
			break
		}
	}
	pf, ff := intAt(d, "passed", "pass"), intAt(d, "failed", "fail")
	if sum, ok := d["summary"].(map[string]any); pf == 0 && ff == 0 && ok {
		pf, ff = intAt(sum, "passed_steps", "healthy_clusters"), intAt(sum, "failed_steps")
		if ff == 0 && intAt(sum, "total_steps") == 0 && intAt(sum, "total_clusters") > pf {
			ff = intAt(sum, "total_clusters") - pf
		}
	}
	return SuiteSummary{Title: title, File: file, Passed: pf, Failed: ff}, true
}

func intAt(m map[string]any, keys ...string) int {
	for _, k := range keys {
		if v, ok := m[k].(float64); ok {
			return int(v)
		}
	}
	return 0
}

func addSuite(r *AggregateResult, s SuiteSummary) {
	s.Status = "INFO"
	if s.Failed > 0 {
		s.Status = "FAIL"
	} else if s.Passed > 0 {
		s.Status = "PASS"
	}
	r.TotalPass, r.TotalFail, r.Suites = r.TotalPass+s.Passed, r.TotalFail+s.Failed, append(r.Suites, s)
}

func saveFile(p string, b []byte) error {
	if d := filepath.Dir(p); d != "" && d != "." {
		if err := os.MkdirAll(d, 0755); err != nil {
			return err
		}
	}
	return os.WriteFile(p, b, 0644)
}
