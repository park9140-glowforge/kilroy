# Using Claude in the container (headless mode)

The image is based on the [official Claude Code devcontainer](https://code.claude.com/docs/en/devcontainer) (node:20 + npm install of `@anthropic-ai/claude-code`), with Kilroy CLI and our entrypoint added. The container runs as user **node**; mount volumes at `/home/node/.config/claude` and `/home/node/.claude-state` (update verify-and-run.sh / docker-compose if they still use `/home/app`).

The interactive `claude` REPL **locks up** in this Docker environment. Use **headless (print) mode** instead.

## In the container shell

```bash
# One-off prompt
claude -p "Your prompt here"

# With tool access (no permission prompts; container is isolated)
claude -p "List the main.go package" --allowedTools Read
claude -p "Run the tests" --allowedTools Bash,Read,Edit
```

## Examples

```bash
claude -p "Summarize this repository"
claude -p "What does main.go do?" --allowedTools Read
claude -p "Run: go build ./..." --allowedTools Bash
```

Auth is already in the volume if you ran `copy-auth-from-host.sh` or logged in before. You do **not** need to run `claude` or `claude --dangerously-skip-permissions` interactively.
