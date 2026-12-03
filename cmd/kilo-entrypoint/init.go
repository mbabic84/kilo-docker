package main

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/mbabic84/kilo-docker/pkg/services"
	"github.com/mbabic84/kilo-docker/pkg/utils"
)

const initReadyMarker = "/tmp/.kilo-init-ready"

// runInit performs container initialization when invoked with no subcommand.
// It runs as root and handles infrastructure setup:
//   - Installs enabled services from KD_SERVICES env var
//   - Sets up service groups for socket access
//
// User creation, home directory, and privilege drop are handled by
// runUserInit() when docker exec calls kilo-entrypoint zellij-attach.
func runInit() error {
	utils.Log("[init] Container initializing\n")
	if os.Getuid() == 0 {
		utils.Log("[init] Running as root (UID=0)\n")
		if err := installServices(); err != nil {
			utils.LogWarn("[init] service installation error: %v\n", err)
		}

		if err := os.WriteFile(initReadyMarker, []byte("1\n"), 0o600); err != nil {
			utils.LogWarn("[init] failed to write init-ready marker: %v\n", err)
		} else {
			utils.Log("[init] Wrote init-ready marker: %s\n", initReadyMarker)
		}
	}

	// Use known absolute path instead of os.Executable() which can fail
	// in containers (especially with --init / tini as PID 1) when /proc/self/exe
	// doesn't resolve correctly.
	binaryPath := "/usr/local/bin/kilo-entrypoint"

	if _, err := os.Stat(binaryPath); err != nil {
		return fmt.Errorf("entrypoint binary not found at %s: %w", binaryPath, err)
	}

	args := os.Args[1:]

	// If no args or only flags (no subcommand), sleep until docker exec attaches
	if len(args) == 0 || (len(args) > 0 && strings.HasPrefix(args[0], "-")) {
		utils.Log("[init] Init complete, waiting for exec\n")
		return syscall.Exec("/bin/sleep", []string{"sleep", "infinity"}, os.Environ())
	}

	return syscall.Exec(binaryPath, args, os.Environ())
}

// servicesMarkerPath is the file used to track which services have been
// installed. It is stored in /tmp (container filesystem, not the persistent
// volume) so that it survives container restarts but is lost on container
// recreation — at which point the ephemeral /usr/local/bin/ binaries are
// also gone and services must be reinstalled.
var servicesMarkerPath = "/tmp/.kilo-services-installed"

// runInstallCmd executes a shell command for service installation.
var runInstallCmd = func(cmd string) error {
	c := exec.Command("sh", "-c", cmd)
	c.Stdout = os.Stderr
	c.Stderr = os.Stderr
	return c.Run()
}

// installServices reads KD_SERVICES env var and runs install commands for each enabled service.
//
// For services that define InstallVersionCheck and InstallLatestVersion, the installed binary
// version is compared against the latest release and the user is prompted to update when a
// newer version is available. For services without those fields, the marker file is used as
// a coarse-grained skip: the install runs only when KD_SERVICES differs from the stored value.
func installServices() error {
	servicesEnv := os.Getenv("KD_SERVICES")
	if servicesEnv == "" {
		return nil
	}

	versionCheckDeadline = time.Now().Add(versionCheckBudget)

	markerMatches := false
	if existing, err := os.ReadFile(servicesMarkerPath); err == nil && strings.TrimSpace(string(existing)) == servicesEnv {
		markerMatches = true
	}

	installFailed := false
	for _, svcName := range strings.Split(servicesEnv, ",") {
		svc := getService(svcName)
		if svc == nil {
			utils.LogError("[init] Service %q not found in builtInServices\n", svcName)
			continue
		}

		if len(svc.InstallUpdates) > 0 || (svc.InstallVersionCheck != "" && svc.InstallLatestVersion != "") {
			if versionCheckRemaining() <= 0 {
				utils.LogWarn("[init] version-check budget exhausted; deferring %s to the next start\n", svc.Name)
				installFailed = true
				continue
			}
			if !shouldRunSystemInstall(svc) {
				continue
			}
		} else if markerMatches {
			utils.Log("[init] Skipping %s: already installed\n", svc.Name)
			continue
		} else {
			utils.Log("[init] Installing system-scoped services: %s\n", svc.Name)
		}

		for _, installCmd := range svc.Install {
			if installCmd == "" {
				continue
			}
			if err := runInstallCmd(installCmd); err != nil {
				utils.LogWarn("[init] Installing %s: error: %v\n", svc.Name, err)
				installFailed = true
			} else {
				utils.Log("[init] Installing %s: ok\n", svc.Name)
			}
		}
	}

	// Only record the marker when every install succeeded. Otherwise a failed
	// download (e.g. a transient network/API-limit error) would be treated as
	// "already installed" on the next container start and never retried.
	if installFailed {
		utils.LogWarn("[init] Some services failed to install; leaving marker unset so the next start retries\n")
		return fmt.Errorf("one or more services failed to install")
	}

	if err := os.WriteFile(servicesMarkerPath, []byte(servicesEnv+"\n"), 0o600); err != nil {
		utils.LogWarn("[init] failed to write services marker: %v\n", err)
	}

	return nil
}

// shouldRunSystemInstall returns true if the service's install command should run based on
// version comparison. It logs the outcome and prompts the user when an update is available.
func shouldRunSystemInstall(svc *services.Service) bool {
	runCheck := func(cmd string) string { return runVersionCheck(cmd, "/root") }
	if len(svc.InstallUpdates) > 0 {
		return evaluateUpdateChecks(svc.InstallUpdates, runCheck, promptYesNo)
	}
	return checkUpdate(services.UpdateCheck{
		Name:    svc.Name,
		Current: svc.InstallVersionCheck,
		Latest:  svc.InstallLatestVersion,
	}, runCheck, promptYesNo)
}

// checkUpdate evaluates one independently versioned tool and reports whether
// its install command should run. It logs the per-tool outcome and, when a
// newer release is available, asks the prompt function for consent.
func checkUpdate(check services.UpdateCheck, runCheck func(string) string, prompt func(string) bool) bool {
	currentVer := runCheck(check.Current)
	latestVer := runCheck(check.Latest)

	if currentVer != "" && latestVer != "" {
		if compareVersions(currentVer, latestVer) >= 0 {
			utils.Log("[init] Skipping %s: already at latest version (%s)\n", check.Name, currentVer)
			return false
		}
		utils.Log("[init] Updating %s: %s -> %s\n", check.Name, currentVer, latestVer)
		if prompt(fmt.Sprintf("Update %s: %s -> %s?", check.Name, currentVer, latestVer)) {
			return true
		}
		utils.Log("[init] Skipping %s update\n", check.Name)
		return false
	}

	if currentVer == "" && latestVer != "" {
		utils.Log("[init] Installing %s (latest: %s)\n", check.Name, latestVer)
	} else {
		utils.Log("[init] Installing %s\n", check.Name)
	}
	return true
}

// evaluateUpdateChecks runs each binary's version check and prompts per binary
// when a newer release is available. It returns true when at least one binary
// should be (re)installed: either the user accepted an update, or a version
// could not be determined (missing binary or failed lookup), in which case
// installing is the safe fallback. The caller runs the service's install
// commands once, so accepting any update refreshes every bundled binary.
func evaluateUpdateChecks(checks []services.UpdateCheck, runCheck func(string) string, prompt func(string) bool) bool {
	installNeeded := false
	for _, check := range checks {
		if checkUpdate(check, runCheck, prompt) {
			installNeeded = true
		}
	}
	return installNeeded
}

// versionCheckBudget caps the total time spent on version checks per init run
// so a slow or blocked network cannot push container start past the init-ready
// timeout (5 minutes).
const versionCheckBudget = 2 * time.Minute

// versionCheckDeadline is the time by which all version checks in the current
// init run must finish. A zero value means no budget has been started.
var versionCheckDeadline time.Time

// versionCheckRemaining returns the time left for version checks.
func versionCheckRemaining() time.Duration {
	if versionCheckDeadline.IsZero() {
		return versionCheckBudget
	}
	return time.Until(versionCheckDeadline)
}

// runVersionCheck executes a command and returns its trimmed output. Each call
// is bounded by the remaining version-check budget so a hung command cannot
// stall container init.
var runVersionCheck = func(cmd string, homeDir string) string {
	if cmd == "" {
		return ""
	}
	remaining := versionCheckRemaining()
	if remaining <= 0 {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), remaining)
	defer cancel()
	c := exec.CommandContext(ctx, "sh", "-c", cmd)
	c.Env = append(os.Environ(), "HOME="+homeDir)
	c.Stderr = nil
	out, err := c.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// compareVersions compares two version strings. Returns:
//
//	-1 if v1 < v2 (v1 is older)
//	 0 if v1 == v2
//	 1 if v1 > v2 (v1 is newer)
func compareVersions(v1, v2 string) int {
	if v1 == v2 {
		return 0
	}
	parts1 := strings.Split(v1, ".")
	parts2 := strings.Split(v2, ".")
	for i := 0; i < max(len(parts1), len(parts2)); i++ {
		p1 := 0
		p2 := 0
		if i < len(parts1) {
			p1, _ = strconv.Atoi(parts1[i])
		}
		if i < len(parts2) {
			p2, _ = strconv.Atoi(parts2[i])
		}
		if p1 < p2 {
			return -1
		}
		if p1 > p2 {
			return 1
		}
	}
	return 0
}

// promptYesNo prompts the user with a question and returns true if they
// answered yes. Empty input defaults to yes (used only for service updates).
func promptYesNo(question string) bool {
	utils.Log("[kilo-docker] %s [Y/n]: ", question, utils.WithOutput())
	var answer string
	_, _ = fmt.Scanln(&answer)
	return parseYesNoAnswer(answer)
}

// parseYesNoAnswer interprets a yes/no answer where an empty answer means yes.
func parseYesNoAnswer(answer string) bool {
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "", "y", "yes":
		return true
	default:
		return false
	}
}

// installUserServices runs UserInstall commands for services that require
// the user's home directory. Called from runUserInit() after user creation
// but before privilege drop, with HOME set to the actual user home.
func installUserServices(homeDir string) error {
	servicesEnv := os.Getenv("KD_SERVICES")
	if servicesEnv == "" {
		return nil
	}

	versionCheckDeadline = time.Now().Add(versionCheckBudget)

	var userServices []string
	for _, svcName := range strings.Split(servicesEnv, ",") {
		svc := getService(svcName)
		if svc == nil || len(svc.UserInstall) == 0 {
			continue
		}
		userServices = append(userServices, svc.Name)
	}

	if len(userServices) > 0 {
		utils.Log("[init] Installing user-scoped services: %s\n", strings.Join(userServices, ", "))
	}

	for _, svcName := range strings.Split(servicesEnv, ",") {
		svc := getService(svcName)
		if svc == nil || len(svc.UserInstall) == 0 {
			continue
		}

		if versionCheckRemaining() <= 0 {
			utils.LogWarn("[init] version-check budget exhausted; deferring %s to the next start\n", svc.DisplayNameOrName())
			continue
		}

		installCmds := selectUserInstallCommands(svc, func(cmd string) string {
			return runVersionCheck(cmd, homeDir)
		}, promptYesNo)
		if len(installCmds) == 0 {
			continue
		}

		displayName := svc.DisplayNameOrName()
		for _, installCmd := range installCmds {
			if installCmd == "" {
				continue
			}

			c := exec.Command("sh", "-c", installCmd)
			c.Env = append(os.Environ(), "HOME="+homeDir)
			c.Stdout = os.Stderr
			c.Stderr = os.Stderr
			if err := c.Run(); err != nil {
				utils.LogWarn("[init] Installing %s: error: %v\n", displayName, err)
			} else {
				utils.Log("[init] Installing %s: ok\n", displayName)
			}
		}
	}
	return nil
}

// selectUserInstallCommands returns the subset of a service's UserInstall
// commands that should run. A service with a single user tool uses the legacy
// VersionCheck/LatestVersion pair to decide whether every command runs. When
// UserInstallUpdates is set and aligned one-to-one with UserInstall, each
// command runs only if its tool needs installing or updating, so declining one
// tool's update does not refresh the others. If the counts differ the checks
// cannot be mapped to individual commands, so every command runs as a batch
// when any tool needs attention.
func selectUserInstallCommands(svc *services.Service, runCheck func(string) string, prompt func(string) bool) []string {
	if len(svc.UserInstallUpdates) == 0 {
		if checkUpdate(services.UpdateCheck{
			Name:    svc.DisplayNameOrName(),
			Current: svc.VersionCheck,
			Latest:  svc.LatestVersion,
		}, runCheck, prompt) {
			return svc.UserInstall
		}
		return nil
	}

	if len(svc.UserInstallUpdates) != len(svc.UserInstall) {
		if evaluateUpdateChecks(svc.UserInstallUpdates, runCheck, prompt) {
			return svc.UserInstall
		}
		return nil
	}

	var cmds []string
	for i, check := range svc.UserInstallUpdates {
		if svc.UserInstall[i] == "" {
			continue
		}
		if checkUpdate(check, runCheck, prompt) {
			cmds = append(cmds, svc.UserInstall[i])
		}
	}
	return cmds
}

// copyServiceConfigs copies configured files from the container filesystem
// to the user's home directory for each enabled service.
func copyServiceConfigs(home string) error {
	servicesEnv := os.Getenv("KD_SERVICES")
	if servicesEnv == "" {
		return nil
	}

	for _, svcName := range strings.Split(servicesEnv, ",") {
		svc := getService(svcName)
		if svc == nil {
			continue
		}
		for _, cfg := range svc.CopyConfigs {
			dst := expandHome(cfg.Dst, home)
			if dst == "" {
				continue
			}
			if _, err := os.Stat(dst); err == nil {
				continue
			}
			if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
				continue
			}
			src, err := os.Open(cfg.Src)
			if err != nil {
				continue
			}
			defer func() { _ = src.Close() }()
			f, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
			if err != nil {
				continue
			}
			defer func() { _ = f.Close() }()
			_, _ = io.Copy(f, src)
		}
	}
	return nil
}

// expandHome replaces "~" in path with the given home directory.
func expandHome(path, home string) string {
	if len(path) >= 2 && path[0] == '~' && path[1] == '/' {
		return filepath.Join(home, path[2:])
	}
	return path
}

// setupKnownHosts runs ssh-keyscan to pre-populate ~/.ssh/known_hosts
// for GitHub, GitLab, and Bitbucket, avoiding interactive host key prompts.
func setupKnownHosts(home string) error {
	sshDir := filepath.Join(home, ".ssh")
	_ = os.MkdirAll(sshDir, 0700)

	knownHosts := filepath.Join(sshDir, "known_hosts")
	f, err := os.OpenFile(knownHosts, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	cmd := exec.Command("ssh-keyscan", "-H", "github.com", "gitlab.com", "bitbucket.com")
	cmd.Stdout = f
	cmd.Stderr = io.Discard
	_ = cmd.Run()
	return nil
}

// chownRecursive changes ownership of path and its contents to uid:gid.
func chownRecursive(path string, uid, gid int) {
	_ = filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}

		info, serr := d.Info()
		if serr != nil {
			return nil
		}
		if stat, ok := info.Sys().(*syscall.Stat_t); ok {
			if int(stat.Uid) == uid && int(stat.Gid) == gid {
				return nil
			}
			_ = os.Chown(p, uid, gid)
		}
		return nil
	})
}
