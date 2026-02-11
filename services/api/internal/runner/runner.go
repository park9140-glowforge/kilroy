package runner

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
)

// Config holds global CLI configuration. Retained for backwards compatibility
// with callers that use NewRunner(cfg) and the Run method.
type Config struct {
	CLI   string
	Model string
}

// RunConfig holds per-request dispatch configuration.
type RunConfig struct {
	CLI   string // "claude" or "cursor-agent"
	Model string // e.g. "opus", "sonnet", "gpt-5.2"
	Task  string // the task/prompt to execute
}

// Runner executes CLI agent commands. Use RunTask for per-request dispatch
// or the legacy Run/Execute methods for backwards compatibility.
type Runner struct {
	Config Config
}

// NewRunner creates a Runner with the given Config.
// Retained for backwards compatibility with existing callers.
func NewRunner(cfg Config) *Runner {
	return &Runner{
		Config: cfg,
	}
}

// NewRunnerSimple creates a Runner with no global config.
// Use this when all configuration is supplied per-request via RunTask.
func NewRunnerSimple() *Runner {
	return &Runner{}
}

// RunTask builds and executes the correct CLI command based on a per-request
// RunConfig. The command construction is:
//   - claude:       claude --print --model <model> --dangerously-skip-permissions "<task>"
//   - cursor-agent: cursor-agent --print "<task>"
//
// Output lines are streamed to outputCh (if non-nil). The complete combined
// output is returned along with any execution error.
func (r *Runner) RunTask(ctx context.Context, cfg RunConfig, outputCh chan<- string) (string, error) {
	command, args, err := buildCommand(cfg)
	if err != nil {
		return "", err
	}
	return r.Execute(ctx, command, args, outputCh)
}

// buildCommand translates a RunConfig into a CLI command and argument list.
func buildCommand(cfg RunConfig) (string, []string, error) {
	switch cfg.CLI {
	case "claude":
		args := []string{
			"--print",
			"--model", cfg.Model,
			"--dangerously-skip-permissions",
			cfg.Task,
		}
		return "claude", args, nil

	case "cursor-agent":
		args := []string{
			"--print",
			cfg.Task,
		}
		return "cursor-agent", args, nil

	default:
		return "", nil, fmt.Errorf("unsupported CLI %q: must be \"claude\" or \"cursor-agent\"", cfg.CLI)
	}
}

// Run constructs a command from the global Config and executes it.
// Retained for backwards compatibility; prefer RunTask for new code.
func (r *Runner) Run(ctx context.Context, task string, outputCh chan<- string) (string, error) {
	var args []string
	if r.Config.Model != "" {
		args = append(args, r.Config.Model)
	}
	args = append(args, task)

	return r.Execute(ctx, r.Config.CLI, args, outputCh)
}

// Execute runs the given command with arguments.
// It streams stdout and stderr to outputCh line by line.
// It returns the combined output and any error.
func (r *Runner) Execute(ctx context.Context, command string, args []string, outputCh chan<- string) (string, error) {
	// Create a pipe to capture stdout and stderr
	pr, pw := io.Pipe()

	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Stdout = pw
	cmd.Stderr = pw

	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("failed to start command: %w", err)
	}

	var fullOutput strings.Builder
	var wg sync.WaitGroup
	wg.Add(1)

	// Read from the pipe in a separate goroutine
	go func() {
		defer wg.Done()
		scanner := bufio.NewScanner(pr)
		for scanner.Scan() {
			line := scanner.Text()
			if outputCh != nil {
				outputCh <- line
			}
			fullOutput.WriteString(line + "\n")
		}
	}()

	// Wait for the command to finish
	err := cmd.Wait()

	// Close the write end of the pipe so the scanner can finish
	pw.Close()

	// Wait for the scanner to finish reading
	wg.Wait()

	if err != nil {
		return fullOutput.String(), fmt.Errorf("command execution failed: %w", err)
	}

	return fullOutput.String(), nil
}
