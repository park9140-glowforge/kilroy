#!/usr/bin/env bash
# Land the dev-loop results back on the source branch.
# Called from the dev-loop's finalize tool node.
set -euo pipefail

WORKTREE="${KILROY_WORKTREE_DIR:-$(pwd)}"
STATUS_PATH="${KILROY_STAGE_STATUS_PATH:-$WORKTREE/status.json}"
STRATEGY="${KILROY_LANDING_STRATEGY:-squash}"

cd "$WORKTREE"

RUN_BRANCH=$(git branch --show-current)
echo "Run branch: $RUN_BRANCH"

# Find the source branch (the branch the run was started from).
# The run branch is attractor/run/<id>; the source is typically main.
SOURCE_BRANCH="main"
for candidate in main master; do
  if git rev-parse --verify "$candidate" &>/dev/null; then
    SOURCE_BRANCH="$candidate"
    break
  fi
done
echo "Source branch: $SOURCE_BRANCH"

# Read the goal from .kilroy/goal-analysis.md
GOAL=$(head -20 .kilroy/goal-analysis.md 2>/dev/null | grep -v '^#' | grep -v '^$' | head -1 || echo "dev-loop automated change")

# Commit any uncommitted changes (merge artifacts, coverage reports)
git add -A
git diff --cached --quiet || git commit -m "dev-loop: finalize artifacts"

if [ "$STRATEGY" = "pr" ]; then
  echo "Landing strategy: PR"
  git push origin "$RUN_BRANCH" 2>/dev/null || echo "Push failed (no remote configured)"
  cat > "$STATUS_PATH" <<EOFSTATUS
{"status": "success", "context_updates": {"landing": "pr", "branch": "$RUN_BRANCH"}}
EOFSTATUS
else
  echo "Landing strategy: squash merge"

  # Switch to source branch in the main repo
  cd /workspace/project
  git checkout "$SOURCE_BRANCH" 2>/dev/null || git checkout -b "$SOURCE_BRANCH"

  # Squash merge from the run branch
  if git merge --squash "$RUN_BRANCH" 2>/dev/null; then
    git commit -m "feat: $GOAL

Automated by Kilroy dev-loop.
Run branch: $RUN_BRANCH
Artifacts: .kilroy/"

    echo "Squash merge complete on $SOURCE_BRANCH"
    cd "$WORKTREE"
    cat > "$STATUS_PATH" <<EOFSTATUS
{"status": "success", "context_updates": {"landing": "squash", "source_branch": "$SOURCE_BRANCH"}}
EOFSTATUS
  else
    echo "Squash merge failed — leaving changes on run branch"
    git merge --abort 2>/dev/null || true
    git checkout "$RUN_BRANCH" 2>/dev/null || true
    cd "$WORKTREE"
    cat > "$STATUS_PATH" <<EOFSTATUS
{"status": "success", "context_updates": {"landing": "branch_only", "branch": "$RUN_BRANCH", "note": "squash merge failed, changes on run branch"}}
EOFSTATUS
  fi
fi

echo "=== Finalize complete ==="
