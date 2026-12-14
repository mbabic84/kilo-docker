#!/bin/bash
# Wrapper script that prepares secret files and MCP state before exec-ing the
# real kilo binary.
#
# Secrets are stored encrypted in the volume and materialized to
# /run/kilo/secrets for kilo.jsonc {file:...} references. They are never
# exported into the Kilo process environment.

# Tiny local log so warnings below remain functional even if the
# shared lib fails to source (e.g. missing install path). The shared
# lib also defines log() with identical semantics, which simply
# shadows this one.
log() {
    echo "[kilo-wrapper] $*" >&2
}

# Shared library containing the kilo-docker tmp-dir policy
# (workspace-local tmp + per-worktree .gitignore append).
# The lib is shipped to /usr/local/share/kilo/wrapper-lib.sh in the
# image; the sibling path is the fallback for local-dev runs and the
# wrapper test harness (./scripts/kilo-wrapper_test.sh).
SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck disable=SC1090
if [ -f /usr/local/share/kilo/wrapper-lib.sh ]; then
    . /usr/local/share/kilo/wrapper-lib.sh
elif [ -f "$SCRIPT_DIR/kilo-wrapper-lib.sh" ]; then
    . "$SCRIPT_DIR/kilo-wrapper-lib.sh"
else
    log "Cannot locate wrapper-lib.sh; tmpdir policy disabled"
fi

# Allow the test harness to substitute a fake binary.
KILO_REAL_BIN="${KILO_REAL_BIN:-/usr/local/bin/kilo-real}"

# Check if we need to skip secret preparation (e.g., if called from
# kilo-entrypoint for an emergency/internal command).
if [ "$1" = "--no-token-load" ]; then
    shift
    setup_kilo_tmpdir
    exec "$KILO_REAL_BIN" "$@"
fi

if command -v kilo-entrypoint &>/dev/null; then
    # Import legacy stores, rewrite old {env:...} references, materialize the
    # runtime secret files, and refresh MCP enabled states. Idempotent.
    log "Migrating and materializing secrets..."
    if ! kilo-entrypoint secrets migrate; then
        log "Secret migration failed; refusing to start Kilo"
        exit 1
    fi
else
    log "kilo-entrypoint not found; skipping secret preparation"
fi

log "Starting kilo..."
setup_kilo_tmpdir
exec "$KILO_REAL_BIN" "$@"
