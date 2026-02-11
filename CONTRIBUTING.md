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
