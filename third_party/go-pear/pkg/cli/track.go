package cli

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go-pear/pkg/corestore"
	"go-pear/pkg/hypercore"
	"go-pear/pkg/hypertracker"
)

// TrackCmd implements "pear track [--interval <duration>] [--store <path>] [target]".
type TrackCmd struct {
	BaseCommand
	Target   string
	Interval time.Duration
	Store    string
	Once     bool
}

// NewTrackCmd creates a new TrackCmd instance.
func NewTrackCmd(r *Router) *TrackCmd {
	cmd := &TrackCmd{}
	cmd.SetRouter(r)
	return cmd
}

func (c *TrackCmd) Name() string { return "track" }
func (c *TrackCmd) Description() string {
	return "Monitor real-time network throughput, peer connections, and Hypercore telemetry"
}
func (c *TrackCmd) Usage() string {
	return "pear track [--interval <duration>] [--store <path>] [--once] [target]"
}

func (c *TrackCmd) ParseFlags(args []string) error {
	c.Target = ""
	c.Interval = 1 * time.Second
	c.Store = ""
	c.Once = false

	c.flags = flag.NewFlagSet("track", flag.ContinueOnError)
	c.flags.DurationVar(&c.Interval, "interval", 1*time.Second, "Telemetry polling interval")
	c.flags.StringVar(&c.Store, "store", "", "Path to storage directory")
	c.flags.BoolVar(&c.Once, "once", false, "Output single telemetry snapshot and exit")

	if err := c.flags.Parse(args); err != nil {
		return err
	}

	if c.flags.NArg() > 0 {
		c.Target = c.flags.Arg(0)
	}

	return nil
}

func (c *TrackCmd) Run(ctx context.Context, stdout, stderr io.Writer) error {
	tracker := hypertracker.New()

	// If target or store specified, load Hypercore
	if c.Target != "" || c.Store != "" {
		storeDir := c.Store
		if storeDir == "" {
			storeDir = filepath.Join(os.TempDir(), "go-pear-track-store")
		}

		store, err := corestore.New(corestore.Options{Storage: storeDir})
		if err == nil {
			if strings.HasPrefix(c.Target, "pear://") {
				cleanKey := strings.TrimPrefix(c.Target, "pear://")
				if rawKey, err := hex.DecodeString(cleanKey); err == nil && len(rawKey) == 32 {
					var pk [32]byte
					copy(pk[:], rawKey)
					core, _ := store.Get(corestore.GetOptions{KeyPair: &hypercore.KeyPair{PublicKey: pk}})
					if core != nil {
						tracker.TrackCore(core)
					}
				}
			}
			for _, core := range store.Cores() {
				tracker.TrackCore(core)
			}
		}
	}

	if c.Once {
		snap := tracker.Snapshot()
		if c.IsJSON() {
			return json.NewEncoder(stdout).Encode(snap)
		}
		c.printSnapshot(stdout, snap)
		return nil
	}

	stream := tracker.Subscribe(ctx, c.Interval)
	for {
		select {
		case <-ctx.Done():
			return nil
		case snap, ok := <-stream:
			if !ok {
				return nil
			}
			if c.IsJSON() {
				_ = json.NewEncoder(stdout).Encode(snap)
			} else {
				c.printSnapshot(stdout, snap)
			}
		}
	}
}

func (c *TrackCmd) printSnapshot(w io.Writer, snap *hypertracker.TelemetrySnapshot) {
	fmt.Fprintf(w, "\n🍐 Pear Network & Hypercore Telemetry [%s]\n", snap.Timestamp.Format("15:04:05"))
	fmt.Fprintf(w, "======================================================================\n")
	fmt.Fprintf(w, "Bandwidth:  ▲ %s (%s total)  |  ▼ %s (%s total)\n",
		snap.UploadRateFormatted, hypertracker.FormatBytes(snap.TotalBytesUploaded),
		snap.DownloadRateFormat, hypertracker.FormatBytes(snap.TotalBytesDownloaded))
	fmt.Fprintf(w, "Swarm:      Active Peers: %d  |  DHT Addr: %s\n",
		snap.Swarm.ActivePeersCount, snap.Swarm.DHTAddr)
	fmt.Fprintf(w, "----------------------------------------------------------------------\n")
	if len(snap.Cores) == 0 {
		fmt.Fprintf(w, "No active Hypercores attached to tracker.\n")
	} else {
		fmt.Fprintf(w, "%-16s %8s %12s %10s %10s\n", "CORE KEY", "BLOCKS", "TOTAL BYTES", "UPLOAD", "DOWNLOAD")
		for _, cm := range snap.Cores {
			shortKey := cm.KeyHex
			if len(shortKey) > 12 {
				shortKey = shortKey[:12] + "..."
			}
			fmt.Fprintf(w, "%-16s %8d %12s %10s %10s\n",
				shortKey, cm.Length, hypertracker.FormatBytes(cm.BytesTotal),
				cm.UploadRateFormatted, cm.DownloadRateFormat)
		}
	}
	fmt.Fprintf(w, "======================================================================\n")
}
