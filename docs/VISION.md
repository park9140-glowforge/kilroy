# Software Factory – Vision and roadmap

This doc captures how the project works as the **entry point** for a new dev’s software factory (Kilroy-based) and how we’ll expand from minimal input to full credentials and integrations.

## Role of this repo

- **Entry point** – A new developer starts here. The goal is to get them from “clone + minimal input” to a working factory that can run Kilroy pipelines (ingest, validate, run, resume).
- **Minimal input first** – We optimize for the smallest set of credentials and choices required to run. We add integrations (GitHub, Azure) incrementally so each step stays understandable and secure.

## Current state: minimal input

**Today the only required input is the user’s Claude subscription, logged in.**

- The [Kilroy dev container](../scripts/kilroy-dev/README.md) provides Kilroy + Claude Code CLI.
- The user runs `claude auth login` once in the container (session stored in volume); optionally they can set `ANTHROPIC_API_KEY` in `.env` for API key auth.
- No GitHub or Azure setup is required to run or validate the factory.

This lets new devs:

- Run `validate-run.sh` to confirm the run is working.
- Run `verify-and-run.sh` to work inside the container with Claude and Kilroy.
- Author and run Attractor pipelines against the mounted project (and, with a `run.yaml`, other repos) without yet connecting GitHub or cloud.

## Planned: GitHub integration

**Goal:** The factory can read/write only the repositories it is allowed to edit, using scoped credentials that stay up to date.

- **Gather scoped credentials** – Guide the user (e.g. PAT, fine-grained token, or OAuth app) with the minimum scopes needed for the repos the factory is allowed to edit. We document or automate “create token / app with these scopes.”
- **Allowed-repo list** – The factory’s configuration defines which repositories it may edit. Credentials are scoped to that list where the provider allows (e.g. fine-grained tokens per repo or org).
- **Keep credentials up to date** – As the allowed list expands (new repos, new orgs), we help the user refresh or create new credentials so the factory retains access. This may be:
  - Documentation and runbooks, or
  - Automated checks (e.g. “new repo added to allowed list → prompt to update token”), or
  - Integration with Kilroy runs that assume GitHub auth (e.g. clone/push steps using stored creds).

Design and implementation details (where credentials live, how we rotate, CI vs local) will be captured in follow-up docs or ADRs as we build.

## Planned: Azure integration

**Goal:** Factory infrastructure runs in Azure; we gather and use Azure credentials so the factory can provision and manage resources.

- **Infrastructure in Azure Cloud** – Compute, storage, identity, and other services the factory needs will be hosted in Azure (e.g. agents, state, logs, CXDB if we host it there).
- **Azure account access** – We help the user gather and supply credentials to our Azure account (or their own, depending on product model), e.g.:
  - Tenant ID, subscription ID
  - Service principal (client ID + secret or certificate) or managed identity
  - Appropriate RBAC so the factory can create/update only the resources it needs
- **Provide access** – The factory (and Kilroy runs) use these credentials to talk to Azure APIs (resource groups, containers, ACR, etc.) and keep infrastructure in sync with the allowed-repo list and pipeline definitions.

Security and isolation (e.g. one subscription per tenant, or shared subscription with strict RBAC) will be designed as we add Azure support.

## Summary

| Area        | Current                          | Planned |
|------------|-----------------------------------|--------|
| **Entry**  | Clone repo + run Kilroy dev setup | Same; streamline with more automation |
| **Claude** | Logged-in subscription (or API key) | Same; optional improvements (profiles, envs) |
| **GitHub** | Not required                      | Scoped credentials; allowed-repo list; keep creds up to date as list expands |
| **Azure**  | Not required                      | Creds to our/their Azure account; factory infra in Azure; access for provisioning and management |

This project is the place where we implement and document the path from “minimal input” to “factory running with GitHub and Azure” so any given user can get started with minimal inputs and grow from there.
