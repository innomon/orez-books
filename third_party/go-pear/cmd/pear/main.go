package main

import (
	"context"
	"io"
	"os"
	"os/signal"
	"syscall"

	"go-pear/pkg/cli"
)

// run executes the Pear CLI application with the given context, args, and output streams,
// returning an integer exit status.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	router := cli.NewRouter()
	cli.RegisterDefaultCommands(router)
	return router.Execute(ctx, args, stdout, stderr)
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}
