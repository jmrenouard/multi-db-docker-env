package webui

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
	"github.com/jmrenouard/multi-db-docker-env/pkg/docker"
)

const (
	opsPasswordHint   = "Commands reference $DB_ROOT_PASSWORD from .env. Configure strong credentials before production use."
	opsPasswordHintFR = "Les commandes utilisent $DB_ROOT_PASSWORD depuis .env. Configurez des identifiants robustes avant toute mise en production."
	opsWSLHint        = "On Windows WSL2 mirrored networking, if direct 127.0.0.1 TCP times out, use the docker exec command or apply the WSL2 loopback0 iptables fix."
	opsWSLHintFR      = "Sous Windows WSL2 en mode réseau miroir, si la connexion TCP directe sur 127.0.0.1 expire, utilisez la commande docker exec ou appliquez le correctif iptables WSL2 loopback0."
)

var (
	opsPortMapRe     = regexp.MustCompile(`(?:[0-9.]+|\[::\]):(\d+)->(\d+)/tcp`)
	opsValidCtrRe    = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,63}$`)
	opsScriptTagRe   = regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script\s*>`)
	opsInlineEventRe = regexp.MustCompile(`(?is)\s+on[a-z]+\s*=\s*(?:"[^"]*"|'[^']*')`)
	opsHTTPGet       = defaultOpsHTTPGet
)

// OpsProxyEndpoint describes a proxy connection endpoint for an environment.
type OpsProxyEndpoint struct {
	Name          string `json:"name"`
	ProxyType     string `json:"proxy_type"`
	Role          string `json:"role"`
	Host          string `json:"host"`
	HostPort      int    `json:"host_port"`
	Container     string `json:"container"`
	InternalPort  int    `json:"internal_port"`
	Running       bool   `json:"running"`
	TLSRequired   bool   `json:"tls_required"`
	CACert        string `json:"ca_cert"`
	CLICmd        string `json:"cli_cmd"`
	DSNURI        string `json:"dsn_uri"`
	DockerExecCmd string `json:"docker_exec_cmd"`
}

// OpsPodEndpoint describes a direct database node/pod connection endpoint.
type OpsPodEndpoint struct {
	Container     string `json:"container"`
	Service       string `json:"service"`
	Role          string `json:"role"`
	Host          string `json:"host"`
	HostPort      int    `json:"host_port"`
	InternalPort  int    `json:"internal_port"`
	Running       bool   `json:"running"`
	TLSRequired   bool   `json:"tls_required"`
	CACert        string `json:"ca_cert"`
	CLICmd        string `json:"cli_cmd"`
	DSNURI        string `json:"dsn_uri"`
	DockerExecCmd string `json:"docker_exec_cmd"`
}

// OpsEnvAccess bundles proxy and per-pod client access entries for one environment.
type OpsEnvAccess struct {
	Env            string             `json:"env"`
	Engine         string             `json:"engine"`
	Version        string             `json:"version"`
	Description    string             `json:"description"`
	Running        bool               `json:"running"`
	ProxyEndpoints []OpsProxyEndpoint `json:"proxy_endpoints"`
	PodEndpoints   []OpsPodEndpoint   `json:"pod_endpoints"`
}

// OpsAvailEnv summarizes a catalog solution for UI environment selectors.
type OpsAvailEnv struct {
	ID          string `json:"id"`
	Engine      string `json:"engine"`
	Version     string `json:"version"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Running     bool   `json:"running"`
}

type opsProxyDef struct {
	name, pType, role, ctr, statsURI string
	hostPort, intPort                int
	tls                              bool
}

type opsPodDef struct {
	ctr, role         string
	hostPort, intPort int
}

type opsTopoSpec struct {
	tls     bool
	proxies []opsProxyDef
	pods    []opsPodDef
}

func opsHA(ctr string, rwH, rwI, roH, roI, stH, stI int, stURI string, tls bool) []opsProxyDef {
	out := []opsProxyDef{{"HAProxy RW", "haproxy", "RW", ctr, "", rwH, rwI, tls}}
	if roH > 0 {
		out = append(out, opsProxyDef{"HAProxy RO", "haproxy", "RO", ctr, "", roH, roI, tls})
	}
	if stH > 0 {
		out = append(out, opsProxyDef{"HAProxy Stats", "haproxy", "Stats", ctr, stURI, stH, stI, ctr == "haproxy-patroni"})
	}
	return out
}

// opsPods parses compact "container:ROLE:hostPort" descriptors with a shared internal port.
func opsPods(intPort int, defs ...string) []opsPodDef {
	out := make([]opsPodDef, 0, len(defs))
	for _, d := range defs {
		p := strings.Split(d, ":")
		hp, _ := strconv.Atoi(p[2])
		out = append(out, opsPodDef{p[0], p[1], hp, intPort})
	}
	return out
}

var opsClusterSpecs = map[string]opsTopoSpec{
	"innodb":         {true, opsHA("haproxy_innodb", 6446, 6446, 6447, 6447, 8407, 8407, "/", true), opsPods(3306, "mysql_node1:PRIMARY:4411", "mysql_node2:SECONDARY:4412", "mysql_node3:SECONDARY:4413")},
	"innodb97":       {true, opsHA("haproxy_innodb97", 6946, 6946, 6947, 6947, 8410, 8410, "/", true), opsPods(3306, "mysql97_node1:PRIMARY:4911", "mysql97_node2:SECONDARY:4912", "mysql97_node3:SECONDARY:4913")},
	"galera":         {true, opsHA("haproxy_galera", 3306, 3306, 0, 0, 8404, 8404, "/stats", true), opsPods(3306, "galera_01:NODE:3511", "galera_02:NODE:3512", "galera_03:NODE:3513")},
	"repli":          {true, opsHA("haproxy_repli", 3406, 3306, 3407, 3307, 8405, 8404, "/stats", true), opsPods(3306, "mariadb_01:PRIMARY:3411", "mariadb_02:SECONDARY:3412", "mariadb_03:SECONDARY:3413")},
	"patroni":        {true, opsHA("haproxy-patroni", 5000, 5000, 5001, 5001, 7000, 7000, "/", true), opsPods(5432, "node1:NODE:0", "node2:NODE:0", "node3:NODE:0")},
	"pgpool":         {true, append([]opsProxyDef{{"PgPool-II", "pgpool", "RW", "pgpool", "", 9999, 9999, true}}, opsHA("haproxy_pgpool", 5100, 5100, 5101, 5101, 8406, 8404, "/stats", true)...), opsPods(5432, "pg_node1:PRIMARY:5611", "pg_node2:SECONDARY:5612", "pg_node3:SECONDARY:5613")},
	"mongo":          {true, opsHA("haproxy_mongo", 27100, 27100, 0, 0, 8408, 8408, "/", true), opsPods(27017, "mongo1:PRIMARY:27411", "mongo2:SECONDARY:27412", "mongo3:SECONDARY:27413")},
	"mongo8":         {true, opsHA("haproxy_mongo8", 27200, 27200, 0, 0, 8409, 8409, "/", true), opsPods(27017, "mongo8_n1:PRIMARY:27511", "mongo8_n2:SECONDARY:27512", "mongo8_n3:SECONDARY:27513")},
	"pg17-baseline":  {false, nil, opsPods(5432, "pg17_standalone:STANDALONE:15431", "pg17_sync_primary:PRIMARY:15432", "pg17_sync_standby:SECONDARY:15433")},
	"pg-streaming":   {false, nil, opsPods(5432, "pg_stream_primary:PRIMARY:15434", "pg_stream_standby:SECONDARY:15435")},
	"pg-logical":     {false, nil, opsPods(5432, "pg_logical_pub:PUBLISHER:15436", "pg_logical_sub:SUBSCRIBER:15437")},
	"pg-birep":       {false, opsHA("haproxy_pg_birep", 15440, 5432, 0, 0, 15449, 8404, "/stats", false), opsPods(5432, "pg_birep_node1:NODE:15441", "pg_birep_node2:NODE:15442")},
	"pg18-streaming": {false, nil, opsPods(5432, "pg18_standalone:STANDALONE:15531", "pg18_stream_primary:PRIMARY:15534", "pg18_stream_standby:SECONDARY:15535")},
	"pg18-logical":   {false, nil, opsPods(5432, "pg18_logical_pub:PUBLISHER:15536", "pg18_logical_sub:SUBSCRIBER:15537")},
	"pg18-birep":     {false, opsHA("haproxy_pg18_birep", 15540, 5432, 0, 0, 15549, 8404, "/stats", false), opsPods(5432, "pg18_birep_node1:NODE:15541", "pg18_birep_node2:NODE:15542")},
	"pgedge":         {false, opsHA("haproxy_pgedge", 15450, 5432, 0, 0, 15459, 8404, "/stats", false), opsPods(5432, "pgedge_node1:NODE:15451", "pgedge_node2:NODE:15452", "pgedge_node3:NODE:15453")},
	"bucardo":        {false, nil, opsPods(5432, "bucardo_node1:NODE:15461", "bucardo_node2:NODE:15462")},
	"citus":          {false, nil, opsPods(5432, "citus_coord:COORDINATOR:15490", "citus_worker1:WORKER:15491", "citus_worker2:WORKER:15492")},
	"cockroach":      {false, opsHA("haproxy_cockroach", 15480, 26257, 0, 0, 15489, 8404, "/stats", false), opsPods(26257, "crdb_node1:NODE:15481", "crdb_node2:NODE:15482", "crdb_node3:NODE:15483")},
	"yugabyte":       {false, opsHA("haproxy_yugabyte", 15470, 5433, 0, 0, 15479, 8404, "/stats", false), opsPods(5433, "yb_node1:NODE:15471", "yb_node2:NODE:15472", "yb_node3:NODE:15473")},
	"yt-cluster":     {false, nil, opsPods(5432, "yt1:NODE:5491", "yt2:NODE:5492", "yt3:NODE:5493")},
}

func (s *Server) registerOpsAccessProxyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/ops/access", s.guardAPI(s.handleOpsAccess))
	mux.HandleFunc("/api/ops/proxies", s.guardAPI(s.handleOpsProxies))
	mux.HandleFunc("/api/ops/proxies/", s.guardAPI(s.handleOpsProxyRaw))
}

func opsSpecMatchesContainer(envID, name, svc string) bool {
	spec, ok := opsClusterSpecs[envID]
	if !ok {
		return false
	}
	match := func(want string) bool {
		return name == want || svc == want || strings.HasSuffix(name, "-"+want+"-1")
	}
	for _, p := range spec.pods {
		if match(p.ctr) {
			return true
		}
	}
	for _, p := range spec.proxies {
		if match(p.ctr) {
			return true
		}
	}
	return false
}

func opsParsePublishedPorts(ports string) map[int]int {
	res := make(map[int]int)
	for _, m := range opsPortMapRe.FindAllStringSubmatch(ports, -1) {
		hp, err1 := strconv.Atoi(m[1])
		ip, err2 := strconv.Atoi(m[2])
		if err1 == nil && err2 == nil {
			if _, exists := res[ip]; !exists {
				res[ip] = hp
			}
		}
	}
	return res
}

func opsFindLive(live []opsLiveCtr, name string) (opsLiveCtr, bool) {
	for _, c := range live {
		if c.Name == name || c.Service == name || strings.HasSuffix(c.Name, "-"+name+"-1") {
			return c, true
		}
	}
	return opsLiveCtr{}, false
}

func opsSpecForEnv(env catalog.Environment) opsTopoSpec {
	if sp, ok := opsClusterSpecs[env.ID]; ok {
		return sp
	}
	port := env.DefaultPort
	if port <= 0 {
		port = 3306
	}
	return opsTopoSpec{
		proxies: []opsProxyDef{
			{"Traefik Proxy", "traefik", "RW", "traefik-db-proxy", "", port, port, false},
			{"Traefik Dashboard", "traefik", "Dashboard", "traefik-db-proxy", "/api/overview", 8088, 8080, false},
		},
		pods: []opsPodDef{{env.Container, "STANDALONE", 0, port}},
	}
}

func opsClientStrings(env catalog.Environment, hostPort, intPort int, ctr, execCtr string, isPod, tls bool, ca string) (string, string, string) {
	db := env.DefaultDB
	if db == "" {
		db = "postgres"
	}
	var cli, dsn, dex string
	switch env.Engine {
	case "mysql", "percona", "mariadb":
		bin := "mysql"
		if env.Engine == "mariadb" {
			bin = "mariadb"
		}
		if hostPort > 0 {
			cli = fmt.Sprintf(`%s -h 127.0.0.1 -P %d -u root -p"$DB_ROOT_PASSWORD"`, bin, hostPort)
			if tls && ca != "" {
				cli += " --ssl-ca=" + ca
			}
			dsn = fmt.Sprintf("%s://root:$DB_ROOT_PASSWORD@127.0.0.1:%d/", bin, hostPort)
		}
		if isPod {
			dex = fmt.Sprintf(`docker exec -it -e MYSQL_PWD="$DB_ROOT_PASSWORD" %s %s -uroot`, ctr, bin)
		} else {
			dex = fmt.Sprintf(`docker exec -it -e MYSQL_PWD="$DB_ROOT_PASSWORD" %s %s -h %s -P %d -uroot`, execCtr, bin, ctr, intPort)
		}
	case "postgres":
		if hostPort > 0 {
			pfx, q := `PGPASSWORD="$DB_ROOT_PASSWORD" `, ""
			if tls && ca != "" {
				pfx += fmt.Sprintf("PGSSLMODE=verify-ca PGSSLROOTCERT=%s ", ca)
				q = "?sslmode=verify-ca&sslrootcert=" + ca
			}
			cli = fmt.Sprintf("%spsql -h 127.0.0.1 -p %d -U postgres -d %s", pfx, hostPort, db)
			dsn = fmt.Sprintf("postgresql://postgres:$DB_ROOT_PASSWORD@127.0.0.1:%d/%s%s", hostPort, db, q)
		}
		if isPod {
			dex = fmt.Sprintf(`docker exec -it -e PGPASSWORD="$DB_ROOT_PASSWORD" %s psql -U postgres -d %s`, ctr, db)
		} else if ctr == "pgpool" {
			dex = `docker exec -it -e PGPASSWORD="$DB_ROOT_PASSWORD" pgpool psql -h 127.0.0.1 -p 9999 -U postgres`
		} else {
			dex = fmt.Sprintf(`docker exec -it -e PGPASSWORD="$DB_ROOT_PASSWORD" %s psql -h %s -p %d -U postgres -d %s`, execCtr, ctr, intPort, db)
		}
	case "mongodb":
		extra := ""
		if isPod {
			extra = "&directConnection=true"
		}
		if hostPort > 0 {
			dsn = fmt.Sprintf("mongodb://127.0.0.1:%d/?tls=true&tlsCAFile=%s%s", hostPort, ca, extra)
			cli = fmt.Sprintf(`mongosh "%s&tlsAllowInvalidCertificates=true"`, dsn)
		}
		if isPod {
			dex = fmt.Sprintf("docker exec -it %s mongosh --tls --tlsAllowInvalidCertificates --tlsCertificateKeyFile /etc/ssl/mongo/mongodb.pem", ctr)
		} else {
			dex = fmt.Sprintf(`docker exec -it %s mongosh "mongodb://%s:%d/?tls=true" --tlsAllowInvalidCertificates --tlsCertificateKeyFile /etc/ssl/mongo/mongodb.pem`, execCtr, ctr, intPort)
		}
	case "cockroachdb":
		if hostPort > 0 {
			cli = fmt.Sprintf("cockroach sql --insecure --host=127.0.0.1:%d", hostPort)
			dsn = fmt.Sprintf("postgresql://root@127.0.0.1:%d/defaultdb?sslmode=disable", hostPort)
		}
		dex = fmt.Sprintf("docker exec -it %s /cockroach/cockroach sql --insecure --host=%s:%d", execCtr, ctr, intPort)
	case "yugabytedb":
		if hostPort > 0 {
			cli = fmt.Sprintf("psql -h 127.0.0.1 -p %d -U yugabyte -d labdb", hostPort)
			dsn = fmt.Sprintf("postgresql://yugabyte@127.0.0.1:%d/labdb", hostPort)
		}
		dex = fmt.Sprintf("docker exec -it %s /home/yugabyte/bin/ysqlsh -h %s -p %d -U yugabyte -d labdb", execCtr, strings.ReplaceAll(ctr, "_", "-"), intPort)
	}
	return cli, dsn, dex
}

func opsBuildEnvAccess(env catalog.Environment, live []opsLiveCtr) OpsEnvAccess {
	spec := opsSpecForEnv(env)
	ca := ""
	if len(env.RequiredCerts) > 0 {
		ca = env.RequiredCerts[0]
	}
	execCtr := env.Container
	if len(spec.pods) > 0 {
		execCtr = spec.pods[0].ctr
	}
	pods := make([]OpsPodEndpoint, 0, len(spec.pods))
	anyRun := false
	for _, pd := range spec.pods {
		ctrName, hp, running := pd.ctr, pd.hostPort, false
		if lc, ok := opsFindLive(live, pd.ctr); ok {
			ctrName, running, anyRun = lc.Name, true, true
			if p := opsParsePublishedPorts(lc.Ports)[pd.intPort]; p > 0 {
				hp = p
			}
			if execCtr == pd.ctr {
				execCtr = lc.Name
			}
		}
		cli, dsn, dex := opsClientStrings(env, hp, pd.intPort, ctrName, ctrName, true, spec.tls, ca)
		pods = append(pods, OpsPodEndpoint{ctrName, pd.ctr, pd.role, "127.0.0.1", hp, pd.intPort, running, spec.tls, ca, cli, dsn, dex})
	}
	proxies := make([]OpsProxyEndpoint, 0, len(spec.proxies))
	for _, px := range spec.proxies {
		ctrName, hp, running := px.ctr, px.hostPort, false
		if lc, ok := opsFindLive(live, px.ctr); ok {
			ctrName, running = lc.Name, true
			if p := opsParsePublishedPorts(lc.Ports)[px.intPort]; p > 0 {
				hp = p
			}
			if env.Category == catalog.CategoryCluster {
				anyRun = true
			}
		}
		var cli, dsn, dex string
		if px.role == "Stats" || px.role == "Dashboard" {
			scheme := "http"
			if px.tls {
				scheme = "https"
			}
			dsn = fmt.Sprintf("%s://127.0.0.1:%d%s", scheme, hp, px.statsURI)
			cli = "curl -s " + dsn
			if px.pType == "haproxy" {
				dex = fmt.Sprintf(`printf "GET %s;csv HTTP/1.0\r\nHost: localhost\r\n\r\n" | docker exec -i %s socat - TCP:127.0.0.1:%d`, px.statsURI, ctrName, px.intPort)
			} else {
				dex = fmt.Sprintf("docker exec -i %s wget -qO- http://127.0.0.1:%d%s", ctrName, px.intPort, px.statsURI)
			}
		} else {
			cli, dsn, dex = opsClientStrings(env, hp, px.intPort, ctrName, execCtr, false, px.tls, ca)
		}
		proxies = append(proxies, OpsProxyEndpoint{px.name, px.pType, px.role, "127.0.0.1", hp, ctrName, px.intPort, running, px.tls, ca, cli, dsn, dex})
	}
	return OpsEnvAccess{env.ID, env.Engine, env.Version, env.Description, anyRun, proxies, pods}
}

func (s *Server) handleOpsAccess(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	live := s.opsLiveContainers(r.Context())
	allEnvs := opsCatalogEnvs()
	avail := make([]OpsAvailEnv, 0, len(allEnvs))
	runningList := []OpsEnvAccess{}
	for _, e := range allEnvs {
		acc := opsBuildEnvAccess(e, live)
		avail = append(avail, OpsAvailEnv{e.ID, e.Engine, e.Version, e.Category, e.Description, acc.Running})
		if acc.Running {
			runningList = append(runningList, acc)
		}
	}

	reqEnv := strings.TrimSpace(r.URL.Query().Get("env"))
	var selected OpsEnvAccess
	envsOut := runningList
	if reqEnv != "" {
		env, ok := opsLookupEnv(reqEnv)
		if !ok {
			opsErr(w, http.StatusBadRequest, "unknown or EOL environment")
			return
		}
		selected = opsBuildEnvAccess(env, live)
		envsOut = []OpsEnvAccess{selected}
	} else {
		for _, acc := range runningList {
			if acc.Env == s.profile.Env {
				selected = acc
				break
			}
		}
		if selected.Env == "" && len(runningList) > 0 {
			selected = runningList[0]
		}
		if selected.Env == "" {
			if def, ok := opsLookupEnv(s.profile.Env); ok {
				selected = opsBuildEnvAccess(def, live)
			}
		}
	}
	if selected.ProxyEndpoints == nil {
		selected.ProxyEndpoints = []OpsProxyEndpoint{}
	}
	if selected.PodEndpoints == nil {
		selected.PodEndpoints = []OpsPodEndpoint{}
	}
	pwHint, wslHint := opsPasswordHint, opsWSLHint
	if strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("lang")), "fr") {
		pwHint, wslHint = opsPasswordHintFR, opsWSLHintFR
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"env": selected.Env, "engine": selected.Engine, "version": selected.Version, "running": selected.Running,
		"password_hint": pwHint, "password_hint_fr": opsPasswordHintFR,
		"wsl_hint": wslHint, "wsl_hint_fr": opsWSLHintFR,
		"proxy_endpoints": selected.ProxyEndpoints, "pod_endpoints": selected.PodEndpoints,
		"environments": envsOut, "available_envs": avail,
	})
}

// OpsProxyStat represents one frontend or backend server row from a proxy.
type OpsProxyStat struct {
	PxName      string `json:"pxname"`
	SvName      string `json:"svname"`
	Status      string `json:"status"`
	CheckStatus string `json:"check_status"`
	SCur        int64  `json:"scur"`
	SMax        int64  `json:"smax"`
	STot        int64  `json:"stot"`
	Bin         int64  `json:"bin"`
	Bout        int64  `json:"bout"`
	Downtime    int64  `json:"downtime"`
}

// OpsTraefikInfo holds Traefik API overview, router, and service metadata.
type OpsTraefikInfo struct {
	Overview    any `json:"overview"`
	TCPRouters  any `json:"tcp_routers"`
	TCPServices any `json:"tcp_services"`
	HTTPRouters any `json:"http_routers"`
}

// OpsPgPoolInfo holds parsed PgPool-II pool nodes and status parameters.
type OpsPgPoolInfo struct {
	Nodes  []map[string]string `json:"nodes"`
	Status []map[string]string `json:"status"`
}

// OpsProxyInfo describes one live proxy container and its telemetry.
type OpsProxyInfo struct {
	Container   string          `json:"container"`
	ProxyType   string          `json:"proxy_type"`
	Env         string          `json:"env"`
	Image       string          `json:"image"`
	Status      string          `json:"status"`
	Ports       string          `json:"ports"`
	StatsPort   int             `json:"stats_port"`
	StatsURI    string          `json:"stats_uri"`
	RawStatsURL string          `json:"raw_stats_url"`
	Source      string          `json:"source"`
	Error       string          `json:"error"`
	Frontends   []OpsProxyStat  `json:"frontends"`
	Backends    []OpsProxyStat  `json:"backends"`
	Traefik     *OpsTraefikInfo `json:"traefik"`
	PgPool      *OpsPgPoolInfo  `json:"pgpool"`
}

func defaultOpsHTTPGet(ctx context.Context, rawURL string) (string, error) {
	c := &http.Client{Timeout: 1200 * time.Millisecond}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := c.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	return string(b), err
}

func opsStripHTTPHeaders(raw string) string {
	if i := strings.Index(raw, "\r\n\r\n"); i >= 0 {
		return raw[i+4:]
	}
	if i := strings.Index(raw, "\n\n"); i >= 0 {
		return raw[i+2:]
	}
	return raw
}

// opsAllProxyContainers returns the allowlist of known catalog proxy containers mapped to proxy type.
func opsAllProxyContainers() map[string]string {
	out := map[string]string{"traefik-db-proxy": "traefik"}
	for _, sp := range opsClusterSpecs {
		for _, px := range sp.proxies {
			if px.ctr != "" && px.pType != "" {
				out[px.ctr] = px.pType
			}
		}
	}
	return out
}

func opsClassifyProxy(c opsLiveCtr) string {
	known := opsAllProxyContainers()
	if pType, ok := known[c.Name]; ok {
		return pType
	}
	proj := docker.ProjectName()
	for ctr, pType := range known {
		if c.Name == proj+"-"+ctr+"-1" || c.Name == "multi-db-docker-env-"+ctr+"-1" {
			return pType
		}
	}
	return ""
}

func opsResolveHAProxyMeta(c opsLiveCtr) (envID string, hostPort, intPort int, uri string, isTLS bool) {
	ports := opsParsePublishedPorts(c.Ports)
	for id, sp := range opsClusterSpecs {
		for _, px := range sp.proxies {
			if px.role == "Stats" && (c.Name == px.ctr || c.Service == px.ctr || strings.HasSuffix(c.Name, "-"+px.ctr+"-1")) {
				hp := px.hostPort
				if liveHP := ports[px.intPort]; liveHP > 0 {
					hp = liveHP
				}
				return id, hp, px.intPort, px.statsURI, px.tls
			}
		}
	}
	for _, cand := range []int{8407, 8410, 8408, 8409, 8404, 7000} {
		if hp := ports[cand]; hp > 0 {
			u := "/"
			if cand == 8404 {
				u = "/stats"
			}
			return "", hp, cand, u, cand == 7000
		}
	}
	return "", 8404, 8404, "/stats", false
}

func (s *Server) opsFetchHAProxy(ctx context.Context, ctr string, hostPort, intPort int, uri string, isTLS, csvMode bool) (string, string, error) {
	path := uri
	if csvMode {
		path += ";csv"
	}
	if !isTLS && hostPort > 0 {
		if body, err := opsHTTPGet(ctx, fmt.Sprintf("http://127.0.0.1:%d%s", hostPort, path)); err == nil && body != "" {
			if !csvMode || strings.Contains(body, "pxname") {
				return body, "http", nil
			}
		}
	}
	if !isTLS && intPort > 0 {
		req := fmt.Sprintf("GET %s HTTP/1.0\r\nHost: localhost\r\n\r\n", path)
		if out, _, code, err := s.cfg.Runner.Run(ctx, []byte(req), "docker", "exec", "-i", ctr, "socat", "-", fmt.Sprintf("TCP:127.0.0.1:%d", intPort)); err == nil && code == 0 {
			body := opsStripHTTPHeaders(string(out))
			if body != "" && (!csvMode || strings.Contains(body, "pxname")) {
				return body, "socat", nil
			}
		}
	}
	if csvMode {
		if out, _, code, err := s.cfg.Runner.Run(ctx, []byte("show stat\n"), "docker", "exec", "-i", ctr, "socat", "-", "UNIX-CONNECT:/tmp/haproxy.sock"); err == nil && code == 0 && strings.Contains(string(out), "pxname") {
			return string(out), "unix_socket", nil
		}
	}
	if !isTLS && intPort > 0 {
		cmd := fmt.Sprintf("wget -qO- 'http://127.0.0.1:%d%s'\n", intPort, path)
		if out, _, code, err := s.cfg.Runner.Run(ctx, []byte(cmd), "docker", "exec", "-i", ctr, "sh"); err == nil && code == 0 && len(out) > 0 {
			if !csvMode || strings.Contains(string(out), "pxname") {
				return string(out), "wget", nil
			}
		}
	}
	return "", "", errors.New("HAProxy stats unreachable")
}

func opsParseHAProxyCSV(raw string) ([]OpsProxyStat, []OpsProxyStat) {
	r := csv.NewReader(strings.NewReader(raw))
	r.FieldsPerRecord = -1
	rows, err := r.ReadAll()
	if err != nil || len(rows) < 2 {
		return []OpsProxyStat{}, []OpsProxyStat{}
	}
	idx := map[string]int{}
	for i, h := range rows[0] {
		idx[strings.TrimSpace(strings.TrimPrefix(h, "# "))] = i
	}
	getStr := func(row []string, k string) string {
		if i, ok := idx[k]; ok && i < len(row) {
			return strings.TrimSpace(row[i])
		}
		return ""
	}
	getInt := func(row []string, k string) int64 {
		v, _ := strconv.ParseInt(getStr(row, k), 10, 64)
		return v
	}
	fe, be := []OpsProxyStat{}, []OpsProxyStat{}
	for _, row := range rows[1:] {
		px, sv := getStr(row, "pxname"), getStr(row, "svname")
		if px == "" || sv == "" || sv == "BACKEND" {
			continue
		}
		st := OpsProxyStat{px, sv, getStr(row, "status"), getStr(row, "check_status"),
			getInt(row, "scur"), getInt(row, "smax"), getInt(row, "stot"), getInt(row, "bin"), getInt(row, "bout"), getInt(row, "downtime")}
		if sv == "FRONTEND" {
			fe = append(fe, st)
		} else {
			be = append(be, st)
		}
	}
	return fe, be
}

func (s *Server) opsInspectTraefik(ctx context.Context, c opsLiveCtr) (int, *OpsTraefikInfo, []OpsProxyStat, []OpsProxyStat, string, string) {
	dashPort := opsParsePublishedPorts(c.Ports)[8080]
	if dashPort == 0 {
		dashPort = 8088
	}
	fetch := func(path string) (any, string, error) {
		body, src, err := "", "http", error(nil)
		body, err = opsHTTPGet(ctx, fmt.Sprintf("http://127.0.0.1:%d%s", dashPort, path))
		if err != nil {
			out, _, code, e2 := s.cfg.Runner.Run(ctx, []byte(fmt.Sprintf("wget -qO- 'http://127.0.0.1:8080%s'\n", path)), "docker", "exec", "-i", c.Name, "sh")
			if e2 != nil || code != 0 {
				return nil, "", err
			}
			body, src = string(out), "wget"
		}
		var parsed any
		if err := json.Unmarshal([]byte(body), &parsed); err != nil {
			return nil, src, err
		}
		return parsed, src, nil
	}
	ov, src, err := fetch("/api/overview")
	if err != nil {
		return dashPort, nil, []OpsProxyStat{}, []OpsProxyStat{}, "", s.redact(err.Error())
	}
	tcpR, _, _ := fetch("/api/tcp/routers")
	tcpS, _, _ := fetch("/api/tcp/services")
	httpR, _, _ := fetch("/api/http/routers")
	fe, be := []OpsProxyStat{}, []OpsProxyStat{}
	if arr, ok := tcpR.([]any); ok {
		for _, it := range arr {
			if m, ok := it.(map[string]any); ok {
				fe = append(fe, OpsProxyStat{PxName: fmt.Sprint(m["name"]), SvName: "TCP_ROUTER", Status: strings.ToUpper(fmt.Sprint(m["status"]))})
			}
		}
	}
	if arr, ok := tcpS.([]any); ok {
		for _, it := range arr {
			if m, ok := it.(map[string]any); ok {
				be = append(be, OpsProxyStat{PxName: fmt.Sprint(m["name"]), SvName: "TCP_SERVICE", Status: strings.ToUpper(fmt.Sprint(m["status"]))})
			}
		}
	}
	return dashPort, &OpsTraefikInfo{ov, tcpR, tcpS, httpR}, fe, be, src, ""
}

func (s *Server) opsInspectPgPool(ctx context.Context, ctr string) (*OpsPgPoolInfo, []OpsProxyStat, string) {
	runSQL := func(sql string) ([]string, error) {
		out, se, code, err := s.cfg.Runner.Run(ctx, []byte(sql+"\n"), "docker", "exec", "-i", "-e", "PGPASSWORD="+s.cfg.Password, ctr, "psql", "-h", "127.0.0.1", "-p", "9999", "-U", "postgres", "-At")
		if err != nil || code != 0 {
			return nil, errors.New(s.redact(errMsg(se, err)))
		}
		return splitNonEmptyLines(string(out)), nil
	}
	nodeLines, err := runSQL("SHOW pool_nodes;")
	if err != nil {
		return nil, []OpsProxyStat{}, err.Error()
	}
	statusLines, _ := runSQL("SHOW pool_status;")
	nodes, be := []map[string]string{}, []OpsProxyStat{}
	for _, line := range nodeLines {
		p := append(strings.Split(line, "|"), "", "", "", "", "", "", "", "", "", "", "")
		nodes = append(nodes, map[string]string{
			"node_id": p[0], "hostname": p[1], "port": p[2], "status": p[3], "pg_status": p[4],
			"lb_weight": p[5], "role": p[6], "pg_role": p[7], "select_cnt": p[8], "load_balance_node": p[9], "replication_delay": p[10],
		})
		stot, _ := strconv.ParseInt(p[8], 10, 64)
		be = append(be, OpsProxyStat{PxName: "pgpool", SvName: p[1], Status: strings.ToUpper(p[3]), CheckStatus: p[6], STot: stot})
	}
	statusRows := []map[string]string{}
	for _, line := range statusLines {
		if p := strings.SplitN(line, "|", 3); len(p) >= 2 {
			desc := ""
			if len(p) == 3 {
				desc = p[2]
			}
			statusRows = append(statusRows, map[string]string{"item": p[0], "value": p[1], "description": desc})
		}
	}
	return &OpsPgPoolInfo{Nodes: nodes, Status: statusRows}, be, ""
}

func (s *Server) handleOpsProxies(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	proxies := []OpsProxyInfo{}
	for _, c := range s.opsLiveContainers(r.Context()) {
		pType := opsClassifyProxy(c)
		if pType == "" {
			continue
		}
		info := OpsProxyInfo{
			Container: c.Name, ProxyType: pType, Image: c.Image, Status: c.Status, Ports: c.Ports,
			RawStatsURL: "/api/ops/proxies/" + c.Name + "/raw", Frontends: []OpsProxyStat{}, Backends: []OpsProxyStat{},
		}
		switch pType {
		case "haproxy":
			envID, hp, ip, uri, isTLS := opsResolveHAProxyMeta(c)
			info.Env, info.StatsPort, info.StatsURI = envID, hp, uri
			if raw, src, err := s.opsFetchHAProxy(r.Context(), c.Name, hp, ip, uri, isTLS, true); err == nil {
				info.Source = src
				info.Frontends, info.Backends = opsParseHAProxyCSV(raw)
			} else {
				info.Error = s.redact(err.Error())
			}
		case "traefik":
			info.Env, info.StatsURI = "standalone", "/api/overview"
			info.StatsPort, info.Traefik, info.Frontends, info.Backends, info.Source, info.Error = s.opsInspectTraefik(r.Context(), c)
		case "pgpool":
			info.Env, info.StatsPort, info.Source = "pgpool", 9999, "psql"
			info.PgPool, info.Backends, info.Error = s.opsInspectPgPool(r.Context(), c.Name)
		}
		proxies = append(proxies, info)
	}
	writeJSON(w, http.StatusOK, map[string]any{"count": len(proxies), "proxies": proxies})
}

func (s *Server) handleOpsProxyRaw(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	trimmed := strings.TrimPrefix(r.URL.Path, "/api/ops/proxies/")
	if !strings.HasSuffix(trimmed, "/raw") {
		opsErr(w, http.StatusNotFound, "not found")
		return
	}
	ctr := strings.TrimSuffix(trimmed, "/raw")
	if !opsValidCtrRe.MatchString(ctr) {
		opsErr(w, http.StatusBadRequest, "invalid container name")
		return
	}
	var target opsLiveCtr
	pType := ""
	for _, c := range s.opsLiveContainers(r.Context()) {
		if c.Name == ctr {
			target, pType = c, opsClassifyProxy(c)
			break
		}
	}
	if pType == "" {
		opsErr(w, http.StatusNotFound, "running proxy container not found")
		return
	}
	switch pType {
	case "haproxy":
		_, hp, ip, uri, isTLS := opsResolveHAProxyMeta(target)
		raw, _, err := s.opsFetchHAProxy(r.Context(), ctr, hp, ip, uri, isTLS, false)
		if err != nil {
			opsErr(w, http.StatusBadGateway, s.redact(err.Error()))
			return
		}
		raw = opsScriptTagRe.ReplaceAllString(raw, "")
		raw = opsInlineEventRe.ReplaceAllString(raw, "")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, raw)
	case "traefik":
		_, tr, _, _, _, errMsg := s.opsInspectTraefik(r.Context(), target)
		if errMsg != "" {
			opsErr(w, http.StatusBadGateway, errMsg)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"container": ctr, "traefik": tr})
	case "pgpool":
		pg, _, errMsg := s.opsInspectPgPool(r.Context(), ctr)
		if errMsg != "" {
			opsErr(w, http.StatusBadGateway, errMsg)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"container": ctr, "pgpool": pg})
	}
}
