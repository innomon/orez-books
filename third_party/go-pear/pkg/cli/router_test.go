package cli

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"strings"
	"testing"
)

// mockCommand implements Command for testing.
type mockCommand struct {
	name        string
	description string
	usage       string
	flags       *flag.FlagSet
	runFunc     func(ctx context.Context, stdout, stderr io.Writer) error

	flagMessage string
}

func newMockCommand(name, desc string, runFunc func(ctx context.Context, stdout, stderr io.Writer) error) *mockCommand {
	cmd := &mockCommand{
		name:        name,
		description: desc,
		runFunc:     runFunc,
	}
	cmd.flags = flag.NewFlagSet(name, flag.ContinueOnError)
	cmd.flags.StringVar(&cmd.flagMessage, "msg", "default", "test message flag")
	return cmd
}

func (m *mockCommand) Name() string        { return m.name }
func (m *mockCommand) Description() string { return m.description }
func (m *mockCommand) Usage() string       { return m.usage }
func (m *mockCommand) ParseFlags(args []string) error {
	return m.flags.Parse(args)
}
func (m *mockCommand) Run(ctx context.Context, stdout, stderr io.Writer) error {
	if m.runFunc != nil {
		return m.runFunc(ctx, stdout, stderr)
	}
	fmt.Fprintf(stdout, "Executed %s with msg=%s\n", m.name, m.flagMessage)
	return nil
}

func TestRouterRegistrationAndLookup(t *testing.T) {
	r := NewRouter()
	cmd1 := newMockCommand("run", "Run a pear app", nil)
	cmd2 := newMockCommand("seed", "Seed a pear app", nil)

	r.Register(cmd1)
	r.Register(cmd2)

	cmds := r.Commands()
	if len(cmds) != 2 {
		t.Fatalf("expected 2 commands, got %d", len(cmds))
	}
	if cmds[0].Name() != "run" || cmds[1].Name() != "seed" {
		t.Errorf("unexpected command order: %v, %v", cmds[0].Name(), cmds[1].Name())
	}

	found, ok := r.GetCommand("run")
	if !ok || found.Name() != "run" {
		t.Errorf("failed to get command 'run'")
	}

	_, ok = r.GetCommand("nonexistent")
	if ok {
		t.Errorf("expected nonexistent command to return false")
	}
}

func TestRouterExecutionSuccess(t *testing.T) {
	r := NewRouter()
	cmd := newMockCommand("info", "Print info", func(ctx context.Context, stdout, stderr io.Writer) error {
		fmt.Fprintf(stdout, "info success")
		return nil
	})
	r.Register(cmd)

	var stdout, stderr bytes.Buffer
	code := r.Execute(context.Background(), []string{"info"}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("expected exit code 0, got %d, stderr: %s", code, stderr.String())
	}
	if stdout.String() != "info success" {
		t.Fatalf("unexpected stdout: %q", stdout.String())
	}
}

func TestRouterGlobalFlags(t *testing.T) {
	r := NewRouter()
	cmd := newMockCommand("run", "Run app", func(ctx context.Context, stdout, stderr io.Writer) error {
		if r.JSON {
			fmt.Fprintf(stdout, `{"status":"ok"}`)
		} else {
			fmt.Fprintf(stdout, "plain output")
		}
		return nil
	})
	r.Register(cmd)

	// Test --json flag
	var stdout, stderr bytes.Buffer
	code := r.Execute(context.Background(), []string{"--json", "run"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected 0, got %d", code)
	}
	if !r.JSON {
		t.Errorf("expected r.JSON to be true")
	}
	if stdout.String() != `{"status":"ok"}` {
		t.Errorf("unexpected stdout: %s", stdout.String())
	}

	// Test --config flag
	stdout.Reset()
	stderr.Reset()
	code = r.Execute(context.Background(), []string{"--config", "/tmp/test.conf", "run"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected 0, got %d", code)
	}
	if r.Config != "/tmp/test.conf" {
		t.Errorf("expected r.Config='/tmp/test.conf', got %s", r.Config)
	}
}

func TestRouterHelpAndVersion(t *testing.T) {
	r := NewRouter()
	r.Register(newMockCommand("stage", "Stage directory", nil))

	// Version flag
	var stdout, stderr bytes.Buffer
	code := r.Execute(context.Background(), []string{"--version"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected 0, got %d", code)
	}
	if !strings.Contains(stdout.String(), "pear version") {
		t.Errorf("expected version string, got: %s", stdout.String())
	}

	// Help flag
	stdout.Reset()
	stderr.Reset()
	code = r.Execute(context.Background(), []string{"--help"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected 0, got %d", code)
	}
	if !strings.Contains(stdout.String(), "Available Commands:") {
		t.Errorf("expected help usage, got: %s", stdout.String())
	}

	// Empty args shows help
	stdout.Reset()
	stderr.Reset()
	code = r.Execute(context.Background(), []string{}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected 0, got %d", code)
	}
	if !strings.Contains(stdout.String(), "Usage:") {
		t.Errorf("expected usage output, got: %s", stdout.String())
	}
}

func TestRouterUnknownCommand(t *testing.T) {
	r := NewRouter()
	var stdout, stderr bytes.Buffer
	code := r.Execute(context.Background(), []string{"unknowncmd"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit code 1, got %d", code)
	}
	if !strings.Contains(stderr.String(), "unknown command 'unknowncmd'") {
		t.Errorf("expected unknown command error, got: %s", stderr.String())
	}

	// Test with --json
	stdout.Reset()
	stderr.Reset()
	code = r.Execute(context.Background(), []string{"--json", "unknowncmd"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit code 1, got %d", code)
	}
	if !strings.Contains(stderr.String(), `"unknown command: unknowncmd"`) {
		t.Errorf("expected JSON error in stderr, got: %s", stderr.String())
	}
}

func TestRouterCommandFlagPassing(t *testing.T) {
	r := NewRouter()
	cmd := newMockCommand("seed", "Seed app", nil)
	r.Register(cmd)

	var stdout, stderr bytes.Buffer
	code := r.Execute(context.Background(), []string{"seed", "-msg", "custom_val"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected 0, got %d", code)
	}
	if !strings.Contains(stdout.String(), "msg=custom_val") {
		t.Errorf("expected flag to be parsed, got: %s", stdout.String())
	}
}

func TestRouterJSONVersion(t *testing.T) {
	r := NewRouter()
	var stdout, stderr bytes.Buffer
	code := r.Execute(context.Background(), []string{"--json", "--version"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected 0, got %d", code)
	}
	if !strings.Contains(stdout.String(), `"version":`) {
		t.Errorf("expected json version, got: %s", stdout.String())
	}
}

func TestRouterCommandError(t *testing.T) {
	r := NewRouter()
	cmd := newMockCommand("fail", "Failing command", func(ctx context.Context, stdout, stderr io.Writer) error {
		return fmt.Errorf("simulated command failure")
	})
	r.Register(cmd)

	// Plain text error
	var stdout, stderr bytes.Buffer
	code := r.Execute(context.Background(), []string{"fail"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit code 1, got %d", code)
	}
	if !strings.Contains(stderr.String(), "simulated command failure") {
		t.Errorf("expected error message in stderr, got: %s", stderr.String())
	}

	// JSON error
	stdout.Reset()
	stderr.Reset()
	code = r.Execute(context.Background(), []string{"--json", "fail"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit code 1, got %d", code)
	}
	if !strings.Contains(stderr.String(), `"error":"simulated command failure"`) {
		t.Errorf("expected json error in stderr, got: %s", stderr.String())
	}
}

func TestRouterDoubleDash(t *testing.T) {
	r := NewRouter()
	cmd := newMockCommand("run", "Run command", nil)
	r.Register(cmd)

	var stdout, stderr bytes.Buffer
	code := r.Execute(context.Background(), []string{"--", "run", "-msg", "hello"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected 0, got %d", code)
	}
	if !strings.Contains(stdout.String(), "msg=hello") {
		t.Errorf("expected msg=hello, got: %s", stdout.String())
	}
}
