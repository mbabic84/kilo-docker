package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mbabic84/kilo-docker/pkg/services"
)

// stubInstallCmd replaces the real command runner and version checks with
// no-ops for tests, preventing actual package downloads and network calls.
// Returns a cleanup function that restores the originals.
func stubInstallCmd() func() {
	origInstall := runInstallCmd
	origVersion := runVersionCheck
	runInstallCmd = func(cmd string) error { return nil }
	runVersionCheck = func(cmd string, homeDir string) string { return "" }
	return func() {
		runInstallCmd = origInstall
		runVersionCheck = origVersion
	}
}

// stubVersionCheck replaces the version-check runner with a no-op for tests.
func stubVersionCheck() func() {
	orig := runVersionCheck
	runVersionCheck = func(cmd string, homeDir string) string { return "" }
	return func() { runVersionCheck = orig }
}

func TestExpandHome(t *testing.T) {
	tests := []struct {
		path     string
		home     string
		expected string
	}{
		{"~/.config/file", "/home/user", "/home/user/.config/file"},
		{"~/file", "/home/user", "/home/user/file"},
		{"/absolute/path", "/home/user", "/absolute/path"},
		{"", "/home/user", ""},
		{"no-tilde", "/home/user", "no-tilde"},
	}

	for _, tt := range tests {
		result := expandHome(tt.path, tt.home)
		if result != tt.expected {
			t.Errorf("expandHome(%q, %q) = %q, want %q", tt.path, tt.home, result, tt.expected)
		}
	}
}

func TestInstallServicesNoEnvVar(t *testing.T) {
	_ = os.Unsetenv("KD_SERVICES")
	err := installServices()
	if err != nil {
		t.Errorf("installServices() error = %v", err)
	}
}

func TestInstallServicesUnknownService(t *testing.T) {
	defer stubInstallCmd()()

	tmpDir := t.TempDir()
	orig := servicesMarkerPath
	servicesMarkerPath = filepath.Join(tmpDir, ".kilo-services-installed")
	defer func() { servicesMarkerPath = orig }()

	_ = os.Setenv("KD_SERVICES", "nonexistent")
	defer func() { _ = os.Unsetenv("KD_SERVICES") }()

	err := installServices()
	if err != nil {
		t.Errorf("installServices() error = %v", err)
	}
}

func TestInstallServicesDockerService(t *testing.T) {
	defer stubInstallCmd()()

	tmpDir := t.TempDir()
	orig := servicesMarkerPath
	servicesMarkerPath = filepath.Join(tmpDir, ".kilo-services-installed")
	defer func() { servicesMarkerPath = orig }()

	_ = os.Setenv("KD_SERVICES", "docker")
	defer func() { _ = os.Unsetenv("KD_SERVICES") }()

	err := installServices()
	if err != nil {
		t.Errorf("installServices() error = %v", err)
	}
}

func TestInstallServicesMultipleServices(t *testing.T) {
	defer stubInstallCmd()()

	tmpDir := t.TempDir()
	orig := servicesMarkerPath
	servicesMarkerPath = filepath.Join(tmpDir, ".kilo-services-installed")
	defer func() { servicesMarkerPath = orig }()

	_ = os.Setenv("KD_SERVICES", "docker,gh")
	defer func() { _ = os.Unsetenv("KD_SERVICES") }()

	err := installServices()
	if err != nil {
		t.Errorf("installServices() error = %v", err)
	}
}

func TestInstallServicesMarkerSkipsReinstall(t *testing.T) {
	defer stubInstallCmd()()

	tmpDir := t.TempDir()
	orig := servicesMarkerPath
	servicesMarkerPath = filepath.Join(tmpDir, ".kilo-services-installed")
	defer func() { servicesMarkerPath = orig }()

	_ = os.Setenv("KD_SERVICES", "gh")
	defer func() { _ = os.Unsetenv("KD_SERVICES") }()

	// First call should install and write marker.
	if err := installServices(); err != nil {
		t.Fatalf("first installServices() error = %v", err)
	}

	data, err := os.ReadFile(servicesMarkerPath)
	if err != nil {
		t.Fatalf("marker file not created: %v", err)
	}
	if strings.TrimSpace(string(data)) != "gh" {
		t.Errorf("marker content = %q, want %q", strings.TrimSpace(string(data)), "gh")
	}

	// Second call should detect the marker and skip installation.
	if err := installServices(); err != nil {
		t.Fatalf("second installServices() error = %v", err)
	}
}

func TestInstallServicesChangedServicesReinstalls(t *testing.T) {
	defer stubInstallCmd()()

	tmpDir := t.TempDir()
	orig := servicesMarkerPath
	servicesMarkerPath = filepath.Join(tmpDir, ".kilo-services-installed")
	defer func() { servicesMarkerPath = orig }()

	// Install with "gh".
	_ = os.Setenv("KD_SERVICES", "gh")
	if err := installServices(); err != nil {
		t.Fatalf("first installServices() error = %v", err)
	}

	// Change to "gh,node" — should reinstall.
	_ = os.Setenv("KD_SERVICES", "gh,node")
	defer func() { _ = os.Unsetenv("KD_SERVICES") }()

	if err := installServices(); err != nil {
		t.Fatalf("second installServices() error = %v", err)
	}

	data, err := os.ReadFile(servicesMarkerPath)
	if err != nil {
		t.Fatalf("marker file not readable: %v", err)
	}
	if strings.TrimSpace(string(data)) != "gh,node" {
		t.Errorf("marker content = %q, want %q", strings.TrimSpace(string(data)), "gh,node")
	}
}

func TestInstallServicesFailedInstallNotRecorded(t *testing.T) {
	defer stubVersionCheck()()

	orig := runInstallCmd
	runInstallCmd = func(cmd string) error { return fmt.Errorf("simulated failure") }
	defer func() { runInstallCmd = orig }()

	tmpDir := t.TempDir()
	origMarker := servicesMarkerPath
	servicesMarkerPath = filepath.Join(tmpDir, ".kilo-services-installed")
	defer func() { servicesMarkerPath = origMarker }()

	_ = os.Setenv("KD_SERVICES", "docker")
	defer func() { _ = os.Unsetenv("KD_SERVICES") }()

	if err := installServices(); err == nil {
		t.Error("expected an error when an install command fails")
	}
	if _, err := os.Stat(servicesMarkerPath); !os.IsNotExist(err) {
		t.Error("marker must not be written when an install fails (so the next start retries)")
	}
}

func TestCopyServiceConfigsNoEnvVar(t *testing.T) {
	_ = os.Unsetenv("KD_SERVICES")
	err := copyServiceConfigs("/home/test")
	if err != nil {
		t.Errorf("copyServiceConfigs() error = %v", err)
	}
}

func TestCopyServiceConfigsUnknownService(t *testing.T) {
	_ = os.Setenv("KD_SERVICES", "nonexistent")
	defer func() { _ = os.Unsetenv("KD_SERVICES") }()

	err := copyServiceConfigs("/home/test")
	if err != nil {
		t.Errorf("copyServiceConfigs() error = %v", err)
	}
}

func TestCopyServiceConfigsSkipsExisting(t *testing.T) {
	tmpDir := t.TempDir()
	homeDir := filepath.Join(tmpDir, "user")
	if err := os.MkdirAll(homeDir, 0755); err != nil {
		t.Fatal(err)
	}

	configDir := filepath.Join(homeDir, ".config", "gh")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		t.Fatal(err)
	}

	srcFile := filepath.Join(configDir, "config.yml")
	if err := os.WriteFile(srcFile, []byte("source config"), 0644); err != nil {
		t.Fatal(err)
	}

	dstFile := filepath.Join(configDir, "config.yml")
	if err := os.WriteFile(dstFile, []byte("existing config"), 0644); err != nil {
		t.Fatal(err)
	}

	_ = os.Setenv("KD_SERVICES", "gh")
	defer func() { _ = os.Unsetenv("KD_SERVICES") }()

	err := copyServiceConfigs(homeDir)
	if err != nil {
		t.Errorf("copyServiceConfigs() error = %v", err)
	}

	data, _ := os.ReadFile(dstFile)
	if string(data) != "existing config" {
		t.Error("expected existing config to be preserved")
	}
}

func TestEvaluateUpdateChecks(t *testing.T) {
	checks := []services.UpdateCheck{
		{Name: "tea", Current: "cur-tea", Latest: "lat-tea"},
		{Name: "gitea-mcp", Current: "cur-mcp", Latest: "lat-mcp"},
	}

	tests := []struct {
		name        string
		versions    map[string]string
		accept      func(string) bool
		want        bool
		wantPrompts int
	}{
		{
			name: "both current",
			versions: map[string]string{
				"cur-tea": "0.16.0", "lat-tea": "0.16.0",
				"cur-mcp": "1.11.0", "lat-mcp": "1.11.0",
			},
			want: false,
		},
		{
			name: "one outdated accepted",
			versions: map[string]string{
				"cur-tea": "0.15.0", "lat-tea": "0.16.0",
				"cur-mcp": "1.11.0", "lat-mcp": "1.11.0",
			},
			accept:      func(string) bool { return true },
			want:        true,
			wantPrompts: 1,
		},
		{
			name: "one outdated declined",
			versions: map[string]string{
				"cur-tea": "0.15.0", "lat-tea": "0.16.0",
				"cur-mcp": "1.11.0", "lat-mcp": "1.11.0",
			},
			accept:      func(string) bool { return false },
			want:        false,
			wantPrompts: 1,
		},
		{
			name: "both outdated, second accepted",
			versions: map[string]string{
				"cur-tea": "0.15.0", "lat-tea": "0.16.0",
				"cur-mcp": "1.10.0", "lat-mcp": "1.11.0",
			},
			accept:      func(question string) bool { return strings.Contains(question, "gitea-mcp") },
			want:        true,
			wantPrompts: 2,
		},
		{
			name: "both outdated, all declined",
			versions: map[string]string{
				"cur-tea": "0.15.0", "lat-tea": "0.16.0",
				"cur-mcp": "1.10.0", "lat-mcp": "1.11.0",
			},
			accept:      func(string) bool { return false },
			want:        false,
			wantPrompts: 2,
		},
		{
			name: "missing binary falls back to install without prompting",
			versions: map[string]string{
				"cur-tea": "", "lat-tea": "0.16.0",
				"cur-mcp": "1.11.0", "lat-mcp": "1.11.0",
			},
			accept: func(string) bool { return false },
			want:   true,
		},
		{
			name: "failed latest lookup falls back to install without prompting",
			versions: map[string]string{
				"cur-tea": "0.16.0", "lat-tea": "",
				"cur-mcp": "1.11.0", "lat-mcp": "1.11.0",
			},
			accept: func(string) bool { return false },
			want:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			prompts := 0
			run := func(cmd string) string {
				return tc.versions[cmd]
			}
			accept := tc.accept
			if accept == nil {
				accept = func(string) bool {
					t.Fatal("prompt must not be shown when no update is available")
					return false
				}
			}
			got := evaluateUpdateChecks(checks, run, func(question string) bool {
				prompts++
				return accept(question)
			})
			if got != tc.want {
				t.Errorf("evaluateUpdateChecks() = %v, want %v", got, tc.want)
			}
			if prompts != tc.wantPrompts {
				t.Errorf("prompts = %d, want %d", prompts, tc.wantPrompts)
			}
		})
	}
}

func TestSelectUserInstallCommandsSkipsUpToDateTools(t *testing.T) {
	svc := &services.Service{
		Name:        "test",
		UserInstall: []string{"install-tool"},
		UserInstallUpdates: []services.UpdateCheck{
			{Name: "tool", Current: "cur", Latest: "lat"},
		},
	}

	run := func(cmd string) string {
		if cmd == "cur" || cmd == "lat" {
			return "1.2.3"
		}
		return ""
	}

	if got := selectUserInstallCommands(svc, run, func(string) bool { return true }); len(got) != 0 {
		t.Errorf("expected up-to-date UserInstallUpdates to skip installation, got %v", got)
	}
}

func TestSelectUserInstallCommandsInstallsMissingTool(t *testing.T) {
	svc := &services.Service{
		Name:        "test",
		UserInstall: []string{"install-tool"},
		UserInstallUpdates: []services.UpdateCheck{
			{Name: "tool", Current: "cur", Latest: "lat"},
		},
	}

	run := func(cmd string) string {
		if cmd == "lat" {
			return "1.2.3"
		}
		return ""
	}

	got := selectUserInstallCommands(svc, run, func(string) bool {
		t.Fatal("prompt must not be shown when a tool is missing")
		return false
	})
	if len(got) != 1 || got[0] != "install-tool" {
		t.Errorf("expected a missing UserInstallUpdates tool to trigger installation, got %v", got)
	}
}

func TestSelectUserInstallCommandsHonorsPerToolConsent(t *testing.T) {
	svc := &services.Service{
		Name:        "test",
		UserInstall: []string{"install-a", "install-b"},
		UserInstallUpdates: []services.UpdateCheck{
			{Name: "tool-a", Current: "cur-a", Latest: "lat-a"},
			{Name: "tool-b", Current: "cur-b", Latest: "lat-b"},
		},
	}

	run := func(cmd string) string {
		switch cmd {
		case "cur-a", "cur-b":
			return "1.0.0"
		case "lat-a", "lat-b":
			return "2.0.0"
		default:
			return ""
		}
	}

	prompt := func(question string) bool { return strings.Contains(question, "tool-a") }

	got := selectUserInstallCommands(svc, run, prompt)
	if len(got) != 1 || got[0] != "install-a" {
		t.Errorf("expected only the accepted tool's command to run, got %v", got)
	}
}

func TestParseYesNoAnswerDefaultsToYes(t *testing.T) {
	tests := []struct {
		answer string
		want   bool
	}{
		{"", true},
		{"   ", true},
		{"y", true},
		{"Y", true},
		{"yes", true},
		{"YES", true},
		{"n", false},
		{"no", false},
		{"anything", false},
	}

	for _, tc := range tests {
		if got := parseYesNoAnswer(tc.answer); got != tc.want {
			t.Errorf("parseYesNoAnswer(%q) = %v, want %v", tc.answer, got, tc.want)
		}
	}
}

func TestCompareVersions(t *testing.T) {
	tests := []struct {
		v1, v2 string
		want   int
	}{
		{"1.2.3", "1.2.3", 0},
		{"1.2.3", "1.2.4", -1},
		{"1.2.4", "1.2.3", 1},
		{"1.9.0", "1.10.0", -1},
		{"29.10.1", "29.10.1", 0},
		{"0.41.0", "0.41.0", 0},
		{"24.16.0", "26.14.0", -1},
	}
	for _, tc := range tests {
		if got := compareVersions(tc.v1, tc.v2); got != tc.want {
			t.Errorf("compareVersions(%q, %q) = %d, want %d", tc.v1, tc.v2, got, tc.want)
		}
	}
}

func TestVersionCheckBudgetExhausted(t *testing.T) {
	origDeadline := versionCheckDeadline
	versionCheckDeadline = time.Now().Add(-time.Second)
	defer func() { versionCheckDeadline = origDeadline }()

	if versionCheckRemaining() > 0 {
		t.Fatal("expected an exhausted version-check budget")
	}
	if got := runVersionCheck("echo hello", t.TempDir()); got != "" {
		t.Errorf("runVersionCheck with an exhausted budget = %q, want empty", got)
	}
}
