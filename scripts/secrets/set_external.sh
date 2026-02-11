#!/usr/bin/env bash
set -euo pipefail

ENV_FILE="${ENV_FILE:-.env.local}"

if [ "$#" -eq 0 ]; then
  echo "Usage: $0 <KEY> [KEY...]" >&2
  exit 1
fi

umask 077
touch "$ENV_FILE"
chmod 600 "$ENV_FILE"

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

for key in "$@"; do
  read -r -s -p "Enter value for ${key}: " value
  echo
  set_key "$key" "$value"
  echo "Stored: ${key}"
done
