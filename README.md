# Software Factory

Entry point for a developer setting up their **software factory** running on [Kilroy](https://github.com/danshapiro/kilroy). The factory uses Attractor-style pipelines (DOT graphs) to automate development workflows with coding agents.

## Quick start (macOS)

```bash
# 1. Extract Claude auth from macOS Keychain (Docker can't access Keychain directly)
./scripts/kilroy-dev/extract-claude-credentials.sh

# 2. Run the sample pipeline (builds CXDB first time, takes a few minutes)
docker compose run --rm sample

# 3. View the results
./scripts/kilroy-dev/view-latest-run.sh
```

**Prerequisites:** Docker Desktop running. Claude Code logged in on your machine (`claude auth login` if not).

Optional (Cursor provider): if you plan to run `llm_provider=cursor` stages inside Docker, set `CURSOR_API_KEY` (see `.env.example`).

Full onboarding: [docs/GETTING-STARTED.md](docs/GETTING-STARTED.md). Step-by-step walkthrough: [docs/SETUP-WALKTHROUGH.md](docs/SETUP-WALKTHROUGH.md).

## Day-to-day

| Command | Purpose |
|---------|---------|
| `docker compose run --rm sample` | Run the sample pipeline |
| `docker compose --profile dev run --rm dev` | Interactive dev shell |
| `./scripts/kilroy-dev/view-latest-run.sh` | View latest run results |
| `./scripts/kilroy-dev/validate-run.sh` | Health check (Docker, image, kilroy, claude) |
| `./dev "goal"` | Run dev-loop pipeline |

## Making changes

```bash
./dev "Describe your goal"
```

The dev-loop pipeline plans, implements, tests, and validates your change automatically. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Repo layout

- **`scripts/kilroy-dev/`** – Docker-based dev environment (Kilroy + Claude Code).
- **`scripts/kilroy-dev/fixtures/`** – Sample pipeline graphs.
- **`scripts/kilroy-dev/modeldb/`** – Pinned model catalog for Claude CLI.
- **`scripts/secrets/`** – Secret bootstrapping (Gogs user, env generation).
- **`scripts/integration/`** – Multi-agent integration tests.
- **`docs/`** – Vision, roadmap, and design docs.
- **`skills/`** – AI assistant skills for this repo.

## Roadmap

1. **GitHub** – Scoped credentials for repo access.
2. **Azure** – Infrastructure and state in Azure Cloud.

See [docs/VISION.md](docs/VISION.md).
