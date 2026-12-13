package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"

	"github.com/mbabic84/kilo-docker/pkg/utils"
)

// Canonical names for secrets that map to MCP server configuration.
const (
	secretNameAinstruct     = "ainstruct-token"
	secretNameContext7      = "context7-token"
	secretNameGiteaToken    = "gitea-token"
	secretNameGiteaHost     = "gitea-host"
	secretNameGiteaInsecure = "gitea-insecure"
)

// secretsRuntimeDir is the tmpfs directory Kilo reads materialized secret files
// from. It is a variable so tests can redirect it to a temporary directory.
var secretsRuntimeDir = "/run/kilo/secrets"

// secretNameRe is the allow-list for secret names. Names become file names in
// secretsRuntimeDir, so path separators, leading dots, and traversal are not
// permitted.
var secretNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

// secretFileRefRe matches Kilo {file:...} variable references in config.
var secretFileRefRe = regexp.MustCompile(`\{file:([^}]*)\}`)

// knownMCPSecretNames are always materialized, even when empty, so a disabled
// MCP entry with a {file:...} reference still resolves.
var knownMCPSecretNames = []string{
	secretNameAinstruct,
	secretNameContext7,
	secretNameGiteaToken,
	secretNameGiteaHost,
	secretNameGiteaInsecure,
}

// SecretStore is the decrypted representation of the user-managed secrets
// store. Values are kept in a map so unknown names survive round trips.
type SecretStore struct {
	Version        int               `json:"version"`
	LegacyMigrated bool              `json:"legacyMigrated,omitempty"`
	Secrets        map[string]string `json:"secrets"`
}

// newSecretStore returns an empty, versioned store.
func newSecretStore() SecretStore {
	return SecretStore{Version: 1, Secrets: map[string]string{}}
}

// Get returns the value for name, or "" when unset.
func (s SecretStore) Get(name string) string {
	if s.Secrets == nil {
		return ""
	}
	return s.Secrets[name]
}

// Set stores value under name.
func (s *SecretStore) Set(name, value string) {
	if s.Secrets == nil {
		s.Secrets = map[string]string{}
	}
	s.Secrets[name] = value
}

// Has reports whether name is present (even with an empty value).
func (s SecretStore) Has(name string) bool {
	if s.Secrets == nil {
		return false
	}
	_, ok := s.Secrets[name]
	return ok
}

// secretsFilePath returns the encrypted secrets store path.
func secretsFilePath(home string) string {
	return filepath.Join(home, ".local/share/kilo-docker/.secrets.json.enc")
}

// validateSecretName rejects names that cannot be used safely as a file name.
func validateSecretName(name string) error {
	if name == "" {
		return errors.New("secret name is required")
	}
	if !secretNameRe.MatchString(name) {
		return fmt.Errorf("invalid secret name %q: must start with a letter or digit and contain only letters, digits, '.', '_' or '-' (max 128 chars)", name)
	}
	if strings.Contains(name, "..") {
		return fmt.Errorf("invalid secret name %q: '..' is not allowed", name)
	}
	if filepath.Base(name) != name {
		return fmt.Errorf("invalid secret name %q: path separators are not allowed", name)
	}
	return nil
}

// loadSecretStore reads and decrypts the secrets store. A missing file returns
// an empty store together with the original error so callers can distinguish
// "not configured yet" from corruption.
func loadSecretStore(home, userID string) (SecretStore, error) {
	encData, err := os.ReadFile(secretsFilePath(home))
	if err != nil {
		return newSecretStore(), err
	}
	decrypted, needsReencrypt, err := decryptStoreData(encData, userID)
	if err != nil {
		return newSecretStore(), fmt.Errorf("decrypt secrets store: %w", err)
	}

	var store SecretStore
	if err := json.Unmarshal(decrypted, &store); err != nil {
		return newSecretStore(), fmt.Errorf("parse secrets store: %w", err)
	}
	if store.Version != 1 {
		return newSecretStore(), fmt.Errorf("unsupported secrets store version %d", store.Version)
	}
	if store.Secrets == nil {
		store.Secrets = map[string]string{}
	}
	for name := range store.Secrets {
		if err := validateSecretName(name); err != nil {
			return newSecretStore(), fmt.Errorf("secrets store contains an invalid name: %w", err)
		}
	}
	if needsReencrypt {
		if err := saveSecretStore(home, userID, store); err != nil {
			utils.LogWarn("[secrets] Failed to re-encrypt secrets store with host key: %v\n", err)
		}
	}
	return store, nil
}

// saveSecretStore encrypts and atomically writes the secrets store with mode
// 0600. The parent directory is created when missing.
func saveSecretStore(home, userID string, store SecretStore) error {
	store.Version = 1
	if store.Secrets == nil {
		store.Secrets = map[string]string{}
	}

	plaintext, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}
	encData, err := encryptStoreData(plaintext, userID)
	if err != nil {
		return err
	}
	return utils.WriteFileAtomic(secretsFilePath(home), encData, 0o600)
}

// loadCombinedSecrets returns user-managed secrets plus the managed Ainstruct
// token from the auth store. A missing store is treated as empty; a corrupt
// store is fatal. The returned int is the number of user-managed secrets.
func loadCombinedSecrets(home, userID string) (map[string]string, int, error) {
	secrets, err := loadSecretStore(home, userID)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, 0, fmt.Errorf("cannot read secrets store: %w", err)
		}
		secrets = newSecretStore()
	}

	auth, err := loadTokenStore(home, userID)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, 0, fmt.Errorf("cannot read auth store: %w", err)
		}
		auth = TokenStore{}
	}

	values := make(map[string]string, len(secrets.Secrets)+1)
	for name, value := range secrets.Secrets {
		values[name] = value
	}
	values[secretNameAinstruct] = auth.Get(tokenKeyAinstruct)
	return values, len(secrets.Secrets), nil
}

// materializeSecrets writes one file per secret to secretsRuntimeDir. Known
// MCP names are always written, and config {file:...} references are scanned
// so missing references get an empty placeholder. Stale files are removed.
func materializeSecrets(home, userID string) (int, error) {
	values, _, err := loadCombinedSecrets(home, userID)
	if err != nil {
		return 0, err
	}
	if _, err := os.Stat(tokenFilePath(home)); errors.Is(err, os.ErrNotExist) {
		utils.LogWarn("[secrets] Auth store not found; %s will be empty\n", secretNameAinstruct)
	}

	for _, name := range knownMCPSecretNames {
		if _, ok := values[name]; !ok {
			values[name] = ""
		}
	}

	refs, err := scanSecretFileRefs(filepath.Join(home, ".config", "kilo", "kilo.jsonc"))
	if err != nil {
		return 0, err
	}
	for _, name := range refs {
		if _, ok := values[name]; !ok {
			values[name] = ""
		}
	}

	for name := range values {
		if err := validateSecretName(name); err != nil {
			return 0, err
		}
	}

	info, err := os.Lstat(secretsRuntimeDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, fmt.Errorf("secrets runtime directory %s is missing; restart the container so init can create it", secretsRuntimeDir)
		}
		return 0, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return 0, fmt.Errorf("secrets runtime path %s must not be a symlink", secretsRuntimeDir)
	}
	if !info.IsDir() {
		return 0, fmt.Errorf("secrets runtime path %s is not a directory", secretsRuntimeDir)
	}

	for name, value := range values {
		if err := writeSecretFile(secretsRuntimeDir, name, value); err != nil {
			return 0, err
		}
	}
	if err := removeStaleSecretFiles(secretsRuntimeDir, values); err != nil {
		return 0, err
	}
	return len(values), nil
}

// scanSecretFileRefs returns the secret names referenced by {file:...} entries
// under secretsRuntimeDir in the given config. Comments are ignored.
func scanSecretFileRefs(configPath string) ([]string, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	data = stripJSONCComments(data)

	wantDir := filepath.Clean(secretsRuntimeDir)
	seen := map[string]bool{}
	var names []string
	for _, match := range secretFileRefRe.FindAllSubmatch(data, -1) {
		rawRef := string(match[1])
		refPath := filepath.Clean(rawRef)
		if filepath.Dir(refPath) != wantDir {
			if strings.HasPrefix(filepath.ToSlash(rawRef), filepath.ToSlash(wantDir)+"/") {
				return nil, fmt.Errorf("config %s references an invalid secret path %q", configPath, rawRef)
			}
			continue
		}
		name := filepath.Base(refPath)
		if err := validateSecretName(name); err != nil {
			return nil, fmt.Errorf("config %s references an invalid secret path %q: %w", configPath, rawRef, err)
		}
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	return names, nil
}

// writeSecretFile writes a secret value without following symlinks. The file is
// created or truncated with mode 0600.
func writeSecretFile(dir, name, value string) error {
	if err := validateSecretName(name); err != nil {
		return err
	}
	path := filepath.Join(dir, name)

	if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
		if err := os.Remove(path); err != nil {
			return fmt.Errorf("remove symlink %s: %w", path, err)
		}
	}

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return fmt.Errorf("open secret file %s: %w", path, err)
	}
	if _, err := f.WriteString(value); err != nil {
		_ = f.Close()
		return fmt.Errorf("write secret file %s: %w", path, err)
	}
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		return fmt.Errorf("chmod secret file %s: %w", path, err)
	}
	return f.Close()
}

// removeStaleSecretFiles deletes files in dir that are no longer configured or
// referenced. Directories are left untouched.
func removeStaleSecretFiles(dir string, keep map[string]string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if _, ok := keep[entry.Name()]; ok {
			continue
		}
		if entry.IsDir() {
			utils.LogWarn("[secrets] Skipping unexpected directory %s\n", filepath.Join(dir, entry.Name()))
			continue
		}
		if err := os.Remove(filepath.Join(dir, entry.Name())); err != nil {
			return fmt.Errorf("remove stale secret file %s: %w", entry.Name(), err)
		}
	}
	return nil
}

// secretFileRef renders a Kilo {file:...} reference for a materialized secret.
func secretFileRef(name string) string {
	return "{file:" + filepath.ToSlash(filepath.Join(secretsRuntimeDir, name)) + "}"
}

// chownSecretsRuntimeDirTo hands ownership of the runtime directory and its
// files to the given user. It is a no-op for unprivileged callers.
func chownSecretsRuntimeDirTo(uid, gid int) {
	if os.Geteuid() != 0 {
		return
	}
	if err := os.Chown(secretsRuntimeDir, uid, gid); err != nil {
		utils.LogWarn("[secrets] Failed to chown %s: %v\n", secretsRuntimeDir, err)
		return
	}
	entries, err := os.ReadDir(secretsRuntimeDir)
	if err != nil {
		utils.LogWarn("[secrets] Failed to read %s: %v\n", secretsRuntimeDir, err)
		return
	}
	for _, entry := range entries {
		if err := os.Chown(filepath.Join(secretsRuntimeDir, entry.Name()), uid, gid); err != nil {
			utils.LogWarn("[secrets] Failed to chown %s: %v\n", entry.Name(), err)
		}
	}
}

// stripJSONCTrailingCommas removes commas that act only as trailing
// separators before '}' or ']'. Kilo accepts trailing commas in kilo.jsonc,
// but encoding/json does not.
func stripJSONCTrailingCommas(data []byte) []byte {
	out := make([]byte, 0, len(data))
	inString := false
	escaped := false
	for i := 0; i < len(data); i++ {
		c := data[i]
		if inString {
			out = append(out, c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			out = append(out, c)
			continue
		}
		if c == ',' {
			j := i + 1
			for j < len(data) && (data[j] == ' ' || data[j] == '\t' || data[j] == '\n' || data[j] == '\r') {
				j++
			}
			if j < len(data) && (data[j] == '}' || data[j] == ']') {
				continue
			}
		}
		out = append(out, c)
	}
	return out
}

// validateJSONC verifies that data is valid JSON once comments and trailing
// commas are removed.
func validateJSONC(data []byte) error {
	var value any
	return json.Unmarshal(stripJSONCTrailingCommas(stripJSONCComments(data)), &value)
}

// rewriteSecretConfigRefs replaces exact {env:...} tokens with {file:...}
// references outside JSONC comments. Comments and formatting are preserved.
func rewriteSecretConfigRefs(configPath string, replacements map[string]string) (bool, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	if len(replacements) == 0 {
		return false, nil
	}
	if err := validateJSONC(data); err != nil {
		return false, fmt.Errorf("invalid config before secret rewrite: %w", err)
	}

	keys := make([]string, 0, len(replacements))
	for key := range replacements {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	pairs := make([]string, 0, len(keys)*2)
	for _, key := range keys {
		pairs = append(pairs, key, replacements[key])
	}
	replacer := strings.NewReplacer(pairs...)

	changed := false
	out := jsoncCommentRe.ReplaceAllFunc(data, func(match []byte) []byte {
		if len(match) == 0 || match[0] != '"' {
			return match
		}
		replaced := replacer.Replace(string(match))
		if replaced != string(match) {
			changed = true
		}
		return []byte(replaced)
	})
	if !changed {
		return false, nil
	}
	if err := validateJSONC(out); err != nil {
		return false, fmt.Errorf("invalid config after secret rewrite: %w", err)
	}
	if err := utils.WriteFileAtomic(configPath, out, 0o600); err != nil {
		return false, err
	}
	return true, nil
}
