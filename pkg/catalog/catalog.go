// Package catalog provides a queryable registry of standalone, cluster, and EOL database environments.
package catalog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"
)

// Category and lifecycle status values for Environment entries.
const (
	CategoryStandalone = "standalone"
	CategoryCluster    = "cluster"
	StatusActive       = "active"
	StatusEOL          = "eol"
)

// NodeSpec describes one database container node within an environment.
type NodeSpec struct {
	ID           string `json:"id"`
	Container    string `json:"container"`
	Role         string `json:"role,omitempty"`
	HostPort     int    `json:"host_port,omitempty"`
	InternalPort int    `json:"internal_port,omitempty"`
}

// ProxySpec describes a proxy or load-balancer endpoint for an environment.
type ProxySpec struct {
	Name              string `json:"name"`
	Container         string `json:"container"`
	Type              string `json:"type"`
	RWPort            int    `json:"rw_port,omitempty"`
	ROPort            int    `json:"ro_port,omitempty"`
	StatsPort         int    `json:"stats_port,omitempty"`
	InternalRWPort    int    `json:"internal_rw_port,omitempty"`
	InternalROPort    int    `json:"internal_ro_port,omitempty"`
	InternalStatsPort int    `json:"internal_stats_port,omitempty"`
	StatsURI          string `json:"stats_uri,omitempty"`
	RWBackend         string `json:"rw_backend,omitempty"`
	ROBackend         string `json:"ro_backend,omitempty"`
	TLS               bool   `json:"tls,omitempty"`
}

// Environment describes a runnable or decommissioned database environment.
type Environment struct {
	ID            string   `json:"id"`
	Category      string   `json:"category"`
	Engine        string   `json:"engine"`
	Version       string   `json:"version"`
	Description   string   `json:"description"`
	ComposeFiles  []string `json:"compose_files,omitempty"`
	Profile       string   `json:"profile,omitempty"`
	Container     string   `json:"container,omitempty"`
	Status        string   `json:"status"`
	EOLDate       string   `json:"eol_date,omitempty"`
	Replacement   string   `json:"replacement,omitempty"`
	DefaultPort   int      `json:"default_port,omitempty"`
	DefaultDB     string   `json:"default_db,omitempty"`
	SetupScript   string   `json:"setup_script,omitempty"`
	SetupArgs     []string `json:"setup_args,omitempty"`
	SetupEnv      []string `json:"setup_env,omitempty"`
	RequiredCerts []string `json:"required_certs,omitempty"`
	TLSDir        string   `json:"tls_dir,omitempty"`
	ComposeBuild  bool     `json:"compose_build,omitempty"`

	Nodes   []NodeSpec  `json:"nodes,omitempty"`
	Proxies []ProxySpec `json:"proxies,omitempty"`
}

// Catalog holds an ordered collection of database environments.
type Catalog struct{ envs []Environment }

var (
	stdYML  = []string{"docker-compose.yml"}
	mCerts  = []string{"ssl/ca-cert.pem", "ssl/server-cert.pem", "ssl/client-cert.pem"}
	iCerts  = []string{"ssl/innodb/ca-cert.pem", "ssl/innodb/server-cert.pem"}
	i97Cert = []string{"ssl/innodb97/ca-cert.pem", "ssl/innodb97/server-cert.pem"}
	paCerts = []string{"ssl/patroni/ca.crt", "ssl/patroni/postgresql-server.crt"}
	ppCerts = []string{"ssl/pgpool/ca-cert.pem", "ssl/pgpool/server.crt"}
	mgCerts = []string{"ssl/mongo/ca.pem", "ssl/mongo/mongodb.pem"}
	mg8Cert = []string{"ssl/mongo8/ca.pem", "ssl/mongo8/mongodb.pem"}
	crCerts = []string{"ssl/cockroach/ca.crt", "ssl/cockroach/node.crt", "ssl/cockroach/client.root.crt"}
	ybCerts = []string{"ssl/yugabyte/ca.crt", "ssl/yugabyte/node.yb-node1.crt", "ssl/yugabyte/node.yb-node2.crt", "ssl/yugabyte/node.yb-node3.crt"}
	titles  = map[string]string{"mysql": "MySQL", "mariadb": "MariaDB", "percona": "Percona Server", "postgres": "PostgreSQL"}
	aliases = map[string]string{"postgresql": "postgres", "pg": "postgres", "mongo": "mongodb", "cockroach": "cockroachdb", "yugabyte": "yugabytedb", "percona-server": "percona"}
)

func pgCerts(dir string) []string { return []string{dir + "/ca-cert.pem", dir + "/server.crt"} }

func sEnv(id, eng, ver string) Environment {
	ctr, desc, port := eng+"-"+ver, titles[eng]+" "+ver, 3306
	if eng == "percona" {
		ctr = "percona-server-" + ver
	}
	tlsDir, certs := "ssl", mCerts
	if eng == "postgres" {
		port = 5432
		tlsDir, certs = "ssl/postgres", pgCerts("ssl/postgres")
	} else {
		desc += " LTS"
	}
	return Environment{ID: id, Category: CategoryStandalone, Engine: eng, Version: ver, Description: desc + " standalone", ComposeFiles: stdYML, Profile: id, Container: ctr, Status: StatusActive, DefaultPort: port,
		RequiredCerts: certs, TLSDir: tlsDir,
		Nodes:   []NodeSpec{{ctr, ctr, "STANDALONE", 0, port}},
		Proxies: []ProxySpec{{"Traefik", "traefik-db-proxy", "traefik", port, 0, 8088, port, 0, 8080, "/api/overview", "", "", false}},
	}
}

func cEnv(id, eng, ver, yml, ctr, setup, desc string, port int, certs []string) Environment {
	if yml == "" {
		yml = "docker-compose-" + id + ".yml"
	}
	if setup != "" && !strings.HasPrefix(setup, "conf/") {
		setup = "scripts/" + setup
	}
	return Environment{ID: id, Category: CategoryCluster, Engine: eng, Version: ver, Description: desc, ComposeFiles: []string{yml}, Container: ctr, Status: StatusActive, DefaultPort: port, SetupScript: setup, RequiredCerts: certs}
}

func pgC(id, ver, ctr, setup, desc string, port int, certs []string) Environment {
	return cEnv(id, "postgres", ver, "", ctr, setup, desc, port, certs)
}

func pgLab(id, ver, ctr, setup, desc string, port int, certs []string) Environment {
	e := pgC(id, ver, ctr, setup, desc, port, certs)
	e.DefaultDB = "labdb"
	return e
}

func withSetup(e Environment, args, env []string) Environment {
	e.SetupArgs, e.SetupEnv = args, env
	return e
}

func nd(intPort int, defs ...string) []NodeSpec {
	out := make([]NodeSpec, 0, len(defs))
	for _, d := range defs {
		p := strings.Split(d, ":")
		hp, _ := strconv.Atoi(p[2])
		out = append(out, NodeSpec{ID: p[0], Container: p[0], Role: p[1], HostPort: hp, InternalPort: intPort})
	}
	return out
}

func haPx(ctr string, rwH, rwI, roH, roI, stH, stI int, stURI, rwBE, roBE string, tls bool, extra ...ProxySpec) []ProxySpec {
	return append([]ProxySpec{{"HAProxy", ctr, "haproxy", rwH, roH, stH, rwI, roI, stI, stURI, rwBE, roBE, tls}}, extra...)
}

func pgPx(ctr string, rwH, rwI, stH int, be string) []ProxySpec {
	return haPx(ctr, rwH, rwI, 0, 0, stH, 8404, "/stats", be, "", false)
}

var clusterMeta = map[string]struct {
	t string
	n []NodeSpec
	p []ProxySpec
	b bool
}{
	"galera":         {"ssl", nd(3306, "galera_01:NODE:3511", "galera_02:NODE:3512", "galera_03:NODE:3513"), haPx("haproxy_galera", 3307, 3306, 0, 0, 8404, 8404, "/stats", "galera_nodes", "", false), false},
	"repli":          {"ssl", nd(3306, "mariadb_01:PRIMARY:3411", "mariadb_02:SECONDARY:3412", "mariadb_03:SECONDARY:3413"), haPx("haproxy_repli", 3406, 3306, 3407, 3307, 8405, 8404, "/stats", "repli_master", "repli_slaves", false), false},
	"innodb":         {"ssl/innodb", nd(3306, "mysql_node1:PRIMARY:4411", "mysql_node2:SECONDARY:4412", "mysql_node3:SECONDARY:4413"), haPx("haproxy_innodb", 6446, 6446, 6447, 6447, 8407, 8407, "/", "mysql_primary", "mysql_secondaries", false), false},
	"innodb97":       {"ssl/innodb97", nd(3306, "mysql97_node1:PRIMARY:4911", "mysql97_node2:SECONDARY:4912", "mysql97_node3:SECONDARY:4913"), haPx("haproxy_innodb97", 6946, 6946, 6947, 6947, 8410, 8410, "/", "mysql_primary", "mysql_secondaries", false), false},
	"patroni":        {"ssl/patroni", nd(5432, "node1:NODE:0", "node2:NODE:0", "node3:NODE:0"), haPx("haproxy-patroni", 5000, 5000, 5001, 5001, 7000, 7000, "/", "pg_primary", "pg_replicas", true), false},
	"pgpool":         {"ssl/pgpool", nd(5432, "pg_node1:PRIMARY:5611", "pg_node2:SECONDARY:5612", "pg_node3:SECONDARY:5613"), haPx("haproxy_pgpool", 5100, 5100, 5101, 5101, 8406, 8404, "/stats", "pgpool_rw", "pgpool_ro", false, ProxySpec{Name: "PgPool-II", Container: "pgpool", Type: "pgpool", RWPort: 9999, InternalRWPort: 9999}), true},
	"mongo":          {"ssl/mongo", nd(27017, "mongo1:PRIMARY:27411", "mongo2:SECONDARY:27412", "mongo3:SECONDARY:27413"), haPx("haproxy_mongo", 27100, 27100, 0, 0, 8408, 8408, "/", "mongo_primary", "", false), false},
	"mongo8":         {"ssl/mongo8", nd(27017, "mongo8_n1:PRIMARY:27511", "mongo8_n2:SECONDARY:27512", "mongo8_n3:SECONDARY:27513"), haPx("haproxy_mongo8", 27200, 27200, 0, 0, 8409, 8409, "/", "mongo8_primary", "", false), false},
	"pg17-baseline":  {t: "ssl/pg17-baseline", n: nd(5432, "pg17_standalone:STANDALONE:15431", "pg17_sync_primary:PRIMARY:15432", "pg17_sync_standby:SECONDARY:15433"), p: haPx("haproxy_pg17_baseline", 15430, 5432, 15420, 5433, 15429, 8404, "/stats", "pg17_rw", "pg17_ro", false)},
	"pg-streaming":   {t: "ssl/pg-streaming", n: nd(5432, "pg_stream_primary:PRIMARY:15434", "pg_stream_standby:SECONDARY:15435"), p: haPx("haproxy_pg_streaming", 15424, 5432, 15425, 5433, 15438, 8404, "/stats", "pg_stream_rw", "pg_stream_ro", false)},
	"pg-logical":     {t: "ssl/pg-logical", n: nd(5432, "pg_logical_pub:PUBLISHER:15436", "pg_logical_sub:SUBSCRIBER:15437"), p: pgPx("haproxy_pg_logical", 15426, 5432, 15439, "pg_logical_nodes")},
	"pg-birep":       {t: "ssl/pg-birep", n: nd(5432, "pg_birep_node1:NODE:15441", "pg_birep_node2:NODE:15442"), p: pgPx("haproxy_pg_birep", 15440, 5432, 15449, "pg_birep_nodes")},
	"pg18-streaming": {t: "ssl/pg18-streaming", n: nd(5432, "pg18_standalone:STANDALONE:15531", "pg18_stream_primary:PRIMARY:15534", "pg18_stream_standby:SECONDARY:15535"), p: haPx("haproxy_pg18_streaming", 15530, 5432, 15532, 5433, 15539, 8404, "/stats", "pg18_stream_rw", "pg18_stream_ro", false)},
	"pg18-logical":   {t: "ssl/pg18-logical", n: nd(5432, "pg18_logical_pub:PUBLISHER:15536", "pg18_logical_sub:SUBSCRIBER:15537"), p: pgPx("haproxy_pg18_logical", 15533, 5432, 15538, "pg18_logical_nodes")},
	"pg18-birep":     {t: "ssl/pg18-birep", n: nd(5432, "pg18_birep_node1:NODE:15541", "pg18_birep_node2:NODE:15542"), p: pgPx("haproxy_pg18_birep", 15540, 5432, 15549, "pg18_birep_nodes")},
	"pg19-streaming": {t: "ssl/pg19-streaming", n: nd(5432, "pg19_standalone:STANDALONE:15631", "pg19_stream_primary:PRIMARY:15634", "pg19_stream_standby:SECONDARY:15635"), p: haPx("haproxy_pg19_streaming", 15630, 5432, 15632, 5433, 15639, 8404, "/stats", "pg19_stream_rw", "pg19_stream_ro", false)},
	"pg19-logical":   {t: "ssl/pg19-logical", n: nd(5432, "pg19_logical_pub:PUBLISHER:15636", "pg19_logical_sub:SUBSCRIBER:15637"), p: pgPx("haproxy_pg19_logical", 15633, 5432, 15638, "pg19_logical_nodes")},
	"pg19-birep":     {t: "ssl/pg19-birep", n: nd(5432, "pg19_birep_node1:NODE:15641", "pg19_birep_node2:NODE:15642"), p: pgPx("haproxy_pg19_birep", 15640, 5432, 15649, "pg19_birep_nodes")},
	"pgedge":         {t: "ssl/pgedge", n: nd(5432, "pgedge_node1:NODE:15451", "pgedge_node2:NODE:15452", "pgedge_node3:NODE:15453"), p: pgPx("haproxy_pgedge", 15450, 5432, 15459, "pgedge_nodes")},
	"bucardo":        {t: "ssl/bucardo", n: nd(5432, "bucardo_node1:NODE:15461", "bucardo_node2:NODE:15462"), p: pgPx("haproxy_bucardo", 15460, 5432, 15469, "bucardo_nodes"), b: true},
	"citus":          {t: "ssl/citus", n: nd(5432, "citus_coord:COORDINATOR:15490", "citus_worker1:WORKER:15491", "citus_worker2:WORKER:15492"), p: pgPx("haproxy_citus", 15495, 5432, 15499, "citus_coord")},
	"cockroach":      {t: "ssl/cockroach", n: nd(26257, "crdb_node1:NODE:15481", "crdb_node2:NODE:15482", "crdb_node3:NODE:15483"), p: pgPx("haproxy_cockroach", 15480, 26257, 15489, "cockroach_nodes")},
	"yugabyte":       {t: "ssl/yugabyte", n: nd(5433, "yb_node1:NODE:15471", "yb_node2:NODE:15472", "yb_node3:NODE:15473"), p: pgPx("haproxy_yugabyte", 15470, 5433, 15479, "yugabyte_nodes")},
	"yt-cluster":     {t: "ssl/yt-cluster", n: nd(5432, "yt1:NODE:5491", "yt2:NODE:5492", "yt3:NODE:5493"), p: pgPx("haproxy_yt_cluster", 5490, 5432, 5499, "yt_cluster_nodes")},
}

func eEnv(id, eng, ver, eol, repl, desc string) Environment {
	return Environment{ID: id, Category: CategoryStandalone, Engine: eng, Version: ver, Description: desc, Status: StatusEOL, EOLDate: eol, Replacement: repl}
}

var baseEnvs = []Environment{
	sEnv("mysql97", "mysql", "9.7"),
	sEnv("mysql84", "mysql", "8.4"),
	sEnv("mariadb123", "mariadb", "12.3"),
	sEnv("mariadb118", "mariadb", "11.8"),
	sEnv("mariadb114", "mariadb", "11.4"),
	sEnv("mariadb1011", "mariadb", "10.11"),
	sEnv("percona84", "percona", "8.4"),
	sEnv("postgres19", "postgres", "19"),
	sEnv("postgres18", "postgres", "18"),
	sEnv("postgres17", "postgres", "17"),
	sEnv("postgres16", "postgres", "16"),
	sEnv("postgres15", "postgres", "15"),

	cEnv("galera", "mariadb", "11.8", "", "galera_01", "", "MariaDB 3-node Galera cluster + HAProxy", 3307, mCerts),
	cEnv("repli", "mariadb", "11.8", "", "mariadb_01", "setup_repli.sh", "MariaDB 3-node GTID replication", 3406, mCerts),
	cEnv("innodb", "mysql", "8.4", "docker-compose-innodb-cluster.yml", "mysql_node1", "conf/innodb-cluster/setup_cluster.sh", "MySQL 8.4 InnoDB Cluster + HAProxy", 6446, iCerts),
	withSetup(cEnv("innodb97", "mysql", "9.7", "docker-compose-innodb97-cluster.yml", "mysql97_node1", "conf/innodb-cluster/setup_cluster.sh", "MySQL 9.7 InnoDB Cluster + HAProxy", 6946, i97Cert), []string{"mysql97_node1", "mysql97_node2", "mysql97_node3"}, []string{"INNODB_NODES=mysql97_node1 mysql97_node2 mysql97_node3", "INNODB_PRIMARY=mysql97_node1"}),
	pgC("patroni", "19", "node1", "", "PG 19 Patroni HA + etcd + HAProxy", 5000, paCerts),
	pgC("pgpool", "19", "pgpool", "pgpool/setup_replication.sh", "PG 19 HA + PgPool-II", 9999, ppCerts),
	cEnv("mongo", "mongodb", "7.0", "docker-compose-mongo-rs.yml", "mongo1", "conf/mongo-rs/setup_rs.sh", "MongoDB 7 ReplicaSet + HAProxy", 27100, mgCerts),
	withSetup(cEnv("mongo8", "mongodb", "8.0", "docker-compose-mongo8-rs.yml", "mongo8_n1", "conf/mongo-rs/setup_rs.sh", "MongoDB 8 ReplicaSet + HAProxy", 27200, mg8Cert), []string{"mongo8_n1", "mongo8_n2", "mongo8_n3"}, []string{"MONGO_NODES=mongo8_n1 mongo8_n2 mongo8_n3"}),
	pgLab("pg17-baseline", "17", "pg17_standalone", "", "PG 17 baseline standalone + sync standby", 15431, pgCerts("ssl/pg17-baseline")),
	pgLab("pg-streaming", "17", "pg_stream_primary", "pg_streaming/setup_pg_streaming.sh", "PG 17 physical streaming", 15434, pgCerts("ssl/pg-streaming")),
	pgLab("pg-logical", "17", "pg_logical_pub", "pg_logical/setup_pg_logical.sh", "PG 17 uni-directional logical", 15436, pgCerts("ssl/pg-logical")),
	pgLab("pg-birep", "17", "pg_birep_node1", "pg_birep/setup_birep.sh", "PG 17 bidirectional + HAProxy", 15440, pgCerts("ssl/pg-birep")),
	pgLab("pg18-streaming", "18.6", "pg18_stream_primary", "pg18_streaming/setup_pg18_streaming.sh", "PG 18.6 physical streaming (AIO)", 15534, pgCerts("ssl/pg18-streaming")),
	pgLab("pg18-logical", "18.6", "pg18_logical_pub", "pg18_logical/setup_pg18_logical.sh", "PG 18.6 uni-directional logical", 15536, pgCerts("ssl/pg18-logical")),
	pgLab("pg18-birep", "18.6", "pg18_birep_node1", "pg18_birep/setup_pg18_birep.sh", "PG 18.6 bidirectional (uuidv7)", 15540, pgCerts("ssl/pg18-birep")),
	pgLab("pg19-streaming", "19", "pg19_stream_primary", "pg19_streaming/setup_pg19_streaming.sh", "PG 19 physical streaming (AIO)", 15634, pgCerts("ssl/pg19-streaming")),
	pgLab("pg19-logical", "19", "pg19_logical_pub", "pg19_logical/setup_pg19_logical.sh", "PG 19 uni-directional logical", 15636, pgCerts("ssl/pg19-logical")),
	pgLab("pg19-birep", "19", "pg19_birep_node1", "pg19_birep/setup_pg19_birep.sh", "PG 19 bidirectional (uuidv7)", 15640, pgCerts("ssl/pg19-birep")),
	pgLab("pgedge", "19", "pgedge_node1", "pgedge/setup_pgedge.sh", "PG 19 pgEdge Spock 5 mesh", 15450, pgCerts("ssl/pgedge")),
	pgLab("bucardo", "18", "bucardo_node1", "bucardo/setup_bucardo.sh", "PG 18 Bucardo 5 multi-master", 15461, pgCerts("ssl/bucardo")),
	pgLab("citus", "19", "citus_coord", "citus/setup_citus.sh", "Citus 15.0 distributed PG 19", 15490, pgCerts("ssl/citus")),
	cEnv("cockroach", "cockroachdb", "26.4", "", "crdb_node1", "cockroach/setup_cockroach.sh", "CockroachDB v26.4 3-node Raft", 15481, crCerts),
	cEnv("yugabyte", "yugabytedb", "2026.1.3.3", "", "yb_node1", "yugabyte/setup_yugabyte.sh", "YugabyteDB 2026.1.3.3 3-node Raft", 15471, ybCerts),
	pgLab("yt-cluster", "18.7", "yt1", "yt_cluster/setup_yt_cluster.sh", "YT Cluster 1.21.23 (PG 18.7) active-active", 5491, pgCerts("ssl/yt-cluster")),

	eEnv("mysql57", "mysql", "5.7", "2023-10-31", "mysql84, mysql97", "MySQL 5.7 (EOL)"),
	eEnv("mysql80", "mysql", "8.0", "2026-04-30", "mysql84, mysql97", "MySQL 8.0 (EOL)"),
	eEnv("mysql96", "mysql", "9.6", "2026-04-21", "mysql97", "MySQL 9.6 (EOL)"),
	eEnv("mariadb106", "mariadb", "10.6", "2026-07-06", "mariadb1011, mariadb114, mariadb118, mariadb123", "MariaDB 10.6 (EOL)"),
	eEnv("percona80", "percona", "8.0", "2026-04-30", "percona84", "Percona 8.0 (EOL)"),
}

// NewCatalog builds a Catalog with all standalone, cluster (including yt-cluster and pg17-baseline), and EOL environments.
func NewCatalog(_ bool) *Catalog {
	envs := make([]Environment, 0, len(baseEnvs))
	for _, e := range baseEnvs {
		if m, ok := clusterMeta[e.ID]; ok {
			e.TLSDir, e.Nodes, e.Proxies, e.ComposeBuild = m.t, m.n, m.p, m.b
		}
		envs = append(envs, cloneEnv(e))
	}
	return &Catalog{envs: envs}
}

// DefaultCatalog builds the full repository catalog unconditionally.
func DefaultCatalog() *Catalog { return NewCatalog(true) }

func cloneEnv(e Environment) Environment {
	e.ComposeFiles = slices.Clone(e.ComposeFiles)
	e.SetupArgs = slices.Clone(e.SetupArgs)
	e.SetupEnv = slices.Clone(e.SetupEnv)
	e.RequiredCerts = slices.Clone(e.RequiredCerts)
	e.Nodes = slices.Clone(e.Nodes)
	e.Proxies = slices.Clone(e.Proxies)
	return e
}

func normEngine(s string) string {
	k := strings.ToLower(strings.TrimSpace(s))
	if v, ok := aliases[k]; ok {
		return v
	}
	return k
}

// All returns defensive copies of all catalog entries.
func (c *Catalog) All() []Environment { return c.Filter("", "", true, true) }

// Filter returns entries matching optional category, engine, and status flags.
func (c *Catalog) Filter(category, engine string, includeActive, includeEOL bool) []Environment {
	cat, eng := strings.TrimSpace(category), normEngine(engine)
	out := make([]Environment, 0, len(c.envs))
	for _, e := range c.envs {
		if (cat != "" && !strings.EqualFold(e.Category, cat)) || (eng != "" && normEngine(e.Engine) != eng) ||
			(e.Status == StatusActive && !includeActive) || (e.Status == StatusEOL && !includeEOL) {
			continue
		}
		out = append(out, cloneEnv(e))
	}
	return out
}

// Lookup finds an environment by case-insensitive ID.
func (c *Catalog) Lookup(id string) (Environment, bool) {
	target := strings.ToLower(strings.TrimSpace(id))
	for _, e := range c.envs {
		if e.ID == target {
			return cloneEnv(e), true
		}
	}
	return Environment{}, false
}

// Filter queries DefaultCatalog() with optional category, engine, and status flags.
func Filter(category, engine string, includeActive, includeEOL bool) []Environment {
	return DefaultCatalog().Filter(category, engine, includeActive, includeEOL)
}

// Lookup finds an environment by ID in DefaultCatalog().
func Lookup(id string) (Environment, bool) { return DefaultCatalog().Lookup(id) }

// TLSDirs returns active environment TLS directories in catalog order.
func (c *Catalog) TLSDirs() []string {
	seen, dirs := map[string]bool{}, []string(nil)
	for _, e := range c.envs {
		if e.Status == StatusActive && e.TLSDir != "" && !seen[e.TLSDir] {
			seen[e.TLSDir], dirs = true, append(dirs, e.TLSDir)
		}
	}
	return dirs
}

// TLSDirs returns active environment TLS directories from DefaultCatalog().
func TLSDirs() []string { return DefaultCatalog().TLSDirs() }

// PrimaryProxy returns the primary HAProxy proxy for env, or the first configured proxy.
func PrimaryProxy(env Environment) (ProxySpec, bool) {
	for _, px := range env.Proxies {
		if px.Type == "haproxy" {
			return px, true
		}
	}
	if len(env.Proxies) > 0 {
		return env.Proxies[0], true
	}
	return ProxySpec{}, false
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// RenderTable formats environments as an aligned text table.
func RenderTable(envs []Environment) string {
	if len(envs) == 0 {
		return "No environments matched.\n"
	}
	eol := slices.ContainsFunc(envs, func(e Environment) bool { return e.Status == StatusEOL })
	var buf bytes.Buffer
	w := tabwriter.NewWriter(&buf, 0, 4, 2, ' ', 0)
	hdr := "ID\tCATEGORY\tENGINE\tVERSION\tSTATUS\tPORT\tDESCRIPTION"
	if eol {
		hdr = "ID\tCATEGORY\tENGINE\tVERSION\tSTATUS\tPORT\tEOL\tREPLACEMENT\tDESCRIPTION"
	}
	fmt.Fprintln(w, hdr)
	for _, e := range envs {
		port := "-"
		if e.DefaultPort > 0 {
			port = fmt.Sprintf("%d", e.DefaultPort)
		}
		row := []string{e.ID, e.Category, e.Engine, e.Version, e.Status, port}
		if eol {
			row = append(row, orDash(e.EOLDate), orDash(e.Replacement))
		}
		fmt.Fprintln(w, strings.Join(append(row, e.Description), "\t"))
	}
	_ = w.Flush()
	return buf.String()
}

// RenderJSON encodes environments as indented JSON, returning "[]" when empty.
func RenderJSON(envs []Environment) (string, error) {
	if envs == nil {
		envs = []Environment{}
	}
	b, err := json.MarshalIndent(envs, "", "  ")
	return string(b), err
}
