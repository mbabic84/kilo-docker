package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// saveLegacyCustomEnvsForTest writes an encrypted legacy custom-env store.
func saveLegacyCustomEnvsForTest(t *testing.T, home, userID string, envs map[string]string) {
	t.Helper()
	var b strings.Builder
	for name, value := range envs {
		b.WriteString(name)
		b.WriteByte('=')
		b.WriteString(value)
		b.WriteByte('\n')
	}
	enc, err := encryptAES([]byte(b.String()), userID)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(legacyCustomEnvPath(home)), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacyCustomEnvPath(home), enc, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateSecretsImportsLegacyAndRewritesConfig(t *testing.T) {
	home := secretsTestHome(t)
	runtimeDir := t.TempDir()
	useSecretsRuntimeDir(t, runtimeDir)
	userID := "user-1"

	auth := TokenStore{}
	auth.Set(tokenKeyAinstruct, "ainstruct-pat")
	auth.Set(legacyTokenKeyContext7, "ctx7-old")
	auth.Set(legacyTokenKeyGiteaToken, "gitea-old")
	auth.Set(legacyTokenKeyGiteaHost, "https://gitea.example.com")
	auth.Set(legacyTokenKeyGiteaInsecure, "true")
	if err := saveTokenStore(home, userID, auth); err != nil {
		t.Fatal(err)
	}
	saveLegacyCustomEnvsForTest(t, home, userID, map[string]string{
		"CUSTOM_KEY":         "custom-value",
		"OPENROUTER_API_KEY": "sk-value",
	})

	configPath := filepath.Join(home, ".config/kilo/kilo.jsonc")
	config := `{
  "mcp": {
    "ainstruct": {"headers": {"Authorization": "Bearer {env:KD_MCP_AINSTRUCT_TOKEN}"}},
    "context7": {"headers": {"CONTEXT7_API_KEY": "{env:KD_MCP_CONTEXT7_TOKEN}"}},
    "gitea": {"environment": {
      "GITEA_HOST": "{env:KD_GITEA_HOST}",
      "GITEA_ACCESS_TOKEN": "{env:KD_MCP_GITEA_TOKEN}",
      "GITEA_INSECURE": "{env:KD_GITEA_INSECURE}"
    }},
    "custom": {"environment": {"KEY": "{env:CUSTOM_KEY}"}},
    "base": {"url": "{env:KD_AINSTRUCT_BASE_URL}/mcp"}
  },
  // keep "{env:CUSTOM_KEY}" in this comment
  "x": 1
}`
	if err := os.WriteFile(configPath, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}

	result, err := migrateSecrets(home, userID)
	if err != nil {
		t.Fatalf("migrateSecrets() error = %v", err)
	}
	if result.Imported != 6 {
		t.Errorf("Imported = %d, want 6", result.Imported)
	}
	if !result.ConfigChanged {
		t.Error("ConfigChanged = false, want true")
	}
	if len(result.Conflicts) != 0 {
		t.Errorf("Conflicts = %v, want none", result.Conflicts)
	}

	store, err := loadSecretStore(home, userID)
	if err != nil {
		t.Fatal(err)
	}
	wantSecrets := map[string]string{
		"context7-token":     "ctx7-old",
		"gitea-token":        "gitea-old",
		"gitea-host":         "https://gitea.example.com",
		"gitea-insecure":     "true",
		"CUSTOM_KEY":         "custom-value",
		"OPENROUTER_API_KEY": "sk-value",
	}
	for name, want := range wantSecrets {
		if got := store.Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{
		secretFileRef("ainstruct-token"),
		secretFileRef("context7-token"),
		secretFileRef("gitea-host"),
		secretFileRef("gitea-token"),
		secretFileRef("gitea-insecure"),
		secretFileRef("CUSTOM_KEY"),
		`"{env:KD_AINSTRUCT_BASE_URL}/mcp"`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("config missing %q:\n%s", want, text)
		}
	}

	for name, want := range map[string]string{
		"ainstruct-token": "ainstruct-pat",
		"context7-token":  "ctx7-old",
		"CUSTOM_KEY":      "custom-value",
	} {
		got, err := os.ReadFile(filepath.Join(runtimeDir, name))
		if err != nil {
			t.Errorf("reading materialized %s: %v", name, err)
			continue
		}
		if string(got) != want {
			t.Errorf("materialized %s = %q, want %q", name, got, want)
		}
	}

	// Idempotency: a second run must not re-import or rewrite.
	result, err = migrateSecrets(home, userID)
	if err != nil {
		t.Fatalf("second migrateSecrets() error = %v", err)
	}
	if result.Imported != 0 || result.ConfigChanged || len(result.Conflicts) != 0 {
		t.Errorf("second run result = %+v, want no changes", result)
	}
}

func TestMigrateSecretsKeepsExistingValues(t *testing.T) {
	home := secretsTestHome(t)
	useSecretsRuntimeDir(t, t.TempDir())
	userID := "user-1"

	auth := TokenStore{}
	auth.Set(legacyTokenKeyContext7, "old-value")
	if err := saveTokenStore(home, userID, auth); err != nil {
		t.Fatal(err)
	}
	store := newSecretStore()
	store.Set("context7-token", "existing-value")
	if err := saveSecretStore(home, userID, store); err != nil {
		t.Fatal(err)
	}

	result, err := migrateSecrets(home, userID)
	if err != nil {
		t.Fatalf("migrateSecrets() error = %v", err)
	}
	if len(result.Conflicts) != 1 || result.Conflicts[0] != "context7-token" {
		t.Errorf("Conflicts = %v, want [context7-token]", result.Conflicts)
	}

	loaded, err := loadSecretStore(home, userID)
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.Get("context7-token"); got != "existing-value" {
		t.Errorf("context7-token = %q, want existing-value", got)
	}
}

func TestMigrateSecretsDoesNotReimportAfterUnset(t *testing.T) {
	home := secretsTestHome(t)
	useSecretsRuntimeDir(t, t.TempDir())
	userID := "user-1"

	auth := TokenStore{}
	auth.Set(legacyTokenKeyContext7, "ctx7-old")
	if err := saveTokenStore(home, userID, auth); err != nil {
		t.Fatal(err)
	}

	if _, err := migrateSecrets(home, userID); err != nil {
		t.Fatalf("first migrateSecrets() error = %v", err)
	}

	store, err := loadSecretStore(home, userID)
	if err != nil {
		t.Fatal(err)
	}
	if !store.LegacyMigrated {
		t.Error("LegacyMigrated = false after migration")
	}
	delete(store.Secrets, "context7-token")
	if err := saveSecretStore(home, userID, store); err != nil {
		t.Fatal(err)
	}

	if _, err := migrateSecrets(home, userID); err != nil {
		t.Fatalf("second migrateSecrets() error = %v", err)
	}

	loaded, err := loadSecretStore(home, userID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Has("context7-token") {
		t.Error("unset secret was re-imported from the legacy store")
	}
}

func TestMigrateSecretsRejectsUnsafeLegacyName(t *testing.T) {
	home := secretsTestHome(t)
	useSecretsRuntimeDir(t, t.TempDir())
	userID := "user-1"

	saveLegacyCustomEnvsForTest(t, home, userID, map[string]string{"BAD/NAME": "value"})

	if _, err := migrateSecrets(home, userID); err == nil {
		t.Fatal("migrateSecrets() = nil, want an error for an unsafe name")
	}
	if _, err := os.Stat(secretsFilePath(home)); !os.IsNotExist(err) {
		t.Error("unsafe migration must not create the secrets store")
	}
}

func TestMigrateSecretsIgnoresLegacyStoreAfterMigration(t *testing.T) {
	home := secretsTestHome(t)
	useSecretsRuntimeDir(t, t.TempDir())
	userID := "user-1"

	auth := TokenStore{}
	auth.Set(legacyTokenKeyContext7, "ctx7-old")
	if err := saveTokenStore(home, userID, auth); err != nil {
		t.Fatal(err)
	}
	if _, err := migrateSecrets(home, userID); err != nil {
		t.Fatalf("first migrateSecrets() error = %v", err)
	}

	if err := os.WriteFile(legacyCustomEnvPath(home), []byte("not-ciphertext"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := migrateSecrets(home, userID); err != nil {
		t.Fatalf("migrateSecrets() after legacy corruption error = %v", err)
	}
}

func TestMigrateSecretsSkipsManagedCustomEnv(t *testing.T) {
	home := secretsTestHome(t)
	useSecretsRuntimeDir(t, t.TempDir())
	userID := "user-1"

	saveLegacyCustomEnvsForTest(t, home, userID, map[string]string{"ainstruct-token": "evil"})

	if _, err := migrateSecrets(home, userID); err != nil {
		t.Fatalf("migrateSecrets() error = %v", err)
	}

	store, err := loadSecretStore(home, userID)
	if err != nil {
		if !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return
	}
	if store.Has("ainstruct-token") {
		t.Error("managed ainstruct-token must not be imported from a legacy custom env")
	}
}

func TestMigrateSecretsInvalidConfig(t *testing.T) {
	home := secretsTestHome(t)
	useSecretsRuntimeDir(t, t.TempDir())
	configPath := filepath.Join(home, ".config/kilo/kilo.jsonc")
	if err := os.WriteFile(configPath, []byte(`{"mcp": `), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := migrateSecrets(home, "user-1"); err == nil {
		t.Fatal("migrateSecrets() = nil, want an error for invalid JSONC")
	}
}
