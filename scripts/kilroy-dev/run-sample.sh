#!/usr/bin/env bash
# Run the sample Kilroy pipeline. Use this *inside* the dev container (after verify-and-run.sh).
# On the host, start CXDB first: ./scripts/kilroy-dev/start-cxdb.sh
set -e

cd /workspace/project
GRAPH="${1:-scripts/kilroy-dev/fixtures/sample-pipeline.dot}"
CONFIG="${2:-run.yaml}"

# Kilroy requires at least one commit (git rev-parse HEAD). Create an empty initial commit if needed.
if ! git rev-parse HEAD &>/dev/null; then
  echo "Repo has no commits; creating initial commit (Kilroy requires at least one)."
  git commit --allow-empty -m "Initial commit (Kilroy requires at least one)"
fi

echo "Validating graph: $GRAPH"
kilroy attractor validate --graph "$GRAPH"

echo ""
echo "Running pipeline (graph=$GRAPH config=$CONFIG)..."
kilroy attractor run --graph "$GRAPH" --config "$CONFIG"
