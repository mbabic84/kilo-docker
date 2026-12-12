package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// isolateInitProgress redirects the init progress file to a temp path so
// waitForMarker tests do not read a real container's progress file.
func isolateInitProgress(t *testing.T) {
	t.Helper()
	orig := initProgressPath
	initProgressPath = filepath.Join(t.TempDir(), ".kilo-init-progress")
	t.Cleanup(func() { initProgressPath = orig })
}

func TestInitReadyTimeoutDefault(t *testing.T) {
	_ = os.Unsetenv(initReadyTimeoutEnvVar)

	if got := initReadyTimeout(); got != defaultInitReadyTimeout {
		t.Fatalf("initReadyTimeout() = %s, want %s", got, defaultInitReadyTimeout)
	}
}

func TestInitReadyTimeoutOverride(t *testing.T) {
	t.Setenv(initReadyTimeoutEnvVar, "90s")

	if got := initReadyTimeout(); got != 90*time.Second {
		t.Fatalf("initReadyTimeout() = %s, want %s", got, 90*time.Second)
	}
}

func TestInitReadyTimeoutInvalidFallsBack(t *testing.T) {
	t.Setenv(initReadyTimeoutEnvVar, "not-a-duration")

	if got := initReadyTimeout(); got != defaultInitReadyTimeout {
		t.Fatalf("initReadyTimeout() = %s, want fallback %s", got, defaultInitReadyTimeout)
	}
}

func TestInitReadyTimeoutNonPositiveFallsBack(t *testing.T) {
	t.Setenv(initReadyTimeoutEnvVar, "0s")

	if got := initReadyTimeout(); got != defaultInitReadyTimeout {
		t.Fatalf("initReadyTimeout() = %s, want fallback %s", got, defaultInitReadyTimeout)
	}
}

func TestWaitForMarkerReturnsWhenMarkerAppears(t *testing.T) {
	isolateInitProgress(t)
	marker := filepath.Join(t.TempDir(), ".marker")

	go func() {
		time.Sleep(50 * time.Millisecond)
		_ = os.WriteFile(marker, []byte("1\n"), 0o600)
	}()

	if err := waitForMarker(marker, 500*time.Millisecond); err != nil {
		t.Fatalf("waitForMarker() error = %v", err)
	}
}

func TestWaitForMarkerTimesOut(t *testing.T) {
	isolateInitProgress(t)
	marker := filepath.Join(t.TempDir(), ".missing-marker")

	err := waitForMarker(marker, 100*time.Millisecond)
	if err == nil {
		t.Fatal("waitForMarker() error = nil, want timeout")
	}

	if got := err.Error(); got == "" {
		t.Fatal("waitForMarker() returned empty error")
	}
}

func TestWaitForMarkerStreamsProgress(t *testing.T) {
	isolateInitProgress(t)
	marker := filepath.Join(t.TempDir(), ".marker")

	if err := os.WriteFile(initProgressPath, []byte("[kilo-docker] Installing gh...\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	origOutput := progressOutput
	progressOutput = &buf
	t.Cleanup(func() { progressOutput = origOutput })

	go func() {
		time.Sleep(50 * time.Millisecond)
		_ = os.WriteFile(marker, []byte("1\n"), 0o600)
	}()

	if err := waitForMarker(marker, 500*time.Millisecond); err != nil {
		t.Fatalf("waitForMarker() error = %v", err)
	}
	if got := buf.String(); !strings.Contains(got, "[kilo-docker] Installing gh...") {
		t.Errorf("streamed progress = %q, want install line", got)
	}
}

func TestProgressTailReadsOnlyCompleteLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress")
	if err := os.WriteFile(path, []byte("line one\npartial"), 0o600); err != nil {
		t.Fatal(err)
	}

	tail := &progressTail{path: path}
	if got, want := string(tail.drain()), "line one\n"; got != want {
		t.Errorf("first drain = %q, want %q", got, want)
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(" line\nline two\n"); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	_ = f.Close()

	if got, want := string(tail.drain()), "partial line\nline two\n"; got != want {
		t.Errorf("second drain = %q, want %q", got, want)
	}
	if got := tail.drain(); len(got) != 0 {
		t.Errorf("drain after EOF = %q, want empty", got)
	}
}

func TestProgressTailMissingFile(t *testing.T) {
	tail := &progressTail{path: filepath.Join(t.TempDir(), "missing")}
	if got := tail.drain(); len(got) != 0 {
		t.Errorf("drain of missing file = %q, want empty", got)
	}
}
