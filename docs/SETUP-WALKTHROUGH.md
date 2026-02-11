# Setup walkthrough (one step at a time)

Use this when the user asks to be walked through setup. Give **one step**, wait for their reply (e.g. "done", "ready"), then give the next. Before each step, run the step's **Validate** check when possible; if it already passes, say so and move on.

---

## Step 1: Docker running

**Validate:** `docker info` — no error and daemon running.

**Step:** Ensure Docker Desktop is installed and running. On macOS, open Docker Desktop and wait until the whale icon is steady.

**Reply when:** Docker is running.

---

## Step 2: Extract Claude credentials

**Validate:** `test -f ~/.claude/.credentials.json && echo ok`

**Step:** Claude Code stores OAuth tokens in the macOS Keychain, which Docker can't access. Extract them:

```bash
./scripts/kilroy-dev/extract-claude-credentials.sh
```

You should see `Wrote credentials to ~/.claude/.credentials.json`. If it fails, run `claude auth login` on the host first.

**Reply when:** You see the success message.

---

## Step 3: Run the sample pipeline

**Validate:** None (run and check output).

**Step:** From the **repo root**:

```bash
docker compose run --rm sample
```

First run builds CXDB from GitHub (takes a few minutes). You should see `run_id=...` and `final_commit=...` at the end.

**Reply when:** The run completes.

---

## Step 4: Verify the run

**Validate:** None.

**Step:** Check what happened:

```bash
./scripts/kilroy-dev/view-latest-run.sh
```

Look for `noop: success` in the run summary and `Kilroy sample run OK` in the response.

**Reply when:** You see the output.

---

## Step 5: You're ready

Setup is complete. Day-to-day:

| Command | Purpose |
|---------|---------|
| `docker compose run --rm sample` | Run the sample pipeline |
| `docker compose --profile dev run --rm dev` | Interactive dev shell |
| `./scripts/kilroy-dev/view-latest-run.sh` | View latest run results |

Re-run `extract-claude-credentials.sh` if you get auth errors (tokens expire every ~8-12 hours).
