package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// secretsTestHome creates a home directory with the data and config dirs.
func secretsTestHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".local/share/kilo-docker"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, ".config/kilo"), 0o700); err != nil {
		t.Fatal(err)
	}
	return home
}

// useSecretsRuntimeDir redirects the runtime directory for a test.
func useSecretsRuntimeDir(t *testing.T, dir string) {
	t.Helper()
	old := secretsRuntimeDir
	secretsRuntimeDir = dir
	t.Cleanup(func() { secretsRuntimeDir = old })
}

func TestValidateSecretName(t *testing.T) {
	valid := []string{"A", "OPENROUTER_API_KEY", "context7-token", "a.b_c-d", "0abc"}
	for _, name := range valid {
		if err := validateSecretName(name); err != nil {
			t.Errorf("validateSecretName(%q) = %v, want nil", name, err)
		}
	}

	invalid := []string{"", ".hidden", "-leading", "/abs", "../escape", "a/b", "a..b", strings.Repeat("a", 129)}
	for _, name := range invalid {
		if err := validateSecretName(name); err == nil {
			t.Errorf("validateSecretName(%q) = nil, want error", name)
		}
	}
}

func TestSecretStoreRoundTrip(t *testing.T) {
	home := secretsTestHome(t)
	userID := "user-1"

	store := newSecretStore()
	store.Set("context7-token", "ctx7-value")
	store.Set("OPENROUTER_API_KEY", "sk-value")
	store.Set("empty", "")

	if err := saveSecretStore(home, userID, store); err != nil {
		t.Fatalf("saveSecretStore() error = %v", err)
	}

	info, err := os.Stat(secretsFilePath(home))
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("secrets store mode = %o, want 600", perm)
	}

	loaded, err := loadSecretStore(home, userID)
	if err != nil {
		t.Fatalf("loadSecretStore() error = %v", err)
	}
	for name, want := range map[string]string{
		"context7-token":     "ctx7-value",
		"OPENROUTER_API_KEY": "sk-value",
		"empty":              "",
	} {
		if got := loaded.Get(name); got != want {
			t.Errorf("Get(%q) = %q, want %q", name, got, want)
		}
	}
	if !loaded.Has("empty") {
		t.Error("empty value must survive round trip")
	}
}

func TestLoadSecretStoreMissingAndCorrupt(t *testing.T) {
	home := secretsTestHome(t)

	if _, err := loadSecretStore(home, "user-1"); !os.IsNotExist(err) {
		t.Fatalf("missing store error = %v, want os.ErrNotExist", err)
	}

	path := secretsFilePath(home)
	if err := os.WriteFile(path, []byte("not-encrypted"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadSecretStore(home, "user-1"); err == nil {
		t.Fatal("corrupt store must return an error")
	}
}

func TestMaterializeSecretsWritesValuesAndPlaceholders(t *testing.T) {
	home := secretsTestHome(t)
	runtimeDir := t.TempDir()
	useSecretsRuntimeDir(t, runtimeDir)
	userID := "user-1"

	auth := TokenStore{}
	auth.Set(tokenKeyAinstruct, "ainstruct-pat")
	if err := saveTokenStore(home, userID, auth); err != nil {
		t.Fatal(err)
	}
	secrets := newSecretStore()
	secrets.Set("context7-token", "ctx7")
	secrets.Set("OPENROUTER_API_KEY", "sk-value")
	if err := saveSecretStore(home, userID, secrets); err != nil {
		t.Fatal(err)
	}

	config := `{
  "mcp": {
    "custom": {"environment": {"KEY": "` + secretFileRef("OPENROUTER_API_KEY") + `"}},
    "missing": {"environment": {"KEY": "` + secretFileRef("missing-name") + `"}}
  },
  // "commented": "` + secretFileRef("commented-name") + `"
}`
	if err := os.WriteFile(filepath.Join(home, ".config/kilo/kilo.jsonc"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}

	stale := filepath.Join(runtimeDir, "stale-name")
	if err := os.WriteFile(stale, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}

	count, err := materializeSecrets(home, userID)
	if err != nil {
		t.Fatalf("materializeSecrets() error = %v", err)
	}
	if count == 0 {
		t.Error("expected at least one materialized secret")
	}

	want := map[string]string{
		"ainstruct-token":    "ainstruct-pat",
		"context7-token":     "ctx7",
		"gitea-token":        "",
		"gitea-host":         "",
		"gitea-insecure":     "",
		"OPENROUTER_API_KEY": "sk-value",
		"missing-name":       "",
	}
	for name, value := range want {
		path := filepath.Join(runtimeDir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("reading %s: %v", name, err)
			continue
		}
		if string(data) != value {
			t.Errorf("%s = %q, want %q", name, string(data), value)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("stat %s: %v", name, err)
			continue
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Errorf("%s mode = %o, want 600", name, perm)
		}
	}

	if _, err := os.Stat(filepath.Join(runtimeDir, "commented-name")); !os.IsNotExist(err) {
		t.Error("commented-out references must not be materialized")
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Error("stale secret files must be removed")
	}
}

func TestCreateSecretsRuntimeDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "run", "kilo", "secrets")
	useSecretsRuntimeDir(t, dir)

	createSecretsRuntimeDir(os.Getuid(), os.Getgid())

	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("runtime dir was not created: %v", err)
	}
	if !info.IsDir() {
		t.Fatalf("%s is not a directory", dir)
	}
	if perm := info.Mode().Perm(); perm != 0o700 {
		t.Errorf("runtime dir mode = %o, want 700", perm)
	}
}

func TestMaterializeSecretsMissingRuntimeDir(t *testing.T) {
	home := secretsTestHome(t)
	useSecretsRuntimeDir(t, filepath.Join(t.TempDir(), "missing"))

	if _, err := materializeSecrets(home, "user-1"); err == nil {
		t.Fatal("materializeSecrets() = nil, want an error for a missing runtime dir")
	}
}

func TestMaterializeSecretsDoesNotFollowSymlinks(t *testing.T) {
	home := secretsTestHome(t)
	runtimeDir := t.TempDir()
	useSecretsRuntimeDir(t, runtimeDir)

	secrets := newSecretStore()
	secrets.Set("context7-token", "new-value")
	if err := saveSecretStore(home, "user-1", secrets); err != nil {
		t.Fatal(err)
	}

	target := filepath.Join(t.TempDir(), "target")
	if err := os.WriteFile(target, []byte("untouched"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(runtimeDir, "context7-token")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	if _, err := materializeSecrets(home, "user-1"); err != nil {
		t.Fatalf("materializeSecrets() error = %v", err)
	}

	if data, err := os.ReadFile(target); err != nil || string(data) != "untouched" {
		t.Errorf("symlink target was modified: %q (err=%v)", data, err)
	}
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		t.Error("secret path is still a symlink")
	}
	if data, err := os.ReadFile(link); err != nil || string(data) != "new-value" {
		t.Errorf("secret file = %q (err=%v), want new-value", data, err)
	}
}

func TestMaterializeSecretsRejectsSymlinkRuntimeDir(t *testing.T) {
	home := secretsTestHome(t)
	target := t.TempDir()
	link := filepath.Join(t.TempDir(), "secrets")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	useSecretsRuntimeDir(t, link)

	if _, err := materializeSecrets(home, "user-1"); err == nil {
		t.Fatal("materializeSecrets() = nil, want an error for a symlinked runtime dir")
	}
}

func TestMaterializeSecretsCorruptStoreFatal(t *testing.T) {
	home := secretsTestHome(t)
	useSecretsRuntimeDir(t, t.TempDir())
	if err := os.WriteFile(secretsFilePath(home), []byte("corrupt"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := materializeSecrets(home, "user-1"); err == nil {
		t.Fatal("materializeSecrets() = nil, want an error for a corrupt store")
	}
}

func TestScanSecretFileRefs(t *testing.T) {
	dir := t.TempDir()
	useSecretsRuntimeDir(t, "/run/kilo/secrets")
	configPath := filepath.Join(dir, "kilo.jsonc")
	config := `{
  "a": "{file:/run/kilo/secrets/one}",
  "b": "{file:/run/kilo/secrets/two}",
  "c": "{file:/run/kilo/secrets/one}",
  "d": "{file:/run/other/three}",
  // "e": "{file:/run/kilo/secrets/commented}"
}`
	if err := os.WriteFile(configPath, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}

	refs, err := scanSecretFileRefs(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) != 2 || refs[0] != "one" || refs[1] != "two" {
		t.Errorf("refs = %v, want [one two]", refs)
	}

	invalid := `{"a": "{file:/run/kilo/secrets/../escape}"}`
	if err := os.WriteFile(configPath, []byte(invalid), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := scanSecretFileRefs(configPath); err == nil {
		t.Error("path traversal reference must return an error")
	}
}

func TestRewriteSecretConfigRefsPreservesComments(t *testing.T) {
	dir := t.TempDir()
	useSecretsRuntimeDir(t, "/run/kilo/secrets")
	configPath := filepath.Join(dir, "kilo.jsonc")
	config := `{
  "mcp": {
    "a": {"key": "{env:MY_SECRET}"},
    "b": {"url": "{env:KD_AINSTRUCT_BASE_URL}/mcp"}
  },
  // keep "{env:MY_SECRET}" in this comment
  "x": 1
}`
	if err := os.WriteFile(configPath, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}

	changed, err := rewriteSecretConfigRefs(configPath, map[string]string{
		"{env:MY_SECRET}": "{file:/run/kilo/secrets/MY_SECRET}",
	})
	if err != nil {
		t.Fatalf("rewriteSecretConfigRefs() error = %v", err)
	}
	if !changed {
		t.Fatal("expected config to change")
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, `"{file:/run/kilo/secrets/MY_SECRET}"`) {
		t.Errorf("secret reference not rewritten:\n%s", text)
	}
	if !strings.Contains(text, `// keep "{env:MY_SECRET}" in this comment`) {
		t.Errorf("comment was modified:\n%s", text)
	}
	if !strings.Contains(text, `"{env:KD_AINSTRUCT_BASE_URL}/mcp"`) {
		t.Errorf("unrelated env reference was modified:\n%s", text)
	}

	var cfg map[string]any
	if err := json.Unmarshal(stripJSONCComments(data), &cfg); err != nil {
		t.Fatalf("rewritten config is not valid JSON: %v", err)
	}
}

func TestRewriteSecretConfigRefsInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "kilo.jsonc")
	broken := []byte(`{"a": `)
	if err := os.WriteFile(configPath, broken, 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := rewriteSecretConfigRefs(configPath, map[string]string{"{env:A}": "{file:/run/kilo/secrets/A}"}); err == nil {
		t.Fatal("invalid JSONC must return an error")
	}
	after, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(broken) {
		t.Error("invalid config must be left untouched")
	}
}

func TestValidateJSONCAllowsTrailingCommas(t *testing.T) {
	config := []byte("{\n  \"a\": 1,\n  \"b\": [1, 2,],\n}\n")
	if err := validateJSONC(config); err != nil {
		t.Fatalf("validateJSONC() error = %v, want nil for trailing commas", err)
	}
}

func TestRewriteSecretConfigRefsAllowsTrailingCommas(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "kilo.jsonc")
	config := "{\n  \"mcp\": {\"x\": \"{env:MY_SECRET}\",},\n}\n"
	if err := os.WriteFile(configPath, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}

	changed, err := rewriteSecretConfigRefs(configPath, map[string]string{
		"{env:MY_SECRET}": "{file:/run/kilo/secrets/MY_SECRET}",
	})
	if err != nil {
		t.Fatalf("rewriteSecretConfigRefs() error = %v", err)
	}
	if !changed {
		t.Fatal("expected config to change")
	}
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "{file:/run/kilo/secrets/MY_SECRET}") {
		t.Errorf("replacement missing:\n%s", data)
	}
	if err := validateJSONC(data); err != nil {
		t.Errorf("rewritten config with trailing comma is invalid: %v", err)
	}
}
