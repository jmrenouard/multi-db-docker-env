package webui

import (
	"fmt"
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
	mux.HandleFunc("/api/ops/access", s.guardAPI(s.handleOpsAccess))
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
	writeJSON(w, http.StatusOK, map[string]any{
		"env": selected.Env, "engine": selected.Engine, "version": selected.Version, "running": selected.Running,
		"password_hint": opsPasswordHint, "wsl_hint": opsWSLHint,
		"proxy_endpoints": selected.ProxyEndpoints, "pod_endpoints": selected.PodEndpoints,
		"environments": envsOut, "available_envs": avail,
	})
}
