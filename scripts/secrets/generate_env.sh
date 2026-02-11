#!/usr/bin/env bash
set -euo pipefail

ENV_FILE="${ENV_FILE:-.env.local}"
DEFAULT_KEYS=("AGENT_FACTORY_SECRET" "SESSION_SECRET" "RUNNER_HMAC_KEY")

umask 077
touch "$ENV_FILE"
chmod 600 "$ENV_FILE"

keys=("$@")
if [ "${#keys[@]}" -eq 0 ]; then
  keys=("${DEFAULT_KEYS[@]}")
fi

set_key() {
  local key="$1"
  local value="$2"

  awk -v k="$key" -v v="$value" '
    BEGIN { found=0 }
    $0 ~ "^"k"=" { print k"="v; found=1; next }
    { print }
    END { if (!found) print k"="v }
  ' "$ENV_FILE" > "${ENV_FILE}.tmp"
  mv "${ENV_FILE}.tmp" "$ENV_FILE"
}

for key in "${keys[@]}"; do
  if grep -q "^${key}=" "$ENV_FILE"; then
    echo "Exists: ${key}"
    continue
  fi
  value="$(openssl rand -hex 32)"
  set_key "$key" "$value"
  echo "Generated: ${key}"
done
