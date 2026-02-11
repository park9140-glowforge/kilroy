#!/usr/bin/env bash
# Hunt down where Claude/Anthropic auth lives on this machine.
# Reports paths and file hints only; does not print token/session contents.
set -e

echo "=== Claude / Anthropic auth hunt ==="
echo ""

FOUND=0

LIST_LIMIT=20

report_dir() {
  local dir="$1"
  local desc="${2:-}"
  if [[ ! -d "$dir" ]]; then
    echo "  [absent] $dir"
    return
  fi
  echo "  [exists] $dir ${desc:+ ($desc)}"
  local count
  count=$(find "$dir" -maxdepth 3 -type f 2>/dev/null | wc -l | tr -d ' ')
  if [[ "$count" -gt 0 ]]; then
    echo "    -> $count file(s); sample (first $LIST_LIMIT):"
    find "$dir" -maxdepth 3 -type f 2>/dev/null | head -n "$LIST_LIMIT" | while read -r f; do
      size=$(stat -f "%z" "$f" 2>/dev/null || stat -c "%s" "$f" 2>/dev/null || echo "?")
      echo "       $f ($size bytes)"
    done
    if [[ "$count" -gt "$LIST_LIMIT" ]]; then
      echo "       ... and $((count - LIST_LIMIT)) more"
    fi
    FOUND=1
  else
    echo "    -> (empty or no files in first 3 levels)"
  fi
  echo ""
}

# Known candidate dirs (CLI, app, Cursor)
echo "--- Candidate config / session directories ---"
report_dir "$HOME/.claude" "default for current CLI installs"
  report_dir "$HOME/.config/claude" "legacy / XDG-style"
report_dir "$HOME/Library/Application Support/Claude" "macOS Claude app"
report_dir "$HOME/Library/Application Support/Cursor" "Cursor IDE (may hold Claude session)"

# Env / dotfiles that might set API key (we only report presence, not value)
echo "--- Environment / dotfiles (key presence only) ---"
for f in "$HOME/.env" "$HOME/.env.local" "$(cd "$(dirname "$0")/../.." && pwd)/.env"; do
  if [[ -f "$f" ]]; then
    if grep -q -i "ANTHROPIC_API_KEY\|CLAUDE.*KEY" "$f" 2>/dev/null; then
      echo "  [has key ref] $f (ANTHROPIC_API_KEY or similar present)"
      FOUND=1
    else
      echo "  [exists] $f (no ANTHROPIC_API_KEY seen)"
    fi
  else
    echo "  [absent] $f"
  fi
done
echo ""

# Where does the `claude` binary look? (if in PATH)
echo "--- Claude CLI binary ---"
CLAUDE_BIN=""
if command -v claude &>/dev/null; then
  CLAUDE_BIN=$(command -v claude)
  echo "  [found] $CLAUDE_BIN"
  # npm global root might hint at config location
  if [[ "$CLAUDE_BIN" == *"/node_modules"* ]]; then
    echo "    (npm/node package)"
  fi
else
  echo "  [not in PATH] claude"
fi
echo ""

# Summary
echo "=== Summary ==="
if [[ $FOUND -eq 1 ]]; then
  if [[ -d "$HOME/.claude" ]]; then
    echo "AUTH LOCATION: $HOME/.claude"
    echo "  (CLI/session dir with settings and project data; verify-and-run.sh already checks this first.)"
  fi
  echo ""
  echo "verify-and-run.sh and docker-compose default to ~/.claude; no .env change needed."
else
  echo "No obvious auth dirs with files or key refs were found. You may be logged in only inside Cursor;"
  echo "run 'claude auth login' in the dev container to create a session in the volume."
fi
