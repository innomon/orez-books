// Package gno provides the GnoVM deterministic runtime execution harness for Pear applications.
package gno

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"

	gno "github.com/gnolang/gno/gnovm/pkg/gnolang"
	"github.com/gnolang/gno/gnovm/pkg/test"

	"go-pear/pkg/hyperdrive"
)

var (
	// ErrNoEntrypoint is returned when no main.gno or app.gno is found.
	ErrNoEntrypoint = errors.New("gnovm: no .gno entrypoint found (main.gno or app.gno)")
)

// VM represents an isolated GnoVM execution environment.
type VM struct {
	mu          sync.Mutex
	stdout      io.Writer
	stderr      io.Writer
	drive       *hyperdrive.Drive
	hasHyperbee bool
	hasAutobase bool
}

// Config holds initialization options for the GnoVM environment.
type Config struct {
	Stdout      io.Writer
	Stderr      io.Writer
	Drive       *hyperdrive.Drive
	HasHyperbee bool
	HasAutobase bool
}

// NewVM creates and initializes a GnoVM instance with standard libraries and Pear host bridges.
func NewVM(cfg Config) (*VM, error) {
	if cfg.Stdout == nil {
		cfg.Stdout = io.Discard
	}
	if cfg.Stderr == nil {
		cfg.Stderr = io.Discard
	}

	return &VM{
		stdout:      cfg.Stdout,
		stderr:      cfg.Stderr,
		drive:       cfg.Drive,
		hasHyperbee: cfg.HasHyperbee,
		hasAutobase: cfg.HasAutobase,
	}, nil
}

// RunScript parses and executes a standalone Gno source script with an isolated store.
func (vm *VM) RunScript(ctx context.Context, filename, source string) error {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	output := test.OutputWithError(vm.stdout, vm.stderr)
	_, gnoStore := test.ProdStore("", output, nil)

	// Register gno.land/p/pear host package
	driveKeyHex := ""
	if vm.drive != nil {
		driveKeyHex = fmt.Sprintf("%x", vm.drive.Key())
	}
	pearSrc := GeneratePearPkgSource(vm.hasHyperbee, vm.hasAutobase, vm.drive != nil, driveKeyHex)

	pearCtx := test.Context("", "gno.land/p/pear", nil)
	mPear := gno.NewMachineWithOptions(gno.MachineOptions{
		PkgPath: "gno.land/p/pear",
		Output:  vm.stdout,
		Store:   gnoStore,
		Context: pearCtx,
	})
	fnPear, err := mPear.ParseFile("pear.gno", pearSrc)
	if err == nil {
		mPear.RunFiles(fnPear)
	}
	mPear.Release()

	// Register gno.land/p/pear/tui host package
	tuiCtx := test.Context("", "gno.land/p/pear/tui", nil)
	mTui := gno.NewMachineWithOptions(gno.MachineOptions{
		PkgPath: "gno.land/p/pear/tui",
		Output:  vm.stdout,
		Store:   gnoStore,
		Context: tuiCtx,
	})
	fnTui, err := mTui.ParseFile("tui.gno", tuiPkgSource)
	if err == nil {
		mTui.RunFiles(fnTui)
	}
	mTui.Release()

	pkgPath := "main"
	runCtx := test.Context("", pkgPath, nil)
	m := gno.NewMachineWithOptions(gno.MachineOptions{
		PkgPath: pkgPath,
		Output:  vm.stdout,
		Store:   gnoStore,
		Context: runCtx,
	})
	defer m.Release()

	fn, err := m.ParseFile(filename, source)
	if err != nil {
		return fmt.Errorf("gnovm parse error in %s: %w", filename, err)
	}

	done := make(chan error, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				done <- fmt.Errorf("gnovm execution panic: %v", r)
			}
		}()
		m.RunFiles(fn)
		m.RunMain()
		done <- nil
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-done:
		return err
	}
}

// RunDrive finds the entrypoint in a Hyperdrive and executes it within GnoVM.
func (vm *VM) RunDrive(ctx context.Context, drive *hyperdrive.Drive) error {
	vm.drive = drive

	// Check for main.gno or app.gno
	candidates := []string{"/main.gno", "/app.gno", "/src/main.gno", "/src/app.gno"}
	var entryPath string
	var sourceBytes []byte

	for _, cand := range candidates {
		data, _, err := drive.Get(cand)
		if err == nil && len(data) > 0 {
			entryPath = cand
			sourceBytes = data
			break
		}
	}

	if entryPath == "" {
		return ErrNoEntrypoint
	}

	return vm.RunScript(ctx, strings.TrimPrefix(entryPath, "/"), string(sourceBytes))
}
