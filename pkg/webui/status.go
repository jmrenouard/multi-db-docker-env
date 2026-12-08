package webui

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
)

const nodeTelemetrySQL = "SELECT @@hostname,@@read_only,@@super_read_only,@@version," +
	"REPLACE(REPLACE(@@global.gtid_executed,CHAR(10),''),CHAR(13),'')," +
	"COALESCE((SELECT VARIABLE_VALUE FROM performance_schema.session_status WHERE VARIABLE_NAME='Ssl_cipher'),'')," +
	"COALESCE((SELECT VARIABLE_VALUE FROM performance_schema.global_status WHERE VARIABLE_NAME='Threads_connected'),'0')," +
	"COALESCE((SELECT VARIABLE_VALUE FROM performance_schema.global_status WHERE VARIABLE_NAME='Uptime'),'0')," +
	"COALESCE((SELECT MEMBER_ROLE FROM performance_schema.replication_group_members WHERE MEMBER_ID=@@server_uuid LIMIT 1),'')," +
	"COALESCE((SELECT MEMBER_STATE FROM performance_schema.replication_group_members WHERE MEMBER_ID=@@server_uuid LIMIT 1),'')," +
	"COALESCE((SELECT MEMBER_VERSION FROM performance_schema.replication_group_members WHERE MEMBER_ID=@@server_uuid LIMIT 1),'')," +
	"COALESCE((SELECT GROUP_CONCAT(SCHEMA_NAME ORDER BY SCHEMA_NAME SEPARATOR ',') FROM information_schema.SCHEMATA " +
	"WHERE SCHEMA_NAME NOT IN ('information_schema','mysql','performance_schema','sys')),'');\n"

// StatusResponse represents live proxy and cluster node telemetry.
type StatusResponse struct {
	Env                string       `json:"env"`
	Engine             string       `json:"engine"`
	Category           string       `json:"category"`
	EngineVersion      string       `json:"engine_version"`
	Timestamp          string       `json:"timestamp"`
	SupportsGRAdmin    bool         `json:"supports_gr_admin"`
	SupportsSwitchover bool         `json:"supports_switchover"`
	SupportsKill       bool         `json:"supports_kill"`
	Proxy              ProxyStatus  `json:"proxy"`
	Nodes              []NodeStatus `json:"nodes"`
	Targets            []TargetInfo `json:"targets"`
}

type ProxyStatus struct {
	Container      string            `json:"container"`
	State          string            `json:"state"`
	Status         string            `json:"status"`
	RWPort         int               `json:"rw_port"`
	ROPort         int               `json:"ro_port"`
	StatsPort      int               `json:"stats_port"`
	StatsURL       string            `json:"stats_url"`
	DirectStatsURL string            `json:"direct_stats_url"`
	StatsReachable bool              `json:"stats_reachable"`
	Error          string            `json:"error"`
	Frontends      []HAProxyFrontend `json:"frontends"`
	Backends       []HAProxyBackend  `json:"backends"`
}

type HAProxyFrontend struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	SCur   int64  `json:"scur"`
	SMax   int64  `json:"smax"`
	STot   int64  `json:"stot"`
	Bin    int64  `json:"bin"`
	Bout   int64  `json:"bout"`
}

type HAProxyBackend struct {
	Proxy           string `json:"proxy"`
	Server          string `json:"server"`
	Status          string `json:"status"`
	CheckStatus     string `json:"check_status"`
	CheckDurationMS int64  `json:"check_duration_ms"`
	SCur            int64  `json:"scur"`
	SMax            int64  `json:"smax"`
	STot            int64  `json:"stot"`
	Bin             int64  `json:"bin"`
	Bout            int64  `json:"bout"`
	DowntimeSec     int64  `json:"downtime_sec"`
}

type NodeStatus struct {
	ID               string   `json:"id"`
	Container        string   `json:"container"`
	HostPort         int      `json:"host_port"`
	DockerState      string   `json:"docker_state"`
	DockerStatus     string   `json:"docker_status"`
	Reachable        bool     `json:"reachable"`
	Hostname         string   `json:"hostname"`
	MemberRole       string   `json:"member_role"`
	MemberState      string   `json:"member_state"`
	MemberVersion    string   `json:"member_version"`
	ReadOnly         bool     `json:"read_only"`
	SuperReadOnly    bool     `json:"super_read_only"`
	GTIDExecuted     string   `json:"gtid_executed"`
	SSLCipher        string   `json:"ssl_cipher"`
	ThreadsConnected int64    `json:"threads_connected"`
	UptimeSec        int64    `json:"uptime_sec"`
	Databases        []string `json:"databases"`
	ProxyRWStatus    string   `json:"proxy_rw_status"`
	ProxyROStatus    string   `json:"proxy_ro_status"`
	ProxyRoutable    bool     `json:"proxy_routable"`
	Error            string   `json:"error"`
}

func (s *Server) handleHAProxyHTML(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	reqEnv := strings.TrimSpace(r.URL.Query().Get("env"))
	if reqEnv == "" {
		reqEnv = s.env.ID
	}
	env, found := catalog.DefaultCatalog().Lookup(reqEnv)
	if s.cfg.CustomEnv != nil && strings.EqualFold(reqEnv, s.env.ID) {
		env, found = s.env, true
	}
	if !found || env.Status != catalog.StatusActive {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown or EOL environment"})
		return
	}
	px, ok := catalog.PrimaryProxy(env)
	if !ok || px.Type != "haproxy" {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no HAProxy configured for " + env.ID})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), defaultStatusTimeout)
	defer cancel()
	ctr := px.Container
	if all, err := s.listDockerContainers(ctx); err == nil {
		for _, c := range matchEnvContainers(env, all) {
			if c.State == "running" && (c.Name == px.Container || (c.Kind == "proxy" && (c.Service == px.Container || strings.HasPrefix(c.Name, px.Type) || strings.HasSuffix(c.Name, "-"+px.Container+"-1")))) {
				ctr = c.Name
				break
			}
		}
	}
	hp, ip, uri := px.StatsPort, px.InternalStatsPort, px.StatsURI
	if uri == "" {
		uri = "/"
	}
	if strings.EqualFold(env.ID, s.env.ID) && s.cfg.StatsPort > 0 {
		hp = s.cfg.StatsPort
	}
	if ip <= 0 {
		ip = hp
	}
	var body string
	var err error
	if s.cfg.StatsFetcher != nil {
		scheme := "http"
		if px.TLS {
			scheme = "https"
		}
		hostURL := fmt.Sprintf("%s://127.0.0.1:%d%s", scheme, hp, uri)
		body, _, err = s.fetchHAProxy(ctx, haProxyFetchOpts{ctr: ctr, hostURL: hostURL, intPort: ip, path: uri, isTLS: px.TLS, useStatsFetcher: true, useWget: true, httpGet: opsHTTPGet})
	} else {
		body, _, err = s.opsFetchHAProxy(ctx, ctr, hp, ip, uri, px.TLS, false)
	}
	if err != nil {
		http.Error(w, s.redact(err.Error()), http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(w, sanitizeHAProxyHTML(body))
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	reqEnv := strings.TrimSpace(r.URL.Query().Get("env"))
	if reqEnv == "" {
		reqEnv = s.env.ID
	}
	env, found := catalog.DefaultCatalog().Lookup(reqEnv)
	customProf := s.cfg.CustomEnv != nil && strings.EqualFold(reqEnv, s.env.ID)
	if customProf {
		env, found = s.env, true
	}
	if !found || env.Status != catalog.StatusActive {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown or EOL environment"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), defaultStatusTimeout)
	defer cancel()
	if customProf || env.ID == "innodb" || env.ID == "innodb97" {
		s.writeInnoDBStatus(w, ctx, env)
		return
	}
	resp, err := s.buildCatalogStatus(ctx, env)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": s.redact(err.Error())})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) writeInnoDBStatus(w http.ResponseWriter, ctx context.Context, env catalog.Environment) {
	ctrs := s.dockerContainers(ctx)
	px, _ := catalog.PrimaryProxy(env)
	statsPort := px.StatsPort
	directURL, u := fmt.Sprintf("http://127.0.0.1:%d/", statsPort), ""
	if strings.EqualFold(env.ID, s.env.ID) {
		statsPort = s.statsPort
		directURL, u = s.directStatsURL(), s.cfg.StatsURL
	}
	if u == "" {
		u = directURL + ";csv"
	}
	proxy := ProxyStatus{
		Container: px.Container, State: "missing", RWPort: px.RWPort, ROPort: px.ROPort,
		StatsPort: statsPort, StatsURL: "/haproxy-stats", DirectStatsURL: directURL,
		Frontends: []HAProxyFrontend{}, Backends: []HAProxyBackend{},
	}
	if m, ok := ctrs[px.Container]; ok {
		proxy.State, proxy.Status = m.state, m.status
	}
	nodes := make([]NodeStatus, len(env.Nodes))
	var wg sync.WaitGroup
	wg.Add(1 + len(env.Nodes))
	go func() {
		defer wg.Done()
		if proxy.State != "running" && s.cfg.StatsFetcher == nil {
			proxy.Error = "container not running"
			return
		}
		raw, _, err := s.fetchHAProxy(ctx, haProxyFetchOpts{ctr: px.Container, hostURL: u, intPort: statsPort, path: "/;csv", csvMode: true, useStatsFetcher: true, useUnix: true, useWget: true})
		if err != nil {
			proxy.Error = s.redact(err.Error())
			return
		}
		fe, be, err := parseHAProxyCSV(raw)
		if err != nil {
			proxy.Error = s.redact(err.Error())
			return
		}
		proxy.StatsReachable, proxy.Frontends, proxy.Backends = true, fe, be
	}()
	for i, n := range env.Nodes {
		idx, node := i, n
		go func() {
			defer wg.Done()
			ns := NodeStatus{ID: node.ID, Container: node.Container, HostPort: envNodeHostPort(env, node), DockerState: "missing", Databases: []string{}}
			if m, ok := ctrs[node.Container]; ok {
				ns.DockerState, ns.DockerStatus = m.state, m.status
			}
			if ns.DockerState != "running" {
				ns.Error = "container not running"
				nodes[idx] = ns
				return
			}
			out, se, code, err := s.runMySQLStdin(ctx, node.Container, "127.0.0.1", 3306, "", nodeTelemetrySQL, "", false)
			if err != nil || code != 0 {
				ns.Error = s.redact(errMsg(se, err))
			} else {
				parseNodeTelemetry(string(out), &ns)
			}
			nodes[idx] = ns
		}()
	}
	wg.Wait()
	annotateNodeProxyStatus(nodes, proxy.Backends, px)
	writeJSON(w, http.StatusOK, StatusResponse{
		env.ID, "mysql", string(catalog.CategoryCluster), env.Version,
		time.Now().UTC().Format(time.RFC3339), true, true, engineSupportsKill("mysql"), proxy, nodes, envTargetInfos(env),
	})
}

func (s *Server) buildCatalogStatus(ctx context.Context, env catalog.Environment) (StatusResponse, error) {
	all, err := s.listDockerContainers(ctx)
	if err != nil {
		return StatusResponse{}, err
	}
	ctrs := matchEnvContainers(env, all)
	probed := make([]SolutionNode, len(ctrs))
	var wg sync.WaitGroup
	for i, c := range ctrs {
		wg.Add(1)
		go func(i int, c catContainer) { defer wg.Done(); probed[i] = s.probeSolutionNode(ctx, env, c) }(i, c)
	}
	wg.Wait()
	pods := make(map[string]catalog.NodeSpec, len(env.Nodes))
	for _, pd := range env.Nodes {
		pods[pd.Container] = pd
	}
	nodes, targets := []NodeStatus{}, []TargetInfo{}
	for i, sn := range probed {
		c := ctrs[i]
		if c.Kind == "infra" || (c.Kind == "proxy" && !isQueryableContainer(c)) {
			continue
		}
		pd, ok := pods[c.Service]
		if !ok {
			pd = pods[c.Name]
		}
		hp := pd.HostPort
		if hp == 0 {
			intP := max(pd.InternalPort, env.DefaultPort)
			if hp = opsParsePublishedPorts(c.Ports)[intP]; hp == 0 {
				hp = intP
			}
		}
		nodes = append(nodes, NodeStatus{ID: sn.Container, Container: sn.Container, HostPort: hp, DockerState: sn.State, DockerStatus: sn.Status, Reachable: sn.Reachable, MemberRole: sn.Role, MemberVersion: sn.EngineVersion, ReadOnly: sn.ReadOnly, Databases: sn.Databases, Error: sn.Error})
		if isQueryableContainer(c) && sn.State == "running" {
			lbl := sn.Container
			if sn.Role != "" {
				lbl += " (" + sn.Role + ")"
			}
			targets = append(targets, TargetInfo{ID: sn.Container, Label: lbl, Kind: c.Kind, Port: hp})
		}
	}
	proxy := s.catalogProxyStatus(ctx, env, ctrs, nodes)
	return StatusResponse{env.ID, env.Engine, string(env.Category), env.Version, time.Now().UTC().Format(time.RFC3339), envSupportsGRAdmin(env.ID), envSupportsSwitchover(env.ID), engineSupportsKill(env.Engine), proxy, nodes, targets}, nil
}

func (s *Server) catalogProxyStatus(ctx context.Context, env catalog.Environment, ctrs []catContainer, nodes []NodeStatus) ProxyStatus {
	proxy := ProxyStatus{State: "missing", Frontends: []HAProxyFrontend{}, Backends: []HAProxyBackend{}}
	px, ok := catalog.PrimaryProxy(env)
	if !ok {
		return proxy
	}
	proxy.Container, proxy.RWPort, proxy.ROPort, proxy.StatsPort = px.Container, px.RWPort, px.ROPort, px.StatsPort
	for _, c := range ctrs {
		if c.Name == proxy.Container || (c.Kind == "proxy" && (c.Service == proxy.Container || strings.HasPrefix(c.Name, px.Type) || strings.HasSuffix(c.Name, "-"+px.Container+"-1"))) {
			proxy.Container, proxy.State, proxy.Status = c.Name, c.State, c.Status
			break
		}
	}
	proxy.StatsURL = "/api/ops/proxies/" + proxy.Container + "/raw"
	if px.StatsPort > 0 {
		scheme := "http"
		if px.TLS {
			scheme = "https"
		}
		proxy.DirectStatsURL = fmt.Sprintf("%s://127.0.0.1:%d%s", scheme, px.StatsPort, px.StatsURI)
	}
	if proxy.State != "running" {
		proxy.Error = "container not running"
	} else if px.Type == "haproxy" {
		uri, intPort := px.StatsURI, px.InternalStatsPort
		if uri == "" {
			uri = "/"
		}
		if intPort <= 0 {
			intPort = px.StatsPort
		}
		if raw, _, err := s.opsFetchHAProxy(ctx, proxy.Container, px.StatsPort, intPort, uri, px.TLS, true); err != nil {
			proxy.Error = s.redact(err.Error())
		} else if fe, be, err := parseHAProxyCSV(raw); err != nil {
			proxy.Error = s.redact(err.Error())
		} else {
			proxy.StatsReachable, proxy.Frontends, proxy.Backends = true, fe, be
			annotateNodeProxyStatus(nodes, be, px)
		}
	}
	return proxy
}

func isHAProxyBackendUp(status string) bool {
	st := strings.ToUpper(strings.TrimSpace(status))
	return st == "UP" || strings.HasPrefix(st, "UP ")
}

func nodeMatchesServer(n NodeStatus, srv string) bool {
	if srv == "" {
		return false
	}
	if n.ID == srv || n.Container == srv {
		return true
	}
	if idx := strings.LastIndexByte(n.Container, '-'); idx > 0 {
		if _, err := strconv.Atoi(n.Container[idx+1:]); err == nil {
			p := n.Container[:idx]
			return p == srv || strings.HasSuffix(p, "-"+srv)
		}
	}
	return false
}

// annotateNodeProxyStatus maps live HAProxy RW/RO backend states onto each node.
func annotateNodeProxyStatus(nodes []NodeStatus, backends []HAProxyBackend, px catalog.ProxySpec) {
	if len(backends) == 0 {
		return
	}
	for i := range nodes {
		for _, b := range backends {
			if !nodeMatchesServer(nodes[i], b.Server) {
				continue
			}
			if px.RWBackend != "" && b.Proxy == px.RWBackend {
				nodes[i].ProxyRWStatus = b.Status
			} else if px.ROBackend != "" && b.Proxy == px.ROBackend {
				nodes[i].ProxyROStatus = b.Status
			}
		}
		nodes[i].ProxyRoutable = isHAProxyBackendUp(nodes[i].ProxyRWStatus) || isHAProxyBackendUp(nodes[i].ProxyROStatus)
	}
}

func parseNodeTelemetry(raw string, ns *NodeStatus) {
	lines := splitNonEmptyLines(raw)
	if len(lines) == 0 {
		ns.Error = "empty telemetry"
		return
	}
	c := strings.Split(lines[len(lines)-1], "\t")
	if len(c) < 12 {
		ns.Error = "unexpected telemetry columns"
		return
	}
	ns.Reachable, ns.Hostname, ns.ReadOnly, ns.SuperReadOnly = true, c[0], c[1] == "1", c[2] == "1"
	ns.MemberVersion, ns.GTIDExecuted, ns.SSLCipher = c[3], c[4], c[5]
	ns.ThreadsConnected, _ = strconv.ParseInt(c[6], 10, 64)
	ns.UptimeSec, _ = strconv.ParseInt(c[7], 10, 64)
	ns.MemberRole, ns.MemberState = c[8], c[9]
	if c[10] != "" {
		ns.MemberVersion = c[10]
	}
	for _, db := range strings.Split(c[11], ",") {
		if d := strings.TrimSpace(db); d != "" {
			ns.Databases = append(ns.Databases, d)
		}
	}
}
