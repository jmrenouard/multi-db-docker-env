package pki

import (
	"context"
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
	"strconv"
	"strings"
	"time"
)

type CertSpec struct {
	Name, CommonName string
	ValidDays        int
	DNSNames         []string
	IPAddresses      []net.IP
	IsCA, IsClient   bool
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
		if spec.IsClient {
			tmpl.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}
		} else {
			tmpl.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}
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
}

var (
	allTopos    = []string{"mariadb", "innodb", "innodb97", "mongo", "mongo8", "patroni", "pgpool"}
	mariadbSpec = topoSpec{"", "MariaDB", "ca-cert.pem", "server-cert.pem", "client-cert.pem", "", []string{"localhost", "mariadb", "galera_01", "galera_02", "galera_03", "mariadb_01", "mariadb_02", "mariadb_03", "haproxy_galera", "haproxy_repli"}}
	topoMap     = map[string]topoSpec{
		"mariadb": mariadbSpec, "galera": mariadbSpec, "repli": mariadbSpec,
		"innodb":  {"innodb", "MySQL-InnoDB", "ca-cert.pem", "server-cert.pem", "", "", []string{"localhost", "mysql1", "mysql2", "mysql3", "mysql_node1", "mysql_node2", "mysql_node3", "haproxy_innodb"}},
		"innodb97": {"innodb97", "MySQL97-InnoDB", "ca-cert.pem", "server-cert.pem", "", "", []string{"localhost", "mysql97_node1", "mysql97_node2", "mysql97_node3", "haproxy_innodb97"}},
		"mongo":   {"mongo", "MongoDB-RS", "ca.pem", "server.crt", "", "mongodb.pem", []string{"localhost", "mongo1", "mongo2", "mongo3", "mongo_n1", "mongo_n2", "mongo_n3", "haproxy_mongo"}},
		"mongo8":  {"certs/mongo8", "MongoDB8-RS", "ca.pem", "server.crt", "", "mongodb.pem", []string{"localhost", "mongo1", "mongo2", "mongo3", "mongo8_n1", "mongo8_n2", "mongo8_n3", "haproxy_mongo8"}},
		"patroni": {"patroni", "Patroni-Cluster", "ca-cert.pem", "server.crt", "", "", []string{"localhost", "etcd1", "etcd2", "etcd3", "node1", "node2", "node3", "haproxy", "pgbouncer"}},
		"pgpool":  {"pgpool", "PostgreSQL-PgPool", "ca-cert.pem", "server.crt", "", "", []string{"localhost", "pgpool", "node1", "node2", "node3", "pg_node1", "pg_node2", "pg_node3", "haproxy_pgpool"}},
	}
)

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
	signAndSave := func(certName, suffix string, isClient bool, ca *KeyPair) (*KeyPair, error) {
		kp, err := p.GenerateSignedCert(CertSpec{Name: spec.cn + suffix, DNSNames: spec.dns, IPAddresses: ips, IsClient: isClient}, ca)
		if err != nil {
			return nil, err
		}
		if err := save(certName, kp); err != nil {
			return nil, err
		}
		return kp, nil
	}

	caKP, err := p.GenerateCA(CertSpec{Name: spec.cn, DNSNames: spec.dns, IPAddresses: ips})
	if err != nil {
		return err
	}
	if err := save(spec.caCert, caKP); err != nil {
		return err
	}
	srvKP, err := signAndSave(spec.srvCert, "-Server", false, caKP)
	if err != nil {
		return err
	}
	if spec.cliCert != "" {
		if _, err := signAndSave(spec.cliCert, "-Client", true, caKP); err != nil {
			return err
		}
	}
	if spec.combined != "" {
		return p.SaveCombinedPEM(dir, spec.combined, srvKP.CertPEM, srvKP.KeyPEM, 0600)
	}
	return nil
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
	for _, f := range runtimeTLSFiles(spec) {
		if info, err := os.Stat(filepath.Join(dir, f)); err != nil || info.Size() == 0 {
			return false, fmt.Errorf("missing or empty %s", f)
		}
	}
	ca, err := os.ReadFile(filepath.Join(dir, spec.caCert))
	if err != nil {
		return false, err
	}
	for _, c := range []string{spec.srvCert, spec.cliCert} {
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
		if c == spec.srvCert {
			have := make(map[string]bool, len(cert.DNSNames))
			for _, d := range cert.DNSNames {
				have[d] = true
			}
			for _, req := range spec.dns {
				if !have[req] {
					return false, fmt.Errorf("%s missing required SAN %q", c, req)
				}
			}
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
	f := []string{spec.caCert, spec.srvCert, keyName(spec.srvCert)}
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
