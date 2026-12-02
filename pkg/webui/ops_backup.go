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
	opsStreamExec           = defaultOpsStreamExec
	opsRemove               = os.Remove
	opsAccessProxyRegistrar func(*Server, *http.ServeMux)
	opsEnvContainerMatcher  func(envID, name, svc string) bool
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
		byExtra := opsEnvContainerMatcher != nil && opsEnvContainerMatcher(env.ID, c.Name, c.Service)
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

func (s *Server) opsPickTarget(ctx context.Context, env catalog.Environment) (string, error) {
	pods := s.opsEnvPods(ctx, env)
	if len(pods) == 0 {
		return "", fmt.Errorf("environment %s is not running", env.ID)
	}
	want := env.Container
	if env.ID == "pgpool" {
		want = "pg_node1"
	}
	for _, p := range pods {
		if p.Name == want || p.Service == want {
			return p.Name, nil
		}
	}
	return pods[0].Name, nil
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

func opsNeedMariaFallback(engine string, code int, se []byte) bool {
	return engine == "mariadb" && (code == 127 || strings.Contains(strings.ToLower(string(se)), "not found"))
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
	ctr, err := s.opsPickTarget(r.Context(), env)
	if err != nil {
		opsErr(w, http.StatusConflict, err.Error())
		return
	}
	ext := "sql"
	if env.Engine == "mongodb" {
		ext = "archive"
	}
	filename := opsUniqueBackupName(env.ID, ext)
	job := s.opsJobs().create("backup", env.ID, env.Engine, db, filename, ctr)
	go s.runOpsBackupJob(job.ID, env, ctr, db, filename)
	writeJSON(w, http.StatusAccepted, job)
}

func (s *Server) opsBuildBackupCmd(env catalog.Environment, ctr, db string, fallback bool) ([]string, []byte) {
	switch env.Engine {
	case "mysql", "percona", "mariadb":
		bin := "mysqldump"
		if env.Engine == "mariadb" && !fallback {
			bin = "mariadb-dump"
		}
		a := []string{"exec", "-e", "MYSQL_PWD=" + s.cfg.Password, ctr, bin, "-uroot", "--single-transaction", "--routines", "--triggers"}
		if env.Engine != "mariadb" {
			a = append(a, "--set-gtid-purged=OFF")
		}
		if db != "" {
			return append(a, "--databases", db), nil
		}
		return append(a, "--all-databases"), nil
	case "postgres":
		if db != "" {
			return []string{"exec", "-e", "PGPASSWORD=" + s.cfg.Password, ctr, "pg_dump", "-U", "postgres", "-d", db}, nil
		}
		return []string{"exec", "-e", "PGPASSWORD=" + s.cfg.Password, ctr, "pg_dumpall", "-U", "postgres"}, nil
	case "mongodb":
		a := []string{"exec", ctr, "mongodump", "--tls", "--tlsAllowInvalidCertificates", "--tlsCertificateKeyFile", "/etc/ssl/mongo/mongodb.pem", "--archive"}
		if db != "" {
			a = append(a, "--db", db)
		}
		return a, nil
	case "yugabytedb":
		target := db
		if target == "" {
			target = "labdb"
		}
		return []string{"exec", ctr, "/home/yugabyte/bin/ysql_dump", "-h", strings.ReplaceAll(ctr, "_", "-"), "-p", "5433", "-U", "yugabyte", "-d", target}, nil
	case "cockroachdb":
		sql := "SHOW CREATE ALL TABLES;\n"
		if db != "" {
			sql = fmt.Sprintf("USE \"%s\";\nSHOW CREATE ALL TABLES;\n", db)
		}
		return []string{"exec", "-i", ctr, "/cockroach/cockroach", "sql", "--insecure", "--host=" + ctr + ":26257", "--format=raw"}, []byte(sql)
	}
	return nil, nil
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
	if env.Engine == "cockroachdb" {
		_, _ = tmp.WriteString("-- CockroachDB SQL schema export (full cluster dump requires BACKUP INTO 'nodelocal://1/...')\n")
		store.log(jobID, "Note: exporting CockroachDB SQL schema; full dump requires nodelocal BACKUP")
	}
	args, stdinBytes := s.opsBuildBackupCmd(env, ctr, db, false)
	var stdin io.Reader
	if len(stdinBytes) > 0 {
		stdin = bytes.NewReader(stdinBytes)
	}
	se, code, err := opsStreamExec(ctx, stdin, tmp, "docker", args...)
	if (err != nil || code != 0) && opsNeedMariaFallback(env.Engine, code, se) {
		store.log(jobID, "mariadb-dump unavailable; retrying with mysqldump")
		_, _ = tmp.Seek(0, io.SeekStart)
		_ = tmp.Truncate(0)
		args, _ = s.opsBuildBackupCmd(env, ctr, db, true)
		se, code, err = opsStreamExec(ctx, nil, tmp, "docker", args...)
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
	st.mu.RLock()
	defer st.mu.RUnlock()
	for _, j := range st.jobs {
		if j.Kind == "restore" && j.Env == env && j.Status == "running" {
			return true
		}
	}
	return false
}

func (s *Server) opsPickRestoreTarget(ctx context.Context, env catalog.Environment) (string, error) {
	pods := s.opsEnvPods(ctx, env)
	if len(pods) == 0 {
		return "", fmt.Errorf("environment %s is not running", env.ID)
	}
	if env.ID == "repli" {
		for _, p := range pods {
			if p.Service == "mariadb_01" || strings.Contains(p.Name, "mariadb_01") {
				return p.Name, nil
			}
		}
	}
	if env.ID == "innodb" || env.ID == "innodb97" {
		for _, p := range pods {
			if out, _, code, err := s.runMySQLStdin(ctx, p.Name, "127.0.0.1", 3306, "", "SELECT @@read_only;\n", "", false); err == nil && code == 0 {
				if ls := splitNonEmptyLines(string(out)); len(ls) > 0 && strings.TrimSpace(ls[len(ls)-1]) == "0" {
					return p.Name, nil
				}
			}
		}
	}
	if env.ID == "patroni" {
		for _, p := range pods {
			if out, _, code, err := s.cfg.Runner.Run(ctx, []byte("SELECT pg_is_in_recovery();\n"), "docker", "exec", "-i", "-e", "PGPASSWORD="+s.cfg.Password, p.Name, "psql", "-U", "postgres", "-At"); err == nil && code == 0 && strings.TrimSpace(string(out)) == "f" {
				return p.Name, nil
			}
		}
	}
	return s.opsPickTarget(ctx, env)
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
	if (env.Engine == "mongodb") != strings.HasSuffix(strings.ToLower(req.Filename), ".archive") {
		opsErr(w, http.StatusBadRequest, "backup archive format does not match target engine")
		return
	}
	if s.opsJobs().hasRunningRestore(env.ID) {
		opsErr(w, http.StatusConflict, "restore already running for "+env.ID)
		return
	}
	ctr, err := s.opsPickRestoreTarget(r.Context(), env)
	if err != nil {
		opsErr(w, http.StatusConflict, err.Error())
		return
	}
	job := s.opsJobs().create("restore", env.ID, env.Engine, db, req.Filename, ctr)
	go s.runOpsRestoreJob(job.ID, env, ctr, db, req.Filename, fullPath)
	writeJSON(w, http.StatusAccepted, job)
}

func (s *Server) opsBuildRestoreCmd(env catalog.Environment, ctr, db string, fallback bool) []string {
	switch env.Engine {
	case "mysql", "percona", "mariadb":
		bin := "mysql"
		if env.Engine == "mariadb" && !fallback {
			bin = "mariadb"
		}
		a := []string{"exec", "-i", "-e", "MYSQL_PWD=" + s.cfg.Password, ctr, bin, "-uroot"}
		if db != "" {
			return append(a, db)
		}
		return a
	case "postgres":
		a := []string{"exec", "-i", "-e", "PGPASSWORD=" + s.cfg.Password, ctr, "psql", "-U", "postgres", "-v", "ON_ERROR_STOP=1"}
		if db != "" {
			return append(a, "-d", db)
		}
		return a
	case "mongodb":
		return []string{"exec", "-i", ctr, "mongorestore", "--tls", "--tlsAllowInvalidCertificates", "--tlsCertificateKeyFile", "/etc/ssl/mongo/mongodb.pem", "--archive", "--drop"}
	case "yugabytedb":
		target := db
		if target == "" {
			target = "labdb"
		}
		return []string{"exec", "-i", ctr, "/home/yugabyte/bin/ysqlsh", "-h", strings.ReplaceAll(ctr, "_", "-"), "-p", "5433", "-U", "yugabyte", "-d", target}
	case "cockroachdb":
		return []string{"exec", "-i", ctr, "/cockroach/cockroach", "sql", "--insecure", "--host=" + ctr + ":26257"}
	}
	return nil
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
		rd, closeFn, err := opsOpenRestoreReader(fullPath)
		if err != nil {
			return nil, nil, 1, err
		}
		defer closeFn()
		outBuf := &limitedBuffer{limit: 64 << 10}
		se, code, err := opsStreamExec(ctx, rd, outBuf, "docker", s.opsBuildRestoreCmd(env, ctr, db, fallback)...)
		return outBuf.buf.Bytes(), se, code, err
	}
	out, se, code, err := runOnce(false)
	if (err != nil || code != 0) && opsNeedMariaFallback(env.Engine, code, se) {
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
