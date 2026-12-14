package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mbabic84/kilo-docker/pkg/secretskey"
)

func TestEnsureHostSecretsKeyCreatesValidKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secrets.key")

	got, err := ensureHostSecretsKeyAt(path)
	if err != nil {
		t.Fatalf("ensureHostSecretsKeyAt() error = %v", err)
	}
	if got != path {
		t.Errorf("path = %q, want %q", got, path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	key := strings.TrimSpace(string(data))
	if !secretskey.Valid(key) {
		t.Errorf("generated key %q is not %d hex characters", key, secretskey.HexLength)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("key mode = %o, want 600", perm)
	}

	// A second call must keep the existing key.
	again, err := ensureHostSecretsKeyAt(path)
	if err != nil {
		t.Fatalf("second ensureHostSecretsKeyAt() error = %v", err)
	}
	if again != path {
		t.Errorf("second path = %q, want %q", again, path)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(data) {
		t.Error("existing key was replaced")
	}
}

func TestEnsureHostSecretsKeyRejectsInvalidKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secrets.key")
	if err := os.WriteFile(path, []byte("not-a-key\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := ensureHostSecretsKeyAt(path); err == nil {
		t.Fatal("ensureHostSecretsKeyAt() = nil, want an error for an invalid key")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "not-a-key\n" {
		t.Error("invalid key must be left untouched")
	}
}

func TestBuildContainerArgsMountsHostSecretsKey(t *testing.T) {
	old := hostSecretsKeyFile
	t.Cleanup(func() { hostSecretsKeyFile = old })

	keyPath := filepath.Join(t.TempDir(), "secrets.key")
	hostSecretsKeyFile = keyPath

	args := buildContainerArgs(config{}, "vol", "/pwd", "test-container", "not_found")
	argsStr := strings.Join(args, " ")

	want := "-v " + keyPath + ":" + containerSecretsKeyPath + ":ro"
	if !strings.Contains(argsStr, want) {
		t.Errorf("args missing %q:\n%s", want, argsStr)
	}
}

func TestBuildContainerArgsOmitsMissingHostSecretsKey(t *testing.T) {
	old := hostSecretsKeyFile
	t.Cleanup(func() { hostSecretsKeyFile = old })
	hostSecretsKeyFile = ""

	args := buildContainerArgs(config{}, "vol", "/pwd", "test-container", "not_found")
	argsStr := strings.Join(args, " ")

	if strings.Contains(argsStr, containerSecretsKeyPath) {
		t.Errorf("args unexpectedly contain %q:\n%s", containerSecretsKeyPath, argsStr)
	}
}
