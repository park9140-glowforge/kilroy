# Agent Operations Design

## Purpose
This design documents the operational model for agents and humans working in this repository. It defines secret handling, directory structure, and the manual integration testing workflow used before autonomous agents take over testing.

## Security Posture
Secrets must never be printed, logged, or opened directly in editors. All secrets are stored in a local `.env.local` file that is git-ignored and locked down with restrictive file permissions. Commands run through `scripts/run_with_env.sh` to load secrets into the environment without exposing them in terminal output.

External secrets (OAuth client credentials, Gogs token) are injected using `scripts/secrets/set_external.sh` with hidden input. Internal secrets are generated via `scripts/secrets/generate_env.sh`, which writes values to `.env.local` without printing them.

## Agent and Repo Layout
Each agent has a stable workspace under `agents/<agent_id>/` with subfolders for memory, messages, and run logs. Messages are written as protobuf envelopes and moved between `inbox`, `processing`, and `done` states for durability and crash recovery. All system runs record outputs under `agents/<agent_id>/runs/<run_id>/`.

The service’s own software is split into `services/api` and `services/ui`, each a separate git repository with Gogs remotes. Agents and humans must work inside those repositories, not in ad-hoc folders.

## Manual Integration Testing
Full integration testing validates all components together: Docker Compose, UI, API, CXDB, Gogs, and headless CLI agents. The manual checklist includes:

- Compose stack up and healthy.
- UI load and Google OAuth login.
- Request submission to run an agent.
- Streaming output via SSE.
- CXDB turn logging for each run.
- Agent message files move through inbox/processing/done.
- Gogs repo creation and initial push for service repos.

Failures halt the run and require log capture from API/UI containers before retrying.
