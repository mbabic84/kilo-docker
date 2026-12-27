package main

import (
	"fmt"
	"os"
)

// handleCompletions outputs shell completion scripts.
func handleCompletions(args []string) {
	if len(args) == 0 {
		printCommandHelp("completions")
		return
	}

	switch args[0] {
	case "bash":
		fmt.Print(bashCompletionScript)
	case "zsh":
		fmt.Print(zshCompletionScript)
	case "fish":
		fmt.Print(fishCompletionScript)
	default:
		fmt.Fprintf(os.Stderr, "Unsupported shell: %s (supported: bash, zsh, fish)\n", args[0])
		os.Exit(1)
	}
}

const bashCompletionScript = `_kilo_entrypoint_completions() {
    local cur prev commands sync_subcommands secrets_subcommands
    COMPREPLY=()
    cur="${COMP_WORDS[COMP_CWORD]}"
    prev="${COMP_WORDS[COMP_CWORD-1]}"
    commands="update-config backup restore mcp-config secrets sync zellij-attach help completions"
    sync_subcommands="ls rm pull push"
    secrets_subcommands="list set unset setup migrate materialize run path"

    # Top-level command completion (kilo-entrypoint <TAB>)
    if [ "${COMP_CWORD}" -eq 1 ]; then
        COMPREPLY=( $(compgen -W "$commands" -- "$cur") )
        return 0
    fi

    case "${COMP_WORDS[1]}" in
        sync)
            if [ "${COMP_CWORD}" -eq 2 ]; then
                COMPREPLY=( $(compgen -W "$sync_subcommands" -- "$cur") )
                return 0
            fi
            case "${COMP_WORDS[2]}" in
                pull|push)
                    COMPREPLY=( $(compgen -W "--delete -D --yes -y" -- "$cur") )
                    return 0
                    ;;
            esac
            ;;
        secrets)
            if [ "${COMP_CWORD}" -eq 2 ]; then
                COMPREPLY=( $(compgen -W "$secrets_subcommands" -- "$cur") )
                return 0
            fi
            if [ "${COMP_CWORD}" -eq 3 ]; then
                case "${COMP_WORDS[2]}" in
                    setup)
                        COMPREPLY=( $(compgen -W "mcp" -- "$cur") )
                        return 0
                        ;;
                    unset|path)
                        local secret_names
                        secret_names=$(kilo-entrypoint secrets --complete 2>/dev/null)
                        COMPREPLY=( $(compgen -W "$secret_names" -- "$cur") )
                        return 0
                        ;;
                esac
            fi
            ;;
        completions)
            if [ "${COMP_CWORD}" -eq 2 ]; then
                COMPREPLY=( $(compgen -W "bash zsh fish" -- "$cur") )
                return 0
            fi
            ;;
    esac
    return 0
}
complete -F _kilo_entrypoint_completions kilo-entrypoint
`

const zshCompletionScript = `#compdef kilo-entrypoint

_kilo_entrypoint() {
    local -a commands
    commands=(
        'update-config:Download config template, merge with existing config'
        'backup:Create tar.gz of KILO_HOME'
        'restore:Extract tar.gz into KILO_HOME'
        'mcp-config:Apply MCP enabled states from encrypted stores'
        'secrets:Manage config secrets and materialize runtime files'
        'sync:Start ainstruct file watcher + REST sync'
        'zellij-attach:Attach to existing zellij session'
        'help:Show help message'
        'completions:Generate shell completion scripts'
    )

    local -a sync_subcommands
    sync_subcommands=(
        'ls:List sync files with status'
        'rm:Remove a specific sync file'
        'pull:Pull remote documents into local sync files'
        'push:Push local sync files to remote documents'
    )

    local -a secrets_subcommands
    secrets_subcommands=(
        'list:List secrets'
        'set:Prompt for a value and save a secret'
        'unset:Remove a secret'
        'setup:Guided MCP setup'
        'migrate:Import legacy stores and rewrite config'
        'materialize:Write runtime secret files'
        'run:Run a command with selected secrets'
        'path:Print the materialized file path'
    )

    _arguments -C \
        '1:command:->command' \
        '*::arg:->args'

    case $state in
        command)
            _describe 'command' commands
            ;;
        args)
            case ${words[1]} in
                sync)
                    if (( ${#words[@]} == 2 )); then
                        _describe 'subcommand' sync_subcommands
                    elif [[ ${words[2]} == (pull|push) ]]; then
                        _values 'option' '--delete[Delete targets absent from source]' '-D[Delete targets absent from source]' '--yes[Skip deletion confirmation]' '-y[Skip deletion confirmation]'
                    fi
                    ;;
                secrets)
                    if (( ${#words[@]} == 2 )); then
                        _describe 'subcommand' secrets_subcommands
                    elif (( ${#words[@]} == 3 )); then
                        case ${words[2]} in
                            setup)
                                _values 'setup target' mcp
                                ;;
                            unset|path)
                                local -a secret_names
                                secret_names=(${(f)"$(kilo-entrypoint secrets --complete 2>/dev/null)"})
                                _describe 'secret' secret_names
                                ;;
                        esac
                    fi
                    ;;
                completions)
                    _values 'shell' bash zsh fish
                    ;;
            esac
            ;;
    esac
}

_kilo_entrypoint "$@"
`

const fishCompletionScript = `# Completions for kilo-entrypoint
complete -c kilo-entrypoint -f

# Top-level subcommands
complete -c kilo-entrypoint -n '__fish_use_subcommand' -a update-config -d 'Download config template, merge'
complete -c kilo-entrypoint -n '__fish_use_subcommand' -a backup -d 'Create tar.gz of KILO_HOME'
complete -c kilo-entrypoint -n '__fish_use_subcommand' -a restore -d 'Extract tar.gz into KILO_HOME'
complete -c kilo-entrypoint -n '__fish_use_subcommand' -a mcp-config -d 'Apply MCP enabled states'
complete -c kilo-entrypoint -n '__fish_use_subcommand' -a secrets -d 'Manage config secrets'
complete -c kilo-entrypoint -n '__fish_use_subcommand' -a sync -d 'Start ainstruct file watcher + REST sync'
complete -c kilo-entrypoint -n '__fish_use_subcommand' -a zellij-attach -d 'Attach to existing zellij session'
complete -c kilo-entrypoint -n '__fish_use_subcommand' -a help -d 'Show help'
complete -c kilo-entrypoint -n '__fish_use_subcommand' -a completions -d 'Generate completions'

# Sync sub-subcommands
complete -c kilo-entrypoint -n '__fish_seen_subcommand_from sync' -a ls -d 'List sync files with status'
complete -c kilo-entrypoint -n '__fish_seen_subcommand_from sync' -a rm -d 'Remove a specific sync file'
complete -c kilo-entrypoint -n '__fish_seen_subcommand_from sync' -a pull -d 'Pull remote documents into local sync files'
complete -c kilo-entrypoint -n '__fish_seen_subcommand_from sync' -a push -d 'Push local sync files to remote documents'

# Sync pull/push options
complete -c kilo-entrypoint -n '__fish_seen_subcommand_from sync; and __fish_seen_subcommand_from pull push' -l delete -s D -d 'Delete targets absent from source'
complete -c kilo-entrypoint -n '__fish_seen_subcommand_from sync; and __fish_seen_subcommand_from pull push' -l yes -s y -d 'Skip deletion confirmation'

# Secrets sub-subcommands
complete -c kilo-entrypoint -n '__fish_seen_subcommand_from secrets' -a list -d 'List secrets'
complete -c kilo-entrypoint -n '__fish_seen_subcommand_from secrets' -a set -d 'Save a secret'
complete -c kilo-entrypoint -n '__fish_seen_subcommand_from secrets' -a unset -d 'Remove a secret'
complete -c kilo-entrypoint -n '__fish_seen_subcommand_from secrets' -a setup -d 'Guided MCP setup'
complete -c kilo-entrypoint -n '__fish_seen_subcommand_from secrets' -a migrate -d 'Import legacy stores'
complete -c kilo-entrypoint -n '__fish_seen_subcommand_from secrets' -a materialize -d 'Write runtime secret files'
complete -c kilo-entrypoint -n '__fish_seen_subcommand_from secrets' -a run -d 'Run a command with selected secrets'
complete -c kilo-entrypoint -n '__fish_seen_subcommand_from secrets' -a path -d 'Print the materialized file path'

# Secrets setup target
complete -c kilo-entrypoint -n '__fish_seen_subcommand_from secrets; and __fish_seen_subcommand_from setup' -a mcp -d 'Context7 and Gitea setup'

# Secret names for subcommands that take an existing name
complete -c kilo-entrypoint -n '__fish_seen_subcommand_from secrets; and __fish_seen_subcommand_from unset path' -a '(kilo-entrypoint secrets --complete 2>/dev/null)'

# Completions subcommand
complete -c kilo-entrypoint -n '__fish_seen_subcommand_from completions' -a 'bash zsh fish'
`
