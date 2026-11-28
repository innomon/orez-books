package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"go-pear/pkg/hyperbeam"
)

// BeamCmd implements "pear beam [options] [passphrase]".
type BeamCmd struct {
	BaseCommand
	Phrase  string
	Words   int
	Timeout time.Duration
	Port    int

	// For test injection
	Stdin  io.Reader
	Stdout io.Writer
}

// NewBeamCmd creates a new BeamCmd instance.
func NewBeamCmd(r *Router) *BeamCmd {
	cmd := &BeamCmd{}
	cmd.SetRouter(r)
	return cmd
}

func (c *BeamCmd) Name() string { return "beam" }
func (c *BeamCmd) Description() string {
	return "Establish an end-to-end encrypted 1-to-1 P2P pipe over HyperDHT"
}
func (c *BeamCmd) Usage() string {
	return "pear beam [--words <count>] [--timeout <duration>] [--port <port>] [passphrase]"
}

func (c *BeamCmd) ParseFlags(args []string) error {
	c.Phrase = ""
	c.Words = hyperbeam.DefaultWordCount
	c.Timeout = hyperbeam.DefaultTimeout
	c.Port = 0

	c.flags = flag.NewFlagSet("beam", flag.ContinueOnError)
	c.flags.IntVar(&c.Words, "words", hyperbeam.DefaultWordCount, "Number of words for generated passphrase")
	c.flags.DurationVar(&c.Timeout, "timeout", hyperbeam.DefaultTimeout, "Timeout waiting for peer connection")
	c.flags.IntVar(&c.Port, "port", 0, "Port for P2P listener (0 for auto)")

	if err := c.flags.Parse(args); err != nil {
		return err
	}

	if c.flags.NArg() > 0 {
		c.Phrase = c.flags.Arg(0)
	}

	return nil
}

func (c *BeamCmd) Run(ctx context.Context, stdout, stderr io.Writer) error {
	inReader := c.Stdin
	if inReader == nil {
		inReader = os.Stdin
	}
	outWriter := c.Stdout
	if outWriter == nil {
		outWriter = stdout
	}

	beam, err := hyperbeam.New(hyperbeam.Options{
		Port:    c.Port,
		Timeout: c.Timeout,
	})
	if err != nil {
		return fmt.Errorf("failed to init hyperbeam: %w", err)
	}
	defer beam.Close()

	if c.Phrase == "" {
		// Server / Initiator Mode: Generate passphrase and listen
		phrase, err := hyperbeam.GeneratePassphrase(c.Words)
		if err != nil {
			return fmt.Errorf("failed to generate passphrase: %w", err)
		}

		if c.IsJSON() {
			out := map[string]interface{}{
				"action":  "beam",
				"mode":    "listen",
				"phrase":  phrase,
				"timeout": c.Timeout.String(),
				"status":  "listening",
			}
			_ = json.NewEncoder(stderr).Encode(out)
		} else {
			fmt.Fprintf(stderr, "🍐 Pear Beam Tunnel: Listening for Peer\n")
			fmt.Fprintf(stderr, "==================================================\n")
			fmt.Fprintf(stderr, "Passphrase:   %s\n", phrase)
			fmt.Fprintf(stderr, "Connect with: pear beam %s\n", phrase)
			fmt.Fprintf(stderr, "==================================================\n")
			fmt.Fprintf(stderr, "Waiting for remote peer to connect...\n")
		}

		conn, err := beam.Listen(ctx, phrase)
		if err != nil {
			return fmt.Errorf("beam listen failed: %w", err)
		}
		if !c.IsJSON() {
			fmt.Fprintf(stderr, "Peer connected! Streaming encrypted data...\n")
		}

		return hyperbeam.Pipe(ctx, conn, inReader, outWriter)
	}

	// Client / Receiver Mode: Connect to provided passphrase
	normPhrase := hyperbeam.NormalizePassphrase(c.Phrase)
	if c.IsJSON() {
		out := map[string]interface{}{
			"action":  "beam",
			"mode":    "connect",
			"phrase":  normPhrase,
			"timeout": c.Timeout.String(),
			"status":  "connecting",
		}
		_ = json.NewEncoder(stderr).Encode(out)
	} else {
		fmt.Fprintf(stderr, "🍐 Pear Beam Tunnel: Connecting to Peer\n")
		fmt.Fprintf(stderr, "==================================================\n")
		fmt.Fprintf(stderr, "Passphrase:   %s\n", normPhrase)
		fmt.Fprintf(stderr, "==================================================\n")
		fmt.Fprintf(stderr, "Rendezvousing over HyperDHT...\n")
	}

	conn, err := beam.Connect(ctx, normPhrase)
	if err != nil {
		return fmt.Errorf("beam connect failed: %w", err)
	}
	if !c.IsJSON() {
		fmt.Fprintf(stderr, "Connected to peer! Streaming encrypted data...\n")
	}

	return hyperbeam.Pipe(ctx, conn, inReader, outWriter)
}
