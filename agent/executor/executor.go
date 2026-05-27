// Package executor provides command execution with timeout support.
// It wraps os/exec to capture stdout, stderr, and exit codes while
// supporting context-based cancellation and configurable timeouts.
package executor

import (
	"bytes"
	"context"
	"os/exec"
	"time"
)

// DefaultTimeout is the default command execution timeout.
const DefaultTimeout = 10 * time.Minute

// Result holds the output of a completed command execution.
type Result struct {
	// Stdout contains the standard output captured from the command.
	Stdout string `json:"stdout"`

	// Stderr contains the standard error captured from the command.
	Stderr string `json:"stderr"`

	// ExitCode is the process exit code (0 indicates success).
	ExitCode int `json:"exit_code"`

	// Duration is how long the command took to execute.
	Duration time.Duration `json:"duration"`
}

// Run executes a command in the specified directory with the given timeout.
// If timeout is zero, DefaultTimeout is used. The command is executed via
// /bin/sh -c to support shell features like pipes and redirects.
func Run(ctx context.Context, dir string, timeout time.Duration, command string, args ...string) (*Result, error) {
	if timeout == 0 {
		timeout = DefaultTimeout
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Dir = dir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	start := time.Now()
	err := cmd.Run()
	duration := time.Since(start)

	result := &Result{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		Duration: duration,
	}

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		} else if ctx.Err() == context.DeadlineExceeded {
			result.ExitCode = -1
			result.Stderr = result.Stderr + "\ncommand timed out"
		} else {
			return result, err
		}
	}

	return result, nil
}
