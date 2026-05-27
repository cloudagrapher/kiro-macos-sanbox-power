package executor

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestRunSuccessfulCommand(t *testing.T) {
	result, err := Run(context.Background(), "", 10*time.Second, "echo", "hello")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.TrimSpace(result.Stdout) != "hello" {
		t.Errorf("expected stdout 'hello', got %q", result.Stdout)
	}

	if result.ExitCode != 0 {
		t.Errorf("expected exit code 0, got %d", result.ExitCode)
	}

	if result.Duration <= 0 {
		t.Error("expected positive duration")
	}
}

func TestRunTimeout(t *testing.T) {
	result, err := Run(context.Background(), "", 100*time.Millisecond, "sleep", "10")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.ExitCode == 0 {
		t.Error("expected nonzero exit code for timed out command")
	}

	if !strings.Contains(result.Stderr, "timed out") && result.ExitCode != -1 {
		t.Error("expected timeout indication in result")
	}
}

func TestRunStderrCapture(t *testing.T) {
	result, err := Run(context.Background(), "", 10*time.Second, "sh", "-c", "echo error >&2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.TrimSpace(result.Stderr) != "error" {
		t.Errorf("expected stderr 'error', got %q", result.Stderr)
	}

	if result.ExitCode != 0 {
		t.Errorf("expected exit code 0, got %d", result.ExitCode)
	}
}

func TestRunNonzeroExitCode(t *testing.T) {
	result, err := Run(context.Background(), "", 10*time.Second, "false")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.ExitCode == 0 {
		t.Error("expected nonzero exit code from 'false' command")
	}
}
