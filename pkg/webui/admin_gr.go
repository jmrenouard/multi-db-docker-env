package webui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
)

var reAdminUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-([0-9a-fA-F]{4}-){3}[0-9a-fA-F]{12}$`)

func init() {
	adminRouteRegistrar = (*Server).registerAdminRoutes
}

// GRMember holds Group Replication telemetry and read-only state for one node.
type GRMember struct {
	ID                 string `json:"id"`
	MemberID           string `json:"member_id"`
	MemberHost         string `json:"member_host"`
	MemberPort         int    `json:"member_port"`
	MemberState        string `json:"member_state"`
	MemberRole         string `json:"member_role"`
	MemberVersion      string `json:"member_version"`
	TxInQueue          int64  `json:"tx_in_queue"`
	TxChecked          int64  `json:"tx_checked"`
	ConflictsDetected  int64  `json:"conflicts_detected"`
	TxRowsValidating   int64  `json:"tx_rows_validating"`
	RemoteApplierQueue int64  `json:"remote_applier_queue"`
	ReadOnly           bool   `json:"read_only"`
	SuperReadOnly      bool   `json:"super_read_only"`
}

// GRDetailsResponse is returned by GET /api/admin/gr/details.
type GRDetailsResponse struct {
	Env                 string     `json:"env"`
	Engine              string     `json:"engine"`
	Supported           bool       `json:"supported"`
	GREnabled           bool       `json:"gr_enabled"`
	EngineVersion       string     `json:"engine_version"`
	GroupName           string     `json:"group_name"`
	SinglePrimaryMode   bool       `json:"single_primary_mode"`
	FlowControlMode     string     `json:"flow_control_mode"`
	Consistency         string     `json:"consistency"`
	PrimaryHost         string     `json:"primary_host"`
	HAProxyPrimary      string     `json:"haproxy_primary"`
	HAProxyPrimaryMatch bool       `json:"haproxy_primary_match"`
	Warning             string     `json:"warning"`
	OnlineMembers       int        `json:"online_members"`
	Members             []GRMember `json:"members"`
}

type nodeProbe struct {
	uuid, version           string
	readOnly, superReadOnly bool
	ok                      bool
}

// registerAdminRoutes mounts /api/admin/* handlers onto mux.
func (s *Server) registerAdminRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/admin/gr", s.guardAPI(s.handleAdminGRDetails))
	mux.HandleFunc("/api/admin/gr/details", s.guardAPI(s.handleAdminGRDetails))
	mux.HandleFunc("/api/admin/gr/action", s.guardAPI(s.handleAdminGRAction))
	s.registerAdminServerRoutes(mux)
}

func (s *Server) resolveAdminEnv(w http.ResponseWriter, raw string) (catalog.Environment, bool, ClusterProfile, bool) {
	if raw = strings.TrimSpace(raw); raw == "" {
		raw = s.env.ID
	}
	if s.cfg.Profile != nil && strings.EqualFold(raw, s.env.ID) {
		return s.env, true, s.profile, true
	}
	env, found := catalog.DefaultCatalog().Lookup(raw)
	if !found || env.Status != catalog.StatusActive {
		badReq(w, "unknown or EOL environment")
		return env, false, ClusterProfile{}, false
	}
	if env.ID != "innodb" && env.ID != "innodb97" {
		return env, false, ClusterProfile{}, true
	}
	if !strings.EqualFold(s.env.ID, env.ID) {
		return env, true, profileForCatalogEnv(env), true
	}
	return env, true, s.profile, true
}

func (s *Server) forEnv(env catalog.Environment) *Server {
	if strings.EqualFold(env.ID, s.env.ID) {
		return s
	}
	prof := profileForCatalogEnv(env)
	cfg := s.cfg
	cfg.StatsURL, cfg.StatsPort = "", prof.StatsPort
	routes := make(map[string]targetRoute, len(env.Nodes)+2)
	for _, rt := range envRoutes(env) {
		routes[rt.ID] = rt
	}
	return &Server{cfg: cfg, env: env, statsPort: prof.StatsPort, profile: prof, routes: routes, datasets: s.datasets, dsMap: s.dsMap, jobs: s.jobStore()}
}

func (s *Server) forProfile(prof ClusterProfile) *Server {
	if strings.EqualFold(prof.Env, s.env.ID) {
		return s
	}
	env, ok := catalog.DefaultCatalog().Lookup(prof.Env)
	if !ok || env.Status != catalog.StatusActive {
		env = catalog.Environment{ID: prof.Env, Category: catalog.CategoryCluster, Engine: "mysql", Version: prof.EngineVersion, Status: catalog.StatusActive}
		for _, n := range prof.Nodes {
			env.Nodes = append(env.Nodes, catalog.NodeSpec{ID: n.ID, Container: n.Container, HostPort: n.HostPort, InternalPort: 3306})
		}
		if prof.ProxyContainer != "" {
			env.Proxies = []catalog.ProxySpec{{Name: "HAProxy", Container: prof.ProxyContainer, Type: "haproxy", RWPort: prof.RWPort, ROPort: prof.ROPort, StatsPort: prof.StatsPort}}
		}
	}
	return s.forEnv(env)
}

func writeAdminErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"ok": false, "error": msg})
}

func badReq(w http.ResponseWriter, msg string) { writeAdminErr(w, http.StatusBadRequest, msg) }
func serverErr(w http.ResponseWriter, msg string) {
	writeAdminErr(w, http.StatusInternalServerError, msg)
}

func decodeAdminJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if r.Body == nil || json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(dst) != nil {
		badReq(w, "invalid JSON body")
		return false
	}
	return true
}

func colAt(row []string, idx int) string {
	if idx >= 0 && idx < len(row) {
		return row[idx]
	}
	return ""
}

func parseBoolVal(raw string) bool {
	v := strings.ToUpper(strings.TrimSpace(raw))
	return v == "1" || v == "ON" || v == "TRUE" || v == "Y"
}

func parseInt64Val(raw string) int64 {
	n, _ := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	return n
}

func (s *Server) resolveAdminNode(w http.ResponseWriter, target string, required bool) (catalog.NodeSpec, bool) {
	t := strings.TrimSpace(target)
	if t == "" {
		if !required && len(s.env.Nodes) > 0 {
			return s.env.Nodes[0], true
		}
		badReq(w, "target node is required")
		return catalog.NodeSpec{}, false
	}
	if i := slices.IndexFunc(s.env.Nodes, func(n catalog.NodeSpec) bool { return n.ID == t }); i >= 0 {
		return s.env.Nodes[i], true
	}
	badReq(w, fmt.Sprintf("invalid target node %q", t))
	return catalog.NodeSpec{}, false
}

func (s *Server) grCandidatesFromProbes(probes map[string]nodeProbe) []string {
	cands := make([]string, 0, len(s.env.Nodes))
	var ro, down []string
	for _, n := range s.env.Nodes {
		p := probes[n.ID]
		if !p.ok {
			down = append(down, n.ID)
		} else if !p.readOnly && !p.superReadOnly {
			cands = append(cands, n.ID)
		} else {
			ro = append(ro, n.ID)
		}
	}
	return append(append(cands, ro...), down...)
}

func (s *Server) grCandidateNodes(ctx context.Context) []string {
	if len(s.env.Nodes) == 0 {
		return nil
	}
	cands := make([]string, 0, len(s.env.Nodes))
	if p := s.findPrimaryNode(ctx); p != "" {
		if i := slices.IndexFunc(s.env.Nodes, func(n catalog.NodeSpec) bool { return n.ID == p || n.Container == p }); i >= 0 {
			cands = append(cands, s.env.Nodes[i].ID)
		}
	}
	for _, n := range s.env.Nodes {
		if !slices.Contains(cands, n.ID) {
			cands = append(cands, n.ID)
		}
	}
	return cands
}

// runAdminSQL pipes SQL via stdin and parses MySQL batch TSV rows.
func (s *Server) runAdminSQL(ctx context.Context, target, sql string) ([][]string, error) {
	out, stderr, code, err := s.execMySQL(ctx, target, "", sql)
	if err != nil || code != 0 {
		return nil, errors.New(s.redact(errMsg(stderr, err)))
	}
	lines := splitNonEmptyLines(string(out))
	if len(lines) <= 1 {
		return nil, nil
	}
	rows := make([][]string, 0, len(lines)-1)
	for _, line := range lines[1:] {
		rows = append(rows, splitBatchRow(line))
	}
	return rows, nil
}

func (s *Server) queryAdminTarget(w http.ResponseWriter, r *http.Request, sql string) (string, [][]string, bool) {
	node, ok := s.resolveAdminNode(w, r.URL.Query().Get("target"), false)
	if !ok {
		return "", nil, false
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	rows, err := s.runAdminSQL(ctx, node.ID, sql)
	if err != nil {
		serverErr(w, err.Error())
		return "", nil, false
	}
	return node.ID, rows, true
}

func (s *Server) execAdminMutation(w http.ResponseWriter, ctx context.Context, target, sql, secret string, payload map[string]any) {
	if _, err := s.runAdminSQL(ctx, target, sql); err != nil {
		msg := err.Error()
		if secret != "" {
			esc := strings.ReplaceAll(strings.ReplaceAll(secret, `\`, `\\`), `'`, `''`)
			msg = strings.ReplaceAll(strings.ReplaceAll(msg, secret, "***"), esc, "***")
		}
		serverErr(w, msg)
		return
	}
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) execOnControlNode(w http.ResponseWriter, r *http.Request, timeout time.Duration, sql, secret string, payload func(string) map[string]any) {
	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()
	cands := s.grCandidateNodes(ctx)
	if len(cands) == 0 {
		serverErr(w, "no cluster nodes configured")
		return
	}
	s.execAdminMutation(w, ctx, cands[0], sql, secret, payload(cands[0]))
}

func (s *Server) probeNodes(ctx context.Context) map[string]nodeProbe {
	res := make(map[string]nodeProbe, len(s.env.Nodes))
	var mu sync.Mutex
	var wg sync.WaitGroup
	const q = "SELECT IFNULL(@@server_uuid,''),IFNULL(@@version,''),IFNULL(@@read_only,0),IFNULL(@@super_read_only,0);"
	for _, n := range s.env.Nodes {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			nCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			var p nodeProbe
			if rows, err := s.runAdminSQL(nCtx, id, q); err == nil && len(rows) > 0 {
				r := rows[0]
				p = nodeProbe{colAt(r, 0), colAt(r, 1), parseBoolVal(colAt(r, 2)), parseBoolVal(colAt(r, 3)), true}
			}
			mu.Lock()
			res[id] = p
			mu.Unlock()
		}(n.ID)
	}
	wg.Wait()
	return res
}

// liveHAProxyPrimaryServers returns sorted UP server names in HAProxy mysql_primary when stats are reachable.
func (s *Server) liveHAProxyPrimaryServers(ctx context.Context) ([]string, bool) {
	if s.cfg.StatsFetcher == nil {
		px, _ := catalog.PrimaryProxy(s.env)
		if ctrs := s.dockerContainers(ctx); ctrs[px.Container].state != "running" {
			return nil, false
		}
	}
	raw, err := s.fetchHAProxyPath(ctx, "/;csv")
	if err != nil {
		return nil, false
	}
	_, backends, err := parseHAProxyCSV(raw)
	if err != nil {
		return nil, false
	}
	var up []string
	hasPrimaryBackend := false
	for _, b := range backends {
		if b.Proxy != "mysql_primary" {
			continue
		}
		hasPrimaryBackend = true
		if isHAProxyBackendUp(b.Status) {
			up = append(up, b.Server)
		}
	}
	if !hasPrimaryBackend {
		return nil, false
	}
	slices.Sort(up)
	return up, true
}

func (s *Server) handleAdminGRDetails(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	env, isInnoDB, _, ok := s.resolveAdminEnv(w, r.URL.Query().Get("env"))
	if !ok {
		return
	}
	if !isInnoDB {
		writeJSON(w, http.StatusOK, GRDetailsResponse{Env: env.ID, Engine: env.Engine, EngineVersion: env.Version, Members: []GRMember{}})
		return
	}
	s.forEnv(env).writeGRDetails(w, r)
}

func (s *Server) writeGRDetails(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	resp := GRDetailsResponse{Env: s.env.ID, Engine: "mysql", Supported: true, EngineVersion: s.env.Version, Members: make([]GRMember, 0, len(s.env.Nodes))}
	if len(s.env.Nodes) > 0 {
		resp.HAProxyPrimary = s.env.Nodes[0].ID
	}
	var (
		probes        map[string]nodeProbe
		livePrimaryUp []string
		livePrimaryOK bool
		wg            sync.WaitGroup
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		probes = s.probeNodes(ctx)
	}()
	go func() {
		defer wg.Done()
		livePrimaryUp, livePrimaryOK = s.liveHAProxyPrimaryServers(ctx)
	}()
	wg.Wait()
	const qGlobals = "SELECT IFNULL(@@group_replication_group_name,''),IFNULL(@@group_replication_single_primary_mode,0),IFNULL(@@group_replication_flow_control_mode,''),IFNULL(@@group_replication_consistency,'');"
	const qMembers = "SELECT m.MEMBER_ID,m.MEMBER_HOST,IFNULL(m.MEMBER_PORT,3306),m.MEMBER_STATE,m.MEMBER_ROLE,m.MEMBER_VERSION,IFNULL(s.COUNT_TRANSACTIONS_IN_QUEUE,0),IFNULL(s.COUNT_TRANSACTIONS_CHECKED,0),IFNULL(s.COUNT_CONFLICTS_DETECTED,0),IFNULL(s.COUNT_TRANSACTIONS_ROWS_VALIDATING,0),IFNULL(s.COUNT_TRANSACTIONS_REMOTE_IN_APPLIER_QUEUE,0) FROM performance_schema.replication_group_members m LEFT JOIN performance_schema.replication_group_member_stats s ON m.MEMBER_ID=s.MEMBER_ID AND s.CHANNEL_NAME='group_replication_applier' ORDER BY m.MEMBER_HOST;"

	var memberRows [][]string
	var lastErr error
	gotGlobals := false
	for _, cid := range s.grCandidatesFromProbes(probes) {
		qCtx, qCancel := context.WithTimeout(ctx, 5*time.Second)
		gRows, gErr := s.runAdminSQL(qCtx, cid, qGlobals)
		var mRows [][]string
		var mErr error
		if gErr == nil {
			mRows, mErr = s.runAdminSQL(qCtx, cid, qMembers)
		}
		qCancel()
		if gErr != nil {
			lastErr = gErr
			continue
		}
		if mErr != nil {
			lastErr = mErr
			continue
		}
		online := slices.ContainsFunc(mRows, func(r []string) bool { return colAt(r, 3) == "ONLINE" })
		if !gotGlobals || online || len(mRows) > len(memberRows) {
			if len(gRows) > 0 {
				g := gRows[0]
				resp.GroupName, resp.SinglePrimaryMode, resp.FlowControlMode, resp.Consistency = colAt(g, 0), parseBoolVal(colAt(g, 1)), colAt(g, 2), colAt(g, 3)
				gotGlobals = true
			}
			memberRows = mRows
		}
		if online {
			break
		}
	}
	anyProbeOK := false
	for _, p := range probes {
		if p.ok {
			anyProbeOK = true
			break
		}
	}
	partialErr := !gotGlobals && len(memberRows) == 0 && lastErr != nil
	if partialErr && !anyProbeOK {
		serverErr(w, lastErr.Error())
		return
	}
	s.mergeGRMembers(&resp, memberRows, probes, livePrimaryUp, livePrimaryOK)
	resp.GREnabled = resp.GroupName != "" || resp.OnlineMembers > 0
	if partialErr {
		resp.Warning = lastErr.Error()
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) mergeGRMembers(resp *GRDetailsResponse, memberRows [][]string, probes map[string]nodeProbe, livePrimaryUp []string, livePrimaryOK bool) {
	byHost := make(map[string]GRMember, len(memberRows))
	order := make([]string, 0, len(memberRows))
	for _, r := range memberRows {
		if len(r) < 6 {
			continue
		}
		h := strings.TrimSpace(colAt(r, 1))
		if h == "" {
			continue
		}
		port := max(int(parseInt64Val(colAt(r, 2))), 0)
		if port == 0 {
			port = 3306
		}
		order = append(order, h)
		byHost[h] = GRMember{
			h, colAt(r, 0), h, port, colAt(r, 3), colAt(r, 4), colAt(r, 5),
			parseInt64Val(colAt(r, 6)), parseInt64Val(colAt(r, 7)), parseInt64Val(colAt(r, 8)),
			parseInt64Val(colAt(r, 9)), parseInt64Val(colAt(r, 10)), false, false,
		}
	}
	seen := make(map[string]bool, len(s.env.Nodes))
	for _, n := range s.env.Nodes {
		p := probes[n.ID]
		m, ok := byHost[n.ID]
		if !ok {
			m, ok = byHost[n.Container]
		}
		if ok {
			m.ID, seen[m.MemberHost] = n.ID, true
		} else {
			st := "OFFLINE"
			if !p.ok {
				st = "UNREACHABLE"
			}
			m = GRMember{ID: n.ID, MemberID: p.uuid, MemberHost: n.ID, MemberPort: 3306, MemberState: st, MemberVersion: p.version}
		}
		if p.ok {
			m.ReadOnly, m.SuperReadOnly = p.readOnly, p.superReadOnly
		}
		resp.Members = append(resp.Members, m)
	}
	for _, h := range order {
		if !seen[h] {
			resp.Members = append(resp.Members, byHost[h])
		}
	}
	hpOnline := false
	var onlinePrimaries []string
	for _, m := range resp.Members {
		if m.MemberState == "ONLINE" {
			resp.OnlineMembers++
			if m.MemberRole == "PRIMARY" {
				if !m.ReadOnly && !m.SuperReadOnly {
					id := m.ID
					if id == "" {
						id = m.MemberHost
					}
					onlinePrimaries = append(onlinePrimaries, id)
				}
				hpOnline = hpOnline || m.MemberHost == resp.HAProxyPrimary || m.ID == resp.HAProxyPrimary
			}
		}
	}
	slices.Sort(onlinePrimaries)
	if len(onlinePrimaries) > 0 {
		resp.PrimaryHost = strings.Join(onlinePrimaries, ", ")
	}
	if livePrimaryOK {
		resp.HAProxyPrimary = strings.Join(livePrimaryUp, ", ")
		if len(onlinePrimaries) == 0 {
			resp.HAProxyPrimaryMatch = false
			resp.Warning = "No ONLINE writable PRIMARY member in Group Replication."
			return
		}
		if len(livePrimaryUp) == 0 {
			resp.HAProxyPrimaryMatch = false
			resp.Warning = fmt.Sprintf("HAProxy mysql_primary has no UP backend (GR primary: %s).", resp.PrimaryHost)
			return
		}
		resp.HAProxyPrimaryMatch = slices.Equal(livePrimaryUp, onlinePrimaries)
		if !resp.HAProxyPrimaryMatch {
			resp.Warning = fmt.Sprintf("HAProxy mysql_primary (%s) does not match GR primary (%s); RW writes may fail.", resp.HAProxyPrimary, resp.PrimaryHost)
		}
		return
	}
	if resp.HAProxyPrimary == "" {
		return
	}
	if !resp.SinglePrimaryMode {
		resp.HAProxyPrimaryMatch = hpOnline
		if !hpOnline {
			resp.Warning = fmt.Sprintf("HAProxy mysql_primary (%s) is not ONLINE PRIMARY.", resp.HAProxyPrimary)
		}
		return
	}
	resp.HAProxyPrimaryMatch = resp.PrimaryHost != "" && resp.PrimaryHost == resp.HAProxyPrimary
	if !resp.HAProxyPrimaryMatch {
		resp.Warning = "No ONLINE PRIMARY member in Group Replication."
		if resp.PrimaryHost != "" {
			resp.Warning = fmt.Sprintf("GR primary %s != HAProxy mysql_primary (%s); RW writes may fail.", resp.PrimaryHost, resp.HAProxyPrimary)
		}
	}
}

func (s *Server) countOnlineGRMembers(ctx context.Context) (int, error) {
	const q = "SELECT COUNT(*) FROM performance_schema.replication_group_members WHERE MEMBER_STATE='ONLINE';"
	var lastErr error
	for _, c := range s.grCandidateNodes(ctx) {
		rows, err := s.runAdminSQL(ctx, c, q)
		if err != nil {
			lastErr = err
			continue
		}
		if len(rows) > 0 {
			return int(parseInt64Val(colAt(rows[0], 0))), nil
		}
		return 0, nil
	}
	return 0, lastErr
}

func grControlSQL(action, uuid string) (string, string, string) {
	switch action {
	case "switch_primary":
		if !reAdminUUID.MatchString(uuid) {
			return "", "", "invalid member_uuid"
		}
		return fmt.Sprintf("SELECT group_replication_set_as_primary('%s');", uuid), "primary switched to " + uuid, ""
	case "mode_multi_primary":
		return "SELECT group_replication_switch_to_multi_primary_mode();", "switched to multi-primary mode", ""
	case "mode_single_primary":
		if uuid != "" && !reAdminUUID.MatchString(uuid) {
			return "", "", "invalid member_uuid"
		}
		arg := ""
		if uuid != "" {
			arg = "'" + uuid + "'"
		}
		return fmt.Sprintf("SELECT group_replication_switch_to_single_primary_mode(%s);", arg), "switched to single-primary mode", ""
	}
	return "", "", "unsupported action"
}

type grActionReq struct {
	Env        string `json:"env"`
	Action     string `json:"action"`
	Target     string `json:"target"`
	MemberUUID string `json:"member_uuid"`
	Confirm    bool   `json:"confirm"`
	Force      bool   `json:"force"`
	Bootstrap  bool   `json:"bootstrap"`
}

func (s *Server) handleAdminGRAction(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodPost) {
		return
	}
	var req grActionReq
	if !decodeAdminJSON(w, r, &req) {
		return
	}
	rawEnv := req.Env
	if strings.TrimSpace(rawEnv) == "" {
		rawEnv = r.URL.Query().Get("env")
	}
	env, isInnoDB, _, ok := s.resolveAdminEnv(w, rawEnv)
	if !ok {
		return
	}
	if !isInnoDB {
		badReq(w, "Group Replication admin is only available for innodb and innodb97")
		return
	}
	s.forEnv(env).runGRAction(w, r, req)
}

func (s *Server) runGRAction(w http.ResponseWriter, r *http.Request, req grActionReq) {
	if !req.Confirm {
		badReq(w, "confirmation required")
		return
	}
	if req.Action == "bootstrap_gr" {
		req.Action, req.Bootstrap = "start_gr", true
	}
	if req.Action == "start_gr" || req.Action == "stop_gr" {
		node, ok := s.resolveAdminNode(w, req.Target, true)
		if !ok {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
		defer cancel()
		sql, msg := "START GROUP_REPLICATION;", "GR started on "+node.ID
		if req.Action == "stop_gr" {
			if !req.Force {
				online, err := s.countOnlineGRMembers(ctx)
				if err != nil {
					serverErr(w, err.Error())
					return
				}
				if online <= 2 {
					writeJSON(w, http.StatusConflict, map[string]any{
						"ok": false, "quorum_warning": true, "online_members": online,
						"error": fmt.Sprintf("stopping GR with %d online member(s) risks quorum; resend with force=true", online),
					})
					return
				}
			}
			sql, msg = "STOP GROUP_REPLICATION;", "GR stopped on "+node.ID
		} else {
			bootstrap := req.Bootstrap
			if !bootstrap {
				if online, err := s.countOnlineGRMembers(ctx); err == nil && online == 0 {
					probes := s.probeNodes(ctx)
					if len(s.env.Nodes) > 0 && !slices.ContainsFunc(s.env.Nodes, func(n catalog.NodeSpec) bool { return !probes[n.ID].ok }) {
						bootstrap = true
					}
				}
			}
			if bootstrap {
				sql = "SET GLOBAL group_replication_bootstrap_group=ON;\nSTART GROUP_REPLICATION;\nSET GLOBAL group_replication_bootstrap_group=OFF;\n"
				if _, err := s.runAdminSQL(ctx, node.ID, sql); err != nil {
					cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 5*time.Second)
					_, _ = s.runAdminSQL(cleanCtx, node.ID, "SET GLOBAL group_replication_bootstrap_group=OFF;")
					cleanCancel()
					serverErr(w, err.Error())
					return
				}
				writeJSON(w, http.StatusOK, map[string]any{"ok": true, "action": req.Action, "target": node.ID, "message": "GR bootstrapped on " + node.ID})
				return
			}
		}
		s.execAdminMutation(w, ctx, node.ID, sql, "", map[string]any{"ok": true, "action": req.Action, "target": node.ID, "message": msg})
		return
	}
	sql, msg, errText := grControlSQL(req.Action, req.MemberUUID)
	if errText != "" {
		badReq(w, errText)
		return
	}
	s.execOnControlNode(w, r, 25*time.Second, sql, "", func(t string) map[string]any {
		return map[string]any{"ok": true, "action": req.Action, "target": t, "message": msg}
	})
}
