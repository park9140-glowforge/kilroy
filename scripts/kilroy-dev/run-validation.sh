#!/usr/bin/env bash
# Run the validation harness as a child Kilroy pipeline.
# Called from a parent pipeline's tool node — $KILROY_WORKTREE_DIR is the parent's worktree.
# The child pipeline runs against the parent's worktree (which has implementation + test code committed).
set -euo pipefail

WORKTREE="${KILROY_WORKTREE_DIR:-$(pwd)}"
HARNESS="/workspace/project/scripts/kilroy-dev/fixtures/validation-harness.dot"
MODELDB="/workspace/project/scripts/kilroy-dev/modeldb/openrouter_models.json"
STATUS_PATH="${KILROY_STAGE_STATUS_PATH:-$WORKTREE/status.json}"

# Generate a child-specific config pointing to the parent's worktree
CHILD_CONFIG=$(mktemp /tmp/validation-config-XXXX.yaml)
cat > "$CHILD_CONFIG" <<EOF
version: 1
repo:
  path: $WORKTREE
cxdb:
  binary_addr: cxdb:9009
  http_base_url: http://cxdb:9010
  autostart:
    enabled: false
llm:
  cli_profile: real
  providers:
    anthropic:
      backend: cli
modeldb:
  openrouter_model_info_path: $MODELDB
  openrouter_model_info_update_policy: pinned
git:
  require_clean: false
  run_branch_prefix: attractor/validation
  commit_per_node: true
runtime_policy:
  stage_timeout_ms: 0
  stall_timeout_ms: 600000
  stall_check_interval_ms: 5000
  max_llm_retries: 6
preflight:
  prompt_probes:
    enabled: false
EOF

echo "=== Running validation harness ==="
echo "Worktree: $WORKTREE"
echo "Config: $CHILD_CONFIG"

# Heartbeat: print a dot every 60s to prevent the parent stall watchdog from killing us.
# The child kilroy run can take 10+ minutes with multiple LLM calls.
(while true; do sleep 60; echo "[validation-heartbeat] still running..."; done) &
HEARTBEAT_PID=$!
trap "kill $HEARTBEAT_PID 2>/dev/null" EXIT

# Run the child pipeline; capture exit code
set +e
kilroy attractor run --graph "$HARNESS" --config "$CHILD_CONFIG" 2>&1
CHILD_EXIT=$?
set -e

kill $HEARTBEAT_PID 2>/dev/null || true

# Find the child's final.json (most recent run)
RUNS_DIR="$HOME/.local/state/kilroy/attractor/runs"
CHILD_FINAL=$(ls -t "$RUNS_DIR"/*/final.json 2>/dev/null | head -1)

if [ -z "$CHILD_FINAL" ]; then
  echo "ERROR: No child run final.json found"
  cat > "$STATUS_PATH" <<EOFSTATUS
{"status": "fail", "failure_reason": "validation harness produced no final.json", "context_updates": {"validation": "error"}}
EOFSTATUS
  exit 0
fi

CHILD_STATUS=$(jq -r '.status' "$CHILD_FINAL")
CHILD_RUN_ID=$(jq -r '.run_id' "$CHILD_FINAL")
echo "Child run: $CHILD_RUN_ID, status: $CHILD_STATUS"

# Copy child artifacts into parent worktree for the check node to read
CHILD_RUN_DIR=$(dirname "$CHILD_FINAL")
CHILD_WORKTREE="$CHILD_RUN_DIR/worktree"
for f in .kilroy/test-output.txt .kilroy/coverage-report.md .kilroy/test-results.json .kilroy/env.json; do
  if [ -f "$CHILD_WORKTREE/$f" ]; then
    mkdir -p "$WORKTREE/$(dirname "$f")"
    cp "$CHILD_WORKTREE/$f" "$WORKTREE/$f"
  fi
done

if [ "$CHILD_STATUS" = "success" ]; then
  cat > "$STATUS_PATH" <<EOFSTATUS
{"status": "success", "context_updates": {"validation": "passed", "child_run_id": "$CHILD_RUN_ID"}}
EOFSTATUS
else
  FAILURE_REASON=$(jq -r '.failure_reason // "validation harness failed"' "$CHILD_FINAL")
  cat > "$STATUS_PATH" <<EOFSTATUS
{"status": "fail", "failure_reason": "$FAILURE_REASON", "context_updates": {"validation": "failed", "child_run_id": "$CHILD_RUN_ID"}}
EOFSTATUS
fi

rm -f "$CHILD_CONFIG"
echo "=== Validation complete: $CHILD_STATUS ==="
