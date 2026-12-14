# Kilo Docker

Docker environment for [Kilo CLI](https://kilo.ai/docs/code-with-ai/platforms/cli) - enabling portable, zero-install execution on remote hosts.

## Features

- **Non-root user** - Runs as a derived in-container user (`kd-<hash>`) with dynamic `PUID`/`PGID` mapping to match the host user. Identity context is exposed via env vars (`KD_HOST_USER`, `KD_CONTAINER_USER`, `KD_WORKSPACE`, etc.); see `~/.config/kilo/rules/kilo-docker.md` (if installed) for the full mapping.
- **Persistent database** - SQLite database and auth state survive container restarts via named volume
- **Token persistence** - MCP credentials and config secrets are stored encrypted in the volume; the encryption key is generated on the host and never stored in the volume
- **Secret isolation** - Secrets are materialized as files for `kilo.jsonc` instead of being exported into the Kilo process environment
- **One-time sessions** - `--once` flag for ephemeral runs without persistence
- **Browser automation** - `--playwright` flag starts a Playwright MCP sidecar for screenshots, navigation, and web interaction
- **Built-in services** - Extensible service system with `--docker`, `--go`, `--nvm`, and more (see [Services](#services))

## Quick Start

Download the host binary from GitHub Releases:

```bash
# Linux amd64
curl -fsSL -o ~/.local/bin/kilo-docker https://github.com/mbabic84/kilo-docker/releases/latest/download/kilo-docker-linux-amd64
chmod +x ~/.local/bin/kilo-docker

# macOS arm64
curl -fsSL -o ~/.local/bin/kilo-docker https://github.com/mbabic84/kilo-docker/releases/latest/download/kilo-docker-darwin-arm64
chmod +x ~/.local/bin/kilo-docker
```

Or use the bootstrap installer:

```bash
curl -fsSL https://raw.githubusercontent.com/mbabic84/kilo-docker/main/scripts/install.sh | sh
```

Then run from any directory:

```bash
kilo-docker
```

## Commands

| Command | Description |
|---------|-------------|
| `sessions [name\|index]` | List sessions or attach to one by name or index |
| `sessions stop <name\|index>` | Stop a running session, freeing its ports |
| `sessions stop --legacy` | Stop all sessions using legacy volumes |
| `sessions stop --needs-update` | Stop all sessions needing an image update |
| `sessions cleanup [-y] [name\|index]` | Remove a session (interactive if no name given) |
| `sessions cleanup -y -a` | Remove all exited sessions |
| `sessions cleanup --legacy [-y]` | Remove all sessions using legacy volumes |
| `sessions cleanup --needs-update [-y]` | Remove all sessions needing an image update |
| `sessions recreate <name\|index> [flags]` | Recreate a session, optionally overriding its configuration (preserves volume) |
| `networks` | List available Docker networks |
| `playwright` | Recreate the Playwright MCP sidecar container |
| `profile save <name> <flags>` | Save current flags as a profile (flags passed after name) |
| `profile list` | List all saved profiles (default marked with `*`) |
| `profile show <name>` | Display full profile JSON |
| `profile edit <name>` | Open profile in $EDITOR |
| `profile delete <name>` | Remove a profile |
| `profile import <file>` | Load a profile from a JSON file |
| `profile export <name>` | Print profile JSON to stdout |
| `profile set-default <name>` | Set a profile as the default |
| `profile unset-default` | Remove the default profile |
| `profile show-default` | Print the current default profile name |
| `backup [-f] [--legacy-volume]` | Create backup of volume to tar.gz |
| `restore <file> [-f] [-v\|--volume <name>] [--legacy-volume]` | Restore volume from backup |
| `init` | Reset configuration (remove volume, re-enter tokens) |
| `cleanup` | Remove volume, containers, image, and installed binary |
| `update [config]` | Pull latest Docker image and update binary, or merge config template |
| `install-dev` | Install the currently running development binary to `~/.local/bin/kilo-docker` |
| `version` | Show kilo-docker and kilo versions |
| `help` | Show help message |

### Options

| Option | Description |
|--------|-------------|
| `--help`, `-h` | Show help message |
| `--once` | Run a one-time session without persistence (no volume) |
| `--volume`, `-v` | Mount a volume (host_path:container_path), repeatable |
| `--workspace`, `-w` | Set custom workspace path (default: current directory) |
| `--port`, `-p` | Map port (host_port:container_port), repeatable |
| `--playwright` | Start a Playwright MCP sidecar container for browser automation |
| `--network <name>` | Connect to a Docker network (repeatable, `kilo-shared` included by default). Special modes: `host`, `none`, `container:<name>` — these are mutually exclusive with all other networks |
| `--profile <name>` | Load a named flag profile from `~/.config/kilo-docker/profiles/` |
| `--yes`, `-y` | Auto-confirm all prompts (useful for piped/non-interactive installs) |

### Volume Mounts

Use `--volume` (or `-v`) to mount additional host directories or files into the container:

```bash
# Mount a single directory
kilo-docker --volume /host/data:/container/data

# Mount multiple volumes
kilo-docker -v /host/cache:/cache -v ~/.config:/home/kd-xxx/.config

# Mount with read-only access
kilo-docker --volume /host/readonly:/container/readonly:ro
```

Volume mounts follow the same format as Docker's `-v` flag:
- `host_path:container_path` — Standard mount
- `host_path:container_path:ro` — Read-only mount
- Named volumes: `volume_name:container_path`

The current working directory is always mounted at the same path automatically.

### Temp Directory Policy

The `kilo` wrapper inside the container sets Kilo's temp dir to
`<cwd>/tmp` for every invocation by exporting `TMPDIR`, `TMP`, and
`TEMP`. Kilo resolves these through `os.tmpdir()` and lands its
scratch files (sandbox proxy socket, JDT-LS data, session-diff
patches, etc.) inside the workspace rather than the system `/tmp`.

- `<cwd>/tmp` is created on demand by the wrapper. If it cannot be
  created (read-only filesystem), the wrapper falls back to `/tmp`
  and logs a warning — Kilo still runs.
- If the workspace is a git repository, the wrapper appends `tmp/`
  to the worktree-local `.gitignore` so the scratch data does not
  leak into commits or the indexer. The change is **not** staged or
  committed automatically; it shows up in `git status` for you to
  review.
- Direct invocation of `/usr/local/bin/kilo-real` (or anything that
  bypasses the wrapper) keeps upstream's default `/tmp/kilo`. The
  workspace-scoped tmpdir is a wrapper feature, not a Kilo CLI
  feature.

### Services

| Service | Description |
|--------|-------------|
| `--docker` | Mount Docker socket for container management from within Kilo |
| `--go` | Install Go (latest stable) for development |
| `--build` | Install build essentials (gcc, g++, make) for compiling native extensions |
| `--gh` | Install GitHub CLI, the GitHub MCP server (via gh-mcp), and the gh-stack extension for stacked pull requests |
| `--gitea` | Install the tea CLI and the gitea-mcp server for Gitea interactions from within Kilo |
| `--uv` | Install uv for fast Python package management |
| `--nvm` | Install NVM (Node Version Manager) for managing Node.js versions |
| `--rclone` | Install rclone, a universal CLI for S3 and 40+ cloud storage backends |
| `--gitnexus` | Install GitNexus for codebase knowledge graph indexing and MCP-based code intelligence |
| `--diagnostics` | Install diagnostic tools (ps, top, ss, lsof, netstat, nc, ping, pstree) plus gitleaks for pre-commit secret detection |

Each enabled service checks for newer releases at container start and prompts to
update the versioned tools it installs (empty answer defaults to yes). This
covers `docker`/`docker-compose`/`docker-buildx`, `go`/`golangci-lint`, `gh` and
its extensions, `tea`/`gitea-mcp`, `uv`, `nvm`, `rclone`, `gitnexus` plus the
nvm-managed Node.js LTS, and `gitleaks`. apt-based packages (`--build` and the
diagnostics OS tools) are refreshed with the base image rather than prompted
individually.

#### Stacked pull requests

`--gh` also installs GitHub's official [`gh-stack`](https://github.com/github/gh-stack)
extension, so stacked PRs can be created and managed from inside the container
after authenticating the CLI with `gh auth login`:

```bash
gh stack init              # start a stack (creates and checks out the first branch)
gh stack add api-routes    # add another layer and check it out
gh stack submit            # push all branches and open the stack of PRs
gh stack sync              # rebase, push, and sync PR state with GitHub
gh stack view              # inspect the current stack
```

The extension tracks stack metadata in `.git/gh-stack`; nothing stack-related is
committed to the repository. To give Kilo the matching `gh-stack` agent skill,
install it into the user skills directory after `gh auth login`:

```bash
gh skill install github/gh-stack gh-stack --dir "$HOME/.config/kilo/skills"
```

### Config Profiles

Named profiles let you save reusable flag combinations and apply them with a single `--profile` flag. Profiles are stored as JSON files under `~/.config/kilo-docker/profiles/`.

```bash
# Save current flags as a profile
kilo-docker --go --docker --workspace /path profile save fullstack

# List all profiles (default marked with *)
kilo-docker profile list

# Show full profile JSON
kilo-docker profile show fullstack

# Edit a profile in your editor
kilo-docker profile edit fullstack

# Use a profile
kilo-docker --profile fullstack
```

#### Default Profile

Set a default profile and it auto-loads whenever you run `kilo-docker` with no flags:

```bash
kilo-docker profile set-default fullstack
kilo-docker                        # auto-loads --go --docker
kilo-docker --profile other       # explicit profile overrides default
kilo-docker --docker              # CLI flags override profile flags
kilo-docker profile unset-default  # stop auto-loading
```

**Merge precedence:** CLI flags always win. Services from the profile are additive — a service already enabled by CLI won't be disabled. Ports, volumes, and networks are always additive. Special network modes (`host`, `none`, `container:<name>`) are mutually exclusive with other networks — when one is used, all others are discarded (Docker restriction).

#### Import/Export

Share profiles between machines:

```bash
kilo-docker profile export fullstack > fullstack.json
scp fullstack.json remote-host:
ssh remote-host kilo-docker profile import fullstack.json
```

## One-Time Sessions

Use `--once` to run without creating or mounting a named volume. No data persists after the container exits:

```bash
kilo-docker --once
```

This is useful for CI pipelines, ephemeral environments, or when you don't want to leave any state on the host.

## Browser Automation

The `--playwright` flag starts a [Playwright MCP](https://github.com/microsoft/playwright-mcp) sidecar container alongside Kilo, enabling browser automation (screenshots, navigation, form filling, etc.):

```bash
kilo-docker --playwright
```

The sidecar runs headless Chromium in HTTP mode on port 8931 inside the shared Docker network (`kilo-shared`). The Playwright container is shared across sessions — if already running, it's reused rather than recreated.

Screenshots and output files are saved to a shared volume (`kilo-playwright-output`) mounted at `/mnt/playwright-output` inside the Kilo container.

## SSH Access Inside the Container

`kilo-docker` does not forward the host's SSH agent into the container. While SSH agent forwarding is convenient, it grants the container (and any code it runs) access to **every** identity loaded in the host agent — the wrong trust model for ephemeral, isolated sessions.

For SSH access inside the container, use dedicated keys scoped to this use case:

- **Mount a key from the host** (read-only):

  ```bash
  kilo-docker -v ~/.ssh/id_kilo:/home/kd-xxx/.ssh/id_kilo:ro
  ```

- **Add a key inside the container** with `ssh-add` after first run; persisted on the bind-mounted `$HOME`.

This keeps host identities separate from container identities and revokes independently.

## Networking

All Kilo containers are automatically attached to a shared Docker network (`kilo-shared`), enabling container-to-container communication by name across sessions:

```bash
# Kilo containers can resolve each other by container name
kilo-docker
# Inside container: ping <other-container-name>
```

You can attach to additional networks using the `--network` flag (repeatable):

```bash
kilo-docker --network my-network
kilo-docker --network net1 --network net2
```

The `kilo-shared` network is always included implicitly — it doesn't need to be specified and won't trigger flag mismatch detection when comparing stored vs current args.

### Host Network Mode

Use `--network host` to share the host's network stack. The container's `localhost` becomes the host's `localhost`, giving direct access to any services or other containers running on the host:

```bash
kilo-docker --network host
```

When `host` is specified, all other networks (including `kilo-shared`) are ignored, and a warning is printed if additional `--network` flags were passed. This matches Docker's restriction that host networking cannot be combined with other networks.

Host networking also bypasses port mapping — all host ports are directly accessible inside the container without needing `--port` / `-p`.

### No Network Mode

Use `--network none` to run the container with no network access:

```bash
kilo-docker --network none
```

This is useful for isolated execution environments where network access is not required or not permitted.

### Container Network Mode

Use `--network container:<name>` to share another container's network namespace. The container will have the same IP address and network interfaces as the referenced container:

```bash
kilo-docker --network container:my-app
```

Both `none` and `container:<name>` are mutually exclusive with other networks, just like `host`.

Kilo Docker uses a data-driven service architecture. Services are defined as structured data, making it easy to add new capabilities without modifying core logic.

### How Services Work

Each service can specify:

- **CLI flag** — enabling the service
- **Installation commands** — shell commands run inside the container at startup
- **Environment variables** — passed to the container
- **Host environment variables** — values sourced from the host
- **Volumes** — filesystem paths mounted from the host
- **Required socket** — optional host socket path for validation
- **Config files** — optional files copied from container to user home

When you pass a service flag, the host binary validates required host resources, collects socket GIDs, builds the `KD_SERVICES` env var, and mounts required volumes.

Inside the container, the entrypoint reads `KD_SERVICES`, runs installation commands, copies config files, and sets environment variables.

## Data Persistence

The host binary uses a per-user named Docker volume mounted at `/home`. Each user gets their own volume (named by SHA-256 hash of the username, e.g. `kilo-a1b2c3d4e5f6-data`), providing data isolation between users. All sessions for the same user share this volume. Inside the container, the user home directory is dynamically generated as `/home/kd-<hash>` (see `KD_CONTAINER_HOME`). The bind-mounted workspace path equals the host workspace path (see `KD_WORKSPACE`). This stores:

- SQLite database, auth state, logs
- Configuration (`kilo.jsonc` — model selection, provider connections, MCP settings)
- Custom commands (`.config/kilo/commands/*.md`) and agents (`.config/kilo/agents/*.md`)
- Plugins (`.config/kilo/plugins/*.{js,ts}`), skills (`.config/kilo/skills/*/SKILL.md`), tools (`.config/kilo/tools/*.{js,ts}`)
- Instruction files (`.config/kilo/rules/*.md`)
- Session state and snapshots
- Cache

The volume persists across container restarts. Use `kilo-docker init` to reset tokens, or `kilo-docker cleanup` to remove all state (volume, containers, image, and installed binary).

### Automatic migration from shared volume

If you previously used a shared `kilo-docker-data` volume, `kilo-docker` will automatically copy your data to a new per-user volume on first run. The legacy volume is left intact so you can verify the migration succeeded. Remove it manually once confirmed:

```bash
docker volume rm kilo-docker-data
```

### Updating config from template

When a new Kilo Docker image adds MCP servers or config changes, run:

```bash
kilo-docker update config
```

This downloads the latest `kilo.jsonc` template from the repository and merges it with your existing config. New servers are added, existing customizations are preserved.

## Backup and Restore

Create a backup of your volume to transfer data between hosts or protect against data loss:

```bash
# Create backup with auto-generated filename
kilo-docker backup

# Create backup with custom filename
kilo-docker backup ~/my-kilo-backup.tar.gz

# Restore from backup
kilo-docker restore ~/my-kilo-backup.tar.gz
```

During the transition from the shared volume, use `--legacy-volume` to back up or restore the old shared volume:

```bash
# Backup the legacy shared volume
kilo-docker backup --legacy-volume

# Restore to the legacy shared volume
kilo-docker restore ~/my-kilo-backup.tar.gz --legacy-volume
```

Backups are portable tar.gz archives containing all volume data. The restore command validates the archive and preserves file ownership.

## Session Management

Kilo-docker tracks sessions by directory. Each working directory gets its own container (named by SHA-256 hash of the path).

```bash
# List all sessions
kilo-docker sessions

# Attach to a session by name or index
kilo-docker sessions <name-or-index>

# Remove a session (interactive selection)
kilo-docker sessions cleanup

# Remove a specific session
kilo-docker sessions cleanup <name-or-index>

# Remove all exited sessions
kilo-docker sessions cleanup -a

# Remove all sessions using legacy volumes
kilo-docker sessions cleanup --legacy

# Remove all sessions needing an image update
kilo-docker sessions cleanup --needs-update

# Stop a running session (frees ports, preserves container)
kilo-docker sessions stop <name-or-index>

# Stop all sessions using legacy volumes
kilo-docker sessions stop --legacy

# Stop all sessions needing an image update
kilo-docker sessions stop --needs-update

# Stop all running sessions
kilo-docker sessions stop --all

# Recreate a session with the same flags (preserves volume)
kilo-docker sessions recreate <name-or-index>

# Recreate a session with flag overrides
kilo-docker sessions recreate <name-or-index> --port 9090:80 --profile dev

# Show recreate help
kilo-docker sessions recreate -h
```

When attaching to a session, `kilo-docker` detects the container state: if running it attaches directly, if stopped it starts the container then attaches.

### Recreating Sessions

`sessions recreate` removes the old container but keeps the volume, then starts a fresh container with the merged configuration. If no flags are given, the session uses its original flags. Any flags passed after the session name override the stored values.

## MCP Servers

### Base Image

| Server | Description | Auth |
|--------|-------------|------|
| `context7` | Library documentation lookup | API key header |
| `ainstruct` | Document storage and semantic search | Bearer token (auto-created) |
| `playwright` | Browser automation (screenshots, navigation) | None (local sidecar) |
| `gitnexus` | Codebase knowledge graph indexing and MCP-based code intelligence | None (local) |
| `github` | GitHub repository, issue, and PR management | None (uses gh auth) |
| `gitea` | Gitea repository, issue, and PR management | Personal access token via `secrets setup mcp` |

`context7` requires an API key passed via the `CONTEXT7_API_KEY` header. Use `kilo-entrypoint secrets setup mcp` to configure Context7 and Gitea credentials. Secrets are stored encrypted and materialized to `/run/kilo/secrets/` for `kilo.jsonc`; they are **not** exported into the Kilo process environment (see [Secrets](#secrets)).

`playwright` is only available when using the `--playwright` flag. It runs as a separate container on a shared Docker network with no authentication required.

`github` is only available when using the `--gh` flag. It runs as a local MCP server inside the Kilo container, reusing your existing `gh auth` session — no separate PAT or token needed.

`gitea` is only available when using the `--gitea` flag. The flag installs both the `tea` CLI and the local `gitea-mcp` server. Run `kilo-entrypoint secrets setup mcp` to configure:

- **Host** — defaults to `https://gitea.com`; any `http`/`https` Gitea instance is accepted.
- **Access token** — a Gitea personal access token.
- **TLS verification** — disable only for self-signed certificates. This applies to the MCP server; `tea` still needs a one-time login for the same instance.

The values are stored encrypted as `gitea-token`, `gitea-host`, and `gitea-insecure` and materialized to `/run/kilo/secrets/`. The MCP entry is enabled only when `--gitea` is active **and** a token is stored; after changing tokens, the new enabled state takes effect on the next session start.

`tea` uses its own credential store. Create its login once after configuring the token, without putting the token in your shell history or environment:

```bash
kilo-entrypoint secrets run \
  --env GITEA_SERVER_URL=gitea-host \
  --env GITEA_SERVER_TOKEN=gitea-token \
  -- tea login add --name kilo
tea login default kilo
```

Add `--insecure` to `tea login add` for a self-signed instance. tea stores its own copy of the token under `~/.config/tea` (mode `0600`).

## Secrets

Store API keys and other config-only secrets in AES-256 encrypted storage. Kilo reads them through `{file:...}` references in the global `~/.config/kilo/kilo.jsonc`; the wrapper materializes the values into `/run/kilo/secrets/` before Kilo starts. Secret values are never exported into the Kilo process environment, so child processes cannot inherit them accidentally.

The encryption key is generated once on the host at `~/.config/kilo-docker/secrets.key` (mode `0600`) and bind-mounted read-only into the container at `/etc/kilo/secrets.key`. The key lives outside the Docker volume, so a stolen volume or volume backup contains only ciphertext. It is tied to the host user and requires no prompt. The host key encrypts both the secrets store and the auth/token store; existing user-ID-encrypted stores are re-encrypted on first read. Losing the key makes both stores unrecoverable, and moving the volume to another host requires copying the key. Existing containers without the mount fall back to the legacy user-ID-derived key; `kilo-docker sessions recreate` picks up the mount.

```bash
# List secrets (names and masked values)
kilo-entrypoint secrets list

# Prompt for a new or updated value (hidden input)
kilo-entrypoint secrets set OPENROUTER_API_KEY

# Remove a secret
kilo-entrypoint secrets unset OPENROUTER_API_KEY

# Guided Context7 and Gitea setup
kilo-entrypoint secrets setup mcp

# Print the materialized file path (not the value)
kilo-entrypoint secrets path OPENROUTER_API_KEY
```

Reference a secret from the **global** `~/.config/kilo/kilo.jsonc`:

```jsonc
{
  "mcp": {
    "example": {
      "type": "local",
      "command": ["example-mcp"],
      "environment": {
        "EXAMPLE_API_KEY": "{file:/run/kilo/secrets/OPENROUTER_API_KEY}"
      }
    }
  }
}
```

Project-level config cannot resolve `{file:...}` outside the project root, so keep secret references in the global config. After changing a secret, restart Kilo (or trigger a config reload) so the new file contents are read.

The wrapper runs `secrets migrate` before each Kilo start. Migration imports values from the legacy `.tokens.env.enc` and `.custom-envs.env.enc` stores, rewrites old `{env:...}` references, materializes the runtime files, refreshes MCP enabled states, and leaves the old files in place for rollback. Re-running it is safe.

Secret values are plaintext at runtime in `/run/kilo/secrets/` and are readable by the Kilo user. This removes accidental environment inheritance; it is not a hard boundary against an agent deliberately reading files. The template config denies `read`/`grep`/`edit`/`external_directory` access to `/run/kilo/secrets/**` and `/etc/kilo/secrets.key`, denies `external_directory` access to `/proc/**`, and denies the `env`/`printenv` and `kilo-entrypoint secrets` shell commands, but a determined same-UID process can still access the files.

For one-off tool logins that need environment variables, use `secrets run`:

```bash
kilo-entrypoint secrets run \
  --env GITEA_SERVER_URL=gitea-host \
  --env GITEA_SERVER_TOKEN=gitea-token \
  -- tea login add --name kilo
```

## Usage on Remote Hosts

```bash
# Run directly on a remote host (binary download)
ssh remote-host 'curl -fsSL -o ~/.local/bin/kilo-docker https://github.com/mbabic84/kilo-docker/releases/latest/download/kilo-docker-linux-amd64 && chmod +x ~/.local/bin/kilo-docker && ~/.local/bin/kilo-docker'
```

> Use `kilo-entrypoint secrets setup mcp` to manage MCP credentials and `kilo-entrypoint secrets set <name>` for other config secrets.

### SSH Alias for Convenience

Add to your `~/.ssh/config`:

```
Host remote
    HostName remote.example.com
    User username
    RequestTTY yes
    RemoteCommand ~/.local/bin/kilo-docker
```

## Image Tags

| Tag | Description |
|-----|-------------|
| `latest` | Most recent stable release (base) |
| `v{version}` | Exact semantic version (e.g., `v1.2.3`) |
| `v{major}.{minor}` | Minor track (e.g., `v1.2`) |
| `v{major}` | Major track (e.g., `v1`) |

## Building Locally

```bash
# Build Go binaries and Docker image
scripts/build.sh all

# Build Docker image only
scripts/build.sh docker

# Test
docker run --rm kilo-docker version

# Interactive
docker run -it --rm -v $(pwd):/workspace -e PUID=$(id -u) -e PGID=$(id -g) kilo-docker
```

`scripts/build.sh` resolves the latest stable Kilo CLI release at build time and passes it as the `KILO_VERSION` build arg. Set `KILO_VERSION=<version>` to pin a specific release; if the lookup fails it falls back to the version pinned in the `Dockerfile`.

After building the host binary, install it for local development with:

```bash
./bin/kilo-docker install-dev
```

This installs the currently running `./bin/kilo-docker` binary to `~/.local/bin/kilo-docker`, matching the bootstrap installer target.

The build uses a multi-stage Dockerfile: a `golang:1.26-bookworm` builder compiles the `kilo-entrypoint` binary as a static binary, then the runtime stage copies it into the final Debian Bookworm image. No Go toolchain is needed on the host.

## License

See [LICENSE](LICENSE) for details.
