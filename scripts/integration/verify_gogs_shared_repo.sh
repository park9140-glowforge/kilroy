#!/usr/bin/env bash
set -euo pipefail

if [ -z "${GOGS_URL:-}" ] || [ -z "${GOGS_TOKEN:-}" ] || [ -z "${GOGS_USER:-}" ]; then
  echo "Missing GOGS_URL, GOGS_TOKEN, or GOGS_USER in env" >&2
  exit 1
fi

repo="${GOGS_REPO:-agent-shared-test}"
export GOGS_REPO="$repo"

scripts/run_with_env.sh bash -lc "cd services/api && go run ./cmd/tools/ensure_repo" >/dev/null

auth_base="$(python -c 'import os,urllib.parse; url=os.environ["GOGS_URL"]; user=os.environ["GOGS_USER"]; token=os.environ["GOGS_TOKEN"]; parsed=urllib.parse.urlparse(url); netloc=parsed.netloc or parsed.path; scheme=parsed.scheme or "http"; auth=f"{urllib.parse.quote(user)}:{urllib.parse.quote(token)}@{netloc}"; print(urllib.parse.urlunparse((scheme, auth, "", "", "", "")))')"
clone_url="${auth_base}/${GOGS_USER}/${repo}.git"

alpha_dir="agents/agent-alpha/projects/${repo}"
beta_dir="agents/agent-beta/projects/${repo}"

mkdir -p "agents/agent-alpha/projects" "agents/agent-beta/projects"
rm -rf "$alpha_dir" "$beta_dir"

git clone "$clone_url" "$alpha_dir" >/dev/null
git clone "$clone_url" "$beta_dir" >/dev/null

alpha_email="agent-alpha@jonathan-factory.duckdns.org"
beta_email="agent-beta@jonathan-factory.duckdns.org"

echo "alpha change $(date -u +%s)" > "${alpha_dir}/alpha.txt"
git -C "$alpha_dir" -c user.name="agent-alpha" -c user.email="$alpha_email" add alpha.txt
git -C "$alpha_dir" -c user.name="agent-alpha" -c user.email="$alpha_email" commit -m "alpha update" >/dev/null
git -C "$alpha_dir" push origin master >/dev/null

git -C "$beta_dir" pull origin master >/dev/null
echo "beta change $(date -u +%s)" > "${beta_dir}/beta.txt"
git -C "$beta_dir" -c user.name="agent-beta" -c user.email="$beta_email" add beta.txt
git -C "$beta_dir" -c user.name="agent-beta" -c user.email="$beta_email" commit -m "beta update" >/dev/null
git -C "$beta_dir" push origin master >/dev/null

echo "OK: shared repo updated by two agents"
