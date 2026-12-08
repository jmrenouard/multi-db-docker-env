package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
	"github.com/jmrenouard/multi-db-docker-env/pkg/config"
	"github.com/jmrenouard/multi-db-docker-env/pkg/docker"
	"github.com/jmrenouard/multi-db-docker-env/pkg/topology"
)

func printUsage(w io.Writer) {
	fmt.Fprint(w, `Usage: mdb <command> [options]

Lifecycle:
  up <env> | start [env]        Start profile or cluster (rejects EOL; default: mariadb114)
  setup <env>                   Run topology setup script (no-op if none required)
  down [env|all] | stop [env]   Stop specified env or all active containers
  status [env|all] [--json]     Show active containers and status (or info for logs)
  logs [env|svc] [flags]        Stream or tail logs (--tail N, -f)

Client, Diagnostics & Operations:
  catalog [flags]               List environments (--category, --engine, --eol, --all, --json)
                                Aliases: list, envs, environments, topologies
  interactive | wizard          Bilingual wizard (-a/--auto, -i/--interactive, -l en|fr)
  client [env] | mycnf          Open DB shell or backup/write ~/.my.cnf (0600)
  ui [env] [flags]              Launch Web UI (--port, --stats-port, --test-db)
  lint | test <env> [--suite]   Validate configs or verify health (+ integration suite)
  bench <env> [flags]           Run benchmark (--workload, --threads, --duration, --json)
  report [env...] [flags]       Verify health (--json PATH, --html PATH, --aggregate, --reports-dir)
  pki <gen|verify> [topo]       Manage TLS certs (--dir, --force, --chown UID:GID)
  images <list|build|pull|check> | config [--env PATH] | doctor | profiles
  inject <employees|sakila> [env] | backup/restore <galera|repli> [--physical]
  audit <galera|innodb|repli|all> | clean <galera|repli|ssl|data|reports|all> | version | help
`)
}

func activeCatalog() *catalog.Catalog { return catalog.DefaultCatalog() }

func resolveDefaultEnv() string {
	if v := strings.TrimSpace(os.Getenv("DEFAULT_SERVICE")); v != "" {
		return v
	}
	if f, err := os.Open(".env"); err == nil {
		defer f.Close()
		if m, err := config.ParseEnvReader(f); err == nil {
			for _, k := range []string{"DEFAULT_SERVICE", "DEFAULT_DB"} {
				if v := strings.TrimSpace(m[k]); v != "" {
					return v
				}
			}
		}
	}
	return "mariadb114"
}

func splitFlagsAndArgs(args []string, boolFlags map[string]bool) (flags, pos []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && a != "-" {
			flags = append(flags, a)
			if name := strings.TrimLeft(a, "-"); !strings.Contains(name, "=") && !boolFlags[name] && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
		} else {
			pos = append(pos, a)
		}
	}
	return flags, pos
}

func checkEOLError(env catalog.Environment) error {
	return fmt.Errorf("decommissioned environment %q (%s) reached EOL on %s; use: %s",
		env.ID, env.Description, env.EOLDate, env.Replacement)
}

func parseFlagHelp(fs *flag.FlagSet, args []string, stdout io.Writer, usage string) (bool, error) {
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(stdout, usage)
			return true, nil
		}
		return false, err
	}
	return false, nil
}

func runCatalogCmd(args []string, cat *catalog.Catalog, stdout io.Writer) error {
	fs := flag.NewFlagSet("catalog", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	catF := fs.String("category", "", "")
	engF := fs.String("engine", "", "")
	eolF := fs.Bool("eol", false, "")
	allF := fs.Bool("all", false, "")
	jsonF := fs.Bool("json", false, "")
	flags, _ := splitFlagsAndArgs(args, map[string]bool{"eol": true, "all": true, "json": true})
	if help, err := parseFlagHelp(fs, flags, stdout, "Usage: mdb catalog [--category <cat>] [--engine <eng>] [--eol] [--all] [--json]"); err != nil || help {
		return err
	}
	if c := strings.TrimSpace(*catF); c != "" && !strings.EqualFold(c, catalog.CategoryStandalone) && !strings.EqualFold(c, catalog.CategoryCluster) {
		return fmt.Errorf("invalid category %q (expected standalone or cluster)", c)
	}
	envs := cat.Filter(*catF, *engF, !*eolF || *allF, *eolF || *allF)
	if *jsonF {
		out, err := catalog.RenderJSON(envs)
		if err != nil {
			return err
		}
		fmt.Fprintln(stdout, out)
		return nil
	}
	fmt.Fprint(stdout, catalog.RenderTable(envs))
	return nil
}

func runUpCmd(ctx context.Context, client *docker.Client, cat *catalog.Catalog, target string) error {
	if env, ok := cat.Lookup(target); ok {
		if env.Status == catalog.StatusEOL {
			return checkEOLError(env)
		}
		if env.Category == catalog.CategoryStandalone {
			t, err := topology.DefaultRegistry().Get("standalone")
			if err != nil {
				return err
			}
			if st, ok := t.(*topology.StandaloneTopology); ok {
				return st.UpProfile(ctx, client, env.ID)
			}
			return t.Up(ctx, client)
		}
	}
	topo, err := topology.DefaultRegistry().Get(target)
	if err != nil {
		return err
	}
	return topo.Up(ctx, client)
}

func runDownCmd(ctx context.Context, client *docker.Client, cat *catalog.Catalog, target string) error {
	t := strings.TrimSpace(target)
	if t == "" || strings.EqualFold(t, "all") {
		return client.ComposeDownAll(ctx, nil, docker.ProjectName())
	}
	if env, ok := cat.Lookup(t); ok && env.Category == catalog.CategoryStandalone {
		return client.ComposeDownProfiles(ctx, env.ComposeFiles, []string{env.Profile}, true)
	}
	topo, err := topology.DefaultRegistry().Get(t)
	if err != nil {
		return err
	}
	return topo.Down(ctx, client)
}
