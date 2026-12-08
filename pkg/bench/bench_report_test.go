package bench

import (
	"strings"
	"testing"
)

func TestParsePgbenchAndMongoOutput(t *testing.T) {
	pgRaw := `pgbench (17.2)
transaction type: <builtin: TPC-B (sort of)>
scaling factor: 1
number of clients: 4
duration: 10 s
number of transactions actually processed: 4120
failed transactions: 3
latency average = 9.701 ms
tps = 411.825410 (without initial connection time)
`
	pg, err := ParsePgbenchOutput(pgRaw)
	if err != nil || pg.TPS != 411.825410 || pg.LatencyMS.Avg != 9.701 || pg.TotalEvents != 4120 || pg.Errors != 3 || pg.DurationSec != 10 {
		t.Fatalf("pgbench parse mismatch: %+v err=%v", pg, err)
	}
	if pgFail, err := ParsePgbenchOutput("number of transactions actually processed: 0\nfailed transactions: 12\ntps = 0\n"); err != nil || pgFail.Errors != 12 {
		t.Fatalf("pgFail=%+v err=%v", pgFail, err)
	}
	if _, err := ParsePgbenchOutput("no metrics"); err == nil {
		t.Fatal("want pg error")
	}

	mgRaw := "\x1b[0;32m✅ Benchmark completed!\x1b[0m\n  Total Ops : 4500\n  Elapsed   : 10.02s\n  QPS/OPS   : 449.10 ops/sec\n"
	if mg, err := ParseMongoBenchOutput(mgRaw); err != nil || mg.TotalEvents != 4500 || mg.DurationSec != 10.02 || mg.QPS != 449.10 {
		t.Fatalf("mg=%+v err=%v", mg, err)
	}
	if mgFail, err := ParseMongoBenchOutput("- **Error Count:** 7\nTotal Ops : 0\nQPS/OPS : 0\n"); err != nil || mgFail.Errors != 7 {
		t.Fatalf("mgFail=%+v err=%v", mgFail, err)
	}
	if _, err := ParseMongoBenchOutput(""); err == nil {
		t.Fatal("expected error for empty mongo output")
	}
}

func TestParsePGOptimizedCSV(t *testing.T) {
	csvData := "topology,suite,pg_scale,clients,duration_s,tps,qps,lat_avg_ms,lat_stddev_ms,lat_p95_ms,tx_committed,tx_failed,retries_40001,convergence_status,balance_drift,notes\n" +
		"pg17-standalone,A_single_rw,2,8,10,1200.5,N/A,6.4,1.1,12.2,12005,0,0,PASS_SINGLE_PRIMARY,0,ok\n" +
		"yt-cluster,A_single_rw,2,8,10,800.0,N/A,10.0,2.0,20.0,8000,1,4,PASS_CONVERGED,0,ok\n" +
		"yt-cluster,E_sysbench_oltp_rw,2,8,20,0,0,0,0,0,0,0,0,EXPECTED_LIMITATION_UNSUPPORTED,0,na\n" +
		"yt-cluster-async,A_single_rw,2,8,10,900.0,N/A,8.0,1.5,15.0,9000,0,0,FAIL_DIVERGENT,5,drift\n"

	r1, err := ParsePGOptimizedCSV(csvData, "pg17-standalone")
	if err != nil || len(r1.Suites) != 1 || r1.TPS != 1200.5 || r1.ConvergenceStatus != "PASS_SINGLE_PRIMARY" || r1.TotalEvents != 12005 {
		t.Fatalf("pg17 csv mismatch: %+v err=%v", r1, err)
	}
	if rm, err := ParsePGOptimizedCSV(csvData, "yt-cluster"); err != nil || rm.ConvergenceStatus != "PASS_CONVERGED" || rm.TPS != 800.0 {
		t.Fatalf("yt-cluster mixed unsupported/pass mismatch: %+v err=%v", rm, err)
	}
	r2, err := ParsePGOptimizedCSV(csvData, "yt-cluster,yt-cluster-async")
	if err != nil || len(r2.Suites) != 3 || r2.TPS != 850.0 || r2.LatencyMS.Avg != 9.0 || r2.Errors != 1 || r2.ConvergenceStatus != "FAIL_DIVERGENT" {
		t.Fatalf("yt csv mismatch: %+v err=%v", r2, err)
	}
	js, err := r2.ToJSON()
	if err != nil || !strings.Contains(js, `"convergence_status": "FAIL_DIVERGENT"`) {
		t.Fatalf("ToJSON failed: %v %s", err, js)
	}
	if _, err := ParsePGOptimizedCSV(csvData, "missing"); err == nil {
		t.Fatal("expected error for missing topology")
	}
	passCSV := "topology,suite,tps,convergence_status\np1,A,100,PASS\np1,E,0,EXPECTED_LIMITATION_UNSUPPORTED\np2,F,50,PASS_NETEM_10MS\np2,E,0,EXPECTED_LIMITATION_UNSUPPORTED\n"
	if r, err := ParsePGOptimizedCSV(passCSV, "p1"); err != nil || r.ConvergenceStatus != "PASS" {
		t.Fatalf("PASS=%+v err=%v", r, err)
	}
	if r, err := ParsePGOptimizedCSV(passCSV, "p2"); err != nil || r.ConvergenceStatus != "PASS_NETEM_10MS" {
		t.Fatalf("PASS_NETEM_10MS=%+v err=%v", r, err)
	}
}
