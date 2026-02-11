#!/usr/bin/env bash
# Extract Claude Code OAuth credentials from macOS Keychain to .credentials.json.
# On macOS, Claude Code stores OAuth tokens in the system Keychain (service
# "Claude Code-credentials"), NOT in files. Docker containers can't access the
# host Keychain, so we extract to the file-based format that Claude Code uses
# on Linux: ~/.claude/.credentials.json
#
# This script is safe to run repeatedly; it overwrites the file each time so
# the token stays fresh (access tokens expire every ~8-12 hours).
#
# Usage: ./extract-claude-credentials.sh [dest-file]
#   dest-file defaults to ~/.claude/.credentials.json
set -e

if [[ "$(uname)" != "Darwin" ]]; then
  # Linux already uses file-based credentials; nothing to extract.
  exit 0
fi

DEST="${1:-${HOME}/.claude/.credentials.json}"

CRED=$(security find-generic-password -s "Claude Code-credentials" -w 2>/dev/null || true)
if [[ -z "$CRED" ]]; then
  echo "[extract-claude-credentials] No 'Claude Code-credentials' entry in macOS Keychain." >&2
  echo "  Run 'claude auth login' on the host first." >&2
  exit 1
fi

# Validate it looks like JSON before writing
if ! echo "$CRED" | jq empty 2>/dev/null; then
  echo "[extract-claude-credentials] Keychain value is not valid JSON; skipping." >&2
  exit 1
fi

mkdir -p "$(dirname "$DEST")"
echo "$CRED" > "$DEST"
chmod 600 "$DEST"
echo "[extract-claude-credentials] Wrote credentials to $DEST" >&2
