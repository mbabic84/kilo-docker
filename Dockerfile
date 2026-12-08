# syntax=docker/dockerfile:1
# ── Builder: compile kilo-entrypoint ──
FROM golang:1.27-trixie@sha256:430985542100b871e108ccc00e8dcc5eef08ca14ee5825e98ebf563d8ffec4ee AS go-builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY pkg/ pkg/
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/kilo-entrypoint ./cmd/kilo-entrypoint

# ── Builder: download Kilo binary ──
FROM debian:trixie-slim@sha256:8aa5a7bf5a1955bddbe7d74fcdd0b91ab30e74362a8b73af672b0481b35b44a0 AS builder

ARG KILO_VERSION=7.8.40

RUN apt-get update && apt-get install -y --no-install-recommends curl tar ca-certificates \
     && rm -rf /var/lib/apt/lists/* \
     && curl -fsSL "https://github.com/Kilo-Org/kilocode/releases/download/v${KILO_VERSION}/kilo-linux-x64.tar.gz" \
       | tar xz -C /tmp \
    && chmod +x /tmp/kilo

# ── Builder: install LanceDB with a CPU-baseline native module ──
# Kilo's code indexing dynamically imports @lancedb/lancedb. The native
# binding shipped with older LanceDB releases (e.g. 0.26.x) is compiled with
# AVX2/FMA, so its cosine-distance path traps with SIGILL on pre-Haswell CPUs
# during semantic_search. Pin a recent LanceDB (built against x86-64-v2) and
# point Kilo at it via KILO_LANCEDB_PATH so indexing works on older CPUs.
# Upstream fix: https://github.com/lance-format/lance/pull/6630
# The version is pinned in lancedb/package-lock.json; `npm ci` keeps the
# dependency tree reproducible across image builds.
FROM node:22-trixie-slim@sha256:f0960f8dc047f358e3fb428f36ccba21732194fa5f0cac849f401e63e62fb9e6 AS lancedb
WORKDIR /lancedb
COPY lancedb/package.json lancedb/package-lock.json ./
RUN npm ci --no-audit --no-fund

# ── Runtime: Debian with tools ──
FROM debian:trixie-slim@sha256:8aa5a7bf5a1955bddbe7d74fcdd0b91ab30e74362a8b73af672b0481b35b44a0

ARG AINSTRUCT_BASE_URL=https://ainstruct-dev.kralicinora.cz

RUN apt-get update && apt-get install -y --no-install-recommends \
    bash bash-completion coreutils grep sed gawk libstdc++6 git openssh-client ripgrep curl tar xz-utils sudo jq tzdata ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && echo '[ -f /usr/share/bash-completion/bash_completion ] && . /usr/share/bash-completion/bash_completion' >> /etc/bash.bashrc \
    && curl -fsSL https://github.com/zellij-org/zellij/releases/latest/download/zellij-x86_64-unknown-linux-musl.tar.gz -o /tmp/zellij.tar.gz \
    && tar xzf /tmp/zellij.tar.gz -C /usr/local/bin && rm -rf /tmp/zellij.tar.gz && chmod +x /usr/local/bin/zellij \
    && echo "ALL ALL=(ALL) NOPASSWD: ALL" >> /etc/sudoers.d/nopasswd \
    && chmod 0440 /etc/sudoers.d/nopasswd

# Templates for initial user configs - use 'template-' prefix to avoid
# being read as system configs (which would override user settings).
COPY configs/zellij.kdl /etc/zellij/template-config.kdl
COPY configs/kilo.jsonc /etc/kilo/template-kilo.jsonc
COPY --from=builder /tmp/kilo /usr/local/bin/kilo-real
COPY --from=builder /tmp/tree-sitter /usr/local/bin/tree-sitter
COPY --from=builder /tmp/console /usr/local/bin/console
COPY --from=go-builder /out/kilo-entrypoint /usr/local/bin/kilo-entrypoint
COPY scripts/kilo-wrapper.sh /usr/local/bin/kilo
# Shared lib for the tmp-dir policy; reached from inside the
# wrapper's `bash -c` child after `eval "$1"` so the policy always
# wins over user-supplied TMPDIR/TMP/TEMP.
COPY scripts/kilo-wrapper-lib.sh /usr/local/share/kilo/wrapper-lib.sh

# Pre-installed LanceDB used by code indexing (see lancedb builder above).
COPY --from=lancedb /lancedb/node_modules /opt/kilo/lancedb/node_modules
ENV KILO_LANCEDB_PATH=/opt/kilo/lancedb/node_modules/@lancedb/lancedb/dist/index.js

RUN chmod +x /usr/local/bin/kilo /usr/local/bin/kilo-real

# Install shell completions for kilo-entrypoint
RUN mkdir -p /usr/local/share/bash-completion/completions \
    && kilo-entrypoint completions bash > /usr/local/share/bash-completion/completions/kilo-entrypoint
RUN mkdir -p /usr/local/share/zsh/site-functions \
    && kilo-entrypoint completions zsh > /usr/local/share/zsh/site-functions/_kilo-entrypoint
RUN mkdir -p /usr/local/share/fish/vendor_completions.d \
    && kilo-entrypoint completions fish > /usr/local/share/fish/vendor_completions.d/kilo-entrypoint.fish

ENV SHELL=/bin/bash
# The slim base only provides C/C.UTF-8/POSIX locales. Default to the UTF-8
# one so shells and tools handle multibyte input even when no LANG is supplied.
ENV LANG=C.UTF-8
ENV KD_AINSTRUCT_BASE_URL=${AINSTRUCT_BASE_URL}

ENTRYPOINT ["kilo-entrypoint"]
