# Running the sample Kilroy graph

The sample pipeline runs one no-op node (Claude replies with "Kilroy sample run OK") to verify Kilroy + Claude + CXDB.

## Option 1: Docker Compose (recommended)

From the repo root, one command builds CXDB from GitHub (first time can take several minutes) and runs the sample:

```bash
docker compose run --rm sample
```

Requires Claude auth: set `ANTHROPIC_API_KEY` in `.env`, or run a dev shell once and `claude auth login` (session is stored in the `kilroy-dev-claude-state` volume).

To start only CXDB (e.g. for other scripts):

```bash
docker compose up -d
```

Interactive dev shell (same network as CXDB, use `run-compose.yaml`):

```bash
docker compose --profile dev run --rm dev
./scripts/kilroy-dev/run-sample.sh scripts/kilroy-dev/fixtures/sample-pipeline.dot run-compose.yaml
```

## Option 2: Run from host

From the repo root:

```bash
./scripts/kilroy-dev/run-sample-from-host.sh
```

CXDB must be running: `docker compose up -d` or `./scripts/kilroy-dev/start-cxdb.sh` (after building the CXDB image). You need Claude auth (host config mounted or `ANTHROPIC_API_KEY` in `.env`).

## Option 3: Run inside the dev container

1. **On the host:** start CXDB and the dev container.

   ```bash
   docker compose up -d
   ./scripts/kilroy-dev/verify-and-run.sh
   ```

2. **Inside the container:** run the sample.

   ```bash
   ./scripts/kilroy-dev/run-sample.sh
   ```

To use a different graph or config:

```bash
./scripts/kilroy-dev/run-sample.sh path/to/graph.dot path/to/run.yaml
```

When using the compose dev shell, use `run-compose.yaml` so CXDB is reached by hostname `cxdb`.

## Files

- **Sample graph:** `scripts/kilroy-dev/fixtures/sample-pipeline.dot` (Anthropic, one no-op node)
- **Run config (host or verify-and-run):** `run.yaml` (CXDB at `host.docker.internal`)
- **Run config (compose network):** `run-compose.yaml` (CXDB at `cxdb:9009`)
- **CXDB:** ports 9009 (binary) and 9010 (HTTP)
