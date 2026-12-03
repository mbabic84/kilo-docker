package main

import (
	"strings"
	"testing"

	"github.com/mbabic84/kilo-docker/pkg/services"
)

func mustGetService(t *testing.T, name string) *services.Service {
	t.Helper()
	svc := getService(name)
	if svc == nil {
		t.Fatalf("service %q not found", name)
	}
	return svc
}

func TestGetServiceDocker(t *testing.T) {
	svc := mustGetService(t, "docker")
	if svc.Name != "docker" {
		t.Errorf("expected name 'docker', got %q", svc.Name)
	}
}

func TestGetServiceUnknown(t *testing.T) {
	svc := getService("nonexistent")
	if svc != nil {
		t.Errorf("expected nil for unknown service, got %+v", svc)
	}
}

func TestBuiltInServicesCount(t *testing.T) {
	if len(services.BuiltInServices) != 10 {
		t.Errorf("expected 10 built-in services, got %d", len(services.BuiltInServices))
	}
}

func TestGhServiceHasInstallCommands(t *testing.T) {
	svc := mustGetService(t, "gh")

	if len(svc.Install) == 0 {
		t.Error("expected Install to have commands")
	}
}

func TestGhServiceHasSystemVersionCheck(t *testing.T) {
	svc := mustGetService(t, "gh")

	if svc.InstallVersionCheck == "" {
		t.Error("expected InstallVersionCheck to be set for gh")
	}
	if svc.InstallLatestVersion == "" {
		t.Error("expected InstallLatestVersion to be set for gh")
	}
}

func TestGhServiceDisplayName(t *testing.T) {
	svc := mustGetService(t, "gh")

	if svc.DisplayName != "GitHub CLI + MCP" {
		t.Errorf("expected DisplayName 'GitHub CLI + MCP', got %q", svc.DisplayName)
	}
	if got := svc.DisplayNameOrName(); got != "GitHub CLI + MCP" {
		t.Errorf("expected DisplayNameOrName() 'GitHub CLI + MCP', got %q", got)
	}
}

func TestGhServiceInstallsStackExtension(t *testing.T) {
	svc := mustGetService(t, "gh")

	if len(svc.UserInstall) != 2 {
		t.Fatalf("expected 2 UserInstall commands for gh (gh-mcp + gh-stack), got %d", len(svc.UserInstall))
	}
	if !strings.Contains(svc.UserInstall[1], "github/gh-stack") {
		t.Errorf("expected gh-stack install command, got %q", svc.UserInstall[1])
	}
	if svc.VersionCheck != "" || svc.LatestVersion != "" {
		t.Error("gh must use UserInstallUpdates instead of the legacy version-check pair")
	}

	if len(svc.UserInstallUpdates) != 2 {
		t.Fatalf("expected 2 UserInstallUpdates for gh, got %d", len(svc.UserInstallUpdates))
	}
	if svc.UserInstallUpdates[0].Name != "gh-mcp" {
		t.Errorf("expected first update check to be gh-mcp, got %q", svc.UserInstallUpdates[0].Name)
	}
	if svc.UserInstallUpdates[1].Name != "gh-stack" {
		t.Errorf("expected second update check to be gh-stack, got %q", svc.UserInstallUpdates[1].Name)
	}
	for _, check := range svc.UserInstallUpdates {
		if check.Current == "" || check.Latest == "" {
			t.Errorf("update check %q must define Current and Latest", check.Name)
		}
	}
}

func TestDisplayNameOrNameFallsBackToName(t *testing.T) {
	svc := mustGetService(t, "docker")

	if got := svc.DisplayNameOrName(); got != "docker" {
		t.Errorf("expected DisplayNameOrName() to fall back to Name 'docker', got %q", got)
	}
}

func TestDockerServiceHasInstallCommands(t *testing.T) {
	svc := mustGetService(t, "docker")

	if len(svc.Install) == 0 {
		t.Error("expected Install to have commands")
	}
}

func TestGoServiceHasInstallCommands(t *testing.T) {
	svc := mustGetService(t, "go")

	if len(svc.Install) != 5 {
		t.Errorf("expected 5 Install commands for go, got %d", len(svc.Install))
	}
}

func TestNvmServiceHasRequiredFields(t *testing.T) {
	svc := mustGetService(t, "nvm")

	if svc.Name != "nvm" {
		t.Errorf("expected Name 'nvm', got %q", svc.Name)
	}
	if len(svc.UserInstall) != 1 {
		t.Errorf("expected 1 UserInstall command for nvm, got %d", len(svc.UserInstall))
	}
	if len(svc.Install) != 0 {
		t.Errorf("expected 0 Install commands for nvm, got %d", len(svc.Install))
	}
	if svc.RequiresSocket != "" {
		t.Errorf("expected RequiresSocket to be empty for nvm, got %q", svc.RequiresSocket)
	}
}

func TestRcloneServiceHasRequiredFields(t *testing.T) {
	svc := mustGetService(t, "rclone")

	if svc.Name != "rclone" {
		t.Errorf("expected Name 'rclone', got %q", svc.Name)
	}
	if svc.Flag != "--rclone" {
		t.Errorf("expected Flag '--rclone', got %q", svc.Flag)
	}
	if len(svc.Install) != 1 {
		t.Errorf("expected 1 Install command for rclone, got %d", len(svc.Install))
	}
	if svc.RequiresSocket != "" {
		t.Errorf("expected RequiresSocket to be empty for rclone, got %q", svc.RequiresSocket)
	}
}

func TestDiagnosticsServiceHasRequiredFields(t *testing.T) {
	svc := mustGetService(t, "diagnostics")

	if svc.Name != "diagnostics" {
		t.Errorf("expected Name 'diagnostics', got %q", svc.Name)
	}
	if svc.Flag != "--diagnostics" {
		t.Errorf("expected Flag '--diagnostics', got %q", svc.Flag)
	}
	if len(svc.Install) != 2 {
		t.Errorf("expected 2 Install commands for diagnostics (apt tools + gitleaks), got %d", len(svc.Install))
	}
	if len(svc.UserInstall) != 0 {
		t.Errorf("expected 0 UserInstall commands for diagnostics, got %d", len(svc.UserInstall))
	}
	if svc.RequiresSocket != "" {
		t.Errorf("expected RequiresSocket to be empty for diagnostics, got %q", svc.RequiresSocket)
	}
}

// latestCheckUsesNetwork reports whether a latest-version command makes a
// network request that must be time-bounded.
func latestCheckUsesNetwork(cmd string) bool {
	return strings.Contains(cmd, "curl") || strings.Contains(cmd, "http") || strings.Contains(cmd, "npm ")
}

// assertUpdateCheck verifies a single update check is usable.
func assertUpdateCheck(t *testing.T, check services.UpdateCheck) {
	t.Helper()
	if check.Name == "" {
		t.Error("update check must define a Name")
	}
	if check.Current == "" {
		t.Errorf("update check %q must define Current", check.Name)
	}
	if check.Latest == "" {
		t.Errorf("update check %q must define Latest", check.Name)
	}
	if check.Latest != "" && latestCheckUsesNetwork(check.Latest) &&
		!strings.Contains(check.Latest, "--max-time") && !strings.Contains(check.Latest, "timeout ") {
		t.Errorf("update check %q must bound its latest-version request", check.Name)
	}
}

// TestVersionedServicesDefineUpdateChecks is the regression guard for the
// requirement that every optional service installing a versioned tool offers
// an automatic update. apt/image-managed services (build) are excluded because
// they are refreshed by the base image, not by a per-tool release check.
func TestVersionedServicesDefineUpdateChecks(t *testing.T) {
	for _, name := range []string{
		"docker", "go", "gh", "gitea", "uv", "nvm", "rclone", "gitnexus", "diagnostics",
	} {
		svc := mustGetService(t, name)
		hasCheck := len(svc.InstallUpdates) > 0 ||
			(svc.InstallVersionCheck != "" && svc.InstallLatestVersion != "") ||
			len(svc.UserInstallUpdates) > 0 ||
			(svc.VersionCheck != "" && svc.LatestVersion != "")
		if !hasCheck {
			t.Errorf("service %q does not define any update check", name)
		}
		for _, check := range svc.InstallUpdates {
			assertUpdateCheck(t, check)
		}
		for _, check := range svc.UserInstallUpdates {
			assertUpdateCheck(t, check)
		}
	}
}

func TestServiceUpdateCheckNames(t *testing.T) {
	tests := []struct {
		service string
		user    bool
		want    []string
	}{
		{"docker", false, []string{"docker", "docker-compose", "docker-buildx"}},
		{"go", false, []string{"go", "golangci-lint"}},
		{"gitnexus", true, []string{"nvm", "node", "gitnexus"}},
		{"diagnostics", false, []string{"diagnostics-apt", "gitleaks"}},
	}

	for _, tc := range tests {
		t.Run(tc.service, func(t *testing.T) {
			svc := mustGetService(t, tc.service)
			checks := svc.InstallUpdates
			if tc.user {
				checks = svc.UserInstallUpdates
			}
			got := make([]string, 0, len(checks))
			for _, check := range checks {
				got = append(got, check.Name)
				assertUpdateCheck(t, check)
			}
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Errorf("%s update checks = %v, want %v", tc.service, got, tc.want)
			}
		})
	}
}

func TestRcloneServiceHasVersionCheck(t *testing.T) {
	svc := mustGetService(t, "rclone")

	if svc.InstallVersionCheck == "" || svc.InstallLatestVersion == "" {
		t.Error("rclone must define InstallVersionCheck and InstallLatestVersion")
	}
	if !strings.Contains(svc.InstallLatestVersion, "--max-time") {
		t.Error("rclone InstallLatestVersion must bound its request")
	}
}
