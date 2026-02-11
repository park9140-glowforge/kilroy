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

# Host Claude config: use existing login so container works in one shot.
# Default: ~/.claude (current CLI installs); fallback: ~/.config/claude, then macOS app support.
if [[ -n "${CLAUDE_CONFIG_DIR:-}" && -d "$CLAUDE_CONFIG_DIR" ]]; then
  HOST_CLAUDE_CONFIG="$CLAUDE_CONFIG_DIR"
elif [[ -d "$HOME/.claude" ]]; then
  HOST_CLAUDE_CONFIG="$HOME/.claude"
elif [[ -d "$HOME/.config/claude" ]]; then
  HOST_CLAUDE_CONFIG="$HOME/.config/claude"
elif [[ -d "$HOME/Library/Application Support/Claude" ]]; then
  HOST_CLAUDE_CONFIG="$HOME/Library/Application Support/Claude"
else
  HOST_CLAUDE_CONFIG=""
fi

# On macOS, OAuth tokens live in the Keychain, not in files. Extract them to
# .credentials.json so the Docker mount includes actual auth data.
if [[ -n "$HOST_CLAUDE_CONFIG" ]]; then
  "$SCRIPT_DIR/extract-claude-credentials.sh" "$HOST_CLAUDE_CONFIG/.credentials.json" 2>&1 || true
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

# Ensure the Kilroy source submodule is present for Docker builds.
# (Docker can't COPY an uninitialized submodule.)
if [[ -d "$REPO_ROOT/.git" ]]; then
  git submodule update --init --recursive third_party/kilroy >/dev/null 2>&1 || true
fi
# Build image locally (kilroy-dev is not on a registry; Docker would try to pull and fail)
# Rebuild if image is for wrong arch (e.g. amd64 image on arm64 host causes pull attempt)
NEED_BUILD=0
if ! docker image inspect "$IMAGE_NAME" &>/dev/null; then
  NEED_BUILD=1
elif [[ "$PLATFORM" == "linux/arm64" ]]; then
  IMG_ARCH=$(docker image inspect "$IMAGE_NAME" --format '{{.Architecture}}' 2>/dev/null || true)
  if [[ "$IMG_ARCH" != "arm64" && "$IMG_ARCH" != "aarch64" ]]; then
    echo "Image $IMAGE_NAME is $IMG_ARCH; rebuilding for $PLATFORM (this host is arm64)."
    NEED_BUILD=1
  fi
fi
if [[ "$NEED_BUILD" -eq 1 ]]; then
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

# Mount host auth to staging paths (read-only); entrypoint copies sanitized auth/config into container home
CLAUDE_MOUNT_ARGS=()
if [[ -n "$HOST_CLAUDE_CONFIG" ]]; then
  CLAUDE_MOUNT_ARGS=( -v "$HOST_CLAUDE_CONFIG:/tmp/host-claude-input:ro" )
  HOST_CLAUDE_JSON="$(dirname "$HOST_CLAUDE_CONFIG")/.claude.json"
  if [[ -f "$HOST_CLAUDE_JSON" ]]; then
    CLAUDE_MOUNT_ARGS+=( -v "$HOST_CLAUDE_JSON:/tmp/host-claude-input.json:ro" )
  fi
fi

# When using host auth, do not pass ANTHROPIC_API_KEY so Claude uses subscription (Max/Pro), not API billing
API_KEY_ARG=()
if [[ -z "$HOST_CLAUDE_CONFIG" ]] && [[ -n "${ANTHROPIC_API_KEY:-}" ]]; then
  API_KEY_ARG=( -e "ANTHROPIC_API_KEY=$ANTHROPIC_API_KEY" )
fi

docker run -it --rm \
  --platform "$PLATFORM" \
  -v "$REPO_ROOT:/workspace/project:rw" \
  -v "$VOLUME_NAME:/home/node/.claude-state:rw" \
  "${CLAUDE_MOUNT_ARGS[@]}" \
  "${API_KEY_ARG[@]}" \
  -w /workspace/project \
  "$IMAGE_NAME" \
  -i
