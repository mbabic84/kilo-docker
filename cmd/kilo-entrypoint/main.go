// kilo-entrypoint is the container entrypoint binary for the kilo-docker image.
//
// When invoked with no arguments (or as the default ENTRYPOINT), it performs
// container initialization: user/group setup, tool downloads, SSH known_hosts,
// config directory creation, privilege drop, and MCP server toggling.
//
// When invoked with a subcommand, it delegates to the appropriate handler:
//
//	update-config   Download config template, merge with existing config
//	backup          Create tar.gz of KILO_HOME
//	restore         Extract tar.gz into KILO_HOME with ownership fix
//	mcp-config      Apply MCP enabled states from encrypted stores
//	secrets         Manage config secrets and materialize runtime files
//	sync            Start ainstruct file watcher + REST sync
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"github.com/mbabic84/kilo-docker/pkg/utils"
)

// subcommands lists the internal subcommands handled by kilo-entrypoint.
// Any argument NOT in this map is passed through to exec.LookPath for
// direct binary execution (e.g. "kilo", "sh", "bash").
var subcommands = map[string]bool{
	"update-config": true,
	"backup":        true,
	"restore":       true,
	"mcp-config":    true,
	"secrets":       true,
	"sync":          true,
	"zellij-attach": true,
	"completions":   true,
	"help":          true,
}

// entrypointArgs captures the result of parsing kilo-entrypoint command-line
// arguments, mirroring the custom parser used by kilo-docker.
type entrypointArgs struct {
	help    bool
	command string
	args    []string
}

// parseEntrypointArgs parses raw command-line arguments. It detects -h/--help,
// treats the first non-flag argument as the command, and collects the rest as
// command arguments. This mirrors kilo-docker's custom flag parsing.
func parseEntrypointArgs(rawArgs []string) entrypointArgs {
	var parsed entrypointArgs
	for i := 0; i < len(rawArgs); i++ {
		arg := rawArgs[i]
		if arg == "-h" || arg == "--help" {
			parsed.help = true
			continue
		}
		if parsed.command == "" && strings.HasPrefix(arg, "-") {
			// Skip unknown leading flags, matching Go's flag.Parse behavior.
			continue
		}
		if parsed.command == "" {
			parsed.command = arg
		} else {
			parsed.args = append(parsed.args, arg)
		}
	}
	return parsed
}

// resolveCommand checks if name is a known internal subcommand.
// If not, it resolves the name to an executable binary via LookPath.
// Returns (binaryPath, true) for pass-through commands, ("", false) for
// internal subcommands.
func resolveCommand(name string) (string, bool) {
	if subcommands[name] {
		return "", false
	}
	binary, err := exec.LookPath(name)
	if err != nil {
		return "", true // unknown, but still a pass-through (will error in main)
	}
	return binary, true
}

func printHelp() {
	const w = 40

	var cmdLines []string
	cmdLines = append(cmdLines, fmt.Sprintf("  %-*s %s", w-2, "help", "Show this help message"))
	cmdLines = append(cmdLines, fmt.Sprintf("  %-*s %s", w-2, "update-config", "Download config template, merge with existing config"))
	cmdLines = append(cmdLines, fmt.Sprintf("  %-*s %s", w-2, "backup [path]", "Create tar.gz of KILO_HOME (default: /tmp/backup.tar.gz)"))
	cmdLines = append(cmdLines, fmt.Sprintf("  %-*s %s", w-2, "restore [path]", "Extract tar.gz into KILO_HOME with ownership fix"))
	cmdLines = append(cmdLines, fmt.Sprintf("  %-*s %s", w-2, "mcp-config", "Apply MCP enabled states from encrypted stores"))
	cmdLines = append(cmdLines, fmt.Sprintf("  %-*s %s", w-2, "secrets", "Manage config secrets and materialize runtime files"))
	cmdLines = append(cmdLines, fmt.Sprintf("  %-*s %s", w-2, "sync", "Start ainstruct file watcher + REST sync"))
	cmdLines = append(cmdLines, fmt.Sprintf("  %-*s %s", w-2, "sync ls", "List sync files with status (local/remote)"))
	cmdLines = append(cmdLines, fmt.Sprintf("  %-*s %s", w-2, "sync rm <file>", "Remove a specific sync file (local and remote)"))
	cmdLines = append(cmdLines, fmt.Sprintf("  %-*s %s", w-2, "sync pull", "Pull remote documents into local sync files"))
	cmdLines = append(cmdLines, fmt.Sprintf("  %-*s %s", w-2, "sync push", "Push local sync files to remote documents"))
	cmdLines = append(cmdLines, fmt.Sprintf("  %-*s %s", w-2, "zellij-attach", "Attach to existing zellij session"))
	cmdLines = append(cmdLines, fmt.Sprintf("  %-*s %s", w-2, "completions <shell>", "Generate shell completion scripts"))

	var exLines []string
	exLines = append(exLines, fmt.Sprintf("  %-*s %s", w-2, "kilo-entrypoint zellij-attach", "# attach to existing zellij session"))
	exLines = append(exLines, fmt.Sprintf("  %-*s %s", w-2, "kilo-entrypoint sync", "# start ainstruct file watcher"))
	exLines = append(exLines, fmt.Sprintf("  %-*s %s", w-2, "kilo-entrypoint sync pull", "# pull remote files into local config"))
	exLines = append(exLines, fmt.Sprintf("  %-*s %s", w-2, "kilo-entrypoint sync push", "# push local files to remote"))
	exLines = append(exLines, fmt.Sprintf("  %-*s %s", w-2, "kilo-entrypoint backup", "# create backup in /tmp/backup.tar.gz"))
	exLines = append(exLines, fmt.Sprintf("  %-*s %s", w-2, "kilo-entrypoint help backup", "# see backup help"))
	exLines = append(exLines, fmt.Sprintf("  %-*s %s", w-2, "kilo-entrypoint sync -h", "# see sync help"))

	help := strings.Join([]string{
		"kilo-entrypoint - Container entrypoint for kilo-docker",
		"",
		"Usage: kilo-entrypoint [subcommand]",
		"",
		"With no arguments, runs container initialization.",
		"",
		"Subcommands:",
		strings.Join(cmdLines, "\n"),
		"",
		"Secrets Subcommands:",
		fmt.Sprintf("  %-*s %s", w-2, "secrets list", "List secrets (names + masked values)"),
		fmt.Sprintf("  %-*s %s", w-2, "secrets set <name>", "Prompt for a value and save a secret"),
		fmt.Sprintf("  %-*s %s", w-2, "secrets unset <name>", "Remove a secret"),
		fmt.Sprintf("  %-*s %s", w-2, "secrets setup mcp", "Guided Context7 and Gitea setup"),
		fmt.Sprintf("  %-*s %s", w-2, "secrets migrate", "Import legacy stores and rewrite config"),
		fmt.Sprintf("  %-*s %s", w-2, "secrets run --env T=S -- <cmd>", "Run a command with selected secrets"),
		fmt.Sprintf("  %-*s %s", w-2, "secrets path <name>", "Print the materialized file path"),
		"",
		"Examples:",
		strings.Join(exLines, "\n"),
		"",
		"Any other argument is passed through to exec.LookPath for",
		"direct binary execution (e.g. \"kilo\", \"sh\", \"bash\").",
		"",
		"Use 'kilo-entrypoint <command> -h' for more details about a command.",
	}, "\n")

	fmt.Fprintf(os.Stderr, "%s\n", help)
}

func printCommandHelp(command string) {
	var help string
	switch command {
	case "update-config":
		help = `Usage: kilo-entrypoint update-config

Download the latest config template and merge it with the existing
config in KILO_HOME.

Options:
  -h, --help            Show this help message

Examples:
  kilo-entrypoint update-config
  kilo-entrypoint update-config -h
`
	case "backup":
		help = `Usage: kilo-entrypoint backup [path]

Create a tar.gz archive of KILO_HOME.

Arguments:
  [path]                Destination archive path (default: /tmp/backup.tar.gz)

Options:
  -h, --help            Show this help message

Examples:
  kilo-entrypoint backup                    # create /tmp/backup.tar.gz
  kilo-entrypoint backup /tmp/my-backup.tar.gz
  kilo-entrypoint backup -h                 # show this help
`
	case "restore":
		help = `Usage: kilo-entrypoint restore [path]

Extract a tar.gz archive into KILO_HOME with ownership fix.

Arguments:
  [path]                Source archive path (default: /tmp/backup.tar.gz)

Options:
  -h, --help            Show this help message

Examples:
  kilo-entrypoint restore                   # restore /tmp/backup.tar.gz
  kilo-entrypoint restore /tmp/my-backup.tar.gz
  kilo-entrypoint restore -h                # show this help
`
	case "mcp-config":
		help = `Usage: kilo-entrypoint mcp-config

Apply MCP enabled states from encrypted storage.

This reads the auth store and the user-managed secrets store, then
updates the local MCP configuration accordingly.

Options:
  -h, --help            Show this help message

Examples:
  kilo-entrypoint mcp-config
  kilo-entrypoint mcp-config -h
`
	case "secrets":
		help = `Usage: kilo-entrypoint secrets <command>

Manage config secrets and materialize the files Kilo reads through
{file:/run/kilo/secrets/...} references.

Commands:
  list                  List secrets (names + masked values)
  set <name>            Prompt for a value and save a secret
  unset <name>          Remove a secret
  setup mcp             Guided Context7 and Gitea setup
  migrate               Import legacy stores and rewrite config
  materialize           Write runtime secret files (internal)
  run --env T=S -- cmd  Run a command with selected secrets in its env
  path <name>           Print the materialized file path

Options:
  -h, --help            Show this help message

Examples:
  kilo-entrypoint secrets list
  kilo-entrypoint secrets setup mcp
  kilo-entrypoint secrets set OPENROUTER_API_KEY
  kilo-entrypoint secrets -h
`
	case "secrets setup":
		help = `Usage: kilo-entrypoint secrets setup mcp

Guided setup for MCP credentials.

Prompts for the Context7 API key and, when the gitea service
(--gitea) is enabled, the Gitea host, access token, and TLS
verification setting. Values are stored in the encrypted secrets
store and written to /run/kilo/secrets for kilo.jsonc.

Examples:
  kilo-entrypoint secrets setup mcp
  kilo-entrypoint secrets setup -h
`
	case "secrets run":
		help = `Usage: kilo-entrypoint secrets run --env TARGET=SECRET [--env ...] -- <command>

Run a command with selected secrets exposed as environment variables.
Values are never printed. Use this for one-time tool logins such as
the tea CLI.

Examples:
  kilo-entrypoint secrets run \
    --env GITEA_SERVER_URL=gitea-host \
    --env GITEA_SERVER_TOKEN=gitea-token \
    -- tea login add
  kilo-entrypoint secrets run -h
`
	case "sync":
		help = `Usage: kilo-entrypoint sync [command]

Start ainstruct file watcher and REST sync, or manage sync files.

Commands:
  (no command)          Start the file watcher and sync loop
  pull [flags]          Pull remote documents into local sync files
  push [flags]          Push local sync files to remote documents
  ls                    List sync files with status
  rm <file>             Remove a specific sync file (local and remote)

Options:
  -h, --help            Show this help message

Use 'kilo-entrypoint sync <command> -h' for subcommand help.

Examples:
  kilo-entrypoint sync                      # start watcher
  kilo-entrypoint sync pull                 # pull remote files
  kilo-entrypoint sync push                 # push local files
  kilo-entrypoint sync ls                   # list sync files
  kilo-entrypoint sync -h                   # show this help
`
	case "sync ls":
		help = `Usage: kilo-entrypoint sync ls

List sync files with status, including local-only and remote-only files.

Options:
  -h, --help            Show this help message

Examples:
  kilo-entrypoint sync ls
  kilo-entrypoint sync ls -h
`
	case "sync rm":
		help = `Usage: kilo-entrypoint sync rm <file>

Remove a specific sync file, both locally and remotely.

Arguments:
  <file>                Path of the sync file to remove

Options:
  -h, --help            Show this help message

Examples:
  kilo-entrypoint sync rm ./docs/readme.md
  kilo-entrypoint sync rm -h                # show this help
`
	case "sync pull":
		help = `Usage: kilo-entrypoint sync pull [--delete|-D] [--yes|-y]

Pull remote documents from the Ainstruct collection into local sync files.

Options:
  -D, --delete          Delete local sync files absent from the remote collection
  -y, --yes             Skip confirmation when deleting files
  -h, --help            Show this help message

Examples:
  kilo-entrypoint sync pull                 # pull remote files, keep local-only files
  kilo-entrypoint sync pull --delete        # also delete local-only files (prompts)
  kilo-entrypoint sync pull -D -y           # same, without confirmation
  kilo-entrypoint sync pull -h              # show this help
`
	case "sync push":
		help = `Usage: kilo-entrypoint sync push [--delete|-D] [--yes|-y]

Push local sync files to the Ainstruct collection.

Options:
  -D, --delete          Delete remote documents absent from local sync files
  -y, --yes             Skip confirmation when deleting documents
  -h, --help            Show this help message

Examples:
  kilo-entrypoint sync push                 # push local files, keep remote-only documents
  kilo-entrypoint sync push --delete        # also delete remote-only documents (prompts)
  kilo-entrypoint sync push -D -y           # same, without confirmation
  kilo-entrypoint sync push -h              # show this help
`
	case "zellij-attach":
		help = `Usage: kilo-entrypoint zellij-attach

Attach to the existing zellij session inside the container.

This is the normal entrypoint used by kilo-docker when reconnecting
to a running container.

Options:
  -h, --help            Show this help message

Examples:
  kilo-entrypoint zellij-attach
  kilo-entrypoint zellij-attach -h
`
	case "completions":
		help = `Usage: kilo-entrypoint completions <shell>

Generate shell completion scripts for kilo-entrypoint.

Arguments:
  <shell>             Target shell: bash, zsh, or fish

Examples:
  kilo-entrypoint completions bash
  kilo-entrypoint completions zsh
  kilo-entrypoint completions fish
`
	case "help":
		help = `Usage: kilo-entrypoint help [command]

Show help for kilo-entrypoint commands.

Arguments:
  [command]             Optional command to get help for

Examples:
  kilo-entrypoint help
  kilo-entrypoint help backup
  kilo-entrypoint help sync ls
`
	default:
		help = fmt.Sprintf("Unknown command: %s\nRun 'kilo-entrypoint help' for usage.\n", command)
	}
	fmt.Fprintf(os.Stderr, "%s\n", help)
}

func main() {
	parsed := parseEntrypointArgs(os.Args[1:])

	// Set HOME to the user's home directory before any log calls so that
	// getLogFile() resolves the log path under the correct user home
	// instead of /root (the container's default HOME).
	if homeDir, _, _, _ := loadUserConfig(); homeDir != "" {
		_ = os.Setenv("HOME", homeDir)
	}

	utils.Log("[main] Entrypoint started, os.Args=%v\n", os.Args)

	// Handle -h/--help flag, mirroring kilo-docker.
	if parsed.help {
		if parsed.command != "" {
			printCommandHelp(commandWithSubcommand(parsed.command, parsed.args))
		} else {
			printHelp()
		}
		return
	}

	// Handle help [command] syntax, mirroring kilo-docker.
	if parsed.command == "help" {
		if len(parsed.args) > 0 {
			printCommandHelp(commandWithSubcommand(parsed.args[0], parsed.args[1:]))
		} else {
			printHelp()
		}
		return
	}

	hasSubcommand := parsed.command != ""
	alreadyInitialized := func() bool {
		_, err := os.Stat("/tmp/.kilo-initialized")
		return err == nil
	}

	if !hasSubcommand {
		if alreadyInitialized() {
			utils.Log("[main] Container already initialized, sleeping for exec\n")
			if err := syscall.Exec("/bin/sleep", []string{"sleep", "infinity"}, os.Environ()); err != nil {
				utils.LogError("[main] sleep exec failed: %v\n", err, utils.WithOutput())
				os.Exit(1)
			}
			return
		}
		if err := runInit(); err != nil {
			utils.LogError("[main] init error: %v\n", err, utils.WithOutput())
			os.Exit(1)
		}
		return
	}

	name := parsed.command
	binary, passthrough := resolveCommand(name)
	if passthrough {
		if binary == "" {
			utils.LogError("[main] unknown subcommand or command: %s\n", name, utils.WithOutput())
			os.Exit(1)
		}
		remaining := append([]string{name}, parsed.args...)
		if err := syscall.Exec(binary, remaining, os.Environ()); err != nil {
			utils.LogError("[main] exec %s: %v\n", name, err, utils.WithOutput())
			os.Exit(1)
		}
		return
	}

	switch name {
	case "update-config":
		if err := runUpdateConfig(); err != nil {
			utils.LogError("[main] update-config error: %v\n", err, utils.WithOutput())
			os.Exit(1)
		}
	case "backup":
		outputPath := "/tmp/backup.tar.gz"
		if len(parsed.args) > 0 {
			outputPath = parsed.args[0]
		}
		if err := runBackup(outputPath); err != nil {
			utils.LogError("[main] backup error: %v\n", err, utils.WithOutput())
			os.Exit(1)
		}
	case "restore":
		archivePath := "/tmp/backup.tar.gz"
		if len(parsed.args) > 0 {
			archivePath = parsed.args[0]
		}
		if err := runRestore(archivePath); err != nil {
			utils.LogError("[main] restore error: %v\n", err, utils.WithOutput())
			os.Exit(1)
		}
	case "mcp-config":
		if err := applyMCPEnabledFromEnv(""); err != nil {
			utils.LogError("[main] mcp-config error: %v\n", err, utils.WithOutput())
			os.Exit(1)
		}
	case "sync":
		if len(parsed.args) < 1 {
			runSyncMode()
			return
		}
		switch parsed.args[0] {
		case "ls":
			s := NewSyncer()
			humanReadable := len(parsed.args) > 1 && parsed.args[1] == "-h"
			if err := s.listSyncFiles(humanReadable); err != nil {
				utils.LogError("[main] sync ls error: %v\n", err, utils.WithOutput())
				os.Exit(1)
			}
		case "rm":
			if len(parsed.args) < 2 {
				utils.LogError("[main] sync rm requires a file argument\n", utils.WithOutput())
				os.Exit(1)
			}
			s := NewSyncer()
			if err := s.removeSyncFile(parsed.args[1]); err != nil {
				utils.LogError("[main] sync rm error: %v\n", err, utils.WithOutput())
				os.Exit(1)
			}
		case "pull", "push":
			flags, err := parseManualSyncFlags(parsed.args[1:])
			if err != nil {
				utils.LogError("[main] sync %s: %v\n", parsed.args[0], err, utils.WithOutput())
				os.Exit(1)
			}
			s := NewSyncer()
			if parsed.args[0] == "pull" {
				err = s.pullManual(flags.deleteExtras, flags.yes, os.Stdin, os.Stdout)
			} else {
				err = s.pushManual(flags.deleteExtras, flags.yes, os.Stdin, os.Stdout)
			}
			if err != nil {
				utils.LogError("[main] sync %s error: %v\n", parsed.args[0], err, utils.WithOutput())
				os.Exit(1)
			}
		default:
			utils.LogError("[main] unknown sync subcommand: %s\n", parsed.args[0], utils.WithOutput())
			os.Exit(1)
		}
	case "zellij-attach":
		if err := runZellijAttach(); err != nil {
			if errors.Is(err, errLoginCancelled) {
				utils.LogWarn("[kilo-docker] login cancelled\n", utils.WithOutput())
				removeOwnedInitMarker()
				os.Exit(130)
			}
			utils.LogError("[main] zellij-attach error: %v\n", err, utils.WithOutput())
			os.Exit(1)
		}
	case "secrets":
		if err := runSecretsCommand(parsed.args); err != nil {
			utils.LogError("[main] secrets error: %v\n", err, utils.WithOutput())
			os.Exit(1)
		}
	case "completions":
		handleCompletions(parsed.args)
	}
}

// commandWithSubcommand builds a help command key from a command and its args.
// It mirrors the nested-command handling in kilo-docker: commands that accept
// nested subcommands (sync, secrets) return "<command> <subcommand>" when the
// first argument is a valid nested subcommand.
func commandWithSubcommand(command string, args []string) string {
	if len(args) == 0 {
		return command
	}
	switch command {
	case "sync":
		if args[0] == "ls" || args[0] == "rm" || args[0] == "pull" || args[0] == "push" {
			return command + " " + args[0]
		}
	case "secrets":
		if args[0] == "setup" || args[0] == "run" {
			return command + " " + args[0]
		}
	}
	return command
}
