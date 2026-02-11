# Kilroy dev: official Claude Code devcontainer base + Go/Kilroy and our entrypoint.
# Base matches https://code.claude.com/docs/en/devcontainer (node:20 + npm Claude install).
# We add Kilroy CLI and persist ~/.claude-state for theme/prefs. Container runs as user node; mount volumes at /home/node/.config/claude and /home/node/.claude-state.

# --- Stage 1: build Kilroy ---
FROM golang:1.23-bookworm AS kilroy-builder
ENV GOTOOLCHAIN=auto
RUN git clone --depth 1 https://github.com/danshapiro/kilroy.git /workspace/kilroy \
    && cd /workspace/kilroy \
    && go build -o /kilroy ./cmd/kilroy

# --- Stage 2: official devcontainer-style base ---
FROM node:20-bookworm

# Devcontainer-like dev tools (see https://github.com/anthropics/claude-code/tree/main/.devcontainer)
# util-linux for runuser (entrypoint runs as root to chown volume, then drops to node)
RUN apt-get update && apt-get install -y --no-install-recommends \
    git curl ca-certificates \
    less procps sudo jq \
    bsdutils util-linux \
    && rm -rf /var/lib/apt/lists/*

# Install Claude Code the same way as the official devcontainer
ENV NPM_CONFIG_PREFIX=/usr/local
RUN npm install -g @anthropic-ai/claude-code@latest

# Kilroy binary from builder
COPY --from=kilroy-builder /kilroy /usr/local/bin/kilroy

# Use node user (UID 1000) like the official devcontainer; workspace for project mount
RUN mkdir -p /workspace/project && chown -R node:node /workspace

WORKDIR /workspace

# Persist theme/prefs via volume at $HOME/.claude-state (our entrypoint)
COPY scripts/kilroy-dev/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

ENV TERM=xterm-256color
ENV BROWSER=echo
ENV DEVCONTAINER=true

# Entrypoint runs as root to create/chown .claude-state volume, then runuser to node
ENTRYPOINT ["/entrypoint.sh"]
CMD ["-i", "-c", "echo 'Use headless mode: claude -p \"Your prompt\"'; exec /bin/bash -i"]
