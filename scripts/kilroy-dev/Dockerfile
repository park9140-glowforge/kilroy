# Kilroy dev: official Claude Code devcontainer base + Go/Kilroy and our entrypoint.
# Base matches https://code.claude.com/docs/en/devcontainer (node:20 + npm Claude install).
# We add Kilroy CLI and persist ~/.claude-state for theme/prefs. Container runs as user node; mount volumes at /home/node/.config/claude and /home/node/.claude-state.

# --- Stage 1: build Kilroy ---
FROM golang:1.23-bookworm AS kilroy-builder
ENV GOTOOLCHAIN=auto
WORKDIR /workspace/kilroy

# Build Kilroy from the pinned source checked into this repo (submodule).
# This lets us patch Kilroy on a branch without editing the upstream repo.
COPY third_party/kilroy/go.mod third_party/kilroy/go.sum ./
RUN go mod download
COPY third_party/kilroy/ ./
RUN go build -o /kilroy ./cmd/kilroy

# --- Stage 2: official devcontainer-style base ---
FROM node:20-bookworm

# Devcontainer-like dev tools (see https://github.com/anthropics/claude-code/tree/main/.devcontainer)
# util-linux for runuser (entrypoint runs as root to chown volume, then drops to node)
RUN apt-get update && apt-get install -y --no-install-recommends \
    git curl ca-certificates \
    less procps sudo jq \
    bsdutils util-linux \
    docker.io \
    && rm -rf /var/lib/apt/lists/*

# Install Cursor CLI (provides `agent`, used by Kilroy's `cursor` CLI provider).
# See: https://cursor.com/docs/cli/overview
RUN curl -fsS https://cursor.com/install | bash
RUN set -eu; \
    ver="$(ls -1 /root/.local/share/cursor-agent/versions | sort | tail -n1)"; \
    mkdir -p /usr/local/share/cursor-agent/versions; \
    cp -a "/root/.local/share/cursor-agent/versions/$ver" "/usr/local/share/cursor-agent/versions/$ver"; \
    ln -sf "/usr/local/share/cursor-agent/versions/$ver/cursor-agent" /usr/local/bin/agent; \
    ln -sf "/usr/local/share/cursor-agent/versions/$ver/cursor-agent" /usr/local/bin/cursor-agent; \
    rm -rf /root/.local/share/cursor-agent /root/.local/bin/agent /root/.local/bin/cursor-agent

# Install Claude Code the same way as the official devcontainer
ENV NPM_CONFIG_PREFIX=/usr/local
RUN npm install -g @anthropic-ai/claude-code@latest

# Kilroy binary from builder
COPY --from=kilroy-builder /kilroy /usr/local/bin/kilroy

# Use node user (UID 1000) like the official devcontainer; workspace for project mount
RUN mkdir -p /workspace/project && chown -R node:node /workspace

WORKDIR /workspace

# Persist theme/prefs via volume at $HOME/.claude-state (our entrypoint)
# Copy script runs from mounted project at runtime (no rebuild needed for script or credential changes)
COPY scripts/kilroy-dev/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

ENV TERM=xterm-256color
ENV BROWSER=echo
ENV DEVCONTAINER=true

# Entrypoint runs as root to create/chown .claude-state volume, then runuser to node
ENTRYPOINT ["/entrypoint.sh"]
CMD ["-i", "-c", "echo 'Use headless mode: claude -p \"Your prompt\"'; exec /bin/bash -i"]
