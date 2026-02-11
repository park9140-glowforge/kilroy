#!/bin/bash
# Persist Claude Code theme and preferences (~/.claude.json, ~/.claude/) via volume at $HOME/.claude-state.
# Run as root so we can create and chown the volume dirs (Docker volumes are root-owned); then drop to node.
set -e
NODE_HOME="/home/node"
STATE_DIR="$NODE_HOME/.claude-state"
echo "[kilroy-dev] entrypoint: starting (user=$(whoami))" >&2

mkdir -p "$STATE_DIR/.claude"
chown -R node:node "$STATE_DIR"

STATE_JSON="$STATE_DIR/.claude.json"
backup=$(ls -t "$STATE_DIR/.claude.json.backup."* 2>/dev/null | head -1)
if [[ -n "${backup:-}" && -f "$backup" ]]; then
  cp "$backup" "$STATE_JSON"
  chown node:node "$STATE_JSON"
elif [[ ! -f "$STATE_JSON" ]]; then
  echo '{"theme":"dark"}' > "$STATE_JSON"
  chown node:node "$STATE_JSON"
fi

ln -sf "$STATE_DIR/.claude.json" "$NODE_HOME/.claude.json"
ln -sf "$STATE_DIR/.claude" "$NODE_HOME/.claude"
chown -h node:node "$NODE_HOME/.claude.json" "$NODE_HOME/.claude" 2>/dev/null || true

echo "[kilroy-dev] entrypoint: state ready, execing shell as node" >&2
exec runuser -u node -- env HOME="$NODE_HOME" /bin/bash "$@"
