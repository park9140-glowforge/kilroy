# Getting started

Follow these steps to run the software factory on macOS.

**Want to be walked through one step at a time?** Ask (e.g. "walk me through setup"); you'll get one step, reply when done, then the next. The full sequence is in **`docs/SETUP-WALKTHROUGH.md`**.

## 1. Prerequisites

- **Docker** (Desktop or Engine + Compose) installed and running.
- **Claude account** – Pro/Max subscription. Auth is via **session** (not an API key).

## 2. Extract Claude credentials

Claude Code stores OAuth tokens in the macOS Keychain, which Docker can't access. Extract them to a file:

```bash
./scripts/kilroy-dev/extract-claude-credentials.sh
```

You should see `Wrote credentials to ~/.claude/.credentials.json`. Re-run this if you get auth errors after ~8-12 hours (tokens expire).

## 3. Run the sample pipeline

```bash
docker compose run --rm sample
```

This builds CXDB from GitHub (first time takes a few minutes), mounts your host Claude config, and runs a one-node pipeline. You should see `Kilroy sample run OK` in the output.

## 4. Verify the run

```bash
./scripts/kilroy-dev/view-latest-run.sh
```

Shows the run ID, per-node status, prompt/response, and final.json.

## Day-to-day usage

| Command | Purpose |
|---------|---------|
| `docker compose run --rm sample` | Run the sample pipeline |
| `docker compose --profile dev run --rm dev` | Interactive dev shell |
| `./scripts/kilroy-dev/view-latest-run.sh` | View latest run results |
| `./scripts/kilroy-dev/validate-run.sh` | Health check (Docker, image, kilroy, claude) |
| `./scripts/kilroy-dev/find-claude-auth.sh` | Find where Claude auth lives on your machine |

## Troubleshooting

**"Not logged in":** Run `./scripts/kilroy-dev/extract-claude-credentials.sh` first. If that fails, you may need to `claude auth login` on the host first.

**Token expired:** Access tokens expire every ~8-12 hours. Re-run `extract-claude-credentials.sh`.

**Model error:** The sample uses `claude-sonnet-4-5-20250929`. The model catalog is pinned in `scripts/kilroy-dev/modeldb/openrouter_models.json`.

**Apple Silicon:** Scripts auto-detect arm64. If you see "cannot execute binary file", run `./scripts/kilroy-dev/validate-run.sh` to rebuild the image.

## Optional: API key auth (pay-as-you-go)

If you prefer API key billing instead of your Claude subscription:

1. Get a key from [Anthropic Console](https://console.anthropic.com).
2. `cp .env.example .env` and set `ANTHROPIC_API_KEY=sk-ant-...`.
3. Do not commit `.env` (it is in `.gitignore`).
