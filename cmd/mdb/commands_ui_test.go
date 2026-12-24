package main

import (
	"testing"

	"github.com/jmrenouard/multi-db-docker-env/pkg/catalog"
)

func TestParseUIArgs(t *testing.T) {
	cat := catalog.DefaultCatalog()
	if opts, err := parseUIArgs(nil, cat); err != nil || opts.Port != 8090 || opts.Env != "" {
		t.Fatalf("defaults: %+v err=%v", opts, err)
	}
	for _, env := range []string{"innodb", "innodb97", "galera", "patroni", "postgres18", "postgres19"} {
		if opts, err := parseUIArgs([]string{env, "--port", "9090"}, cat); err != nil || opts.Env != env || opts.Port != 9090 {
			t.Fatalf("%s: %+v err=%v", env, opts, err)
		}
	}
	for _, bad := range [][]string{{"--port", "0"}, {"--port", "70000"}, {"mysql57"}, {"bogus-env"}} {
		if _, err := parseUIArgs(bad, cat); err == nil {
			t.Fatalf("expected error for %v", bad)
		}
	}
}
