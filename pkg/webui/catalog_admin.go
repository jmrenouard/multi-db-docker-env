package webui

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
)

const (
	catMaxQueryBytes = 64 << 10
	catMaxJobLogs    = 200
	catMaxStoredJobs = 50
	catJobTimeout    = 10 * time.Minute
)

var (
	errCatJobBusy = errors.New("job already running for environment")
	catStores     sync.Map // map[*Server]*catJobStore
	catMDBBinary  = defaultMDBBinary
)

func init() {
	catalogRouteRegistrar = (*Server).registerCatalogRoutes
}

func defaultMDBBinary() string {
	if exe, err := os.Executable(); err == nil && exe != "" {
		return exe
	}
	return "mdb"
}

// CatalogContainerSummary describes a container attached to a catalog solution.
type CatalogContainerSummary struct {
	Name    string `json:"name"`
	Service string `json:"service"`
	State   string `json:"state"`
	Status  string `json:"status"`
	Ports   string `json:"ports"`
	Kind    string `json:"kind"`
}

// CatalogSolution describes one active catalog environment and its live state.
type CatalogSolution struct {
	ID                 string                    `json:"id"`
	Category           string                    `json:"category"`
	Engine             string                    `json:"engine"`
	Version            string                    `json:"version"`
	Description        string                    `json:"description"`
	DefaultPort        int                       `json:"default_port"`
	ComposeFiles       []string                  `json:"compose_files"`
	Running            bool                      `json:"running"`
	RunningContainers  int                       `json:"running_containers"`
	Containers         []CatalogContainerSummary `json:"containers"`
	SupportsGRAdmin    bool                      `json:"supports_gr_admin"`
	SupportsSwitchover bool                      `json:"supports_switchover"`
}

// CatalogSolutionsResp is the payload for GET /api/catalog/solutions.
type CatalogSolutionsResp struct {
	Total            int               `json:"total"`
	RunningCount     int               `json:"running_count"`
	ActiveContainers int               `json:"active_containers"`
	Engines          []string          `json:"engines"`
	Solutions        []CatalogSolution `json:"solutions"`
}

// CatalogJob tracks an asynchronous lifecycle or dataset job.
type CatalogJob struct {
	ID         string   `json:"id"`
	Env        string   `json:"env"`
	Action     string   `json:"action"`
	Status     string   `json:"status"`
	StartedAt  string   `json:"started_at"`
	FinishedAt string   `json:"finished_at"`
	ExitCode   int      `json:"exit_code"`
	Logs       []string `json:"logs"`
	Error      string   `json:"error"`
}

// SolutionTarget identifies a queryable container for a solution.
type SolutionTarget struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Container string `json:"container"`
	Kind      string `json:"kind"`
}

// SolutionStatusResp is the payload for GET /api/solution/{env}/status.
type SolutionStatusResp struct {
	Env                string           `json:"env"`
	Engine             string           `json:"engine"`
	Version            string           `json:"version"`
	Category           string           `json:"category"`
	Description        string           `json:"description"`
	DefaultDB          string           `json:"default_db"`
	Running            bool             `json:"running"`
	SupportsGRAdmin    bool             `json:"supports_gr_admin"`
	SupportsKill       bool             `json:"supports_kill"`
	SupportsSwitchover bool             `json:"supports_switchover"`
	Nodes              []SolutionNode   `json:"nodes"`
	Targets            []SolutionTarget `json:"targets"`
}

type catJobStore struct {
	mu     sync.Mutex
	seq    int
	jobs   []*CatalogJob
	jobMap map[string]*CatalogJob
}

func (s *Server) catStore() *catJobStore {
	if v, ok := catStores.Load(s); ok {
		return v.(*catJobStore)
	}
	actual, _ := catStores.LoadOrStore(s, &catJobStore{jobMap: make(map[string]*CatalogJob)})
	return actual.(*catJobStore)
}

func cloneCatJob(j *CatalogJob) CatalogJob {
	c := *j
	c.Logs = slices.Clone(j.Logs)
	if c.Logs == nil {
		c.Logs = []string{}
	}
	return c
}

func (st *catJobStore) start(envID, action, firstLog string) (*CatalogJob, CatalogJob, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	for _, j := range st.jobs {
		if j.Env == envID && j.Status == "running" {
			return nil, CatalogJob{}, errCatJobBusy
		}
	}
	st.seq++
	j := &CatalogJob{
		ID: fmt.Sprintf("catjob-%d", st.seq), Env: envID, Action: action, Status: "running",
		StartedAt: time.Now().UTC().Format(time.RFC3339), Logs: []string{firstLog},
	}
	st.jobs = append(st.jobs, j)
	st.jobMap[j.ID] = j
	if len(st.jobs) > catMaxStoredJobs {
		delete(st.jobMap, st.jobs[0].ID)
		st.jobs = st.jobs[1:]
	}
	return j, cloneCatJob(j), nil
}

func (st *catJobStore) appendLog(s *Server, j *CatalogJob, lines ...string) {
	st.mu.Lock()
	defer st.mu.Unlock()
	for _, l := range lines {
		if t := strings.TrimSpace(s.redact(l)); t != "" {
			j.Logs = append(j.Logs, t)
		}
	}
	if len(j.Logs) > catMaxJobLogs {
		j.Logs = j.Logs[len(j.Logs)-catMaxJobLogs:]
	}
}

func (st *catJobStore) finish(s *Server, j *CatalogJob, status string, code int, msg string) {
	st.mu.Lock()
	defer st.mu.Unlock()
	j.Status, j.ExitCode, j.Error = status, code, s.redact(msg)
	j.FinishedAt = time.Now().UTC().Format(time.RFC3339)
}

func (st *catJobStore) snapshot() []CatalogJob {
	st.mu.Lock()
	defer st.mu.Unlock()
	out := make([]CatalogJob, 0, len(st.jobs))
	for i := len(st.jobs) - 1; i >= 0; i-- {
		out = append(out, cloneCatJob(st.jobs[i]))
	}
	return out
}

func (st *catJobStore) get(id string) (CatalogJob, bool) {
	st.mu.Lock()
	defer st.mu.Unlock()
	j, ok := st.jobMap[id]
	if !ok {
		return CatalogJob{}, false
	}
	return cloneCatJob(j), true
}

func writeCatErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"ok": false, "error": msg})
}

func decodeCatJSON(w http.ResponseWriter, r *http.Request, limit int64, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeCatErr(w, http.StatusBadRequest, "invalid JSON request")
		return false
	}
	return true
}

func findEnvContainer(ctrs []catContainer, name string) (catContainer, bool) {
	for _, c := range ctrs {
		if c.Name == name {
			return c, true
		}
	}
	return catContainer{}, false
}

func (s *Server) envContainers(w http.ResponseWriter, ctx context.Context, env catalog.Environment) ([]catContainer, bool) {
	all, err := s.listDockerContainers(ctx)
	if err != nil {
		writeCatErr(w, http.StatusBadGateway, err.Error())
		return nil, false
	}
	return matchEnvContainers(env, all), true
}

func (s *Server) registerCatalogRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/catalog/solutions", s.guardAPI(s.handleCatalogSolutions))
	mux.HandleFunc("/api/catalog/lifecycle", s.guardAPI(s.handleCatalogLifecycle))
	mux.HandleFunc("/api/catalog/jobs", s.guardAPI(s.handleCatalogJobs))
	mux.HandleFunc("/api/catalog/jobs/", s.guardAPI(s.handleCatalogJobByID))
	mux.HandleFunc("/api/solution/", s.guardAPI(s.handleSolutionDispatch))
}

func (s *Server) handleCatalogSolutions(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), defaultStatusTimeout)
	defer cancel()
	envs := catalog.DefaultCatalog().Filter("", "", true, false)
	allCtrs, _ := s.listDockerContainers(ctx)
	seenEng, engines := map[string]bool{}, []string{}
	solutions := make([]CatalogSolution, 0, len(envs))
	runningCount, activeCtrs := 0, 0
	for _, env := range envs {
		if !seenEng[env.Engine] {
			seenEng[env.Engine] = true
			engines = append(engines, env.Engine)
		}
		matched := matchEnvContainers(env, allCtrs)
		summaries := make([]CatalogContainerSummary, 0, len(matched))
		runN := 0
		for _, c := range matched {
			if c.State == "running" {
				runN++
			}
			summaries = append(summaries, CatalogContainerSummary{c.Name, c.Service, c.State, c.Status, c.Ports, c.Kind})
		}
		if runN > 0 {
			runningCount++
			activeCtrs += runN
		}
		cf := env.ComposeFiles
		if cf == nil {
			cf = []string{}
		}
		solutions = append(solutions, CatalogSolution{
			ID: env.ID, Category: env.Category, Engine: env.Engine, Version: env.Version,
			Description: env.Description, DefaultPort: env.DefaultPort, ComposeFiles: cf,
			Running: runN > 0, RunningContainers: runN, Containers: summaries,
			SupportsGRAdmin: envSupportsGRAdmin(env.ID), SupportsSwitchover: envSupportsSwitchover(env.ID),
		})
	}
	writeJSON(w, http.StatusOK, CatalogSolutionsResp{len(solutions), runningCount, activeCtrs, engines, solutions})
}

func buildLifecycleCommand(env catalog.Environment, action string) (string, []string) {
	if action == "up" || action == "down" || action == "test" {
		return catMDBBinary(), []string{action, env.ID}
	}
	args := []string{"compose"}
	files := env.ComposeFiles
	if len(files) == 0 {
		files = []string{"docker-compose.yml"}
	}
	for _, f := range files {
		args = append(args, "-f", f)
	}
	if env.Category == catalog.CategoryStandalone && env.Profile != "" {
		args = append(args, "--profile", env.Profile)
	}
	if action == "delete" {
		return "docker", append(args, "down", "-v", "--remove-orphans")
	}
	args = append(args, action)
	if env.Category == catalog.CategoryStandalone {
		args = append(args, env.ID)
	}
	return "docker", args
}

func (s *Server) handleCatalogLifecycle(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		Env     string `json:"env"`
		Action  string `json:"action"`
		Confirm bool   `json:"confirm"`
	}
	if !decodeCatJSON(w, r, 4<<10, &req) {
		return
	}
	env, ok := catalog.DefaultCatalog().Lookup(req.Env)
	if !ok || env.Status != catalog.StatusActive {
		writeCatErr(w, http.StatusBadRequest, "unknown or EOL environment")
		return
	}
	act := strings.ToLower(strings.TrimSpace(req.Action))
	switch act {
	case "up", "stop", "restart", "down", "delete", "test":
	default:
		writeCatErr(w, http.StatusBadRequest, "invalid lifecycle action")
		return
	}
	if (act == "down" || act == "delete") && !req.Confirm {
		writeCatErr(w, http.StatusBadRequest, "confirmation required for "+act)
		return
	}
	st := s.catStore()
	job, snap, err := st.start(env.ID, act, fmt.Sprintf("Starting %s for %s...", act, env.ID))
	if err != nil {
		writeCatErr(w, http.StatusConflict, err.Error())
		return
	}
	go s.runLifecycleJob(st, job, env, act)
	writeJSON(w, http.StatusAccepted, snap)
}

func (s *Server) runLifecycleJob(st *catJobStore, job *CatalogJob, env catalog.Environment, action string) {
	ctx, cancel := context.WithTimeout(s.cfg.BaseCtx, catJobTimeout)
	defer cancel()
	bin, args := buildLifecycleCommand(env, action)
	if _, isReal := s.cfg.Runner.(*realRunner); isReal {
		cmd := exec.CommandContext(ctx, bin, args...)
		pr, pw := io.Pipe()
		cmd.Stdout, cmd.Stderr = pw, pw
		if err := cmd.Start(); err != nil {
			_ = pw.Close()
			_ = pr.Close()
			st.appendLog(s, job, err.Error())
			st.finish(s, job, "failed", 1, err.Error())
			return
		}
		done := make(chan struct{})
		go func() {
			defer close(done)
			sc := bufio.NewScanner(pr)
			sc.Buffer(make([]byte, 4096), 64<<10)
			for sc.Scan() {
				st.appendLog(s, job, sc.Text())
			}
			_, _ = io.Copy(io.Discard, pr)
		}()
		waitErr := cmd.Wait()
		_ = pw.Close()
		<-done
		_ = pr.Close()
		code := 0
		if cmd.ProcessState != nil {
			code = cmd.ProcessState.ExitCode()
		} else if waitErr != nil {
			code = 1
		}
		if waitErr != nil || code != 0 {
			st.finish(s, job, "failed", max(code, 1), errMsg(nil, waitErr))
			return
		}
		st.finish(s, job, "succeeded", 0, "")
		return
	}
	out, se, code, err := s.cfg.Runner.Run(ctx, nil, bin, args...)
	st.appendLog(s, job, splitNonEmptyLines(string(out))...)
	st.appendLog(s, job, splitNonEmptyLines(string(se))...)
	if err != nil || code != 0 {
		st.finish(s, job, "failed", max(code, 1), errMsg(se, err))
		return
	}
	st.finish(s, job, "succeeded", 0, "")
}

func (s *Server) handleCatalogJobs(w http.ResponseWriter, r *http.Request) {
	if allowMethod(w, r, http.MethodGet) {
		writeJSON(w, http.StatusOK, map[string][]CatalogJob{"jobs": s.catStore().snapshot()})
	}
}

func (s *Server) handleCatalogJobByID(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	if job, ok := s.catStore().get(strings.TrimPrefix(r.URL.Path, "/api/catalog/jobs/")); ok {
		writeJSON(w, http.StatusOK, job)
		return
	}
	writeCatErr(w, http.StatusNotFound, "job not found")
}

func (s *Server) handleSolutionDispatch(w http.ResponseWriter, r *http.Request) {
	envID, sub, ok := strings.Cut(strings.TrimPrefix(r.URL.Path, "/api/solution/"), "/")
	if !ok || envID == "" || sub == "" {
		writeCatErr(w, http.StatusNotFound, "invalid solution route")
		return
	}
	env, found := catalog.DefaultCatalog().Lookup(envID)
	if !found || env.Status != catalog.StatusActive {
		writeCatErr(w, http.StatusNotFound, "unknown or EOL environment")
		return
	}
	handlers := map[string]func(http.ResponseWriter, *http.Request, catalog.Environment){
		"status":          s.handleSolutionStatus,
		"query":           s.handleSolutionQuery,
		"admin":           s.handleSolutionAdmin,
		"admin/kill":      s.handleSolutionKill,
		"logs":            s.handleSolutionLogs,
		"node-action":     s.handleSolutionNodeAction,
		"switchover":      s.handleSolutionSwitchover,
		"datasets":        s.handleSolutionDatasets,
		"datasets/inject": s.handleSolutionDatasetInject,
	}
	if h, ok := handlers[sub]; ok {
		h(w, r, env)
		return
	}
	writeCatErr(w, http.StatusNotFound, "unknown solution endpoint")
}

func (s *Server) handleSolutionStatus(w http.ResponseWriter, r *http.Request, env catalog.Environment) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), defaultStatusTimeout)
	defer cancel()
	all, _ := s.listDockerContainers(ctx)
	ctrs := matchEnvContainers(env, all)
	nodes := make([]SolutionNode, len(ctrs))
	var wg sync.WaitGroup
	for i, c := range ctrs {
		idx, ctr := i, c
		wg.Add(1)
		go func() {
			defer wg.Done()
			nodes[idx] = s.probeSolutionNode(ctx, env, ctr)
		}()
	}
	wg.Wait()
	running, targets := false, []SolutionTarget{}
	for i, n := range nodes {
		if n.State == "running" {
			running = true
			if isQueryableContainer(ctrs[i]) {
				lbl := n.Container
				if n.Role != "" {
					lbl += " (" + n.Role + ")"
				}
				targets = append(targets, SolutionTarget{n.Container, lbl, n.Container, n.Kind})
			}
		}
	}
	writeJSON(w, http.StatusOK, SolutionStatusResp{
		Env: env.ID, Engine: env.Engine, Version: env.Version, Category: env.Category,
		Description: env.Description, DefaultDB: env.DefaultDB, Running: running,
		SupportsGRAdmin: envSupportsGRAdmin(env.ID), SupportsKill: engineSupportsKill(env.Engine),
		SupportsSwitchover: envSupportsSwitchover(env.ID), Nodes: nodes, Targets: targets,
	})
}

func (s *Server) handleSolutionQuery(w http.ResponseWriter, r *http.Request, env catalog.Environment) {
	if !allowMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		Container string `json:"container"`
		Database  string `json:"database"`
		Query     string `json:"query"`
	}
	if !decodeCatJSON(w, r, 128<<10, &req) {
		return
	}
	q := strings.TrimSpace(req.Query)
	if q == "" || len(q) > catMaxQueryBytes {
		writeCatErr(w, http.StatusBadRequest, "query must be non-empty and <= 64KB")
		return
	}
	db := strings.TrimSpace(req.Database)
	if db != "" && !validSolDBName.MatchString(db) {
		writeCatErr(w, http.StatusBadRequest, "invalid database name")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), s.cfg.QueryTimeout)
	defer cancel()
	ctrs, ok := s.envContainers(w, ctx, env)
	if !ok {
		return
	}
	ctr, ok := findEnvContainer(ctrs, req.Container)
	if !ok || ctr.State != "running" || !isQueryableContainer(ctr) {
		writeCatErr(w, http.StatusBadRequest, "container is not a running queryable node of "+env.ID)
		return
	}
	writeJSON(w, http.StatusOK, s.execSolutionQuery(ctx, env, ctr.Name, db, q))
}

func (s *Server) handleSolutionAdmin(w http.ResponseWriter, r *http.Request, env catalog.Environment) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), defaultStatusTimeout)
	defer cancel()
	ctrs, ok := s.envContainers(w, ctx, env)
	if !ok {
		return
	}
	var target catContainer
	if reqCtr := strings.TrimSpace(r.URL.Query().Get("container")); reqCtr != "" {
		c, ok := findEnvContainer(ctrs, reqCtr)
		if !ok || c.State != "running" || !isQueryableContainer(c) {
			writeCatErr(w, http.StatusBadRequest, "container is not a running node of "+env.ID)
			return
		}
		target = c
	} else {
		for _, c := range ctrs {
			if c.State == "running" && isQueryableContainer(c) {
				target = c
				break
			}
		}
		if target.Name == "" {
			writeCatErr(w, http.StatusConflict, "no running database node for "+env.ID)
			return
		}
	}
	writeJSON(w, http.StatusOK, s.fetchSolutionAdmin(ctx, env, target.Name))
}

func (s *Server) handleSolutionKill(w http.ResponseWriter, r *http.Request, env catalog.Environment) {
	if !allowMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		Container string `json:"container"`
		PID       int64  `json:"pid"`
		Mode      string `json:"mode"`
	}
	if !decodeCatJSON(w, r, 4<<10, &req) {
		return
	}
	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode == "" {
		mode = "query"
	}
	if req.PID <= 0 || (mode != "query" && mode != "connection") {
		writeCatErr(w, http.StatusBadRequest, "positive integer pid and mode (query|connection) required")
		return
	}
	if !engineSupportsKill(env.Engine) {
		writeCatErr(w, http.StatusBadRequest, "kill not supported for engine "+env.Engine)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), defaultStatusTimeout)
	defer cancel()
	ctrs, ok := s.envContainers(w, ctx, env)
	if !ok {
		return
	}
	ctr, ok := findEnvContainer(ctrs, req.Container)
	if !ok || ctr.State != "running" || !isQueryableContainer(ctr) {
		writeCatErr(w, http.StatusBadRequest, "container is not a running node of "+env.ID)
		return
	}
	msg, err := s.execSolutionKill(ctx, env, ctr.Name, req.PID, mode)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "container": ctr.Name, "pid": req.PID, "mode": mode, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "container": ctr.Name, "pid": req.PID, "mode": mode, "message": msg, "error": ""})
}

func (s *Server) handleSolutionLogs(w http.ResponseWriter, r *http.Request, env catalog.Environment) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	tail := 80
	if raw := strings.TrimSpace(r.URL.Query().Get("tail")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			writeCatErr(w, http.StatusBadRequest, "invalid tail parameter")
			return
		}
		tail = min(max(n, 1), 300)
	}
	ctx, cancel := context.WithTimeout(r.Context(), defaultStatusTimeout)
	defer cancel()
	ctrs, ok := s.envContainers(w, ctx, env)
	if !ok {
		return
	}
	var target catContainer
	if reqCtr := strings.TrimSpace(r.URL.Query().Get("container")); reqCtr != "" {
		c, ok := findEnvContainer(ctrs, reqCtr)
		if !ok {
			writeCatErr(w, http.StatusBadRequest, "container does not belong to "+env.ID)
			return
		}
		target = c
	} else if len(ctrs) > 0 {
		target = ctrs[0]
	} else {
		writeCatErr(w, http.StatusNotFound, "no containers found for "+env.ID)
		return
	}
	out, se, code, err := s.cfg.Runner.Run(ctx, nil, "docker", "logs", "--tail", strconv.Itoa(tail), target.Name)
	if err != nil || code != 0 {
		writeCatErr(w, http.StatusBadGateway, s.redact(errMsg(se, err)))
		return
	}
	lines := []string{}
	for _, l := range splitNonEmptyLines(string(out) + "\n" + string(se)) {
		lines = append(lines, s.redact(l))
	}
	if len(lines) > tail {
		lines = lines[len(lines)-tail:]
	}
	writeJSON(w, http.StatusOK, map[string]any{"env": env.ID, "container": target.Name, "tail": tail, "lines": lines})
}

func (s *Server) handleSolutionNodeAction(w http.ResponseWriter, r *http.Request, env catalog.Environment) {
	if !allowMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		Container string `json:"container"`
		Action    string `json:"action"`
		Confirm   bool   `json:"confirm"`
	}
	if !decodeCatJSON(w, r, 4<<10, &req) {
		return
	}
	act := strings.ToLower(strings.TrimSpace(req.Action))
	if act != "start" && act != "stop" && act != "restart" {
		writeCatErr(w, http.StatusBadRequest, "action must be start, stop, or restart")
		return
	}
	if (act == "stop" || act == "restart") && !req.Confirm {
		writeCatErr(w, http.StatusBadRequest, "confirmation required for "+act)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	ctrs, ok := s.envContainers(w, ctx, env)
	if !ok {
		return
	}
	ctr, ok := findEnvContainer(ctrs, req.Container)
	if !ok {
		writeCatErr(w, http.StatusBadRequest, "container does not belong to "+env.ID)
		return
	}
	out, se, code, err := s.cfg.Runner.Run(ctx, nil, "docker", act, ctr.Name)
	if err != nil || code != 0 {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "env": env.ID, "container": ctr.Name, "action": act, "output": "", "error": s.redact(errMsg(se, err))})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "env": env.ID, "container": ctr.Name, "action": act, "output": strings.TrimSpace(s.redact(string(out))), "error": ""})
}

func (s *Server) handleSolutionSwitchover(w http.ResponseWriter, r *http.Request, env catalog.Environment) {
	if !allowMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		Target  string `json:"target"`
		Confirm bool   `json:"confirm"`
	}
	if !decodeCatJSON(w, r, 4<<10, &req) {
		return
	}
	if !envSupportsSwitchover(env.ID) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "supported": false, "env": env.ID, "target": "", "message": fmt.Sprintf("switchover not supported for %s (%s)", env.ID, env.Engine), "error": ""})
		return
	}
	if !req.Confirm {
		writeCatErr(w, http.StatusBadRequest, "confirmation required for switchover")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	ctrs, ok := s.envContainers(w, ctx, env)
	if !ok {
		return
	}
	target := strings.TrimSpace(req.Target)
	if target != "" {
		if c, ok := findEnvContainer(ctrs, target); !ok || c.State != "running" || c.Kind != "node" {
			writeCatErr(w, http.StatusBadRequest, "target is not a running node of "+env.ID)
			return
		}
	}
	supported, chosen, msg, err := s.execSolutionSwitchover(ctx, env, ctrs, target)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "supported": supported, "env": env.ID, "target": chosen, "message": "", "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "supported": supported, "env": env.ID, "target": chosen, "message": msg, "error": ""})
}

func (s *Server) handleSolutionDatasets(w http.ResponseWriter, r *http.Request, env catalog.Environment) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), defaultStatusTimeout)
	defer cancel()
	all, _ := s.listDockerContainers(ctx)
	supported, list := s.listSolutionDatasets(ctx, env, matchEnvContainers(env, all))
	writeJSON(w, http.StatusOK, map[string]any{"env": env.ID, "engine": env.Engine, "supported": supported, "datasets": list})
}

func (s *Server) handleSolutionDatasetInject(w http.ResponseWriter, r *http.Request, env catalog.Environment) {
	if !allowMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		Dataset   string `json:"dataset"`
		Container string `json:"container"`
	}
	if !decodeCatJSON(w, r, 4<<10, &req) {
		return
	}
	fam := engineFamily(env.Engine)
	var spec solDatasetSpec
	found := false
	for _, sp := range solDatasets {
		if sp.id == strings.ToLower(strings.TrimSpace(req.Dataset)) && sp.family == fam {
			spec, found = sp, true
			break
		}
	}
	if !found {
		writeCatErr(w, http.StatusBadRequest, "dataset not compatible with "+env.Engine)
		return
	}
	if !s.solDatasetAvailable(spec) {
		writeCatErr(w, http.StatusBadRequest, "dataset files not found under test_db")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), defaultStatusTimeout)
	defer cancel()
	ctrs, ok := s.envContainers(w, ctx, env)
	if !ok {
		return
	}
	target := strings.TrimSpace(req.Container)
	if target != "" {
		if c, ok := findEnvContainer(ctrs, target); !ok || c.State != "running" || c.Kind != "node" {
			writeCatErr(w, http.StatusBadRequest, "container is not a running node of "+env.ID)
			return
		}
	} else {
		for _, c := range ctrs {
			if c.State != "running" || c.Kind != "node" {
				continue
			}
			if target == "" {
				target = c.Name
			}
			if n := s.probeSolutionNode(ctx, env, c); n.Reachable && !n.ReadOnly {
				target = c.Name
				break
			}
		}
		if target == "" {
			writeCatErr(w, http.StatusConflict, "no running node available for "+env.ID)
			return
		}
	}
	st := s.catStore()
	job, snap, err := st.start(env.ID, "inject:"+spec.id, fmt.Sprintf("Queued dataset %s on %s (%s)", spec.id, target, env.ID))
	if err != nil {
		writeCatErr(w, http.StatusConflict, err.Error())
		return
	}
	go func() {
		jCtx, jCancel := context.WithTimeout(s.cfg.BaseCtx, catJobTimeout)
		defer jCancel()
		if err := s.injectSolutionDataset(jCtx, env, target, spec, func(l string) { st.appendLog(s, job, l) }); err != nil {
			st.appendLog(s, job, err.Error())
			st.finish(s, job, "failed", 1, err.Error())
			return
		}
		st.appendLog(s, job, fmt.Sprintf("Dataset %s injected successfully on %s", spec.id, target))
		st.finish(s, job, "succeeded", 0, "")
	}()
	writeJSON(w, http.StatusAccepted, snap)
}
