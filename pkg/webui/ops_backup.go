package webui

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
)

const (
	opsMaxJobs    = 50
	opsJobTimeout = 10 * time.Minute
)

var (
	opsBackupDir            = "backups"
	opsAccessProxyRegistrar func(*Server, *http.ServeMux)
	opsValidFileRe          = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}\.(sql|archive|gz)$`)
	opsValidDBRe            = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_-]{0,63}$`)
	opsEnvPrefixRe          = regexp.MustCompile(`^([a-zA-Z0-9][a-zA-Z0-9-]*?)_\d{8}_\d{6}`)
	opsJobStoresMu          sync.Mutex
	opsJobStores            = map[*Server]*opsJobStore{}
)

func init() { opsRouteRegistrar = (*Server).registerOpsRoutes }

// OpsBackupFile describes a backup archive file in the host backup directory.
type OpsBackupFile struct {
	ID         string `json:"id"`
	Filename   string `json:"filename"`
	Env        string `json:"env"`
	Engine     string `json:"engine"`
	SizeBytes  int64  `json:"size_bytes"`
	ModifiedAt string `json:"modified_at"`
}

// OpsJob tracks an asynchronous backup or restore execution.
type OpsJob struct {
	ID         string   `json:"id"`
	Kind       string   `json:"kind"`
	Env        string   `json:"env"`
	Engine     string   `json:"engine"`
	Database   string   `json:"database"`
	Filename   string   `json:"filename"`
	Container  string   `json:"container"`
	Status     string   `json:"status"`
	StartedAt  string   `json:"started_at"`
	FinishedAt string   `json:"finished_at"`
	ExitCode   int      `json:"exit_code"`
	SizeBytes  int64    `json:"size_bytes"`
	Logs       []string `json:"logs"`
	Error      string   `json:"error"`
}

type opsJobStore struct {
	mu    sync.RWMutex
	seq   int
	order []string
	jobs  map[string]*OpsJob
}

func opsErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func opsDecode(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(dst); err != nil {
		opsErr(w, http.StatusBadRequest, "invalid JSON request")
		return false
	}
	return true
}

func (s *Server) registerOpsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/ops/backups", s.guardAPI(s.handleOpsBackups))
	mux.HandleFunc("/api/ops/backups/delete", s.guardAPI(s.handleOpsBackupDeletePost))
	mux.HandleFunc("/api/ops/backups/", s.guardAPI(s.handleOpsBackupByName))
	mux.HandleFunc("/api/ops/jobs", s.guardAPI(s.handleOpsJobs))
	mux.HandleFunc("/api/ops/jobs/", s.guardAPI(s.handleOpsJobByID))
	if opsAccessProxyRegistrar != nil {
		opsAccessProxyRegistrar(s, mux)
	}
}

func (s *Server) opsJobs() *opsJobStore {
	opsJobStoresMu.Lock()
	defer opsJobStoresMu.Unlock()
	if st, ok := opsJobStores[s]; ok {
		return st
	}
	st := &opsJobStore{jobs: make(map[string]*OpsJob)}
	opsJobStores[s] = st
	return st
}

func (st *opsJobStore) create(kind, env, engine, db, file, ctr string) *OpsJob {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.seq++
	j := &OpsJob{
		ID: fmt.Sprintf("ops-%d", st.seq), Kind: kind, Env: env, Engine: engine,
		Database: db, Filename: file, Container: ctr, Status: "running",
		StartedAt: time.Now().UTC().Format(time.RFC3339), Logs: []string{},
	}
	st.jobs[j.ID] = j
	st.order = append([]string{j.ID}, st.order...)
	if len(st.order) > opsMaxJobs {
		delete(st.jobs, st.order[len(st.order)-1])
		st.order = st.order[:opsMaxJobs]
	}
	return opsCloneJob(j)
}

func (st *opsJobStore) log(id, line string) {
	if line == "" {
		return
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if j, ok := st.jobs[id]; ok {
		j.Logs = append(j.Logs, line)
	}
}

func (st *opsJobStore) finish(id string, code int, size int64, errText string) {
	st.mu.Lock()
	defer st.mu.Unlock()
	if j, ok := st.jobs[id]; ok {
		j.ExitCode, j.SizeBytes, j.Error = code, size, errText
		j.FinishedAt = time.Now().UTC().Format(time.RFC3339)
		j.Status = "failed"
		if code == 0 && errText == "" {
			j.Status = "succeeded"
		}
	}
}

func (st *opsJobStore) get(id string) (*OpsJob, bool) {
	st.mu.RLock()
	defer st.mu.RUnlock()
	j, ok := st.jobs[id]
	if !ok {
		return nil, false
	}
	return opsCloneJob(j), true
}

func (st *opsJobStore) list() []OpsJob {
	st.mu.RLock()
	defer st.mu.RUnlock()
	out := make([]OpsJob, 0, len(st.order))
	for _, id := range st.order {
		if j, ok := st.jobs[id]; ok {
			out = append(out, *opsCloneJob(j))
		}
	}
	return out
}

func opsCloneJob(j *OpsJob) *OpsJob {
	cp := *j
	cp.Logs = append([]string{}, j.Logs...)
	return &cp
}

func opsCatalogEnvs() []catalog.Environment {
	envs := catalog.DefaultCatalog().Filter("", "", true, false)
	for _, e := range envs {
		if e.ID == "innodb97" {
			return envs
		}
	}
	return append(envs, catalog.Environment{
		ID: "innodb97", Category: catalog.CategoryCluster, Engine: "mysql", Version: "9.7",
		Description: "MySQL 9.7 InnoDB Cluster + HAProxy", ComposeFiles: []string{"docker-compose-innodb97-cluster.yml"},
		Container: "mysql97_node1", Status: catalog.StatusActive, DefaultPort: 6946,
		RequiredCerts: []string{"ssl/innodb97/ca-cert.pem", "ssl/innodb97/server-cert.pem"},
	})
}

func opsLookupEnv(id string) (catalog.Environment, bool) {
	t := strings.ToLower(strings.TrimSpace(id))
	for _, e := range opsCatalogEnvs() {
		if e.ID == t {
			return e, true
		}
	}
	return catalog.Environment{}, false
}

// opsValidateFilename enforces a strict basename allowlist inside opsBackupDir.
func opsValidateFilename(name string) (string, error) {
	if name == "" || strings.Contains(name, "..") || strings.ContainsAny(name, `/\`) || filepath.Base(name) != name || !opsValidFileRe.MatchString(name) {
		return "", errors.New("invalid backup filename")
	}
	base := filepath.Clean(opsBackupDir)
	full := filepath.Clean(filepath.Join(base, name))
	if rel, err := filepath.Rel(base, full); err != nil || rel != name || strings.HasPrefix(rel, "..") {
		return "", errors.New("backup path escapes backup directory")
	}
	return full, nil
}

func opsInferEnvEngine(filename string) (string, string) {
	envID := ""
	if m := opsEnvPrefixRe.FindStringSubmatch(filename); len(m) == 2 {
		envID = strings.ToLower(m[1])
	} else if i := strings.Index(filename, "_"); i > 0 {
		envID = strings.ToLower(filename[:i])
	}
	if env, ok := opsLookupEnv(envID); ok {
		return env.ID, env.Engine
	}
	if strings.HasSuffix(strings.ToLower(filename), ".archive") {
		return envID, "mongodb"
	}
	return envID, "unknown"
}

func (s *Server) handleOpsBackups(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	entries, err := os.ReadDir(opsBackupDir)
	files := []OpsBackupFile{}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		opsErr(w, http.StatusInternalServerError, "failed to read backup directory")
		return
	}
	for _, e := range entries {
		if !e.Type().IsRegular() {
			continue
		}
		full, err := opsValidateFilename(e.Name())
		if err != nil {
			continue
		}
		if fi, err := os.Lstat(full); err == nil && fi.Mode().IsRegular() {
			envID, eng := opsInferEnvEngine(e.Name())
			files = append(files, OpsBackupFile{e.Name(), e.Name(), envID, eng, fi.Size(), fi.ModTime().UTC().Format(time.RFC3339)})
		}
	}
	sort.Slice(files, func(i, j int) bool {
		if files[i].ModifiedAt != files[j].ModifiedAt {
			return files[i].ModifiedAt > files[j].ModifiedAt
		}
		return files[i].Filename > files[j].Filename
	})
	writeJSON(w, http.StatusOK, map[string]any{"backup_dir": opsBackupDir, "backups": files, "jobs": s.opsJobs().list()})
}

func (s *Server) handleOpsBackupDeletePost(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		Filename string `json:"filename"`
		Confirm  bool   `json:"confirm"`
	}
	if !opsDecode(w, r, &req) {
		return
	}
	if !req.Confirm {
		opsErr(w, http.StatusBadRequest, "delete requires confirm:true")
		return
	}
	s.deleteOpsBackupFile(w, req.Filename)
}

func (s *Server) handleOpsBackupByName(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodDelete) {
		return
	}
	if strings.Contains(strings.ToLower(r.URL.RawPath), "%2f") || strings.Contains(strings.ToLower(r.URL.RawPath), "%5c") {
		opsErr(w, http.StatusBadRequest, "invalid backup filename")
		return
	}
	s.deleteOpsBackupFile(w, strings.TrimPrefix(r.URL.Path, "/api/ops/backups/"))
}

func (s *Server) deleteOpsBackupFile(w http.ResponseWriter, name string) {
	full, err := opsValidateFilename(name)
	if err != nil {
		opsErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if fi, err := os.Lstat(full); err != nil || !fi.Mode().IsRegular() {
		opsErr(w, http.StatusNotFound, "backup file not found")
		return
	}
	if err := os.Remove(full); err != nil {
		opsErr(w, http.StatusInternalServerError, "failed to delete backup")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "filename": name})
}

func (s *Server) handleOpsJobs(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"jobs": s.opsJobs().list()})
}

func (s *Server) handleOpsJobByID(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	job, ok := s.opsJobs().get(strings.TrimPrefix(r.URL.Path, "/api/ops/jobs/"))
	if !ok {
		opsErr(w, http.StatusNotFound, "job not found")
		return
	}
	writeJSON(w, http.StatusOK, job)
}
