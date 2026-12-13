package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mbabic84/kilo-docker/pkg/utils"
)

// Legacy auth-store keys that are migrated into the secrets store. They stay
// in the old store for rollback but are no longer read by the current code.
const (
	legacyTokenKeyContext7      = "KD_MCP_CONTEXT7_TOKEN"
	legacyTokenKeyGiteaToken    = "KD_MCP_GITEA_TOKEN"
	legacyTokenKeyGiteaHost     = "KD_GITEA_HOST"
	legacyTokenKeyGiteaInsecure = "KD_GITEA_INSECURE"
)

// legacyCustomEnvPath returns the old custom-env store path.
func legacyCustomEnvPath(home string) string {
	return filepath.Join(home, ".local/share/kilo-docker/.custom-envs.env.enc")
}

// loadLegacyCustomEnvs reads and decrypts the old custom-env store.
func loadLegacyCustomEnvs(home, userID string) (map[string]string, error) {
	encData, err := os.ReadFile(legacyCustomEnvPath(home))
	if err != nil {
		return nil, err
	}
	decrypted, err := decryptAES(encData, userID)
	if err != nil {
		return nil, err
	}
	return parseEnvMap(string(decrypted)), nil
}

// parseEnvMap parses KEY=VALUE lines. Empty and malformed lines are skipped.
// It is retained for reading the legacy custom-env store.
func parseEnvMap(data string) map[string]string {
	envs := make(map[string]string)
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 || parts[0] == "" {
			continue
		}
		envs[parts[0]] = parts[1]
	}
	return envs
}

// secretMigrationResult summarizes what migrateSecrets changed.
type secretMigrationResult struct {
	Imported      int
	Conflicts     []string
	ConfigChanged bool
}

// loadMigrationStores loads the new secrets store plus the legacy auth and
// custom-env stores. Missing stores are treated as empty; corrupt stores are
// fatal. Once the new store is marked as migrated, the legacy custom-env store
// is only a rollback artifact and is not read again.
func loadMigrationStores(home, userID string) (SecretStore, TokenStore, map[string]string, error) {
	secrets, err := loadSecretStore(home, userID)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return SecretStore{}, nil, nil, fmt.Errorf("cannot read secrets store: %w", err)
		}
		secrets = newSecretStore()
	}

	auth, err := loadTokenStore(home, userID)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return SecretStore{}, nil, nil, fmt.Errorf("cannot read auth store: %w", err)
		}
		auth = TokenStore{}
	}

	if secrets.LegacyMigrated {
		return secrets, auth, map[string]string{}, nil
	}

	legacy, err := loadLegacyCustomEnvs(home, userID)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return SecretStore{}, nil, nil, fmt.Errorf("cannot read legacy custom env store: %w", err)
		}
		legacy = map[string]string{}
	}

	for name := range legacy {
		if err := validateSecretName(name); err != nil {
			return SecretStore{}, nil, nil, fmt.Errorf("legacy custom env %q cannot be migrated: %w", name, err)
		}
	}
	return secrets, auth, legacy, nil
}

// importLegacySecrets copies legacy values into the new store without
// overwriting existing values. Conflicts are reported by name only.
func importLegacySecrets(secrets *SecretStore, auth TokenStore, legacy map[string]string) (int, []string) {
	imported := 0
	var conflicts []string

	setIfAbsent := func(name, value string) {
		if existing, ok := secrets.Secrets[name]; ok {
			if existing != value && value != "" {
				conflicts = append(conflicts, name)
			}
			return
		}
		secrets.Set(name, value)
		imported++
	}

	for name, legacyKey := range map[string]string{
		secretNameContext7:      legacyTokenKeyContext7,
		secretNameGiteaToken:    legacyTokenKeyGiteaToken,
		secretNameGiteaHost:     legacyTokenKeyGiteaHost,
		secretNameGiteaInsecure: legacyTokenKeyGiteaInsecure,
	} {
		if value := auth.Get(legacyKey); value != "" {
			setIfAbsent(name, value)
		}
	}

	for name, value := range legacy {
		if name == secretNameAinstruct {
			utils.LogWarn("[secrets] Legacy custom env %q is managed by login; skipping\n", name)
			continue
		}
		setIfAbsent(name, value)
	}
	return imported, conflicts
}

// buildSecretReplacements returns the exact config token replacements for the
// migrated stores.
func buildSecretReplacements(secrets SecretStore, legacy map[string]string) map[string]string {
	replacements := knownSecretReplacements()
	for name := range secrets.Secrets {
		replacements["{env:"+name+"}"] = secretFileRef(name)
	}
	for name := range legacy {
		replacements["{env:"+name+"}"] = secretFileRef(name)
	}
	return replacements
}

// migrateSecrets imports the legacy auth/custom-env values into the secrets
// store, rewrites kilo.jsonc references, materializes the runtime files, and
// refreshes MCP enabled states. It is idempotent.
func migrateSecrets(home, userID string) (secretMigrationResult, error) {
	var result secretMigrationResult

	secrets, auth, legacy, err := loadMigrationStores(home, userID)
	if err != nil {
		return result, err
	}

	if !secrets.LegacyMigrated {
		result.Imported, result.Conflicts = importLegacySecrets(&secrets, auth, legacy)
		secrets.LegacyMigrated = true
		if err := saveSecretStore(home, userID, secrets); err != nil {
			return result, fmt.Errorf("save secrets store: %w", err)
		}
	}

	configPath := filepath.Join(home, ".config", "kilo", "kilo.jsonc")
	changed, err := rewriteSecretConfigRefs(configPath, buildSecretReplacements(secrets, legacy))
	if err != nil {
		return result, err
	}
	result.ConfigChanged = changed

	if _, err := materializeSecrets(home, userID); err != nil {
		return result, err
	}
	if err := applyMCPEnabledFromEnvForUser(home, userID); err != nil {
		return result, err
	}
	return result, nil
}
