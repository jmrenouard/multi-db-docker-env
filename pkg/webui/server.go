package webui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
)

const (
	defaultQueryTimeout  = 15 * time.Second
	defaultStatusTimeout = 5 * time.Second
)

var (
	validDBName           = regexp.MustCompile(`^[A-Za-z0-9_]{1,64}$`)
	adminRouteRegistrar   func(*Server, *http.ServeMux)
	catalogRouteRegistrar func(*Server, *http.ServeMux)
	opsRouteRegistrar     func(*Server, *http.ServeMux)
)

// Runner executes external commands with optional stdin input.
type Runner interface {
	Run(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, []byte, int, error)
}

// StatsFetcher retrieves HAProxy stats content from a URL.
type StatsFetcher func(ctx context.Context, statsURL string) (string, error)

// NodeSpec identifies one MySQL cluster member.
type NodeSpec struct {
	ID, Container string
	HostPort      int
}

// ClusterProfile describes a MySQL Group Replication topology.
type ClusterProfile struct {
	Env, EngineVersion, ProxyContainer string
	RWPort, ROPort, StatsPort          int
	Nodes                              []NodeSpec
}

// TargetInfo describes an allowlisted SQL execution target.
type TargetInfo struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Kind  string `json:"kind"`
	Port  int    `json:"port"`
}

func envNodeHostPort(env catalog.Environment, nd catalog.NodeSpec) int {
	if nd.HostPort > 0 {
		return nd.HostPort
	}
	return max(nd.InternalPort, env.DefaultPort)
}

func envStatsPort(env catalog.Environment) int {
	if px, ok := catalog.PrimaryProxy(env); ok && px.Type == "haproxy" {
		return px.StatsPort
	}
	return 0
}

func envRoutes(env catalog.Environment) []targetRoute {
	out := make([]targetRoute, 0, len(env.Nodes)+2)
	for i, n := range env.Nodes {
		role := "Secondary"
		if i == 0 {
			role = "Primary"
		}
		hp := envNodeHostPort(env, n)
		out = append(out, targetRoute{n.ID, n.Container, "127.0.0.1", fmt.Sprintf("%s (%s :%d)", n.ID, role, hp), "node", 3306, hp})
	}
	if px, ok := catalog.PrimaryProxy(env); ok && px.Type == "haproxy" {
		out = append(out, targetRoute{"haproxy_rw", "", px.Container, fmt.Sprintf("HAProxy RW (:%d)", px.RWPort), "proxy", px.RWPort, px.RWPort})
		if px.ROPort > 0 {
			out = append(out, targetRoute{"haproxy_ro", "", px.Container, fmt.Sprintf("HAProxy RO (:%d)", px.ROPort), "proxy", px.ROPort, px.ROPort})
		}
	}
	return out
}

func envTargetInfos(env catalog.Environment) []TargetInfo {
	rs := envRoutes(env)
	out := make([]TargetInfo, len(rs))
	for i, r := range rs {
		out[i] = TargetInfo{r.ID, r.Label, r.Kind, r.HostPort}
	}
	return out
}

// DefaultProfiles returns built-in MySQL Group Replication profiles (8.4 and 9.7).
func DefaultProfiles() map[string]ClusterProfile {
	return map[string]ClusterProfile{
		"innodb": {
			"innodb", "8.4", "haproxy_innodb", 6446, 6447, 8407,
			[]NodeSpec{{"mysql_node1", "mysql_node1", 4411}, {"mysql_node2", "mysql_node2", 4412}, {"mysql_node3", "mysql_node3", 4413}},
		},
		"innodb97": {
			"innodb97", "9.7", "haproxy_innodb97", 6946, 6947, 8410,
			[]NodeSpec{{"mysql97_node1", "mysql97_node1", 4911}, {"mysql97_node2", "mysql97_node2", 4912}, {"mysql97_node3", "mysql97_node3", 4913}},
		},
	}
}

type targetRoute struct {
	ID, Container, Host, Label, Kind string
	Port, HostPort                   int
}

func (p ClusterProfile) routes() []targetRoute {
	out := make([]targetRoute, 0, len(p.Nodes)+2)
	for i, n := range p.Nodes {
		role := "Secondary"
		if i == 0 {
			role = "Primary"
		}
		out = append(out, targetRoute{n.ID, n.Container, "127.0.0.1", fmt.Sprintf("%s (%s :%d)", n.ID, role, n.HostPort), "node", 3306, n.HostPort})
	}
	if p.ProxyContainer == "" {
		return out
	}
	return append(out,
		targetRoute{"haproxy_rw", "", p.ProxyContainer, fmt.Sprintf("HAProxy RW (:%d)", p.RWPort), "proxy", p.RWPort, p.RWPort},
		targetRoute{"haproxy_ro", "", p.ProxyContainer, fmt.Sprintf("HAProxy RO (:%d)", p.ROPort), "proxy", p.ROPort, p.ROPort},
	)
}

func (p ClusterProfile) targetInfos() []TargetInfo {
	rs := p.routes()
	out := make([]TargetInfo, len(rs))
	for i, r := range rs {
		out[i] = TargetInfo{r.ID, r.Label, r.Kind, r.HostPort}
	}
	return out
}

// Config configures the Web UI HTTP server.
type Config struct {
	Env, Version, Password, TestDBDir, StatsURL string
	Port, StatsPort, MaxRows, MaxOutput         int
	Profile                                     *ClusterProfile
	CustomEnv                                   *catalog.Environment
	Runner                                      Runner
	StatsFetcher                                StatsFetcher
	QueryTimeout                                time.Duration
	BaseCtx                                     context.Context
	Assets                                      fs.FS
	Datasets                                    []DatasetSpec
}

type limitedBuffer struct {
	buf   bytes.Buffer
	limit int
}

func (l *limitedBuffer) Write(p []byte) (int, error) {
	if rem := l.limit - l.buf.Len(); rem > 0 {
		if len(p) > rem {
			p = p[:rem]
		}
		_, _ = l.buf.Write(p)
	}
	return len(p), nil
}

type realRunner struct{ maxOut int }

func (r *realRunner) Run(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, []byte, int, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if len(stdin) > 0 {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	outBuf, errBuf := &limitedBuffer{limit: r.maxOut}, &limitedBuffer{limit: r.maxOut}
	cmd.Stdout, cmd.Stderr = outBuf, errBuf
	err := cmd.Run()
	code := 0
	if cmd.ProcessState != nil {
		code = cmd.ProcessState.ExitCode()
	} else if err != nil {
		code = 1
	}
	return outBuf.buf.Bytes(), errBuf.buf.Bytes(), code, err
}

// Server serves the Web UI and JSON API endpoints.
type Server struct {
	cfg       Config
	env       catalog.Environment
	statsPort int
	profile   ClusterProfile
	routes    map[string]targetRoute
	datasets  []DatasetSpec
	dsMap     map[string]DatasetSpec
	mu        sync.Mutex
	jobs      *jobStore
}

// DetectEnv returns the active running environment ("innodb", "innodb97", or matching catalog env).
func DetectEnv(ctx context.Context, r Runner) string {
	if r == nil {
		r = &realRunner{maxOut: 64 << 10}
	}
	out, _, code, err := r.Run(ctx, nil, "docker", "ps", "--format", "{{.Names}}")
	if err != nil || code != 0 || strings.TrimSpace(string(out)) == "" {
		return "innodb"
	}
	names := string(out)
	if strings.Contains(names, "mysql_node1") {
		return "innodb"
	}
	if strings.Contains(names, "mysql97_node1") {
		return "innodb97"
	}
	if all, err := (&Server{cfg: Config{Runner: r}}).listDockerContainers(ctx); err == nil {
		for _, env := range catalog.DefaultCatalog().Filter("", "", true, false) {
			for _, c := range matchEnvContainers(env, all) {
				if c.State == "running" {
					return env.ID
				}
			}
		}
	}
	return "innodb"
}

func profileForCatalogEnv(env catalog.Environment) ClusterProfile {
	p := ClusterProfile{Env: env.ID, EngineVersion: env.Version}
	for _, nd := range env.Nodes {
		p.Nodes = append(p.Nodes, NodeSpec{ID: nd.ID, Container: nd.Container, HostPort: envNodeHostPort(env, nd)})
	}
	if px, ok := catalog.PrimaryProxy(env); ok && px.Type == "haproxy" {
		p.ProxyContainer, p.RWPort, p.ROPort, p.StatsPort = px.Container, px.RWPort, px.ROPort, px.StatsPort
	}
	return p
}

// NewServer creates a configured Web UI Server.
func NewServer(cfg Config) *Server {
	profiles := DefaultProfiles()
	prof := profiles["innodb"]
	if cfg.CustomEnv != nil {
		prof = profileForCatalogEnv(*cfg.CustomEnv)
	} else if cfg.Profile != nil {
		prof = *cfg.Profile
	} else if p, ok := profiles[strings.ToLower(cfg.Env)]; ok {
		prof = p
	} else if env, ok := catalog.DefaultCatalog().Lookup(cfg.Env); ok && env.Status == catalog.StatusActive {
		prof = profileForCatalogEnv(env)
	}
	if cfg.StatsPort > 0 {
		prof.StatsPort = cfg.StatsPort
	}
	if cfg.TestDBDir == "" {
		cfg.TestDBDir = "test_db"
	}
	if cfg.QueryTimeout <= 0 {
		cfg.QueryTimeout = defaultQueryTimeout
	}
	if cfg.MaxRows <= 0 {
		cfg.MaxRows = 500
	}
	if cfg.MaxOutput <= 0 {
		cfg.MaxOutput = 2 << 20
	}
	if cfg.Runner == nil {
		cfg.Runner = &realRunner{maxOut: cfg.MaxOutput}
	}
	if cfg.BaseCtx == nil {
		cfg.BaseCtx = context.Background()
	}
	if cfg.Port <= 0 {
		cfg.Port = 8090
	}
	if cfg.Assets == nil {
		cfg.Assets = assetsFS
	}
	routes := make(map[string]targetRoute, len(prof.Nodes)+2)
	for _, rt := range prof.routes() {
		routes[rt.ID] = rt
	}
	specs := cfg.Datasets
	if len(specs) == 0 {
		specs = defaultDatasets()
	}
	dsMap := make(map[string]DatasetSpec, len(specs))
	for _, d := range specs {
		dsMap[d.ID] = d
	}
	env, ok := catalog.DefaultCatalog().Lookup(prof.Env)
	if !ok || env.Status != catalog.StatusActive {
		env = catalog.Environment{ID: prof.Env, Category: catalog.CategoryCluster, Engine: "mysql", Version: prof.EngineVersion, Status: catalog.StatusActive}
	}
	if cfg.CustomEnv != nil {
		env = *cfg.CustomEnv
	} else if cfg.Profile != nil {
		env.ID, env.Version = prof.Env, prof.EngineVersion
		env.Nodes = make([]catalog.NodeSpec, 0, len(prof.Nodes))
		for _, n := range prof.Nodes {
			env.Nodes = append(env.Nodes, catalog.NodeSpec{ID: n.ID, Container: n.Container, HostPort: n.HostPort, InternalPort: 3306})
		}
		env.Proxies = nil
		if prof.ProxyContainer != "" {
			env.Proxies = []catalog.ProxySpec{{Name: "HAProxy", Container: prof.ProxyContainer, Type: "haproxy", RWPort: prof.RWPort, ROPort: prof.ROPort, StatsPort: prof.StatsPort}}
		}
	}
	s := &Server{cfg: cfg, env: env, statsPort: prof.StatsPort, profile: prof, routes: routes, datasets: specs, dsMap: dsMap}
	s.jobs = newJobStore(s.redact)
	return s
}

func (s *Server) directStatsURL() string {
	return fmt.Sprintf("http://127.0.0.1:%d/", s.statsPort)
}

// Handler builds the HTTP router for the Web UI and API.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/status", s.guardAPI(s.handleStatus))
	mux.HandleFunc("/api/query", s.guardAPI(s.handleQuery))
	mux.HandleFunc("/api/datasets", s.guardAPI(s.handleDatasets))
	mux.HandleFunc("/api/datasets/inject", s.guardAPI(s.handleInject))
	mux.HandleFunc("/api/jobs", s.guardAPI(s.handleJobs))
	mux.HandleFunc("/api/jobs/", s.guardAPI(s.handleJobByID))
	mux.HandleFunc("/haproxy-stats", s.guardAPI(s.handleHAProxyHTML))
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	for _, reg := range []func(*Server, *http.ServeMux){adminRouteRegistrar, catalogRouteRegistrar, opsRouteRegistrar} {
		if reg != nil {
			reg(s, mux)
		}
	}
	mux.Handle("/", s.staticHandler(s.cfg.Assets))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		mux.ServeHTTP(w, r)
	})
}

func (s *Server) guardAPI(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if o := r.Header.Get("Origin"); o != "" {
			u, err := url.Parse(o)
			if err != nil || (u.Hostname() != "127.0.0.1" && u.Hostname() != "localhost" && u.Hostname() != "::1") {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden origin"})
				return
			}
		}
		next(w, r)
	}
}

func allowMethod(w http.ResponseWriter, r *http.Request, m string) bool {
	if r.Method != m {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) redact(text string) string {
	if s.cfg.Password == "" || text == "" {
		return text
	}
	return strings.ReplaceAll(text, s.cfg.Password, "[REDACTED]")
}

type ctrMeta struct{ state, status string }

func (s *Server) dockerContainers(ctx context.Context) map[string]ctrMeta {
	res := make(map[string]ctrMeta)
	out, _, code, err := s.cfg.Runner.Run(ctx, nil, "docker", "ps", "-a", "--format", "{{.Names}}\t{{.State}}\t{{.Status}}")
	if err != nil || code != 0 {
		return res
	}
	for _, line := range splitNonEmptyLines(string(out)) {
		if p := strings.Split(line, "\t"); len(p) >= 3 {
			res[p[0]] = ctrMeta{p[1], p[2]}
		}
	}
	return res
}

func (s *Server) runMySQLStdin(ctx context.Context, ctr, host string, port int, db, sql, workDir string, commands bool) ([]byte, []byte, int, error) {
	args := []string{"exec", "-i"}
	if workDir != "" {
		args = append(args, "-w", workDir)
	}
	args = append(args, "-e", "MYSQL_PWD="+s.cfg.Password, ctr, "mysql")
	if commands {
		args = append(args, "--commands")
	}
	args = append(args, "-h", host, "-P", strconv.Itoa(port), "-uroot", "--batch", "--connect-timeout=5")
	if db != "" {
		args = append(args, "-D", db)
	}
	return s.cfg.Runner.Run(ctx, []byte(sql), "docker", args...)
}

func (s *Server) execMySQL(ctx context.Context, target, db, sql string) ([]byte, []byte, int, error) {
	return s.execMySQLRoutes(ctx, s.env, s.routes, target, db, sql)
}

func (s *Server) execMySQLRoutes(ctx context.Context, env catalog.Environment, routes map[string]targetRoute, target, db, sql string) ([]byte, []byte, int, error) {
	rt, ok := routes[target]
	if !ok {
		return nil, nil, 1, errors.New("invalid target")
	}
	ctr := rt.Container
	if ctr == "" && len(env.Nodes) > 0 {
		ctr = env.Nodes[0].Container
		ctrs := s.dockerContainers(ctx)
		for _, n := range env.Nodes {
			if ctrs[n.Container].state == "running" {
				ctr = n.Container
				break
			}
		}
	}
	return s.runMySQLStdin(ctx, ctr, rt.Host, rt.Port, db, sql, "", false)
}

func (s *Server) findPrimaryNode(ctx context.Context) string {
	return s.findPrimaryNodeFor(ctx, s.env)
}

func (s *Server) findPrimaryNodeFor(ctx context.Context, env catalog.Environment) string {
	for _, n := range env.Nodes {
		if out, _, code, err := s.runMySQLStdin(ctx, n.Container, "127.0.0.1", 3306, "", "SELECT @@read_only;\n", "", false); err == nil && code == 0 {
			if ls := splitNonEmptyLines(string(out)); len(ls) > 0 && strings.TrimSpace(ls[len(ls)-1]) == "0" {
				return n.Container
			}
		}
	}
	if len(env.Nodes) > 0 {
		return env.Nodes[0].Container
	}
	return "mysql_node1"
}

func errMsg(se []byte, err error) string {
	if msg := strings.TrimSpace(string(se)); msg != "" {
		return msg
	}
	if err != nil {
		return err.Error()
	}
	return "command failed"
}

func splitNonEmptyLines(raw string) []string {
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}
