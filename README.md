# Software Factory

Entry point for a new developer setting up their **software factory** that runs on [Kilroy](https://github.com/danshapiro/kilroy). The factory uses Attractor-style pipelines to automate and enhance development workflows.

## What this project is

- **Onboarding entry point** – New devs clone this repo and follow a minimal setup so their factory can run.
- **Kilroy-based** – Pipelines are authored as Attractor graphs (DOT); Kilroy runs them (ingest → validate → run/resume) with coding agents in isolated worktrees.
- **Credentials and integrations** – We help users gather and maintain the credentials the factory needs: today Claude; soon GitHub (scoped repo access) and Azure (infrastructure).

## Current setup (minimal input)

**Required today:** the user’s **Claude account** auth (session, not an API key).

- **Auth:** If you’re already logged in to Claude Code on your machine (e.g. Cursor or Claude app), run `verify-and-run.sh` and the container uses that session—no extra setup. Otherwise run the container and `claude auth login` once inside; your session is stored in a Docker volume. Do *not* put an API key in `.env` unless you want pay-as-you-go API billing. See [Quick start](#quick-start).
- Run the [Kilroy dev container](scripts/kilroy-dev/README.md) (Docker + Claude Code CLI + Kilroy). Claude runs with `--dangerously-skip-permissions` in this isolated environment (no host access).
- Validate the run: `./scripts/kilroy-dev/validate-run.sh`.
- Start working: `./scripts/kilroy-dev/verify-and-run.sh` (interactive Claude in the project).

No GitHub or Azure credentials are required yet.

## Roadmap

We will reduce friction and expand what the factory can do by adding:

1. **GitHub**
   - Guide users to create **scoped credentials** that grant the factory access only to the repositories it is allowed to edit.
   - **Keep credentials up to date** as the allowed-repo list grows (e.g. new repos added, scopes refreshed).

2. **Azure**
   - **Infrastructure in Azure Cloud** – The factory will run and store state in Azure.
   - **Azure account access** – Help users gather and supply credentials (e.g. service principal, tenant, subscription) so the factory can provision and manage resources.

See [docs/VISION.md](docs/VISION.md) for the longer-term picture, [docs/GETTING-STARTED.md](docs/GETTING-STARTED.md) for full onboarding, and [docs/SETUP-WALKTHROUGH.md](docs/SETUP-WALKTHROUGH.md) for a one-step-at-a-time setup (reply after each step).

## Repo layout

- **`skills/using-software-factory/SKILL.md`** – How-to-use skill for AIs and humans (onboarding, commands, troubleshooting). Also linked under `.agents/skills`, `.claude/skills`, `.gemini/skills`.
- **`AGENTS.md`** – Agent instructions; points to the skill and quick reference.
- **`scripts/kilroy-dev/`** – Docker-based dev environment (Kilroy + Claude Code). Use `validate-run.sh` and `verify-and-run.sh`.
- **`scripts/integration/`** – Integration and multi-agent verification scripts.
- **`scripts/secrets/`** – Scripts for bootstrapping secrets (e.g. Gogs user).
- **`services/`** – API and UI services (e.g. email, events).
- **`docs/`** – Vision, roadmap, and design.

## Quick start

1. **Prerequisites:** Docker (and Docker Compose). A Claude account (Pro/Max or claude.ai).

2. **Claude auth (session, recommended):**  
   - **One-shot:** If you’re already logged in to Claude Code on the host, run `./scripts/kilroy-dev/verify-and-run.sh`—your host config is mounted and the container works with no further steps.
   - Otherwise run `./scripts/kilroy-dev/verify-and-run.sh`, then **`claude auth login`** once inside (browser will open). Session is saved in the Docker volume.
   - You can copy `.env.example` to `.env` and leave it empty (or omit `.env`); do not set `ANTHROPIC_API_KEY` if you want to use your subscription.

3. **Validate the run:**
   ```bash
   ./scripts/kilroy-dev/validate-run.sh
   ```

4. **Start Claude with Kilroy:**
   ```bash
   ./scripts/kilroy-dev/verify-and-run.sh
   ```
   If you haven’t logged in yet, use headless mode: `claude -p "Your prompt"` (interactive `claude` locks up in the container).

**Optional (API key / pay-as-you-go):** To use an API key instead of your Claude account, put `ANTHROPIC_API_KEY=sk-ant-...` in `.env` (repo root or `scripts/kilroy-dev/`). `.env` is gitignored.

From there you can add pipelines (e.g. `attractor ingest`), `run.yaml`, and CXDB/LLM config as in the [Kilroy README](https://github.com/danshapiro/kilroy#quickstart).
