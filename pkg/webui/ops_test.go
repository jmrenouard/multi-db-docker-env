package webui

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

type opsMockRunner struct {
	fn func(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, []byte, int, error)
}

func (m *opsMockRunner) Run(ctx context.Context, stdin []byte, name string, args ...string) ([]byte, []byte, int, error) {
	if m.fn != nil {
		return m.fn(ctx, stdin, name, args...)
	}
	return nil, nil, 0, nil
}

func newOpsTestServer(t *testing.T, r Runner) *Server {
	t.Helper()
	origDir := opsBackupDir
	opsBackupDir = filepath.Join(t.TempDir(), "backups")
	t.Cleanup(func() { opsBackupDir = origDir })
	return NewServer(Config{Env: "innodb", Password: "secret-lab-password", Runner: r})
}

func opsDoReq(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestOpsBackupsListDeleteAndPathSecurity(t *testing.T) {
	srv := newOpsTestServer(t, &opsMockRunner{})
	h := srv.Handler()

	// Missing backup directory returns an empty list without creating the directory.
	rec := opsDoReq(t, h, http.MethodGet, "/api/ops/backups", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on missing dir, got %d: %s", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(opsBackupDir); !os.IsNotExist(err) {
		t.Fatalf("GET /api/ops/backups must not auto-create directory")
	}

	if err := os.MkdirAll(filepath.Join(opsBackupDir, "subdir"), 0755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"innodb_20261201_140000.sql":    "-- sql\n",
		"mongo_20261201_140500.archive": "arc",
		".tmp-backup-123":               "ignore",
		"notes.txt":                     "ignore",
	} {
		if err := os.WriteFile(filepath.Join(opsBackupDir, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	rec = opsDoReq(t, h, http.MethodGet, "/api/ops/backups", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var listResp struct {
		Backups []OpsBackupFile `json:"backups"`
		Jobs    []OpsJob        `json:"jobs"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatal(err)
	}
	if len(listResp.Backups) != 2 {
		t.Fatalf("expected 2 valid backups (ignoring subdir/tmp/txt), got %+v", listResp.Backups)
	}

	// Reject path traversal and bad extensions on delete.
	for _, bad := range []string{"../etc/passwd.sql", `a\b.sql`, "a..b.sql", "bad.txt", ".hidden.sql"} {
		rec = opsDoReq(t, h, http.MethodPost, "/api/ops/backups/delete", map[string]any{"filename": bad, "confirm": true})
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for %q, got %d", bad, rec.Code)
		}
	}
	// Require confirm:true on POST delete.
	rec = opsDoReq(t, h, http.MethodPost, "/api/ops/backups/delete", map[string]any{"filename": "innodb_20261201_140000.sql"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 without confirm, got %d", rec.Code)
	}
	// Delete via REST DELETE and POST delete.
	rec = opsDoReq(t, h, http.MethodDelete, "/api/ops/backups/innodb_20261201_140000.sql", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on DELETE, got %d: %s", rec.Code, rec.Body.String())
	}
	rec = opsDoReq(t, h, http.MethodPost, "/api/ops/backups/delete", map[string]any{"filename": "mongo_20261201_140500.archive", "confirm": true})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on POST delete, got %d: %s", rec.Code, rec.Body.String())
	}
	// Unknown job returns 404.
	rec = opsDoReq(t, h, http.MethodGet, "/api/ops/jobs/ops-999", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown job, got %d", rec.Code)
	}
}
