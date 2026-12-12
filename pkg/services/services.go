// Package services defines built-in optional tools exposed by kilo-docker.
package services

type CopyConfig struct {
	Src string
	Dst string
}

// UpdateCheck describes one independently versioned binary installed by a
// service. Services that install more than one tool (e.g. --gitea installs tea
// and gitea-mcp) list each binary here so updates can be detected per binary
// while still running the service's Install commands as a single batch.
type UpdateCheck struct {
	Name    string // display name, e.g. "tea"
	Current string // shell command printing the installed version
	Latest  string // shell command printing the latest version
}

type Service struct {
	Name        string
	DisplayName string
	Flag        string
	Description string
	Install     []string
	UserInstall []string
	// UserInstallUpdates describes independently versioned tools installed by
	// UserInstall. When set and aligned one-to-one with UserInstall, each
	// command runs only when its corresponding tool needs installing or
	// updating, so declining one update does not refresh the others. If the
	// counts differ, all UserInstall commands run as a batch when any tool
	// needs attention. Services with a single user tool can keep using
	// VersionCheck/LatestVersion instead.
	UserInstallUpdates   []UpdateCheck
	VersionCheck         string
	LatestVersion        string
	InstallVersionCheck  string
	InstallLatestVersion string
	InstallUpdates       []UpdateCheck
	EnvVars              map[string]string
	Volumes              []string
	RequiresSocket       string
	CopyConfigs          []CopyConfig
}

// DisplayNameOrName returns DisplayName if set, otherwise Name.
func (s *Service) DisplayNameOrName() string {
	if s.DisplayName != "" {
		return s.DisplayName
	}
	return s.Name
}

var BuiltInServices = []Service{
	{
		Name:        "docker",
		Flag:        "--docker",
		Description: "Mount Docker socket for container management from within Kilo",
		Install: []string{
			"(DOCKER_VERSION=$(curl -fsSL --connect-timeout 5 --max-time 20 https://download.docker.com/linux/static/stable/x86_64/ | grep -oE 'docker-[0-9]+\\.[0-9]+\\.[0-9]+\\.tgz' | sed 's/docker-//;s/\\.tgz//' | sort -V | tail -1) && curl -fsSL --connect-timeout 10 --max-time 300 \"https://download.docker.com/linux/static/stable/x86_64/docker-${DOCKER_VERSION}.tgz\" -o /tmp/docker.tgz && tar xzf /tmp/docker.tgz -C /tmp && mv /tmp/docker/docker /usr/local/bin/docker && chmod +x /usr/local/bin/docker && rm -rf /tmp/docker*)",
			"(curl -fsSL --connect-timeout 10 --max-time 300 https://github.com/docker/compose/releases/latest/download/docker-compose-linux-x86_64 -o /usr/local/bin/docker-compose && chmod +x /usr/local/bin/docker-compose && mkdir -p /usr/libexec/docker/cli-plugins && ln -sf /usr/local/bin/docker-compose /usr/libexec/docker/cli-plugins/docker-compose)",
			"(BUILDX_VERSION=$(curl -fsSI -o /dev/null -w '%{redirect_url}' --connect-timeout 5 --max-time 20 https://github.com/docker/buildx/releases/latest | sed 's#.*/tag/v\\?##') && BUILDX_ARCH=$(case $(uname -m) in x86_64) echo 'amd64' ;; aarch64|arm64) echo 'arm64' ;; esac) && curl -fsSL --connect-timeout 10 --max-time 300 \"https://github.com/docker/buildx/releases/download/v${BUILDX_VERSION}/buildx-v${BUILDX_VERSION}.linux-${BUILDX_ARCH}\" -o /tmp/docker-buildx && chmod +x /tmp/docker-buildx && mkdir -p /usr/libexec/docker/cli-plugins && mv /tmp/docker-buildx /usr/libexec/docker/cli-plugins/docker-buildx)",
		},
		InstallUpdates: []UpdateCheck{
			{
				Name:    "docker",
				Current: "command -v docker >/dev/null && docker --version 2>/dev/null | awk '{print $3}' | tr -d ','",
				Latest:  "curl -fsSL --connect-timeout 5 --max-time 20 https://download.docker.com/linux/static/stable/x86_64/ | grep -oE 'docker-[0-9]+\\.[0-9]+\\.[0-9]+\\.tgz' | sed 's/docker-//;s/\\.tgz//' | sort -V | tail -1",
			},
			{
				Name:    "docker-compose",
				Current: "command -v docker-compose >/dev/null && docker-compose --version 2>/dev/null | awk '{print $4}' | sed 's/^v//'",
				Latest:  "curl -fsSI -o /dev/null -w '%{redirect_url}' --connect-timeout 5 --max-time 20 https://github.com/docker/compose/releases/latest | sed 's#.*/tag/v\\?##'",
			},
			{
				Name:    "docker-buildx",
				Current: "docker buildx version 2>/dev/null | head -1 | awk '{print $2}' | sed 's/^v//'",
				Latest:  "curl -fsSI -o /dev/null -w '%{redirect_url}' --connect-timeout 5 --max-time 20 https://github.com/docker/buildx/releases/latest | sed 's#.*/tag/v\\?##'",
			},
		},
		EnvVars: map[string]string{
			"DOCKER_ENABLED": "1",
		},
		Volumes:        []string{"/var/run/docker.sock:/var/run/docker.sock"},
		RequiresSocket: "/var/run/docker.sock",
	},
	{
		Name:        "go",
		Flag:        "--go",
		Description: "Install Go (latest stable) for development",
		Install: []string{
			"GO_VERSION=$(curl -fsSL --connect-timeout 5 --max-time 20 'https://go.dev/VERSION?m=text' | head -1) && curl -fsSL --connect-timeout 10 --max-time 300 \"https://go.dev/dl/${GO_VERSION}.linux-amd64.tar.gz\" -o /tmp/go.tar.gz && rm -rf /usr/local/go && tar -C /usr/local -xzf /tmp/go.tar.gz && rm -rf /tmp/go.tar.gz",
			"cat > /usr/local/bin/go-wrapper << 'SCRIPT'\n#!/bin/sh\nGOPATH=${GOPATH:-$HOME/go}\nWS=\"$PWD\"\nwhile [ \"$WS\" != / ] && [ ! -f \"$WS/go.mod\" ]; do WS=$(dirname \"$WS\"); done\nif [ -f \"$WS/go.mod\" ]; then\n  export GOCACHE=\"$WS/.cache/go-build\"\n  export GOMODCACHE=\"$WS/.cache/mod\"\nelse\n  export GOCACHE=\"${GOCACHE:-$HOME/.cache/go-build}\"\n  export GOMODCACHE=\"${GOMODCACHE:-$GOPATH/pkg/mod}\"\nfi\nexport GOPATH\nexec /usr/local/go/bin/go \"$@\"\nSCRIPT",
			"chmod +x /usr/local/bin/go-wrapper",
			"ln -sf /usr/local/bin/go-wrapper /usr/local/bin/go",
			"(GOLANGCI_VERSION=$(curl -fsSI -o /dev/null -w '%{redirect_url}' --connect-timeout 5 --max-time 20 https://github.com/golangci/golangci-lint/releases/latest | sed 's#.*/tag/v\\?##') && GOLANGCI_ARCH=$(case $(uname -m) in x86_64) echo 'amd64' ;; aarch64|arm64) echo 'arm64' ;; esac) && GOLANGCI_TARBALL=\"golangci-lint-${GOLANGCI_VERSION}-linux-${GOLANGCI_ARCH}.tar.gz\" && GOLANGCI_TMP=$(mktemp -d) && trap 'rm -rf \"${GOLANGCI_TMP}\"' EXIT && curl -fsSL --connect-timeout 10 --max-time 300 \"https://github.com/golangci/golangci-lint/releases/download/v${GOLANGCI_VERSION}/${GOLANGCI_TARBALL}\" -o \"${GOLANGCI_TMP}/${GOLANGCI_TARBALL}\" && curl -fsSL --connect-timeout 10 --max-time 60 \"https://github.com/golangci/golangci-lint/releases/download/v${GOLANGCI_VERSION}/golangci-lint-${GOLANGCI_VERSION}-checksums.txt\" -o \"${GOLANGCI_TMP}/checksums.txt\" && (cd \"${GOLANGCI_TMP}\" && grep -E \"[[:space:]]${GOLANGCI_TARBALL}\\$\" checksums.txt | sha256sum -c -) && tar -xzf \"${GOLANGCI_TMP}/${GOLANGCI_TARBALL}\" -C \"${GOLANGCI_TMP}\" && mv \"${GOLANGCI_TMP}/golangci-lint-${GOLANGCI_VERSION}-linux-${GOLANGCI_ARCH}/golangci-lint\" /usr/local/bin/golangci-lint && chmod +x /usr/local/bin/golangci-lint)",
		},
		InstallUpdates: []UpdateCheck{
			{
				Name:    "go",
				Current: "command -v go >/dev/null && go version 2>/dev/null | awk '{print $3}' | sed 's/^go//'",
				Latest:  "curl -fsSL --connect-timeout 5 --max-time 20 'https://go.dev/VERSION?m=text' | head -1 | sed 's/^go//'",
			},
			{
				Name:    "golangci-lint",
				Current: "command -v golangci-lint >/dev/null && golangci-lint --version 2>/dev/null | awk '{print $4}'",
				Latest:  "curl -fsSI -o /dev/null -w '%{redirect_url}' --connect-timeout 5 --max-time 20 https://github.com/golangci/golangci-lint/releases/latest | sed 's#.*/tag/v\\?##'",
			},
		},
		Volumes:        []string{},
		RequiresSocket: "",
	},
	{
		Name:        "gh",
		DisplayName: "GitHub CLI + MCP",
		Flag:        "--gh",
		Description: "Install GitHub CLI, the gh-mcp MCP server, and the gh-stack extension for stacked pull requests",
		Install: []string{
			"(GH_VERSION=$(curl -fsSI -o /dev/null -w '%{redirect_url}' --connect-timeout 5 --max-time 20 https://github.com/cli/cli/releases/latest | sed 's#.*/tag/v\\?##') && GH_ARCH=$(case $(uname -m) in x86_64) echo 'amd64' ;; aarch64|arm64) echo 'arm64' ;; esac) && curl -fsSL --connect-timeout 10 --max-time 300 \"https://github.com/cli/cli/releases/download/v${GH_VERSION}/gh_${GH_VERSION}_linux_${GH_ARCH}.tar.gz\" -o /tmp/gh.tar.gz && tar xzf /tmp/gh.tar.gz -C /tmp && mv /tmp/gh_${GH_VERSION}_linux_${GH_ARCH}/bin/gh /usr/local/bin/gh && chmod +x /usr/local/bin/gh && rm -rf /tmp/gh*)",
		},
		UserInstall: []string{
			"gh extension remove shuymn/gh-mcp 2>/dev/null; gh extension install shuymn/gh-mcp",
			"gh extension install --force github/gh-stack",
		},
		UserInstallUpdates: []UpdateCheck{
			{
				Name:    "gh-mcp",
				Current: "gh extension list 2>/dev/null | grep 'shuymn/gh-mcp' | awk '{print $NF}' | sed 's/^v//'",
				Latest:  "curl -fsSI -o /dev/null -w '%{redirect_url}' --connect-timeout 5 --max-time 20 https://github.com/shuymn/gh-mcp/releases/latest | sed 's#.*/tag/v\\?##'",
			},
			{
				Name:    "gh-stack",
				Current: "gh extension list 2>/dev/null | grep 'github/gh-stack' | awk '{print $NF}' | sed 's/^v//'",
				Latest:  "curl -fsSI -o /dev/null -w '%{redirect_url}' --connect-timeout 5 --max-time 20 https://github.com/github/gh-stack/releases/latest | sed 's#.*/tag/v\\?##'",
			},
		},
		InstallVersionCheck:  "command -v gh >/dev/null && gh --version 2>/dev/null | head -1 | awk '{print $3}'",
		InstallLatestVersion: "curl -fsSI -o /dev/null -w '%{redirect_url}' --connect-timeout 5 --max-time 20 https://github.com/cli/cli/releases/latest | sed 's#.*/tag/v\\?##'",
		Volumes:              []string{},
		RequiresSocket:       "",
	},
	{
		Name:        "gitea",
		DisplayName: "Gitea CLI + MCP",
		Flag:        "--gitea",
		Description: "Install the tea CLI and the gitea-mcp server for Gitea interactions",
		Install: []string{
			`TEA_VERSION=$(curl -fsSL --connect-timeout 5 --max-time 20 https://gitea.com/api/v1/repos/gitea/tea/releases/latest | jq -r '.tag_name | ltrimstr("v")') && TEA_ARCH=$(case $(uname -m) in x86_64) echo amd64 ;; aarch64|arm64) echo arm64 ;; esac) && curl -fsSL --connect-timeout 10 --max-time 120 "https://dl.gitea.com/tea/${TEA_VERSION}/tea-${TEA_VERSION}-linux-${TEA_ARCH}.xz" -o /tmp/tea.xz && xz -dc /tmp/tea.xz > /usr/local/bin/.tea.tmp && chmod +x /usr/local/bin/.tea.tmp && mv /usr/local/bin/.tea.tmp /usr/local/bin/tea && rm -f /tmp/tea.xz`,
			`MCP_TAG=$(curl -fsSL --connect-timeout 5 --max-time 20 https://gitea.com/api/v1/repos/gitea/gitea-mcp/releases/latest | jq -r '.tag_name') && MCP_ARCH=$(case $(uname -m) in x86_64) echo x86_64 ;; aarch64|arm64) echo arm64 ;; esac) && curl -fsSL --connect-timeout 10 --max-time 120 "https://gitea.com/gitea/gitea-mcp/releases/download/${MCP_TAG}/gitea-mcp_Linux_${MCP_ARCH}.tar.gz" -o /tmp/gitea-mcp.tar.gz && tar -xzf /tmp/gitea-mcp.tar.gz -C /tmp gitea-mcp && mv /tmp/gitea-mcp /usr/local/bin/gitea-mcp && chmod +x /usr/local/bin/gitea-mcp && rm -f /tmp/gitea-mcp.tar.gz`,
		},
		InstallUpdates: []UpdateCheck{
			{
				Name:    "tea",
				Current: `command -v tea >/dev/null && tea --version 2>/dev/null | head -1 | sed -E 's/\x1b\[[0-9;]*m//g; s/^Version:[[:space:]]+//' | awk '{print $1}'`,
				Latest:  `curl -fsSL --connect-timeout 5 --max-time 20 https://gitea.com/api/v1/repos/gitea/tea/releases/latest | jq -r '.tag_name | ltrimstr("v")'`,
			},
			{
				Name:    "gitea-mcp",
				Current: `command -v gitea-mcp >/dev/null && gitea-mcp -v 2>/dev/null | head -1`,
				Latest:  `curl -fsSL --connect-timeout 5 --max-time 20 https://gitea.com/api/v1/repos/gitea/gitea-mcp/releases/latest | jq -r '.tag_name | ltrimstr("v")'`,
			},
		},
		Volumes:        []string{},
		RequiresSocket: "",
	},
	{
		Name:        "uv",
		Flag:        "--uv",
		Description: "Install uv for fast Python package management",
		UserInstall: []string{
			"curl -LsSf --connect-timeout 5 --max-time 60 https://astral.sh/uv/install.sh | sh",
		},
		VersionCheck:  "[ -f \"$HOME/.local/bin/uv\" ] && \"$HOME/.local/bin/uv\" --version 2>/dev/null | awk '{print $2}'",
		LatestVersion: "curl -fsSI -o /dev/null -w '%{redirect_url}' --connect-timeout 5 --max-time 20 https://github.com/astral-sh/uv/releases/latest | sed 's#.*/tag/v\\?##'",
		EnvVars: map[string]string{
			"UV_ENABLED": "1",
		},
		Volumes:        []string{},
		RequiresSocket: "",
	},
	{
		Name:        "build",
		Flag:        "--build",
		Description: "Install build base dependencies (gcc, g++, make) for compiling native extensions",
		Install: []string{
			"command -v gcc >/dev/null || apt-get update && apt-get install -y --no-install-recommends build-essential",
		},
		EnvVars: map[string]string{
			"BUILD_ENABLED": "1",
		},
		Volumes:        []string{},
		RequiresSocket: "",
	},
	{
		Name:        "nvm",
		Flag:        "--nvm",
		Description: "Install NVM (Node Version Manager) for managing Node.js versions",
		UserInstall: []string{
			"curl -fsSL --connect-timeout 5 --max-time 60 https://raw.githubusercontent.com/nvm-sh/nvm/master/install.sh | bash",
		},
		VersionCheck:   "[ -f \"$HOME/.nvm/nvm.sh\" ] && . \"$HOME/.nvm/nvm.sh\" && nvm --version 2>/dev/null || echo \"\"",
		LatestVersion:  "curl -fsSI -o /dev/null -w '%{redirect_url}' --connect-timeout 5 --max-time 20 https://github.com/nvm-sh/nvm/releases/latest | sed 's#.*/tag/v\\?##'",
		EnvVars:        map[string]string{},
		Volumes:        []string{},
		RequiresSocket: "",
	},
	{
		Name:        "rclone",
		Flag:        "--rclone",
		Description: "Install rclone, a universal CLI for S3 and 40+ cloud storage backends",
		Install: []string{
			"(RCLONE_VERSION=$(curl -fsSI -o /dev/null -w '%{redirect_url}' --connect-timeout 5 --max-time 20 https://github.com/rclone/rclone/releases/latest | sed 's#.*/tag/v\\?##') && RCLONE_ARCH=$(case $(uname -m) in x86_64) echo 'amd64' ;; aarch64|arm64) echo 'arm64' ;; esac) && { command -v unzip >/dev/null || (apt-get update && apt-get install -y --no-install-recommends unzip); } && curl -fsSL --connect-timeout 10 --max-time 300 \"https://github.com/rclone/rclone/releases/download/v${RCLONE_VERSION}/rclone-v${RCLONE_VERSION}-linux-${RCLONE_ARCH}.zip\" -o /tmp/rclone.zip && unzip -o /tmp/rclone.zip -d /tmp && mv /tmp/rclone-v${RCLONE_VERSION}-linux-${RCLONE_ARCH}/rclone /usr/local/bin/rclone && chmod +x /usr/local/bin/rclone && rm -rf /tmp/rclone.zip /tmp/rclone-v${RCLONE_VERSION}-linux-${RCLONE_ARCH})",
		},
		InstallVersionCheck:  "command -v rclone >/dev/null && rclone version 2>/dev/null | head -1 | awk '{print $2}' | sed 's/^v//'",
		InstallLatestVersion: "curl -fsSI -o /dev/null -w '%{redirect_url}' --connect-timeout 5 --max-time 20 https://github.com/rclone/rclone/releases/latest | sed 's#.*/tag/v\\?##'",
		Volumes:              []string{},
		RequiresSocket:       "",
	},
	{
		Name:        "gitnexus",
		Flag:        "--gitnexus",
		Description: "Install GitNexus for codebase knowledge graph indexing and MCP-based code intelligence",
		UserInstall: []string{
			"export NVM_DIR=\"$HOME/.nvm\" && curl -fsSL --connect-timeout 5 --max-time 60 https://raw.githubusercontent.com/nvm-sh/nvm/master/install.sh | bash && . \"$NVM_DIR/nvm.sh\" && nvm install --lts --default && npm install -g gitnexus",
		},
		UserInstallUpdates: []UpdateCheck{
			{
				Name:    "nvm",
				Current: "export NVM_DIR=\"$HOME/.nvm\" && [ -s \"$NVM_DIR/nvm.sh\" ] && . \"$NVM_DIR/nvm.sh\" && nvm --version 2>/dev/null",
				Latest:  "curl -fsSI -o /dev/null -w '%{redirect_url}' --connect-timeout 5 --max-time 20 https://github.com/nvm-sh/nvm/releases/latest | sed 's#.*/tag/v\\?##'",
			},
			{
				Name:    "node",
				Current: "export NVM_DIR=\"$HOME/.nvm\" && [ -s \"$NVM_DIR/nvm.sh\" ] && . \"$NVM_DIR/nvm.sh\" && nvm version 2>/dev/null | sed 's/^v//'",
				Latest:  "curl -fsSL --connect-timeout 5 --max-time 20 https://nodejs.org/dist/index.json | jq -r '[.[] | select(.lts != false)][0].version' | sed 's/^v//'",
			},
			{
				Name:    "gitnexus",
				Current: "export NVM_DIR=\"$HOME/.nvm\" && [ -s \"$NVM_DIR/nvm.sh\" ] && . \"$NVM_DIR/nvm.sh\" && npm ls -g --depth=0 gitnexus 2>/dev/null | sed -n 's/.*gitnexus@\\([^ ]*\\).*/\\1/p' | head -1",
				Latest:  "export NVM_DIR=\"$HOME/.nvm\" && [ -s \"$NVM_DIR/nvm.sh\" ] && . \"$NVM_DIR/nvm.sh\" && timeout 20 npm view gitnexus version 2>/dev/null",
			},
		},
		EnvVars: map[string]string{
			"GITNEXUS_ENABLED": "1",
		},
		Volumes:        []string{},
		RequiresSocket: "",
	},
	{
		Name:        "diagnostics",
		Flag:        "--diagnostics",
		Description: "Install diagnostic tools (ps, top, htop, ss, lsof, netstat, nc, ping, tracepath, mtr, dig, iostat, sar, iotop, ncdu, tree, file, pstree, xxd) plus gitleaks for pre-commit secret detection",
		Install: []string{
			"command -v ps >/dev/null || (apt-get update && apt-get install -y --no-install-recommends procps iproute2 lsof net-tools netcat-openbsd iputils-ping iputils-tracepath psmisc dnsutils htop sysstat iotop mtr-tiny ncdu tree file xxd && rm -rf /var/lib/apt/lists/*)",
			"(GITLEAKS_VERSION=$(curl -fsSI -o /dev/null -w '%{redirect_url}' --connect-timeout 5 --max-time 20 https://github.com/gitleaks/gitleaks/releases/latest | sed 's#.*/tag/v\\?##') && GITLEAKS_ARCH=$(case $(uname -m) in x86_64) echo 'x64' ;; aarch64|arm64) echo 'arm64' ;; esac) && curl -fsSL --connect-timeout 10 --max-time 120 \"https://github.com/gitleaks/gitleaks/releases/download/v${GITLEAKS_VERSION}/gitleaks_${GITLEAKS_VERSION}_linux_${GITLEAKS_ARCH}.tar.gz\" | tar -xz -C /tmp gitleaks && mv /tmp/gitleaks /usr/local/bin/gitleaks && chmod +x /usr/local/bin/gitleaks)",
		},
		InstallUpdates: []UpdateCheck{
			{
				Name:    "diagnostics-apt",
				Current: "command -v ps >/dev/null && echo ok",
				Latest:  "echo ok",
			},
			{
				Name:    "gitleaks",
				Current: "command -v gitleaks >/dev/null && gitleaks version 2>/dev/null | head -1 | sed 's/^v//'",
				Latest:  "curl -fsSI -o /dev/null -w '%{redirect_url}' --connect-timeout 5 --max-time 20 https://github.com/gitleaks/gitleaks/releases/latest | sed 's#.*/tag/v\\?##'",
			},
		},
		EnvVars: map[string]string{
			"DIAGNOSTICS_ENABLED": "1",
		},
		Volumes:        []string{},
		RequiresSocket: "",
	},
}

func GetService(name string) *Service {
	for i := range BuiltInServices {
		if BuiltInServices[i].Name == name {
			return &BuiltInServices[i]
		}
	}
	return nil
}
