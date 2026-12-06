package webui

import (
	"fmt"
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
			e, err := st.create("job", nil, func(cur *jobEntry) {
				cur.Dataset, cur.Logs = fmt.Sprintf("ds-%d", n), []string{"init pw123"}
			})
			if err != nil {
				t.Errorf("create failed: %v", err)
				return
			}
			st.appendLogs(e.ID, true, "step pw123", "", "done")
			_ = st.list("job")
			_, _ = st.get("job", e.ID)
			st.finish(e.ID, "succeeded", 0, "", func(cur *jobEntry) { cur.NodesVerified = []string{"n1"} })
		}(i)
	}
	wg.Wait()
	if got := len(st.list("job")); got != 20 {
		t.Fatalf("expected 20 jobs, got %d", got)
	}
}

func TestJobStoreLogsRedactionAndCap(t *testing.T) {
	st := newJobStore(func(s string) string { return strings.ReplaceAll(s, "secret", "[REDACTED]") })
	st.maxLogs = 3
	e, err := st.create("catjob", nil, func(cur *jobEntry) { cur.Logs = []string{"seed secret"} })
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	st.appendLogs(e.ID, true, "l1", " ", "l2 secret", "l3", "l4")
	st.finish(e.ID, "failed", 2, "bad secret", nil)
	got, ok := st.get("catjob", e.ID)
	if !ok {
		t.Fatalf("expected job %s", e.ID)
	}
	if len(got.Logs) != 3 || got.Logs[0] != "l2 [REDACTED]" || got.Logs[2] != "l4" {
		t.Fatalf("unexpected logs: %#v", got.Logs)
	}
	if got.Error != "bad [REDACTED]" || got.ExitCode != 2 || got.FinishedAt == "" {
		t.Fatalf("unexpected finish state: %+v", got)
	}
}

func TestJobStoreRetentionConflictCloneAndPrefixIsolation(t *testing.T) {
	st := newJobStore(nil)
	st.maxJobs = 3
	var ids []string
	for i := 0; i < 5; i++ {
		e, err := st.create("ops", nil, func(cur *jobEntry) { cur.Env = "innodb" })
		if err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
		ids = append(ids, e.ID)
	}
	list := st.list("ops")
	if len(list) != 3 || list[0].ID != ids[4] || list[2].ID != ids[2] {
		t.Fatalf("unexpected retained order: %+v", list)
	}
	if _, ok := st.get("ops", ids[0]); ok {
		t.Fatalf("expected evicted job %s to be removed", ids[0])
	}
	if _, ok := st.get("job", ids[4]); ok {
		t.Fatalf("expected prefix isolation for %s", ids[4])
	}

	got, _ := st.get("ops", ids[4])
	got.Logs = append(got.Logs, "mutated")
	if again, _ := st.get("ops", ids[4]); len(again.Logs) != 0 {
		t.Fatalf("expected defensive copy, got %#v", again.Logs)
	}

	dsConflict := func(cur *jobEntry) error {
		if cur.Dataset == "employees" && cur.Status == "running" {
			return fmt.Errorf("busy")
		}
		return nil
	}
	ds, err := st.create("job", dsConflict, func(cur *jobEntry) { cur.Dataset = "employees" })
	if err != nil {
		t.Fatalf("initial dataset create failed: %v", err)
	}
	if _, err := st.create("job", dsConflict, nil); err == nil {
		t.Fatal("expected conflict error while running")
	}
	st.finish(ds.ID, "succeeded", 0, "", nil)
	if _, err := st.create("job", dsConflict, func(cur *jobEntry) { cur.Dataset = "employees" }); err != nil {
		t.Fatalf("expected create after finish to succeed: %v", err)
	}
}

func TestServerZeroValueJobStoreIsolation(t *testing.T) {
	s1, s2 := &Server{}, &Server{}
	e, err := s1.jobStore().create("job", nil, func(cur *jobEntry) { cur.Dataset = "sakila" })
	if err != nil {
		t.Fatalf("s1 create: %v", err)
	}
	if got := s1.snapshotJobs(); len(got) != 1 || got[0].ID != e.ID {
		t.Fatalf("unexpected s1 snapshot: %+v", got)
	}
	if got := s2.snapshotJobs(); len(got) != 0 {
		t.Fatalf("expected isolated empty s2 snapshot, got %+v", got)
	}
}
