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
	if svc.Flag != "--docker" {
		t.Errorf("expected flag '--docker', got %q", svc.Flag)
	}
}

func TestGetServiceUnknown(t *testing.T) {
	svc := getService("nonexistent")
	if svc != nil {
		t.Errorf("expected nil for unknown service, got %+v", svc)
	}
}

func TestIsServiceEnabled(t *testing.T) {
	cfg := config{
		enabledServices: []string{"docker", "gh"},
	}

	if !isServiceEnabled(cfg, "docker") {
		t.Error("expected docker to be enabled")
	}
	if !isServiceEnabled(cfg, "gh") {
		t.Error("expected gh to be enabled")
	}
	if isServiceEnabled(cfg, "nonexistent") {
		t.Error("expected nonexistent to not be enabled")
	}
}

func TestIsServiceEnabledEmpty(t *testing.T) {
	cfg := config{}

	if isServiceEnabled(cfg, "docker") {
		t.Error("expected docker to not be enabled when no services")
	}
}

func TestBuiltInServicesCount(t *testing.T) {
	if len(services.BuiltInServices) != 10 {
		t.Errorf("expected 10 built-in services, got %d", len(services.BuiltInServices))
	}
}

func TestDockerServiceHasRequiredFields(t *testing.T) {
	svc := mustGetService(t, "docker")

	if svc.Name != "docker" {
		t.Errorf("expected Name 'docker', got %q", svc.Name)
	}
	if svc.Flag != "--docker" {
		t.Errorf("expected Flag '--docker', got %q", svc.Flag)
	}
	if len(svc.Install) == 0 {
		t.Error("expected Install to have commands")
	}
	if svc.Volumes == nil {
		t.Error("expected Volumes to be set")
	}
	if svc.RequiresSocket == "" {
		t.Error("expected RequiresSocket to be set for docker")
	}
	if _, ok := svc.EnvVars["DOCKER_ENABLED"]; !ok {
		t.Error("expected DOCKER_ENABLED in EnvVars")
	}
}

func TestGhServiceHasRequiredFields(t *testing.T) {
	svc := mustGetService(t, "gh")

	if svc.Name != "gh" {
		t.Errorf("expected Name 'gh', got %q", svc.Name)
	}
	if svc.Flag != "--gh" {
		t.Errorf("expected Flag '--gh', got %q", svc.Flag)
	}
	if len(svc.Install) == 0 {
		t.Error("expected Install to have commands")
	}
	if svc.RequiresSocket != "" {
		t.Errorf("expected RequiresSocket to be empty for gh, got %q", svc.RequiresSocket)
	}
}

func TestGoServiceHasRequiredFields(t *testing.T) {
	svc := mustGetService(t, "go")

	if svc.Name != "go" {
		t.Errorf("expected Name 'go', got %q", svc.Name)
	}
	if svc.Flag != "--go" {
		t.Errorf("expected Flag '--go', got %q", svc.Flag)
	}
	if len(svc.Install) != 5 {
		t.Errorf("expected 5 Install commands for go, got %d", len(svc.Install))
	}
	if svc.RequiresSocket != "" {
		t.Errorf("expected RequiresSocket to be empty for go, got %q", svc.RequiresSocket)
	}
}

func TestNvmServiceHasRequiredFields(t *testing.T) {
	svc := mustGetService(t, "nvm")

	if svc.Name != "nvm" {
		t.Errorf("expected Name 'nvm', got %q", svc.Name)
	}
	if svc.Flag != "--nvm" {
		t.Errorf("expected Flag '--nvm', got %q", svc.Flag)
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

func TestBuildServiceHasRequiredFields(t *testing.T) {
	svc := mustGetService(t, "build")

	if svc.Name != "build" {
		t.Errorf("expected Name 'build', got %q", svc.Name)
	}
	if svc.Flag != "--build" {
		t.Errorf("expected Flag '--build', got %q", svc.Flag)
	}
	if len(svc.Install) != 1 {
		t.Errorf("expected 1 Install command for build, got %d", len(svc.Install))
	}
	if svc.RequiresSocket != "" {
		t.Errorf("expected RequiresSocket to be empty for build, got %q", svc.RequiresSocket)
	}
	if _, ok := svc.EnvVars["BUILD_ENABLED"]; !ok {
		t.Error("expected BUILD_ENABLED in EnvVars")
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

func TestGitNexusServiceHasRequiredFields(t *testing.T) {
	svc := mustGetService(t, "gitnexus")

	if svc.Name != "gitnexus" {
		t.Errorf("expected Name 'gitnexus', got %q", svc.Name)
	}
	if svc.Flag != "--gitnexus" {
		t.Errorf("expected Flag '--gitnexus', got %q", svc.Flag)
	}
	if len(svc.Install) != 0 {
		t.Errorf("expected 0 Install commands for gitnexus, got %d", len(svc.Install))
	}
	if len(svc.UserInstall) != 1 {
		t.Errorf("expected 1 UserInstall command for gitnexus, got %d", len(svc.UserInstall))
	}
	if svc.RequiresSocket != "" {
		t.Errorf("expected RequiresSocket to be empty for gitnexus, got %q", svc.RequiresSocket)
	}
	if _, ok := svc.EnvVars["GITNEXUS_ENABLED"]; !ok {
		t.Error("expected GITNEXUS_ENABLED in EnvVars")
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
	if _, ok := svc.EnvVars["DIAGNOSTICS_ENABLED"]; !ok {
		t.Error("expected DIAGNOSTICS_ENABLED in EnvVars")
	}
}

func TestGiteaServiceHasRequiredFields(t *testing.T) {
	svc := mustGetService(t, "gitea")

	if svc.Name != "gitea" {
		t.Errorf("expected Name 'gitea', got %q", svc.Name)
	}
	if svc.Flag != "--gitea" {
		t.Errorf("expected Flag '--gitea', got %q", svc.Flag)
	}
	if len(svc.Install) != 2 {
		t.Errorf("expected 2 Install commands for gitea (tea + gitea-mcp), got %d", len(svc.Install))
	}
	if len(svc.UserInstall) != 0 {
		t.Errorf("expected 0 UserInstall commands for gitea, got %d", len(svc.UserInstall))
	}
	if len(svc.InstallUpdates) != 2 {
		t.Fatalf("expected 2 InstallUpdates for gitea, got %d", len(svc.InstallUpdates))
	}
	if svc.InstallUpdates[0].Name != "tea" {
		t.Errorf("expected first update check to be tea, got %q", svc.InstallUpdates[0].Name)
	}
	if svc.InstallUpdates[1].Name != "gitea-mcp" {
		t.Errorf("expected second update check to be gitea-mcp, got %q", svc.InstallUpdates[1].Name)
	}
	for _, check := range svc.InstallUpdates {
		if check.Current == "" || check.Latest == "" {
			t.Errorf("update check %q must define Current and Latest", check.Name)
		}
		if !strings.Contains(check.Latest, "--max-time") {
			t.Errorf("update check %q must bound its latest-version request", check.Name)
		}
	}
	for _, cmd := range svc.Install {
		if !strings.Contains(cmd, "--max-time") {
			t.Errorf("gitea install command must bound its network requests: %s", cmd)
		}
	}
	if svc.InstallVersionCheck != "" || svc.InstallLatestVersion != "" {
		t.Error("gitea must use InstallUpdates instead of the legacy version-check pair")
	}
	if svc.RequiresSocket != "" {
		t.Errorf("expected RequiresSocket to be empty for gitea, got %q", svc.RequiresSocket)
	}
	if len(svc.EnvVars) != 0 {
		t.Errorf("expected no EnvVars for gitea, got %v", svc.EnvVars)
	}
}
