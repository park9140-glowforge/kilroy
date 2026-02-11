#!/bin/bash
# Copy only auth and basic config from staged host Claude dir into container home.
# Staging: host is mounted at /tmp/host-claude-input (dir) and /tmp/host-claude-input.json (file).
# Allowlist: .credentials.json (OAuth tokens), settings.json (basic prefs), .claude.json (user/config).
# Excluded: projects/, plans/, tasks/, ide/, debug/, cache/, plugins/, todos/, session-env/, etc.
set -e

NODE_HOME="${NODE_HOME:-/home/node}"
STAGING_DIR="${HOST_CLAUDE_STAGING:-/tmp/host-claude-input}"
STAGING_JSON="${HOST_CLAUDE_JSON_STAGING:-/tmp/host-claude-input.json}"
DEST_DIR="$NODE_HOME/.claude"
DEST_JSON="$NODE_HOME/.claude.json"

# Only run if staging dir or json exists (host mounted auth)
if [[ ! -d "$STAGING_DIR" ]] && [[ ! -f "$STAGING_JSON" ]]; then
  exit 0
fi

mkdir -p "$DEST_DIR"

# Allowlist: auth and basic config only (no project-specific or ephemeral data)
if [[ -d "$STAGING_DIR" ]]; then
  # .credentials.json: OAuth tokens (access + refresh). On macOS this file is created
  # by extract-claude-credentials.sh from the Keychain; on Linux it exists natively.
  if [[ -f "$STAGING_DIR/.credentials.json" ]]; then
    cp "$STAGING_DIR/.credentials.json" "$DEST_DIR/.credentials.json"
    chmod 600 "$DEST_DIR/.credentials.json"
    echo "[kilroy-dev] copied .credentials.json (OAuth tokens)" >&2
  fi
  # settings.json: basic preferences; force subscription (claudeai) not API billing (console)
  if [[ -f "$STAGING_DIR/settings.json" ]]; then
    if command -v jq >/dev/null 2>&1; then
      jq '. + {"forceLoginMethod": "claudeai"}' "$STAGING_DIR/settings.json" > "$DEST_DIR/settings.json" 2>/dev/null || cp "$STAGING_DIR/settings.json" "$DEST_DIR/"
    else
      cp "$STAGING_DIR/settings.json" "$DEST_DIR/"
    fi
  fi
fi

# .claude.json: user id and basic config (single file)
if [[ -f "$STAGING_JSON" ]]; then
  cp "$STAGING_JSON" "$DEST_JSON"
fi

chown -R node:node "$DEST_DIR" "$DEST_JSON" 2>/dev/null || true
echo "[kilroy-dev] copied sanitized auth/config from host staging into $NODE_HOME" >&2
