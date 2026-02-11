# Next Steps

## Required to finish two-agent integration
1. Ensure `.env.local` exists and is sealed:
   - Create it from `.env` if needed: `cp .env .env.local`
   - Keep it untracked (`.gitignore` already includes it)
2. Set Gogs credentials in `.env.local` using sealed input:
   ```
   scripts/secrets/set_external.sh GOGS_URL GOGS_USER GOGS_TOKEN
   ```
   - `GOGS_URL` should be `http://localhost:40004`
   - `GOGS_USER` is your Gogs username
3. Verify Gogs is reachable:
   - Visit `http://localhost:40004`
   - Log in as the Gogs user from step 2
   - Confirm `Settings -> Applications` shows token creation UI
4. Run the shared-repo verification:
   ```
   scripts/run_with_env.sh scripts/integration/verify_gogs_shared_repo.sh
   ```
   This confirms both agents can push to the same repo.

## Then validate AI agent execution
5. Decide where the headless CLIs run:
   - Option A: inside the API container (install `claude` + `cursor-agent` in the image)
   - Option B: on the host (bind-mount and execute from host PATH)
6. Implement CLI selection routing:
   - Map models to CLIs:
     - `claude` for `opus` and `sonnet`
     - `cursor-agent` for `gpt-5.2`, `gpt-5.2-codex`, `gemini-3.0-pro`, `gemini-3.0-flash`
   - Pass model + cli in UI request payload
   - Read model + cli in API and set Runner config per run
7. Verify headless CLI invocation:
   - Ensure both CLIs are on PATH in the chosen execution environment
   - Run a minimal prompt with each CLI via the API and confirm output is streamed
8. Add CXDB turn logging for each run:
   - Ensure a context exists per agent
   - Append a single turn containing request + streamed output
   - Verify via `curl http://localhost:40002/v1/contexts`
9. Add minimal SSE buffering:
   - Buffer early output until a client subscribes
   - Ensure the UI sees output even if it connects late

## Re-run full integration
10. Execute the full two-agent verification:
   ```
   scripts/run_with_env.sh scripts/integration/verify_two_agents.sh
   ```
11. Manually verify in UI:
   - Request submission
   - Live SSE output
   - CXDB turn appears for the run
12. Confirm Mailpit inbox shows agent email traffic:
    - Visit `http://localhost:40006`
    - Ensure messages appear for:
      - `agent-alpha@jonathan-factory.duckdns.org`
      - `agent-beta@jonathan-factory.duckdns.org`
13. Confirm Gogs repo contains both agent commits:
    - Repo: `${GOGS_USER}/agent-shared-test`
    - Files: `alpha.txt` and `beta.txt`
14. Document any failures with logs:
    - `docker compose logs api`
    - `docker compose logs ui`
    - `docker compose logs gogs`
