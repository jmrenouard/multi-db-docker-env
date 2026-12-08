package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
	"github.com/jmrenouard/multi-db-docker-env/pkg/docker"
	"github.com/jmrenouard/multi-db-docker-env/pkg/ops"
)

var injectMaxAttempts, injectPollInterval = 30, 2 * time.Second

var backupStreamExec ops.StreamRunner = func(ctx context.Context, stdin io.Reader, stdout io.Writer, name string, args ...string) ([]byte, int, error) {
	var errBuf bytes.Buffer
	err := streamCommand(ctx, nil, stdin, stdout, &errBuf, name, args...)
	code := 0
	if err != nil {
		code = 1
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code = ee.ExitCode()
		}
	}
	return errBuf.Bytes(), code, err
}

type mdbCmdRunner struct{}

func (mdbCmdRunner) Run(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, []byte, int, error) {
	var outBuf bytes.Buffer
	var in io.Reader
	if len(stdin) > 0 {
		in = bytes.NewReader(stdin)
	}
	se, code, err := backupStreamExec(ctx, in, &outBuf, name, args...)
	return outBuf.Bytes(), se, code, err
}

func resolveAdminPrimary(ctx context.Context, client *docker.Client, cat *catalog.Catalog, env catalog.Environment, hasEnv bool, target, pass string) string {
	if !hasEnv || len(env.Nodes) == 0 {
		ctr, _, _ := resolveEnvContainer(ctx, client, cat, target)
		return ctr
	}
	var cands []string
	for _, n := range env.Nodes {
		if n.Container != "" {
			cands = append(cands, client.ResolveContainer(ctx, n.Container))
		}
	}
	if ctr := ops.PickPrimaryContainer(ctx, mdbCmdRunner{}, env, pass, cands); ctr != "" {
		return ctr
	}
	ctr, _, _ := resolveEnvContainer(ctx, client, cat, target)
	return ctr
}

func lookupInjectEnv(cat *catalog.Catalog, target string) (catalog.Environment, bool) {
	if env, ok := cat.Lookup(target); ok {
		return env, true
	}
	for _, env := range cat.Filter("", "", true, false) {
		if strings.EqualFold(env.Container, target) {
			return env, true
		}
		for _, n := range env.Nodes {
			if strings.EqualFold(n.Container, target) || strings.EqualFold(n.ID, target) {
				return env, true
			}
		}
	}
	return catalog.Environment{}, false
}

func runInjectCmd(ctx context.Context, client *docker.Client, cat *catalog.Catalog, args []string) error {
	if len(args) < 1 {
		return errors.New("usage: mdb inject <dataset> [service]")
	}
	dbName := strings.ToLower(strings.TrimSpace(args[0]))
	if _, ok := ops.LookupDataset("", dbName); !ok {
		return fmt.Errorf("unsupported dataset %q", dbName)
	}
	target := ""
	var primary docker.ContainerStatus
	if len(args) > 1 {
		target = args[1]
	} else {
		items, err := client.ComposePSStatusAll(ctx, nil)
		if err != nil && len(items) == 0 {
			return err
		}
		var ok bool
		primary, ok = pickPrimaryContainer(items)
		if !ok {
			return errors.New("no running database service detected for injection")
		}
		_, target = inferEngineAndID(cat, primary)
		if target == "" {
			target = primary.Service
		}
	}
	env, ok := lookupInjectEnv(cat, target)
	if !ok && primary.Service != "" {
		env, ok = lookupInjectEnv(cat, primary.Service)
	}
	if !ok {
		return fmt.Errorf("unknown environment or container %q", target)
	}
	if env.Status == catalog.StatusEOL {
		return checkEOLError(env)
	}
	fam := ops.EngineFamily(env.Engine)
	if fam != "mysql" && fam != "postgres" {
		fmt.Printf("Skipping data injection for %s (%s): MySQL/PostgreSQL datasets only.\n", env.ID, env.Engine)
		return nil
	}
	spec, okDS := ops.LookupDataset(fam, dbName)
	if fam == "postgres" && !okDS {
		fmt.Printf("Skipping data injection for %s (%s): %q is a MySQL dataset (use pg_employees or sirene).\n", env.ID, env.Engine, dbName)
		return nil
	}
	if !okDS {
		return fmt.Errorf("unsupported dataset %q for %s", dbName, target)
	}
	if strings.EqualFold(env.ID, "mysql97") && dbName == "employees" {
		fmt.Println("Note: substituting 'sakila' for mysql97 (nested source compatibility).")
		spec, _ = ops.LookupDataset("mysql", "sakila")
	}
	pass := loadPasswordWarn(os.Stderr)
	ctr := resolveAdminPrimary(ctx, client, cat, env, true, target, pass)
	if running, err := client.IsRunning(ctx, ctr); err != nil || !running {
		return fmt.Errorf("container %s is not running", ctr)
	}
	readyCmd := "mariadb -uroot -e 'SELECT 1' >/dev/null 2>&1 || mysql -uroot -e 'SELECT 1' >/dev/null 2>&1"
	readyEnv := []string{"MYSQL_PWD=" + pass}
	if fam == "postgres" {
		readyCmd = "pg_isready -U postgres >/dev/null 2>&1 || psql -U postgres -c 'SELECT 1' >/dev/null 2>&1"
		readyEnv = []string{"PGPASSWORD=" + pass}
	}
	ready := false
	var lastErr error
	for i := 0; i < injectMaxAttempts; i++ {
		if _, lastErr = client.Exec(ctx, ctr, readyEnv, "sh", "-c", readyCmd); lastErr == nil {
			ready = true
			break
		}
		if i+1 < injectMaxAttempts {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(injectPollInterval):
			}
		}
	}
	if !ready {
		return fmt.Errorf("container %s not ready for SQL injection after %d attempts: %w", ctr, injectMaxAttempts, lastErr)
	}
	dbDir := testDBDir()
	if !ops.DatasetAvailable(dbDir, spec) {
		if dbDir != "test_db" {
			return fmt.Errorf("dataset %q not found in TEST_DB_DIR=%q", spec.ID, dbDir)
		}
		if err := streamCommand(ctx, nil, nil, os.Stdout, os.Stderr, "git", "submodule", "update", "--init", "--recursive", dbDir); err != nil {
			return err
		}
	}
	return ops.InjectDataset(ctx, mdbCmdRunner{}, env, ctr, dbDir, pass, spec, func(l string) { fmt.Println(l) })
}

func testDBDir() string {
	if d := strings.TrimSpace(os.Getenv("TEST_DB_DIR")); d != "" {
		return d
	}
	return "test_db"
}

func planBackupRestore(isRestore bool, args []string) (string, []string, error) {
	fs := flag.NewFlagSet("br", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	phys := fs.Bool("physical", false, "")
	flags, pos := splitFlagsAndArgs(args, map[string]bool{"physical": true})
	if err := fs.Parse(flags); err != nil {
		return "", nil, err
	}
	if !isRestore {
		if len(pos) < 1 || (pos[0] != "galera" && pos[0] != "repli") {
			return "", nil, errors.New("usage: mdb backup <galera|repli> [db] [--physical]")
		}
		if *phys {
			return "./scripts/backup_physical.sh", []string{pos[0]}, nil
		}
		return "./scripts/backup_logical.sh", pos, nil
	}
	if len(pos) < 2 || strings.TrimSpace(pos[1]) == "" || (pos[0] != "galera" && pos[0] != "repli") {
		return "", nil, errors.New("usage: mdb restore <galera|repli> <file> [--physical]")
	}
	if *phys {
		return "./scripts/restore_physical.sh", []string{pos[0], pos[1]}, nil
	}
	return "./scripts/restore_logical.sh", []string{pos[0], pos[1]}, nil
}

func runBackupCmd(ctx context.Context, client *docker.Client, cat *catalog.Catalog, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("backup", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	phys := fs.Bool("physical", false, "")
	outFlag := fs.String("out", "", "")
	flags, pos := splitFlagsAndArgs(args, map[string]bool{"physical": true, "out": false})
	if help, err := parseFlagHelp(fs, flags, stdout, "Usage: mdb backup <env> [db] [--out <file>] [--physical]"); err != nil || help {
		return err
	}
	if *phys {
		script, sArgs, err := planBackupRestore(false, args)
		if err != nil {
			return err
		}
		return streamCommand(ctx, nil, nil, stdout, stderr, "bash", append([]string{script}, sArgs...)...)
	}
	if len(pos) < 1 {
		return errors.New("usage: mdb backup <env> [db] [--out <file>] [--physical]")
	}
	env, ok := lookupInjectEnv(cat, pos[0])
	if !ok {
		return fmt.Errorf("unknown environment %q", pos[0])
	}
	if env.Status == catalog.StatusEOL {
		return checkEOLError(env)
	}
	db := ""
	if len(pos) > 1 {
		db = pos[1]
	}
	pass := loadPasswordWarn(stderr)
	ctr := resolveAdminPrimary(ctx, client, cat, env, true, env.ID, pass)
	outPath := strings.TrimSpace(*outFlag)
	if outPath == "" {
		ext := "sql"
		if env.Engine == "mongodb" {
			ext = "archive"
		}
		outPath = filepath.Join("backups", fmt.Sprintf("%s_%s.%s", env.ID, time.Now().UTC().Format("20060102_150405"), ext))
	} else if env.Engine == "mongodb" && strings.HasSuffix(strings.ToLower(outPath), ".gz") {
		return errors.New("mongodb backup writes .archive directly; .gz is unsupported")
	}
	_, _, note, err := ops.BuildBackupCmd(env, ctr, db, pass, false)
	if err != nil {
		return err
	}
	if note != "" {
		fmt.Fprintln(stderr, note)
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(outPath), ".tmp-backup-*")
	if err != nil {
		return err
	}
	tmpPath, clean := tmp.Name(), true
	defer func() {
		_ = tmp.Close()
		if clean {
			_ = os.Remove(tmpPath)
		}
	}()
	runOnce := func(fb bool) ([]byte, int, error) {
		a, inB, hdr, bErr := ops.BuildBackupCmd(env, ctr, db, pass, fb)
		if bErr != nil {
			return nil, 1, bErr
		}
		var dst io.Writer = tmp
		var gz *gzip.Writer
		if strings.HasSuffix(strings.ToLower(outPath), ".gz") {
			gz = gzip.NewWriter(tmp)
			dst = gz
		}
		if hdr != "" {
			_, _ = io.WriteString(dst, hdr+"\n")
		}
		var in io.Reader
		if len(inB) > 0 {
			in = bytes.NewReader(inB)
		}
		se, code, rErr := backupStreamExec(ctx, in, dst, "docker", a...)
		if gz != nil {
			if zErr := gz.Close(); rErr == nil && zErr != nil {
				rErr = zErr
			}
		}
		return se, code, rErr
	}
	se, code, err := runOnce(false)
	if (err != nil || code != 0) && ops.NeedMariaFallback(env.Engine, code, se) {
		_, _ = tmp.Seek(0, io.SeekStart)
		_ = tmp.Truncate(0)
		se, code, err = runOnce(true)
	}
	if err != nil || code != 0 {
		msg := strings.TrimSpace(string(se))
		if msg == "" && err != nil {
			msg = err.Error()
		}
		return fmt.Errorf("backup failed (%d): %s", max(code, 1), msg)
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, outPath); err != nil {
		return err
	}
	clean = false
	fmt.Fprintf(stdout, "Backup saved: %s\n", outPath)
	return nil
}

func runRestoreCmd(ctx context.Context, client *docker.Client, cat *catalog.Catalog, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("restore", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	phys := fs.Bool("physical", false, "")
	dbFlag := fs.String("db", "", "")
	flags, pos := splitFlagsAndArgs(args, map[string]bool{"physical": true, "db": false})
	if help, err := parseFlagHelp(fs, flags, stdout, "Usage: mdb restore <env> <file> [--db <db>] [--physical]"); err != nil || help {
		return err
	}
	if *phys {
		script, sArgs, err := planBackupRestore(true, args)
		if err != nil {
			return err
		}
		return streamCommand(ctx, nil, nil, stdout, stderr, "bash", append([]string{script}, sArgs...)...)
	}
	if len(pos) < 2 || strings.TrimSpace(pos[1]) == "" {
		return errors.New("usage: mdb restore <env> <file> [--db <db>] [--physical]")
	}
	env, ok := lookupInjectEnv(cat, pos[0])
	if !ok {
		return fmt.Errorf("unknown environment %q", pos[0])
	}
	if env.Status == catalog.StatusEOL {
		return checkEOLError(env)
	}
	file := pos[1]
	if fi, err := os.Stat(file); err != nil || !fi.Mode().IsRegular() {
		return fmt.Errorf("backup file %q not found", file)
	}
	pass := loadPasswordWarn(stderr)
	ctr := resolveAdminPrimary(ctx, client, cat, env, true, env.ID, pass)
	runOnce := func(fb bool) ([]byte, int, error) {
		rArgs, rErr := ops.BuildRestoreCmd(env, ctr, *dbFlag, pass, file, fb)
		if rErr != nil {
			return nil, 1, rErr
		}
		f, oErr := os.Open(file)
		if oErr != nil {
			return nil, 1, oErr
		}
		defer f.Close()
		var rd io.Reader = f
		if strings.HasSuffix(strings.ToLower(file), ".gz") {
			gz, zErr := gzip.NewReader(f)
			if zErr != nil {
				return nil, 1, zErr
			}
			defer gz.Close()
			rd = gz
		}
		return backupStreamExec(ctx, rd, stdout, "docker", rArgs...)
	}
	se, code, err := runOnce(false)
	if (err != nil || code != 0) && ops.NeedMariaFallback(env.Engine, code, se) {
		se, code, err = runOnce(true)
	}
	if err != nil || code != 0 {
		msg := strings.TrimSpace(string(se))
		if msg == "" && err != nil {
			msg = err.Error()
		}
		return fmt.Errorf("restore failed (%d): %s", max(code, 1), msg)
	}
	fmt.Fprintf(stdout, "Restore completed on %s (%s)\n", env.ID, ctr)
	return nil
}

func auditTargets(arg string) ([]string, error) {
	tMap := map[string]string{"galera": "galera", "innodb": "innodb_cluster", "repli": "replication"}
	if arg == "all" {
		return []string{"galera", "innodb_cluster", "replication"}, nil
	}
	if m, ok := tMap[arg]; ok {
		return []string{m}, nil
	}
	return nil, fmt.Errorf("unknown audit target %q (expected galera|innodb|repli|all)", arg)
}

func runAuditCmd(ctx context.Context, args []string) error {
	if len(args) < 1 {
		return errors.New("usage: mdb audit <galera|innodb|repli|all>")
	}
	targets, err := auditTargets(args[0])
	if err != nil {
		return err
	}
	for _, t := range targets {
		if err := streamCommand(ctx, nil, nil, os.Stdout, os.Stderr, "bash", "./scripts/run_mysqltuner.sh", "--topology", t); err != nil {
			return err
		}
	}
	return nil
}

// wslMountPath converts a Windows drive path to the default /mnt/<drive>/... mount path.
func wslMountPath(p string) string {
	if len(p) >= 2 && p[1] == ':' {
		return "/mnt/" + strings.ToLower(p[:1]) + strings.ReplaceAll(p[2:], `\`, "/")
	}
	return p
}

// resolveWSLPath converts a Windows drive path via wsl.exe wslpath -u, falling back to wslMountPath.
func resolveWSLPath(ctx context.Context, r docker.CommandRunner, p string) string {
	if len(p) >= 2 && p[1] == ':' {
		if r != nil {
			stdout, _, code, err := r.Run(ctx, "wsl.exe", "wslpath", "-u", p)
			out := strings.TrimSpace(string(stdout))
			if err == nil && code == 0 && strings.HasPrefix(out, "/") {
				return out
			}
		}
		return wslMountPath(p)
	}
	return p
}

func runAlpineCleanup(ctx context.Context, client *docker.Client, wd string, failed []string) error {
	buildArgs := func(src string) []string {
		rmArgs := []string{"run", "--rm", "--mount", fmt.Sprintf("type=bind,source=%s,target=/workspace", src), "alpine", "rm", "-rf"}
		for _, f := range failed {
			rmArgs = append(rmArgs, "/workspace/"+filepath.ToSlash(f))
		}
		return rmArgs
	}
	_, se, code, err := client.Runner().Run(ctx, "docker", buildArgs(wd)...)
	if err != nil || code != 0 {
		if wslPath := resolveWSLPath(ctx, client.Runner(), wd); wslPath != wd {
			_, se, code, err = client.Runner().Run(ctx, "docker", buildArgs(wslPath)...)
		}
	}
	if err != nil || code != 0 {
		return fmt.Errorf("cleanup failed (%d): %s: %w", code, strings.TrimSpace(string(se)), err)
	}
	return nil
}

func removeGlobs(ctx context.Context, client *docker.Client, patterns ...string) error {
	var failed []string
	for _, pat := range patterns {
		matches, _ := filepath.Glob(pat)
		for _, m := range matches {
			if err := os.RemoveAll(m); err != nil {
				failed = append(failed, m)
			}
		}
	}
	if len(failed) > 0 && client != nil {
		if wd, err := os.Getwd(); err == nil {
			return runAlpineCleanup(ctx, client, wd, failed)
		}
	}
	return nil
}

func runCleanCmd(ctx context.Context, client *docker.Client, cat *catalog.Catalog, args []string) error {
	if len(args) < 1 {
		return errors.New("usage: mdb clean <galera|repli|ssl|data|reports|all>")
	}
	switch strings.ToLower(args[0]) {
	case "galera":
		_ = runDownCmd(ctx, client, cat, "galera")
		return removeGlobs(ctx, client, "gdatadir_*", "gbackups_*")
	case "repli":
		_ = runDownCmd(ctx, client, cat, "repli")
		return removeGlobs(ctx, client, "datadir_*", "backups_*")
	case "ssl":
		return removeGlobs(ctx, client, "ssl")
	case "reports":
		return removeGlobs(ctx, client, "reports/*.md", "reports/*.html")
	case "data":
		if err := client.ComposeDownAll(ctx, nil, docker.ProjectName()); err != nil {
			return err
		}
		return removeGlobs(ctx, client, "gdatadir_*", "gbackups_*", "datadir_*", "backups_*", "ssl")
	case "all":
		if err := client.ComposeDownAll(ctx, nil, docker.ProjectName()); err != nil {
			return err
		}
		return removeGlobs(ctx, client, "gdatadir_*", "gbackups_*", "datadir_*", "backups_*", "ssl", "reports/*.md", "reports/*.html")
	default:
		return fmt.Errorf("unknown clean target %q", args[0])
	}
}
