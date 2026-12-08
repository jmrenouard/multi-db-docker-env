package bench

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// BenchSuiteResult captures one workload/suite row from multi-suite runners.
type BenchSuiteResult struct {
	Topology          string  `json:"topology,omitempty"`
	Suite             string  `json:"suite"`
	TPS               float64 `json:"tps"`
	QPS               float64 `json:"qps,omitempty"`
	LatAvgMS          float64 `json:"lat_avg_ms,omitempty"`
	LatP95MS          float64 `json:"lat_p95_ms,omitempty"`
	TxCommitted       int64   `json:"tx_committed,omitempty"`
	TxFailed          int64   `json:"tx_failed,omitempty"`
	ConvergenceStatus string  `json:"convergence_status,omitempty"`
	Notes             string  `json:"notes,omitempty"`
}

// BenchReport represents unified mdb bench --json telemetry across all engines.
type BenchReport struct {
	Env               string             `json:"env"`
	Engine            string             `json:"engine"`
	Strategy          string             `json:"strategy"`
	Workload          string             `json:"workload"`
	Threads           int                `json:"threads"`
	DurationSec       float64            `json:"duration_sec"`
	TPS               float64            `json:"tps"`
	QPS               float64            `json:"qps"`
	LatencyMS         LatencyMetrics     `json:"latency_ms"`
	TotalEvents       int64              `json:"total_events"`
	Errors            int64              `json:"errors"`
	ConvergenceStatus string             `json:"convergence_status,omitempty"`
	Suites            []BenchSuiteResult `json:"suites,omitempty"`
	RawOutput         string             `json:"raw_output,omitempty"`
	Timestamp         string             `json:"timestamp"`
}

// ToJSON serializes BenchReport as indented JSON.
func (r *BenchReport) ToJSON() (string, error) {
	b, err := json.MarshalIndent(r, "", "  ")
	return string(b), err
}

var (
	ansiRe      = regexp.MustCompile(`\x1b\[[0-9;]*m`)
	pgTPSRe     = regexp.MustCompile(`tps\s*=\s*([\d.]+)`)
	pgLatAvgRe  = regexp.MustCompile(`latency average\s*=\s*([\d.]+)\s*ms`)
	pgTxRe      = regexp.MustCompile(`number of transactions actually processed:\s*(\d+)`)
	pgFailRe    = regexp.MustCompile(`(?:failed transactions|number of transactions failed):\s*(\d+)`)
	pgDurRe     = regexp.MustCompile(`duration:\s*([\d.]+)\s*s`)
	mongoOpsRe  = regexp.MustCompile(`Total Ops\s*:\s*(\d+)`)
	mongoElapRe = regexp.MustCompile(`Elapsed\s*:\s*([\d.]+)s`)
	mongoQPSRe  = regexp.MustCompile(`QPS/OPS\s*:\s*([\d.]+)`)
	mongoErrRe  = regexp.MustCompile(`Error Count(?::\*\*|\s*:)\s*(\d+)`)
)

// ParsePgbenchOutput extracts throughput, latency, and transaction counts from pgbench output.
func ParsePgbenchOutput(raw string) (*BenchReport, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, fmt.Errorf("empty pgbench output")
	}
	r := &BenchReport{
		Workload:    "tpcb-like",
		DurationSec: matchFloat(pgDurRe, raw),
		TPS:         matchFloat(pgTPSRe, raw),
		TotalEvents: matchInt(pgTxRe, raw),
		Errors:      matchInt(pgFailRe, raw),
		LatencyMS:   LatencyMetrics{Avg: matchFloat(pgLatAvgRe, raw)},
		RawOutput:   raw,
	}
	if r.TPS == 0 && r.TotalEvents == 0 && r.Errors == 0 {
		return nil, fmt.Errorf("no valid pgbench metrics found in output")
	}
	return r, nil
}

// ParseMongoBenchOutput extracts metrics from test_perf_mongo.sh output.
func ParseMongoBenchOutput(raw string) (*BenchReport, error) {
	clean := ansiRe.ReplaceAllString(raw, "")
	if strings.TrimSpace(clean) == "" {
		return nil, fmt.Errorf("empty mongo benchmark output")
	}
	qps, ops, errs := matchFloat(mongoQPSRe, clean), matchInt(mongoOpsRe, clean), matchInt(mongoErrRe, clean)
	if qps == 0 && ops == 0 && errs == 0 {
		return nil, fmt.Errorf("no valid mongo benchmark metrics found in output")
	}
	return &BenchReport{
		Workload:    "mongo_light",
		DurationSec: matchFloat(mongoElapRe, clean),
		TPS:         qps,
		QPS:         qps,
		TotalEvents: ops,
		Errors:      errs,
		RawOutput:   clean,
	}, nil
}

// ParsePGOptimizedCSV parses benchmark_optimized.csv rows matching targetTopo (comma-separated or empty for all).
func ParsePGOptimizedCSV(csvData, targetTopo string) (*BenchReport, error) {
	cr := csv.NewReader(strings.NewReader(csvData))
	rows, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("no benchmark rows in CSV")
	}
	idx := map[string]int{}
	for i, h := range rows[0] {
		idx[strings.TrimSpace(h)] = i
	}
	want := map[string]bool{}
	for _, t := range strings.Split(targetTopo, ",") {
		if t = strings.TrimSpace(t); t != "" {
			want[t] = true
		}
	}
	col := func(row []string, k string) string {
		if i, ok := idx[k]; ok && i < len(row) {
			return strings.TrimSpace(row[i])
		}
		return ""
	}
	pf := func(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v }
	pi := func(s string) int64 { v, _ := strconv.ParseInt(s, 10, 64); return v }

	rep := &BenchReport{Workload: "pg-optimized"}
	var tpsSum, qpsSum, avgSum, p95Sum float64
	var activeN, qpsN int
	sev := map[string]int{
		"EXPECTED_LIMITATION_UNSUPPORTED": 1,
		"PASS":                            2, "PASS_SINGLE_PRIMARY": 2, "PASS_CONVERGED": 3,
		"EXPECTED_LIMITATION_LOST_UPDATE": 4, "EXPECTED_LIMITATION_DIVERGED": 5,
		"DIVERGED": 6, "FAIL_DIVERGENT": 7,
	}
	bestConv, bestSev := "", 0
	for _, row := range rows[1:] {
		topo := col(row, "topology")
		if len(want) > 0 && !want[topo] {
			continue
		}
		sr := BenchSuiteResult{
			Topology: topo, Suite: col(row, "suite"),
			TPS: pf(col(row, "tps")), QPS: pf(col(row, "qps")),
			LatAvgMS: pf(col(row, "lat_avg_ms")), LatP95MS: pf(col(row, "lat_p95_ms")),
			TxCommitted: pi(col(row, "tx_committed")), TxFailed: pi(col(row, "tx_failed")),
			ConvergenceStatus: col(row, "convergence_status"), Notes: col(row, "notes"),
		}
		rep.Suites = append(rep.Suites, sr)
		rep.TotalEvents += sr.TxCommitted
		rep.Errors += sr.TxFailed
		rep.DurationSec += pf(col(row, "duration_s"))
		if sr.TPS > 0 || sr.LatAvgMS > 0 {
			tpsSum += sr.TPS
			avgSum += sr.LatAvgMS
			p95Sum += sr.LatP95MS
			activeN++
		}
		if sr.QPS > 0 {
			qpsSum += sr.QPS
			qpsN++
		}
		s := sev[sr.ConvergenceStatus]
		if s == 0 && strings.HasPrefix(sr.ConvergenceStatus, "PASS_") {
			s = 2
		}
		if s > bestSev || (bestConv == "" && sr.ConvergenceStatus != "") {
			bestConv, bestSev = sr.ConvergenceStatus, s
		}
	}
	if len(rep.Suites) == 0 {
		return nil, fmt.Errorf("no rows matched topology %q in CSV", targetTopo)
	}
	if activeN > 0 {
		rep.TPS = tpsSum / float64(activeN)
		rep.LatencyMS.Avg = avgSum / float64(activeN)
		rep.LatencyMS.P95 = p95Sum / float64(activeN)
	}
	if qpsN > 0 {
		rep.QPS = qpsSum / float64(qpsN)
	}
	rep.ConvergenceStatus = bestConv
	return rep, nil
}
