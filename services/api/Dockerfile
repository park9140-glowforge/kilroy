FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy dependency manifests first for layer caching
COPY go.mod go.sum ./

RUN go mod download

# Copy all source code
COPY . .

# Build a static binary
RUN go build -o /server ./cmd/server

# --- Runtime stage ---
FROM alpine:3.21

# System packages: wget for health checks, git for agent workspace ops,
# nodejs + npm for CLI tools
RUN apk add --no-cache wget git nodejs npm

# Install AI agent CLI tools globally via npm.
# - @anthropic-ai/claude-code: Claude Code CLI (authenticates via CLAUDE_CODE_OAUTH_TOKEN)
#
# NOTE: cursor-agent does not have a published npm package (@anthropic-ai/cursor-agent).
# When a package becomes available, add it to the npm install line below.
# Authenticates via CURSOR_API_KEY env var passed by docker-compose.
RUN npm install -g @anthropic-ai/claude-code

# Non-root user required: claude CLI refuses --dangerously-skip-permissions as root
RUN adduser -D -h /home/agent agent
WORKDIR /app

COPY --from=builder /server /app/server

# Agent workspaces volume will be owned by this user
RUN mkdir -p /agents && chown agent:agent /agents

USER agent

EXPOSE 8080

CMD ["/app/server"]
