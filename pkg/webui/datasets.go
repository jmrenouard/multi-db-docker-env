package webui

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// DatasetSpec defines an allowlisted MySQL dataset under test_db.
type DatasetSpec struct {
	ID, Name, Schema, Dir, Description string
	Files                              []string
	PipeStdin                          bool
}

type DatasetInfo struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Schema       string   `json:"schema"`
	Description  string   `json:"description"`
	Available    bool     `json:"available"`
	Installed    bool     `json:"installed"`
	NodesPresent []string `json:"nodes_present"`
}

type DatasetsResponse struct {
	TestDBDir string        `json:"test_db_dir"`
	Datasets  []DatasetInfo `json:"datasets"`
	Jobs      []Job         `json:"jobs"`
}

type InjectRequest struct {
	Dataset string `json:"dataset"`
}

type Job struct {
	ID            string   `json:"id"`
	Dataset       string   `json:"dataset"`
	Status        string   `json:"status"`
	StartedAt     string   `json:"started_at"`
	FinishedAt    string   `json:"finished_at"`
	ExitCode      int      `json:"exit_code"`
	Logs          []string `json:"logs"`
	NodesVerified []string `json:"nodes_verified"`
	Error         string   `json:"error"`
}

func defaultDatasets() []DatasetSpec {
	return []DatasetSpec{
		{"sakila", "Sakila", "sakila", "sakila", "DVD rental DB (~3.4 MB, 16 tables · datacharmer/test_db)", []string{"sakila-mv-schema.sql", "sakila-mv-data.sql"}, false},
		{"employees", "Employees", "employees", "employees", "HR DB (~167 MB, 300k employees · datacharmer/test_db)", []string{"employees.sql"}, false},
		{"employees_partitioned", "Employees (Partitioned)", "employees", "employees", "Partitioned HR DB (~167 MB, RANGE COLUMNS · datacharmer/test_db)", []string{"employees_partitioned.sql"}, false},
		{"employees_objects", "Employees Objects", "employees", "employees", "Views, routines & triggers (~24 KB · datacharmer/test_db)", []string{"objects.sql"}, true},
	}
}

func (s *Server) datasetAvailable(spec DatasetSpec) bool {
	for _, f := range spec.Files {
		if _, err := os.Stat(filepath.Join(s.cfg.TestDBDir, spec.Dir, f)); err != nil {
			return false
		}
	}
	return len(spec.Files) > 0
}

func (s *Server) nodeDatabases(ctx context.Context) map[string]map[string]bool {
	res := make(map[string]map[string]bool, len(s.profile.Nodes))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, node := range s.profile.Nodes {
		wg.Add(1)
		go func(n NodeSpec) {
			defer wg.Done()
			dbs := map[string]bool{}
			if out, _, code, err := s.runMySQLStdin(ctx, n.Container, "127.0.0.1", 3306, "", "SHOW DATABASES;\n", "", false); err == nil && code == 0 {
				for i, l := range splitNonEmptyLines(string(out)) {
					if i > 0 || !strings.EqualFold(l, "Database") {
						dbs[strings.TrimSpace(l)] = true
					}
				}
			}
			mu.Lock()
			res[n.ID] = dbs
			mu.Unlock()
		}(node)
	}
	wg.Wait()
	return res
}

func (s *Server) schemaNodes(nodeDBs map[string]map[string]bool, schema string) []string {
	present := []string{}
	for _, n := range s.profile.Nodes {
		if nodeDBs[n.ID][schema] {
			present = append(present, n.ID)
		}
	}
	return present
}

func (s *Server) handleDatasets(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), defaultStatusTimeout)
	defer cancel()
	nodeDBs, list := s.nodeDatabases(ctx), make([]DatasetInfo, 0, len(s.datasets))
	for _, spec := range s.datasets {
		present := s.schemaNodes(nodeDBs, spec.Schema)
		list = append(list, DatasetInfo{spec.ID, spec.Name, spec.Schema, spec.Description, s.datasetAvailable(spec), len(present) > 0, present})
	}
	writeJSON(w, http.StatusOK, DatasetsResponse{s.cfg.TestDBDir, list, s.snapshotJobs()})
}

func (s *Server) handleInject(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodPost) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	var req InjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	spec, ok := s.dsMap[strings.ToLower(strings.TrimSpace(req.Dataset))]
	if !ok || !s.datasetAvailable(spec) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "dataset unknown or missing under test_db"})
		return
	}
	s.mu.Lock()
	for _, j := range s.jobs {
		if j.Dataset == spec.ID && j.Status == "running" {
			s.mu.Unlock()
			writeJSON(w, http.StatusConflict, map[string]string{"error": "injection already running"})
			return
		}
	}
	s.jobSeq++
	job := &Job{ID: fmt.Sprintf("job-%d", s.jobSeq), Dataset: spec.ID, Status: "running", StartedAt: time.Now().UTC().Format(time.RFC3339), Logs: []string{"Queued " + spec.ID}, NodesVerified: []string{}}
	s.jobs = append(s.jobs, job)
	s.jobMap[job.ID] = job
	if len(s.jobs) > 50 {
		delete(s.jobMap, s.jobs[0].ID)
		s.jobs = s.jobs[1:]
	}
	snap := cloneJob(job)
	s.mu.Unlock()
	go s.runInjectJob(job, spec)
	writeJSON(w, http.StatusAccepted, snap)
}

func (s *Server) handleJobs(w http.ResponseWriter, r *http.Request) {
	if allowMethod(w, r, http.MethodGet) {
		writeJSON(w, http.StatusOK, map[string][]Job{"jobs": s.snapshotJobs()})
	}
}

func (s *Server) handleJobByID(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	s.mu.Lock()
	j, ok := s.jobMap[strings.TrimPrefix(r.URL.Path, "/api/jobs/")]
	if !ok {
		s.mu.Unlock()
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "job not found"})
		return
	}
	snap := cloneJob(j)
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, snap)
}

func (s *Server) appendJobLog(j *Job, lines ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, l := range lines {
		if t := strings.TrimSpace(s.redact(l)); t != "" {
			j.Logs = append(j.Logs, t)
		}
	}
	if len(j.Logs) > 200 {
		j.Logs = j.Logs[len(j.Logs)-200:]
	}
}

func (s *Server) finishJob(j *Job, status string, code int, msg string, verified []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	j.Status, j.ExitCode, j.Error, j.NodesVerified, j.FinishedAt = status, code, s.redact(msg), verified, time.Now().UTC().Format(time.RFC3339)
}

func (s *Server) failJob(j *Job, code int, prefix string, out, se []byte, err error) {
	msg := errMsg(se, err)
	s.appendJobLog(j, string(out), msg)
	s.finishJob(j, "failed", max(code, 1), prefix+": "+msg, []string{})
}

func (s *Server) runInjectJob(j *Job, spec DatasetSpec) {
	ctx, cancel := context.WithTimeout(s.cfg.BaseCtx, 5*time.Minute)
	defer cancel()
	primary, workDir := s.findPrimaryNode(ctx), ""
	s.appendJobLog(j, "Primary: "+primary)
	if !spec.PipeStdin {
		src := filepath.ToSlash(filepath.Join(s.cfg.TestDBDir, spec.Dir))
		s.appendJobLog(j, "docker cp "+src+" "+primary+":/var/tmp/")
		if out, se, code, err := s.cfg.Runner.Run(ctx, nil, "docker", "cp", src, primary+":/var/tmp/"); err != nil || code != 0 {
			s.failJob(j, code, "docker cp", out, se, err)
			return
		}
		workDir = "/var/tmp/" + filepath.Base(spec.Dir)
	}
	for _, file := range spec.Files {
		s.appendJobLog(j, "Executing "+file)
		sqlIn := "SOURCE " + file + ";\n"
		if spec.PipeStdin {
			b, err := os.ReadFile(filepath.Join(s.cfg.TestDBDir, spec.Dir, file))
			if err != nil {
				s.finishJob(j, "failed", 1, err.Error(), []string{})
				return
			}
			sqlIn = string(b)
		}
		out, se, code, err := s.runMySQLStdin(ctx, primary, "127.0.0.1", 3306, "", sqlIn, workDir, !spec.PipeStdin)
		s.appendJobLog(j, splitNonEmptyLines(string(out))...)
		if err != nil || code != 0 {
			s.failJob(j, code, file, nil, se, err)
			return
		}
	}
	var verified []string
verifyLoop:
	for attempt := 0; attempt < 3; attempt++ {
		if verified = s.schemaNodes(s.nodeDatabases(ctx), spec.Schema); len(verified) == len(s.profile.Nodes) {
			break
		}
		select {
		case <-ctx.Done():
			break verifyLoop
		case <-time.After(500 * time.Millisecond):
		}
	}
	s.appendJobLog(j, fmt.Sprintf("Verified %s on %d/%d nodes", spec.Schema, len(verified), len(s.profile.Nodes)))
	s.finishJob(j, "succeeded", 0, "", verified)
}

func (s *Server) snapshotJobs() []Job {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Job, 0, len(s.jobs))
	for i := len(s.jobs) - 1; i >= 0; i-- {
		out = append(out, cloneJob(s.jobs[i]))
	}
	return out
}

func cloneJob(j *Job) Job {
	c := *j
	c.Logs, c.NodesVerified = slices.Clone(j.Logs), slices.Clone(j.NodesVerified)
	return c
}
