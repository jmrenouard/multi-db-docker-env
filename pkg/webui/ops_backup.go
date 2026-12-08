package webui

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
	"github.com/jmrenouard/multi-db-docker-env/pkg/ops"
)

const opsJobTimeout = 10 * time.Minute

var (
	errOpsRestoreBusy = errors.New("restore already running")
	opsBackupDir      = "backups"
	opsStreamExec  = defaultOpsStreamExec
	opsRemove      = os.Remove
	opsValidFileRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}\.(sql|archive|gz)$`)
	opsValidDBRe   = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_-]{0,63}$`)
	opsEnvPrefixRe = regexp.MustCompile(`^([a-zA-Z0-9][a-zA-Z0-9-]*?)_\d{8}_\d{6}`)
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

type opsJobStore struct{ store *jobStore }

type opsLiveCtr struct {
	Name, Image, Status, Ports, Service, ConfigFiles string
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
	mux.HandleFunc("/api/ops/backups/create", s.guardAPI(s.handleOpsBackupCreate))
	mux.HandleFunc("/api/ops/backups/restore", s.guardAPI(s.handleOpsBackupRestore))
	mux.HandleFunc("/api/ops/backups/delete", s.guardAPI(s.handleOpsBackupDeletePost))
	mux.HandleFunc("/api/ops/backups/", s.guardAPI(s.handleOpsBackupByName))
	mux.HandleFunc("/api/ops/jobs", s.guardAPI(s.handleOpsJobs))
	mux.HandleFunc("/api/ops/jobs/", s.guardAPI(s.handleOpsJobByID))
	s.registerOpsAccessProxyRoutes(mux)
}

func (s *Server) opsJobs() *opsJobStore { return &opsJobStore{store: s.jobStore()} }

func opsJobToDTO(e jobEntry) OpsJob {
	return OpsJob{ID: e.ID, Kind: e.Kind, Env: e.Env, Engine: e.Engine, Database: e.Database, Filename: e.Filename, Container: e.Container, Status: e.Status, StartedAt: e.StartedAt, FinishedAt: e.FinishedAt, ExitCode: e.ExitCode, SizeBytes: e.SizeBytes, Logs: e.Logs, Error: e.Error}
}

func (st *opsJobStore) create(kind, env, engine, db, file, ctr string) (*OpsJob, error) {
	var conflict func(*jobEntry) error
	if kind == "restore" {
		conflict = func(cur *jobEntry) error {
			if cur.Kind == "restore" && cur.Env == env && cur.Status == "running" {
				return fmt.Errorf("%w for %s", errOpsRestoreBusy, env)
			}
			return nil
		}
	}
	e, err := st.store.create("ops", conflict, func(cur *jobEntry) {
		cur.Kind, cur.Env, cur.Engine, cur.Database, cur.Filename, cur.Container = kind, env, engine, db, file, ctr
	})
	if err != nil {
		return nil, err
	}
	dto := opsJobToDTO(e)
	return &dto, nil
}

func (st *opsJobStore) log(id, line string) {
	if line != "" {
		st.store.appendLogs(id, false, line)
	}
}

func (st *opsJobStore) finish(id string, code int, size int64, errText string) {
	status := "failed"
	if code == 0 && errText == "" {
		status = "succeeded"
	}
	st.store.finish(id, status, code, errText, func(e *jobEntry) { e.SizeBytes = size })
}

func (st *opsJobStore) get(id string) (*OpsJob, bool) {
	e, ok := st.store.get("ops", id)
	if !ok {
		return nil, false
	}
	dto := opsJobToDTO(e)
	return &dto, true
}

func (st *opsJobStore) list() []OpsJob {
	entries := st.store.list("ops")
	out := make([]OpsJob, len(entries))
	for i, e := range entries {
		out[i] = opsJobToDTO(e)
	}
	return out
}

func opsCatalogEnvs() []catalog.Environment {
	return catalog.DefaultCatalog().Filter("", "", true, false)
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
	for i := 0; i < 5; i++ {
		err = opsRemove(full)
		if err == nil || (i > 0 && errors.Is(err, os.ErrNotExist)) {
			writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "filename": name})
			return
		}
		if errors.Is(err, os.ErrNotExist) {
			break
		}
		if i < 4 {
			time.Sleep(80 * time.Millisecond)
		}
	}
	opsErr(w, http.StatusInternalServerError, "failed to delete backup")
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

// defaultOpsStreamExec streams stdin/stdout directly to avoid buffering large dumps in RAM.
func defaultOpsStreamExec(ctx context.Context, stdin io.Reader, stdout io.Writer, name string, args ...string) ([]byte, int, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin, cmd.Stdout = stdin, stdout
	errBuf := &limitedBuffer{limit: 64 << 10}
	cmd.Stderr = errBuf
	err := cmd.Run()
	code := 0
	if cmd.ProcessState != nil {
		code = cmd.ProcessState.ExitCode()
	} else if err != nil {
		code = 1
	}
	return errBuf.buf.Bytes(), code, err
}

func (s *Server) opsLiveContainers(ctx context.Context) []opsLiveCtr {
	out, _, code, err := s.cfg.Runner.Run(ctx, nil, "docker", "ps", "--format",
		"{{.Names}}\t{{.Image}}\t{{.Status}}\t{{.Ports}}\t{{.Label \"com.docker.compose.service\"}}\t{{.Label \"com.docker.compose.project.config_files\"}}")
	if err != nil || code != 0 {
		return nil
	}
	var res []opsLiveCtr
	for _, line := range splitNonEmptyLines(string(out)) {
		p := append(strings.Split(line, "\t"), "", "", "", "", "", "")
		res = append(res, opsLiveCtr{p[0], p[1], p[2], p[3], p[4], p[5]})
	}
	return res
}

func opsIsNonDB(name, svc string) bool {
	s := strings.ToLower(name + " " + svc)
	return strings.Contains(s, "haproxy") || strings.Contains(s, "traefik") ||
		strings.EqualFold(name, "pgpool") || strings.EqualFold(svc, "pgpool") ||
		strings.HasPrefix(strings.ToLower(name), "etcd") || strings.Contains(s, "bucardo_daemon")
}

func opsMatchEnvLive(env catalog.Environment, live []opsLiveCtr) []opsLiveCtr {
	var matched []opsLiveCtr
	for _, c := range live {
		if env.Category == catalog.CategoryStandalone {
			if c.Name == env.Container || c.Service == env.ID {
				matched = append(matched, c)
			}
			continue
		}
		byCompose := len(env.ComposeFiles) > 0 && strings.Contains(strings.ToLower(c.ConfigFiles), strings.ToLower(env.ComposeFiles[0]))
		byExtra := envMatchesNodeOrProxy(env, c.Name, c.Service)
		if byCompose || c.Name == env.Container || c.Service == env.Container || byExtra {
			matched = append(matched, c)
		}
	}
	return matched
}

func (s *Server) opsEnvPods(ctx context.Context, env catalog.Environment) []opsLiveCtr {
	var pods []opsLiveCtr
	for _, c := range opsMatchEnvLive(env, s.opsLiveContainers(ctx)) {
		if !opsIsNonDB(c.Name, c.Service) {
			pods = append(pods, c)
		}
	}
	return pods
}

func opsUniqueBackupName(envID, ext string) string {
	ts := time.Now().UTC().Format("20060102_150405")
	name := fmt.Sprintf("%s_%s.%s", envID, ts, ext)
	for i := 1; i < 100; i++ {
		if _, err := os.Lstat(filepath.Join(opsBackupDir, name)); errors.Is(err, os.ErrNotExist) {
			break
		}
		name = fmt.Sprintf("%s_%s_%d.%s", envID, ts, i, ext)
	}
	return name
}

func (s *Server) handleOpsBackupCreate(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		Env      string `json:"env"`
		Database string `json:"database"`
	}
	if !opsDecode(w, r, &req) {
		return
	}
	env, ok := opsLookupEnv(req.Env)
	if !ok {
		opsErr(w, http.StatusBadRequest, "unknown or EOL environment")
		return
	}
	db := strings.TrimSpace(req.Database)
	if db != "" && !opsValidDBRe.MatchString(db) {
		opsErr(w, http.StatusBadRequest, "invalid database name")
		return
	}
	ctr, err := s.opsPickPrimaryTarget(r.Context(), env)
	if err != nil {
		opsErr(w, http.StatusConflict, err.Error())
		return
	}
	ext := "sql"
	if env.Engine == "mongodb" {
		ext = "archive"
	}
	filename := opsUniqueBackupName(env.ID, ext)
	job, err := s.opsJobs().create("backup", env.ID, env.Engine, db, filename, ctr)
	if err != nil {
		opsErr(w, http.StatusConflict, err.Error())
		return
	}
	go s.runOpsBackupJob(job.ID, env, ctr, db, filename)
	writeJSON(w, http.StatusAccepted, job)
}

func (s *Server) runOpsBackupJob(jobID string, env catalog.Environment, ctr, db, filename string) {
	store := s.opsJobs()
	ctx, cancel := context.WithTimeout(s.cfg.BaseCtx, opsJobTimeout)
	defer cancel()
	finalPath, err := opsValidateFilename(filename)
	if err == nil {
		err = os.MkdirAll(opsBackupDir, 0755)
	}
	if err != nil {
		store.finish(jobID, 1, 0, s.redact(err.Error()))
		return
	}
	tmp, err := os.CreateTemp(opsBackupDir, ".tmp-backup-*")
	if err != nil {
		store.finish(jobID, 1, 0, s.redact(err.Error()))
		return
	}
	tmpPath, cleanTmp := tmp.Name(), true
	defer func() {
		_ = tmp.Close()
		if cleanTmp {
			_ = os.Remove(tmpPath)
		}
	}()
	store.log(jobID, fmt.Sprintf("Starting %s backup for %s on %s -> %s", env.Engine, env.ID, ctr, filename))
	runOnce := func(fb bool) ([]byte, int, error) {
		args, in, note, bErr := ops.BuildBackupCmd(env, ctr, db, s.cfg.Password, fb)
		if bErr != nil {
			return nil, 1, bErr
		}
		if !fb && note != "" {
			_, _ = tmp.WriteString(note + "\n")
			store.log(jobID, "Note: "+strings.TrimPrefix(note, "-- "))
		}
		var r io.Reader
		if len(in) > 0 {
			r = bytes.NewReader(in)
		}
		return opsStreamExec(ctx, r, tmp, "docker", args...)
	}
	se, code, err := runOnce(false)
	if (err != nil || code != 0) && ops.NeedMariaFallback(env.Engine, code, se) {
		store.log(jobID, "mariadb-dump unavailable; retrying with mysqldump")
		_, _ = tmp.Seek(0, io.SeekStart)
		_ = tmp.Truncate(0)
		se, code, err = runOnce(true)
	}
	if err != nil || code != 0 {
		msg := s.redact(errMsg(se, err))
		store.log(jobID, "Backup failed: "+msg)
		store.finish(jobID, max(code, 1), 0, msg)
		return
	}
	var sz int64
	if fi, stErr := tmp.Stat(); stErr == nil {
		sz = fi.Size()
	}
	if err = tmp.Close(); err == nil {
		err = os.Rename(tmpPath, finalPath)
	}
	if err != nil {
		store.finish(jobID, 1, 0, s.redact(err.Error()))
		return
	}
	cleanTmp = false
	store.log(jobID, fmt.Sprintf("Backup completed (%d bytes): %s", sz, filename))
	store.finish(jobID, 0, sz, "")
}

func (st *opsJobStore) hasRunningRestore(env string) bool {
	return st.store.any("ops", func(e *jobEntry) bool {
		return e.Kind == "restore" && e.Env == env && e.Status == "running"
	})
}

func (s *Server) opsPickPrimaryTarget(ctx context.Context, env catalog.Environment) (string, error) {
	pods := s.opsEnvPods(ctx, env)
	if len(pods) == 0 {
		return "", fmt.Errorf("environment %s is not running", env.ID)
	}
	cands := make([]string, len(pods))
	for i, p := range pods {
		cands[i] = p.Name
	}
	return ops.PickPrimaryContainer(ctx, s.cfg.Runner, env, s.cfg.Password, cands), nil
}

func (s *Server) handleOpsBackupRestore(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		Env      string `json:"env"`
		Filename string `json:"filename"`
		Database string `json:"database"`
		Confirm  bool   `json:"confirm"`
	}
	if !opsDecode(w, r, &req) {
		return
	}
	if !req.Confirm {
		opsErr(w, http.StatusBadRequest, "restore requires confirm:true")
		return
	}
	env, ok := opsLookupEnv(req.Env)
	if !ok {
		opsErr(w, http.StatusBadRequest, "unknown or EOL environment")
		return
	}
	db := strings.TrimSpace(req.Database)
	if db != "" && !opsValidDBRe.MatchString(db) {
		opsErr(w, http.StatusBadRequest, "invalid database name")
		return
	}
	fullPath, err := opsValidateFilename(req.Filename)
	if err != nil {
		opsErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if fi, err := os.Lstat(fullPath); err != nil || !fi.Mode().IsRegular() {
		opsErr(w, http.StatusNotFound, "backup file not found")
		return
	}
	if _, err := ops.BuildRestoreCmd(env, env.Container, db, s.cfg.Password, req.Filename, false); err != nil {
		opsErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if s.opsJobs().hasRunningRestore(env.ID) {
		opsErr(w, http.StatusConflict, "restore already running for "+env.ID)
		return
	}
	ctr, err := s.opsPickPrimaryTarget(r.Context(), env)
	if err != nil {
		opsErr(w, http.StatusConflict, err.Error())
		return
	}
	job, err := s.opsJobs().create("restore", env.ID, env.Engine, db, req.Filename, ctr)
	if err != nil {
		if errors.Is(err, errOpsRestoreBusy) {
			opsErr(w, http.StatusConflict, err.Error())
			return
		}
		opsErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	go s.runOpsRestoreJob(job.ID, env, ctr, db, req.Filename, fullPath)
	writeJSON(w, http.StatusAccepted, job)
}

func opsOpenRestoreReader(fullPath string) (io.Reader, func(), error) {
	f, err := os.Open(fullPath)
	if err != nil {
		return nil, nil, err
	}
	if strings.HasSuffix(strings.ToLower(fullPath), ".gz") {
		gz, err := gzip.NewReader(f)
		if err != nil {
			_ = f.Close()
			return nil, nil, err
		}
		return gz, func() { _ = gz.Close(); _ = f.Close() }, nil
	}
	return f, func() { _ = f.Close() }, nil
}

func (s *Server) runOpsRestoreJob(jobID string, env catalog.Environment, ctr, db, filename, fullPath string) {
	store := s.opsJobs()
	ctx, cancel := context.WithTimeout(s.cfg.BaseCtx, opsJobTimeout)
	defer cancel()
	store.log(jobID, fmt.Sprintf("Starting %s restore of %s into %s (%s)", env.Engine, filename, env.ID, ctr))
	runOnce := func(fallback bool) ([]byte, []byte, int, error) {
		a, err := ops.BuildRestoreCmd(env, ctr, db, s.cfg.Password, filename, fallback)
		if err != nil {
			return nil, nil, 1, err
		}
		rd, closeFn, err := opsOpenRestoreReader(fullPath)
		if err != nil {
			return nil, nil, 1, err
		}
		defer closeFn()
		outBuf := &limitedBuffer{limit: 64 << 10}
		se, code, err := opsStreamExec(ctx, rd, outBuf, "docker", a...)
		return outBuf.buf.Bytes(), se, code, err
	}
	out, se, code, err := runOnce(false)
	if (err != nil || code != 0) && ops.NeedMariaFallback(env.Engine, code, se) {
		store.log(jobID, "mariadb client unavailable; retrying with mysql")
		out, se, code, err = runOnce(true)
	}
	for _, line := range splitNonEmptyLines(s.redact(string(out))) {
		store.log(jobID, line)
	}
	if err != nil || code != 0 {
		msg := s.redact(errMsg(se, err))
		store.log(jobID, "Restore failed: "+msg)
		store.finish(jobID, max(code, 1), 0, msg)
		return
	}
	store.log(jobID, fmt.Sprintf("Restore completed successfully on %s", ctr))
	store.finish(jobID, 0, 0, "")
}
