package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// useHostSecretsKeyPath redirects the host key path for a test.
func useHostSecretsKeyPath(t *testing.T, path string) {
	t.Helper()
	old := hostSecretsKeyPath
	hostSecretsKeyPath = path
	t.Cleanup(func() { hostSecretsKeyPath = old })
}

func writeTestHostKey(t *testing.T, path, key string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(key+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadHostSecretsKeyMissing(t *testing.T) {
	useHostSecretsKeyPath(t, filepath.Join(t.TempDir(), "missing"))

	key, ok, err := loadHostSecretsKey()
	if err != nil {
		t.Fatalf("loadHostSecretsKey() error = %v", err)
	}
	if ok || key != "" {
		t.Errorf("loadHostSecretsKey() = (%q, %v), want empty and false", key, ok)
	}
}

func TestLoadHostSecretsKeyValid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secrets.key")
	want := strings.Repeat("ab", 32)
	writeTestHostKey(t, path, want)
	useHostSecretsKeyPath(t, path)

	key, ok, err := loadHostSecretsKey()
	if err != nil {
		t.Fatalf("loadHostSecretsKey() error = %v", err)
	}
	if !ok || key != want {
		t.Errorf("loadHostSecretsKey() = (%q, %v), want (%q, true)", key, ok, want)
	}
}

func TestLoadHostSecretsKeyInvalid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secrets.key")
	writeTestHostKey(t, path, "not-a-key")
	useHostSecretsKeyPath(t, path)

	if _, _, err := loadHostSecretsKey(); err == nil {
		t.Fatal("loadHostSecretsKey() = nil error, want an error for an invalid key")
	}
}

func TestStoreEncryptionKeyFallsBackToUserID(t *testing.T) {
	useHostSecretsKeyPath(t, filepath.Join(t.TempDir(), "missing"))

	key, err := storeEncryptionKey("user-1")
	if err != nil {
		t.Fatalf("storeEncryptionKey() error = %v", err)
	}
	if key != "user-1" {
		t.Errorf("storeEncryptionKey() = %q, want user-1", key)
	}
}

func TestDecryptStoreDataPrefersHostKeyAndFallsBack(t *testing.T) {
	userID := "user-1"
	hostKey := strings.Repeat("cd", 32)
	path := filepath.Join(t.TempDir(), "secrets.key")
	writeTestHostKey(t, path, hostKey)
	useHostSecretsKeyPath(t, path)

	hostEnc, err := encryptAES([]byte("host-data"), hostKey)
	if err != nil {
		t.Fatal(err)
	}
	plaintext, needsReencrypt, err := decryptStoreData(hostEnc, userID)
	if err != nil {
		t.Fatalf("decryptStoreData(host) error = %v", err)
	}
	if string(plaintext) != "host-data" || needsReencrypt {
		t.Errorf("host decrypt = (%q, %v), want (host-data, false)", plaintext, needsReencrypt)
	}

	legacyEnc, err := encryptAES([]byte("legacy-data"), userID)
	if err != nil {
		t.Fatal(err)
	}
	plaintext, needsReencrypt, err = decryptStoreData(legacyEnc, userID)
	if err != nil {
		t.Fatalf("decryptStoreData(legacy) error = %v", err)
	}
	if string(plaintext) != "legacy-data" || !needsReencrypt {
		t.Errorf("legacy decrypt = (%q, %v), want (legacy-data, true)", plaintext, needsReencrypt)
	}
}

func TestTokenStoreReencryptsWithHostKey(t *testing.T) {
	home := tokenTestHome(t)
	userID := "user-1"

	store := TokenStore{}
	store.Set(tokenKeyAinstruct, "ainstruct-pat")
	legacy, err := encryptAES(store.encode(), userID)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tokenFilePath(home), legacy, 0o600); err != nil {
		t.Fatal(err)
	}

	hostKey := strings.Repeat("ef", 32)
	path := filepath.Join(t.TempDir(), "secrets.key")
	writeTestHostKey(t, path, hostKey)
	useHostSecretsKeyPath(t, path)

	loaded, err := loadTokenStore(home, userID)
	if err != nil {
		t.Fatalf("loadTokenStore() error = %v", err)
	}
	if got := loaded.Get(tokenKeyAinstruct); got != "ainstruct-pat" {
		t.Errorf("ainstruct = %q, want ainstruct-pat", got)
	}

	data, err := os.ReadFile(tokenFilePath(home))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decryptAES(data, hostKey); err != nil {
		t.Errorf("token store was not re-encrypted with the host key: %v", err)
	}
	if _, err := decryptAES(data, userID); err == nil {
		t.Error("token store still decrypts with the legacy user-ID key")
	}
}

func TestSecretStoreReencryptsWithHostKey(t *testing.T) {
	home := secretsTestHome(t)
	userID := "user-1"

	store := newSecretStore()
	store.Set("context7-token", "ctx7")
	plaintext, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := encryptAES(plaintext, userID)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(secretsFilePath(home), legacy, 0o600); err != nil {
		t.Fatal(err)
	}

	hostKey := strings.Repeat("12", 32)
	path := filepath.Join(t.TempDir(), "secrets.key")
	writeTestHostKey(t, path, hostKey)
	useHostSecretsKeyPath(t, path)

	loaded, err := loadSecretStore(home, userID)
	if err != nil {
		t.Fatalf("loadSecretStore() error = %v", err)
	}
	if got := loaded.Get("context7-token"); got != "ctx7" {
		t.Errorf("context7-token = %q, want ctx7", got)
	}

	data, err := os.ReadFile(secretsFilePath(home))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decryptAES(data, hostKey); err != nil {
		t.Errorf("secrets store was not re-encrypted with the host key: %v", err)
	}
	if _, err := decryptAES(data, userID); err == nil {
		t.Error("secrets store still decrypts with the legacy user-ID key")
	}
}
