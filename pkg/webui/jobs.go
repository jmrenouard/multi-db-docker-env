package webui

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

const (
	defaultMaxStoredJobs = 50
	defaultMaxJobLogs    = 200
)

// jobEntry stores unified runtime state for dataset, catalog, and ops jobs.
type jobEntry struct {
	ID, Prefix, Status, StartedAt, FinishedAt, Error string
	Dataset, Env, Action                             string
	Kind, Engine, Database, Filename, Container      string
	ExitCode                                         int
	SizeBytes                                        int64
	Logs, NodesVerified                              []string
}

// jobStore provides thread-safe, bounded, redacted storage for async WebUI jobs.
type jobStore struct {
	mu               sync.RWMutex
	redact           func(string) string
	maxJobs, maxLogs int
	seqs             map[string]int
	order            map[string][]string
	items            map[string]*jobEntry
}

func newJobStore(redact func(string) string) *jobStore {
	return &jobStore{
		redact: redact, maxJobs: defaultMaxStoredJobs, maxLogs: defaultMaxJobLogs,
		seqs: make(map[string]int), order: make(map[string][]string), items: make(map[string]*jobEntry),
	}
}

func (s *Server) jobStore() *jobStore {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.jobs == nil {
		s.jobs = newJobStore(s.redact)
	}
	return s.jobs
}

func (st *jobStore) redactText(text string) string {
	if st.redact != nil {
		return st.redact(text)
	}
	return text
}

func (st *jobStore) create(prefix string, conflict func(*jobEntry) error, init func(*jobEntry)) (jobEntry, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	if conflict != nil {
		for _, id := range st.order[prefix] {
			if e, ok := st.items[id]; ok {
				if err := conflict(e); err != nil {
					return jobEntry{}, err
				}
			}
		}
	}
	st.seqs[prefix]++
	e := &jobEntry{
		ID: fmt.Sprintf("%s-%d", prefix, st.seqs[prefix]), Prefix: prefix, Status: "running",
		StartedAt: time.Now().UTC().Format(time.RFC3339), Logs: []string{}, NodesVerified: []string{},
	}
	if init != nil {
		init(e)
	}
	for i, l := range e.Logs {
		e.Logs[i] = st.redactText(l)
	}
	if st.maxLogs > 0 && len(e.Logs) > st.maxLogs {
		e.Logs = append([]string(nil), e.Logs[len(e.Logs)-st.maxLogs:]...)
	}
	st.items[e.ID] = e
	ord := append(st.order[prefix], e.ID)
	if st.maxJobs > 0 && len(ord) > st.maxJobs {
		evict := len(ord) - st.maxJobs
		for _, oldID := range ord[:evict] {
			delete(st.items, oldID)
		}
		ord = append([]string(nil), ord[evict:]...)
	}
	st.order[prefix] = ord
	return cloneJobEntry(e), nil
}

func (st *jobStore) appendLogs(id string, trimSkipEmpty bool, lines ...string) {
	st.mu.Lock()
	defer st.mu.Unlock()
	e, ok := st.items[id]
	if !ok {
		return
	}
	for _, l := range lines {
		val := st.redactText(l)
		if trimSkipEmpty {
			if val = strings.TrimSpace(val); val == "" {
				continue
			}
		}
		e.Logs = append(e.Logs, val)
	}
	if st.maxLogs > 0 && len(e.Logs) > st.maxLogs {
		e.Logs = append([]string(nil), e.Logs[len(e.Logs)-st.maxLogs:]...)
	}
}

func (st *jobStore) finish(id, status string, code int, errMsg string, extra func(*jobEntry)) {
	st.mu.Lock()
	defer st.mu.Unlock()
	e, ok := st.items[id]
	if !ok {
		return
	}
	e.Status, e.ExitCode, e.Error = status, code, st.redactText(errMsg)
	e.FinishedAt = time.Now().UTC().Format(time.RFC3339)
	if extra != nil {
		extra(e)
	}
}

func (st *jobStore) get(prefix, id string) (jobEntry, bool) {
	st.mu.RLock()
	defer st.mu.RUnlock()
	e, ok := st.items[id]
	if !ok || (prefix != "" && e.Prefix != prefix) {
		return jobEntry{}, false
	}
	return cloneJobEntry(e), true
}

func (st *jobStore) list(prefix string) []jobEntry {
	st.mu.RLock()
	defer st.mu.RUnlock()
	ord := st.order[prefix]
	out := make([]jobEntry, 0, len(ord))
	for i := len(ord) - 1; i >= 0; i-- {
		if e, ok := st.items[ord[i]]; ok {
			out = append(out, cloneJobEntry(e))
		}
	}
	return out
}

func (st *jobStore) any(prefix string, pred func(*jobEntry) bool) bool {
	st.mu.RLock()
	defer st.mu.RUnlock()
	for _, id := range st.order[prefix] {
		if e, ok := st.items[id]; ok && pred(e) {
			return true
		}
	}
	return false
}

func cloneJobEntry(e *jobEntry) jobEntry {
	cp := *e
	cp.Logs, cp.NodesVerified = append([]string{}, e.Logs...), append([]string{}, e.NodesVerified...)
	return cp
}
