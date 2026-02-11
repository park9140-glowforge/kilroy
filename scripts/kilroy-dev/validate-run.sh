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

# Ensure the Kilroy source submodule is present for Docker builds.
# (Docker can't COPY an uninitialized submodule.)
if [[ -d "$REPO_ROOT/.git" ]]; then
  git submodule update --init --recursive third_party/kilroy >/dev/null 2>&1 || true
fi
# Build if missing or wrong arch (e.g. amd64 image on arm64 host causes pull attempt)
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

echo "Running container checks..."
docker run --rm \
  --platform "$PLATFORM" \
  -v "$REPO_ROOT:/workspace/project:ro" \
  -w /workspace/project \
  "$IMAGE_NAME" \
  -c "command -v kilroy >/dev/null && kilroy --version && command -v claude >/dev/null && echo claude: ok || true"

echo ""
echo "All checks passed."
