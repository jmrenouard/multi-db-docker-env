package ops

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
)

var validPathTokRe = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)

// DatasetSpec defines an allowlisted sample dataset under test_db.
type DatasetSpec struct {
	ID, Name, Schema, Dir, Description string
	Files                              []string
	PipeStdin                          bool
	Family                             string
	Dumps                              []string
	Commands                           bool
}

// DefaultMySQLDatasets returns the four MySQL-family sample datasets from datacharmer/test_db.
func DefaultMySQLDatasets() []DatasetSpec {
	return []DatasetSpec{
		{ID: "sakila", Name: "Sakila", Schema: "sakila", Dir: "sakila", Description: "DVD rental DB (~3.4 MB, 16 tables · datacharmer/test_db)", Files: []string{"sakila-mv-schema.sql", "sakila-mv-data.sql"}, Family: "mysql", Commands: true},
		{ID: "employees", Name: "Employees", Schema: "employees", Dir: "employees", Description: "HR DB (~167 MB, 300k employees · datacharmer/test_db)", Files: []string{"employees.sql"}, Family: "mysql", Commands: true},
		{ID: "employees_partitioned", Name: "Employees (Partitioned)", Schema: "employees", Dir: "employees", Description: "Partitioned HR DB (~167 MB, RANGE COLUMNS · datacharmer/test_db)", Files: []string{"employees_partitioned.sql"}, Family: "mysql", Commands: true},
		{ID: "employees_objects", Name: "Employees Objects", Schema: "employees", Dir: "employees", Description: "Views, routines & triggers (~24 KB · datacharmer/test_db)", Files: []string{"objects.sql"}, PipeStdin: true, Family: "mysql"},
	}
}

// DatasetsForFamily returns datasets matching engine family ("mysql", "postgres", or all when empty/"all").
func DatasetsForFamily(family string) []DatasetSpec {
	all := append(DefaultMySQLDatasets(),
		DatasetSpec{ID: "pg_employees", Name: "Employees (PostgreSQL)", Schema: "employees", Dir: "postgresql", Description: "PostgreSQL port of the HR sample database", Files: []string{"employees.sql"}, Family: "postgres", Dumps: []string{"load_departments.dump", "load_employees.dump", "load_dept_emp.dump", "load_dept_manager.dump", "load_titles.dump", "load_salaries1.dump", "load_salaries2.dump", "load_salaries3.dump"}},
		DatasetSpec{ID: "sirene", Name: "SIRENE (PostgreSQL)", Schema: "sirene", Dir: "sirene", Description: "Synthetic French business registry 3NF dataset", Files: []string{"load_sirene.sql"}, Family: "postgres"},
	)
	fam := strings.ToLower(strings.TrimSpace(family))
	if fam == "" || fam == "all" {
		return all
	}
	fam = EngineFamily(fam)
	var out []DatasetSpec
	for _, sp := range all {
		if sp.Family == fam {
			out = append(out, sp)
		}
	}
	return out
}

// LookupDataset locates an allowlisted dataset by family and name/ID.
func LookupDataset(family, name string) (DatasetSpec, bool) {
	t := strings.ToLower(strings.TrimSpace(name))
	for _, sp := range DatasetsForFamily(family) {
		if sp.ID == t {
			return sp, true
		}
	}
	return DatasetSpec{}, false
}

func validateDatasetSpec(sp DatasetSpec) error {
	if len(sp.Files) == 0 || sp.Dir == "." || !validPathTokRe.MatchString(sp.Dir) || strings.Contains(sp.Dir, "..") {
		return errors.New("invalid dataset directory or files")
	}
	if sp.Schema != "" && !validDBNameRe.MatchString(sp.Schema) {
		return errors.New("invalid dataset schema")
	}
	for _, f := range append(append([]string{}, sp.Files...), sp.Dumps...) {
		if f == "." || !validPathTokRe.MatchString(f) || strings.Contains(f, "..") {
			return fmt.Errorf("invalid dataset file %q", f)
		}
	}
	return nil
}

// DatasetAvailable reports whether all SQL and dump files for sp exist under testDBDir.
func DatasetAvailable(testDBDir string, sp DatasetSpec) bool {
	if validateDatasetSpec(sp) != nil {
		return false
	}
	if testDBDir == "" {
		testDBDir = "test_db"
	}
	for _, f := range sp.Files {
		if _, err := os.Stat(filepath.Join(testDBDir, sp.Dir, f)); err != nil {
			return false
		}
	}
	for _, d := range sp.Dumps {
		if _, err := os.Stat(filepath.Join(testDBDir, "employees", d)); err != nil {
			return false
		}
	}
	return true
}

// InjectDataset loads sp into ctr using engine-appropriate MySQL/MariaDB or PostgreSQL client commands.
func InjectDataset(ctx context.Context, r CommandRunner, env catalog.Environment, ctr, testDBDir, password string, sp DatasetSpec, logf func(string)) error {
	if r == nil {
		return errors.New("nil command runner")
	}
	if err := validateDatasetSpec(sp); err != nil {
		return err
	}
	if testDBDir == "" {
		testDBDir = "test_db"
	}
	log := func(s string) {
		if logf != nil && s != "" {
			logf(s)
		}
	}
	fam := EngineFamily(env.Engine)
	if fam != "mysql" && fam != "postgres" {
		return fmt.Errorf("datasets unsupported for engine %q", env.Engine)
	}
	if sp.Family != "" && !strings.EqualFold(sp.Family, fam) {
		return fmt.Errorf("dataset %q (%s) incompatible with engine %q", sp.ID, sp.Family, env.Engine)
	}
	runMySQL := func(workDir, sql string, commands bool) ([]byte, []byte, int, error) {
		run := func(bin string, cmds bool) ([]byte, []byte, int, error) {
			a := []string{"exec", "-i"}
			if workDir != "" {
				a = append(a, "-w", workDir)
			}
			a = append(a, "-e", "MYSQL_PWD="+password, ctr, bin, "-uroot", "--batch", "--connect-timeout=5")
			if cmds && strings.EqualFold(strings.TrimSpace(env.Engine), "mysql") {
				a = append(a, "--commands")
			}
			return r.Run(ctx, []byte(sql), "docker", a...)
		}
		bin := "mysql"
		if strings.EqualFold(env.Engine, "mariadb") {
			bin = "mariadb"
		}
		out, se, code, err := run(bin, commands)
		if (err != nil || code != 0) && NeedMariaFallback(env.Engine, code, se) {
			return run("mysql", false)
		}
		return out, se, code, err
	}

	if sp.PipeStdin && fam == "mysql" {
		b, err := os.ReadFile(filepath.Join(testDBDir, sp.Dir, sp.Files[0]))
		if err != nil {
			return err
		}
		log(fmt.Sprintf("Piping %s into %s...", sp.Files[0], ctr))
		if _, se, code, err := runMySQL("", string(b), false); err != nil || code != 0 {
			return fmt.Errorf("%s failed (%d): %s", sp.Files[0], code, strings.TrimSpace(string(se)))
		}
		return nil
	}

	src := filepath.ToSlash(filepath.Join(testDBDir, sp.Dir))
	log(fmt.Sprintf("Copying %s into %s:/var/tmp/", src, ctr))
	if _, se, code, err := r.Run(ctx, nil, "docker", "cp", src, ctr+":/var/tmp/"); err != nil || code != 0 {
		return fmt.Errorf("docker cp failed (%d): %s", code, strings.TrimSpace(string(se)))
	}
	workDir := "/var/tmp/" + filepath.Base(sp.Dir)

	if fam == "mysql" {
		for _, f := range sp.Files {
			log(fmt.Sprintf("Executing %s on %s...", f, ctr))
			if _, se, code, err := runMySQL(workDir, "SOURCE "+f+";\n", sp.Commands); err != nil || code != 0 {
				return fmt.Errorf("%s failed (%d): %s", f, code, strings.TrimSpace(string(se)))
			}
		}
		return nil
	}

	if sp.ID == "sirene" {
		_, _, _, _ = r.Run(ctx, []byte("CREATE DATABASE sirene;\n"), "docker", "exec", "-i", "-e", "PGPASSWORD="+password, ctr, "psql", "-U", "postgres")
		log("Executing load_sirene.sql on " + ctr)
		if _, se, code, err := r.Run(ctx, nil, "docker", "exec", "-i", "-w", workDir, "-e", "PGPASSWORD="+password, ctr, "psql", "-U", "postgres", "-d", "sirene", "-v", "ON_ERROR_STOP=1", "-f", "load_sirene.sql"); err != nil || code != 0 {
			return fmt.Errorf("load_sirene.sql failed (%d): %s", code, strings.TrimSpace(string(se)))
		}
		return nil
	}

	log("Creating PostgreSQL employees schema on " + ctr)
	if _, se, code, err := r.Run(ctx, nil, "docker", "exec", "-i", "-w", workDir, "-e", "PGPASSWORD="+password, ctr, "psql", "-U", "postgres", "-v", "ON_ERROR_STOP=1", "-f", "employees.sql"); err != nil || code != 0 {
		return fmt.Errorf("employees.sql failed (%d): %s", code, strings.TrimSpace(string(se)))
	}
	for _, dump := range sp.Dumps {
		b, err := os.ReadFile(filepath.Join(testDBDir, "employees", dump))
		if err != nil {
			return err
		}
		log("Loading " + dump)
		clean := bytes.ReplaceAll(b, []byte("`"), nil)
		if _, se, code, err := r.Run(ctx, clean, "docker", "exec", "-i", "-e", "PGPASSWORD="+password, ctr, "psql", "-U", "postgres", "-d", "employees", "-v", "ON_ERROR_STOP=1"); err != nil || code != 0 {
			return fmt.Errorf("%s failed (%d): %s", dump, code, strings.TrimSpace(string(se)))
		}
	}
	return nil
}
