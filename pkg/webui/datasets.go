package webui

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
)

// DatasetSpec defines an allowlisted dataset under test_db.
type DatasetSpec struct {
	ID, Name, Schema, Dir, Description string
	Files                              []string
	PipeStdin                          bool
	Family                             string
	Dumps                              []string
	Commands                           bool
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
	Env       string        `json:"env"`
	Engine    string        `json:"engine"`
	Supported bool          `json:"supported"`
	TestDBDir string        `json:"test_db_dir"`
	Datasets  []DatasetInfo `json:"datasets"`
	Jobs      []Job         `json:"jobs"`
}

type InjectRequest struct {
	Dataset   string `json:"dataset"`
	Env       string `json:"env,omitempty"`
	Container string `json:"container,omitempty"`
}

type Job struct {
	ID            string   `json:"id"`
	Env           string   `json:"env,omitempty"`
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
		{ID: "sakila", Name: "Sakila", Schema: "sakila", Dir: "sakila", Description: "DVD rental DB (~3.4 MB, 16 tables · datacharmer/test_db)", Files: []string{"sakila-mv-schema.sql", "sakila-mv-data.sql"}, Family: "mysql", Commands: true},
		{ID: "employees", Name: "Employees", Schema: "employees", Dir: "employees", Description: "HR DB (~167 MB, 300k employees · datacharmer/test_db)", Files: []string{"employees.sql"}, Family: "mysql", Commands: true},
		{ID: "employees_partitioned", Name: "Employees (Partitioned)", Schema: "employees", Dir: "employees", Description: "Partitioned HR DB (~167 MB, RANGE COLUMNS · datacharmer/test_db)", Files: []string{"employees_partitioned.sql"}, Family: "mysql", Commands: true},
		{ID: "employees_objects", Name: "Employees Objects", Schema: "employees", Dir: "employees", Description: "Views, routines & triggers (~24 KB · datacharmer/test_db)", Files: []string{"objects.sql"}, PipeStdin: true, Family: "mysql"},
	}
}

func catalogDatasets() []DatasetSpec {
	return append(defaultDatasets(),
		DatasetSpec{ID: "pg_employees", Name: "Employees (PostgreSQL)", Schema: "employees", Dir: "postgresql", Description: "PostgreSQL port of the HR sample database", Files: []string{"employees.sql"}, Family: "postgres", Dumps: []string{"load_departments.dump", "load_employees.dump", "load_dept_emp.dump", "load_dept_manager.dump", "load_titles.dump", "load_salaries1.dump", "load_salaries2.dump", "load_salaries3.dump"}},
		DatasetSpec{ID: "sirene", Name: "SIRENE (PostgreSQL)", Schema: "sirene", Dir: "sirene", Description: "Synthetic French business registry 3NF dataset", Files: []string{"load_sirene.sql"}, Family: "postgres"},
	)
}

func findCatalogDataset(family, id string) (DatasetSpec, bool) {
	t := strings.ToLower(strings.TrimSpace(id))
	for _, sp := range catalogDatasets() {
		if sp.ID == t && sp.Family == family {
			return sp, true
		}
	}
	return DatasetSpec{}, false
}

func (s *Server) pickDatasetTarget(ctx context.Context, env catalog.Environment, ctrs []catContainer, reqCtr string) string {
	if req := strings.TrimSpace(reqCtr); req != "" {
		if c, ok := findEnvContainer(ctrs, req); ok && c.State == "running" && c.Kind == "node" {
			return c.Name
		}
		return ""
	}
	target := ""
	for _, c := range ctrs {
		if c.State != "running" || c.Kind != "node" {
			continue
		}
		if target == "" {
			target = c.Name
		}
		if n := s.probeSolutionNode(ctx, env, c); n.Reachable && !n.ReadOnly {
			return c.Name
		}
	}
	return target
}

func (s *Server) datasetAvailable(spec DatasetSpec) bool {
	for _, f := range spec.Files {
		if _, err := os.Stat(filepath.Join(s.cfg.TestDBDir, spec.Dir, f)); err != nil {
			return false
		}
	}
	for _, d := range spec.Dumps {
		if _, err := os.Stat(filepath.Join(s.cfg.TestDBDir, "employees", d)); err != nil {
			return false
		}
	}
	return len(spec.Files) > 0
}

func (s *Server) resolveEnv(w http.ResponseWriter, raw string) (catalog.Environment, bool, ClusterProfile, bool) {
	if raw = strings.TrimSpace(raw); raw == "" {
		raw = s.profile.Env
	}
	env, found := catalog.DefaultCatalog().Lookup(raw)
	custom := s.cfg.Profile != nil && strings.EqualFold(raw, s.profile.Env) && !found
	if !custom && (!found || env.Status != catalog.StatusActive) {
		writeCatErr(w, 400, "unknown or EOL env")
		return env, false, ClusterProfile{}, false
	}
	if !custom && env.ID != "innodb" && env.ID != "innodb97" {
		return env, false, ClusterProfile{}, true
	}
	if !custom && !strings.EqualFold(s.profile.Env, env.ID) {
		return env, true, DefaultProfiles()[env.ID], true
	}
	return env, true, s.profile, true
}

func (s *Server) nodeDBs(ctx context.Context, prof ClusterProfile) map[string]map[string]bool {
	res := make(map[string]map[string]bool, len(prof.Nodes))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, node := range prof.Nodes {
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

func (s *Server) schemaNodes(nodeDBs map[string]map[string]bool, prof ClusterProfile, schema string) []string {
	present := []string{}
	for _, n := range prof.Nodes {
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
	env, isInnoDB, prof, ok := s.resolveEnv(w, r.URL.Query().Get("env"))
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), defaultStatusTimeout)
	defer cancel()
	respEnv, eng, sup, list := env.ID, env.Engine, false, []DatasetInfo{}
	if isInnoDB {
		respEnv, eng, sup = prof.Env, "mysql", true
		ndbs := s.nodeDBs(ctx, prof)
		for _, sp := range s.datasets {
			p := s.schemaNodes(ndbs, prof, sp.Schema)
			list = append(list, DatasetInfo{sp.ID, sp.Name, sp.Schema, sp.Description, s.datasetAvailable(sp), len(p) > 0, p})
		}
	} else if fam := engineFamily(env.Engine); fam == "mysql" || fam == "postgres" {
		all, err := s.listDockerContainers(ctx)
		if err != nil {
			writeCatErr(w, 502, s.redact(err.Error()))
			return
		}
		sup = true
		bySchema := map[string][]string{}
		for _, c := range matchEnvContainers(env, all) {
			if c.State == "running" && c.Kind == "node" {
				for _, db := range s.probeSolutionNode(ctx, env, c).Databases {
					bySchema[db] = append(bySchema[db], c.Name)
				}
			}
		}
		for _, sp := range catalogDatasets() {
			if sp.Family == fam {
				p := bySchema[sp.Schema]
				if p == nil {
					p = []string{}
				}
				list = append(list, DatasetInfo{sp.ID, sp.Name, sp.Schema, sp.Description, s.datasetAvailable(sp), len(p) > 0, p})
			}
		}
	}
	jobs := []Job{}
	for _, j := range s.snapshotJobs() {
		if j.Env == "" || strings.EqualFold(j.Env, respEnv) {
			jobs = append(jobs, j)
		}
	}
	writeJSON(w, 200, DatasetsResponse{respEnv, eng, sup, s.cfg.TestDBDir, list, jobs})
}

func (s *Server) runDSJob(w http.ResponseWriter, envID, dsID, log string, run func(*Job)) {
	snap, err := s.jobStore().create("job", func(e *jobEntry) error {
		if e.Dataset == dsID && e.Env == envID && e.Status == "running" {
			return fmt.Errorf("injection already running")
		}
		return nil
	}, func(e *jobEntry) { e.Dataset, e.Env, e.Logs = dsID, envID, []string{log} })
	if err != nil {
		writeCatErr(w, 409, err.Error())
		return
	}
	job := jobToDTO(snap)
	go run(&job)
	writeJSON(w, 202, job)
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
	env, isInnoDB, prof, ok := s.resolveEnv(w, req.Env)
	if !ok {
		return
	}
	var spec DatasetSpec
	if isInnoDB {
		spec, ok = s.dsMap[strings.ToLower(strings.TrimSpace(req.Dataset))]
	} else {
		spec, ok = findCatalogDataset(engineFamily(env.Engine), req.Dataset)
	}
	if !ok || !s.datasetAvailable(spec) {
		writeCatErr(w, 400, "invalid dataset")
		return
	}
	if isInnoDB {
		s.runDSJob(w, prof.Env, spec.ID, "Queued "+spec.ID, func(j *Job) { s.runInjectJob(j, spec, prof) })
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), defaultStatusTimeout)
	defer cancel()
	ctrs, ok := s.envContainers(w, ctx, env)
	if !ok {
		return
	}
	target := s.pickDatasetTarget(ctx, env, ctrs, req.Container)
	if target == "" {
		c, m := 409, "no running node"
		if strings.TrimSpace(req.Container) != "" {
			c, m = 400, "invalid container"
		}
		writeCatErr(w, c, m)
		return
	}
	s.runDSJob(w, env.ID, spec.ID, "Queued "+spec.ID, func(j *Job) {
		jCtx, jCancel := context.WithTimeout(s.cfg.BaseCtx, catJobTimeout)
		defer jCancel()
		if err := s.injectSolutionDataset(jCtx, env, target, spec, func(l string) { s.appendJobLog(j, l) }); err != nil {
			s.failJob(j, 1, "inject", nil, nil, err)
			return
		}
		s.appendJobLog(j, "Done")
		s.finishJob(j, "succeeded", 0, "", []string{target})
	})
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
	e, ok := s.jobStore().get("job", strings.TrimPrefix(r.URL.Path, "/api/jobs/"))
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "job not found"})
		return
	}
	writeJSON(w, http.StatusOK, jobToDTO(e))
}

func (s *Server) appendJobLog(j *Job, lines ...string) {
	s.jobStore().appendLogs(j.ID, true, lines...)
}

func (s *Server) finishJob(j *Job, status string, code int, msg string, verified []string) {
	s.jobStore().finish(j.ID, status, code, msg, func(e *jobEntry) {
		e.NodesVerified = append([]string{}, verified...)
	})
}

func (s *Server) failJob(j *Job, code int, prefix string, out, se []byte, err error) {
	msg := errMsg(se, err)
	s.appendJobLog(j, string(out), msg)
	s.finishJob(j, "failed", max(code, 1), prefix+": "+msg, []string{})
}

func (s *Server) runInjectJob(j *Job, spec DatasetSpec, prof ClusterProfile) {
	ctx, cancel := context.WithTimeout(s.cfg.BaseCtx, 5*time.Minute)
	defer cancel()
	primary, workDir := s.findPrimaryNodeFor(ctx, prof), ""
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
		if verified = s.schemaNodes(s.nodeDBs(ctx, prof), prof, spec.Schema); len(verified) == len(prof.Nodes) {
			break
		}
		select {
		case <-ctx.Done():
			break verifyLoop
		case <-time.After(500 * time.Millisecond):
		}
	}
	s.appendJobLog(j, fmt.Sprintf("Verified %s on %d/%d nodes", spec.Schema, len(verified), len(prof.Nodes)))
	s.finishJob(j, "succeeded", 0, "", verified)
}

func (s *Server) snapshotJobs() []Job {
	entries := s.jobStore().list("job")
	out := make([]Job, len(entries))
	for i, e := range entries {
		out[i] = jobToDTO(e)
	}
	return out
}

func jobToDTO(e jobEntry) Job {
	return Job{ID: e.ID, Env: e.Env, Dataset: e.Dataset, Status: e.Status, StartedAt: e.StartedAt, FinishedAt: e.FinishedAt, ExitCode: e.ExitCode, Logs: e.Logs, NodesVerified: e.NodesVerified, Error: e.Error}
}
