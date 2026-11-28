// Package cli provides a zero-dependency, handcrafted command registry and router
// for the go-pear CLI application.
package cli

import (
	"context"
	"io"
)

// Command defines the contract for subcommands supported by the pear CLI.
type Command interface {
	// Name returns the subcommand invocation name (e.g. "run", "seed", "stage").
	Name() string

	// Description returns a concise summary of what the subcommand does.
	Description() string

	// Usage returns command usage instructions and argument details.
	Usage() string

	// ParseFlags parses subcommand-specific arguments.
	ParseFlags(args []string) error

	// Run executes the command logic.
	Run(ctx context.Context, stdout, stderr io.Writer) error
}
