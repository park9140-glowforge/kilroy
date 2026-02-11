# Getting started

Follow these steps so you can run the software factory with minimal prompts.

**Want to be walked through one step at a time?** Ask (e.g. "walk me through setup for this repo"); you’ll get one step, you reply when done, then the next. The full sequence is in **`docs/SETUP-WALKTHROUGH.md`**.

## 1. Prerequisites

- **Docker** (Desktop or Engine + Compose) installed and running.
- **Claude account** – Your Claude subscription (Pro/Max or claude.ai). Auth is via **session** (login once), not an API key.

## 2. Claude auth (session – recommended)

**One-shot if you’re already logged in:** If Claude Code is already logged in on your machine (e.g. you use Cursor or the Claude app), you don’t need to do anything else. From the repo root run:

```bash
./scripts/kilroy-dev/verify-and-run.sh
```

The script mounts your host Claude config (`~/.config/claude` or on macOS `~/Library/Application Support/Claude`) into the container, so the container uses your existing session and you get an interactive shell with no extra setup.

**If you’re not logged in on the host:**

1. From the repo root, run `./scripts/kilroy-dev/verify-and-run.sh`.
2. When the container starts, run **`claude auth login`** inside. A browser will open; sign in with your Claude account.
3. Your session is saved in a Docker volume for next time.

**Do not** put an API key in `.env` if you want to use your Claude subscription (otherwise you’ll be charged API rates). You can copy `.env.example` to `.env` and leave it empty, or omit `.env` entirely for session auth.

## 3. Validate the run

From the repo root:

```bash
./scripts/kilroy-dev/validate-run.sh
```

You should see “All checks passed”.

## 4. Start Claude with Kilroy

```bash
./scripts/kilroy-dev/verify-and-run.sh
```

You should get an interactive session in the project directory. If you haven’t run `claude auth login` yet, do it once in this session.

## Optional: API key auth (pay-as-you-go)

If you prefer API key billing instead of your Claude account:

1. Get a key from [Anthropic Console](https://console.anthropic.com) (API keys).
2. Create `.env` in the repo root (or in `scripts/kilroy-dev/`):
   ```bash
   cp .env.example .env
   ```
   Edit `.env` and set:
   ```bash
   ANTHROPIC_API_KEY=sk-ant-your-key-here
   ```
3. Do not commit `.env` (it is in `.gitignore`).

The scripts load `.env` automatically and pass the key into the container.

## If you see “Continue anyway?”

If you run `verify-and-run.sh` before logging in and see:

```text
WARNING: Claude is not authorized. Run 'claude auth login' in the session (recommended for your Claude account), or set ANTHROPIC_API_KEY in .env for API key auth.
Continue anyway? (y/N)
```

Answer **y**, then run **`claude auth login`** inside the container. Your session will be saved for next time.
