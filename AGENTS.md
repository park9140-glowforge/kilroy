# Agent instructions

When helping users with this repo, follow the guidance in **`skills/using-software-factory/SKILL.md`**.

## How to use this app (skill)

- **Canonical skill:** `skills/using-software-factory/SKILL.md` – onboarding, commands, workflow, platform notes, and common issues.
- **"Walk me through setup":** Use **one step at a time**. Follow `docs/SETUP-WALKTHROUGH.md`: **before each step**, run the step’s "Validate (automation)" check where possible; if the step is already done, say so and go to the next step. Otherwise present only one step, wait for the user to reply (e.g. "done", "ready"), then give the next. Do not list all steps in one message.
- **Claude auth:** Use **session** (Claude account), not an API key. User runs the container and runs **`claude auth login`** once inside; session is stored in the Docker volume. Do not direct users to put an API key in `.env` unless they want pay-as-you-go API billing.
- **Onboarding order:** Run `verify-and-run.sh` → user runs `claude auth login` once in the session → then `validate-run.sh` as needed. Full sequence: `docs/GETTING-STARTED.md`; step-by-step with callbacks: `docs/SETUP-WALKTHROUGH.md`.
- **Do not commit** `.env` or any file containing API keys or secrets.

## Quick reference

- **Setup walkthrough (one step, wait for reply):** `docs/SETUP-WALKTHROUGH.md`
- Full onboarding: `docs/GETTING-STARTED.md`
- Validate dev environment: `./scripts/kilroy-dev/validate-run.sh`
- Start Claude + Kilroy: `./scripts/kilroy-dev/verify-and-run.sh` (user runs `claude auth login` once for session auth)
- Vision and roadmap: `docs/VISION.md`
