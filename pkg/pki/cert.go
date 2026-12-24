package pki

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

type CertSpec struct {
	Name, CommonName         string
	ValidDays                int
	DNSNames                 []string
	IPAddresses              []net.IP
	IsCA, IsClient, DualAuth bool
}

type KeyPair struct {
	Cert    *x509.Certificate
	Key     *rsa.PrivateKey
	CertPEM []byte
	KeyPEM  []byte
}

type PKIEngine struct{ BaseDir string }

func NewPKIEngine(baseDir string) *PKIEngine {
	if baseDir == "" {
		baseDir = "ssl"
	}
	return &PKIEngine{BaseDir: baseDir}
}

func genKeyPair(tmpl *x509.Certificate, parent *x509.Certificate, pKey *rsa.PrivateKey) (*KeyPair, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, err
	}
	tmpl.SerialNumber = serial

	p, k := parent, pKey
	if p == nil {
		p, k = tmpl, key
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, p, &key.PublicKey, k)
	if err != nil {
		return nil, err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, err
	}
	cPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	kPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	return &KeyPair{Cert: cert, Key: key, CertPEM: cPEM, KeyPEM: kPEM}, nil
}

func makeTemplate(spec CertSpec, isCA bool) *x509.Certificate {
	days := spec.ValidDays
	if days <= 0 {
		days = 3650
	}
	cn := spec.CommonName
	if cn == "" {
		if isCA {
			cn = spec.Name + "-CA"
		} else {
			cn = spec.Name
		}
	}
	tmpl := &x509.Certificate{
		Subject:               pkix.Name{CommonName: cn},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Duration(days) * 24 * time.Hour),
		BasicConstraintsValid: true,
		DNSNames:              spec.DNSNames,
		IPAddresses:           spec.IPAddresses,
	}
	if isCA {
		tmpl.IsCA = true
		tmpl.KeyUsage = x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature
	} else {
		tmpl.KeyUsage = x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment
		if spec.DualAuth {
			tmpl.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}
		} else if spec.IsClient {
			tmpl.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}
		} else {
			tmpl.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
		}
	}
	return tmpl
}

func (p *PKIEngine) GenerateCA(spec CertSpec) (*KeyPair, error) {
	return genKeyPair(makeTemplate(spec, true), nil, nil)
}

func (p *PKIEngine) GenerateSignedCert(spec CertSpec, ca *KeyPair) (*KeyPair, error) {
	if ca == nil || ca.Cert == nil || ca.Key == nil {
		return nil, errors.New("valid CA required")
	}
	return genKeyPair(makeTemplate(spec, false), ca.Cert, ca.Key)
}

func writeSecure(path string, data []byte, perm os.FileMode) error {
	if err := os.WriteFile(path, data, perm); err != nil {
		return err
	}
	return os.Chmod(path, perm)
}

func (p *PKIEngine) SaveKeyPair(dir, certName, keyName string, kp *KeyPair, perm os.FileMode) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	if perm == 0 {
		perm = 0600
	}
	if err := os.WriteFile(filepath.Join(dir, certName), kp.CertPEM, 0644); err != nil {
		return err
	}
	return writeSecure(filepath.Join(dir, keyName), kp.KeyPEM, perm)
}

func (p *PKIEngine) SaveCombinedPEM(dir, name string, certPEM, keyPEM []byte, perm os.FileMode) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	if perm == 0 {
		perm = 0600
	}
	return writeSecure(filepath.Join(dir, name), append(append([]byte{}, certPEM...), keyPEM...), perm)
}

func parsePrivateKeyPEM(keyPEM []byte) (crypto.PublicKey, error) {
	for rest := keyPEM; len(rest) > 0; {
		var blk *pem.Block
		blk, rest = pem.Decode(rest)
		if blk == nil {
			break
		}
		if !strings.Contains(blk.Type, "PRIVATE KEY") {
			continue
		}
		var parsed any
		if k, e1 := x509.ParsePKCS1PrivateKey(blk.Bytes); e1 == nil {
			parsed = k
		} else if k, e2 := x509.ParsePKCS8PrivateKey(blk.Bytes); e2 == nil {
			parsed = k
		} else if k, e3 := x509.ParseECPrivateKey(blk.Bytes); e3 == nil {
			parsed = k
		} else {
			return nil, fmt.Errorf("parse %s: pkcs1=%v pkcs8=%v ec=%v", blk.Type, e1, e2, e3)
		}
		signer, ok := parsed.(crypto.Signer)
		if !ok {
			return nil, fmt.Errorf("%T does not implement crypto.Signer", parsed)
		}
		return signer.Public(), nil
	}
	return nil, errors.New("missing private key PEM block")
}

func verifyKeyMatchesCert(cert *x509.Certificate, keyPEM []byte, label string) error {
	pub, err := parsePrivateKeyPEM(keyPEM)
	if err != nil {
		return fmt.Errorf("%s invalid private key: %w", label, err)
	}
	eq, ok := cert.PublicKey.(interface{ Equal(crypto.PublicKey) bool })
	if !ok || !eq.Equal(pub) {
		return fmt.Errorf("%s private key does not match certificate", label)
	}
	return nil
}

func (p *PKIEngine) verifyCertBytes(caPEM, certPEM []byte) (*x509.Certificate, error) {
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(caPEM) {
		return nil, errors.New("invalid CA")
	}
	block, _ := pem.Decode(certPEM)
	if block == nil {
		return nil, errors.New("failed decoding PEM")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, err
	}
	if _, err := cert.Verify(x509.VerifyOptions{
		Roots:     roots,
		KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageAny},
	}); err != nil {
		return nil, err
	}
	return cert, nil
}

func (p *PKIEngine) VerifyCertBytes(caPEM, certPEM []byte) error {
	_, err := p.verifyCertBytes(caPEM, certPEM)
	return err
}

type topoSpec struct {
	sub, cn, caCert, srvCert, cliCert, combined string
	dns                                         []string
	srvCN, cliCN                                string
	dualAuth                                    bool
	extraSrvs                                   []string
}

func pgTopo(sub string, dns ...string) topoSpec {
	return topoSpec{sub: sub, cn: "PostgreSQL-" + sub, caCert: "ca-cert.pem", srvCert: "server.crt", dns: append([]string{"localhost"}, dns...)}
}

var (
	allTopos    = []string{"mariadb", "innodb", "innodb97", "mongo", "mongo8", "patroni", "pgpool"}
	mariadbSpec = topoSpec{"", "MariaDB", "ca-cert.pem", "server-cert.pem", "client-cert.pem", "", []string{"localhost", "mariadb", "galera_01", "galera_02", "galera_03", "mariadb_01", "mariadb_02", "mariadb_03", "haproxy_galera", "haproxy_repli", "mysql-9.7", "mysql-8.4", "mariadb-12.3", "mariadb-11.8", "mariadb-11.4", "mariadb-10.11", "percona-server-8.4", "traefik-db-proxy"}, "", "", false, nil}
	topoMap     = map[string]topoSpec{
		"mariadb": mariadbSpec, "galera": mariadbSpec, "repli": mariadbSpec,
		"innodb":   {"innodb", "MySQL-InnoDB", "ca-cert.pem", "server-cert.pem", "", "", []string{"localhost", "mysql1", "mysql2", "mysql3", "mysql_node1", "mysql_node2", "mysql_node3", "haproxy_innodb"}, "", "", false, nil},
		"innodb97": {"innodb97", "MySQL97-InnoDB", "ca-cert.pem", "server-cert.pem", "", "", []string{"localhost", "mysql97_node1", "mysql97_node2", "mysql97_node3", "haproxy_innodb97"}, "", "", false, nil},
		"mongo":    {"mongo", "MongoDB-RS", "ca.pem", "server.crt", "", "mongodb.pem", []string{"localhost", "mongo1", "mongo2", "mongo3", "mongo_n1", "mongo_n2", "mongo_n3", "haproxy_mongo"}, "", "", false, nil},
		"mongo8":   {"mongo8", "MongoDB8-RS", "ca.pem", "server.crt", "", "mongodb.pem", []string{"localhost", "mongo1", "mongo2", "mongo3", "mongo8_n1", "mongo8_n2", "mongo8_n3", "haproxy_mongo8"}, "", "", false, nil},
		"patroni":  {"patroni", "Patroni-Cluster", "ca.crt", "postgresql-server.crt", "postgresql-client.crt", "haproxy.pem", []string{"localhost", "etcd1", "etcd2", "etcd3", "node1", "node2", "node3", "haproxy", "haproxy-patroni", "pgbouncer"}, "", "", true, nil},
		"pgpool":   {"pgpool", "PostgreSQL-PgPool", "ca-cert.pem", "server.crt", "", "", []string{"localhost", "pgpool", "node1", "node2", "node3", "pg_node1", "pg_node2", "pg_node3", "haproxy_pgpool"}, "", "", false, nil},
	}
)

func init() {
	pg := func(s string, d ...string) { allTopos = append(allTopos, s); topoMap[s] = pgTopo(s, d...) }
	for _, r := range [][]string{
		{"postgres", "postgres-19", "postgres-18", "postgres-17", "postgres-16", "postgres-15", "postgres19", "postgres18", "postgres17", "postgres16", "postgres15", "traefik-db-proxy"},
		{"pg17-baseline", "pg17_standalone", "pg17_sync_primary", "pg17_sync_standby", "haproxy_pg17_baseline"},
		{"pg-streaming", "pg_stream_primary", "pg_stream_standby", "haproxy_pg_streaming"},
		{"pg-logical", "pg_logical_pub", "pg_logical_sub", "haproxy_pg_logical"},
		{"pg-birep", "pg_birep_node1", "pg_birep_node2", "haproxy_pg_birep"},
		{"pg18-streaming", "pg18_standalone", "pg18_stream_primary", "pg18_stream_standby", "haproxy_pg18_streaming"},
		{"pg18-logical", "pg18_logical_pub", "pg18_logical_sub", "haproxy_pg18_logical"},
		{"pg18-birep", "pg18_birep_node1", "pg18_birep_node2", "haproxy_pg18_birep"},
		{"pg19-streaming", "pg19_standalone", "pg19_stream_primary", "pg19_stream_standby", "haproxy_pg19_streaming"},
		{"pg19-logical", "pg19_logical_pub", "pg19_logical_sub", "haproxy_pg19_logical"},
		{"pg19-birep", "pg19_birep_node1", "pg19_birep_node2", "haproxy_pg19_birep"},
		{"pgedge", "pgedge_node1", "pgedge_node2", "pgedge_node3", "haproxy_pgedge"},
		{"bucardo", "bucardo_node1", "bucardo_node2", "bucardo_daemon", "haproxy_bucardo"},
		{"citus", "citus_coord", "citus_worker1", "citus_worker2", "haproxy_citus"},
		{"yt-cluster", "yt1", "yt2", "yt3", "haproxy_yt_cluster"},
	} {
		pg(r[0], r[1:]...)
	}
	allTopos = append(allTopos, "cockroach", "yugabyte")
	topoMap["cockroach"] = topoSpec{"cockroach", "CockroachDB-Cluster", "ca.crt", "node.crt", "client.root.crt", "", []string{"localhost", "crdb_node1", "crdb_node2", "crdb_node3", "haproxy_cockroach"}, "node", "root", true, nil}
	topoMap["yugabyte"] = topoSpec{"yugabyte", "YugabyteDB-Cluster", "ca.crt", "node.yb-node1.crt", "", "", []string{"localhost", "yb-node1", "yb-node2", "yb-node3", "yb_node1", "yb_node2", "yb_node3", "haproxy_yugabyte"}, "", "", true, []string{"node.yb-node2.crt", "node.yb-node3.crt"}}
}

func keyName(cert string) string {
	if cert == "ca.pem" {
		return "ca-key.pem"
	}
	if strings.HasSuffix(cert, "-cert.pem") {
		return strings.Replace(cert, "-cert.pem", "-key.pem", 1)
	}
	return strings.TrimSuffix(cert, ".crt") + ".key"
}

func (p *PKIEngine) GenerateTopologyCerts(topology string) error {
	if strings.ToLower(topology) == "all" {
		for _, t := range allTopos {
			if err := p.GenerateTopologyCerts(t); err != nil { return err }
		}
		return nil
	}
	spec, ok := topoMap[strings.ToLower(topology)]
	if !ok {
		return fmt.Errorf("unknown topology: %s", topology)
	}
	dir := p.BaseDir
	if spec.sub != "" {
		dir = filepath.Join(p.BaseDir, spec.sub)
	}
	save := func(name string, kp *KeyPair) error {
		return p.SaveKeyPair(dir, name, keyName(name), kp, 0600)
	}
	ips := []net.IP{net.ParseIP("127.0.0.1")}
	signAndSave := func(certName, cn string, dns []string, pIPs []net.IP, isClient bool, ca *KeyPair) (*KeyPair, error) {
		kp, err := p.GenerateSignedCert(CertSpec{Name: cn, CommonName: cn, DNSNames: dns, IPAddresses: pIPs, IsClient: isClient, DualAuth: spec.dualAuth && !isClient}, ca)
		if err != nil {
			return nil, err
		}
		if err := save(certName, kp); err != nil {
			return nil, err
		}
		return kp, nil
	}

	if strings.EqualFold(topology, "patroni") {
		dns, pIPs := patroniSANs(spec.dns, ips)
		caKP, err := p.GenerateCA(CertSpec{Name: spec.cn, CommonName: "Patroni-Cluster-CA", DNSNames: dns, IPAddresses: pIPs})
		if err != nil {
			return err
		}
		if err := save(spec.caCert, caKP); err != nil {
			return err
		}
		var pgSrv *KeyPair
		for _, n := range []string{"etcd-server", "patroni-api", "postgresql-server", "pgbouncer"} {
			kp, err := signAndSave(n+".crt", n, dns, pIPs, false, caKP)
			if err != nil {
				return err
			}
			if n == "postgresql-server" {
				pgSrv = kp
			}
		}
		for _, c := range [][2]string{{"etcd-client", envOr("ETCD_PATRONI_USER", "patroni")}, {"postgresql-client", envOr("REPLICATOR_USER", "replicator")}} {
			if _, err := signAndSave(c[0]+".crt", c[1], dns, pIPs, true, caKP); err != nil {
				return err
			}
		}
		return p.SaveCombinedPEM(dir, spec.combined, pgSrv.CertPEM, pgSrv.KeyPEM, 0600)
	}

	caKP, err := p.GenerateCA(CertSpec{Name: spec.cn, DNSNames: spec.dns, IPAddresses: ips})
	if err != nil {
		return err
	}
	if err := save(spec.caCert, caKP); err != nil {
		return err
	}
	srvCN := spec.srvCN
	if srvCN == "" {
		srvCN = spec.cn + "-Server"
	}
	var srvKP *KeyPair
	for i, cf := range append([]string{spec.srvCert}, spec.extraSrvs...) {
		kp, err := signAndSave(cf, srvCN, spec.dns, ips, false, caKP)
		if err != nil {
			return err
		}
		if i == 0 {
			srvKP = kp
		}
	}
	if spec.cliCert != "" {
		cliCN := spec.cliCN
		if cliCN == "" {
			cliCN = spec.cn + "-Client"
		}
		if _, err := signAndSave(spec.cliCert, cliCN, spec.dns, ips, true, caKP); err != nil {
			return err
		}
	}
	if spec.combined != "" {
		return p.SaveCombinedPEM(dir, spec.combined, srvKP.CertPEM, srvKP.KeyPEM, 0600)
	}
	return nil
}

func envOr(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func patroniSANs(base []string, baseIPs []net.IP) ([]string, []net.IP) {
	dns := append([]string{}, base...)
	ips := append([]net.IP{}, baseIPs...)
	for _, tok := range strings.Split(os.Getenv("EXTRA_SANS"), ",") {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		if strings.HasPrefix(tok, "DNS:") {
			if v := strings.TrimSpace(strings.TrimPrefix(tok, "DNS:")); v != "" {
				dns = append(dns, v)
			}
		} else if strings.HasPrefix(tok, "IP:") {
			if ip := net.ParseIP(strings.TrimSpace(strings.TrimPrefix(tok, "IP:"))); ip != nil {
				ips = append(ips, ip)
			}
		} else if ip := net.ParseIP(tok); ip != nil {
			ips = append(ips, ip)
		} else {
			dns = append(dns, tok)
		}
	}
	return dns, ips
}

func (p *PKIEngine) VerifyTopologyCerts(topology string) (bool, error) {
	if strings.ToLower(topology) == "all" {
		for _, t := range allTopos {
			if ok, err := p.VerifyTopologyCerts(t); !ok || err != nil { return false, err }
		}
		return true, nil
	}
	spec, ok := topoMap[strings.ToLower(topology)]
	if !ok {
		return false, fmt.Errorf("unknown topology: %s", topology)
	}
	dir := p.BaseDir
	if spec.sub != "" {
		dir = filepath.Join(p.BaseDir, spec.sub)
	}
	files := runtimeTLSFiles(spec)
	certs := append([]string{spec.srvCert}, spec.extraSrvs...)
	if spec.cliCert != "" {
		certs = append(certs, spec.cliCert)
	}
	if strings.EqualFold(topology, "patroni") {
		files = []string{spec.caCert, spec.combined}
		certs = []string{"etcd-server.crt", "patroni-api.crt", "postgresql-server.crt", "pgbouncer.crt", "etcd-client.crt", "postgresql-client.crt"}
		for _, c := range certs {
			files = append(files, c, keyName(c))
		}
	}
	for _, f := range files {
		if info, err := os.Stat(filepath.Join(dir, f)); err != nil || info.Size() == 0 {
			return false, fmt.Errorf("missing or empty %s", f)
		}
	}
	ca, err := os.ReadFile(filepath.Join(dir, spec.caCert))
	if err != nil {
		return false, err
	}
	isPatroni := strings.EqualFold(topology, "patroni")
	wantCN := map[string]string{
		"etcd-client.crt":       envOr("ETCD_PATRONI_USER", "patroni"),
		"postgresql-client.crt": envOr("REPLICATOR_USER", "replicator"),
	}
	for _, c := range certs {
		if c == "" {
			continue
		}
		leaf, err := os.ReadFile(filepath.Join(dir, c))
		if err != nil {
			return false, err
		}
		cert, err := p.verifyCertBytes(ca, leaf)
		if err != nil {
			return false, err
		}
		keyBytes, err := os.ReadFile(filepath.Join(dir, keyName(c)))
		if err != nil {
			return false, err
		}
		if err := verifyKeyMatchesCert(cert, keyBytes, keyName(c)); err != nil {
			return false, err
		}
		exp, isCli := wantCN[c]
		if isPatroni && isCli && cert.Subject.CommonName != exp {
			return false, fmt.Errorf("%s CN %q != %q", c, cert.Subject.CommonName, exp)
		}
		isSrv := c == spec.srvCert || slices.Contains(spec.extraSrvs, c)
		if !isPatroni && ((isSrv && spec.srvCN != "" && cert.Subject.CommonName != spec.srvCN) || (c == spec.cliCert && spec.cliCN != "" && cert.Subject.CommonName != spec.cliCN)) {
			return false, fmt.Errorf("%s CN %q", c, cert.Subject.CommonName)
		}
		if e := cert.ExtKeyUsage; !isPatroni && isSrv && spec.dualAuth && (!slices.Contains(e, x509.ExtKeyUsageServerAuth) || !slices.Contains(e, x509.ExtKeyUsageClientAuth)) {
			return false, fmt.Errorf("%s missing dual-auth EKU", c)
		}
		if isSrv || (isPatroni && !isCli) {
			have := make(map[string]bool, len(cert.DNSNames))
			for _, d := range cert.DNSNames {
				have[d] = true
			}
			for _, req := range spec.dns {
				if !have[req] {
					return false, fmt.Errorf("%s missing required SAN %q", c, req)
				}
			}
			if isPatroni {
				hasLoop := false
				for _, ip := range cert.IPAddresses {
					if ip.Equal(net.ParseIP("127.0.0.1")) {
						hasLoop = true
						break
					}
				}
				if !hasLoop {
					return false, fmt.Errorf("%s missing required IP SAN 127.0.0.1", c)
				}
			}
		}
	}
	if spec.combined != "" {
		comb, err := os.ReadFile(filepath.Join(dir, spec.combined))
		if err != nil {
			return false, err
		}
		var certPEM []byte
		for rest := comb; len(rest) > 0; {
			var blk *pem.Block
			blk, rest = pem.Decode(rest)
			if blk == nil {
				break
			}
			if blk.Type == "CERTIFICATE" {
				certPEM = pem.EncodeToMemory(blk)
				break
			}
		}
		if len(certPEM) == 0 {
			return false, fmt.Errorf("%s missing CERTIFICATE PEM block", spec.combined)
		}
		cCert, err := p.verifyCertBytes(ca, certPEM)
		if err != nil {
			return false, fmt.Errorf("%s certificate: %w", spec.combined, err)
		}
		if err := verifyKeyMatchesCert(cCert, comb, spec.combined); err != nil {
			return false, err
		}
	}
	return true, nil
}

var (
	lookPathFn = exec.LookPath
	chownFn    = os.Chown
	dockerRun  = func(args ...string) ([]byte, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return exec.CommandContext(ctx, "docker", args...).CombinedOutput()
	}
)

// ParseOwner parses a uid:gid specification within 32-bit unsigned bounds.
func ParseOwner(owner string) (int, int, error) {
	p := strings.Split(strings.TrimSpace(owner), ":")
	if len(p) != 2 {
		return 0, 0, fmt.Errorf("invalid --chown %q", owner)
	}
	u, e1 := strconv.ParseUint(p[0], 10, 32)
	g, e2 := strconv.ParseUint(p[1], 10, 32)
	if e1 != nil || e2 != nil {
		return 0, 0, fmt.Errorf("invalid --chown %q", owner)
	}
	return int(u), int(g), nil
}

func runtimeTLSFiles(spec topoSpec) []string {
	f := []string{spec.caCert}
	for _, s := range append([]string{spec.srvCert}, spec.extraSrvs...) {
		f = append(f, s, keyName(s))
	}
	if spec.cliCert != "" {
		f = append(f, spec.cliCert, keyName(spec.cliCert))
	}
	if spec.combined != "" {
		f = append(f, spec.combined)
	}
	return f
}

func topoTargetFiles(spec topoSpec) []string {
	return append([]string{keyName(spec.caCert)}, runtimeTLSFiles(spec)...)
}

func chownFilesOrDir(dir string, scopedFiles []string, uid, gid int) error {
	permDenied := false
	var existing []string
	apply := func(p string) error {
		if err := chownFn(p, uid, gid); err != nil {
			if errors.Is(err, os.ErrPermission) {
				permDenied = true
				return filepath.SkipAll
			}
			return err
		}
		return nil
	}
	if scopedFiles != nil {
		if err := apply(dir); err != nil && err != filepath.SkipAll {
			return err
		}
		for _, f := range scopedFiles {
			p := filepath.Join(dir, f)
			if fi, err := os.Lstat(p); err != nil {
				if !errors.Is(err, os.ErrNotExist) {
					return err
				}
			} else if fi.Mode()&os.ModeSymlink == 0 {
				existing = append(existing, f)
				if !permDenied {
					if err := apply(p); err != nil && err != filepath.SkipAll {
						return err
					}
				}
			}
		}
	} else if err := filepath.WalkDir(dir, func(p string, d os.DirEntry, wErr error) error {
		if wErr != nil || d.Type()&os.ModeSymlink != 0 {
			return wErr
		}
		return apply(p)
	}); err != nil {
		return err
	}
	if !permDenied {
		return nil
	}
	if _, err := lookPathFn("docker"); err != nil {
		return fmt.Errorf("chown %s permission denied; docker fallback unavailable: %w", dir, err)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	ownerArg := fmt.Sprintf("%d:%d", uid, gid)
	args := []string{"run", "--rm", "-v", abs + ":/ssl", "alpine", "chown"}
	if scopedFiles != nil {
		args = append(args, ownerArg, "/ssl")
		for _, f := range existing {
			args = append(args, "/ssl/"+f)
		}
	} else {
		args = append(args, "-R", ownerArg, "/ssl")
	}
	if out, err := dockerRun(args...); err != nil {
		return fmt.Errorf("docker chown %s: %w (%s)", dir, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// ChownTopologyCerts applies uid:gid ownership to generated certs for topology on Unix hosts.
func (p *PKIEngine) ChownTopologyCerts(topology, owner string) error {
	if strings.TrimSpace(owner) == "" {
		return nil
	}
	uid, gid, err := ParseOwner(owner)
	if err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		return nil
	}
	if strings.ToLower(topology) == "all" {
		for _, t := range allTopos {
			if err := p.ChownTopologyCerts(t, owner); err != nil {
				return err
			}
		}
		return nil
	}
	spec, ok := topoMap[strings.ToLower(topology)]
	if !ok {
		return fmt.Errorf("unknown topology: %s", topology)
	}
	dir := p.BaseDir
	var scopedFiles []string
	if spec.sub != "" {
		dir = filepath.Join(p.BaseDir, spec.sub)
	} else {
		scopedFiles = topoTargetFiles(spec)
	}
	return chownFilesOrDir(dir, scopedFiles, uid, gid)
}
