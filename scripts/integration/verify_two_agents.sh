#!/usr/bin/env bash
set -euo pipefail

scripts/run_with_env.sh bash -lc "cd services/api && go run ./cmd/tools/verify_agents"
scripts/run_with_env.sh bash -lc "cd services/api && MAIL_HOST=localhost MAIL_PORT=40005 go run ./cmd/tools/verify_email"
scripts/run_with_env.sh scripts/integration/verify_gogs_shared_repo.sh

echo "OK: two-agent integration checks complete"
