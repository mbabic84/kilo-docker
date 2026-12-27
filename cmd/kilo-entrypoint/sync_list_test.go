package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildSyncFileRowsStatuses(t *testing.T) {
	syncedContent := "same"
	changedContent := "local version"
	rawContent := "raw"

	docs := []document{
		{DocumentID: "doc-synced", ContentHash: computeLocalHash([]byte(syncedContent)), Metadata: map[string]string{"local_path": "rules/synced.md"}},
		{DocumentID: "doc-changed", ContentHash: computeLocalHash([]byte("remote version")), Metadata: map[string]string{"local_path": "rules/changed.md"}},
		{DocumentID: "doc-remote", ContentHash: "remote-only-hash", Metadata: map[string]string{"local_path": "rules/remote.md"}},
		{DocumentID: "doc-raw", ContentHash: computeLocalHash([]byte(rawContent)), Metadata: map[string]string{"local_path": "rules//raw.md"}},
		{DocumentID: "doc-other", ContentHash: "h", Metadata: map[string]string{"local_path": "notes.txt"}},
		{DocumentID: "doc-bak", ContentHash: "h", Metadata: map[string]string{"local_path": "rules/ignored.md.bak-2026"}},
		{DocumentID: "doc-empty", ContentHash: "h", Metadata: map[string]string{"local_path": ""}},
	}

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	writeTestFile(t, cfgDir, "rules/synced.md", syncedContent)
	writeTestFile(t, cfgDir, "rules/changed.md", changedContent)
	writeTestFile(t, cfgDir, "rules/raw.md", rawContent)
	writeTestFile(t, cfgDir, "rules/local-only.md", "local only")
	writeTestFile(t, cfgDir, "notes.txt", "non-synced")

	rows, err := s.buildSyncFileRows(false)
	if err != nil {
		t.Fatalf("buildSyncFileRows error: %v", err)
	}

	want := []struct {
		path   string
		status string
	}{
		{"rules/changed.md", syncStatusChanged},
		{"rules/local-only.md", syncStatusLocalOnly},
		{"rules/raw.md", syncStatusSynced},
		{"rules/remote.md", syncStatusRemoteOnly},
		{"rules/synced.md", syncStatusSynced},
	}
	if len(rows) != len(want) {
		t.Fatalf("got %d rows, want %d: %+v", len(rows), len(want), rows)
	}
	for i := range want {
		if rows[i].path != want[i].path || rows[i].status != want[i].status {
			t.Errorf("row[%d] = {%q, %q}, want {%q, %q}", i, rows[i].path, rows[i].status, want[i].path, want[i].status)
		}
		if want[i].status == syncStatusRemoteOnly {
			if rows[i].size != "-" || rows[i].modified != "-" {
				t.Errorf("row[%d] remote-only size/modified = %q/%q, want -/-", i, rows[i].size, rows[i].modified)
			}
		} else if rows[i].size == "-" || rows[i].modified == "-" {
			t.Errorf("row[%d] local size/modified = %q/%q, want values", i, rows[i].size, rows[i].modified)
		}
	}
}

func TestBuildSyncFileRowsHumanReadableSize(t *testing.T) {
	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: nil})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	writeTestFile(t, cfgDir, "rules/big.md", strings.Repeat("x", 2048))

	rows, err := s.buildSyncFileRows(true)
	if err != nil {
		t.Fatalf("buildSyncFileRows error: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	if rows[0].path != "rules/big.md" || rows[0].status != syncStatusLocalOnly {
		t.Errorf("row = %+v, want rules/big.md local-only", rows[0])
	}
	if rows[0].size != "2.0 KiB" {
		t.Errorf("size = %q, want 2.0 KiB", rows[0].size)
	}
}

func TestFormatSyncFileRowIncludesStatus(t *testing.T) {
	line := formatSyncFileRow(syncFileRow{
		path:     "rules/a.md",
		status:   syncStatusLocalOnly,
		size:     "5 B",
		modified: "2026-01-01 00:00",
	})
	if !strings.Contains(line, "rules/a.md") {
		t.Errorf("formatted row missing path: %q", line)
	}
	if !strings.Contains(line, "local-only") {
		t.Errorf("formatted row missing status: %q", line)
	}
}

func TestBuildSyncFileRowsSortsDuplicatesByStatus(t *testing.T) {
	docs := []document{
		{DocumentID: "doc-dup-synced", ContentHash: computeLocalHash([]byte("local version")), Metadata: map[string]string{"local_path": "rules/dup.md"}},
		{DocumentID: "doc-dup-changed", ContentHash: computeLocalHash([]byte("remote version")), Metadata: map[string]string{"local_path": "rules/dup.md"}},
	}

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	writeTestFile(t, cfgDir, "rules/dup.md", "local version")

	rows, err := s.buildSyncFileRows(false)
	if err != nil {
		t.Fatalf("buildSyncFileRows error: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2: %+v", len(rows), rows)
	}
	if rows[0].path != "rules/dup.md" || rows[0].status != syncStatusChanged {
		t.Errorf("row[0] = {%q, %q}, want {rules/dup.md, changed}", rows[0].path, rows[0].status)
	}
	if rows[1].path != "rules/dup.md" || rows[1].status != syncStatusSynced {
		t.Errorf("row[1] = {%q, %q}, want {rules/dup.md, synced}", rows[1].path, rows[1].status)
	}
}

func TestBuildSyncFileRowsErrors(t *testing.T) {
	t.Run("collection listing fails", func(t *testing.T) {
		s, _ := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		})
		if _, err := s.buildSyncFileRows(false); err == nil {
			t.Fatal("expected error when collection listing fails")
		}
	})

	t.Run("document listing fails", func(t *testing.T) {
		s, _ := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == "GET" && r.URL.Path == "/collections":
				_ = json.NewEncoder(w).Encode(collectionsResponse{
					Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
				})
			default:
				w.WriteHeader(http.StatusInternalServerError)
			}
		})
		if _, err := s.buildSyncFileRows(false); err == nil {
			t.Fatal("expected error when document listing fails")
		}
	})

	t.Run("local listing fails", func(t *testing.T) {
		s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == "GET" && r.URL.Path == "/collections":
				_ = json.NewEncoder(w).Encode(collectionsResponse{
					Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
				})
			case r.Method == "GET" && r.URL.Path == "/documents":
				_ = json.NewEncoder(w).Encode(documentsResponse{Documents: nil})
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		})

		outsideDir := filepath.Join(t.TempDir(), "outside")
		if err := os.MkdirAll(outsideDir, 0o700); err != nil {
			t.Fatalf("mkdir outside dir: %v", err)
		}
		if err := os.Symlink(outsideDir, filepath.Join(cfgDir, "plugins")); err != nil {
			t.Fatalf("symlink plugins: %v", err)
		}
		if _, err := s.buildSyncFileRows(false); err == nil {
			t.Fatal("expected error when local sync listing fails")
		}
	})
}

func TestRenderSyncFileList(t *testing.T) {
	lines := renderSyncFileList([]syncFileRow{
		{path: "rules/a.md", status: syncStatusSynced, size: "5 B", modified: "2026-01-01 00:00"},
	})
	if len(lines) != 3 {
		t.Fatalf("got %d lines, want 3: %v", len(lines), lines)
	}
	for _, header := range []string{"FILE", "STATUS", "SIZE", "MODIFIED"} {
		if !strings.Contains(lines[0], header) {
			t.Errorf("header %q missing %q", lines[0], header)
		}
	}
	if !strings.Contains(lines[1], "----") {
		t.Errorf("separator missing dashes: %q", lines[1])
	}
	if !strings.Contains(lines[2], "rules/a.md") || !strings.Contains(lines[2], "synced") {
		t.Errorf("row missing path/status: %q", lines[2])
	}

	empty := renderSyncFileList(nil)
	if len(empty) != 1 || empty[0] != "No sync files found" {
		t.Errorf("empty list = %v, want [No sync files found]", empty)
	}
}

func TestBuildSyncFileRowsUnreadableFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permission-based unreadable-file test requires non-root user")
	}

	docs := []document{
		{DocumentID: "doc-unreadable", ContentHash: computeLocalHash([]byte("secret")), Metadata: map[string]string{"local_path": "rules/unreadable.md"}},
	}

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	writeTestFile(t, cfgDir, "rules/unreadable.md", "secret")
	abs := filepath.Join(cfgDir, "rules", "unreadable.md")
	if err := os.Chmod(abs, 0o000); err != nil {
		t.Fatalf("chmod unreadable file: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(abs, 0o600) })

	rows, err := s.buildSyncFileRows(false)
	if err != nil {
		t.Fatalf("buildSyncFileRows error: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1: %+v", len(rows), rows)
	}
	if rows[0].status != syncStatusError {
		t.Errorf("row status = %q, want %q", rows[0].status, syncStatusError)
	}
}
