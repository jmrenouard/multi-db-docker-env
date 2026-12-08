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
	"strings"
	"text/tabwriter"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
	"github.com/jmrenouard/multi-db-docker-env/pkg/config"
	"github.com/jmrenouard/multi-db-docker-env/pkg/dbclient"
	"github.com/jmrenouard/multi-db-docker-env/pkg/docker"
	"github.com/jmrenouard/multi-db-docker-env/pkg/topology"
)

// EnvironmentStatus reports unified status, node counts, and containers for mdb status <env>.
type EnvironmentStatus struct {
	Env           string                   `json:"env"`
	Category      string                   `json:"category"`
	Engine        string                   `json:"engine"`
	Status        string                   `json:"status"`
	NodesActive   int                      `json:"nodes_active"`
	NodesExpected int                      `json:"nodes_expected"`
	Containers    []docker.ContainerStatus `json:"containers"`
	Details       map[string]any           `json:"details,omitempty"`
}

func loadPasswordWarn(stderr io.Writer) string {
	if _, err := os.Stat(".env"); err != nil && strings.TrimSpace(os.Getenv("DB_ROOT_PASSWORD")) == "" && stderr != nil {
		fmt.Fprintf(stderr, "Warning: .env not found; using default password %q.\n", config.DefaultConfig().RootPassword)
	}
	return loadPassword()
}

var streamCommand = func(ctx context.Context, extraEnv []string, stdin io.Reader, stdout, stderr io.Writer, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	if merged := docker.MergeEnv(os.Environ(), extraEnv, name); len(merged) > 0 {
		cmd.Env = merged
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	return cmd.Run()
}

func renderStatusTable(w io.Writer, items []docker.ContainerStatus) {
	if len(items) == 0 {
		fmt.Fprintln(w, "No active containers found.")
		return
	}
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "NAME\tSERVICE\tSTATE\tSTATUS\tPORTS\tCOMPOSE_FILE")
	for _, it := range items {
		p := it.Ports
		if p == "" {
			p = "-"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n", it.Name, it.Service, it.State, it.Status, p, it.File)
	}
	_ = tw.Flush()
}

func writeStatusItems(w io.Writer, items []docker.ContainerStatus, asJSON bool) error {
	if !asJSON {
		renderStatusTable(w, items)
		return nil
	}
	if items == nil {
		items = []docker.ContainerStatus{}
	}
	b, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintln(w, string(b))
	return nil
}

func isContainerRunning(it docker.ContainerStatus) bool {
	return strings.EqualFold(it.State, "running") || strings.HasPrefix(strings.ToLower(it.Status), "up")
}

func pickPrimaryContainer(items []docker.ContainerStatus) (docker.ContainerStatus, bool) {
	var fb *docker.ContainerStatus
	for i := range items {
		it := items[i]
		if !isContainerRunning(it) {
			continue
		}
		if fb == nil {
			fb = &it
		}
		if it.Service != "traefik" && !strings.HasPrefix(it.Service, "haproxy") && !strings.HasPrefix(it.Service, "etcd") {
			return it, true
		}
	}
	if fb != nil {
		return *fb, true
	}
	return docker.ContainerStatus{}, false
}

func matchEnvStatusContainers(env catalog.Environment, items []docker.ContainerStatus) ([]docker.ContainerStatus, int, int, string) {
	filtered := []docker.ContainerStatus{}
	if env.Category == catalog.CategoryStandalone {
		active, primary := 0, ""
		for _, it := range items {
			if it.Service == env.ID || it.Name == env.Container || it.Service == "traefik" {
				filtered = append(filtered, it)
				if it.Service != "traefik" && isContainerRunning(it) {
					active++
					if primary == "" {
						primary = it.Name
					}
				}
			}
		}
		return filtered, active, 1, primary
	}
	nodes, proxies := map[string]bool{}, map[string]bool{}
	for _, n := range env.Nodes {
		nodes[n.ID], nodes[n.Container] = true, true
	}
	for _, p := range env.Proxies {
		proxies[p.Name], proxies[p.Container] = true, true
	}
	if env.Container != "" && !proxies[env.Container] {
		nodes[env.Container] = true
	}
	expected := max(len(env.Nodes), 1)
	active, primary, verifierCtr := 0, "", ""
	for _, it := range items {
		filtered = append(filtered, it)
		isNode := nodes[it.Name] || nodes[it.Service]
		if len(env.Nodes) == 0 && len(env.Proxies) == 0 && env.Container == "" {
			isNode = it.Service != "traefik" && !strings.HasPrefix(it.Service, "haproxy") && !strings.HasPrefix(it.Service, "etcd")
		}
		if isContainerRunning(it) {
			if env.Container != "" && (it.Name == env.Container || it.Service == env.Container) {
				verifierCtr = it.Name
			}
			if isNode {
				active++
				if primary == "" || (env.Container != "" && (it.Name == env.Container || it.Service == env.Container)) {
					primary = it.Name
				}
			}
		}
	}
	if verifierCtr == "" {
		verifierCtr = primary
	}
	return filtered, active, expected, verifierCtr
}

func buildEnvStatus(ctx context.Context, client *docker.Client, env catalog.Environment) (EnvironmentStatus, error) {
	items, err := client.ComposePSStatus(ctx, env.ComposeFiles)
	if err != nil {
		return EnvironmentStatus{}, err
	}
	filtered, active, expected, verifierCtr := matchEnvStatusContainers(env, items)
	st := EnvironmentStatus{
		Env: env.ID, Category: env.Category, Engine: env.Engine, Status: "stopped",
		NodesActive: active, NodesExpected: expected, Containers: filtered,
	}
	anyUp := false
	for _, it := range filtered {
		if (env.Category != catalog.CategoryStandalone || it.Service != "traefik") && isContainerRunning(it) {
			anyUp = true
			break
		}
	}
	if !anyUp {
		return st, nil
	}
	if active == 0 {
		st.Status = "unhealthy"
		return st, nil
	}
	st.Status = "healthy"
	if active < expected {
		st.Status = "degraded"
	}
	if verifierCtr != "" {
		vType := env.ID
		mkCfg := func(t string) dbclient.Config {
			return dbclient.Config{Name: env.ID, ClusterType: t, Container: verifierCtr, Password: loadPassword(), Executor: client}
		}
		v, err := dbclient.NewVerifier(vType, mkCfg(vType))
		if err != nil {
			vType = env.Engine
			if vType == "percona" {
				vType = "mysql"
			}
			v, err = dbclient.NewVerifier(vType, mkCfg(vType))
		}
		if err == nil {
			defer v.Close()
			if health, vErr := v.VerifyCluster(ctx); vErr == nil && health != nil {
				if health.Status != dbclient.StatusHealthy {
					st.Status = strings.ToLower(string(health.Status))
					if health.NodesActive > 0 && health.NodesActive < st.NodesActive && !(health.NodesActive == 1 && st.NodesExpected > 1 && health.NodesExpected <= 1) {
						st.NodesActive = health.NodesActive
					}
				}
				st.Details = map[string]any{"verifier": vType, "cluster_status": string(health.Status)}
				for k, val := range health.Details {
					st.Details[k] = val
				}
			} else if vErr != nil {
				st.Details = map[string]any{"verifier": vType, "verifier_error": vErr.Error()}
				if st.Status == "healthy" {
					st.Status = "degraded"
				}
			}
		}
	}
	return st, nil
}

func writeStatusEnv(w io.Writer, st EnvironmentStatus, asJSON bool) error {
	if asJSON {
		if st.Containers == nil {
			st.Containers = []docker.ContainerStatus{}
		}
		b, err := json.MarshalIndent(st, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(w, string(b))
		return nil
	}
	fmt.Fprintf(w, "Environment: %s (%s, %s)\nStatus: %s (%d/%d nodes active)\n", st.Env, st.Category, st.Engine, st.Status, st.NodesActive, st.NodesExpected)
	if msg, ok := st.Details["verifier_error"].(string); ok && msg != "" {
		fmt.Fprintf(w, "Verifier: %s\n", msg)
	}
	fmt.Fprintln(w)
	renderStatusTable(w, st.Containers)
	return nil
}

func runStatusCmd(ctx context.Context, client *docker.Client, cat *catalog.Catalog, args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	jsonF := fs.Bool("json", false, "")
	flags, pos := splitFlagsAndArgs(args, map[string]bool{"json": true})
	if help, err := parseFlagHelp(fs, flags, stdout, "Usage: mdb status [env|all] [--json]"); err != nil || help {
		return err
	}
	target := ""
	if len(pos) > 0 {
		target = pos[0]
	}
	if target != "" && !strings.EqualFold(target, "all") {
		if env, ok := cat.Lookup(target); ok {
			if env.Status == catalog.StatusEOL {
				return checkEOLError(env)
			}
			st, err := buildEnvStatus(ctx, client, env)
			if err != nil {
				return err
			}
			return writeStatusEnv(stdout, st, *jsonF)
		}
		if topo, err := topology.DefaultRegistry().Get(target); err == nil {
			items, err := client.ComposePSStatus(ctx, topo.ComposeFiles())
			if err != nil {
				return err
			}
			active := 0
			for _, it := range items {
				if it.Service != "traefik" && isContainerRunning(it) {
					active++
				}
			}
			status := "stopped"
			if active > 0 {
				status = "healthy"
			}
			return writeStatusEnv(stdout, EnvironmentStatus{
				Env: target, Category: catalog.CategoryStandalone, Engine: "multi",
				Status: status, NodesActive: active, NodesExpected: max(active, 1), Containers: items,
			}, *jsonF)
		}
		return fmt.Errorf("unknown environment: %s", target)
	}
	items, err := client.ComposePSStatusAll(ctx, nil)
	if err != nil && len(items) == 0 {
		return err
	}
	return writeStatusItems(stdout, items, *jsonF)
}

func runInfoCmd(ctx context.Context, client *docker.Client, stdout io.Writer) error {
	items, err := client.ComposePSStatusAll(ctx, nil)
	if err != nil && len(items) == 0 {
		return err
	}
	primary, ok := pickPrimaryContainer(items)
	if !ok {
		fmt.Fprintln(stdout, "No active database service is running.")
		return nil
	}
	fmt.Fprintf(stdout, "Active service: %s (container: %s, compose: %s)\n\n", primary.Service, primary.Name, primary.File)
	renderStatusTable(stdout, items)
	if logs, err := client.Logs(ctx, primary.Name, 10); err == nil && strings.TrimSpace(logs) != "" {
		fmt.Fprintf(stdout, "\nRecent logs (%s):\n%s\n", primary.Name, strings.TrimSpace(logs))
	}
	return nil
}

func buildLogsArgs(ctx context.Context, client *docker.Client, cat *catalog.Catalog, args []string) ([]string, error) {
	fs := flag.NewFlagSet("logs", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	tail := fs.Int("tail", 100, "")
	follow := fs.Bool("f", false, "")
	flags, pos := splitFlagsAndArgs(args, map[string]bool{"f": true})
	if err := fs.Parse(flags); err != nil {
		return nil, err
	}
	tailArg := fmt.Sprintf("%d", *tail)
	composeLogs := func(files, profiles, svcs []string) []string {
		cArgs := []string{"compose"}
		for _, f := range files {
			cArgs = append(cArgs, "-f", f)
		}
		for _, p := range profiles {
			cArgs = append(cArgs, "--profile", p)
		}
		cArgs = append(cArgs, "logs", "--tail", tailArg)
		if *follow {
			cArgs = append(cArgs, "-f")
		}
		return append(cArgs, svcs...)
	}
	target := ""
	if len(pos) > 0 {
		target = pos[0]
		if env, ok := cat.Lookup(target); ok {
			if env.Category == catalog.CategoryStandalone {
				return composeLogs(env.ComposeFiles, []string{env.Profile}, []string{env.ID}), nil
			}
			return composeLogs(env.ComposeFiles, nil, nil), nil
		}
		if topo, err := topology.DefaultRegistry().Get(target); err == nil {
			var profiles []string
			if target == "standalone" {
				profiles = []string{"*"}
			}
			return composeLogs(topo.ComposeFiles(), profiles, nil), nil
		}
	} else {
		items, err := client.ComposePSStatusAll(ctx, nil)
		if err != nil && len(items) == 0 {
			return nil, err
		}
		primary, ok := pickPrimaryContainer(items)
		if !ok {
			return nil, errors.New("no running container found")
		}
		target = primary.Name
	}
	dArgs := []string{"logs", "--tail", tailArg}
	if *follow {
		dArgs = append(dArgs, "-f")
	}
	return append(dArgs, target), nil
}

func runLogsCmd(ctx context.Context, client *docker.Client, cat *catalog.Catalog, args []string, stdout io.Writer) error {
	dArgs, err := buildLogsArgs(ctx, client, cat, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(stdout, "Usage: mdb logs [env|svc] [--tail N] [-f]")
			return nil
		}
		return err
	}
	return streamCommand(ctx, nil, nil, stdout, os.Stderr, "docker", dArgs...)
}
