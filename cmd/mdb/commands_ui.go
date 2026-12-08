package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
	"github.com/jmrenouard/multi-db-docker-env/pkg/webui"
)

type uiOptions struct {
	Env       string
	Port      int
	StatsPort int
	TestDBDir string
}

func parseUIArgs(args []string, cat *catalog.Catalog) (uiOptions, error) {
	fs := flag.NewFlagSet("ui", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	port := fs.Int("port", 8090, "")
	statsPort := fs.Int("stats-port", 0, "")
	testDB := fs.String("test-db", "test_db", "")
	flags, pos := splitFlagsAndArgs(args, nil)
	if err := fs.Parse(flags); err != nil {
		return uiOptions{}, err
	}
	if *port < 1 || *port > 65535 {
		return uiOptions{}, fmt.Errorf("invalid port %d", *port)
	}
	if *statsPort < 0 || *statsPort > 65535 {
		return uiOptions{}, fmt.Errorf("invalid stats-port %d", *statsPort)
	}
	env := ""
	if len(pos) > 0 {
		env = strings.ToLower(strings.TrimSpace(pos[0]))
		if cat == nil {
			cat = activeCatalog()
		}
		e, ok := cat.Lookup(env)
		if !ok {
			return uiOptions{}, fmt.Errorf("unknown environment %q", env)
		}
		if e.Status == catalog.StatusEOL {
			return uiOptions{}, checkEOLError(e)
		}
		env = e.ID
	}
	return uiOptions{Env: env, Port: *port, StatsPort: *statsPort, TestDBDir: *testDB}, nil
}

func runUICmd(ctx context.Context, ver string, args []string, stdout, stderr io.Writer) error {
	opts, err := parseUIArgs(args, activeCatalog())
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(stdout, "Usage: mdb ui [env] [--port <port>] [--stats-port <port>] [--test-db <dir>]")
			return nil
		}
		return err
	}
	if opts.Env == "" {
		opts.Env = webui.DetectEnv(ctx, nil)
	}
	sigCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	srv := webui.NewServer(webui.Config{
		Env: opts.Env, Version: ver, Port: opts.Port,
		Password: loadPasswordWarn(stderr), TestDBDir: opts.TestDBDir, StatsPort: opts.StatsPort, BaseCtx: sigCtx,
	})
	addr := fmt.Sprintf("127.0.0.1:%d", opts.Port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}
	httpSrv := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 60 * time.Second}
	go func() {
		<-sigCtx.Done()
		shCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shCtx)
	}()
	fmt.Fprintf(stdout, "Serving mdb Web UI (%s) at http://%s (Ctrl+C to stop)\n", opts.Env, ln.Addr().String())
	if err := httpSrv.Serve(ln); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}
