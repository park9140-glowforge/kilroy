#!/usr/bin/env bash
# Run the sample Kilroy pipeline. Used inside the dev container or by docker compose sample service.
set -e

cd /workspace/project
GRAPH="${1:-scripts/kilroy-dev/fixtures/sample-pipeline.dot}"
CONFIG="${2:-run.yaml}"

# Hint if Claude auth dir is empty (wrong or missing mount → "Not logged in" later)
AUTH_DIR="${HOME:-/home/node}/.claude"
if [[ ! -d "$AUTH_DIR" ]] || [[ -z "$(ls -A "$AUTH_DIR" 2>/dev/null)" ]]; then
  echo "WARNING: $AUTH_DIR is missing or empty; the noop step may fail with 'Not logged in'."
  echo "  On your host, add to .env (repo root): CLAUDE_CONFIG_DIR=/full/path/to/your/.claude"
  echo "  Example: CLAUDE_CONFIG_DIR=$HOME/.claude   (use the full path, e.g. /Users/you/.claude)"
  echo ""
fi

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
