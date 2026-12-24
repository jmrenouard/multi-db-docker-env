package topology

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
	"github.com/jmrenouard/multi-db-docker-env/pkg/docker"
	"github.com/jmrenouard/multi-db-docker-env/pkg/pki"
)

func withTempDir(t *testing.T) {
	t.Helper()
	wd, _ := os.Getwd()
	_ = os.Chdir(t.TempDir())
	t.Cleanup(func() { _ = os.Chdir(wd) })
}

func TestRegistry_Default(t *testing.T) {
	r := DefaultRegistry()
	expected := []string{"bucardo", "citus", "cockroach", "galera", "innodb", "innodb97", "mongo", "mongo8", "patroni", "pg-birep", "pg-logical", "pg-streaming", "pg17-baseline", "pg18-birep", "pg18-logical", "pg18-streaming", "pg19-birep", "pg19-logical", "pg19-streaming", "pgedge", "pgpool", "repli", "standalone", "yt-cluster", "yugabyte"}
	list := r.List()
	if len(list) != len(expected) {
		t.Fatalf("expected %d, got %d", len(expected), len(list))
	}
	for i, name := range expected {
		if list[i].Name() != name {
			t.Errorf("expected %s, got %s", name, list[i].Name())
		}
		topo, err := r.Get(name)
		if err != nil || len(topo.ComposeFiles()) == 0 || topo.Description() == "" {
			t.Fatalf("invalid %s", name)
		}
	}
	if crdb, _ := r.Get("cockroach"); !strings.Contains(crdb.Description(), "v26.4") {
		t.Fatalf("stale cockroach: %s", crdb.Description())
	}
	if _, err := r.Get("none"); err == nil {
		t.Fatal("expected err")
	}
	withTempDir(t)
	if r2 := DefaultRegistry(); len(r2.List()) != 25 {
		t.Fatalf("expected 25 unconditionally, got %d", len(r2.List()))
	}
}

func TestStandaloneTopology_UpProfileAndDown(t *testing.T) {
	withTempDir(t)
	ctx := context.Background()
	mock := &docker.MockCommandRunner{}
	client := docker.NewClientWithRunner(mock)
	s := NewStandaloneTopology()

	if err := s.Up(ctx, client); err != nil {
		t.Fatalf("Up: %v", err)
	}
	if !filesExist("ssl/ca-cert.pem", "ssl/server-cert.pem") {
		t.Fatal("expected standalone mariadb TLS certs")
	}
	if got := strings.Join(mock.Calls[0], " "); !strings.Contains(got, "--profile traefik --profile mariadb114") {
		t.Fatalf("expected default mariadb114 profile, got %s", got)
	}
	if err := s.UpProfile(ctx, client, "postgres18"); err != nil {
		t.Fatalf("UpProfile postgres18: %v", err)
	}
	if !filesExist("ssl/postgres/ca-cert.pem", "ssl/postgres/server.crt") {
		t.Fatal("expected standalone postgres TLS certs")
	}
	if got := strings.Join(mock.Calls[1], " "); !strings.Contains(got, "--profile traefik --profile postgres18") {
		t.Fatalf("expected postgres18 profile, got %s", got)
	}
	if err := s.UpProfile(ctx, client, "standalone"); err != nil {
		t.Fatalf("UpProfile standalone: %v", err)
	}
	if got := strings.Join(mock.Calls[2], " "); !strings.Contains(got, "--profile traefik --profile mariadb114") {
		t.Fatalf("expected fallback mariadb114 profile, got %s", got)
	}
	if err := s.Down(ctx, client); err != nil {
		t.Fatalf("Down: %v", err)
	}
	if got := strings.Join(mock.Calls[3], " "); !strings.Contains(got, "--profile * down -v") {
		t.Fatalf("expected --profile * down, got %s", got)
	}
}

func TestGaleraAndRepli_BuildAndReadiness(t *testing.T) {
	withTempDir(t)
	origPoll := defaultPollInterval
	defaultPollInterval = time.Millisecond
	defer func() { defaultPollInterval = origPoll }()

	ctx := context.Background()
	var imagePresent bool
	mock := &docker.MockCommandRunner{
		Custom: func(_ context.Context, name string, args ...string) ([]byte, []byte, int, error) {
			joined := strings.Join(append([]string{name}, args...), " ")
			if strings.Contains(joined, "image inspect mariadb_ssh:004") {
				if imagePresent {
					return []byte("[]"), nil, 0, nil
				}
				return nil, []byte("Error response from daemon: No such image: mariadb_ssh:004"), 1, errors.New("missing")
			}
			if strings.Contains(joined, "wsrep_local_state_comment") {
				return []byte("wsrep_local_state_comment\tSynced\n"), nil, 0, nil
			}
			if strings.Contains(joined, "SELECT 1") {
				return []byte("1\n"), nil, 0, nil
			}
			return []byte("g1\n"), nil, 0, nil
		},
	}
	client := docker.NewClientWithRunner(mock)
	galera := NewGaleraTopology()
	if err := galera.Up(ctx, client); err != nil {
		t.Fatalf("Galera Up: %v", err)
	}
	if !filesExist("ssl/ca-cert.pem", "ssl/server-cert.pem", "ssl/client-cert.pem") {
		t.Fatal("expected galera certs auto-generated")
	}
	// Overwrite with stale cert missing haproxy_galera and confirm EnsureCerts regenerates it.
	eng := pki.NewPKIEngine("ssl")
	ca, _ := eng.GenerateCA(pki.CertSpec{Name: "MariaDB"})
	staleSrv, _ := eng.GenerateSignedCert(pki.CertSpec{Name: "MariaDB-Server", DNSNames: []string{"localhost"}}, ca)
	cli, _ := eng.GenerateSignedCert(pki.CertSpec{Name: "MariaDB-Client", IsClient: true}, ca)
	_ = eng.SaveKeyPair("ssl", "ca-cert.pem", "ca-key.pem", ca, 0600)
	_ = eng.SaveKeyPair("ssl", "server-cert.pem", "server-key.pem", staleSrv, 0600)
	_ = eng.SaveKeyPair("ssl", "client-cert.pem", "client-key.pem", cli, 0600)
	if ok, _ := eng.VerifyTopologyCerts("galera"); ok {
		t.Fatal("expected stale cert missing SANs to fail VerifyTopologyCerts")
	}
	if err := galera.EnsureCerts(ctx, client); err != nil {
		t.Fatalf("EnsureCerts stale regen: %v", err)
	}
	if ok, err := eng.VerifyTopologyCerts("galera"); !ok || err != nil {
		t.Fatalf("expected EnsureCerts to regenerate valid certs, got ok=%v err=%v", ok, err)
	}
	joinCalls := func() string {
		var lines []string
		for _, c := range mock.Calls {
			lines = append(lines, strings.Join(c, " "))
		}
		return strings.Join(lines, "\n")
	}
	joined := joinCalls()
	if strings.Contains(joined, "--env") || strings.Contains(joined, "MARIADB_GALERA_BOOTSTRAP=1") {
		t.Fatal(joined)
	}
	for _, want := range []string{"docker build -t mariadb_ssh:004 .", "up -d galera_01", "up -d galera_02", "up -d galera_03", "up -d --no-deps haproxy_galera"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %q in calls:\n%s", want, joined)
		}
	}
	if len(mock.EnvCalls) == 0 || !strings.Contains(strings.Join(mock.EnvCalls[0], ","), "MARIADB_GALERA_BOOTSTRAP=1") {
		t.Fatal(mock.EnvCalls)
	}

	imagePresent = true
	t.Setenv("DB_ROOT_PASSWORD", "ci-secret")
	if err := galera.Up(ctx, client); err != nil {
		t.Fatalf("Galera Up with DB_ROOT_PASSWORD set: %v", err)
	}
	mock.Calls = nil
	repli := NewRepliTopology()
	if err := repli.Up(ctx, client); err != nil {
		t.Fatalf("Repli Up: %v", err)
	}
	if repliCalls := joinCalls(); strings.Contains(repliCalls, "docker build") || !strings.Contains(repliCalls, "docker exec -e MYSQL_PWD=ci-secret g1 mariadb") {
		t.Fatalf("unexpected repli calls:\n%s", repliCalls)
	}
	if last := strings.Join(mock.Calls[len(mock.Calls)-1], " "); !strings.Contains(last, "bash scripts/setup_repli.sh") {
		t.Fatalf("expected setup_repli.sh last, got %s", last)
	}
	if err := galera.Down(ctx, client); err != nil {
		t.Fatalf("Down: %v", err)
	}

	plainMock := &docker.MockCommandRunner{Output: []byte("g1\n")}
	plainClient := docker.NewClientWithRunner(plainMock)
	st, err := galera.Status(ctx, plainClient)
	if err != nil || !st.Running || len(st.Services) != 1 || galera.Verify(ctx, plainClient) != nil {
		t.Fatalf("status running: %+v %v", st, err)
	}
	plainMock.Output = []byte("")
	st, err = galera.Status(ctx, plainClient)
	if err != nil || st.Running || galera.Verify(ctx, plainClient) == nil {
		t.Fatalf("status stopped: %+v %v", st, err)
	}
	plainMock.Err, plainMock.ExitCode = errors.New("err"), 1
	if _, err := galera.Status(ctx, plainClient); err == nil {
		t.Fatal("expected err")
	}
}

func TestBaseTopology_AutoCertsMongo8PgPoolAndTimeout(t *testing.T) {
	withTempDir(t)
	origPoll, origTO := defaultPollInterval, defaultReadyTimeout
	defaultPollInterval, defaultReadyTimeout = time.Millisecond, 10*time.Millisecond
	defer func() { defaultPollInterval, defaultReadyTimeout = origPoll, origTO }()

	ctx := context.Background()
	mock := &docker.MockCommandRunner{Custom: func(_ context.Context, n string, a ...string) ([]byte, []byte, int, error) {
		j := strings.Join(append([]string{n}, a...), " ")
		if strings.Contains(j, "status=running") {
			return []byte("haproxy_mongo8\npgpool\n"), nil, 0, nil
		}
		if strings.Contains(j, "SHOW pool_nodes") {
			return []byte("0 | pg_node1 | 5432 | up\n"), nil, 0, nil
		}
		return []byte("ok\n"), nil, 0, nil
	}}
	client := docker.NewClientWithRunner(mock)

	t.Setenv("DB_ROOT_PASSWORD", "")
	if err := NewMongo8Topology().Up(ctx, client); err != nil {
		t.Fatal(err)
	}
	if !filesExist("ssl/mongo8/ca.pem", "ssl/mongo8/mongodb.pem") {
		t.Fatal("missing mongo8 certs")
	}
	var mongoOK bool
	for _, e := range mock.EnvCalls {
		j := strings.Join(e, ",")
		mongoOK = mongoOK || (strings.Contains(j, "MONGO_NODES=mongo8_n1 mongo8_n2 mongo8_n3") && strings.Contains(j, "DB_ROOT_PASSWORD=rootpass"))
	}
	if !mongoOK {
		t.Fatal(mock.EnvCalls)
	}
	if !strings.Contains(strings.Join(mock.Calls[len(mock.Calls)-2], " "), "setup_rs.sh mongo8_n1 mongo8_n2 mongo8_n3") {
		t.Fatal(mock.Calls)
	}
	mock.Calls = nil
	if err := NewPgPoolTopology().Up(ctx, client); err != nil || !filesExist("ssl/pgpool/ca-cert.pem", "ssl/pgpool/server.crt") {
		t.Fatal(err)
	}
	if got := strings.Join(mock.Calls[0], " "); !strings.Contains(got, "up -d --build") {
		t.Fatalf("expected pgpool up -d --build, got %s", got)
	}
	if err := NewPatroniTopology().EnsureCerts(ctx, client); err != nil || !filesExist("ssl/patroni/ca.crt", "ssl/patroni/postgresql-server.crt", "ssl/patroni/haproxy.pem") {
		t.Fatal(err)
	}
	var pBuilt int
	pMock := &docker.MockCommandRunner{Custom: func(_ context.Context, n string, a ...string) ([]byte, []byte, int, error) {
		j := strings.Join(append([]string{n}, a...), " ")
		if strings.Contains(j, "image inspect patroni-rhel8-") {
			if pBuilt >= 3 {
				return []byte("[]"), nil, 0, nil
			}
			return nil, []byte("Error response from daemon: No such image"), 1, errors.New("missing")
		}
		if strings.Contains(j, "docker build -t patroni-rhel8-") {
			pBuilt++
		}
		return []byte("ok\n"), nil, 0, nil
	}}
	pClient := docker.NewClientWithRunner(pMock)
	if err := NewPatroniTopology().Up(ctx, pClient); err != nil || pBuilt != 3 {
		t.Fatalf("Patroni Up auto-build: err=%v built=%d calls=%v", err, pBuilt, pMock.Calls)
	}
	pMock.Calls = nil
	if err := NewPatroniTopology().Up(ctx, pClient); err != nil || pBuilt != 3 {
		t.Fatalf("Patroni Up cached skip: err=%v built=%d", err, pBuilt)
	}
	fail := docker.NewClientWithRunner(&docker.MockCommandRunner{Err: errors.New("wait"), ExitCode: 1})
	if err := NewInnoDBTopology().waitBeforeSetup(ctx, fail); err == nil || !strings.Contains(err.Error(), "timeout waiting for") {
		t.Fatal(err)
	}
	i97Mock := &docker.MockCommandRunner{Custom: func(_ context.Context, _ string, a ...string) ([]byte, []byte, int, error) {
		j := strings.Join(a, " ")
		if strings.Contains(j, "status=running") {
			return []byte("haproxy_innodb97\n"), nil, 0, nil
		}
		if strings.Contains(j, "SELECT 1") {
			return []byte("1\n"), nil, 0, nil
		}
		return []byte("mysql97_node1\n"), nil, 0, nil
	}}
	if err := NewInnoDB97Topology().Up(ctx, docker.NewClientWithRunner(i97Mock)); err != nil {
		t.Fatalf("innodb97 Up: %v", err)
	}
	if !filesExist("ssl/innodb97/ca-cert.pem", "ssl/innodb97/server-cert.pem") {
		t.Fatal("missing innodb97 certs")
	}
	var i97EnvOK bool
	for _, e := range i97Mock.EnvCalls {
		j := strings.Join(e, ",")
		i97EnvOK = i97EnvOK || (strings.Contains(j, "INNODB_NODES=mysql97_node1 mysql97_node2 mysql97_node3") && strings.Contains(j, "INNODB_PRIMARY=mysql97_node1"))
	}
	if !i97EnvOK {
		t.Fatalf("innodb97 setup env missing: %v", i97Mock.EnvCalls)
	}
}

func TestMongoTopologies_RequiredCerts(t *testing.T) {
	for name, want := range map[string][]string{
		"mongo":  {"ssl/mongo/ca.pem", "ssl/mongo/mongodb.pem"},
		"mongo8": {"ssl/mongo8/ca.pem", "ssl/mongo8/mongodb.pem"},
	} {
		topo, _ := DefaultRegistry().Get(name)
		if got := topo.RequiredCerts(); got[0] != want[0] || got[1] != want[1] {
			t.Fatalf("%s: %v != %v", name, got, want)
		}
	}
}

func TestTopology_CatalogCertAndComposeParity(t *testing.T) {
	cat := catalog.DefaultCatalog()
	for key, catID := range map[string]string{
		"mariadb":  "galera",
		"innodb":   "innodb",
		"innodb97": "innodb97",
		"pgpool":   "pgpool",
		"patroni":  "patroni",
	} {
		env, ok := cat.Lookup(catID)
		if !ok {
			t.Fatalf("missing catalog entry %s", catID)
		}
		if got := requiredCertPaths(key); !slices.Equal(got, env.RequiredCerts) {
			t.Fatalf("requiredCertPaths(%q)=%v want %v", key, got, env.RequiredCerts)
		}
	}
	if got := requiredCertPaths("unknown"); len(got) != 0 {
		t.Fatalf("expected empty certs for unknown key, got %v", got)
	}

	for _, topo := range DefaultRegistry().List() {
		if topo.Name() == "standalone" {
			if !slices.Equal(topo.ComposeFiles(), []string{"docker-compose.yml"}) || len(topo.RequiredCerts()) != 0 {
				t.Fatalf("standalone mismatch: compose=%v certs=%v", topo.ComposeFiles(), topo.RequiredCerts())
			}
			continue
		}
		env, ok := cat.Lookup(topo.Name())
		if !ok || env.Status != catalog.StatusActive {
			t.Fatalf("topology %s missing active catalog entry", topo.Name())
		}
		if !slices.Equal(topo.ComposeFiles(), env.ComposeFiles) {
			t.Fatalf("%s ComposeFiles=%v want %v", topo.Name(), topo.ComposeFiles(), env.ComposeFiles)
		}
		var gotCerts []string
		if rc := topo.RequiredCerts(); len(rc) > 0 {
			if mapped := requiredCertPaths(rc[0]); len(mapped) > 0 {
				gotCerts = mapped
			} else {
				gotCerts = rc
			}
		}
		if !slices.Equal(gotCerts, env.RequiredCerts) {
			t.Fatalf("%s certs=%v want %v", topo.Name(), gotCerts, env.RequiredCerts)
		}
	}
}

func TestPGStacks_UpRunsComposeAndSetupWithBucardoBuild(t *testing.T) {
	withTempDir(t)
	ctx := context.Background()
	cat := catalog.DefaultCatalog()
	stacks := []string{
		"pg17-baseline", "pg-streaming", "pg-logical", "pg-birep",
		"pgedge", "bucardo", "citus", "cockroach", "yugabyte",
		"pg18-streaming", "pg18-logical", "pg18-birep", "pg19-streaming", "pg19-logical", "pg19-birep", "yt-cluster",
	}
	for _, name := range stacks {
		t.Run(name, func(t *testing.T) {
			mock := &docker.MockCommandRunner{Output: []byte("ok\n")}
			client := docker.NewClientWithRunner(mock)
			topo, err := DefaultRegistry().Get(name)
			if err != nil {
				t.Fatalf("Get(%s): %v", name, err)
			}
			if err := topo.Up(ctx, client); err != nil {
				t.Fatalf("%s Up: %v", name, err)
			}
			var lines []string
			for _, c := range mock.Calls {
				lines = append(lines, strings.Join(c, " "))
			}
			joined := strings.Join(lines, "\n")
			wantUp := "docker compose -f docker-compose-" + name + ".yml up -d"
			if name == "bucardo" {
				wantUp += " --build"
			}
			if !strings.Contains(joined, wantUp) {
				t.Fatalf("%s missing %q in calls:\n%s", name, wantUp, joined)
			}
			env, _ := cat.Lookup(name)
			if env.SetupScript != "" && !strings.Contains(joined, "bash "+env.SetupScript) {
				t.Fatalf("%s missing setup script %q in calls:\n%s", name, env.SetupScript, joined)
			}
		})
	}
}
