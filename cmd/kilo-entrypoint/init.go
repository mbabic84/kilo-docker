package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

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

// initProgressPath is where container init appends simplified progress lines.
// Init runs detached as PID 1, so it cannot write to the user's terminal;
// zellij-attach streams this file while waiting for init to finish.
var initProgressPath = "/tmp/.kilo-init-progress"

// initProgress records a simplified user-facing progress line in the log file
// and in the progress file streamed by zellij-attach.
var initProgress = func(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	utils.Log("[kilo-docker] %s\n", msg)

	f, err := os.OpenFile(initProgressPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	_, _ = fmt.Fprintf(f, "[kilo-docker] %s\n", msg)
}

// userProgress reports simplified install/update progress directly to the
// user's terminal. User-scoped installs run inside the attached process, so
// stderr is visible (unlike container init, which uses initProgress).
func userProgress(format string, args ...interface{}) {
	utils.Log("[kilo-docker] "+format+"\n", append(args, utils.WithOutput())...)
}

// updateAction describes what a version check decided for a tool.
type updateAction int

const (
	updateNone updateAction = iota
	updateInstall
	updateUpdate
)

// actionWords returns the verbs used in user-facing install/update progress.
func actionWords(action updateAction) (verb, past, failure string) {
	if action == updateUpdate {
		return "Updating", "updated", "Failed to update"
	}
	return "Installing", "installed", "Failed to install"
}

// installServices reads KD_SERVICES env var and runs install commands for each enabled service.
//
// For services that define InstallVersionCheck and InstallLatestVersion, the installed binary
// version is compared against the latest release and the install command runs when a newer
// version is available. For services without those fields, the marker file is used as a
// coarse-grained skip: the install runs only when KD_SERVICES differs from the stored value.
func installServices() error {
	servicesEnv := os.Getenv("KD_SERVICES")
	if servicesEnv == "" {
		return nil
	}

	// Reset the progress file so zellij-attach only streams this run's lines.
	if err := os.WriteFile(initProgressPath, nil, 0o600); err != nil {
		utils.LogWarn("[init] failed to reset init progress file: %v\n", err)
	}
	initProgress("Checking installed tools...")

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
		if len(svc.Install) == 0 {
			continue
		}

		action := updateInstall
		if len(svc.InstallUpdates) > 0 || (svc.InstallVersionCheck != "" && svc.InstallLatestVersion != "") {
			action = shouldRunSystemInstall(svc)
			if action == updateNone {
				continue
			}
		} else if markerMatches {
			utils.Log("[init] Skipping %s: already installed\n", svc.Name)
			continue
		}

		displayName := svc.DisplayNameOrName()
		verb, past, failure := actionWords(action)
		initProgress("%s %s...", verb, displayName)

		svcFailed := false
		var lastErr error
		for i, installCmd := range svc.Install {
			if installCmd == "" {
				continue
			}
			if err := runInstallCmd(installCmd); err != nil {
				utils.LogWarn("[init] Installing %s (command %d/%d): error: %v\n", svc.Name, i+1, len(svc.Install), err)
				svcFailed = true
				lastErr = err
				installFailed = true
			} else {
				utils.Log("[init] Installing %s: ok\n", svc.Name)
			}
		}

		if svcFailed {
			initProgress("%s %s: %v", failure, displayName, lastErr)
		} else {
			initProgress("%s %s.", displayName, past)
		}
	}

	// Only record the marker when every install succeeded. Otherwise a failed
	// download (e.g. a transient network/API-limit error) would be treated as
	// "already installed" on the next container start and never retried.
	if installFailed {
		utils.LogWarn("[init] Some services failed to install; leaving marker unset so the next start retries\n")
		initProgress("Some services failed to install.")
		return fmt.Errorf("one or more services failed to install")
	}

	if err := os.WriteFile(servicesMarkerPath, []byte(servicesEnv+"\n"), 0o600); err != nil {
		utils.LogWarn("[init] failed to write services marker: %v\n", err)
	}

	initProgress("Service setup complete.")
	return nil
}

// shouldRunSystemInstall returns the action the service's version checks
// decided. Container init runs detached from the user's terminal, so updates
// cannot be prompted for; they are applied automatically and reported through
// initProgress.
func shouldRunSystemInstall(svc *services.Service) updateAction {
	runCheck := func(cmd string) string { return runVersionCheck(cmd, "/root") }
	autoApprove := func(string) bool { return true }
	if len(svc.InstallUpdates) > 0 {
		return evaluateUpdateChecks(svc.InstallUpdates, runCheck, autoApprove)
	}
	return checkUpdate(services.UpdateCheck{
		Name:    svc.Name,
		Current: svc.InstallVersionCheck,
		Latest:  svc.InstallLatestVersion,
	}, runCheck, autoApprove)
}

// checkUpdate evaluates one independently versioned tool and reports what
// action is needed. It logs the per-tool outcome and, when a newer release is
// available, asks the prompt function for consent.
func checkUpdate(check services.UpdateCheck, runCheck func(string) string, prompt func(string) bool) updateAction {
	currentVer := runCheck(check.Current)
	latestVer := runCheck(check.Latest)

	if currentVer != "" && latestVer != "" {
		if compareVersions(currentVer, latestVer) >= 0 {
			utils.Log("[init] Skipping %s: already at latest version (%s)\n", check.Name, currentVer)
			return updateNone
		}
		utils.Log("[init] Updating %s: %s -> %s\n", check.Name, currentVer, latestVer)
		if prompt(fmt.Sprintf("Update %s: %s -> %s?", check.Name, currentVer, latestVer)) {
			return updateUpdate
		}
		utils.Log("[init] Skipping %s update\n", check.Name)
		return updateNone
	}

	if currentVer == "" && latestVer != "" {
		utils.Log("[init] Installing %s (latest: %s)\n", check.Name, latestVer)
	} else {
		utils.Log("[init] Installing %s\n", check.Name)
	}
	return updateInstall
}

// evaluateUpdateChecks runs each binary's version check and prompts per binary
// when a newer release is available. It reports the action needed for the
// service: installing wins over updating when any binary is missing, and
// updateNone means every checked binary is current. The caller runs the
// service's install commands once, so accepting any update refreshes every
// bundled binary.
func evaluateUpdateChecks(checks []services.UpdateCheck, runCheck func(string) string, prompt func(string) bool) updateAction {
	action := updateNone
	for _, check := range checks {
		switch checkUpdate(check, runCheck, prompt) {
		case updateInstall:
			action = updateInstall
		case updateUpdate:
			if action == updateNone {
				action = updateUpdate
			}
		}
	}
	return action
}

// runVersionCheck executes a command and returns its trimmed output. The
// version-check commands define their own curl timeouts.
var runVersionCheck = func(cmd string, homeDir string) string {
	if cmd == "" {
		return ""
	}
	c := exec.Command("sh", "-c", cmd)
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

		installCmds := selectUserInstallCommands(svc, func(cmd string) string {
			return runVersionCheck(cmd, homeDir)
		}, promptYesNo)

		for _, item := range installCmds {
			if item.Command == "" {
				continue
			}

			verb, past, failure := actionWords(item.Action)
			userProgress("%s %s...", verb, item.Label)

			c := exec.Command("sh", "-c", item.Command)
			c.Env = append(os.Environ(), "HOME="+homeDir)
			c.Stdout = os.Stderr
			c.Stderr = os.Stderr
			if err := c.Run(); err != nil {
				utils.LogWarn("[init] Installing %s: error: %v\n", item.Label, err)
				userProgress("%s %s: %v", failure, item.Label, err)
			} else {
				utils.Log("[init] Installing %s: ok\n", item.Label)
				userProgress("%s %s.", item.Label, past)
			}
		}
	}
	return nil
}

// userInstallCommand pairs a UserInstall command with the tool name it
// installs and the action the version check decided on, so callers can report
// simplified progress to the user.
type userInstallCommand struct {
	Command string
	Label   string
	Action  updateAction
}

// selectUserInstallCommands returns the subset of a service's UserInstall
// commands that should run. A service with a single user tool uses the legacy
// VersionCheck/LatestVersion pair to decide whether every command runs. When
// UserInstallUpdates is set and aligned one-to-one with UserInstall, each
// command runs only if its tool needs installing or updating, so declining one
// tool's update does not refresh the others. If the counts differ the checks
// cannot be mapped to individual commands, so every command runs as a batch
// when any tool needs attention.
func selectUserInstallCommands(svc *services.Service, runCheck func(string) string, prompt func(string) bool) []userInstallCommand {
	displayName := svc.DisplayNameOrName()

	if len(svc.UserInstallUpdates) == 0 {
		action := checkUpdate(services.UpdateCheck{
			Name:    displayName,
			Current: svc.VersionCheck,
			Latest:  svc.LatestVersion,
		}, runCheck, prompt)
		return labeledUserCommands(svc.UserInstall, displayName, action)
	}

	if len(svc.UserInstallUpdates) != len(svc.UserInstall) {
		action := evaluateUpdateChecks(svc.UserInstallUpdates, runCheck, prompt)
		return labeledUserCommands(svc.UserInstall, displayName, action)
	}

	var cmds []userInstallCommand
	for i, check := range svc.UserInstallUpdates {
		if svc.UserInstall[i] == "" {
			continue
		}
		action := checkUpdate(check, runCheck, prompt)
		if action == updateNone {
			continue
		}
		cmds = append(cmds, userInstallCommand{
			Command: svc.UserInstall[i],
			Label:   check.Name,
			Action:  action,
		})
	}
	return cmds
}

// labeledUserCommands pairs each command with the same label and action, or
// returns nil when no install or update is needed.
func labeledUserCommands(commands []string, label string, action updateAction) []userInstallCommand {
	if action == updateNone {
		return nil
	}

	var cmds []userInstallCommand
	for _, cmd := range commands {
		if cmd == "" {
			continue
		}
		cmds = append(cmds, userInstallCommand{Command: cmd, Label: label, Action: action})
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
