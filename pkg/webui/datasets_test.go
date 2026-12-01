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
