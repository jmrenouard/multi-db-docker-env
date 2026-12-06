package webui

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
)

func TestJobStoreConcurrency(t *testing.T) {
	st := newJobStore(func(s string) string { return strings.ReplaceAll(s, "pw123", "[REDACTED]") })
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			e, err := st.create("job", nil, func(c *jobEntry) {
				c.Dataset, c.Logs = fmt.Sprintf("ds-%d", n), []string{"init pw123"}
			})
			if err != nil {
				t.Errorf("create: %v", err)
				return
			}
			st.appendLogs(e.ID, true, "step pw123", "", "done")
			_ = st.list("job")
			_, _ = st.get("job", e.ID)
			st.finish(e.ID, "succeeded", 0, "", func(c *jobEntry) { c.NodesVerified = []string{"n1"} })
		}(i)
	}
	wg.Wait()
	if got := len(st.list("job")); got != 20 {
		t.Fatalf("got %d jobs, want 20", got)
	}
}

func TestJobStoreLogsRedactionAndCap(t *testing.T) {
	st := newJobStore(func(s string) string { return strings.ReplaceAll(s, "secret", "[REDACTED]") })
	st.maxLogs = 3
	e, err := st.create("catjob", nil, func(c *jobEntry) { c.Logs = []string{"seed secret"} })
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if initGot, _ := st.get("catjob", e.ID); !slices.Equal(initGot.Logs, []string{"seed [REDACTED]"}) {
		t.Fatalf("initial log: %#v", initGot.Logs)
	}
	st.appendLogs(e.ID, true, "l1", " ", "l2 secret", "l3", "l4")
	st.finish(e.ID, "failed", 2, "bad secret", nil)
	got, ok := st.get("catjob", e.ID)
	if !ok {
		t.Fatalf("missing %s", e.ID)
	}
	if !slices.Equal(got.Logs, []string{"l2 [REDACTED]", "l3", "l4"}) {
		t.Fatalf("logs: %#v", got.Logs)
	}
	if got.Status != "failed" || got.Error != "bad [REDACTED]" || got.ExitCode != 2 || got.FinishedAt == "" {
		t.Fatalf("finish: %+v", got)
	}
}

func TestJobStoreRetentionAndIsolation(t *testing.T) {
	st := newJobStore(nil)
	st.maxJobs = 3
	var ids []string
	for i := 0; i < 5; i++ {
		e, err := st.create("ops", nil, func(c *jobEntry) { c.Env = "innodb" })
		if err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
		ids = append(ids, e.ID)
	}
	list := st.list("ops")
	if len(list) != 3 || !slices.Equal([]string{list[0].ID, list[1].ID, list[2].ID}, []string{ids[4], ids[3], ids[2]}) {
		t.Fatalf("order: %+v", list)
	}
	if !st.any("ops", func(c *jobEntry) bool { return c.Env == "innodb" }) || st.any("ops", func(c *jobEntry) bool { return c.Env == "none" }) {
		t.Fatal("any() mismatch")
	}
	if _, ok := st.get("ops", ids[0]); ok {
		t.Fatalf("evicted %s", ids[0])
	}
	if _, ok := st.get("job", ids[4]); ok {
		t.Fatalf("prefix leak %s", ids[4])
	}
	got, _ := st.get("ops", ids[4])
	got.Logs = append(got.Logs, "mutated")
	if ag, _ := st.get("ops", ids[4]); len(ag.Logs) != 0 {
		t.Fatalf("clone Logs: %#v", ag.Logs)
	}
	busy := func(c *jobEntry) error {
		if c.Dataset == "emp" && c.Status == "running" {
			return fmt.Errorf("busy")
		}
		return nil
	}
	ds, err := st.create("job", busy, func(c *jobEntry) { c.Dataset = "emp" })
	if err != nil {
		t.Fatalf("ds create: %v", err)
	}
	if _, err := st.create("job", busy, nil); err == nil {
		t.Fatal("want conflict")
	}
	st.finish(ds.ID, "succeeded", 0, "", func(c *jobEntry) { c.NodesVerified = []string{"n1"} })
	gd, _ := st.get("job", ds.ID)
	gd.NodesVerified[0] = "mutated"
	if ag, _ := st.get("job", ds.ID); !slices.Equal(ag.NodesVerified, []string{"n1"}) {
		t.Fatalf("clone NodesVerified: %#v", ag.NodesVerified)
	}
	if _, err := st.create("job", busy, func(c *jobEntry) { c.Dataset = "emp" }); err != nil {
		t.Fatalf("recreate: %v", err)
	}
}

func TestServerZeroValueJobStoreIsolation(t *testing.T) {
	s1, s2 := &Server{}, &Server{}
	e, err := s1.jobStore().create("job", nil, func(c *jobEntry) { c.Dataset = "sakila" })
	if err != nil {
		t.Fatalf("s1: %v", err)
	}
	if got := s1.snapshotJobs(); len(got) != 1 || got[0].ID != e.ID {
		t.Fatalf("s1: %+v", got)
	}
	if got := s2.snapshotJobs(); len(got) != 0 {
		t.Fatalf("s2: %+v", got)
	}
}
