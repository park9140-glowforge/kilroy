#!/bin/bash
# Persist Claude Code theme and preferences (~/.claude.json, ~/.claude/) via volume at $HOME/.claude-state.
# Host auth is mounted at staging paths and copied in sanitized (auth + basic config only); no direct mount of project data.
# Run as root so we can create and chown the volume dirs (Docker volumes are root-owned); then drop to node.
set -e
NODE_HOME="/home/node"
STATE_DIR="$NODE_HOME/.claude-state"
echo "[kilroy-dev] entrypoint: starting (user=$(whoami))" >&2

mkdir -p "$STATE_DIR/.claude"
chown -R node:node "$STATE_DIR"

# Cursor state volume (Cursor CLI stores config/auth under ~/.cursor).
CURSOR_STATE="$NODE_HOME/.cursor"
mkdir -p "$CURSOR_STATE"
chown -R node:node "$CURSOR_STATE"

# Docker-in-Docker: if host Docker socket is mounted, give node user access
if [ -S /var/run/docker.sock ]; then
  DOCKER_GID=$(stat -c '%g' /var/run/docker.sock 2>/dev/null || stat -f '%g' /var/run/docker.sock 2>/dev/null)
  if [ -n "$DOCKER_GID" ]; then
    groupadd -g "$DOCKER_GID" dockerhost 2>/dev/null || true
    usermod -aG dockerhost node 2>/dev/null || true
    echo "[kilroy-dev] Docker socket detected, granted node user access (gid=$DOCKER_GID)" >&2
  fi
fi

# Kilroy logs volume (docker-compose: kilroy-runs at /home/node/.local/state/kilroy)
KILROY_STATE="$NODE_HOME/.local/state/kilroy"
mkdir -p "$KILROY_STATE"
chown -R node:node "$KILROY_STATE"

STATE_JSON="$STATE_DIR/.claude.json"
backup=$(ls -t "$STATE_DIR/.claude.json.backup."* 2>/dev/null | head -1)
if [[ -n "${backup:-}" && -f "$backup" ]]; then
  cp "$backup" "$STATE_JSON"
  chown node:node "$STATE_JSON"
elif [[ ! -f "$STATE_JSON" ]]; then
  echo '{"theme":"dark"}' > "$STATE_JSON"
  chown node:node "$STATE_JSON"
fi

# Copy sanitized auth from host staging; script lives on mounted project so no image rebuild needed
COPY_SCRIPT="/workspace/project/scripts/kilroy-dev/copy-and-sanitize-claude-auth.sh"
if [[ -f "$COPY_SCRIPT" ]]; then
  bash "$COPY_SCRIPT"
fi

# Copy minimal Cursor CLI config from host staging (read-only mount).
CURSOR_COPY_SCRIPT="/workspace/project/scripts/kilroy-dev/copy-and-sanitize-cursor-auth.sh"
if [[ -f "$CURSOR_COPY_SCRIPT" ]]; then
  bash "$CURSOR_COPY_SCRIPT"
fi

# If no host auth was staged, symlink state into home so theme/prefs still work
if [[ ! -e "$NODE_HOME/.claude.json" ]]; then
  ln -sf "$STATE_DIR/.claude.json" "$NODE_HOME/.claude.json" 2>/dev/null || true
fi
if [[ ! -e "$NODE_HOME/.claude" ]] && [[ ! -d "$NODE_HOME/.claude" ]]; then
  ln -sf "$STATE_DIR/.claude" "$NODE_HOME/.claude" 2>/dev/null || true
fi
chown -h node:node "$NODE_HOME/.claude.json" "$NODE_HOME/.claude" 2>/dev/null || true

# When host auth was staged and copied, run node user with a minimal env so no API key can leak.
# Claude uses subscription (Max/Pro) only when ANTHROPIC_API_KEY is unset; env -i guarantees that.
# Preserve CLAUDE_CODE_OAUTH_TOKEN if set (alternative auth for headless/CI use).
if [[ -d /tmp/host-claude-input ]] || [[ -f /tmp/host-claude-input.json ]]; then
  echo "[kilroy-dev] entrypoint: state ready, execing shell as node (subscription billing)" >&2
  OAUTH_ARG=()
  if [[ -n "${CLAUDE_CODE_OAUTH_TOKEN:-}" ]]; then
    OAUTH_ARG=(CLAUDE_CODE_OAUTH_TOKEN="$CLAUDE_CODE_OAUTH_TOKEN")
  fi
  CURSOR_KEY_ARG=()
  if [[ -n "${CURSOR_API_KEY:-}" ]]; then
    CURSOR_KEY_ARG=(CURSOR_API_KEY="$CURSOR_API_KEY")
  fi
  exec env -i HOME="$NODE_HOME" PATH="/usr/local/bin:/usr/bin:/bin" TERM="${TERM:-dumb}" \
    "${OAUTH_ARG[@]}" \
    "${CURSOR_KEY_ARG[@]}" \
    /usr/sbin/runuser -u node -- /bin/bash "$@"
fi

echo "[kilroy-dev] entrypoint: state ready, execing shell as node" >&2
exec runuser -u node -- env HOME="$NODE_HOME" /bin/bash "$@"
