package webui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func doReq(h http.Handler, m, p, b string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(m, p, strings.NewReader(b)))
	return rec
}

func pollJob(t *testing.T, h http.Handler, id string) Job {
	t.Helper()
	var job Job
	for dl := time.Now().Add(3 * time.Second); time.Now().Before(dl); time.Sleep(15 * time.Millisecond) {
		_ = json.Unmarshal(doReq(h, http.MethodGet, "/api/jobs/"+id, "").Body.Bytes(), &job)
		if job.Status != "running" {
			return job
		}
	}
	return job
}

func TestDatasetsDiscoveryInjectAndConflict(t *testing.T) {
	tmp := t.TempDir()
	for _, rel := range []string{"sakila/sakila-mv-schema.sql", "sakila/sakila-mv-data.sql", "employees/objects.sql"} {
		p := filepath.Join(tmp, rel)
		_ = os.MkdirAll(filepath.Dir(p), 0755)
		_ = os.WriteFile(p, []byte("SELECT 1;\n"), 0644)
	}
	gate, mu := make(chan struct{}), sync.Mutex{}
	var cmds, stdins []string
	r := &mockRunner{fn: func(_ context.Context, stdin []byte, name string, args ...string) ([]byte, []byte, int, error) {
		mu.Lock()
		cmds, stdins = append(cmds, name+" "+strings.Join(args, " ")), append(stdins, string(stdin))
		mu.Unlock()
		switch s := string(stdin); {
		case strings.Contains(s, "SOURCE sakila-mv-schema.sql"):
			<-gate
		case strings.Contains(s, "SELECT @@read_only"):
			return []byte("@@read_only\n0\n"), nil, 0, nil
		case strings.Contains(s, "SHOW DATABASES"):
			return []byte("Database\nsakila\nemployees\n"), nil, 0, nil
		}
		return []byte("OK\n"), nil, 0, nil
	}}
	h := NewServer(Config{Env: "innodb", TestDBDir: tmp, Runner: r}).Handler()

	var ds DatasetsResponse
	rec := doReq(h, http.MethodGet, "/api/datasets", "")
	_ = json.Unmarshal(rec.Body.Bytes(), &ds)
	if rec.Code != 200 || len(ds.Datasets) != 4 || !ds.Datasets[0].Available || len(ds.Datasets[0].NodesPresent) != 3 || ds.Datasets[1].Available {
		t.Fatalf("datasets: %+v", ds.Datasets)
	}
	for _, bad := range []string{"../etc/passwd", "employees", "sakila;rm"} {
		if c := doReq(h, http.MethodPost, "/api/datasets/inject", `{"dataset":"`+bad+`"}`).Code; c != 400 {
			t.Fatalf("%s: %d", bad, c)
		}
	}
	var job Job
	rec = doReq(h, http.MethodPost, "/api/datasets/inject", `{"dataset":"sakila"}`)
	_ = json.Unmarshal(rec.Body.Bytes(), &job)
	if rec.Code != http.StatusAccepted || doReq(h, http.MethodPost, "/api/datasets/inject", `{"dataset":"sakila"}`).Code != http.StatusConflict {
		t.Fatalf("inject/dup failed: %d", rec.Code)
	}
	close(gate)
	if job = pollJob(t, h, job.ID); job.Status != "succeeded" || len(job.NodesVerified) != 3 {
		t.Fatalf("sakila: %+v", job)
	}
	mu.Lock()
	allCmds, allIn := strings.Join(cmds, "\n"), strings.Join(stdins, "\n")
	cmds = nil
	mu.Unlock()
	if !strings.Contains(allCmds, "docker cp") || !strings.Contains(allCmds, "--commands") || !strings.Contains(allIn, "SOURCE sakila-mv-data.sql") {
		t.Fatalf("cmds: %s", allCmds)
	}
	if doReq(h, http.MethodGet, "/api/jobs/missing", "").Code != 404 {
		t.Fatal("want 404")
	}
	var objJob Job
	_ = json.Unmarshal(doReq(h, http.MethodPost, "/api/datasets/inject", `{"dataset":"employees_objects"}`).Body.Bytes(), &objJob)
	if objJob = pollJob(t, h, objJob.ID); objJob.Status != "succeeded" {
		t.Fatalf("objects: %+v", objJob)
	}
	mu.Lock()
	if strings.Contains(strings.Join(cmds, "\n"), "docker cp") {
		t.Fatalf("objects used docker cp: %v", cmds)
	}
	mu.Unlock()
}

func TestDatasetsMultiEnvDiscoveryInjectAndValidation(t *testing.T) {
	tmp, has := t.TempDir(), strings.Contains
	for _, d := range []string{"sakila", "postgresql", "employees"} {
		_ = os.MkdirAll(filepath.Join(tmp, d), 0755)
	}
	wf := func(f string) { _ = os.WriteFile(filepath.Join(tmp, f), []byte("1\n"), 0644) }
	for _, f := range []string{"sakila/sakila-mv-schema.sql", "sakila/sakila-mv-data.sql", "postgresql/employees.sql"} {
		wf(f)
	}
	for _, d := range strings.Fields("departments employees dept_emp dept_manager titles salaries1 salaries2 salaries3") {
		wf("employees/load_" + d + ".dump")
	}
	var failPS atomic.Bool
	r := &mockRunner{fn: func(_ context.Context, stdin []byte, name string, args ...string) ([]byte, []byte, int, error) {
		cmd, in := name+" "+strings.Join(args, " "), string(stdin)
		switch {
		case has(cmd, "ps -a") && failPS.Load():
			return nil, []byte("down"), 1, os.ErrClosed
		case has(cmd, "ps -a"):
			return []byte("postgres-18\tpostgres:18\trunning\tUp 1m\t\tcom.docker.compose.service=postgres18,com.docker.compose.project.config_files=/repo/docker-compose.yml\nmariadb_01\tmariadb:11.8\trunning\tUp 1m\t\tcom.docker.compose.project.config_files=/repo/docker-compose-repli.yml\nmariadb_02\tmariadb:11.8\trunning\tUp 1m\t\tcom.docker.compose.project.config_files=/repo/docker-compose-repli.yml\n"), nil, 0, nil
		case has(in, "pg_is_in_recovery"):
			return []byte("18.6\tf\t0\temployees,postgres\n"), nil, 0, nil
		case has(in, "SELECT @@read_only") && has(cmd, "mariadb_01"):
			return []byte("@@read_only\n1\n"), nil, 0, nil
		case has(in, "SELECT @@read_only"):
			return []byte("@@read_only\n0\n"), nil, 0, nil
		case has(in, "SHOW DATABASES") && has(cmd, "mysql97_node"):
			return []byte("Database\nsakila\n"), nil, 0, nil
		}
		return []byte("OK\n"), nil, 0, nil
	}}
	h := NewServer(Config{Env: "innodb", TestDBDir: tmp, Runner: r}).Handler()
	get := func(e string) (int, DatasetsResponse) {
		var ds DatasetsResponse
		rec := doReq(h, "GET", "/api/datasets?env="+e, "")
		_ = json.Unmarshal(rec.Body.Bytes(), &ds)
		return rec.Code, ds
	}
	for _, tc := range []struct{ p string; s bool; n, np int }{{"postgres18", true, 2, 1}, {"mongo", false, 0, 0}, {"innodb97", true, 4, 3}} {
		if c, ds := get(tc.p); c != 200 || ds.Supported != tc.s || len(ds.Datasets) != tc.n || (tc.np > 0 && len(ds.Datasets[0].NodesPresent) != tc.np) {
			t.Fatal(tc.p, c)
		}
	}
	if c, _ := get("unknown"); c != 400 {
		t.Fatal(c)
	}
	for _, tc := range []struct{ b string; w int }{
		{`{"env":"unknown","dataset":"sakila"}`, 400}, {`{"env":"postgres18","dataset":"sakila"}`, 400},
		{`{"env":"mongo","dataset":"pg_employees"}`, 400}, {`{"env":"galera","dataset":"sakila"}`, 409},
	} {
		if c := doReq(h, "POST", "/api/datasets/inject", tc.b).Code; c != tc.w {
			t.Fatal(tc.b, c)
		}
	}
	for _, tc := range []struct{ b, e string }{{`{"dataset":"sakila","env":"innodb97"}`, "innodb97"}, {`{"dataset":"pg_employees","env":"postgres18"}`, "postgres18"}} {
		var j Job
		rec := doReq(h, "POST", "/api/datasets/inject", tc.b)
		_ = json.Unmarshal(rec.Body.Bytes(), &j)
		if rec.Code != 202 || j.Env != tc.e || pollJob(t, h, j.ID).Status != "succeeded" {
			t.Fatal(tc.b, rec.Code)
		}
	}
	var rj Job
	rec := doReq(h, "POST", "/api/datasets/inject", `{"dataset":"sakila","env":"repli"}`)
	_ = json.Unmarshal(rec.Body.Bytes(), &rj)
	if done := pollJob(t, h, rj.ID); rec.Code != 202 || done.Status != "succeeded" || len(done.NodesVerified) != 1 || done.NodesVerified[0] != "mariadb_02" {
		t.Fatal("repli failover inject:", rec.Code, done)
	}
	if _, ds := get("postgres18"); len(ds.Jobs) != 1 || ds.Jobs[0].Env != "postgres18" {
		t.Fatal(ds.Jobs)
	}
	failPS.Store(true)
	if c, _ := get("postgres18"); c != 502 {
		t.Fatal(c)
	}
}
