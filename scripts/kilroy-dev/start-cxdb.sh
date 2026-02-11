#!/usr/bin/env bash
# Start CXDB on the host so the Kilroy dev container can reach it via host.docker.internal.
# Run from anywhere. Binary :9009, HTTP :9010.
#
# Easiest: from repo root run "docker compose up -d" to build and start CXDB (see docker-compose.yml).
# Or build CXDB manually and tag it:
#   git clone https://github.com/strongdm/cxdb.git && cd cxdb && docker build -t cxdb/cxdb:latest .
# Then run this script. Or set KILROY_CXDB_IMAGE to your image name.
set -e

CONTAINER_NAME="${KILROY_CXDB_CONTAINER_NAME:-kilroy-cxdb}"
DATA_DIR="${KILROY_CXDB_DATA_DIR:-$HOME/.local/state/kilroy/cxdb}"
IMAGE="${KILROY_CXDB_IMAGE:-cxdb/cxdb:latest}"

mkdir -p "$DATA_DIR"

if docker inspect "$CONTAINER_NAME" &>/dev/null; then
  state=$(docker inspect -f '{{.State.Status}}' "$CONTAINER_NAME")
  case "$state" in
    running) echo "CXDB already running ($CONTAINER_NAME). Binary: 127.0.0.1:9009 HTTP: http://127.0.0.1:9010"; exit 0 ;;
    exited|created) docker start "$CONTAINER_NAME" >/dev/null; echo "CXDB started ($CONTAINER_NAME)."; exit 0 ;;
    *) echo "Unexpected state for $CONTAINER_NAME: $state" >&2; exit 1 ;;
  esac
fi

if ! docker image inspect "$IMAGE" &>/dev/null; then
  echo "Image $IMAGE not found. From repo root run: docker compose up -d"
  echo "  (builds CXDB from GitHub and starts it)."
  echo "Or build manually: git clone https://github.com/strongdm/cxdb.git && cd cxdb && docker build -t cxdb/cxdb:latest ."
  echo "Or set KILROY_CXDB_IMAGE to your CXDB image."
  exit 1
fi

echo "Starting CXDB ($CONTAINER_NAME)..."
docker run -d \
  --name "$CONTAINER_NAME" \
  -p 9009:9009 -p 9010:9010 \
  -e CXDB_BIND=0.0.0.0:9009 \
  -e CXDB_HTTP_BIND=0.0.0.0:9010 \
  -e CXDB_DATA_DIR=/data \
  -v "$DATA_DIR:/data" \
  "$IMAGE"

echo "CXDB ready. Binary: 127.0.0.1:9009  HTTP: http://127.0.0.1:9010"
echo "From the dev container use host.docker.internal:9009 and http://host.docker.internal:9010"
