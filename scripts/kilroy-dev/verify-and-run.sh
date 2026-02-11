#!/usr/bin/env bash
# Start the Kilroy dev container with the project mounted; interactive shell.
# Run from repo root. If Claude Code is already logged in on the host, that
# auth is mounted so the container works in one shot. Optional: .env for
# ANTHROPIC_API_KEY (repo root or this script's directory).
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"

# Load .env from repo root or script dir (ANTHROPIC_API_KEY optional)
for f in "$REPO_ROOT/.env" "$SCRIPT_DIR/.env"; do
  if [[ -f "$f" ]]; then
    set -a
    # shellcheck source=/dev/null
    source "$f"
    set +a
    break
  fi
done

# Host Claude config: use existing login so container works in one shot
if [[ -n "${CLAUDE_CONFIG_DIR:-}" && -d "$CLAUDE_CONFIG_DIR" ]]; then
  HOST_CLAUDE_CONFIG="$CLAUDE_CONFIG_DIR"
elif [[ -d "$HOME/.config/claude" ]]; then
  HOST_CLAUDE_CONFIG="$HOME/.config/claude"
elif [[ -d "$HOME/Library/Application Support/Claude" ]]; then
  HOST_CLAUDE_CONFIG="$HOME/Library/Application Support/Claude"
else
  HOST_CLAUDE_CONFIG=""
fi

# Platform for Apple Silicon
ARCH=$(uname -m)
if [[ "$ARCH" == "arm64" || "$ARCH" == "aarch64" ]]; then
  PLATFORM="linux/arm64"
else
  PLATFORM="linux/amd64"
fi

IMAGE_NAME="kilroy-dev:latest"
VOLUME_NAME="kilroy-dev-claude-state"

cd "$REPO_ROOT"
if ! docker image inspect "$IMAGE_NAME" &>/dev/null; then
  echo "Building $IMAGE_NAME (platform=$PLATFORM)..."
  docker build --platform "$PLATFORM" -f scripts/kilroy-dev/Dockerfile -t "$IMAGE_NAME" .
fi

echo "Starting Kilroy dev container (project at /workspace/project)."
if [[ -n "$HOST_CLAUDE_CONFIG" ]]; then
  echo "Using your host Claude config (already logged in)."
else
  echo "Run 'claude auth login' once in the session if needed; session is stored in the Docker volume."
fi
echo ""

CLAUDE_MOUNT_ARGS=()
if [[ -n "$HOST_CLAUDE_CONFIG" ]]; then
  CLAUDE_MOUNT_ARGS=(-v "$HOST_CLAUDE_CONFIG:/home/node/.config/claude:rw")
fi

docker run -it --rm \
  --platform "$PLATFORM" \
  -v "$REPO_ROOT:/workspace/project:rw" \
  -v "$VOLUME_NAME:/home/node/.claude-state:rw" \
  "${CLAUDE_MOUNT_ARGS[@]}" \
  ${ANTHROPIC_API_KEY:+ -e "ANTHROPIC_API_KEY=$ANTHROPIC_API_KEY"} \
  -w /workspace/project \
  "$IMAGE_NAME" \
  -i
