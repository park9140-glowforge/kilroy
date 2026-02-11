#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/../.." && pwd)"
ENV_LOCAL="${ENV_FILE:-$PROJECT_DIR/.env.local}"

GOGS_URL="${GOGS_URL:-http://localhost:40004}"

umask 077
touch "$ENV_LOCAL"
chmod 600 "$ENV_LOCAL"

set_key() {
  local key="$1"
  local value="$2"

  awk -v k="$key" -v v="$value" '
    BEGIN { found=0 }
    $0 ~ "^"k"=" { print k"="v; found=1; next }
    { print }
    END { if (!found) print k"="v }
  ' "$ENV_LOCAL" > "${ENV_LOCAL}.tmp"
  mv "${ENV_LOCAL}.tmp" "$ENV_LOCAL"
}

rand_str() {
  python - <<'PY'
import secrets
import string
alphabet = string.ascii_lowercase + string.digits
print("".join(secrets.choice(alphabet) for _ in range(10)))
PY
}

read_inputs() {
  if [ -t 0 ]; then
    read -r -p "Gogs username (leave blank to auto-generate): " IN_USER
    read -r -s -p "Gogs password (leave blank to auto-generate): " IN_PASS
    echo
    read -r -p "Gogs email (leave blank to auto-generate): " IN_EMAIL
  else
    IFS= read -r IN_USER || true
    IFS= read -r IN_PASS || true
    IFS= read -r IN_EMAIL || true
  fi
}

read_inputs

suffix="$(rand_str)"
GOGS_USER="${IN_USER:-agent-${suffix}}"
GOGS_PASS="${IN_PASS:-$(rand_str)}"
GOGS_EMAIL="${IN_EMAIL:-${GOGS_USER}@example.local}"

ADMIN_USER="${GOGS_ADMIN_USER:-admin-${suffix}}"
ADMIN_PASS="${GOGS_ADMIN_PASS:-$(rand_str)}"
ADMIN_EMAIL="${GOGS_ADMIN_EMAIL:-${ADMIN_USER}@example.local}"

docker compose exec -T -u git gogs /app/gogs/gogs admin create-user \
  --name "$ADMIN_USER" \
  --password "$ADMIN_PASS" \
  --email "$ADMIN_EMAIL" \
  --admin >/dev/null 2>&1 || true

admin_token_json="$(curl -s -u "${ADMIN_USER}:${ADMIN_PASS}" \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"bootstrap-admin-$(date +%s)\"}" \
  "$GOGS_URL/api/v1/users/${ADMIN_USER}/tokens")"

ADMIN_TOKEN="$(python -c 'import json,sys; 
try:
    data=json.loads(sys.stdin.read())
    print(data.get("sha1",""))
except Exception:
    print("")' <<<"$admin_token_json")"

if [ -z "$ADMIN_TOKEN" ]; then
  echo "Failed to create admin token via API." >&2
  exit 1
fi

create_status="$(curl -s -o /dev/null -w "%{http_code}" \
  -H "Authorization: token ${ADMIN_TOKEN}" \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"${GOGS_USER}\",\"password\":\"${GOGS_PASS}\",\"email\":\"${GOGS_EMAIL}\",\"send_notify\":false}" \
  "$GOGS_URL/api/v1/admin/users")"

if [ "$create_status" != "201" ] && [ "$create_status" != "409" ]; then
  echo "Failed to create user via admin API (status ${create_status})." >&2
  exit 1
fi

token_name="agent-shared-test-$(date +%s)"
token_json="$(curl -s -u "${GOGS_USER}:${GOGS_PASS}" \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"${token_name}\"}" \
  "$GOGS_URL/api/v1/users/${GOGS_USER}/tokens")"

GOGS_TOKEN="$(python -c 'import json,sys; 
try:
    data=json.loads(sys.stdin.read())
    print(data.get("sha1",""))
except Exception:
    print("")' <<<"$token_json")"

if [ -z "$GOGS_TOKEN" ]; then
  echo "Failed to create Gogs token via API." >&2
  exit 1
fi

set_key "GOGS_URL" "$GOGS_URL"
set_key "GOGS_USER" "$GOGS_USER"
set_key "GOGS_TOKEN" "$GOGS_TOKEN"

echo "Gogs user and token stored in .env.local"
