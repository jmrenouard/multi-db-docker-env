package webui

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
)

const (
	opsPasswordHint = "Commands use $DB_ROOT_PASSWORD from .env (default: rootpass in local lab). Never hardcode production secrets."
	opsWSLHint      = "On Windows WSL2 mirrored networking, if direct 127.0.0.1 TCP times out, use the docker exec command or apply the WSL2 loopback0 iptables fix."
)

var (
	opsPortMapRe      = regexp.MustCompile(`(?:[0-9.]+|\[::\]):(\d+)->(\d+)/tcp`)
	opsProxyRegistrar func(*Server, *http.ServeMux)
)

func init() {
	opsAccessProxyRegistrar = (*Server).registerOpsAccessProxyRoutes
	opsEnvContainerMatcher = opsSpecMatchesContainer
}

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
	if opsProxyRegistrar != nil {
		opsProxyRegistrar(s, mux)
	}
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
