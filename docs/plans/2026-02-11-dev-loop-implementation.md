# Dev Loop Pipeline Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Implement the reusable dev-loop pipeline, validation harness, Docker-in-Docker support, and `./dev` wrapper from the design in `docs/plans/2026-02-11-dev-loop-design.md`.

**Architecture:** Three-layer DOT pipeline system — project entry point sets goal via context, dev-loop runs plan/implement/test/validate cycle with loop-back, validation harness runs as child Kilroy pipeline. Docker socket mounted for DinD. Fan-out uses `component`/`tripleoctagon` shapes with a merge node to combine parallel branches.

**Tech Stack:** Kilroy attractor (DOT pipelines), Docker, Bash, Claude Code CLI

**Key Kilroy details:**
- Tool nodes: `shape=parallelogram`, `tool_command="..."`, executed via `bash -c`, default timeout 10s
- Status path: `$KILROY_STAGE_STATUS_PATH` (primary), `$KILROY_STAGE_STATUS_FALLBACK_PATH` (fallback)
- Fan-out: `shape=component`, fan-in: `shape=tripleoctagon` — fan-in picks ONE winner branch, losers in `parallel.fan_in.losers` context
- Conditional edges: `condition="outcome=success"`, `condition="outcome=retry"`
- Context propagation: `context_updates` in status.json merged into pipeline context, visible in next node's prompt Context block

**Critical design note — fan-out merge:**
Kilroy fan-in picks a WINNER branch (not merge). Since we need BOTH implementation and test code, a `merge_branches` codergen node after fan-in must `git merge` the losing branch's HEAD SHA to combine both codebases.

---

### Task 1: Docker-in-Docker — Dockerfile

**Files:**
- Modify: `scripts/kilroy-dev/Dockerfile`

**Step 1: Add Docker CLI to Dockerfile**

Add `docker.io` to the apt-get install line in the Stage 2 section (after `bsdutils util-linux`):

```dockerfile
RUN apt-get update && apt-get install -y --no-install-recommends \
    git curl ca-certificates \
    less procps sudo jq \
    bsdutils util-linux \
    docker.io \
    && rm -rf /var/lib/apt/lists/*
```

**Step 2: Verify Docker build**

Run: `docker build --no-cache -f scripts/kilroy-dev/Dockerfile -t kilroy-dev:latest .`
Expected: Build succeeds, image includes `docker` binary.

**Step 3: Commit**

```bash
git add scripts/kilroy-dev/Dockerfile
git commit -m "feat: add Docker CLI to kilroy-dev image for DinD support"
```

---

### Task 2: Docker-in-Docker — entrypoint.sh socket permissions

**Files:**
- Modify: `scripts/kilroy-dev/entrypoint.sh`

**Step 1: Add Docker socket permission fix**

Add after the `chown -R node:node "$KILROY_STATE"` block (after line 16), before the `STATE_JSON` line:

```bash
# Docker-in-Docker: if host Docker socket is mounted, give node user access
if [ -S /var/run/docker.sock ]; then
  DOCKER_GID=$(stat -c '%g' /var/run/docker.sock 2>/dev/null || stat -f '%g' /var/run/docker.sock 2>/dev/null)
  if [ -n "$DOCKER_GID" ]; then
    groupadd -g "$DOCKER_GID" dockerhost 2>/dev/null || true
    usermod -aG dockerhost node 2>/dev/null || true
    echo "[kilroy-dev] Docker socket detected, granted node user access (gid=$DOCKER_GID)" >&2
  fi
fi
```

Note: uses both Linux `stat -c` and macOS `stat -f` syntax since the container is Linux but being safe.

**Step 2: Verify entrypoint still works**

Run: `docker compose run --rm sample`
Expected: Pipeline runs as before, no errors in entrypoint output.

**Step 3: Commit**

```bash
git add scripts/kilroy-dev/entrypoint.sh
git commit -m "feat: add Docker socket permission handling in entrypoint"
```

---

### Task 3: Docker-in-Docker — docker-compose.yml socket mount

**Files:**
- Modify: `docker-compose.yml`

**Step 1: Add Docker socket volume and dev-loop service**

Add `/var/run/docker.sock` mount to both `dev` and `sample` services' volumes sections. Also add a new `dev-loop` service for running the dev loop.

In the `dev` service volumes (after the host-claude-input.json line):
```yaml
      - /var/run/docker.sock:/var/run/docker.sock
```

In the `sample` service volumes (after the host-claude-input.json line):
```yaml
      - /var/run/docker.sock:/var/run/docker.sock
```

Add a new `dev-loop` service after the `sample` service:
```yaml
  dev-loop:
    build:
      context: .
      dockerfile: scripts/kilroy-dev/Dockerfile
    image: kilroy-dev:latest
    depends_on:
      cxdb:
        condition: service_healthy
    volumes:
      - .:/workspace/project:rw
      - kilroy-dev-claude-state:/home/node/.claude-state:rw
      - kilroy-runs:/home/node/.local/state/kilroy:rw
      - ${CLAUDE_CONFIG_DIR:-${HOME}/.claude}:/tmp/host-claude-input:ro
      - ${CLAUDE_JSON_PATH:-${HOME}/.claude.json}:/tmp/host-claude-input.json:ro
      - /var/run/docker.sock:/var/run/docker.sock
    environment:
      - ANTHROPIC_API_KEY=${ANTHROPIC_API_KEY:-}
      - CLAUDE_CODE_OAUTH_TOKEN=${CLAUDE_CODE_OAUTH_TOKEN:-}
    working_dir: /workspace/project
    command: ["-c", "/workspace/project/scripts/kilroy-dev/run-dev-loop.sh"]
    profiles:
      - dev-loop
```

**Step 2: Verify docker compose config**

Run: `docker compose config --services`
Expected: Lists `cxdb`, `dev`, `sample`, `dev-loop`.

**Step 3: Commit**

```bash
git add docker-compose.yml
git commit -m "feat: mount Docker socket and add dev-loop compose service"
```

---

### Task 4: Validation harness DOT file

**Files:**
- Create: `scripts/kilroy-dev/fixtures/validation-harness.dot`

**Step 1: Write the validation harness DOT file**

```dot
digraph ValidationHarness {
  graph [
    goal="Run tests and validate coverage against the development contract",
    model_stylesheet="
      * { llm_provider: anthropic; llm_model: claude-sonnet-4-5-20250929; }
      #check_coverage { llm_model: claude-opus-4-6; }
    "
  ]

  start [shape=Mdiamond]
  exit  [shape=Msquare]

  detect_env [
    shape=box,
    auto_status=true,
    max_agent_turns=10,
    prompt="You are a build environment detector. Scan the worktree to determine:\n\n1. The programming language and framework (Go, Python, Node, Rust, etc.)\n2. The test runner command (e.g. 'go test ./...', 'pytest', 'npm test', 'vitest run')\n3. Any build steps needed before testing (e.g. 'go mod tidy', 'npm install', 'cargo build')\n4. The locations of test files and source files\n\nWrite your findings to .kilroy/env.json as:\n{\n  \"stack\": \"go\",\n  \"build_command\": \"go mod tidy\",\n  \"test_command\": \"go test -v -json ./...\",\n  \"test_files\": [\"list of test file paths\"],\n  \"source_files\": [\"list of source file paths\"]\n}\n\nUse the most verbose/machine-readable test output format available for the stack.\nDo NOT run the tests — only detect the environment."
  ]

  run_tests [
    shape=parallelogram,
    auto_status=true,
    timeout="10m",
    tool_command="bash -c 'set -euo pipefail; cd \"$KILROY_WORKTREE_DIR\"; ENV_FILE=.kilroy/env.json; if [ ! -f \"$ENV_FILE\" ]; then echo \"ERROR: .kilroy/env.json not found\" >&2; exit 1; fi; BUILD_CMD=$(jq -r \".build_command // empty\" \"$ENV_FILE\"); TEST_CMD=$(jq -r \".test_command\" \"$ENV_FILE\"); if [ -n \"$BUILD_CMD\" ] && [ \"$BUILD_CMD\" != \"null\" ]; then echo \"=== Build ===\"; eval \"$BUILD_CMD\"; fi; echo \"=== Tests ===\"; mkdir -p .kilroy; eval \"$TEST_CMD\" 2>&1 | tee .kilroy/test-output.txt; exit ${PIPESTATUS[0]}'"
  ]

  check_coverage [
    shape=box,
    auto_status=true,
    max_agent_turns=20,
    prompt="You are a test coverage auditor. Your job is to determine whether the test suite adequately covers the implementation.\n\nRead these files:\n- .kilroy/contract.md (if it exists — the development contract specifying what was built)\n- .kilroy/test-output.txt (raw test output)\n- .kilroy/env.json (environment detection results)\n\nAnalyze:\n1. Did all tests pass? List any failures with details.\n2. Does every function/method in the contract have at least one test?\n3. Does every source file that was modified have a corresponding test file?\n4. Are there any trivial tests that don't actually verify behavior?\n5. Are edge cases from the contract's behavior spec covered?\n\nWrite your findings to .kilroy/coverage-report.md with sections:\n- Test Results Summary (pass/fail counts)\n- Coverage Analysis (which functions are tested, which are not)\n- Gaps (what's missing)\n- Verdict: PASS or FAIL with reasons\n\nThen write status to $KILROY_STAGE_STATUS_PATH:\n{\n  \"status\": \"success\",\n  \"context_updates\": {\n    \"tests_passed\": true/false,\n    \"coverage_adequate\": true/false,\n    \"failing_tests\": [\"list of failing test names\"],\n    \"uncovered_functions\": [\"list of untested functions\"],\n    \"coverage_notes\": \"brief summary\"\n  }\n}\n\nSet status to 'success' if all tests pass AND coverage is adequate.\nSet status to 'fail' with failure_reason if tests fail or coverage is inadequate."
  ]

  report [
    shape=parallelogram,
    auto_status=true,
    timeout="30s",
    tool_command="bash -c 'set -euo pipefail; cd \"$KILROY_WORKTREE_DIR\"; REPORT=.kilroy/coverage-report.md; if [ ! -f \"$REPORT\" ]; then echo \"No coverage report found\"; cat > \"$KILROY_STAGE_STATUS_PATH\" <<EOFSTATUS\n{\"status\": \"fail\", \"failure_reason\": \"coverage report not generated\"}\nEOFSTATUS\nexit 0; fi; echo \"=== Validation Report ===\"; cat \"$REPORT\"; echo \"\"; echo \"Validation harness complete.\"'"
  ]

  start -> detect_env -> run_tests -> check_coverage -> report -> exit
}
```

**Step 2: Validate the DOT file**

Run: `docker compose run --rm sample -c "kilroy attractor validate --graph scripts/kilroy-dev/fixtures/validation-harness.dot"`
Expected: `ok: validation-harness.dot`

**Step 3: Commit**

```bash
git add scripts/kilroy-dev/fixtures/validation-harness.dot
git commit -m "feat: add validation harness DOT pipeline"
```

---

### Task 5: Validate script for child pipeline invocation

**Files:**
- Create: `scripts/kilroy-dev/run-validation.sh`

This script is called by the dev-loop's `validate` tool node. It runs the validation harness as a child Kilroy pipeline using the PARENT's worktree as the repo.

**Step 1: Write the validation runner script**

```bash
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

# Run the child pipeline; capture exit code
set +e
kilroy attractor run --graph "$HARNESS" --config "$CHILD_CONFIG" 2>&1
CHILD_EXIT=$?
set -e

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
CHILD_WORKTREE=$(dirname "$CHILD_FINAL")/worktree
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
  # Extract failure details from child
  FAILURE_REASON=$(jq -r '.failure_reason // "validation harness failed"' "$CHILD_FINAL")
  cat > "$STATUS_PATH" <<EOFSTATUS
{"status": "fail", "failure_reason": "$FAILURE_REASON", "context_updates": {"validation": "failed", "child_run_id": "$CHILD_RUN_ID"}}
EOFSTATUS
fi

rm -f "$CHILD_CONFIG"
echo "=== Validation complete: $CHILD_STATUS ==="
```

**Step 2: Make executable and commit**

```bash
chmod +x scripts/kilroy-dev/run-validation.sh
git add scripts/kilroy-dev/run-validation.sh
git commit -m "feat: add validation runner script for child pipeline invocation"
```

---

### Task 6: Dev loop DOT file

**Files:**
- Create: `scripts/kilroy-dev/fixtures/dev-loop.dot`

This is the core reusable pipeline. The `__GOAL__` placeholder is replaced by the `./dev` wrapper at runtime.

**Step 1: Write the dev-loop DOT file**

```dot
digraph DevLoop {
  graph [
    goal="__GOAL__",
    rankdir=TB,
    model_stylesheet="
      * { llm_provider: anthropic; llm_model: claude-sonnet-4-5-20250929; }
      #plan { llm_model: claude-opus-4-6; }
      #breakdown { llm_model: claude-opus-4-6; }
      #check { llm_model: claude-opus-4-6; }
    "
  ]

  start [shape=Mdiamond]
  exit  [shape=Msquare]

  // --- Phase 1: Goal & Planning ---

  set_goal [
    shape=box,
    auto_status=true,
    max_agent_turns=15,
    prompt="You are the GOAL ANALYST. Your job is to understand the development goal and the current project state.\n\nThe goal is: $goal\n\nScan the worktree to understand:\n1. What language/framework is this project? (Go, Python, Node, etc.)\n2. What test framework is used? (go test, pytest, vitest, etc.)\n3. What are the existing code conventions? (file organization, naming, patterns)\n4. What existing code is relevant to the goal?\n\nWrite your analysis to .kilroy/goal-analysis.md with sections:\n- Goal (restate clearly)\n- Stack (language, framework, test runner)\n- Conventions (patterns found in existing code)\n- Relevant Files (existing files that relate to the goal)\n- Scope Assessment (what needs to change)\n\nWrite status to $KILROY_STAGE_STATUS_PATH:\n{\n  \"status\": \"success\",\n  \"context_updates\": {\n    \"goal\": \"<the development goal>\",\n    \"stack\": \"<detected stack>\",\n    \"test_framework\": \"<detected test framework>\",\n    \"conventions\": \"<brief conventions summary>\"\n  }\n}"
  ]

  plan [
    shape=box,
    max_agent_turns=25,
    max_retries=3,
    prompt="You are the PLANNER (Opus). Produce a technical implementation plan for the development goal.\n\nGoal: Read from .kilroy/goal-analysis.md and the pipeline context.\n\nIf this is a RETRY iteration (check context for failure_class, failure_reason, failing_tests, suggested_fix, iteration), produce a TARGETED FIX PLAN:\n- Do NOT regenerate the entire plan\n- Address ONLY the specific failures listed in the context\n- Preserve working code from prior iterations\n- Reference the previous plan in .kilroy/plan.md and explain what changes\n\nIf this is the FIRST iteration, produce a full plan covering:\n- What files to create or modify\n- What functions/types/interfaces to implement\n- What tests to write\n- What edge cases to handle\n- What build/config changes are needed\n\nWrite the plan to .kilroy/plan.md.\n\nWrite status to $KILROY_STAGE_STATUS_PATH:\n{\n  \"status\": \"success\",\n  \"context_updates\": {\n    \"plan_summary\": \"<brief plan summary>\",\n    \"iteration\": <iteration number, 1 for first run>\n  }\n}"
  ]

  breakdown [
    shape=box,
    max_agent_turns=30,
    prompt="You are the ARCHITECT (Opus). Read .kilroy/plan.md and break it into an extremely detailed contract.\n\nThe contract MUST be detailed enough that TWO SEPARATE AGENTS — one writing implementation, one writing tests — can work in COMPLETE ISOLATION and produce compatible code.\n\nWrite .kilroy/contract.md with these exact sections:\n\n## File Manifest\nExact file paths for implementation files AND test files. Every file listed.\n\n## Interface Contracts\nEvery exported function, method, type, struct, interface with FULL signatures:\n- Parameter names and types\n- Return types\n- Error cases and error types\nWrite these as stub declarations in the target language.\n\n## Behavior Specification\nFor EACH function in the interface contracts:\n- Input -> output mappings for normal cases\n- Edge cases and their expected behavior\n- Error conditions and expected error returns\n- Any side effects (file I/O, network, state changes)\n\n## Shared Types and Constants\nAny shared data structures, enums, constants written out VERBATIM so both agents use identical definitions.\n\n## Test Matrix\nFor EACH function, list specific test cases:\n- Test name\n- Input values\n- Expected output/behavior\n- Test category (unit, integration, edge case)\n\nThe implementer will implement ONLY the code files.\nThe test writer will implement ONLY the test files.\nNeither agent sees the other's work until after both complete.\n\nWrite status to $KILROY_STAGE_STATUS_PATH:\n{\n  \"status\": \"success\",\n  \"context_updates\": {\n    \"task_count\": <number of implementation tasks>,\n    \"test_count\": <number of test cases in the matrix>\n  }\n}"
  ]

  // --- Phase 2: Parallel Implementation ---

  fanout [
    shape=component,
    label="Fan Out: Implement + Test",
    max_parallel=2
  ]

  implement [
    shape=box,
    auto_status=true,
    max_agent_turns=50,
    prompt="You are the IMPLEMENTER. You have ONE job: write implementation code.\n\nRules:\n- Read .kilroy/contract.md for your instructions\n- Write ONLY the implementation files listed in the File Manifest\n- Do NOT write ANY test files — a separate agent is writing tests from the same contract\n- Do NOT create test directories or test utilities\n- Follow the Interface Contracts EXACTLY — same function names, parameter types, return types\n- Implement the Behavior Specification completely — all normal cases, edge cases, error handling\n- Use the Shared Types and Constants VERBATIM — do not rename or restructure them\n\nIf you need to create supporting/internal functions not in the contract, that is fine, but exported interfaces MUST match exactly.\n\nAfter writing all files, verify each file compiles/parses without errors (run the appropriate check: go vet, python -m py_compile, tsc --noEmit, etc.).\n\nDo NOT run tests. Do NOT write tests. Another agent has that responsibility."
  ]

  write_tests [
    shape=box,
    auto_status=true,
    max_agent_turns=50,
    prompt="You are the TEST WRITER. You have ONE job: write test files.\n\nRules:\n- Read .kilroy/contract.md for your instructions\n- Write ONLY the test files listed in the File Manifest\n- Do NOT write ANY implementation code — a separate agent is writing implementation from the same contract\n- Do NOT create or modify source files, only test files\n- Write tests based SOLELY on the Behavior Specification and Test Matrix\n- Use the Interface Contracts to know function signatures — import and call them as specified\n- Use the Shared Types and Constants VERBATIM\n\nFor each entry in the Test Matrix, write a test that:\n- Has the exact test name specified\n- Uses the exact input values specified\n- Asserts the exact expected output/behavior specified\n- Is categorized correctly (unit, integration, edge case)\n\nAlso write:\n- Setup/teardown helpers if the test framework supports them\n- Table-driven tests where appropriate for the language\n- Clear test descriptions/names that explain what is being tested\n\nDo NOT run tests. Do NOT write implementation code. Another agent has that responsibility."
  ]

  fanin [
    shape=tripleoctagon,
    label="Fan In: Merge Implementation + Tests"
  ]

  // --- Phase 3: Merge & Validate ---

  merge_branches [
    shape=box,
    auto_status=true,
    max_agent_turns=10,
    prompt="You are the MERGE AGENT. The parallel fan-in has completed. One branch wrote implementation code, the other wrote test code. They ran in separate worktrees and only ONE branch's code is currently in the worktree.\n\nYour job: merge the OTHER branch's changes into the current worktree so we have BOTH implementation AND test code.\n\nSteps:\n1. Check the pipeline context for parallel.fan_in.losers — this contains the other branch's head_sha and worktree_dir\n2. Run: git merge --no-edit <losing_branch_head_sha>\n3. If there are merge conflicts (there shouldn't be since the branches touch different files), resolve them by keeping BOTH sides\n4. Verify that both implementation files AND test files exist in the worktree\n5. List what files came from each branch\n\nIf the merge succeeds, do nothing else — the validate step will run tests.\nIf the merge fails, describe the conflict in detail."
  ]

  validate [
    shape=parallelogram,
    timeout="15m",
    tool_command="bash -c '/workspace/project/scripts/kilroy-dev/run-validation.sh'"
  ]

  check [
    shape=box,
    max_agent_turns=15,
    prompt="You are the QUALITY GATE (Opus). Analyze the validation results and decide whether to ship or retry.\n\nRead:\n- .kilroy/test-output.txt (raw test output)\n- .kilroy/coverage-report.md (coverage analysis from validation harness)\n- .kilroy/contract.md (what was supposed to be built)\n- .kilroy/plan.md (what was planned)\n- Pipeline context for validation status, tests_passed, coverage_adequate, failing_tests, uncovered_functions\n\nDecide:\n\n1. SUCCESS — All tests pass AND coverage is adequate. Write status:\n   {\"status\": \"success\", \"context_updates\": {\"verdict\": \"ship\"}}\n\n2. RETRY — Fixable failures exist and we haven't hit max retries. Write status:\n   {\n     \"status\": \"retry\",\n     \"failure_reason\": \"<what failed>\",\n     \"context_updates\": {\n       \"failure_class\": \"test_failure|coverage_gap|interface_mismatch|build_error\",\n       \"failure_reason\": \"<detailed description>\",\n       \"failing_tests\": [\"<list of failing test names>\"],\n       \"uncovered_functions\": [\"<list of untested functions>\"],\n       \"suggested_fix\": \"<what the next plan iteration should address>\",\n       \"iteration\": <current iteration + 1>\n     }\n   }\n\n3. FAIL — Unfixable or too many retries. Write status:\n   {\"status\": \"fail\", \"failure_reason\": \"<summary of all failures across iterations>\"}\n\nWrite status to $KILROY_STAGE_STATUS_PATH.\n\nBe rigorous: a test suite that passes but only tests happy paths should be flagged as coverage_gap.\nBe practical: minor style issues are not worth a retry."
  ]

  // --- Phase 4: Land ---

  finalize [
    shape=parallelogram,
    timeout="2m",
    tool_command="bash -c '/workspace/project/scripts/kilroy-dev/finalize-run.sh'"
  ]

  // --- Edges ---

  start -> set_goal
  set_goal -> plan
  plan -> breakdown
  breakdown -> fanout

  fanout -> implement
  fanout -> write_tests

  implement -> fanin
  write_tests -> fanin

  fanin -> merge_branches
  merge_branches -> validate
  validate -> check

  check -> finalize  [condition="outcome=success"]
  check -> plan      [condition="outcome=retry", loop_restart=true]
  check -> exit      [condition="outcome=fail"]

  finalize -> exit
}
```

**Step 2: Validate the DOT file**

Run: `docker compose run --rm sample -c "kilroy attractor validate --graph scripts/kilroy-dev/fixtures/dev-loop.dot"`
Expected: `ok: dev-loop.dot`

**Step 3: Commit**

```bash
git add scripts/kilroy-dev/fixtures/dev-loop.dot
git commit -m "feat: add dev-loop DOT pipeline with parallel impl/test fan-out"
```

---

### Task 7: Finalize/landing script

**Files:**
- Create: `scripts/kilroy-dev/finalize-run.sh`

**Step 1: Write the finalize script**

```bash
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

# Find the source branch (the branch the run was started from)
# Kilroy creates run branches as: attractor/run/<run-id> from the current HEAD
# The source branch is typically main or whatever was checked out
SOURCE_BRANCH=$(git log --format='%D' HEAD | grep -oP 'origin/\K\S+' | head -1 || echo "main")
# Fallback: check if main exists
if ! git rev-parse --verify "$SOURCE_BRANCH" &>/dev/null; then
  SOURCE_BRANCH="main"
fi
echo "Source branch: $SOURCE_BRANCH"

# Read the goal from .kilroy/goal-analysis.md first line after "# Goal" or from plan
GOAL=$(head -5 .kilroy/goal-analysis.md 2>/dev/null | grep -v '^#' | grep -v '^$' | head -1 || echo "dev-loop automated change")

# Commit any uncommitted changes (merge artifacts, coverage reports)
git add -A
git diff --cached --quiet || git commit -m "dev-loop: finalize artifacts"

if [ "$STRATEGY" = "pr" ]; then
  echo "Landing strategy: PR"
  # Push run branch; PR creation would need Gogs/GitHub API
  git push origin "$RUN_BRANCH" 2>/dev/null || echo "Push failed (no remote configured)"
  cat > "$STATUS_PATH" <<EOFSTATUS
{"status": "success", "context_updates": {"landing": "pr", "branch": "$RUN_BRANCH"}}
EOFSTATUS
else
  echo "Landing strategy: squash merge"
  # Get the merge base to know what's new
  MERGE_BASE=$(git merge-base "$SOURCE_BRANCH" HEAD 2>/dev/null || git rev-parse "$SOURCE_BRANCH")

  # Switch to source branch in the main repo
  cd /workspace/project
  git checkout "$SOURCE_BRANCH" 2>/dev/null || git checkout -b "$SOURCE_BRANCH"

  # Squash merge from the run branch
  git merge --squash "$RUN_BRANCH" 2>/dev/null || {
    echo "Squash merge failed — landing as PR instead"
    git merge --abort 2>/dev/null || true
    git checkout "$RUN_BRANCH" 2>/dev/null || true
    cd "$WORKTREE"
    cat > "$STATUS_PATH" <<EOFSTATUS
{"status": "success", "context_updates": {"landing": "branch_only", "branch": "$RUN_BRANCH", "note": "squash merge failed, changes on run branch"}}
EOFSTATUS
    exit 0
  }

  git commit -m "feat: $GOAL

Automated by Kilroy dev-loop.
Run branch: $RUN_BRANCH
Artifacts: .kilroy/"

  echo "Squash merge complete on $SOURCE_BRANCH"
  cd "$WORKTREE"
  cat > "$STATUS_PATH" <<EOFSTATUS
{"status": "success", "context_updates": {"landing": "squash", "source_branch": "$SOURCE_BRANCH"}}
EOFSTATUS
fi

echo "=== Finalize complete ==="
```

**Step 2: Make executable and commit**

```bash
chmod +x scripts/kilroy-dev/finalize-run.sh
git add scripts/kilroy-dev/finalize-run.sh
git commit -m "feat: add finalize script for landing dev-loop results"
```

---

### Task 8: ./dev wrapper script

**Files:**
- Create: `dev` (at repo root)
- Create: `scripts/kilroy-dev/run-dev-loop.sh`

**Step 1: Write the run-dev-loop.sh script (runs inside container)**

```bash
#!/usr/bin/env bash
# Run the dev-loop pipeline. Used inside the container by docker compose dev-loop service.
# The goal DOT file is generated by the ./dev wrapper on the host.
set -e

cd /workspace/project
GRAPH="${1:-.kilroy/current-run.dot}"
CONFIG="${2:-run-compose.yaml}"

if [ ! -f "$GRAPH" ]; then
  echo "ERROR: Graph file not found: $GRAPH"
  echo "This script is called by the ./dev wrapper. Use: ./dev \"your goal here\""
  exit 1
fi

# Ensure at least one commit exists
if ! git rev-parse HEAD &>/dev/null; then
  git commit --allow-empty -m "Initial commit (Kilroy requires at least one)"
fi

echo "Validating graph: $GRAPH"
kilroy attractor validate --graph "$GRAPH"

echo ""
echo "Running dev-loop pipeline..."
echo "Goal: $(grep 'goal=' "$GRAPH" | head -1 | sed 's/.*goal="\(.*\)".*/\1/' | head -c 200)"
echo ""
kilroy attractor run --graph "$GRAPH" --config "$CONFIG"
```

**Step 2: Write the ./dev wrapper script (runs on host)**

```bash
#!/usr/bin/env bash
# Run the dev-loop pipeline with a goal. Usage: ./dev "Add feature X"
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$SCRIPT_DIR"

if [ -z "$1" ]; then
  echo "Usage: ./dev \"Your development goal here\""
  echo ""
  echo "Examples:"
  echo "  ./dev \"Add a healthcheck endpoint that returns the git SHA\""
  echo "  ./dev \"Fix the race condition in the message processor\""
  echo "  ./dev \"Add input validation to the API handlers\""
  exit 1
fi

GOAL="$1"

# Escape special characters for DOT file embedding
ESCAPED_GOAL=$(printf '%s' "$GOAL" | sed 's/\\/\\\\/g; s/"/\\"/g; s/\n/\\n/g')

# Generate the run-specific DOT file from the template
mkdir -p "$REPO_ROOT/.kilroy"
sed "s|__GOAL__|${ESCAPED_GOAL}|g" "$REPO_ROOT/scripts/kilroy-dev/fixtures/dev-loop.dot" > "$REPO_ROOT/.kilroy/current-run.dot"

echo "=== Dev Loop ==="
echo "Goal: $GOAL"
echo ""

# Run via docker compose
cd "$REPO_ROOT"
docker compose run --rm dev-loop

# Show results
echo ""
echo "=== Run Complete ==="
echo "View details: ./scripts/kilroy-dev/view-latest-run.sh"
```

**Step 3: Add .kilroy/ to .gitignore**

Check if .gitignore exists and add `.kilroy/` to it:

```bash
echo ".kilroy/" >> .gitignore
```

**Step 4: Make executable and commit**

```bash
chmod +x dev scripts/kilroy-dev/run-dev-loop.sh
git add dev scripts/kilroy-dev/run-dev-loop.sh .gitignore
git commit -m "feat: add ./dev wrapper and run-dev-loop entry point"
```

---

### Task 9: Update docker-compose dev-loop command

**Files:**
- Modify: `docker-compose.yml`

**Step 1: Fix dev-loop service command to pass the graph file**

The dev-loop service command should invoke run-dev-loop.sh with the generated DOT file:

```yaml
    command: ["-c", "/workspace/project/scripts/kilroy-dev/run-dev-loop.sh .kilroy/current-run.dot run-compose.yaml"]
```

This was already set in Task 3. Verify it matches.

**Step 2: Commit if changed**

```bash
git add docker-compose.yml
git commit -m "fix: ensure dev-loop compose service uses correct command"
```

---

### Task 10: Documentation — CONTRIBUTING.md

**Files:**
- Create: `CONTRIBUTING.md`

**Step 1: Write CONTRIBUTING.md**

```markdown
# Contributing

Changes to this repo go through the Kilroy dev-loop pipeline.

## Making changes

```bash
./dev "Describe what you want to build or fix"
```

That's it. The pipeline will:
1. Analyze the codebase and plan the work
2. Break the plan into a detailed contract
3. Implement code and tests in parallel (from the same contract)
4. Run tests and check coverage
5. Loop back and fix any failures (up to 3 retries)
6. Squash-merge the result onto your branch

## Writing a good goal

Be specific. The goal drives everything downstream.

- Good: "Add a /healthz endpoint that returns JSON with the git SHA and uptime"
- Good: "Fix the race condition in message processing where inbox scan overlaps with move-to-done"
- Bad: "Make it better"
- Bad: "Fix bugs"

## Prerequisites

- Docker Desktop running
- Claude Code logged in (`claude auth login` if not)
- Credentials extracted: `./scripts/kilroy-dev/extract-claude-credentials.sh`

See [docs/GETTING-STARTED.md](docs/GETTING-STARTED.md) for full setup.

## Viewing results

```bash
./scripts/kilroy-dev/view-latest-run.sh
```

## Why a pipeline?

Every change gets automated tests written from a spec (not from the implementation), coverage validation, and a clean squash merge. The pipeline catches the bugs that manual development misses.
```

**Step 2: Commit**

```bash
git add CONTRIBUTING.md
git commit -m "docs: add CONTRIBUTING.md with dev-loop workflow"
```

---

### Task 11: Documentation — Update README.md, GETTING-STARTED.md, cursor rules

**Files:**
- Modify: `README.md`
- Modify: `docs/GETTING-STARTED.md`
- Modify: `.cursor/rules/using-software-factory.mdc`
- Modify: `AGENTS.md`

**Step 1: Update README.md**

Add `./dev` as the primary workflow in Quick start section. Add after the existing quick start block:

```markdown
## Making changes

```bash
./dev "Describe your goal"
```

The dev-loop pipeline plans, implements, tests, and validates your change automatically. See [CONTRIBUTING.md](CONTRIBUTING.md).
```

**Step 2: Update GETTING-STARTED.md**

Add a "Make your first change" section after Step 4 (Verify the run):

```markdown
## 5. Make your first change

```bash
./dev "Add a hello world script at scripts/hello.sh that prints the current date"
```

This runs the full dev-loop: planning, implementation, testing, and validation. View the results with `./scripts/kilroy-dev/view-latest-run.sh`.
```

**Step 3: Update cursor rules**

Add to `.cursor/rules/using-software-factory.mdc` after the Commands table:

```markdown
## Making changes

When the user asks to implement a feature or fix a bug, guide them to use the dev-loop pipeline:

```bash
./dev "Describe the goal"
```

Do NOT make direct code changes for feature work. The dev-loop pipeline ensures automated testing and coverage validation. Direct edits bypass the test/validation cycle.

Exceptions: documentation-only changes, config tweaks, and pipeline improvements themselves can be done directly.
```

**Step 4: Update AGENTS.md**

Add dev-loop to the commands table:

```markdown
| Run dev-loop | `./dev "your goal"` |
```

**Step 5: Commit**

```bash
git add README.md docs/GETTING-STARTED.md .cursor/rules/using-software-factory.mdc AGENTS.md
git commit -m "docs: update README, getting-started, cursor rules for dev-loop workflow"
```

---

### Task 12: End-to-end validation

**Step 1: Rebuild Docker image**

Run: `docker build -f scripts/kilroy-dev/Dockerfile -t kilroy-dev:latest .`
Expected: Build succeeds with Docker CLI included.

**Step 2: Validate both DOT files**

Run: `docker compose run --rm sample -c "kilroy attractor validate --graph scripts/kilroy-dev/fixtures/dev-loop.dot && kilroy attractor validate --graph scripts/kilroy-dev/fixtures/validation-harness.dot"`
Expected: Both pass validation.

**Step 3: Test the sample pipeline still works**

Run: `docker compose run --rm sample`
Expected: Runs successfully as before.

**Step 4: Test the dev-loop with a real goal**

Run: `./dev "Add a script at scripts/hello.sh that prints 'Hello from the dev loop' and the current date"`
Expected: The pipeline runs through all phases — plan, breakdown, parallel implement+test, merge, validate, check, finalize. May take several minutes and multiple LLM calls.

**Step 5: Verify the result**

Run: `./scripts/kilroy-dev/view-latest-run.sh`
Expected: Shows all nodes with their statuses. Final status should be success.

**Step 6: Final commit**

```bash
git add -A
git commit -m "feat: dev-loop pipeline complete — validated end-to-end"
```
