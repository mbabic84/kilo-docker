package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func newManualTestSyncer(t *testing.T, handler http.HandlerFunc) (*Syncer, string) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	base := t.TempDir()
	cfgDir := filepath.Join(base, "kilo")
	dataDir := filepath.Join(base, "data")
	if err := os.MkdirAll(cfgDir, 0o700); err != nil {
		t.Fatalf("mkdir config dir: %v", err)
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		t.Fatalf("mkdir data dir: %v", err)
	}

	s := newTestSyncer(srv.URL)
	s.kiloConfigDir = cfgDir
	s.kiloDockerDataDir = dataDir
	s.hashFile = filepath.Join(dataDir, ".ainstruct-hashes")
	s.localHashFile = filepath.Join(dataDir, ".ainstruct-local-hashes")
	s.lockFile = filepath.Join(dataDir, ".sync.lock")
	return s, cfgDir
}

func writeTestFile(t *testing.T, cfgDir, rel, content string) {
	t.Helper()
	abs := filepath.Join(cfgDir, rel)
	if err := os.MkdirAll(filepath.Dir(abs), 0o700); err != nil {
		t.Fatalf("mkdir for %s: %v", rel, err)
	}
	if err := os.WriteFile(abs, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func readTestFile(t *testing.T, cfgDir, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(cfgDir, rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(data)
}

func testFileExists(cfgDir, rel string) bool {
	_, err := os.Stat(filepath.Join(cfgDir, rel))
	return err == nil
}

func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stderr = w
	done := make(chan string, 1)
	go func() {
		data, _ := io.ReadAll(r)
		done <- string(data)
	}()
	fn()
	_ = w.Close()
	os.Stderr = old
	out := <-done
	_ = r.Close()
	return out
}
