package gno

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
)

func TestGnoVMTUIPackage(t *testing.T) {
	out := &bytes.Buffer{}
	vm, err := NewVM(Config{
		Stdout: out,
	})
	if err != nil {
		t.Fatalf("failed to create VM: %v", err)
	}

	src := `package main

import (
	"gno.land/p/pear/tui"
)

func main() {
	app := tui.New("Decentralized Peer Terminal")
	app.AddText("Connected to Swarm mesh")
	app.AddProgress("Sync Progress", 0.90)
	println(app.Render())
}
`

	err = vm.RunScript(context.Background(), "main.gno", src)
	if err != nil {
		t.Fatalf("RunScript failed: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "Decentralized Peer Terminal") {
		t.Errorf("expected rendered window title in output, got: %s", output)
	}
	if !strings.Contains(output, "Connected to Swarm mesh") {
		t.Errorf("expected rendered text widget in output, got: %s", output)
	}
	if !strings.Contains(output, "Sync Progress") {
		t.Errorf("expected rendered progress widget in output, got: %s", output)
	}
}

func TestTUIRunnerReactiveLoop(t *testing.T) {
	store := newTestStateStore(t)

	// Write initial state
	_ = store.Set([]byte("status"), []byte("online"))

	out := &bytes.Buffer{}
	in := bytes.NewReader([]byte{})
	vm, _ := NewVM(Config{Stdout: ioDiscard{}})
	runner := NewTUIRunner(vm, out, in)

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	script := `package main
func main() {}`

	err := runner.RunReactiveLoop(ctx, script, store)
	if err != nil && err != context.DeadlineExceeded {
		t.Fatalf("RunReactiveLoop error: %v", err)
	}

	if !strings.Contains(out.String(), "Pear GnoVM Dynamic TUI") {
		t.Errorf("runner output missing TUI title: %s", out.String())
	}
}

type ioDiscard struct{}

func (ioDiscard) Write(p []byte) (int, error) { return len(p), nil }
