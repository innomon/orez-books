package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
)

func TestRunHelpAndVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer

	// --help should return code 0 and show usage
	code := run(context.Background(), []string{"--help"}, &stdout, &stderr)
	if code != 0 {
		t.Errorf("expected exit code 0 for --help, got %d", code)
	}
	if !strings.Contains(stdout.String(), "Pear") {
		t.Errorf("expected help output in stdout, got: %s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()

	// --version should return code 0 and show version
	code = run(context.Background(), []string{"--version"}, &stdout, &stderr)
	if code != 0 {
		t.Errorf("expected exit code 0 for --version, got %d", code)
	}
	if !strings.Contains(stdout.String(), "pear version") {
		t.Errorf("expected version output in stdout, got: %s", stdout.String())
	}
}

func TestRunUnknownCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), []string{"nonexistent-command"}, &stdout, &stderr)
	if code != 1 {
		t.Errorf("expected exit code 1 for unknown command, got %d", code)
	}
	if !strings.Contains(stderr.String(), "unknown command") {
		t.Errorf("expected unknown command error in stderr, got: %s", stderr.String())
	}
}

func TestRunCommandDispatchAndFlags(t *testing.T) {
	var stdout, stderr bytes.Buffer

	// Test info command with JSON flag
	code := run(context.Background(), []string{"--json", "info", "."}, &stdout, &stderr)
	if code != 0 {
		t.Errorf("expected exit code 0 for info --json, got %d. stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"action":"info"`) {
		t.Errorf("expected json output for info, got: %s", stdout.String())
	}
}

func TestRunContextCancellation(t *testing.T) {
	var stdout, stderr bytes.Buffer

	ctx, cancel := context.WithCancel(context.Background())
	// Cancel context immediately
	cancel()

	// Seed with cancelled context should terminate cleanly
	code := run(ctx, []string{"seed", "."}, &stdout, &stderr)
	// It should either return 0 or 1 depending on whether cancel stopped before/after startup,
	// but must never hang or panic
	_ = code
}

func TestRunCommandWithTimeout(t *testing.T) {
	var stdout, stderr bytes.Buffer

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	start := time.Now()
	_ = run(ctx, []string{"seed", "."}, &stdout, &stderr)
	elapsed := time.Since(start)

	if elapsed > 2*time.Second {
		t.Errorf("command took too long to terminate on context timeout: %v", elapsed)
	}
}
