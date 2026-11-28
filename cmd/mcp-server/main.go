package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"orez-books/pkg/config"
	"orez-books/pkg/database"
	"orez-books/pkg/replication"
)

func main() {
	dbPath := flag.String("db", "", "Path to the Orez Books SQLite database")
	transport := flag.String("transport", "stdio", "Transport to use (stdio or sse)")
	addr := flag.String("addr", "localhost:8080", "Address for SSE transport")
	flag.Parse()

	if *dbPath == "" {
		fmt.Fprintf(os.Stderr, "Error: -db flag is required\n")
		os.Exit(1)
	}

	// Initialize database manager
	dbManager := database.NewManager()
	if err := dbManager.Connect(*dbPath); err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting to database: %v\n", err)
		os.Exit(1)
	}
	defer dbManager.Close()

	// Initialize MCP server
	mcpServer := NewMCPServer(dbManager)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if cfg, cfgErr := config.NewConfig("OrezBooks"); cfgErr == nil {
		if rc := cfg.GetReplicationConfig(); rc.Enabled {
			replSvc := replication.NewService(dbManager, replication.Options{
				Config:        rc,
				PreSyncBackup: true,
			})
			if err := replSvc.Start(ctx); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: failed to start replication service: %v\n", err)
			} else {
				mcpServer.SetReplicationService(replSvc)
				defer replSvc.Stop()
			}
		}
	}

	// Run MCP server
	if err := mcpServer.Run(ctx, *transport, *addr); err != nil {
		fmt.Fprintf(os.Stderr, "Error running MCP server: %v\n", err)
		os.Exit(1)
	}
}
