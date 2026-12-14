package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"

	"github.com/mbabic84/kilo-docker/pkg/utils"
	"golang.org/x/term"
)

// defaultGiteaHost is offered when no Gitea host has been stored yet.
const defaultGiteaHost = "https://gitea.com"

// envNameRe is the allow-list for environment variable names used by
// "secrets run --env TARGET=SECRET".
var envNameRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// runSecretsCommand dispatches the "secrets" subcommand.
func runSecretsCommand(args []string) error {
	if err := dropSecretsPrivileges(); err != nil {
		return err
	}
	if len(args) > 0 && args[0] == "--complete" {
		showSecretCompletions()
		return nil
	}
	if len(args) == 0 {
		return fmt.Errorf("secrets requires a subcommand: list, set, unset, setup, migrate, materialize, run, path")
	}

	switch args[0] {
	case "list":
		return runSecretsList()
	case "set":
		return runSecretsSet(args[1:])
	case "unset":
		return runSecretsUnset(args[1:])
	case "setup":
		if len(args) < 2 || args[1] != "mcp" {
			return fmt.Errorf("usage: kilo-entrypoint secrets setup mcp")
		}
		return runSecretsSetupMCP()
	case "migrate":
		return runSecretsMigrate(secretsUserConfig)
	case "materialize":
		return runSecretsMaterialize()
	case "run":
		return runSecretsRun(args[1:])
	case "path":
		return runSecretsPath(args[1:])
	default:
		return fmt.Errorf("unknown secrets subcommand: %s", args[0])
	}
}

// errNoUserConfig indicates the container has not been initialized yet.
var errNoUserConfig = errors.New("no user config found")

// secretsUserConfig returns the home directory and user ID, or an error when
// the container has not been initialized yet.
func secretsUserConfig() (string, string, error) {
	homeDir, _, _, userID := loadUserConfig()
	if homeDir == "" || userID == "" {
		return "", "", errNoUserConfig
	}
	return homeDir, userID, nil
}

// dropSecretsPrivileges switches to the container user when the command was
// invoked as root (for example through docker exec), so files it writes remain
// readable by the user-run wrapper.
func dropSecretsPrivileges() error {
	if os.Geteuid() != 0 {
		return nil
	}
	homeDir, username, _, _ := loadUserConfig()
	if homeDir == "" || username == "" {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(homeDir, ".local/share/kilo-docker/.user-config.json"))
	if err != nil {
		return nil
	}
	var config map[string]string
	if err := json.Unmarshal(data, &config); err != nil {
		return nil
	}
	uid, uidErr := strconv.Atoi(config["uid"])
	gid, gidErr := strconv.Atoi(config["gid"])
	if uidErr != nil || gidErr != nil {
		return nil
	}

	if groups := getUserGroups(username); len(groups) > 0 {
		_ = syscall.Setgroups(groups)
	}
	if err := syscall.Setgid(gid); err != nil {
		return fmt.Errorf("drop privileges: setgid: %w", err)
	}
	if err := syscall.Setuid(uid); err != nil {
		return fmt.Errorf("drop privileges: setuid: %w", err)
	}
	return nil
}

// knownSecretReplacements maps legacy {env:...} tokens to their materialized
// file references.
func knownSecretReplacements() map[string]string {
	return map[string]string{
		"{env:" + legacyTokenKeyContext7 + "}":      secretFileRef(secretNameContext7),
		"{env:" + legacyTokenKeyGiteaToken + "}":    secretFileRef(secretNameGiteaToken),
		"{env:" + legacyTokenKeyGiteaHost + "}":     secretFileRef(secretNameGiteaHost),
		"{env:" + legacyTokenKeyGiteaInsecure + "}": secretFileRef(secretNameGiteaInsecure),
		"{env:" + tokenKeyAinstruct + "}":           secretFileRef(secretNameAinstruct),
	}
}

// runSecretsList prints secret names with masked values. Raw values are never
// printed.
func runSecretsList() error {
	homeDir, userID, err := secretsUserConfig()
	if err != nil {
		return err
	}
	values, userManaged, err := loadCombinedSecrets(homeDir, userID)
	if err != nil {
		return err
	}
	if userManaged == 0 {
		utils.Log("[kilo-docker] No secrets stored\n", utils.WithOutput())
		return nil
	}

	utils.Log("[kilo-docker] Secrets:\n", utils.WithOutput())
	for _, line := range formatSecretList(values) {
		utils.Log("%s\n", line, utils.WithOutput())
	}
	return nil
}

// formatSecretList renders the masked secret list without printing raw values.
func formatSecretList(values map[string]string) []string {
	names := make([]string, 0, len(values))
	maxLen := 0
	for name := range values {
		names = append(names, name)
		if len(name) > maxLen {
			maxLen = len(name)
		}
	}
	sort.Strings(names)

	lines := make([]string, 0, len(names))
	for _, name := range names {
		display := "[not set]"
		if values[name] != "" {
			display = maskToken(values[name])
		}
		managed := ""
		if name == secretNameAinstruct {
			managed = " (managed)"
		}
		lines = append(lines, fmt.Sprintf("  %-*s  %s%s", maxLen, name, display, managed))
	}
	return lines
}

// runSecretsSet reads a value from a hidden TTY prompt or stdin, saves it, and
// rewrites matching config references.
func runSecretsSet(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: kilo-entrypoint secrets set <name>")
	}
	if len(args) > 1 {
		return fmt.Errorf("value must be provided via stdin or an interactive prompt, not as an argument")
	}
	name := args[0]
	if name == secretNameAinstruct {
		return fmt.Errorf("%s is managed by Ainstruct login and cannot be set", name)
	}
	if err := validateSecretName(name); err != nil {
		return err
	}

	homeDir, userID, err := secretsUserConfig()
	if err != nil {
		return err
	}

	store, err := loadSecretStore(homeDir, userID)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("cannot read secrets store: %w", err)
		}
		store = newSecretStore()
	}

	value, err := readSecretValue()
	if err != nil {
		return err
	}
	store.Set(name, value)
	if err := saveSecretStore(homeDir, userID, store); err != nil {
		return fmt.Errorf("save secrets store: %w", err)
	}

	replacements := knownSecretReplacements()
	replacements["{env:"+name+"}"] = secretFileRef(name)
	if _, err := rewriteSecretConfigRefs(filepath.Join(homeDir, ".config", "kilo", "kilo.jsonc"), replacements); err != nil {
		return err
	}

	if _, err := materializeSecrets(homeDir, userID); err != nil {
		return err
	}
	if err := applyMCPEnabledFromEnvForUser(homeDir, userID); err != nil {
		return err
	}

	utils.Log("[kilo-docker] Secret %s saved. Restart Kilo to apply changes.\n", name, utils.WithOutput())
	return nil
}

// runSecretsUnset removes a secret and refreshes the materialized files.
func runSecretsUnset(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: kilo-entrypoint secrets unset <name>")
	}
	name := args[0]
	if name == secretNameAinstruct {
		return fmt.Errorf("%s is managed by Ainstruct login and cannot be unset", name)
	}
	if err := validateSecretName(name); err != nil {
		return err
	}

	homeDir, userID, err := secretsUserConfig()
	if err != nil {
		return err
	}

	store, err := loadSecretStore(homeDir, userID)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("secret %q is not set", name)
		}
		return fmt.Errorf("cannot read secrets store: %w", err)
	}
	if !store.Has(name) {
		return fmt.Errorf("secret %q is not set", name)
	}

	delete(store.Secrets, name)
	if err := saveSecretStore(homeDir, userID, store); err != nil {
		return fmt.Errorf("save secrets store: %w", err)
	}
	if _, err := materializeSecrets(homeDir, userID); err != nil {
		return err
	}
	if err := applyMCPEnabledFromEnvForUser(homeDir, userID); err != nil {
		return err
	}

	utils.Log("[kilo-docker] Secret %s removed. Restart Kilo to apply changes.\n", name, utils.WithOutput())
	return nil
}

// runSecretsSetupMCP is the guided replacement for the old mcp-tokens command.
func runSecretsSetupMCP() error {
	homeDir, userID, err := secretsUserConfig()
	if err != nil {
		return err
	}

	store, err := loadSecretStore(homeDir, userID)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("cannot read secrets store: %w", err)
		}
		store = newSecretStore()
	}

	utils.Log("[kilo-docker] MCP Secret Setup\n", utils.WithOutput())
	utils.Log("[kilo-docker] ==================\n", utils.WithOutput())
	utils.Log("[kilo-docker] \n", utils.WithOutput())

	context7Token := store.Get(secretNameContext7)
	currentContext7 := "[not set]"
	if context7Token != "" {
		currentContext7 = maskToken(context7Token)
	}
	utils.Log("[kilo-docker] Context7 token: %s\n", currentContext7, utils.WithOutput())
	utils.Log("[kilo-docker]   - Press Enter to keep current\n", utils.WithOutput())
	utils.Log("[kilo-docker]   - Type a new token to update\n", utils.WithOutput())
	utils.Log("[kilo-docker]   - Type 'clear' to disable\n", utils.WithOutput())
	utils.Log("[kilo-docker] > ", utils.WithOutput())

	input := strings.TrimSpace(readSecretInput())
	switch input {
	case "":
		// keep current
	case "clear":
		context7Token = ""
		utils.Log("[kilo-docker] Context7 token disabled\n", utils.WithOutput())
	default:
		context7Token = input
		utils.Log("[kilo-docker] Context7 token updated\n", utils.WithOutput())
	}
	store.Set(secretNameContext7, context7Token)

	if isGiteaServiceEnabled() {
		host := promptSecretGiteaHost(store.Get(secretNameGiteaHost))
		store.Set(secretNameGiteaHost, host)

		token := promptSecretGiteaToken(store.Get(secretNameGiteaToken))
		store.Set(secretNameGiteaToken, token)

		insecure := promptSecretGiteaInsecure(store.Get(secretNameGiteaInsecure) == "true")
		if insecure {
			store.Set(secretNameGiteaInsecure, "true")
		} else {
			store.Set(secretNameGiteaInsecure, "")
		}

		if token == "" {
			utils.Log("[kilo-docker] No Gitea token set; the Gitea MCP server stays disabled until one is configured\n", utils.WithOutput())
		}
	}

	if err := saveSecretStore(homeDir, userID, store); err != nil {
		return fmt.Errorf("save secrets store: %w", err)
	}
	if _, err := rewriteSecretConfigRefs(filepath.Join(homeDir, ".config", "kilo", "kilo.jsonc"), knownSecretReplacements()); err != nil {
		return err
	}
	if _, err := materializeSecrets(homeDir, userID); err != nil {
		return err
	}
	if err := applyMCPEnabledFromEnvForUser(homeDir, userID); err != nil {
		return err
	}

	utils.Log("[kilo-docker] MCP secrets saved. Restart Kilo to apply changes.\n", utils.WithOutput())
	if isGiteaServiceEnabled() && store.Get(secretNameGiteaToken) != "" {
		utils.Log("[kilo-docker] Tip: run `kilo-entrypoint secrets run --env GITEA_SERVER_URL=gitea-host --env GITEA_SERVER_TOKEN=gitea-token -- tea login add` once to configure the tea CLI\n", utils.WithOutput())
	}
	return nil
}

// runSecretsMigrate imports old stores and rewrites config references.
func runSecretsMigrate(userConfig func() (string, string, error)) error {
	homeDir, userID, err := userConfig()
	if errors.Is(err, errNoUserConfig) {
		// An uninitialized container has no stores or config to migrate. The
		// wrapper runs this before every Kilo start, including direct
		// `docker run <image> kilo ...` calls that bypass init.
		utils.Log("[secrets] No user config found; nothing to migrate\n")
		return nil
	}
	if err != nil {
		return err
	}

	result, err := migrateSecrets(homeDir, userID)
	if err != nil {
		return err
	}
	if result.Imported == 0 && !result.ConfigChanged {
		if len(result.Conflicts) > 0 {
			utils.Log("[secrets] Migration: %d conflict(s); keeping existing values\n", len(result.Conflicts))
		} else {
			utils.Log("[secrets] Migration: no changes\n")
		}
		return nil
	}

	utils.Log("[kilo-docker] Secrets migration: %d imported, %d conflict(s), config %s\n",
		result.Imported, len(result.Conflicts), configChangeLabel(result.ConfigChanged), utils.WithOutput())
	for _, name := range result.Conflicts {
		utils.LogWarn("[kilo-docker] Conflict for %s: keeping the existing secrets-store value\n", name, utils.WithOutput())
	}
	utils.Log("[kilo-docker] Restart Kilo to apply the new secret references.\n", utils.WithOutput())
	return nil
}

// configChangeLabel renders whether the config was rewritten.
func configChangeLabel(changed bool) string {
	if changed {
		return "updated"
	}
	return "unchanged"
}

// runSecretsMaterialize writes the runtime secret files.
func runSecretsMaterialize() error {
	homeDir, userID, err := secretsUserConfig()
	if err != nil {
		return err
	}
	count, err := materializeSecrets(homeDir, userID)
	if err != nil {
		return err
	}
	utils.Log("[secrets] Materialized %d secret(s) to %s\n", count, secretsRuntimeDir)
	return nil
}

// runSecretsPath prints the materialized file path for a secret, never its
// value.
func runSecretsPath(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: kilo-entrypoint secrets path <name>")
	}
	name := args[0]
	if err := validateSecretName(name); err != nil {
		return err
	}
	fmt.Println(filepath.Join(secretsRuntimeDir, name))
	return nil
}

// runSecretsRun runs a command with selected secrets exposed as environment
// variables. The values are never printed.
func runSecretsRun(args []string) error {
	var pairs [][2]string
	var command []string

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--":
			command = args[i+1:]
			i = len(args)
		case "--env":
			if i+1 >= len(args) {
				return fmt.Errorf("--env requires TARGET=SECRET")
			}
			target, secret, ok := strings.Cut(args[i+1], "=")
			if !ok || target == "" || secret == "" {
				return fmt.Errorf("--env expects TARGET=SECRET, got %q", args[i+1])
			}
			if !envNameRe.MatchString(target) {
				return fmt.Errorf("invalid environment variable name %q", target)
			}
			if err := validateSecretName(secret); err != nil {
				return err
			}
			pairs = append(pairs, [2]string{target, secret})
			i++
		default:
			return fmt.Errorf("unexpected argument %q (use --env TARGET=SECRET ... -- <command>)", args[i])
		}
	}

	if len(command) == 0 {
		return fmt.Errorf("missing command after --")
	}

	homeDir, username, _, userID := loadUserConfig()
	if homeDir == "" || userID == "" {
		return fmt.Errorf("no user config found")
	}
	values, _, err := loadCombinedSecrets(homeDir, userID)
	if err != nil {
		return err
	}

	env := os.Environ()
	env = withEnv(env, "HOME", homeDir)
	if username != "" {
		env = withEnv(env, "USER", username)
		env = withEnv(env, "LOGNAME", username)
	}
	for _, pair := range pairs {
		value, ok := values[pair[1]]
		if !ok {
			return fmt.Errorf("secret %q is not set", pair[1])
		}
		env = withEnv(env, pair[0], value)
	}

	binary, err := exec.LookPath(command[0])
	if err != nil {
		return fmt.Errorf("command not found: %s", command[0])
	}
	return syscall.Exec(binary, command, env)
}

// withEnv replaces an existing environment entry or appends a new one.
func withEnv(env []string, key, value string) []string {
	prefix := key + "="
	out := make([]string, 0, len(env)+1)
	for _, entry := range env {
		if !strings.HasPrefix(entry, prefix) {
			out = append(out, entry)
		}
	}
	return append(out, prefix+value)
}

// showSecretCompletions prints secret names for shell completion.
func showSecretCompletions() {
	homeDir, userID, err := secretsUserConfig()
	if err != nil {
		return
	}
	store, err := loadSecretStore(homeDir, userID)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return
	}

	seen := map[string]bool{}
	var names []string
	for name := range store.Secrets {
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	if !seen[secretNameAinstruct] {
		names = append(names, secretNameAinstruct)
	}
	sort.Strings(names)
	for _, name := range names {
		fmt.Println(name)
	}
}

// readSecretInput reads a secret without echoing it when stdin is a terminal.
// Piped input still works through the plain line reader.
func readSecretInput() string {
	if term.IsTerminal(int(os.Stdin.Fd())) {
		secret, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err == nil {
			return string(secret)
		}
	}
	var input string
	_, _ = fmt.Scanln(&input)
	return input
}

// readSecretValue reads a whole secret value from a hidden TTY prompt or stdin.
func readSecretValue() (string, error) {
	if term.IsTerminal(int(os.Stdin.Fd())) {
		secret, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil {
			return "", err
		}
		return string(secret), nil
	}
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(data), "\r\n"), nil
}

// promptSecretGiteaHost prompts for a Gitea base URL, keeping the current value
// on an empty line.
func promptSecretGiteaHost(current string) string {
	display := current
	if display == "" {
		display = defaultGiteaHost
	}

	utils.Log("[kilo-docker] \n", utils.WithOutput())
	utils.Log("[kilo-docker] Gitea host: %s\n", display, utils.WithOutput())
	utils.Log("[kilo-docker]   - Press Enter to keep current\n", utils.WithOutput())
	utils.Log("[kilo-docker]   - Type a new URL to update\n", utils.WithOutput())
	utils.Log("[kilo-docker]   - Type 'clear' to unset\n", utils.WithOutput())

	for {
		utils.Log("[kilo-docker] > ", utils.WithOutput())
		var input string
		_, _ = fmt.Scanln(&input)
		input = strings.TrimSpace(input)

		switch input {
		case "":
			return display
		case "clear":
			return ""
		}

		normalized, err := normalizeGiteaHost(input)
		if err != nil {
			utils.Log("[kilo-docker] Invalid host: %v\n", err, utils.WithOutput())
			continue
		}
		return normalized
	}
}

// promptSecretGiteaToken prompts for a Gitea access token without echoing it.
func promptSecretGiteaToken(current string) string {
	currentDisplay := "[not set]"
	if current != "" {
		currentDisplay = maskToken(current)
	}

	utils.Log("[kilo-docker] \n", utils.WithOutput())
	utils.Log("[kilo-docker] Gitea access token: %s\n", currentDisplay, utils.WithOutput())
	utils.Log("[kilo-docker]   - Press Enter to keep current\n", utils.WithOutput())
	utils.Log("[kilo-docker]   - Type a new token to update\n", utils.WithOutput())
	utils.Log("[kilo-docker]   - Type 'clear' to disable\n", utils.WithOutput())
	utils.Log("[kilo-docker] > ", utils.WithOutput())

	input := strings.TrimSpace(readSecretInput())
	switch input {
	case "":
		return current
	case "clear":
		return ""
	default:
		return input
	}
}

// promptSecretGiteaInsecure prompts for TLS verification, keeping the current
// value on an empty line.
func promptSecretGiteaInsecure(current bool) bool {
	suffix := "[y/N]"
	if current {
		suffix = "[Y/n]"
	}
	utils.Log("[kilo-docker] Disable TLS verification for Gitea? %s: ", suffix, utils.WithOutput())
	var input string
	_, _ = fmt.Scanln(&input)
	input = strings.TrimSpace(input)
	if input == "" {
		return current
	}
	return isTruthy(input)
}

// normalizeGiteaHost validates and normalizes a Gitea base URL. The scheme must
// be http or https, a host must be present, and trailing slashes are removed.
func normalizeGiteaHost(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("host is empty")
	}

	normalized := strings.TrimRight(trimmed, "/")
	parsed, err := url.Parse(normalized)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("URL must start with http:// or https://")
	}
	if parsed.Host == "" {
		return "", fmt.Errorf("URL must include a host")
	}
	if parsed.User != nil {
		return "", fmt.Errorf("URL must not include credentials")
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("URL must not include a query or fragment")
	}
	return normalized, nil
}

// isTruthy reports whether value is an affirmative boolean string.
func isTruthy(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "y", "on":
		return true
	}
	return false
}

// maskToken truncates and masks a token string for safe logging.
// Returns "***" for tokens shorter than 8 chars.
func maskToken(token string) string {
	if len(token) <= 8 {
		return strings.Repeat("*", len(token))
	}
	return token[:4] + "****" + token[len(token)-4:]
}
