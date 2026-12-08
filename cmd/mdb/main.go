package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
	"github.com/jmrenouard/multi-db-docker-env/pkg/config"
	"github.com/jmrenouard/multi-db-docker-env/pkg/dbclient"
	"github.com/jmrenouard/multi-db-docker-env/pkg/docker"
	"github.com/jmrenouard/multi-db-docker-env/pkg/interactive"
	"github.com/jmrenouard/multi-db-docker-env/pkg/pki"
	"github.com/jmrenouard/multi-db-docker-env/pkg/report"
	"github.com/jmrenouard/multi-db-docker-env/pkg/runner"
)

var version = "2.7.0"

func resolveVersion() string {
	if data, err := os.ReadFile("VERSION"); err == nil {
		if v := strings.TrimSpace(string(data)); v != "" {
			return v
		}
	}
	return version
}

func runOrExit(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func main() {
	if len(os.Args) < 2 {
		printUsage(os.Stdout)
		os.Exit(1)
	}

	ctx := context.Background()
	switch os.Args[1] {
	case "help", "--help", "-h":
		printUsage(os.Stdout)
	case "version", "--version", "-v":
		fmt.Printf("mdb version %s\n", resolveVersion())
	case "config":
		fs := flag.NewFlagSet("config", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		envPath := fs.String("env", "", "Path to .env file")
		if help, err := parseFlagHelp(fs, os.Args[2:], os.Stdout, "Usage: mdb config [--env PATH]"); err != nil {
			runOrExit(err)
		} else if help {
			break
		}
		cfg, err := config.Load(*envPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		data, _ := json.MarshalIndent(cfg, "", "  ")
		fmt.Println(string(data))
	case "pki":
		if len(os.Args) < 3 {
			fmt.Println("Usage: mdb pki <generate|gen|verify> [topology] [--dir <dir>] [--force] [--chown <uid:gid>]")
			os.Exit(1)
		}
		if err := runPKICmd(os.Args[2:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "catalog", "list", "envs", "environments", "topologies":
		runOrExit(runCatalogCmd(os.Args[2:], activeCatalog(), os.Stdout))
	case "up":
		if len(os.Args) < 3 {
			fmt.Println("Usage: mdb up <env>")
			os.Exit(1)
		}
		target := os.Args[2]
		runOrExit(runUpCmd(ctx, docker.NewClient(), activeCatalog(), target))
		fmt.Printf("Environment %s up successful\n", target)
	case "start":
		target := resolveDefaultEnv()
		if len(os.Args) >= 3 {
			target = os.Args[2]
		}
		runOrExit(runUpCmd(ctx, docker.NewClient(), activeCatalog(), target))
		fmt.Printf("Environment %s started\n", target)
	case "down", "stop":
		target := ""
		if len(os.Args) >= 3 {
			target = os.Args[2]
		}
		runOrExit(runDownCmd(ctx, docker.NewClient(), activeCatalog(), target))
		fmt.Println("Stop completed successfully")
	case "status":
		runOrExit(runStatusCmd(ctx, docker.NewClient(), activeCatalog(), os.Args[2:], os.Stdout))
	case "info":
		runOrExit(runInfoCmd(ctx, docker.NewClient(), os.Stdout))
	case "logs":
		runOrExit(runLogsCmd(ctx, docker.NewClient(), activeCatalog(), os.Args[2:], os.Stdout))
	case "client":
		runOrExit(runClientCmd(ctx, docker.NewClient(), activeCatalog(), os.Args[2:], os.Stderr))
	case "mycnf":
		runOrExit(runMyCnfCmd(os.Stdout, os.Stderr))
	case "doctor":
		runOrExit(runDoctorCmd(ctx, os.Stdout, runtime.GOOS, exec.LookPath, os.Stat, docker.NewClient()))
	case "profiles":
		runOrExit(streamCommand(ctx, nil, nil, os.Stdout, os.Stderr, "bash", "./scripts/gen_profiles.sh"))
	case "inject":
		runOrExit(runInjectCmd(ctx, docker.NewClient(), activeCatalog(), os.Args[2:]))
	case "backup":
		runOrExit(runBackupCmd(ctx, docker.NewClient(), activeCatalog(), os.Args[2:], os.Stdout, os.Stderr))
	case "restore":
		runOrExit(runRestoreCmd(ctx, docker.NewClient(), activeCatalog(), os.Args[2:], os.Stdout, os.Stderr))
	case "audit":
		runOrExit(runAuditCmd(ctx, os.Args[2:]))
	case "clean":
		runOrExit(runCleanCmd(ctx, docker.NewClient(), activeCatalog(), os.Args[2:]))
	case "interactive", "wizard":
		opts, err := interactive.ParseArgs(os.Args[2:])
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stdout, "Usage: mdb interactive [-a|--auto] [-i|--interactive] [-l|--lang en|fr]")
			break
		}
		runOrExit(err)
		opts.Catalog = activeCatalog()
		runOrExit(interactive.Run(ctx, opts))
	case "setup":
		runOrExit(runSetupCmd(ctx, activeCatalog(), os.Args[2:], os.Stdout, os.Stderr, streamCommand))
	case "lint":
		runOrExit(runLintCmd(ctx, docker.NewClient(), os.Stdout, os.Stderr))
	case "test":
		runOrExit(runTestCmd(ctx, docker.NewClient(), activeCatalog(), os.Args[2:], os.Stdout, os.Stderr, streamCommand))
	case "bench":
		runOrExit(runBenchCmd(ctx, docker.NewClient(), activeCatalog(), os.Args[2:], os.Stdout, os.Stderr))
	case "images":
		runOrExit(runImagesCmd(ctx, docker.NewClient(), os.Args[2:], os.Stdout))
	case "ui":
		runOrExit(runUICmd(ctx, resolveVersion(), os.Args[2:], os.Stdout, os.Stderr))
	case "report":
		if handled, err := runReportCmd(os.Args[2:], os.Stdout, os.Stderr); handled {
			runOrExit(err)
			break
		}
		fs := flag.NewFlagSet("report", flag.ExitOnError)
		jsonOut := fs.String("json", "", "Path to export JSON telemetry report")
		htmlOut := fs.String("html", "", "Path to export HTML report")
		_ = fs.Parse(os.Args[2:])

		pass := loadPassword()
		rep := report.NewReport(resolveVersion())
		client, ctx := docker.NewClient(), context.Background()

		cat := activeCatalog()
		topos := fs.Args()
		if len(topos) == 0 {
			topos = defaultReportTargets(cat)
		}

		var mu sync.Mutex
		steps := make([]runner.Step, 0, len(topos))
		for _, name := range topos {
			n := name
			steps = append(steps, runner.Step{
				Name: "verify-" + n,
				Run: func(sCtx context.Context) error {
					vType, ctr, err := resolveVerifierTarget(sCtx, client, cat, n)
					if err != nil {
						return err
					}
					v, err := dbclient.NewVerifier(vType, dbclient.Config{Name: n, ClusterType: vType, Container: ctr, Password: pass, Executor: client})
					if err != nil {
						return err
					}
					defer v.Close()
					h, err := v.VerifyCluster(sCtx)
					if h != nil {
						mu.Lock()
						rep.AddCluster(h)
						mu.Unlock()
					}
					return err
				},
			})
		}
		results, _ := runner.NewPipeline(steps...).Run(ctx)
		for _, res := range results {
			rep.AddStep(res)
		}

		rep.ComputeSummary()

		if *jsonOut != "" {
			if err := rep.SaveJSON(*jsonOut); err != nil {
				fmt.Fprintf(os.Stderr, "Error saving JSON report: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("JSON report saved to %s\n", *jsonOut)
		}
		if *htmlOut != "" {
			if err := rep.SaveHTML(*htmlOut); err != nil {
				fmt.Fprintf(os.Stderr, "Error saving HTML report: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("HTML report saved to %s\n", *htmlOut)
		}

		if *jsonOut == "" && *htmlOut == "" {
			data, _ := rep.ToJSON()
			fmt.Println(string(data))
		}
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
}

func defaultReportTargets(cat *catalog.Catalog) []string {
	envs := cat.Filter("", "", true, false)
	targets := make([]string, 0, len(envs))
	for _, e := range envs {
		targets = append(targets, e.ID)
	}
	return targets
}

func runReportCmd(args []string, stdout, stderr io.Writer) (bool, error) {
	for i := 0; i < len(args); i++ {
		if args[i] == "--" {
			break
		} else if args[i] == "-h" || args[i] == "--help" {
			fmt.Fprintln(stdout, "Usage: mdb report [env...] [--json PATH] [--html PATH] [--aggregate] [--reports-dir DIR]")
			return true, nil
		} else if args[i] == "--json" || args[i] == "-json" || args[i] == "--html" || args[i] == "-html" || args[i] == "--reports-dir" || args[i] == "-reports-dir" {
			i++
		}
	}
	return runReportAggregateCmd(args, stdout, stderr)
}

func runReportAggregateCmd(args []string, stdout, stderr io.Writer) (bool, error) {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jOut, hOut := fs.String("json", "", "JSON report output path"), fs.String("html", "", "HTML report output path")
	agg, dir := fs.Bool("aggregate", false, "Aggregate offline HTML/JSON reports"), fs.String("reports-dir", "reports", "Offline reports directory")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return true, nil
		}
		return true, err
	}
	if !*agg {
		return false, nil
	}
	res, err := report.AggregateOffline(*dir, *hOut, *jOut)
	if err != nil {
		return true, err
	}
	fmt.Fprintf(stdout, "Aggregated Report: %s\n", res.OutHTML)
	if res.LatestHTML != "" {
		fmt.Fprintf(stdout, "Latest Report:     %s\n", res.LatestHTML)
	}
	return true, nil
}

func loadPassword() string {
	if cfg, err := config.Load(""); err == nil && cfg != nil {
		return cfg.RootPassword
	}
	return config.DefaultConfig().RootPassword
}

func defaultContainer(topo string) string {
	if env, ok := activeCatalog().Lookup(topo); ok && env.Container != "" {
		return env.Container
	}
	return "mariadb-11.4"
}

func runPKICmd(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("Usage: mdb pki <generate|gen|verify> [topology] [--dir <dir>] [--force] [--chown <uid:gid>]")
	}
	action := strings.ToLower(args[0])
	dir, topo, chownSpec, chownSet, force := "ssl", "all", "", false, false
	for i := 1; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--dir" && i+1 < len(args):
			dir = args[i+1]
			i++
		case strings.HasPrefix(arg, "--dir="):
			dir = strings.TrimPrefix(arg, "--dir=")
		case arg == "--chown" && i+1 < len(args):
			chownSpec, chownSet = args[i+1], true
			i++
		case strings.HasPrefix(arg, "--chown="):
			chownSpec, chownSet = strings.TrimPrefix(arg, "--chown="), true
		case arg == "--dir", arg == "--chown":
			return fmt.Errorf("Error: %s requires a value", arg)
		case arg == "--force" || arg == "-f":
			force = true
		case strings.HasPrefix(arg, "-"):
			return fmt.Errorf("Error: unknown PKI flag: %s", arg)
		default:
			topo = arg
		}
	}
	if chownSet {
		if action == "verify" {
			return fmt.Errorf("Error: --chown is only supported with generate/gen")
		}
		if _, _, err := pki.ParseOwner(chownSpec); err != nil {
			return fmt.Errorf("Error: %v", err)
		}
	}
	engine := pki.NewPKIEngine(dir)
	switch action {
	case "generate", "gen":
		msg := "generated"
		if !force {
			if ok, err := engine.VerifyTopologyCerts(topo); ok && err == nil {
				msg = "already valid"
			}
		}
		if msg == "generated" {
			if err := engine.GenerateTopologyCerts(topo); err != nil {
				return fmt.Errorf("Error: %v", err)
			}
		}
		if chownSet {
			if err := engine.ChownTopologyCerts(topo, chownSpec); err != nil {
				return fmt.Errorf("Error: %v", err)
			}
		}
		fmt.Fprintf(stdout, "Certificates for %s %s in %s\n", topo, msg, dir)
		return nil
	case "verify":
		if ok, err := engine.VerifyTopologyCerts(topo); !ok || err != nil {
			return fmt.Errorf("Verify failed: %v", err)
		}
		fmt.Fprintf(stdout, "Certificates for %s are valid in %s\n", topo, dir)
		return nil
	default:
		return fmt.Errorf("Unknown PKI action: %s\nUsage: mdb pki <generate|gen|verify> [topology] [--dir <dir>] [--force] [--chown <uid:gid>]", action)
	}
}
