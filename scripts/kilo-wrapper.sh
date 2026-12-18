#!/bin/bash
# Wrapper script that prepares secret files and MCP state before exec-ing the
# real kilo binary.
#
# Secrets are stored encrypted in the volume and materialized to
# /run/kilo/secrets for kilo.jsonc {file:...} references. They are never
# exported into the Kilo process environment.

log() {
    echo "[kilo-wrapper] $*" >&2
}

# Allow the test harness to substitute a fake binary.
KILO_REAL_BIN="${KILO_REAL_BIN:-/usr/local/bin/kilo-real}"

# Check if we need to skip secret preparation (e.g., if called from
# kilo-entrypoint for an emergency/internal command).
if [ "$1" = "--no-token-load" ]; then
    shift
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
exec "$KILO_REAL_BIN" "$@"
