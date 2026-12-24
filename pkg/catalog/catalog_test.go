package catalog

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestCatalog_EntriesAndEOL(t *testing.T) {
	c := DefaultCatalog()
	if len(c.All()) != 41 || len(NewCatalog(false).All()) != 41 {
		t.Fatalf("counts: %d", len(c.All()))
	}
	if yt, ok := c.Lookup("yt-cluster"); !ok || yt.DefaultPort != 5491 {
		t.Fatalf("yt-cluster: %v %+v", ok, yt)
	}
	if pb, ok := c.Lookup("pg17-baseline"); !ok || pb.Container != "pg17_standalone" || pb.DefaultPort != 15431 || pb.ComposeFiles[0] != "docker-compose-pg17-baseline.yml" {
		t.Fatalf("pg17-baseline: %v %+v", ok, pb)
	}
	if len(c.Filter(CategoryStandalone, "", true, false)) != 12 || len(c.Filter(CategoryCluster, "", true, false)) != 24 || len(c.Filter("", "", false, true)) != 5 {
		t.Fatal("counts mismatch")
	}
	for _, id := range strings.Fields("mysql97 mysql84 mariadb123 mariadb118 mariadb114 mariadb1011 percona84 postgres19 postgres18 postgres17 postgres16 postgres15") {
		if e, ok := c.Lookup(id); !ok || e.Profile != id || e.ComposeFiles[0] != "docker-compose.yml" || e.Container == "" || e.DefaultPort <= 0 {
			t.Fatalf("standalone %s", id)
		}
	}
	for _, id := range strings.Fields("galera repli innodb innodb97 patroni pgpool mongo mongo8 pg17-baseline pg-streaming pg-logical pg-birep pg18-streaming pg18-logical pg18-birep pg19-streaming pg19-logical pg19-birep pgedge bucardo citus cockroach yugabyte yt-cluster") {
		if e, ok := c.Lookup(id); !ok || len(e.ComposeFiles) == 0 || e.Container == "" || e.DefaultPort <= 0 {
			t.Fatalf("cluster %s", id)
		}
	}
	if r, ok := c.Lookup("repli"); !ok || r.Container != "mariadb_01" {
		t.Fatalf("repli: %v %+v", ok, r)
	}
	if crdb, _ := c.Lookup("cockroach"); !strings.Contains(crdb.Description, "v26.4") {
		t.Fatal(crdb.Description)
	}
	for id, exp := range map[string][2]string{
		"mysql57": {"2023-10-31", "mysql84, mysql97"}, "mysql80": {"2026-04-30", "mysql84, mysql97"},
		"mysql96": {"2026-04-21", "mysql97"}, "mariadb106": {"2026-07-06", "mariadb1011, mariadb114, mariadb118, mariadb123"},
		"percona80": {"2026-04-30", "percona84"},
	} {
		if e, ok := c.Lookup(id); !ok || e.Status != StatusEOL || e.EOLDate != exp[0] || e.Replacement != exp[1] {
			t.Fatalf("EOL %s: %+v", id, e)
		}
	}
}

func TestDefaultCatalog_FilterLookupRender(t *testing.T) {
	wd, _ := os.Getwd()
	defer func() { _ = os.Chdir(wd) }()
	_ = os.Chdir(t.TempDir())
	for _, id := range []string{"yt-cluster", "pg17-baseline"} {
		if _, ok := Lookup(id); !ok {
			t.Fatalf("%s must be unconditionally active", id)
		}
	}
	c := DefaultCatalog()
	for _, tc := range []struct {
		cat, eng string
		act, eol bool
		want     int
	}{
		{"", "postgresql", true, false, 21}, {CategoryStandalone, "pg", true, false, 5},
		{CategoryCluster, "mongo", true, false, 2}, {"", "mysql", true, true, 7}, {"", "", false, false, 0},
	} {
		if got := len(c.Filter(tc.cat, tc.eng, tc.act, tc.eol)); got != tc.want {
			t.Fatalf("%+v got %d", tc, got)
		}
	}
	if got := Filter(CategoryCluster, "cockroach", true, false); len(got) != 1 || got[0].ID != "cockroach" {
		t.Fatal(got)
	}
	e, ok := c.Lookup(" GALERA ")
	if !ok || e.ID != "galera" {
		t.Fatal(ok, e)
	}
	e.ComposeFiles[0] = "x.yml"
	if again, _ := c.Lookup("galera"); again.ComposeFiles[0] != "docker-compose-galera.yml" {
		t.Fatal("mutated")
	}
	m8, ok := c.Lookup("mongo8")
	wantArgs, wantEnv := []string{"mongo8_n1", "mongo8_n2", "mongo8_n3"}, []string{"MONGO_NODES=mongo8_n1 mongo8_n2 mongo8_n3"}
	if !ok || !slices.Equal(m8.SetupArgs, wantArgs) || !slices.Equal(m8.SetupEnv, wantEnv) {
		t.Fatalf("mongo8 setup: %+v", m8)
	}
	m8.SetupArgs[0], m8.SetupEnv[0] = "x", "y"
	if m8Again, _ := c.Lookup("mongo8"); !slices.Equal(m8Again.SetupArgs, wantArgs) || !slices.Equal(m8Again.SetupEnv, wantEnv) {
		t.Fatal("mongo8 setup mutated")
	}
	i97, ok := c.Lookup("innodb97")
	wantI97Args := []string{"mysql97_node1", "mysql97_node2", "mysql97_node3"}
	wantI97Env := []string{"INNODB_NODES=mysql97_node1 mysql97_node2 mysql97_node3", "INNODB_PRIMARY=mysql97_node1"}
	if !ok || i97.Version != "9.7" || i97.DefaultPort != 6946 || !slices.Equal(i97.SetupArgs, wantI97Args) || !slices.Equal(i97.SetupEnv, wantI97Env) {
		t.Fatalf("innodb97 setup: %+v", i97)
	}
	for _, id := range strings.Fields("pg17-baseline pg-streaming pg-logical pg-birep pg18-streaming pg18-logical pg18-birep pg19-streaming pg19-logical pg19-birep pgedge bucardo citus yt-cluster") {
		if e, ok := c.Lookup(id); !ok || e.DefaultDB != "labdb" {
			t.Fatalf("%s DefaultDB=%q", id, e.DefaultDB)
		}
	}
	for _, id := range strings.Fields("postgres15 postgres16 postgres17 postgres18 postgres19 patroni pgpool") {
		if e, ok := c.Lookup(id); !ok || e.DefaultDB != "" {
			t.Fatalf("%s DefaultDB=%q want empty", id, e.DefaultDB)
		}
	}
	if _, ok := Lookup("unknown"); ok {
		t.Fatal("expected false")
	}
	if out := RenderTable(c.Filter(CategoryStandalone, "percona", true, false)); !strings.Contains(out, "percona84") || strings.Contains(out, "REPLACEMENT") {
		t.Fatal(out)
	}
	if eol := RenderTable(c.Filter("", "", false, true)); !strings.Contains(eol, "REPLACEMENT") || !strings.Contains(eol, "2023-10-31") {
		t.Fatal(eol)
	}
	if !strings.Contains(RenderTable(nil), "No environments matched.") {
		t.Fatal("empty")
	}
	if js, err := RenderJSON(nil); err != nil || strings.TrimSpace(js) != "[]" {
		t.Fatal(js, err)
	}
	js, err := RenderJSON(c.Filter("", "yugabyte", true, false))
	var out []Environment
	if err != nil || json.Unmarshal([]byte(js), &out) != nil || len(out) != 1 || out[0].ID != "yugabyte" {
		t.Fatal(err, out)
	}
}

func TestCatalog_ClusterComposeAndCerts(t *testing.T) {
	c := DefaultCatalog()
	wantCerts := map[string][]string{
		"galera":   {"ssl/ca-cert.pem", "ssl/server-cert.pem", "ssl/client-cert.pem"},
		"repli":    {"ssl/ca-cert.pem", "ssl/server-cert.pem", "ssl/client-cert.pem"},
		"innodb":   {"ssl/innodb/ca-cert.pem", "ssl/innodb/server-cert.pem"},
		"innodb97": {"ssl/innodb97/ca-cert.pem", "ssl/innodb97/server-cert.pem"},
		"patroni":  {"ssl/patroni/ca.crt", "ssl/patroni/postgresql-server.crt"},
		"pgpool":   {"ssl/pgpool/ca-cert.pem", "ssl/pgpool/server.crt"},
		"mongo":    {"ssl/mongo/ca.pem", "ssl/mongo/mongodb.pem"},
		"mongo8":        {"ssl/mongo8/ca.pem", "ssl/mongo8/mongodb.pem"},
		"pg17-baseline": {"ssl/pg17-baseline/ca-cert.pem", "ssl/pg17-baseline/server.crt"},
		"pg-streaming":  {"ssl/pg-streaming/ca-cert.pem", "ssl/pg-streaming/server.crt"},
		"pg-logical":    {"ssl/pg-logical/ca-cert.pem", "ssl/pg-logical/server.crt"},
		"pg-birep":       {"ssl/pg-birep/ca-cert.pem", "ssl/pg-birep/server.crt"},
		"pg18-streaming": {"ssl/pg18-streaming/ca-cert.pem", "ssl/pg18-streaming/server.crt"},
		"pg18-logical":   {"ssl/pg18-logical/ca-cert.pem", "ssl/pg18-logical/server.crt"},
		"pg18-birep":     {"ssl/pg18-birep/ca-cert.pem", "ssl/pg18-birep/server.crt"},
		"pg19-streaming": {"ssl/pg19-streaming/ca-cert.pem", "ssl/pg19-streaming/server.crt"},
		"pg19-logical":   {"ssl/pg19-logical/ca-cert.pem", "ssl/pg19-logical/server.crt"},
		"pg19-birep":     {"ssl/pg19-birep/ca-cert.pem", "ssl/pg19-birep/server.crt"},
		"bucardo":        {"ssl/bucardo/ca-cert.pem", "ssl/bucardo/server.crt"},
		"pgedge":         {"ssl/pgedge/ca-cert.pem", "ssl/pgedge/server.crt"},
		"citus":          {"ssl/citus/ca-cert.pem", "ssl/citus/server.crt"},
		"cockroach":      {"ssl/cockroach/ca.crt", "ssl/cockroach/node.crt", "ssl/cockroach/client.root.crt"},
		"yugabyte":       {"ssl/yugabyte/ca.crt", "ssl/yugabyte/node.yb-node1.crt", "ssl/yugabyte/node.yb-node2.crt", "ssl/yugabyte/node.yb-node3.crt"},
		"yt-cluster":     {"ssl/yt-cluster/ca-cert.pem", "ssl/yt-cluster/server.crt"},
	}
	for id, want := range wantCerts {
		e, ok := c.Lookup(id)
		if !ok || !slices.Equal(e.RequiredCerts, want) {
			t.Fatalf("%s RequiredCerts=%v want %v", id, e.RequiredCerts, want)
		}
		e.RequiredCerts[0] = "mutated"
		if again, _ := c.Lookup(id); !slices.Equal(again.RequiredCerts, want) {
			t.Fatalf("%s RequiredCerts mutated in catalog", id)
		}
	}
	for _, e := range c.Filter(CategoryCluster, "", true, false) {
		if len(e.ComposeFiles) == 0 || e.ComposeFiles[0] == "" {
			t.Fatalf("cluster %s missing ComposeFiles", e.ID)
		}
		if _, hasTLS := wantCerts[e.ID]; !hasTLS && len(e.RequiredCerts) != 0 {
			t.Fatalf("cluster %s unexpected RequiredCerts: %v", e.ID, e.RequiredCerts)
		}
	}
}

func TestCatalog_MetadataAndHelpers(t *testing.T) {
	c, want := DefaultCatalog(), []string{"ssl", "ssl/postgres", "ssl/innodb", "ssl/innodb97", "ssl/patroni", "ssl/pgpool", "ssl/mongo", "ssl/mongo8", "ssl/pg17-baseline", "ssl/pg-streaming", "ssl/pg-logical", "ssl/pg-birep", "ssl/pg18-streaming", "ssl/pg18-logical", "ssl/pg18-birep", "ssl/pg19-streaming", "ssl/pg19-logical", "ssl/pg19-birep", "ssl/pgedge", "ssl/bucardo", "ssl/citus", "ssl/cockroach", "ssl/yugabyte", "ssl/yt-cluster"}
	if got := c.TLSDirs(); !slices.Equal(got, want) || !slices.Equal(TLSDirs(), want) {
		t.Fatalf("TLSDirs=%v", got)
	}
	if e, _ := c.Lookup("mysql84"); len(e.Nodes) != 1 || e.Nodes[0].Role != "STANDALONE" {
		t.Fatalf("standalone: %+v", e)
	} else if px, ok := PrimaryProxy(e); !ok || px.Type != "traefik" {
		t.Fatalf("px: %+v", px)
	}
	for id, rw := range map[string]int{"galera": 3307, "repli": 3406, "innodb": 6446, "innodb97": 6946, "patroni": 5000, "pgpool": 5100, "mongo": 27100, "mongo8": 27200} {
		e, _ := c.Lookup(id)
		px, ok := PrimaryProxy(e)
		if len(e.Nodes) != 3 || !ok || px.Type != "haproxy" || px.RWPort != rw || px.RWBackend == "" || px.TLS != (id == "patroni") {
			t.Fatalf("%s: %+v", id, px)
		}
		e.Nodes[0].ID, e.Proxies[0].Container = "x", "x"
		if a, _ := c.Lookup(id); a.Nodes[0].ID == "x" || a.Proxies[0].Container == "x" {
			t.Fatalf("%s mutated", id)
		}
	}
	if _, ok := PrimaryProxy(Environment{}); ok {
		t.Fatal("empty")
	}
	if fb, ok := PrimaryProxy(Environment{Proxies: []ProxySpec{{Container: "pgpool", Type: "pgpool"}}}); !ok || fb.Container != "pgpool" {
		t.Fatalf("fb: %+v", fb)
	} else if b, _ := c.Lookup("bucardo"); !b.ComposeBuild {
		t.Fatal("bucardo")
	} else if pp, _ := c.Lookup("pgpool"); pp.Version != "19" || !pp.ComposeBuild {
		t.Fatalf("pgpool: %+v", pp)
	}
	for _, e := range c.Filter("", "", true, false) {
		if len(e.Nodes) == 0 {
			t.Fatalf("%s missing Nodes", e.ID)
		}
	}
	for id, w := range map[string]struct {
		rw, st int
		be     string
	}{
		"pg-birep": {15440, 15449, "pg_birep_nodes"}, "pg18-birep": {15540, 15549, "pg18_birep_nodes"}, "pg19-birep": {15640, 15649, "pg19_birep_nodes"},
		"pgedge": {15450, 15459, "pgedge_nodes"}, "cockroach": {15480, 15489, "cockroach_nodes"},
		"yugabyte": {15470, 15479, "yugabyte_nodes"},
	} {
		e, _ := c.Lookup(id)
		if px, ok := PrimaryProxy(e); !ok || px.RWPort != w.rw || px.StatsPort != w.st || px.RWBackend != w.be || px.StatsURI != "/stats" {
			t.Fatalf("%s proxy: %+v", id, px)
		}
	}
	for _, id := range strings.Fields("pg17-baseline pg-streaming pg-logical pg18-streaming pg18-logical pg19-streaming pg19-logical bucardo citus yt-cluster") {
		e, _ := c.Lookup(id)
		px, ok := PrimaryProxy(e)
		raw, err := os.ReadFile("../../conf/haproxy/" + strings.ReplaceAll(id, "-", "_") + ".cfg")
		hasBE := func(b string) bool { return strings.Contains(string(raw), "listen "+b) || strings.Contains(string(raw), "backend "+b) }
		if !ok || err != nil || px.RWPort <= 0 || px.StatsPort <= 0 || px.RWBackend == "" || px.StatsURI != "/stats" || !hasBE(px.RWBackend) || (px.ROBackend != "" && !hasBE(px.ROBackend)) {
			t.Fatalf("%s: %+v %v", id, px, err)
		}
	}
}
