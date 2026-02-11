#!/usr/bin/env bash
# Start CXDB (if needed), then run the sample Kilroy pipeline inside the dev container.
# Run from repo root. Requires Docker and (for Claude) host auth or ANTHROPIC_API_KEY.
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"

# Start CXDB on the host so the container can reach it
"$SCRIPT_DIR/start-cxdb.sh"

# Load .env and detect host Claude config (same as verify-and-run.sh)
for f in "$REPO_ROOT/.env" "$SCRIPT_DIR/.env"; do
  if [[ -f "$f" ]]; then
    set -a
    # shellcheck source=/dev/null
    source "$f"
    set +a
    break
  fi
done

HOST_CLAUDE_CONFIG=""
if [[ -n "${CLAUDE_CONFIG_DIR:-}" && -d "$CLAUDE_CONFIG_DIR" ]]; then
  HOST_CLAUDE_CONFIG="$CLAUDE_CONFIG_DIR"
elif [[ -d "$HOME/.config/claude" ]]; then
  HOST_CLAUDE_CONFIG="$HOME/.config/claude"
elif [[ -d "$HOME/Library/Application Support/Claude" ]]; then
  HOST_CLAUDE_CONFIG="$HOME/Library/Application Support/Claude"
fi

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

CLAUDE_MOUNT_ARGS=()
[[ -n "$HOST_CLAUDE_CONFIG" ]] && CLAUDE_MOUNT_ARGS=(-v "$HOST_CLAUDE_CONFIG:/home/node/.config/claude:rw")

echo "Running sample pipeline in container..."
docker run --rm \
  --platform "$PLATFORM" \
  -v "$REPO_ROOT:/workspace/project:rw" \
  -v "$VOLUME_NAME:/home/node/.claude-state:rw" \
  "${CLAUDE_MOUNT_ARGS[@]}" \
  ${ANTHROPIC_API_KEY:+ -e "ANTHROPIC_API_KEY=$ANTHROPIC_API_KEY"} \
  -w /workspace/project \
  "$IMAGE_NAME" \
  -c "/workspace/project/scripts/kilroy-dev/run-sample.sh"
