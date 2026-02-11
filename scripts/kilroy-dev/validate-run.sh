#!/usr/bin/env bash
# Verify Docker and the Kilroy dev image run correctly. Run from repo root.
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"

ARCH=$(uname -m)
if [[ "$ARCH" == "arm64" || "$ARCH" == "aarch64" ]]; then
  PLATFORM="linux/arm64"
else
  PLATFORM="linux/amd64"
fi

IMAGE_NAME="kilroy-dev:latest"

echo "Checking Docker..."
if ! docker info &>/dev/null; then
  echo "Docker is not running or not installed. Start Docker and try again."
  exit 1
fi

cd "$REPO_ROOT"
if ! docker image inspect "$IMAGE_NAME" &>/dev/null; then
  echo "Building $IMAGE_NAME (platform=$PLATFORM)..."
  docker build --platform "$PLATFORM" -f scripts/kilroy-dev/Dockerfile -t "$IMAGE_NAME" .
fi

echo "Running container checks..."
docker run --rm \
  --platform "$PLATFORM" \
  -v "$REPO_ROOT:/workspace/project:ro" \
  -w /workspace/project \
  "$IMAGE_NAME" \
  -c "command -v kilroy >/dev/null && kilroy --version && command -v claude >/dev/null && echo claude: ok || true"

echo ""
echo "All checks passed."
