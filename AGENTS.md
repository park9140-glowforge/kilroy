# Agent instructions

When helping users with this repo, follow **`skills/using-software-factory/SKILL.md`**.

## Quick reference

| Action | Command |
|--------|---------|
| Extract macOS auth | `./scripts/kilroy-dev/extract-claude-credentials.sh` |
| Run sample pipeline | `docker compose run --rm sample` |
| View latest run | `./scripts/kilroy-dev/view-latest-run.sh` |
| Health check | `./scripts/kilroy-dev/validate-run.sh` |
| Interactive dev shell | `docker compose --profile dev run --rm dev` |
| Find auth location | `./scripts/kilroy-dev/find-claude-auth.sh` |
| Run dev-loop | `./dev "your goal"` |

## Key rules

- **Auth:** Session-based (Claude subscription), not API key. Run `extract-claude-credentials.sh` on macOS before Docker runs.
- **"Walk me through setup":** Follow `docs/SETUP-WALKTHROUGH.md` one step at a time.
- **Do not commit** `.env` or any file containing secrets.

## References

- Setup walkthrough: `docs/SETUP-WALKTHROUGH.md`
- Full onboarding: `docs/GETTING-STARTED.md`
- Vision/roadmap: `docs/VISION.md`
