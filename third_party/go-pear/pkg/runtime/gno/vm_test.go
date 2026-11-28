package gno

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"go-pear/pkg/hyperdrive"
)

func TestGnoSimpleScriptExecution(t *testing.T) {
	var stdout bytes.Buffer
	vm, err := NewVM(Config{
		Stdout: &stdout,
	})
	if err != nil {
		t.Fatalf("NewVM failed: %v", err)
	}

	src := `package main

func main() {
	println("Hello from GnoVM in Pear!")
}
`

	err = vm.RunScript(context.Background(), "main.gno", src)
	if err != nil {
		t.Fatalf("RunScript failed: %v", err)
	}

	output := stdout.String()
	if !strings.Contains(output, "Hello from GnoVM in Pear!") {
		t.Errorf("unexpected output: %q", output)
	}
}

func TestGnoPearHostPackageImport(t *testing.T) {
	var stdout bytes.Buffer
	vm, err := NewVM(Config{
		Stdout: &stdout,
	})
	if err != nil {
		t.Fatalf("NewVM failed: %v", err)
	}

	src := `package main

import (
	"gno.land/p/pear"
)

func main() {
	println("Pear Version:", pear.Version())
	println("Runtime:", pear.RuntimeName())
}
`

	err = vm.RunScript(context.Background(), "app.gno", src)
	if err != nil {
		t.Fatalf("RunScript with host package failed: %v", err)
	}

	output := stdout.String()
	if !strings.Contains(output, "Pear Version: 0.1.0-dev (gnovm)") ||
		!strings.Contains(output, "Runtime: GnoVM Deterministic Virtual Machine") {
		t.Errorf("unexpected host package output: %q", output)
	}
}

func TestGnoHyperdriveExecution(t *testing.T) {
	drive, err := hyperdrive.NewDrive()
	if err != nil {
		t.Fatalf("NewDrive failed: %v", err)
	}

	gnoApp := []byte(`package main

func main() {
	println("Running Gno app staged inside Hyperdrive!")
}
`)

	_, err = drive.Put("/main.gno", gnoApp, false)
	if err != nil {
		t.Fatalf("Put main.gno failed: %v", err)
	}

	var stdout bytes.Buffer
	vm, err := NewVM(Config{
		Stdout: &stdout,
		Drive:  drive,
	})
	if err != nil {
		t.Fatalf("NewVM failed: %v", err)
	}

	err = vm.RunDrive(context.Background(), drive)
	if err != nil {
		t.Fatalf("RunDrive failed: %v", err)
	}

	output := stdout.String()
	if !strings.Contains(output, "Running Gno app staged inside Hyperdrive!") {
		t.Errorf("unexpected drive execution output: %q", output)
	}
}

func TestGnoHyperbeeAndAutobaseHostIntegration(t *testing.T) {
	// 1. With live Hyperbee & Autobase enabled
	var stdout bytes.Buffer
	vm, err := NewVM(Config{
		Stdout:      &stdout,
		HasHyperbee: true,
		HasAutobase: true,
	})
	if err != nil {
		t.Fatalf("NewVM failed: %v", err)
	}

	src := `package main

import (
	"gno.land/p/pear"
)

func main() {
	if pear.HasHyperbee() {
		println("Hyperbee: supported")
	}
	if pear.HasAutobase() {
		println("Autobase: supported")
	}
}
`
	err = vm.RunScript(context.Background(), "ds_test.gno", src)
	if err != nil {
		t.Fatalf("RunScript failed: %v", err)
	}

	out := stdout.String()
	if !strings.Contains(out, "Hyperbee: supported") || !strings.Contains(out, "Autobase: supported") {
		t.Errorf("unexpected output when enabled: %s", out)
	}

	// 2. With live subsystems disabled (verify they are not hardcoded static stubs)
	var stdoutDisabled bytes.Buffer
	vmDisabled, _ := NewVM(Config{
		Stdout:      &stdoutDisabled,
		HasHyperbee: false,
		HasAutobase: false,
	})
	_ = vmDisabled.RunScript(context.Background(), "ds_test.gno", src)
	outDisabled := stdoutDisabled.String()
	if strings.Contains(outDisabled, "Hyperbee: supported") || strings.Contains(outDisabled, "Autobase: supported") {
		t.Errorf("subsystems should not be reported when disabled: %s", outDisabled)
	}
}
