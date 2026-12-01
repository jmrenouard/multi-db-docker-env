package webui

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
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
	Env           string       `json:"env"`
	EngineVersion string       `json:"engine_version"`
	Timestamp     string       `json:"timestamp"`
	Proxy         ProxyStatus  `json:"proxy"`
	Nodes         []NodeStatus `json:"nodes"`
	Targets       []TargetInfo `json:"targets"`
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

func httpFetch(ctx context.Context, targetURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := (&http.Client{Timeout: time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("stats HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
	return string(b), err
}

// fetchHAProxyPath tries direct HTTP then falls back to container socat via stdin.
func (s *Server) fetchHAProxyPath(ctx context.Context, p string) (string, error) {
	targetURL := s.cfg.StatsURL
	if targetURL == "" || p == "/" {
		targetURL = s.directStatsURL() + strings.TrimPrefix(p, "/")
	}
	fetcher := s.cfg.StatsFetcher
	if fetcher == nil {
		fetcher = httpFetch
	}
	if body, err := fetcher(ctx, targetURL); err == nil {
		return body, nil
	} else if s.cfg.StatsFetcher != nil {
		return "", err
	}
	req := fmt.Sprintf("GET %s HTTP/1.0\r\nHost: localhost\r\n\r\n", p)
	out, se, code, err := s.cfg.Runner.Run(ctx, []byte(req), "docker", "exec", "-i", s.profile.ProxyContainer,
		"socat", "-", fmt.Sprintf("TCP:127.0.0.1:%d", s.profile.StatsPort))
	if err != nil || code != 0 {
		return "", errors.New(errMsg(se, err))
	}
	raw := string(out)
	if _, body, ok := strings.Cut(raw, "\r\n\r\n"); ok {
		return body, nil
	}
	if _, body, ok := strings.Cut(raw, "\n\n"); ok {
		return body, nil
	}
	return raw, nil
}

func (s *Server) handleHAProxyHTML(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), defaultStatusTimeout)
	defer cancel()
	body, err := s.fetchHAProxyPath(ctx, "/")
	if err != nil {
		http.Error(w, s.redact(err.Error()), http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, body)
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), defaultStatusTimeout)
	defer cancel()
	ctrs := s.dockerContainers(ctx)
	proxy := ProxyStatus{
		Container: s.profile.ProxyContainer, State: "missing",
		RWPort: s.profile.RWPort, ROPort: s.profile.ROPort, StatsPort: s.profile.StatsPort,
		StatsURL: "/haproxy-stats", DirectStatsURL: s.directStatsURL(),
		Frontends: []HAProxyFrontend{}, Backends: []HAProxyBackend{},
	}
	if m, ok := ctrs[s.profile.ProxyContainer]; ok {
		proxy.State, proxy.Status = m.state, m.status
	}
	nodes := make([]NodeStatus, len(s.profile.Nodes))
	var wg sync.WaitGroup
	wg.Add(1 + len(s.profile.Nodes))
	go func() {
		defer wg.Done()
		if proxy.State != "running" && s.cfg.StatsFetcher == nil {
			proxy.Error = "container not running"
			return
		}
		raw, err := s.fetchHAProxyPath(ctx, "/;csv")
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
	for i, n := range s.profile.Nodes {
		idx, node := i, n
		go func() {
			defer wg.Done()
			ns := NodeStatus{ID: node.ID, Container: node.Container, HostPort: node.HostPort, DockerState: "missing", Databases: []string{}}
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
	annotateNodeProxyStatus(nodes, proxy.Backends)
	writeJSON(w, http.StatusOK, StatusResponse{
		s.profile.Env, s.profile.EngineVersion, time.Now().UTC().Format(time.RFC3339), proxy, nodes, s.profile.targetInfos(),
	})
}

func isHAProxyBackendUp(status string) bool {
	st := strings.ToUpper(strings.TrimSpace(status))
	return st == "UP" || strings.HasPrefix(st, "UP ")
}

// annotateNodeProxyStatus maps live HAProxy RW/RO backend states onto each node.
func annotateNodeProxyStatus(nodes []NodeStatus, backends []HAProxyBackend) {
	if len(backends) == 0 {
		return
	}
	rwStatus := make(map[string]string, len(nodes))
	roStatus := make(map[string]string, len(nodes))
	for _, b := range backends {
		switch b.Proxy {
		case "mysql_primary":
			rwStatus[b.Server] = b.Status
		case "mysql_secondaries":
			roStatus[b.Server] = b.Status
		}
	}
	lookup := func(m map[string]string, n NodeStatus) string {
		if v, ok := m[n.ID]; ok {
			return v
		}
		return m[n.Container]
	}
	for i := range nodes {
		nodes[i].ProxyRWStatus = lookup(rwStatus, nodes[i])
		nodes[i].ProxyROStatus = lookup(roStatus, nodes[i])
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

func parseHAProxyCSV(raw string) ([]HAProxyFrontend, []HAProxyBackend, error) {
	r := csv.NewReader(strings.NewReader(raw))
	r.FieldsPerRecord = -1
	rows, err := r.ReadAll()
	if err != nil {
		return nil, nil, err
	}
	var idx map[string]int
	fe, be := []HAProxyFrontend{}, []HAProxyBackend{}
	col := func(rec []string, k string) string {
		if i, ok := idx[k]; ok && i < len(rec) {
			return strings.TrimSpace(rec[i])
		}
		return ""
	}
	num := func(rec []string, k string) int64 { v, _ := strconv.ParseInt(col(rec, k), 10, 64); return v }
	for _, rec := range rows {
		if len(rec) < 2 {
			continue
		}
		if idx == nil {
			if strings.TrimSpace(strings.TrimPrefix(rec[0], "#")) == "pxname" {
				idx = make(map[string]int, len(rec))
				for i, h := range rec {
					idx[strings.TrimSpace(strings.TrimPrefix(h, "#"))] = i
				}
			}
			continue
		}
		px, sv := col(rec, "pxname"), col(rec, "svname")
		if px == "" || sv == "" || sv == "BACKEND" {
			continue
		}
		if sv == "FRONTEND" {
			fe = append(fe, HAProxyFrontend{px, col(rec, "status"), num(rec, "scur"), num(rec, "smax"), num(rec, "stot"), num(rec, "bin"), num(rec, "bout")})
		} else {
			be = append(be, HAProxyBackend{px, sv, col(rec, "status"), col(rec, "check_status"), num(rec, "check_duration"), num(rec, "scur"), num(rec, "smax"), num(rec, "stot"), num(rec, "bin"), num(rec, "bout"), num(rec, "downtime")})
		}
	}
	if idx == nil {
		return nil, nil, errors.New("missing HAProxy CSV header")
	}
	return fe, be, nil
}
