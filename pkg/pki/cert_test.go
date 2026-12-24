package pki

import (
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestPKIEngine_Lifecycle(t *testing.T) {
	d := t.TempDir()
	e := NewPKIEngine(d)
	ca, err := e.GenerateCA(CertSpec{Name: "ClusterRoot", ValidDays: 365, DNSNames: []string{"localhost"}})
	if err != nil || !ca.Cert.IsCA || ca.Key.N.BitLen() != 2048 {
		t.Fatalf("CA fail: %v", err)
	}
	srv, err := e.GenerateSignedCert(CertSpec{Name: "srv", DNSNames: []string{"localhost"}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}}, ca)
	if err != nil || e.VerifyCertBytes(ca.CertPEM, srv.CertPEM) != nil {
		t.Fatalf("srv fail: %v", err)
	}
	cli, err := e.GenerateSignedCert(CertSpec{Name: "cli", IsClient: true}, ca)
	if err != nil || len(cli.Cert.ExtKeyUsage) == 0 || cli.Cert.ExtKeyUsage[0] != x509.ExtKeyUsageClientAuth || e.VerifyCertBytes(ca.CertPEM, cli.CertPEM) != nil {
		t.Fatalf("cli fail: %v", err)
	}
	other, _ := e.GenerateCA(CertSpec{Name: "Other"})
	if err := e.VerifyCertBytes(other.CertPEM, srv.CertPEM); err == nil {
		t.Fatal("expected mismatch err")
	}
	if err := e.SaveKeyPair(d, "ca.crt", "ca.key", ca, 0600); err != nil {
		t.Fatal(err)
	}
	if err := e.SaveCombinedPEM(d, "b.pem", ca.CertPEM, ca.KeyPEM, 0600); err != nil {
		t.Fatal(err)
	}
	if s, err := os.Stat(filepath.Join(d, "b.pem")); err != nil || s.Size() == 0 {
		t.Fatal(err)
	}
}

func TestPKIEngine_VerifyExpiredCertFails(t *testing.T) {
	e := NewPKIEngine(t.TempDir())
	ca, err := e.GenerateCA(CertSpec{Name: "TestCA", ValidDays: 365})
	if err != nil {
		t.Fatal(err)
	}
	tmpl := makeTemplate(CertSpec{Name: "expired-srv"}, false)
	tmpl.NotBefore = time.Now().Add(-2 * time.Hour)
	tmpl.NotAfter = time.Now().Add(-time.Hour)
	expired, err := genKeyPair(tmpl, ca.Cert, ca.Key)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.VerifyCertBytes(ca.CertPEM, expired.CertPEM); err == nil {
		t.Fatal("expected expired certificate to fail verification")
	}
}

func TestPKIEngine_Topologies(t *testing.T) {
	d := t.TempDir()
	e := NewPKIEngine(d)
	for _, topo := range allTopos {
		if err := e.GenerateTopologyCerts(topo); err != nil {
			t.Fatalf("gen %s: %v", topo, err)
		}
		if ok, err := e.VerifyTopologyCerts(topo); !ok || err != nil {
			t.Fatalf("verify %s: %v", topo, err)
		}
	}
	if err := e.GenerateTopologyCerts("all"); err != nil {
		t.Fatal(err)
	}
	if ok, err := e.VerifyTopologyCerts("all"); !ok || err != nil {
		t.Fatalf("verify all failed: %v", err)
	}
	if _, err := e.VerifyTopologyCerts("unknown"); err == nil {
		t.Fatal("expected err")
	}

	// Test corrupted cert returns an error
	tamperPath := filepath.Join(d, "server-cert.pem")
	if err := os.WriteFile(tamperPath, []byte("invalid-cert-bytes"), 0644); err != nil {
		t.Fatal(err)
	}
	if ok, err := e.VerifyTopologyCerts("mariadb"); ok || err == nil {
		t.Fatal("expected verify failure with non-nil error for tampered cert")
	}

	// Verify patroni passes without ca-key.pem, and missing mongodb.pem returns non-nil error.
	md := t.TempDir()
	me := NewPKIEngine(md)
	if err := me.GenerateTopologyCerts("patroni"); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(filepath.Join(md, "patroni", "ca.key"))
	if ok, err := me.VerifyTopologyCerts("patroni"); !ok || err != nil {
		t.Fatalf("patroni without ca.key failed: (%v, %v)", ok, err)
	}
	if err := me.GenerateTopologyCerts("mongo"); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(md, "mongo", "mongodb.pem")); err != nil {
		t.Fatal(err)
	}
	if ok, err := me.VerifyTopologyCerts("mongo"); ok || err == nil {
		t.Fatalf("expected (false, non-nil err) when mongodb.pem is missing, got (%v, %v)", ok, err)
	}

	// Test invalid directory write returns error in GenerateTopologyCerts
	badDir := filepath.Join(d, "file_blocking_dir")
	if err := os.WriteFile(badDir, []byte("blocker"), 0644); err != nil {
		t.Fatal(err)
	}
	badEngine := NewPKIEngine(badDir)
	if err := badEngine.GenerateTopologyCerts("mariadb"); err == nil {
		t.Fatal("expected error when writing to invalid directory")
	}
}

func TestPKIEngine_SANDNSNames(t *testing.T) {
	d := t.TempDir()
	e := NewPKIEngine(d)
	for topo, exp := range map[string][]string{
		"mongo8":   {"localhost", "mongo8_n1", "mongo8_n2", "mongo8_n3", "haproxy_mongo8"},
		"innodb":   {"mysql_node1", "mysql_node2", "mysql_node3", "haproxy_innodb"},
		"innodb97": {"localhost", "mysql97_node1", "mysql97_node2", "mysql97_node3", "haproxy_innodb97"},
		"pgpool": {"pg_node1", "pg_node2", "pg_node3", "haproxy_pgpool"},
		"mongo":  {"mongo_n1", "mongo_n2", "mongo_n3", "haproxy_mongo"},
		"mariadb": {"galera_01", "galera_02", "galera_03", "mariadb_01", "mariadb_02", "mariadb_03", "haproxy_galera", "haproxy_repli"},
		"galera":  {"galera_01", "galera_02", "galera_03", "mariadb_01", "mariadb_02", "mariadb_03", "haproxy_galera", "haproxy_repli"},
		"repli":   {"galera_01", "galera_02", "galera_03", "mariadb_01", "mariadb_02", "mariadb_03", "haproxy_galera", "haproxy_repli"},
	} {
		if err := e.GenerateTopologyCerts(topo); err != nil {
			t.Fatal(err)
		}
		raw, _ := os.ReadFile(filepath.Join(d, topoMap[topo].sub, topoMap[topo].srvCert))
		b, _ := pem.Decode(raw)
		cert, _ := x509.ParseCertificate(b.Bytes)
		m := make(map[string]bool)
		for _, dns := range cert.DNSNames {
			m[dns] = true
		}
		for _, s := range exp {
			if !m[s] {
				t.Fatalf("%s missing %s", topo, s)
			}
		}
	}
}

func TestPKIEngine_VerifyRejectsMissingSAN(t *testing.T) {
	d := t.TempDir()
	e := NewPKIEngine(d)
	ca, err := e.GenerateCA(CertSpec{Name: "MariaDB"})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.SaveKeyPair(d, "ca-cert.pem", "ca-key.pem", ca, 0600); err != nil {
		t.Fatal(err)
	}
	staleSrv, err := e.GenerateSignedCert(CertSpec{Name: "MariaDB-Server", DNSNames: []string{"localhost", "mariadb"}}, ca)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.SaveKeyPair(d, "server-cert.pem", "server-key.pem", staleSrv, 0600); err != nil {
		t.Fatal(err)
	}
	cli, err := e.GenerateSignedCert(CertSpec{Name: "MariaDB-Client", IsClient: true}, ca)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.SaveKeyPair(d, "client-cert.pem", "client-key.pem", cli, 0600); err != nil {
		t.Fatal(err)
	}
	if ok, err := e.VerifyTopologyCerts("mariadb"); ok || err == nil || !strings.Contains(err.Error(), "missing required SAN") {
		t.Fatalf("expected missing required SAN error, got ok=%v err=%v", ok, err)
	}
}

func TestPKIEngine_ChownValidation(t *testing.T) {
	e := NewPKIEngine(t.TempDir())
	_, _ = e.GenerateTopologyCerts("pgpool"), e.GenerateTopologyCerts("mariadb")
	if e.ChownTopologyCerts("pgpool", "bad") == nil || e.ChownTopologyCerts("pgpool", "-1:9") == nil || e.ChownTopologyCerts("pgpool", "4294967296:1") == nil {
		t.Fatal("bad chown")
	}
	owner := "999:999"
	if runtime.GOOS != "windows" {
		owner = fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid())
	}
	if e.ChownTopologyCerts("pgpool", owner) != nil || e.ChownTopologyCerts("mariadb", owner) != nil {
		t.Fatal("chown err")
	}
}

func TestPKIEngine_ChownPermDeniedFallback(t *testing.T) {
	origC, origL, origR := chownFn, lookPathFn, dockerRun
	defer func() { chownFn, lookPathFn, dockerRun = origC, origL, origR }()
	d := t.TempDir()
	e := NewPKIEngine(d)
	_, _ = e.GenerateTopologyCerts("mariadb"), e.GenerateTopologyCerts("pgpool")
	if os.Symlink(filepath.Join(d, "ca-cert.pem"), filepath.Join(d, "pgpool", "link.crt")) == nil {
		chownFn = func(p string, _, _ int) error {
			if strings.HasSuffix(p, "link.crt") { t.Fatal(p) }
			return nil
		}
		if err := chownFilesOrDir(filepath.Join(d, "pgpool"), nil, 999, 999); err != nil {
			t.Fatal(err)
		}
	}
	chownFn, lookPathFn = func(string, int, int) error { return os.ErrPermission }, func(string) (string, error) { return "", errors.New("no") }
	if chownFilesOrDir(d, topoTargetFiles(mariadbSpec), 999, 999) == nil {
		t.Fatal("want err")
	}
	var args []string
	lookPathFn = func(string) (string, error) { return "docker", nil }
	dockerRun = func(a ...string) ([]byte, error) { args = a; return []byte("down"), errors.New("exit 1") }
	if err := chownFilesOrDir(d, topoTargetFiles(mariadbSpec), 999, 999); err == nil || !strings.Contains(err.Error(), "down") {
		t.Fatalf("want err: %v", err)
	}
	if j := strings.Join(args, " "); strings.ContainsAny(j, `;"`) || strings.Contains(j, " -R ") || !strings.Contains(j, "/ssl/ca-cert.pem") {
		t.Fatalf("bad args: %v", args)
	}
	dockerRun = func(a ...string) ([]byte, error) { args = a; return nil, nil }
	if err := chownFilesOrDir(filepath.Join(d, "pgpool"), nil, 999, 999); err != nil || !strings.Contains(strings.Join(args, " "), "-R 999:999 /ssl") {
		t.Fatalf("subdir: %v %v", err, args)
	}
}

func TestPKIEngine_PatroniFullBundle(t *testing.T) {
	d := t.TempDir()
	e := NewPKIEngine(d)
	if err := e.GenerateTopologyCerts("patroni"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(d, "patroni")
	for name, wantCN := range map[string]string{
		"ca.crt": "Patroni-Cluster-CA", "etcd-server.crt": "etcd-server", "etcd-client.crt": "patroni",
		"patroni-api.crt": "patroni-api", "postgresql-server.crt": "postgresql-server",
		"postgresql-client.crt": "replicator", "pgbouncer.crt": "pgbouncer",
	} {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		b, _ := pem.Decode(raw)
		if err != nil || b == nil {
			t.Fatalf("read %s: %v", name, err)
		}
		cert, err := x509.ParseCertificate(b.Bytes)
		if err != nil || cert.Subject.CommonName != wantCN || (name == "ca.crt" && !cert.IsCA) {
			t.Fatalf("%s cn=%q isCA=%v err=%v", name, cert.Subject.CommonName, cert.IsCA, err)
		}
	}
	for _, kf := range []string{"ca.key", "etcd-server.key", "etcd-client.key", "patroni-api.key", "postgresql-server.key", "postgresql-client.key", "pgbouncer.key", "haproxy.pem"} {
		st, err := os.Stat(filepath.Join(dir, kf))
		if err != nil || st.Size() == 0 || (runtime.GOOS != "windows" && st.Mode().Perm() != 0600) {
			t.Fatalf("key %s mode=%v err=%v", kf, st.Mode().Perm(), err)
		}
	}
	if ok, err := e.VerifyTopologyCerts("patroni"); !ok || err != nil {
		t.Fatalf("verify patroni: %v %v", ok, err)
	}
	caRaw, _ := os.ReadFile(filepath.Join(dir, "ca.crt"))
	keyRaw, _ := os.ReadFile(filepath.Join(dir, "ca.key"))
	cb, _ := pem.Decode(caRaw)
	kb, _ := pem.Decode(keyRaw)
	caCert, _ := x509.ParseCertificate(cb.Bytes)
	caKey, _ := x509.ParsePKCS1PrivateKey(kb.Bytes)
	badCli, _ := e.GenerateSignedCert(CertSpec{Name: "etcd-client", CommonName: "wrong", IsClient: true}, &KeyPair{Cert: caCert, Key: caKey})
	_ = e.SaveKeyPair(dir, "etcd-client.crt", "etcd-client.key", badCli, 0600)
	if ok, err := e.VerifyTopologyCerts("patroni"); ok || err == nil || !strings.Contains(err.Error(), "CN") {
		t.Fatalf("expected CN mismatch error, got %v %v", ok, err)
	}

	d2 := t.TempDir()
	e2 := NewPKIEngine(d2)
	t.Setenv("EXTRA_SANS", "DNS:,DNS:patroni-extra.local,IP:10.0.0.9")
	t.Setenv("ETCD_PATRONI_USER", "custom_etcd")
	t.Setenv("REPLICATOR_USER", "custom_repl")
	if err := e2.GenerateTopologyCerts("patroni"); err != nil {
		t.Fatal(err)
	}
	if ok, err := e2.VerifyTopologyCerts("patroni"); !ok || err != nil {
		t.Fatalf("verify custom patroni: %v %v", ok, err)
	}
	parse := func(f string) *x509.Certificate {
		r, _ := os.ReadFile(filepath.Join(d2, "patroni", f))
		p, _ := pem.Decode(r)
		c, _ := x509.ParseCertificate(p.Bytes)
		return c
	}
	srv := parse("postgresql-server.crt")
	if slices := strings.Join(srv.DNSNames, ","); !strings.Contains(slices, "haproxy-patroni") || !strings.Contains(slices, "patroni-extra.local") {
		t.Fatalf("DNS SANs: %v", srv.DNSNames)
	}
	for _, s := range srv.DNSNames {
		if s == "" {
			t.Fatalf("unexpected empty DNS SAN in %v", srv.DNSNames)
		}
	}
	ips := fmt.Sprint(srv.IPAddresses)
	if !strings.Contains(ips, "127.0.0.1") || !strings.Contains(ips, "10.0.0.9") {
		t.Fatalf("IP SANs: %s", ips)
	}
	if parse("etcd-client.crt").Subject.CommonName != "custom_etcd" || parse("postgresql-client.crt").Subject.CommonName != "custom_repl" {
		t.Fatalf("custom client CNs mismatch")
	}
}

func TestPKIEngine_DistributedPGDualAuth(t *testing.T) {
	d := t.TempDir()
	e := NewPKIEngine(d)
	must := func(err error) { if err != nil { t.Fatal(err) } }
	readC := func(parts ...string) *x509.Certificate {
		r, err := os.ReadFile(filepath.Join(append([]string{d}, parts...)...))
		must(err)
		b, _ := pem.Decode(r)
		c, err := x509.ParseCertificate(b.Bytes)
		must(err)
		return c
	}
	for _, topo := range []string{"cockroach", "yugabyte"} {
		must(e.GenerateTopologyCerts(topo))
		ok, err := e.VerifyTopologyCerts(topo)
		if !ok || err != nil {
			t.Fatalf("%s: %v %v", topo, ok, err)
		}
	}
	n, cli := readC("cockroach", "node.crt"), readC("cockroach", "client.root.crt")
	if n.Subject.CommonName != "node" || len(n.ExtKeyUsage) != 2 || cli.Subject.CommonName != "root" || len(cli.ExtKeyUsage) != 1 || cli.ExtKeyUsage[0] != x509.ExtKeyUsageClientAuth {
		t.Fatalf("crdb CN/EKU: %q %v", n.Subject.CommonName, cli.ExtKeyUsage)
	}
	for _, yb := range []string{"yb-node1", "yb-node2", "yb-node3"} {
		if c := readC("yugabyte", "node."+yb+".crt"); len(c.ExtKeyUsage) != 2 {
			t.Fatalf("yb %s EKU=%v", yb, c.ExtKeyUsage)
		}
		if st, err := os.Stat(filepath.Join(d, "yugabyte", "node."+yb+".key")); err != nil || st.Size() == 0 {
			t.Fatalf("yb %s key: %v", yb, err)
		}
	}
	for topo, s := range map[string]string{"mariadb": "percona-server-8.4", "postgres": "postgres-19", "pg17-baseline": "pg17_standalone", "pg19-streaming": "pg19_stream_primary", "pg19-logical": "haproxy_pg19_logical", "pg19-birep": "pg19_birep_node2", "citus": "citus_coord", "yt-cluster": "yt3"} {
		must(e.GenerateTopologyCerts(topo))
		if !strings.Contains(strings.Join(readC(topoMap[topo].sub, topoMap[topo].srvCert).DNSNames, ","), s) {
			t.Fatalf("%s missing %s", topo, s)
		}
	}
	kr, _ := os.ReadFile(filepath.Join(d, "cockroach", "ca.key"))
	kb, _ := pem.Decode(kr)
	ck, _ := x509.ParsePKCS1PrivateKey(kb.Bytes)
	bad, err := e.GenerateSignedCert(CertSpec{Name: "node", CommonName: "node", DNSNames: topoMap["cockroach"].dns}, &KeyPair{Cert: readC("cockroach", "ca.crt"), Key: ck})
	must(err)
	must(e.SaveKeyPair(filepath.Join(d, "cockroach"), "node.crt", "node.key", bad, 0600))
	if ok, err := e.VerifyTopologyCerts("cockroach"); ok || err == nil || !strings.Contains(err.Error(), "EKU") {
		t.Fatalf("want EKU err: %v %v", ok, err)
	}
}

func TestPKIEngine_VerifyRejectsCorruptedOrMismatchedKey(t *testing.T) {
	d := t.TempDir()
	e := NewPKIEngine(d)
	if err := e.GenerateTopologyCerts("postgres"); err != nil {
		t.Fatal(err)
	}
	keyPath := filepath.Join(d, "postgres", "server.key")
	origKeyPEM, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	kb, _ := pem.Decode(origKeyPEM)
	k1, err := x509.ParsePKCS1PrivateKey(kb.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	k8, err := x509.MarshalPKCS8PrivateKey(k1)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeSecure(keyPath, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: k8}), 0600); err != nil {
		t.Fatal(err)
	}
	if ok, err := e.VerifyTopologyCerts("postgres"); !ok || err != nil {
		t.Fatalf("expected PKCS#8 private key to verify, got ok=%v err=%v", ok, err)
	}
	if err := os.WriteFile(keyPath, []byte("CORRUPTED_KEY_DATA\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if ok, err := e.VerifyTopologyCerts("postgres"); ok || err == nil || !strings.Contains(err.Error(), "invalid private key") {
		t.Fatalf("expected invalid private key error, got ok=%v err=%v", ok, err)
	}
	other, err := e.GenerateCA(CertSpec{Name: "Other"})
	if err != nil {
		t.Fatal(err)
	}
	if err := writeSecure(keyPath, other.KeyPEM, 0600); err != nil {
		t.Fatal(err)
	}
	if ok, err := e.VerifyTopologyCerts("postgres"); ok || err == nil || !strings.Contains(err.Error(), "does not match certificate") {
		t.Fatalf("expected mismatched key error, got ok=%v err=%v", ok, err)
	}
	if err := e.GenerateTopologyCerts("mongo"); err != nil {
		t.Fatal(err)
	}
	srvPEM, err := os.ReadFile(filepath.Join(d, "mongo", "server.crt"))
	if err != nil {
		t.Fatal(err)
	}
	combPath := filepath.Join(d, "mongo", "mongodb.pem")
	if err := writeSecure(combPath, other.KeyPEM, 0600); err != nil {
		t.Fatal(err)
	}
	if ok, err := e.VerifyTopologyCerts("mongo"); ok || err == nil || !strings.Contains(err.Error(), "missing CERTIFICATE") {
		t.Fatalf("expected missing CERTIFICATE error, got ok=%v err=%v", ok, err)
	}
	if err := writeSecure(combPath, append(append([]byte{}, srvPEM...), []byte("\nCORRUPTED\n")...), 0600); err != nil {
		t.Fatal(err)
	}
	if ok, err := e.VerifyTopologyCerts("mongo"); ok || err == nil || !strings.Contains(err.Error(), "invalid private key") {
		t.Fatalf("expected invalid private key error for combined PEM, got ok=%v err=%v", ok, err)
	}
	if err := writeSecure(combPath, append(append([]byte{}, srvPEM...), other.KeyPEM...), 0600); err != nil {
		t.Fatal(err)
	}
	if ok, err := e.VerifyTopologyCerts("mongo"); ok || err == nil || !strings.Contains(err.Error(), "does not match certificate") {
		t.Fatalf("expected mismatched key error for combined PEM, got ok=%v err=%v", ok, err)
	}
}
