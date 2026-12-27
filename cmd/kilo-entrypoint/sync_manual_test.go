package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestParseManualSyncFlags(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantDelete bool
		wantYes    bool
		wantErr    bool
	}{
		{"none", nil, false, false, false},
		{"delete long", []string{"--delete"}, true, false, false},
		{"delete short", []string{"-D"}, true, false, false},
		{"yes long", []string{"--yes"}, false, true, false},
		{"yes short", []string{"-y"}, false, true, false},
		{"both", []string{"-D", "-y"}, true, true, false},
		{"both reversed", []string{"--yes", "--delete"}, true, true, false},
		{"unknown flag", []string{"--force"}, false, false, true},
		{"positional", []string{"extra"}, false, false, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			flags, err := parseManualSyncFlags(tc.args)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if flags.deleteExtras != tc.wantDelete {
				t.Errorf("deleteExtras = %v, want %v", flags.deleteExtras, tc.wantDelete)
			}
			if flags.yes != tc.wantYes {
				t.Errorf("yes = %v, want %v", flags.yes, tc.wantYes)
			}
		})
	}
}

func TestConfirmManualDeletion(t *testing.T) {
	candidates := []string{"rules/a.md", "rules/b.md"}

	if confirmManualDeletion(nil, 0, false, strings.NewReader("y\n"), &bytes.Buffer{}, "local file(s)") {
		t.Error("empty candidates should not confirm")
	}
	if !confirmManualDeletion(candidates, len(candidates), true, nil, &bytes.Buffer{}, "local file(s)") {
		t.Error("yes=true should confirm without input")
	}

	tests := []struct {
		input string
		want  bool
	}{
		{"y\n", true},
		{"Y\n", true},
		{"yes\n", true},
		{"YES\n", true},
		{"n\n", false},
		{"no\n", false},
		{"\n", false},
		{"", false},
	}
	for _, tc := range tests {
		var out bytes.Buffer
		got := confirmManualDeletion(candidates, len(candidates), false, strings.NewReader(tc.input), &out, "local file(s)")
		if got != tc.want {
			t.Errorf("input %q: got %v, want %v (output: %q)", tc.input, got, tc.want, out.String())
		}
	}

	var remoteOut bytes.Buffer
	if confirmManualDeletion(candidates, len(candidates), false, strings.NewReader("n\n"), &remoteOut, "remote document(s)") {
		t.Error("declined remote deletion should not confirm")
	}
	if !strings.Contains(remoteOut.String(), "remote document(s)") {
		t.Errorf("confirmation output should mention remote document(s), got: %q", remoteOut.String())
	}
}

func TestPullManualCreatesAndUpdatesLocalFiles(t *testing.T) {
	docs := []document{
		{DocumentID: "doc-a", ContentHash: "h-a", Metadata: map[string]string{"local_path": "rules/a.md"}},
		{DocumentID: "doc-k", ContentHash: "h-k", Metadata: map[string]string{"local_path": "kilo.json"}},
		{DocumentID: "doc-other", ContentHash: "h-other", Metadata: map[string]string{"local_path": "notes.txt"}},
		{DocumentID: "doc-bak", ContentHash: "h-bak", Metadata: map[string]string{"local_path": "rules/a.md.bak-2026"}},
		{DocumentID: "doc-empty", ContentHash: "h-empty", Metadata: map[string]string{"local_path": ""}},
		{DocumentID: "doc-empty-content", ContentHash: "h-empty", Metadata: map[string]string{"local_path": "rules/empty.md"}},
	}

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
		case r.Method == "GET" && r.URL.Path == "/documents/doc-a":
			_ = json.NewEncoder(w).Encode(map[string]string{"content": "remote A"})
		case r.Method == "GET" && r.URL.Path == "/documents/doc-k":
			_ = json.NewEncoder(w).Encode(map[string]string{"content": "remote K"})
		case r.Method == "GET" && r.URL.Path == "/documents/doc-empty-content":
			_ = json.NewEncoder(w).Encode(map[string]string{"content": ""})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	writeTestFile(t, cfgDir, "rules/a.md", "local old")
	writeTestFile(t, cfgDir, "rules/local-only.md", "keep me")
	writeTestFile(t, cfgDir, "rules/empty.md", "stale empty")

	if err := s.hashSet("rules/a.md", "h-a"); err != nil {
		t.Fatalf("hashSet: %v", err)
	}

	var out bytes.Buffer
	if err := s.pullManual(false, false, strings.NewReader(""), &out); err != nil {
		t.Fatalf("pullManual error: %v", err)
	}

	if got := readTestFile(t, cfgDir, "rules/a.md"); got != "remote A" {
		t.Errorf("rules/a.md = %q, want %q", got, "remote A")
	}
	if got := readTestFile(t, cfgDir, "rules/empty.md"); got != "" {
		t.Errorf("rules/empty.md = %q, want empty content", got)
	}
	if got := readTestFile(t, cfgDir, "kilo.json"); got != "remote K" {
		t.Errorf("kilo.json = %q, want %q", got, "remote K")
	}
	if got := readTestFile(t, cfgDir, "rules/local-only.md"); got != "keep me" {
		t.Errorf("local-only file changed: %q", got)
	}
	if testFileExists(cfgDir, "notes.txt") {
		t.Error("non-whitelisted remote document should not be pulled")
	}
	if testFileExists(cfgDir, "rules/a.md.bak-2026") {
		t.Error("backup remote document should not be pulled")
	}
	if got := s.hashGet("rules/a.md"); got != "h-a" {
		t.Errorf("remote hash for rules/a.md = %q, want h-a", got)
	}
	if got := s.localHashGet("rules/a.md"); got != computeLocalHash([]byte("remote A")) {
		t.Errorf("local hash for rules/a.md = %q, want %q", got, computeLocalHash([]byte("remote A")))
	}
}

func TestPullManualCanonicalizesAndRejectsTraversal(t *testing.T) {
	docs := []document{
		{DocumentID: "doc-bad", ContentHash: "h-bad", Metadata: map[string]string{"local_path": "rules/../auth.json"}},
		{DocumentID: "doc-canon", ContentHash: "h-canon", Metadata: map[string]string{"local_path": "rules//canon.md"}},
	}

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
		case r.Method == "GET" && r.URL.Path == "/documents/doc-bad":
			_ = json.NewEncoder(w).Encode(map[string]string{"content": "evil"})
		case r.Method == "GET" && r.URL.Path == "/documents/doc-canon":
			_ = json.NewEncoder(w).Encode(map[string]string{"content": "canon"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	writeTestFile(t, cfgDir, "auth.json", "secret")
	var out bytes.Buffer
	if err := s.pullManual(false, false, strings.NewReader(""), &out); err != nil {
		t.Fatalf("pullManual error: %v", err)
	}
	if got := readTestFile(t, cfgDir, "auth.json"); got != "secret" {
		t.Errorf("auth.json was overwritten by traversal path: %q", got)
	}
	if got := readTestFile(t, cfgDir, "rules/canon.md"); got != "canon" {
		t.Errorf("rules/canon.md = %q, want canon", got)
	}
	if got := s.hashGet("rules/canon.md"); got != "h-canon" {
		t.Errorf("remote hash for rules/canon.md = %q, want h-canon", got)
	}
}

func TestPullManualRejectsSymlinkTarget(t *testing.T) {
	docs := []document{
		{DocumentID: "doc-link", ContentHash: "h-link", Metadata: map[string]string{"local_path": "rules/link.md"}},
	}

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
		case r.Method == "GET" && r.URL.Path == "/documents/doc-link":
			_ = json.NewEncoder(w).Encode(map[string]string{"content": "evil"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	outside := filepath.Join(filepath.Dir(cfgDir), "outside.txt")
	if err := os.WriteFile(outside, []byte("secret"), 0o600); err != nil {
		t.Fatalf("write outside file: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(cfgDir, "rules"), 0o700); err != nil {
		t.Fatalf("mkdir rules: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(cfgDir, "rules", "link.md")); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	var out bytes.Buffer
	err := s.pullManual(false, false, strings.NewReader(""), &out)
	if err == nil {
		t.Fatal("expected error when pulling into a symlink target")
	}
	data, readErr := os.ReadFile(outside)
	if readErr != nil {
		t.Fatalf("read outside file: %v", readErr)
	}
	if string(data) != "secret" {
		t.Errorf("outside file was modified: %q", string(data))
	}
}

func TestPullManualFetchFailurePreservesLocalOnDelete(t *testing.T) {
	docs := []document{
		{DocumentID: "doc-keep", ContentHash: "h-keep", Metadata: map[string]string{"local_path": "rules/keep.md"}},
	}

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
		case r.Method == "GET" && r.URL.Path == "/documents/doc-keep":
			w.WriteHeader(http.StatusInternalServerError)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	writeTestFile(t, cfgDir, "rules/keep.md", "keep")
	var out bytes.Buffer
	err := s.pullManual(true, true, nil, &out)
	if err == nil {
		t.Fatal("expected error when document fetch fails")
	}
	if got := readTestFile(t, cfgDir, "rules/keep.md"); got != "keep" {
		t.Errorf("rules/keep.md = %q, want keep", got)
	}
}

func TestPullManualDeleteExtrasConfirmation(t *testing.T) {
	docs := []document{
		{DocumentID: "doc-keep", ContentHash: "h-keep", Metadata: map[string]string{"local_path": "rules/keep.md"}},
	}

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
		case r.Method == "GET" && r.URL.Path == "/documents/doc-keep":
			_ = json.NewEncoder(w).Encode(map[string]string{"content": "remote keep"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	writeTestFile(t, cfgDir, "rules/keep.md", "old keep")
	writeTestFile(t, cfgDir, "rules/extra.md", "extra")
	writeTestFile(t, cfgDir, "rules/keep.md.bak-2026", "backup")
	writeTestFile(t, cfgDir, "notes.txt", "non-synced")
	if err := s.hashSet("rules/extra.md", "h-extra"); err != nil {
		t.Fatalf("hashSet: %v", err)
	}
	if err := s.localHashSet("rules/extra.md", computeLocalHash([]byte("extra"))); err != nil {
		t.Fatalf("localHashSet: %v", err)
	}

	// Decline deletion: extra file stays.
	var declineOut bytes.Buffer
	if err := s.pullManual(true, false, strings.NewReader("n\n"), &declineOut); err != nil {
		t.Fatalf("pullManual decline error: %v", err)
	}
	if !testFileExists(cfgDir, "rules/extra.md") {
		t.Error("declined deletion should keep rules/extra.md")
	}
	if !strings.Contains(declineOut.String(), "rules/extra.md") {
		t.Errorf("confirmation output should list rules/extra.md, got: %q", declineOut.String())
	}
	if !strings.Contains(declineOut.String(), "local file(s)") {
		t.Errorf("confirmation output should mention local file(s), got: %q", declineOut.String())
	}
	if got := readTestFile(t, cfgDir, "rules/keep.md"); got != "remote keep" {
		t.Errorf("rules/keep.md = %q, want %q", got, "remote keep")
	}

	// Confirm deletion: extra file is removed, backups and non-synced files remain.
	var confirmOut bytes.Buffer
	if err := s.pullManual(true, false, strings.NewReader("yes\n"), &confirmOut); err != nil {
		t.Fatalf("pullManual confirm error: %v", err)
	}
	if testFileExists(cfgDir, "rules/extra.md") {
		t.Error("confirmed deletion should remove rules/extra.md")
	}
	if !testFileExists(cfgDir, "rules/keep.md.bak-2026") {
		t.Error("backup file should not be deleted")
	}
	if !testFileExists(cfgDir, "notes.txt") {
		t.Error("non-synced file should not be deleted")
	}
	if got := s.hashGet("rules/extra.md"); got != "" {
		t.Errorf("remote hash for deleted extra = %q, want empty", got)
	}
	if got := s.localHashGet("rules/extra.md"); got != "" {
		t.Errorf("local hash for deleted extra = %q, want empty", got)
	}
}

func TestPullManualDeleteExtrasSkipsPromptWithYes(t *testing.T) {
	docs := []document{
		{DocumentID: "doc-keep", ContentHash: "h-keep", Metadata: map[string]string{"local_path": "rules/keep.md"}},
	}

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
		case r.Method == "GET" && r.URL.Path == "/documents/doc-keep":
			_ = json.NewEncoder(w).Encode(map[string]string{"content": "remote keep"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	writeTestFile(t, cfgDir, "rules/keep.md", "old keep")
	writeTestFile(t, cfgDir, "rules/extra.md", "extra")

	var out bytes.Buffer
	if err := s.pullManual(true, true, nil, &out); err != nil {
		t.Fatalf("pullManual error: %v", err)
	}
	if testFileExists(cfgDir, "rules/extra.md") {
		t.Error("--yes should delete rules/extra.md without prompting")
	}
	if out.Len() != 0 {
		t.Errorf("--yes should not print confirmation prompt, got: %q", out.String())
	}
}

func TestPullManualMissingCollectionDoesNotDelete(t *testing.T) {
	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" && r.URL.Path == "/collections" {
			_ = json.NewEncoder(w).Encode(collectionsResponse{Collections: []collection{}})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})

	writeTestFile(t, cfgDir, "rules/extra.md", "extra")

	var out bytes.Buffer
	err := s.pullManual(true, true, nil, &out)
	if err == nil {
		t.Fatal("expected error when remote collection is missing")
	}
	if !testFileExists(cfgDir, "rules/extra.md") {
		t.Error("missing collection must not delete local files")
	}
}

func TestPushManualCreatesAndUpdatesRemote(t *testing.T) {
	var mu sync.Mutex
	patched := make(map[string]string)
	created := make(map[string]string)
	var deleted []string

	docs := []document{
		{DocumentID: "doc-a", ContentHash: "old-a", Metadata: map[string]string{"local_path": "rules/a.md"}},
		{DocumentID: "doc-old", ContentHash: "old-rem", Metadata: map[string]string{"local_path": "rules/old.md"}},
	}

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
		case r.Method == "PATCH" && r.URL.Path == "/documents/doc-a":
			var body struct {
				Content string `json:"content"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			patched["rules/a.md"] = body.Content
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]string{"content_hash": "new-a"})
		case r.Method == "POST" && r.URL.Path == "/documents":
			var body struct {
				Content  string            `json:"content"`
				Metadata map[string]string `json:"metadata"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			created[body.Metadata["local_path"]] = body.Content
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]string{"content_hash": "created-hash"})
		case r.Method == "DELETE" && strings.HasPrefix(r.URL.Path, "/documents/"):
			mu.Lock()
			deleted = append(deleted, strings.TrimPrefix(r.URL.Path, "/documents/"))
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	writeTestFile(t, cfgDir, "rules/a.md", "new content")
	writeTestFile(t, cfgDir, "rules/new.md", "new file")
	writeTestFile(t, cfgDir, "rules/.bak-old.md.bak-2026", "backup")

	// Pre-seed the local hash cache with the current content to prove forced
	// push does not take the daemon's unchanged-skip path.
	if err := s.localHashSet("rules/a.md", computeLocalHash([]byte("new content"))); err != nil {
		t.Fatalf("localHashSet: %v", err)
	}

	var out bytes.Buffer
	if err := s.pushManual(false, false, strings.NewReader(""), &out); err != nil {
		t.Fatalf("pushManual error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if got := patched["rules/a.md"]; got != "new content" {
		t.Errorf("patched content for rules/a.md = %q, want %q", got, "new content")
	}
	if got := created["rules/new.md"]; got != "new file" {
		t.Errorf("created content for rules/new.md = %q, want %q", got, "new file")
	}
	if _, ok := created["rules/.bak-old.md.bak-2026"]; ok {
		t.Error("backup file should not be pushed")
	}
	if len(deleted) != 0 {
		t.Errorf("push without --delete should not delete remote docs, got: %v", deleted)
	}
	if got := s.hashGet("rules/a.md"); got != "new-a" {
		t.Errorf("remote hash for rules/a.md = %q, want new-a", got)
	}
	if got := s.localHashGet("rules/a.md"); got != computeLocalHash([]byte("new content")) {
		t.Errorf("local hash for rules/a.md = %q, want %q", got, computeLocalHash([]byte("new content")))
	}
}

func TestPushManualRejectsSymlink(t *testing.T) {
	var mu sync.Mutex
	var created []string

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: nil})
		case r.Method == "POST" && r.URL.Path == "/documents":
			mu.Lock()
			created = append(created, r.URL.Path)
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]string{"content_hash": "h"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	outside := filepath.Join(filepath.Dir(cfgDir), "outside-secret.txt")
	if err := os.WriteFile(outside, []byte("secret"), 0o600); err != nil {
		t.Fatalf("write outside file: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(cfgDir, "rules"), 0o700); err != nil {
		t.Fatalf("mkdir rules: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(cfgDir, "rules", "leak.md")); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	var out bytes.Buffer
	err := s.pushManual(false, false, nil, &out)
	if err == nil {
		t.Fatal("expected error when local sync path is a symlink")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(created) != 0 {
		t.Errorf("symlink target should not be pushed, created: %v", created)
	}
}

func TestPushManualPatchFailurePreservesRemoteDoc(t *testing.T) {
	var mu sync.Mutex
	var deleted []string

	docs := []document{
		{DocumentID: "doc-keep", ContentHash: "old-keep", Metadata: map[string]string{"local_path": "rules/keep.md"}},
		{DocumentID: "doc-extra", ContentHash: "old-extra", Metadata: map[string]string{"local_path": "rules/extra.md"}},
	}

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
		case r.Method == "PATCH" && r.URL.Path == "/documents/doc-keep":
			w.WriteHeader(http.StatusInternalServerError)
		case r.Method == "DELETE" && strings.HasPrefix(r.URL.Path, "/documents/"):
			mu.Lock()
			deleted = append(deleted, strings.TrimPrefix(r.URL.Path, "/documents/"))
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	writeTestFile(t, cfgDir, "rules/keep.md", "keep")
	if err := s.hashSet("rules/keep.md", "old-keep"); err != nil {
		t.Fatalf("hashSet: %v", err)
	}

	var out bytes.Buffer
	err := s.pushManual(true, true, nil, &out)
	if err == nil {
		t.Fatal("expected error when PATCH fails")
	}
	mu.Lock()
	defer mu.Unlock()
	for _, id := range deleted {
		if id == "doc-keep" {
			t.Errorf("failed PATCH must not delete doc-keep, deleted: %v", deleted)
		}
	}
	if got := s.hashGet("rules/keep.md"); got != "old-keep" {
		t.Errorf("remote hash for rules/keep.md = %q, want old-keep", got)
	}
}

func TestPushManualDeleteExtras(t *testing.T) {
	var mu sync.Mutex
	var deleted []string

	docs := []document{
		{DocumentID: "doc-keep", ContentHash: "old-keep", Metadata: map[string]string{"local_path": "rules/keep.md"}},
		{DocumentID: "doc-extra", ContentHash: "old-extra", Metadata: map[string]string{"local_path": "rules/extra.md"}},
		{DocumentID: "doc-other", ContentHash: "old-other", Metadata: map[string]string{"local_path": "notes.txt"}},
		{DocumentID: "doc-bak", ContentHash: "old-bak", Metadata: map[string]string{"local_path": "rules/keep.md.bak-2026"}},
		{DocumentID: "doc-empty", ContentHash: "old-empty", Metadata: map[string]string{"local_path": ""}},
	}

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
		case r.Method == "PATCH" && r.URL.Path == "/documents/doc-keep":
			_ = json.NewEncoder(w).Encode(map[string]string{"content_hash": "new-keep"})
		case r.Method == "DELETE" && strings.HasPrefix(r.URL.Path, "/documents/"):
			mu.Lock()
			deleted = append(deleted, strings.TrimPrefix(r.URL.Path, "/documents/"))
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	writeTestFile(t, cfgDir, "rules/keep.md", "keep")
	if err := s.hashSet("rules/extra.md", "old-extra"); err != nil {
		t.Fatalf("hashSet: %v", err)
	}
	if err := s.localHashSet("rules/extra.md", computeLocalHash([]byte("extra"))); err != nil {
		t.Fatalf("localHashSet: %v", err)
	}

	var out bytes.Buffer
	if err := s.pushManual(true, true, nil, &out); err != nil {
		t.Fatalf("pushManual error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(deleted) != 1 || deleted[0] != "doc-extra" {
		t.Errorf("deleted docs = %v, want [doc-extra]", deleted)
	}
	if got := s.hashGet("rules/extra.md"); got != "" {
		t.Errorf("remote hash for deleted extra = %q, want empty", got)
	}
	if got := s.localHashGet("rules/extra.md"); got != "" {
		t.Errorf("local hash for deleted extra = %q, want empty", got)
	}
}

func TestPushManualDeleteExtrasDeclined(t *testing.T) {
	var mu sync.Mutex
	var deleted []string

	docs := []document{
		{DocumentID: "doc-keep", ContentHash: "old-keep", Metadata: map[string]string{"local_path": "rules/keep.md"}},
		{DocumentID: "doc-extra", ContentHash: "old-extra", Metadata: map[string]string{"local_path": "rules/extra.md"}},
	}

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
		case r.Method == "PATCH" && r.URL.Path == "/documents/doc-keep":
			_ = json.NewEncoder(w).Encode(map[string]string{"content_hash": "new-keep"})
		case r.Method == "DELETE" && strings.HasPrefix(r.URL.Path, "/documents/"):
			mu.Lock()
			deleted = append(deleted, strings.TrimPrefix(r.URL.Path, "/documents/"))
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	writeTestFile(t, cfgDir, "rules/keep.md", "keep")

	var out bytes.Buffer
	if err := s.pushManual(true, false, strings.NewReader("n\n"), &out); err != nil {
		t.Fatalf("pushManual error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(deleted) != 0 {
		t.Errorf("declined deletion should not delete remote docs, got: %v", deleted)
	}
	if !strings.Contains(out.String(), "rules/extra.md") {
		t.Errorf("confirmation output should list rules/extra.md, got: %q", out.String())
	}
	if !strings.Contains(out.String(), "remote document(s)") {
		t.Errorf("confirmation output should mention remote document(s), got: %q", out.String())
	}
}

func TestDeleteLocalSyncFileSafety(t *testing.T) {
	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	base := filepath.Dir(cfgDir)
	outside := filepath.Join(base, "outside.txt")
	if err := os.WriteFile(outside, []byte("outside"), 0o600); err != nil {
		t.Fatalf("write outside file: %v", err)
	}
	if err := s.deleteLocalSyncFile("../outside.txt"); err == nil {
		t.Error("expected error for traversal path")
	}
	if _, err := os.Stat(outside); err != nil {
		t.Errorf("outside file should remain: %v", err)
	}

	if err := os.MkdirAll(filepath.Join(cfgDir, "rules"), 0o700); err != nil {
		t.Fatalf("mkdir rules: %v", err)
	}
	if err := s.deleteLocalSyncFile("rules"); err == nil {
		t.Error("expected error when deleting a directory")
	}
	if info, err := os.Stat(filepath.Join(cfgDir, "rules")); err != nil || !info.IsDir() {
		t.Errorf("rules directory should remain: %v", err)
	}

	outsideDir := filepath.Join(base, "outside-dir")
	if err := os.MkdirAll(outsideDir, 0o700); err != nil {
		t.Fatalf("mkdir outside dir: %v", err)
	}
	outsideFile := filepath.Join(outsideDir, "file.md")
	if err := os.WriteFile(outsideFile, []byte("secret"), 0o600); err != nil {
		t.Fatalf("write outside-dir file: %v", err)
	}
	if err := os.Symlink(outsideDir, filepath.Join(cfgDir, "plugins")); err != nil {
		t.Fatalf("symlink plugins: %v", err)
	}
	if err := s.deleteLocalSyncFile("plugins/file.md"); err == nil {
		t.Error("expected error for symlinked parent directory")
	}
	if _, err := os.Stat(outsideFile); err != nil {
		t.Errorf("outside-dir file should remain: %v", err)
	}
}

func TestPullManualMissingContentPreservesLocal(t *testing.T) {
	docs := []document{
		{DocumentID: "doc-missing", ContentHash: "h-missing", Metadata: map[string]string{"local_path": "rules/missing.md"}},
	}

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
		case r.Method == "GET" && r.URL.Path == "/documents/doc-missing":
			_ = json.NewEncoder(w).Encode(map[string]string{})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	writeTestFile(t, cfgDir, "rules/missing.md", "keep")
	var out bytes.Buffer
	if err := s.pullManual(true, true, nil, &out); err != nil {
		t.Fatalf("pullManual error: %v", err)
	}
	if got := readTestFile(t, cfgDir, "rules/missing.md"); got != "keep" {
		t.Errorf("rules/missing.md = %q, want keep", got)
	}
}

func TestPullManualHashUpdateFailureReturnsError(t *testing.T) {
	tests := []struct {
		name       string
		failRemote bool
	}{
		{"remote hash write fails", true},
		{"local hash write fails", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			docs := []document{
				{DocumentID: "doc-a", ContentHash: "h-a", Metadata: map[string]string{"local_path": "rules/a.md"}},
			}
			s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.Method == "GET" && r.URL.Path == "/collections":
					_ = json.NewEncoder(w).Encode(collectionsResponse{
						Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
					})
				case r.Method == "GET" && r.URL.Path == "/documents":
					_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
				case r.Method == "GET" && r.URL.Path == "/documents/doc-a":
					_ = json.NewEncoder(w).Encode(map[string]string{"content": "remote A"})
				default:
					w.WriteHeader(http.StatusNotFound)
				}
			})

			if tc.failRemote {
				if err := os.MkdirAll(s.hashFile, 0o700); err != nil {
					t.Fatalf("mkdir hashFile: %v", err)
				}
			} else {
				if err := os.MkdirAll(s.localHashFile, 0o700); err != nil {
					t.Fatalf("mkdir localHashFile: %v", err)
				}
			}

			var out bytes.Buffer
			if err := s.pullManual(false, false, nil, &out); err == nil {
				t.Fatal("expected error when hash cache update fails")
			}
			if got := readTestFile(t, cfgDir, "rules/a.md"); got != "remote A" {
				t.Errorf("rules/a.md = %q, want remote A", got)
			}
		})
	}
}

func TestPushManualListsDocumentsOnce(t *testing.T) {
	var mu sync.Mutex
	listCount := 0
	patched := make(map[string]string)
	created := make(map[string]string)
	var deleted []string

	docs := []document{
		{DocumentID: "doc-a", ContentHash: "old-a", Metadata: map[string]string{"local_path": "rules/a.md"}},
		{DocumentID: "doc-extra", ContentHash: "old-extra", Metadata: map[string]string{"local_path": "rules/extra.md"}},
	}

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			mu.Lock()
			listCount++
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
		case r.Method == "PATCH" && r.URL.Path == "/documents/doc-a":
			var body struct {
				Content string `json:"content"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			patched["rules/a.md"] = body.Content
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]string{"content_hash": "new-a"})
		case r.Method == "POST" && r.URL.Path == "/documents":
			var body struct {
				Content  string            `json:"content"`
				Metadata map[string]string `json:"metadata"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			created[body.Metadata["local_path"]] = body.Content
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]string{"content_hash": "created-hash"})
		case r.Method == "DELETE" && strings.HasPrefix(r.URL.Path, "/documents/"):
			mu.Lock()
			deleted = append(deleted, strings.TrimPrefix(r.URL.Path, "/documents/"))
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	writeTestFile(t, cfgDir, "rules/a.md", "a")
	writeTestFile(t, cfgDir, "rules/new.md", "new")

	var out bytes.Buffer
	if err := s.pushManual(true, true, nil, &out); err != nil {
		t.Fatalf("pushManual error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if listCount != 1 {
		t.Errorf("GET /documents called %d times, want 1", listCount)
	}
	if got := patched["rules/a.md"]; got != "a" {
		t.Errorf("patched rules/a.md = %q, want a", got)
	}
	if got := created["rules/new.md"]; got != "new" {
		t.Errorf("created rules/new.md = %q, want new", got)
	}
	if len(deleted) != 1 || deleted[0] != "doc-extra" {
		t.Errorf("deleted docs = %v, want [doc-extra]", deleted)
	}
}

func TestPushManualNullDocumentListUsesSingleListing(t *testing.T) {
	var mu sync.Mutex
	listCount := 0
	postCount := 0

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			mu.Lock()
			listCount++
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: nil})
		case r.Method == "POST" && r.URL.Path == "/documents":
			mu.Lock()
			postCount++
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]string{"content_hash": "h"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	writeTestFile(t, cfgDir, "rules/new.md", "new")

	var out bytes.Buffer
	if err := s.pushManual(false, false, nil, &out); err != nil {
		t.Fatalf("pushManual error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if listCount != 1 {
		t.Errorf("GET /documents called %d times, want 1", listCount)
	}
	if postCount != 1 {
		t.Errorf("POST /documents called %d times, want 1", postCount)
	}
}

func TestPushManualRejectsSymlinkRoot(t *testing.T) {
	var mu sync.Mutex
	writeCount := 0

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: nil})
		case r.Method == "POST" && r.URL.Path == "/documents":
			mu.Lock()
			writeCount++
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]string{"content_hash": "h"})
		case r.Method == "PATCH" && strings.HasPrefix(r.URL.Path, "/documents/"):
			mu.Lock()
			writeCount++
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]string{"content_hash": "h"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	outsideDir := filepath.Join(filepath.Dir(cfgDir), "outside-root")
	if err := os.MkdirAll(outsideDir, 0o700); err != nil {
		t.Fatalf("mkdir outside dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(outsideDir, "leak.md"), []byte("secret"), 0o600); err != nil {
		t.Fatalf("write outside file: %v", err)
	}
	if err := os.Symlink(outsideDir, filepath.Join(cfgDir, "plugins")); err != nil {
		t.Fatalf("symlink plugins: %v", err)
	}

	var out bytes.Buffer
	if err := s.pushManual(false, false, nil, &out); err == nil {
		t.Fatal("expected error for symlinked whitelist root")
	}
	mu.Lock()
	defer mu.Unlock()
	if writeCount != 0 {
		t.Errorf("symlinked root should not produce remote writes, got %d", writeCount)
	}
}

func TestPushManualDuplicateRemoteDocsConfirmationCount(t *testing.T) {
	var mu sync.Mutex
	var deleted []string

	docs := []document{
		{DocumentID: "doc-keep", ContentHash: "old-keep", Metadata: map[string]string{"local_path": "rules/keep.md"}},
		{DocumentID: "doc-extra-1", ContentHash: "old-extra-1", Metadata: map[string]string{"local_path": "rules/extra.md"}},
		{DocumentID: "doc-extra-2", ContentHash: "old-extra-2", Metadata: map[string]string{"local_path": "rules/extra.md"}},
	}

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
		case r.Method == "PATCH" && r.URL.Path == "/documents/doc-keep":
			_ = json.NewEncoder(w).Encode(map[string]string{"content_hash": "new-keep"})
		case r.Method == "DELETE" && strings.HasPrefix(r.URL.Path, "/documents/"):
			mu.Lock()
			deleted = append(deleted, strings.TrimPrefix(r.URL.Path, "/documents/"))
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	writeTestFile(t, cfgDir, "rules/keep.md", "keep")

	var out bytes.Buffer
	if err := s.pushManual(true, false, strings.NewReader("n\n"), &out); err != nil {
		t.Fatalf("pushManual error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(deleted) != 0 {
		t.Errorf("declined deletion should not delete remote docs, got: %v", deleted)
	}
	if !strings.Contains(out.String(), "2 remote document(s)") {
		t.Errorf("confirmation output should report 2 remote documents, got: %q", out.String())
	}
	if !strings.Contains(out.String(), "rules/extra.md") {
		t.Errorf("confirmation output should list rules/extra.md, got: %q", out.String())
	}
}

func TestPushManualEmptyLocalSkipsListing(t *testing.T) {
	var mu sync.Mutex
	listCount := 0
	writeCount := 0

	s, _ := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			mu.Lock()
			listCount++
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: nil})
		case (r.Method == "POST" || r.Method == "PATCH") && strings.HasPrefix(r.URL.Path, "/documents"):
			mu.Lock()
			writeCount++
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]string{"content_hash": "h"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	var out bytes.Buffer
	if err := s.pushManual(false, false, nil, &out); err != nil {
		t.Fatalf("pushManual error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if listCount != 0 {
		t.Errorf("GET /documents called %d times, want 0", listCount)
	}
	if writeCount != 0 {
		t.Errorf("remote writes = %d, want 0", writeCount)
	}
}

func TestPushManualEmptyLocalWithDeleteDeletesRemoteExtras(t *testing.T) {
	var mu sync.Mutex
	listCount := 0
	var deleted []string

	docs := []document{
		{DocumentID: "doc-extra", ContentHash: "old-extra", Metadata: map[string]string{"local_path": "rules/extra.md"}},
	}

	s, _ := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			mu.Lock()
			listCount++
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
		case r.Method == "DELETE" && strings.HasPrefix(r.URL.Path, "/documents/"):
			mu.Lock()
			deleted = append(deleted, strings.TrimPrefix(r.URL.Path, "/documents/"))
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	var out bytes.Buffer
	if err := s.pushManual(true, true, nil, &out); err != nil {
		t.Fatalf("pushManual error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if listCount != 1 {
		t.Errorf("GET /documents called %d times, want 1", listCount)
	}
	if len(deleted) != 1 || deleted[0] != "doc-extra" {
		t.Errorf("deleted docs = %v, want [doc-extra]", deleted)
	}
}

func TestPushManualDeleteCanonicalRemotePathMatching(t *testing.T) {
	var mu sync.Mutex
	patched := make(map[string]string)
	var created []string
	var deleted []string

	docs := []document{
		{DocumentID: "doc-keep", ContentHash: "old-keep", Metadata: map[string]string{"local_path": "rules/keep.md"}},
		{DocumentID: "doc-canon-extra", ContentHash: "old-extra", Metadata: map[string]string{"local_path": "rules//extra.md"}},
	}

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
		case r.Method == "PATCH" && strings.HasPrefix(r.URL.Path, "/documents/"):
			var body struct {
				Content string `json:"content"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			patched[strings.TrimPrefix(r.URL.Path, "/documents/")] = body.Content
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]string{"content_hash": "new-hash"})
		case r.Method == "POST" && r.URL.Path == "/documents":
			var body struct {
				Metadata map[string]string `json:"metadata"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			created = append(created, body.Metadata["local_path"])
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]string{"content_hash": "created-hash"})
		case r.Method == "DELETE" && strings.HasPrefix(r.URL.Path, "/documents/"):
			mu.Lock()
			deleted = append(deleted, strings.TrimPrefix(r.URL.Path, "/documents/"))
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	writeTestFile(t, cfgDir, "rules/keep.md", "keep")
	writeTestFile(t, cfgDir, "rules/extra.md", "extra")

	var out bytes.Buffer
	if err := s.pushManual(true, true, nil, &out); err != nil {
		t.Fatalf("pushManual error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if got := patched["doc-canon-extra"]; got != "extra" {
		t.Errorf("PATCH content for doc-canon-extra = %q, want extra", got)
	}
	if got := patched["doc-keep"]; got != "keep" {
		t.Errorf("PATCH content for doc-keep = %q, want keep", got)
	}
	if len(created) != 0 {
		t.Errorf("canonical remote path should be reused, got POSTs: %v", created)
	}
	if len(deleted) != 0 {
		t.Errorf("canonical remote path matches local file; deleted = %v, want none", deleted)
	}
}

func TestPushManualDeleteCanonicalRemotePathClearsCanonicalHashes(t *testing.T) {
	var mu sync.Mutex
	var deleted []string

	docs := []document{
		{DocumentID: "doc-keep", ContentHash: "old-keep", Metadata: map[string]string{"local_path": "rules/keep.md"}},
		{DocumentID: "doc-canon-extra", ContentHash: "old-extra", Metadata: map[string]string{"local_path": "rules//extra.md"}},
	}

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
		case r.Method == "PATCH" && r.URL.Path == "/documents/doc-keep":
			_ = json.NewEncoder(w).Encode(map[string]string{"content_hash": "new-keep"})
		case r.Method == "DELETE" && strings.HasPrefix(r.URL.Path, "/documents/"):
			mu.Lock()
			deleted = append(deleted, strings.TrimPrefix(r.URL.Path, "/documents/"))
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	writeTestFile(t, cfgDir, "rules/keep.md", "keep")
	if err := s.hashSet("rules/extra.md", "old-extra"); err != nil {
		t.Fatalf("hashSet: %v", err)
	}
	if err := s.localHashSet("rules/extra.md", computeLocalHash([]byte("extra"))); err != nil {
		t.Fatalf("localHashSet: %v", err)
	}

	var out bytes.Buffer
	if err := s.pushManual(true, true, nil, &out); err != nil {
		t.Fatalf("pushManual error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(deleted) != 1 || deleted[0] != "doc-canon-extra" {
		t.Errorf("deleted docs = %v, want [doc-canon-extra]", deleted)
	}
	if got := s.hashGet("rules/extra.md"); got != "" {
		t.Errorf("remote hash for canonical extra = %q, want empty", got)
	}
	if got := s.localHashGet("rules/extra.md"); got != "" {
		t.Errorf("local hash for canonical extra = %q, want empty", got)
	}
}

func TestPushManualSkipsUnchangedRemoteDoc(t *testing.T) {
	var mu sync.Mutex
	patchCount := 0
	postCount := 0
	sameHash := computeLocalHash([]byte("same"))

	docs := []document{
		{DocumentID: "doc-same", ContentHash: sameHash, Metadata: map[string]string{"local_path": "rules/same.md"}},
	}

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
		case r.Method == "PATCH" && strings.HasPrefix(r.URL.Path, "/documents/"):
			mu.Lock()
			patchCount++
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]string{"content_hash": sameHash})
		case r.Method == "POST" && r.URL.Path == "/documents":
			mu.Lock()
			postCount++
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]string{"content_hash": sameHash})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	writeTestFile(t, cfgDir, "rules/same.md", "same")

	var out bytes.Buffer
	var err error
	stderr := captureStderr(t, func() {
		err = s.pushManual(false, false, nil, &out)
	})
	if err != nil {
		t.Fatalf("pushManual error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if patchCount != 0 {
		t.Errorf("PATCH called %d times for unchanged content, want 0", patchCount)
	}
	if postCount != 0 {
		t.Errorf("POST called %d times for unchanged content, want 0", postCount)
	}
	if got := s.hashGet("rules/same.md"); got != sameHash {
		t.Errorf("remote hash = %q, want %q", got, sameHash)
	}
	if got := s.localHashGet("rules/same.md"); got != sameHash {
		t.Errorf("local hash = %q, want %q", got, sameHash)
	}
	for _, want := range []string{
		"Pushing 1/1: rules/same.md",
		"Unchanged (remote matches): rules/same.md",
		"Push complete: 0 pushed, 1 unchanged, 0 deleted, 0 failed",
	} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr missing %q, got: %q", want, stderr)
		}
	}
}

func TestPullManualProgressOutput(t *testing.T) {
	docs := []document{
		{DocumentID: "doc-a", ContentHash: "h-a", Metadata: map[string]string{"local_path": "rules/a.md"}},
	}

	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/collections":
			_ = json.NewEncoder(w).Encode(collectionsResponse{
				Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
			})
		case r.Method == "GET" && r.URL.Path == "/documents":
			_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
		case r.Method == "GET" && r.URL.Path == "/documents/doc-a":
			_ = json.NewEncoder(w).Encode(map[string]string{"content": "remote A"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	var out bytes.Buffer
	var err error
	stderr := captureStderr(t, func() {
		err = s.pullManual(false, false, nil, &out)
	})
	if err != nil {
		t.Fatalf("pullManual error: %v", err)
	}
	if got := readTestFile(t, cfgDir, "rules/a.md"); got != "remote A" {
		t.Errorf("rules/a.md = %q, want remote A", got)
	}
	for _, want := range []string{
		"Pulling 1 document(s) from remote...",
		"Pulling 1/1: rules/a.md",
		"Pull complete: 1 pulled, 0 deleted, 0 failed",
	} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr missing %q, got: %q", want, stderr)
		}
	}
}

func TestPushManualUnchangedHashCacheFailures(t *testing.T) {
	tests := []struct {
		name        string
		failRemote  bool
		wantWarning string
	}{
		{"remote hash cache failure", true, "Warning: hash update failed for rules/same.md"},
		{"local hash cache failure", false, "Warning: local hash update failed for rules/same.md"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sameHash := computeLocalHash([]byte("same"))
			var mu sync.Mutex
			patchCount := 0
			postCount := 0

			docs := []document{
				{DocumentID: "doc-same", ContentHash: sameHash, Metadata: map[string]string{"local_path": "rules/same.md"}},
			}
			s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.Method == "GET" && r.URL.Path == "/collections":
					_ = json.NewEncoder(w).Encode(collectionsResponse{
						Collections: []collection{{CollectionID: "col-1", Name: "kilo-docker"}},
					})
				case r.Method == "GET" && r.URL.Path == "/documents":
					_ = json.NewEncoder(w).Encode(documentsResponse{Documents: docs})
				case r.Method == "PATCH" && strings.HasPrefix(r.URL.Path, "/documents/"):
					mu.Lock()
					patchCount++
					mu.Unlock()
					_ = json.NewEncoder(w).Encode(map[string]string{"content_hash": sameHash})
				case r.Method == "POST" && r.URL.Path == "/documents":
					mu.Lock()
					postCount++
					mu.Unlock()
					_ = json.NewEncoder(w).Encode(map[string]string{"content_hash": sameHash})
				default:
					w.WriteHeader(http.StatusNotFound)
				}
			})

			writeTestFile(t, cfgDir, "rules/same.md", "same")
			if tc.failRemote {
				if err := os.MkdirAll(s.hashFile, 0o700); err != nil {
					t.Fatalf("mkdir hashFile: %v", err)
				}
			} else {
				if err := os.MkdirAll(s.localHashFile, 0o700); err != nil {
					t.Fatalf("mkdir localHashFile: %v", err)
				}
			}

			var out bytes.Buffer
			var err error
			stderr := captureStderr(t, func() {
				err = s.pushManual(false, false, nil, &out)
			})
			if err != nil {
				t.Fatalf("pushManual error: %v", err)
			}

			mu.Lock()
			p := patchCount
			po := postCount
			mu.Unlock()
			if p != 0 || po != 0 {
				t.Errorf("PATCH/POST calls = %d/%d, want 0/0", p, po)
			}
			if !strings.Contains(stderr, tc.wantWarning) {
				t.Errorf("stderr missing %q, got: %q", tc.wantWarning, stderr)
			}
			if tc.failRemote {
				if got := s.hashGet("rules/same.md"); got != "" {
					t.Errorf("remote hash = %q, want empty after failed write", got)
				}
			} else if got := s.localHashGet("rules/same.md"); got != "" {
				t.Errorf("local hash = %q, want empty after failed write", got)
			}
		})
	}
}

func TestSyncFileForcedLockedRejectsMissingAndDirectory(t *testing.T) {
	s, cfgDir := newManualTestSyncer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	if err := os.MkdirAll(filepath.Join(cfgDir, "rules"), 0o700); err != nil {
		t.Fatalf("mkdir rules: %v", err)
	}

	tests := []struct {
		name string
		path string
	}{
		{"missing file", filepath.Join(cfgDir, "rules", "missing.md")},
		{"directory", filepath.Join(cfgDir, "rules")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := s.syncFileForcedLocked(tc.path, []document{}); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}
