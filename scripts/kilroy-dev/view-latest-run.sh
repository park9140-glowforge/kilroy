#!/usr/bin/env bash
# Print the latest Kilroy run's summary and node outputs. Run from repo root.
# Requires: docker compose (dev/sample use the kilroy-runs volume).
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
RUNS_DIR="/home/node/.local/state/kilroy/attractor/runs"

cd "$REPO_ROOT"
docker compose run --rm dev -c "
  if ! [ -d '$RUNS_DIR' ] || [ -z \"\$(ls -A '$RUNS_DIR' 2>/dev/null)\" ]; then
    echo 'No runs found. Run: docker compose run --rm sample'
    exit 1
  fi
  LATEST=\$(ls -t '$RUNS_DIR' | head -1)
  ROOT='$RUNS_DIR'/\$LATEST
  echo '=== Run ID ==='
  echo \$LATEST
  echo ''
  echo '=== Run summary (node status) ==='
  for node in start noop exit; do
    if [ -f \"\$ROOT/\$node/status.json\" ]; then
      status=\$(jq -r '.status' \"\$ROOT/\$node/status.json\" 2>/dev/null || echo '?')
      reason=\$(jq -r '.failure_reason // empty' \"\$ROOT/\$node/status.json\" 2>/dev/null)
      [ -n \"\$reason\" ] && echo \"  \$node: \$status (\$reason)\" || echo \"  \$node: \$status\"
    fi
  done
  echo ''
  echo '=== final.json ==='
  cat \"\$ROOT/final.json\" 2>/dev/null || echo '(no final.json)'
  echo ''
  for node in start noop exit; do
    if [ -d \"\$ROOT/\$node\" ]; then
      echo \"=== Node: \$node ===\"
      [ -f \"\$ROOT/\$node/prompt.md\" ] && echo '--- prompt.md ---' && cat \"\$ROOT/\$node/prompt.md\"
      [ -f \"\$ROOT/\$node/response.md\" ] && echo '--- response.md ---' && cat \"\$ROOT/\$node/response.md\"
      [ -f \"\$ROOT/\$node/status.json\" ] && echo '--- status.json ---' && cat \"\$ROOT/\$node/status.json\"
      echo ''
    fi
  done
  echo '=== All run files ==='
  find \"\$ROOT\" -type f | head -40
"
