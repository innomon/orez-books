package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"go-pear/pkg/logger"
)

// Version info for go-pear.
var (
	Version   = "0.1.0-dev"
	CommitSHA = "none"
	BuildDate = "unknown"
)

// Router manages command registration, global flag processing, and dispatching.
type Router struct {
	commands map[string]Command
	order    []string

	// Global flag values
	JSON    bool
	Verbose bool
	Config  string
	Help    bool
	ShowVer bool

	globalFlags *flag.FlagSet
}

// NewRouter initializes an empty command router.
func NewRouter() *Router {
	r := &Router{
		commands: make(map[string]Command),
		order:    make([]string, 0),
	}
	r.initGlobalFlags()
	return r
}

func (r *Router) initGlobalFlags() {
	r.globalFlags = flag.NewFlagSet("pear", flag.ContinueOnError)
	r.globalFlags.SetOutput(io.Discard)

	r.globalFlags.BoolVar(&r.JSON, "json", false, "Output results in JSON format")
	r.globalFlags.BoolVar(&r.Verbose, "verbose", false, "Enable verbose output")
	r.globalFlags.BoolVar(&r.Verbose, "v", false, "Enable verbose output (shorthand)")
	r.globalFlags.StringVar(&r.Config, "config", "", "Path to configuration file")
	r.globalFlags.BoolVar(&r.Help, "help", false, "Display help and usage information")
	r.globalFlags.BoolVar(&r.Help, "h", false, "Display help and usage information (shorthand)")
	r.globalFlags.BoolVar(&r.ShowVer, "version", false, "Display version information")
}

// Register adds a new subcommand to the router.
func (r *Router) Register(cmd Command) {
	name := cmd.Name()
	if _, exists := r.commands[name]; !exists {
		r.order = append(r.order, name)
	}
	r.commands[name] = cmd
}

// GetCommand retrieves a registered command by name.
func (r *Router) GetCommand(name string) (Command, bool) {
	cmd, ok := r.commands[name]
	return cmd, ok
}

// Commands returns all registered commands in registration order.
func (r *Router) Commands() []Command {
	cmds := make([]Command, 0, len(r.order))
	for _, name := range r.order {
		cmds = append(cmds, r.commands[name])
	}
	return cmds
}

// PrintUsage writes standard help documentation to the specified writer.
func (r *Router) PrintUsage(w io.Writer) {
	fmt.Fprintf(w, "Pear - Peer-to-peer Application Runtime (Go Engine)\n\n")
	fmt.Fprintf(w, "Usage:\n  pear [global flags] <command> [command flags] [arguments...]\n\n")
	fmt.Fprintf(w, "Global Flags:\n")
	fmt.Fprintf(w, "  --json         Output results in JSON format\n")
	fmt.Fprintf(w, "  -v, --verbose  Enable verbose output\n")
	fmt.Fprintf(w, "  --config       Path to configuration file\n")
	fmt.Fprintf(w, "  -h, --help     Display help and usage information\n")
	fmt.Fprintf(w, "  --version      Display version information\n\n")

	fmt.Fprintf(w, "Available Commands:\n")
	for _, cmd := range r.Commands() {
		fmt.Fprintf(w, "  %-12s %s\n", cmd.Name(), cmd.Description())
	}
	fmt.Fprintf(w, "\nRun 'pear <command> --help' for command-specific options.\n")
}

// PrintVersion writes version information to the specified writer.
func (r *Router) PrintVersion(w io.Writer) {
	if r.JSON {
		fmt.Fprintf(w, "{\"version\":\"%s\",\"commit\":\"%s\",\"build_date\":\"%s\"}\n", Version, CommitSHA, BuildDate)
		return
	}
	fmt.Fprintf(w, "pear version %s (commit: %s, built: %s)\n", Version, CommitSHA, BuildDate)
}

// Execute processes command-line arguments and dispatches to the matching subcommand.
// Returns an exit code (0 for success, non-zero on error).
func (r *Router) Execute(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if stdout == nil {
		stdout = os.Stdout
	}
	if stderr == nil {
		stderr = os.Stderr
	}

	// Reset state for each execution
	r.initGlobalFlags()

	// Separate global flags from subcommand and subcommand arguments
	var globalArgs []string
	var cmdName string
	var cmdArgs []string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			if i+1 < len(args) {
				cmdName = args[i+1]
				cmdArgs = args[i+2:]
			}
			break
		}

		if len(arg) > 0 && arg[0] == '-' {
			// Check if flag takes a separate value (e.g., --config path)
			if arg == "--config" && i+1 < len(args) {
				globalArgs = append(globalArgs, arg, args[i+1])
				i++
				continue
			}
			globalArgs = append(globalArgs, arg)
			continue
		}

		// First non-flag argument is the subcommand name
		cmdName = arg
		cmdArgs = args[i+1:]
		break
	}

	// Parse global flags
	if err := r.globalFlags.Parse(globalArgs); err != nil {
		fmt.Fprintf(stderr, "Error: %v\n", err)
		r.PrintUsage(stderr)
		return 1
	}

	logLevel := "INFO"
	if r.Verbose {
		logLevel = "DEBUG"
	}
	_, _ = logger.Init(logger.Config{
		Level:          logLevel,
		ConsoleEnabled: !r.JSON,
		ConsoleWriter:  stderr,
	})

	if r.ShowVer {
		r.PrintVersion(stdout)
		return 0
	}

	if r.Help && cmdName == "" {
		r.PrintUsage(stdout)
		return 0
	}

	if cmdName == "" {
		r.PrintUsage(stdout)
		return 0
	}

	cmd, found := r.GetCommand(cmdName)
	if !found {
		if r.JSON {
			fmt.Fprintf(stderr, "{\"error\":\"unknown command: %s\"}\n", cmdName)
		} else {
			fmt.Fprintf(stderr, "Error: unknown command '%s'\n\n", cmdName)
			r.PrintUsage(stderr)
		}
		return 1
	}

	if err := cmd.ParseFlags(cmdArgs); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		if r.JSON {
			fmt.Fprintf(stderr, "{\"error\":\"%s\"}\n", err.Error())
		} else {
			fmt.Fprintf(stderr, "Error parsing flags for '%s': %v\n", cmdName, err)
		}
		return 1
	}

	if err := cmd.Run(ctx, stdout, stderr); err != nil {
		if r.JSON {
			fmt.Fprintf(stderr, "{\"error\":\"%s\"}\n", err.Error())
		} else {
			fmt.Fprintf(stderr, "Error: %v\n", err)
		}
		return 1
	}

	return 0
}
