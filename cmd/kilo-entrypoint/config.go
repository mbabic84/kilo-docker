package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/mbabic84/kilo-docker/pkg/utils"
)

// jsoncCommentRe matches JSONC comments. Go's regexp engine (RE2) is used,
// which differs from PCRE/JS regexes in two ways that matter here:
//   - `$` matches end of *text* only, not end of line, even with `(?m)`;
//     `//.*?$` would therefore swallow every following line to EOF.
//   - `.` with the `s` flag matches newlines too, so `//.*` must be
//     terminated explicitly by `\r?\n` or `\z`.
var jsoncCommentRe = regexp.MustCompile(`(?s)("(?:[^"\\]|\\.)*")|//[^\n]*|/\*.*?\*/`)

func stripJSONCComments(data []byte) []byte {
	return jsoncCommentRe.ReplaceAllFunc(data, func(match []byte) []byte {
		if match[0] == '"' {
			return match
		}
		return nil
	})
}

// mcpServerDefaults defines the canonical MCP server entries.
// When a server is enabled and the entry is missing from kilo.jsonc
// (e.g. user edited it out, or config predates a template addition),
// the entry is inserted with these defaults before the enabled toggle.
var mcpServerDefaults = map[string]map[string]any{
	"playwright": {
		"type":    "remote",
		"url":     "http://kilo-playwright-mcp:8931/mcp",
		"enabled": false,
	},
	"gitnexus": {
		"type":    "local",
		"command": []any{"gitnexus", "mcp"},
		"enabled": false,
	},
	"github": {
		"type":    "local",
		"command": []any{"gh", "mcp"},
		"enabled": false,
	},
	"gitea": {
		"type":    "local",
		"command": []any{"gitea-mcp", "-t", "stdio"},
		"enabled": false,
		"environment": map[string]any{
			"GITEA_HOST":         secretFileRef(secretNameGiteaHost),
			"GITEA_ACCESS_TOKEN": secretFileRef(secretNameGiteaToken),
			"GITEA_INSECURE":     secretFileRef(secretNameGiteaInsecure),
		},
	},
	"ainstruct": {
		"type":    "remote",
		"url":     "{env:KD_AINSTRUCT_BASE_URL}/mcp",
		"enabled": false,
		"headers": map[string]any{
			"Authorization": "Bearer " + secretFileRef(secretNameAinstruct),
		},
	},
	"context7": {
		"type":    "remote",
		"url":     "https://mcp.context7.com/mcp",
		"enabled": false,
		"headers": map[string]any{
			"CONTEXT7_API_KEY": secretFileRef(secretNameContext7),
		},
	},
}

// isGiteaServiceEnabledIn reports whether the comma-separated service list
// contains "gitea". Wrapping the list in commas avoids matching future service
// names that merely contain the substring.
func isGiteaServiceEnabledIn(servicesEnv string) bool {
	return strings.Contains(","+servicesEnv+",", ",gitea,")
}

func isGiteaServiceEnabled() bool {
	return isGiteaServiceEnabledIn(os.Getenv("KD_SERVICES"))
}

// mcpEnabledStates computes which MCP servers should be enabled based on
// service selection, the auth store, and the user-managed secrets store.
func mcpEnabledStates(servicesEnv string, auth TokenStore, secrets SecretStore) map[string]bool {
	return map[string]bool{
		"playwright": os.Getenv("PLAYWRIGHT_ENABLED") == "1",
		"gitnexus":   os.Getenv("GITNEXUS_ENABLED") == "1",
		"github":     strings.Contains(","+servicesEnv+",", ",gh,"),
		"context7":   secrets.Get(secretNameContext7) != "",
		"ainstruct":  auth.Get(tokenKeyAinstruct) != "",
		"gitea":      isGiteaServiceEnabledIn(servicesEnv) && secrets.Get(secretNameGiteaToken) != "",
	}
}

// userIDForHome reads the persisted user ID from the given home directory.
func userIDForHome(homeDir string) string {
	if homeDir == "" {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(homeDir, ".local/share/kilo-docker/.user-config.json"))
	if err != nil {
		return ""
	}
	var config map[string]string
	if err := json.Unmarshal(data, &config); err != nil {
		return ""
	}
	return config["userID"]
}

// applyMCPEnabledFromEnv auto-detects the user home and applies MCP enabled
// states.
func applyMCPEnabledFromEnv(homeDir string) error {
	utils.Log("[MCP Config] Starting MCP enabled state application\n")

	if homeDir == "" {
		utils.Log("[MCP Config] homeDir not provided, auto-detecting via loadUserConfig()\n")
		homeDir, _, _, _ = loadUserConfig()
		if homeDir != "" {
			utils.Log("[MCP Config] Auto-detected homeDir: %s\n", homeDir)
		}
	}

	userID := userIDForHome(homeDir)
	if userID == "" {
		_, _, _, userID = loadUserConfig()
	}
	return applyMCPEnabledFromEnvForUser(homeDir, userID)
}

// applyMCPEnabledFromEnvForUser updates kilo.jsonc MCP enabled states by
// reading the auth store and the user-managed secrets store. It does NOT read
// secret values from environment variables.
//
// This function reads stores directly to determine which MCP servers should be
// enabled, ensuring consistent behavior whether called during startup or
// manually.
func applyMCPEnabledFromEnvForUser(homeDir, userID string) error {
	// Determine enabled states for env-var-controlled servers
	servicesEnv := os.Getenv("KD_SERVICES")

	var authStore TokenStore
	var secretStore SecretStore

	if homeDir != "" {
		if userID != "" {
			var loadErr error
			authStore, loadErr = loadTokenStore(homeDir, userID)
			if loadErr != nil {
				if !os.IsNotExist(loadErr) {
					return fmt.Errorf("cannot read auth store: %w", loadErr)
				}
				authStore = TokenStore{}
			} else {
				utils.Log("[MCP Config] Loaded auth store\n")
			}

			secretStore, loadErr = loadSecretStore(homeDir, userID)
			if loadErr != nil {
				if !os.IsNotExist(loadErr) {
					return fmt.Errorf("cannot read secrets store: %w", loadErr)
				}
				secretStore = newSecretStore()
			} else {
				utils.Log("[MCP Config] Loaded secrets store\n")
			}
		} else {
			utils.Log("[MCP Config] No userID available to decrypt secrets\n")
		}
	} else {
		utils.Log("[MCP Config] No homeDir available to load secrets\n")
	}

	enabled := mcpEnabledStates(servicesEnv, authStore, secretStore)

	if isGiteaServiceEnabledIn(servicesEnv) && !enabled["gitea"] {
		utils.LogWarn("[MCP Config] Gitea enabled but no token configured; run kilo-entrypoint secrets setup mcp\n")
	}

	utils.Log("[MCP Config] Environment check - PLAYWRIGHT_ENABLED=%v, GITNEXUS_ENABLED=%v\n",
		enabled["playwright"], enabled["gitnexus"])
	utils.Log("[MCP Config] Determined enabled states - playwright=%v, gitnexus=%v, context7=%v, ainstruct=%v, gitea=%v\n",
		enabled["playwright"], enabled["gitnexus"], enabled["context7"], enabled["ainstruct"], enabled["gitea"])

	// Check if we have homeDir for config update
	if homeDir == "" {
		utils.LogWarn("[MCP Config] No homeDir available, cannot update MCP config\n")
		return nil
	}

	configPath := filepath.Join(homeDir, ".config", "kilo", "kilo.jsonc")
	utils.Log("[MCP Config] Target config file: %s\n", configPath)

	// Ensure MCP server entries exist before toggling enabled state.
	// kilo.jsonc persists across container restarts/recreations — existing
	// users may be missing entries for servers added after their config
	// was created, or may have removed entries manually.
	for name, entryDef := range mcpServerDefaults {
		if enabled[name] {
			if err := ensureMCPEntry(configPath, name, entryDef); err != nil {
				utils.LogWarn("[MCP Config] Failed to ensure %s MCP entry: %v\n", name, err)
			}
		}
	}

	if err := migrateContext7Header(configPath); err != nil {
		utils.LogWarn("[MCP Config] Failed to migrate context7 header: %v\n", err)
	}

	if err := updateMCPEnabledStates(configPath, enabled); err != nil {
		utils.LogWarn("[MCP Config] Failed to update %s: %v\n", configPath, err)
		return err
	}

	utils.Log("[MCP Config] Successfully applied MCP enabled states\n")
	return nil
}

// updateMCPEnabledStates rewrites opencode.json with updated MCP enabled states.
// It preserves all other configuration fields (url, headers, type, etc).
// Servers are enabled/disabled based on the enabled map passed in.
func updateMCPEnabledStates(configPath string, enabled map[string]bool) error {
	utils.Log("[MCP Config] Reading config file: %s\n", configPath)

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			utils.LogWarn("[MCP Config] Config file does not exist: %s\n", configPath)
			return nil
		}
		utils.LogError("[MCP Config] Failed to read config file: %v\n", err)
		return err
	}
	data = stripJSONCTrailingCommas(stripJSONCComments(data))
	utils.Log("[MCP Config] Config file read successfully (%d bytes)\n", len(data))

	var config map[string]any
	if err := json.Unmarshal(data, &config); err != nil {
		utils.LogError("[MCP Config] Failed to parse JSON: %v\n", err)
		return err
	}
	utils.Log("[MCP Config] JSON parsed successfully\n")

	mcpRaw, ok := config["mcp"]
	if !ok {
		utils.LogWarn("[MCP Config] No 'mcp' section found in config, nothing to update\n")
		return nil
	}
	mcp, ok := mcpRaw.(map[string]any)
	if !ok {
		utils.LogError("[MCP Config] 'mcp' section is not an object\n")
		return nil
	}
	utils.Log("[MCP Config] Found MCP section with %d server(s)\n", len(mcp))

	needsUpdate := false
	for key, entryRaw := range mcp {
		entry, ok := entryRaw.(map[string]any)
		if !ok {
			continue
		}
		if val, known := enabled[key]; known {
			if entry["enabled"] != val {
				needsUpdate = true
				utils.Log("[MCP Config] %s: needs update enabled=%v -> %v\n", key, entry["enabled"], val)
			}
		}
	}

	if !needsUpdate {
		utils.Log("[MCP Config] All MCP enabled states already match, skipping config write\n")
		return nil
	}

	for key, entryRaw := range mcp {
		entry, ok := entryRaw.(map[string]any)
		if !ok {
			utils.LogWarn("[MCP Config] Skipping invalid MCP entry for '%s' (not an object)\n", key)
			continue
		}

		if val, known := enabled[key]; known {
			entry["enabled"] = val
		}

		mcp[key] = entry
	}

	out, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		utils.LogError("[MCP Config] Failed to marshal JSON: %v\n", err)
		return err
	}

	utils.Log("[MCP Config] Writing config atomically: %s\n", configPath)
	if err := utils.WriteFileAtomic(configPath, out, 0o600); err != nil {
		utils.LogError("[MCP Config] Failed to write config: %v\n", err)
		return err
	}

	utils.Log("[MCP Config] Successfully updated MCP enabled states\n")
	return nil
}

// ensureMCPEntry adds entryDef to config["mcp"][name] if it doesn't already exist.
// Writes back to configPath only when a change was made.
// Uses the same temp-file+rename atomic write pattern as updateMCPEnabledStates.
func ensureMCPEntry(configPath, name string, entryDef map[string]any) error {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}
	data = stripJSONCTrailingCommas(stripJSONCComments(data))

	var configObj map[string]any
	if err := json.Unmarshal(data, &configObj); err != nil {
		return err
	}

	mcpRaw, ok := configObj["mcp"]
	if !ok {
		configObj["mcp"] = map[string]any{}
		mcpRaw = configObj["mcp"]
	}
	mcp, ok := mcpRaw.(map[string]any)
	if !ok {
		return nil
	}

	if _, exists := mcp[name]; exists {
		utils.Log("[MCP Config] MCP entry %q already exists, skipping insert\n", name)
		return nil
	}

	utils.Log("[MCP Config] Inserting missing MCP entry %q\n", name)
	mcp[name] = entryDef
	configObj["mcp"] = mcp

	out, err := json.MarshalIndent(configObj, "", "  ")
	if err != nil {
		return err
	}

	return utils.WriteFileAtomic(configPath, out, 0o600)
}

// migrateContext7Header migrates the old Context7 authorization header format
// ("Authorization: Bearer <key>") to the new format ("CONTEXT7_API_KEY: <key>").
// This is idempotent — no-ops if already correct.
func migrateContext7Header(configPath string) error {
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	data = stripJSONCTrailingCommas(stripJSONCComments(data))

	var config map[string]any
	if err := json.Unmarshal(data, &config); err != nil {
		return err
	}

	mcpRaw, ok := config["mcp"]
	if !ok {
		return nil
	}
	mcp, ok := mcpRaw.(map[string]any)
	if !ok {
		return nil
	}

	ctx7Raw, ok := mcp["context7"]
	if !ok {
		return nil
	}
	ctx7, ok := ctx7Raw.(map[string]any)
	if !ok {
		return nil
	}

	headersRaw, ok := ctx7["headers"]
	if !ok {
		return nil
	}
	headers, ok := headersRaw.(map[string]any)
	if !ok {
		return nil
	}

	authVal, hasAuth := headers["Authorization"]
	ctx7Val, hasCtx7Key := headers["CONTEXT7_API_KEY"]

	migrated := false

	// Migrate from old "Authorization: Bearer <key>" format
	if hasAuth && !hasCtx7Key {
		val, _ := authVal.(string)
		headers["CONTEXT7_API_KEY"] = strings.TrimPrefix(val, "Bearer ")
		delete(headers, "Authorization")
		migrated = true
	}

	// Fix already-migrated header that still contains "Bearer " prefix
	if hasCtx7Key {
		if val, ok := ctx7Val.(string); ok && strings.HasPrefix(val, "Bearer ") {
			headers["CONTEXT7_API_KEY"] = strings.TrimPrefix(val, "Bearer ")
			migrated = true
		}
	}

	if migrated {
		utils.Log("[MCP Config] Migrating context7 header: Authorization -> CONTEXT7_API_KEY\n")

		out, err := json.MarshalIndent(config, "", "  ")
		if err != nil {
			return err
		}

		if err := utils.WriteFileAtomic(configPath, out, 0o600); err != nil {
			return err
		}
	}

	return nil
}
