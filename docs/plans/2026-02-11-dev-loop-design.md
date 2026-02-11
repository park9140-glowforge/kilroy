# Dev Loop Pipeline Design

**Date:** 2026-02-11
**Status:** Draft

## Overview

A reusable Kilroy pipeline that takes a development goal, plans the work, implements code and tests in parallel, validates through a child pipeline, and loops back on failure. The result is squash-merged or PR'd back to the source branch.

## Architecture

Three layers:

1. **Project Entry Point** — A thin DOT file per project. Sets the goal and project-specific context via a `set_goal` node that writes `context_updates`. Then the dev loop takes over.
2. **Dev Loop** (`dev-loop.dot`) — The reusable core. All nodes read the goal from Kilroy's pipeline context.
3. **Validation Harness** (`validation-harness.dot`) — A separate reusable pipeline invoked by the dev loop. Runs tests, checks coverage, writes a structured pass/fail report.

### File Layout

```
scripts/kilroy-dev/fixtures/
  dev-loop.dot              # Reusable dev cycle
  validation-harness.dot    # Reusable test/coverage checker
  sample-pipeline.dot       # Existing sample (keep as-is)
  example-goal.dot          # Example project entry point
```

## Dev Loop Pipeline Flow

```
start -> set_goal -> plan <---------------------+
                       |                         |
                   breakdown                     |
                       |                         |
                +------+------+                  |
            implement    write_tests             |
                +------+------+                  |
                    fan_in                        |
                       |                         |
                   validate (child pipeline)     |
                       |                         |
                     check --(retry)-------------+
                       | (success)
                    finalize
                       |
                      exit
```

### Node Details

**`set_goal`** (box/codergen, Sonnet) — Reads the graph `goal` attribute and worktree contents. Writes `context_updates` with:
- `goal`: the development objective
- `stack`: detected language/framework
- `test_framework`: detected test runner
- `conventions`: patterns found in existing code

**`plan`** (box/codergen, Opus) — Given the goal and any prior failure context (on loop-back), produces a technical plan. Writes `.kilroy/plan.md`. On first pass: greenfield planning. On loop-back: receives `failure_reason`, `failing_tests`, `suggested_fix` from context and produces a targeted fix plan. Writes `context_updates` with `plan_summary`.

**`breakdown`** (box/codergen, Opus) — Reads `.kilroy/plan.md` and produces `.kilroy/contract.md` containing:
- **File manifest** — Exact file paths to create/modify, for both implementation and tests
- **Interface contracts** — Every exported function/method/type with full signatures, parameter types, return types, and error cases as stub declarations
- **Behavior spec per function** — Input/output mappings, edge cases, error conditions
- **Shared constants/types** — Shared data structures written out verbatim
- **Test matrix** — For each function: specific test cases (name, input, expected output)

The contract must be detailed enough that two agents working in complete isolation produce compatible code.

**`implement`** (box/codergen, Sonnet) — Fan-out branch 1. Reads `.kilroy/contract.md`, writes implementation code. Prompt includes:

> "You are the IMPLEMENTER. Write ONLY implementation code. Do NOT write any tests -- a separate agent is writing tests from the same contract. Follow the interface contracts in `.kilroy/contract.md` exactly. Do not deviate from the specified function signatures, file paths, or types."

Reports `changed_files` in `context_updates`.

**`write_tests`** (box/codergen, Sonnet) — Fan-out branch 2. Reads `.kilroy/contract.md`, writes test files. Prompt includes:

> "You are the TEST WRITER. Write ONLY test files. Do NOT write any implementation code -- a separate agent is writing implementation from the same contract. Write tests based SOLELY on the behavior spec in `.kilroy/contract.md`. Do not assume implementation details beyond the interface contracts."

Reports `test_files` in `context_updates`.

**`fan_in`** (tripleoctagon) — Waits for both `implement` and `write_tests`. Aggregates context so `validate` sees both `changed_files` and `test_files`.

**`validate`** (parallelogram/tool) — Runs the child validation harness:
```bash
kilroy attractor run --graph scripts/kilroy-dev/fixtures/validation-harness.dot --config run-compose.yaml
```
Reads child's `final.json`, propagates pass/fail to `context_updates`.

**`check`** (box/codergen, Opus) — Analyzes validation results. Reads `.kilroy/test-output.txt`, `.kilroy/coverage-report.md`, current `plan.md` and `contract.md`. Writes one of three outcomes:

| Status | Meaning | Route |
|--------|---------|-------|
| `success` | Tests pass, coverage adequate | -> `finalize` |
| `retry` | Fixable failures identified | -> `plan` (loop back) |
| `fail` | Unfixable or max retries exhausted | -> `exit` |

On `retry`, writes `context_updates`:
- `failure_class`: `test_failure`, `coverage_gap`, `interface_mismatch`, or `build_error`
- `failure_reason`: human-readable summary
- `failing_tests`: list of failing test names/files
- `uncovered_functions`: functions without coverage
- `suggested_fix`: what the next plan should address
- `iteration`: counter (1, 2, 3...)

Max retries: 3 on `check` node (4 total attempts).

**`finalize`** (parallelogram/tool) — Lands the code on the source branch. Configurable via `landing_strategy` graph attribute:
- `squash` (default): squash-merges the run branch onto the source branch with a summary commit message
- `pr`: pushes the run branch and creates a PR via Gogs/GitHub API

**`exit`** (Msquare) — Terminal node.

### Model Stylesheet

```css
* { llm_provider: anthropic; llm_model: claude-sonnet-4-5-20250929; }
#plan { llm_model: claude-opus-4-6; }
#breakdown { llm_model: claude-opus-4-6; }
#check { llm_model: claude-opus-4-6; }
```

Opus handles thinking (plan, breakdown, loop-back check). Sonnet handles doing (implement, write_tests, set_goal).

### Edge Routing

```dot
check -> finalize [condition="outcome=success"]
check -> plan [condition="outcome=retry", loop_restart=true]
check -> exit [condition="outcome=fail"]
```

## Validation Harness (Child Pipeline)

`validation-harness.dot` runs in the same container and worktree as the parent.

```
start -> detect_env -> run_tests -> check_coverage -> report -> exit
```

**`detect_env`** (box/codergen, Sonnet) — Scans worktree. Determines stack, test command, build command, test file locations. Writes `context_updates`.

**`run_tests`** (parallelogram/tool, `auto_status=true`) — Runs detected test command. Captures:
- Verbose output to `.kilroy/test-output.txt`
- Machine-readable report to `.kilroy/test-results.json`
- Exit code determines node status

**`check_coverage`** (box/codergen, Opus) — Reads contract, test results, changed files, and test source. Produces `.kilroy/coverage-report.md` answering:
- Does every contract function have a test?
- Does every changed file have a corresponding test file?
- Are there missing test matrix entries?
- Are there dead/trivial tests?

Writes `context_updates`: `tests_passed`, `coverage_adequate`, `failing_tests`, `uncovered_functions`, `coverage_notes`.

**`report`** (parallelogram/tool) — Assembles final verdict into `status.json` for parent pipeline to read.

### Validation Harness Stylesheet

```css
* { llm_provider: anthropic; llm_model: claude-sonnet-4-5-20250929; }
#check_coverage { llm_model: claude-opus-4-6; }
```

## Docker-in-Docker Setup

### Approach: Mount Host Docker Socket

The container gets the host's Docker daemon via socket mount. Simpler and more performant than a DinD sidecar.

### Changes Required

**`docker-compose.yml`** — Add to `sample` and `dev` services:
```yaml
volumes:
  - /var/run/docker.sock:/var/run/docker.sock
```

**`Dockerfile`** — Add Docker CLI:
```dockerfile
RUN apt-get update && apt-get install -y --no-install-recommends \
    docker.io \
    && rm -rf /var/lib/apt/lists/*
```

**`entrypoint.sh`** — Fix socket permissions:
```bash
if [ -S /var/run/docker.sock ]; then
  DOCKER_GID=$(stat -c '%g' /var/run/docker.sock)
  groupadd -g "$DOCKER_GID" dockerhost 2>/dev/null || true
  usermod -aG dockerhost node
fi
```

### Security Note

Mounting the Docker socket gives the container root-equivalent access to the host. Acceptable for local dev; do NOT use in production/CI without additional isolation (rootless Docker, Sysbox, or remote Docker host).

### Child Pipeline Invocation

The parent's `validate` tool node runs a script that:
1. Copies parent context (`.kilroy/contract.md`) for the child to read
2. Invokes `kilroy attractor run --graph validation-harness.dot --config run-compose.yaml`
3. Reads the child's `final.json` to get pass/fail status
4. Writes parent `status.json` with the result

The child picks up from the parent's last committed state (Kilroy's `commit_per_node: true` ensures implementation + test code is committed before the child runs).

## Code Landing

### Squash Merge (Default)

After validation passes, the `finalize` node:
1. Checks out the source branch
2. Runs `git merge --squash` from the run branch
3. Commits with a message summarizing the goal, what was done, and a reference to the `.kilroy/` artifacts

### PR Mode

When `landing_strategy="pr"`:
1. Pushes the run branch to the remote
2. Creates a PR via the Gogs/GitHub API
3. PR description includes the plan, test results, and coverage report

### Failed Runs

If `check` routes to `exit` with `fail`, the run branch is left as-is for debugging. No merge, no PR.

### Artifacts

`.kilroy/` directory contents (plan.md, contract.md, coverage-report.md, test-output.txt) are included in the squash commit as documentation of what the pipeline did and why.

## Developer Onboarding & Enforcement

### Discovery

- **README.md** — Quick start shows `./dev "your goal here"` as the primary workflow
- **CONTRIBUTING.md** (new) — Explains that changes go through the dev loop, describes why, and how to write a good goal
- **docs/GETTING-STARTED.md** — After sample pipeline, adds a "Make your first change" walkthrough

### Easy Invocation

A `./dev` wrapper script at the repo root:
```bash
./dev "Add a healthcheck endpoint that returns the git SHA"
```

This script:
1. Clones `dev-loop.dot` with the goal injected into the graph attribute
2. Runs `docker compose run --rm dev-loop` with that DOT file
3. Prints the result summary and the landed commit

### Gentle Enforcement

- **CLAUDE.md / .cursor/rules** — Updated to guide AI assistants toward `./dev` instead of direct edits
- **Branch protection** (future) — `main` requires changes from `attractor/run/*` branches
- **Pre-commit hook** (lightweight) — Reminder to use `./dev` on direct commits to main

### Philosophy

Don't gatekeep. Make the pipeline easier than the alternative. If `./dev "fix the bug"` is faster than manually writing code + tests + running them, people will use it.

## Implementation Sequence

1. Docker-in-Docker setup (Dockerfile, docker-compose.yml, entrypoint.sh)
2. Validation harness DOT file + run-tests script
3. Dev loop DOT file with all node prompts
4. `./dev` wrapper script
5. Finalize/landing script
6. Documentation updates (README, CONTRIBUTING, GETTING-STARTED, cursor rules)
7. End-to-end test: run `./dev` with a real goal against this repo
