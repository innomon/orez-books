package cli

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"go-pear/pkg/corestore"
	"go-pear/pkg/hypercore"
	"go-pear/pkg/hyperdrive"
	"go-pear/pkg/localdrive"
	"go-pear/pkg/mirrordrive"
)

// MirrorCmd implements "pear mirror [flags] <src> <dest>".
type MirrorCmd struct {
	BaseCommand
	Src    string
	Dst    string
	Live   bool
	Prune  bool
	DryRun bool
	Prefix string
	Store  string
}

// NewMirrorCmd creates a new MirrorCmd instance.
func NewMirrorCmd(r *Router) *MirrorCmd {
	cmd := &MirrorCmd{}
	cmd.SetRouter(r)
	return cmd
}

func (c *MirrorCmd) Name() string { return "mirror" }
func (c *MirrorCmd) Description() string {
	return "Mirror and sync datasets between local directories and pear:// Hyperdrives"
}
func (c *MirrorCmd) Usage() string {
	return "pear mirror [--live] [--prune] [--dry-run] [--prefix <path>] [--store <path>] <src> <dest>"
}

func (c *MirrorCmd) ParseFlags(args []string) error {
	c.Src = ""
	c.Dst = ""
	c.Live = false
	c.Prune = false
	c.DryRun = false
	c.Prefix = ""
	c.Store = ""

	c.flags = flag.NewFlagSet("mirror", flag.ContinueOnError)
	c.flags.BoolVar(&c.Live, "live", false, "Continuously synchronize changes in real-time")
	c.flags.BoolVar(&c.Prune, "prune", false, "Delete destination files not present in source")
	c.flags.BoolVar(&c.DryRun, "dry-run", false, "Calculate and display planned changes without modifying destination")
	c.flags.StringVar(&c.Prefix, "prefix", "", "Subtree prefix path to mirror")
	c.flags.StringVar(&c.Store, "store", "", "Storage directory for Hypercore caches")

	if err := c.flags.Parse(args); err != nil {
		return err
	}

	if c.flags.NArg() >= 2 {
		c.Src = c.flags.Arg(0)
		c.Dst = c.flags.Arg(1)
	} else {
		return fmt.Errorf("mirror requires both <src> and <dest>. Usage: %s", c.Usage())
	}

	return nil
}

func (c *MirrorCmd) Run(ctx context.Context, stdout, stderr io.Writer) error {
	srcDrive, err := c.resolveDrive(c.Src)
	if err != nil {
		return fmt.Errorf("failed to open source %s: %w", c.Src, err)
	}

	dstDrive, err := c.resolveDrive(c.Dst)
	if err != nil {
		return fmt.Errorf("failed to open destination %s: %w", c.Dst, err)
	}

	opts := &mirrordrive.Options{
		Prefix: c.Prefix,
		Prune:  c.Prune,
		DryRun: c.DryRun,
		OnAdd: func(entry *hyperdrive.Entry) {
			if !c.IsJSON() {
				fmt.Fprintf(stdout, "  + ADD    %s (%d bytes)\n", entry.Path, entry.Size)
			}
		},
		OnUpdate: func(entry *hyperdrive.Entry) {
			if !c.IsJSON() {
				fmt.Fprintf(stdout, "  ~ UPDATE %s (%d bytes)\n", entry.Path, entry.Size)
			}
		},
		OnDelete: func(p string) {
			if !c.IsJSON() {
				fmt.Fprintf(stdout, "  - DELETE %s\n", p)
			}
		},
		OnSkip: func(p string) {
			if c.IsVerbose() && !c.IsJSON() {
				fmt.Fprintf(stdout, "  . SKIP   %s\n", p)
			}
		},
		OnError: func(p string, err error) {
			fmt.Fprintf(stderr, "  ! ERROR  %s: %v\n", p, err)
		},
	}

	if !c.IsJSON() {
		fmt.Fprintf(stdout, "🍐 Pear Mirror: %s -> %s\n", c.Src, c.Dst)
		fmt.Fprintf(stdout, "==================================================\n")
		if c.DryRun {
			fmt.Fprintf(stdout, "Mode: DRY RUN (no modifications will be applied)\n")
		}
	}

	if c.Live {
		watchable, ok := srcDrive.(mirrordrive.WatchableDrive)
		if !ok {
			return errors.New("live mirroring requires a watchable source drive (e.g., local directory)")
		}

		if !c.IsJSON() {
			fmt.Fprintf(stdout, "Running in live synchronization mode. Watching for changes...\n")
		}

		return mirrordrive.Live(ctx, watchable, dstDrive, opts)
	}

	stats, err := mirrordrive.Mirror(ctx, srcDrive, dstDrive, opts)
	if err != nil {
		return fmt.Errorf("mirror execution error: %w", err)
	}

	if c.IsJSON() {
		out := map[string]interface{}{
			"action":  "mirror",
			"src":     c.Src,
			"dst":     c.Dst,
			"dry_run": c.DryRun,
			"prune":   c.Prune,
			"stats":   stats,
		}
		return json.NewEncoder(stdout).Encode(out)
	}

	fmt.Fprintf(stdout, "==================================================\n")
	fmt.Fprintf(stdout, "Summary: Added: %d | Updated: %d | Deleted: %d | Skipped: %d | Transferred: %d bytes\n",
		stats.Added, stats.Updated, stats.Deleted, stats.Skipped, stats.Bytes)
	return nil
}

func (c *MirrorCmd) resolveDrive(target string) (mirrordrive.Drive, error) {
	if strings.HasPrefix(target, "pear://") {
		cleanKey := strings.TrimPrefix(target, "pear://")
		rawKey, err := hex.DecodeString(cleanKey)
		if err != nil || len(rawKey) != 32 {
			return nil, fmt.Errorf("invalid pear key: %s", target)
		}

		storeDir := c.Store
		if storeDir == "" {
			storeDir = filepath.Join(os.TempDir(), "go-pear-mirror-store")
		}

		store, err := corestore.New(corestore.Options{Storage: storeDir})
		if err != nil {
			return nil, err
		}

		var pk [32]byte
		copy(pk[:], rawKey)
		kp := &hypercore.KeyPair{PublicKey: pk}
		core, err := store.Get(corestore.GetOptions{KeyPair: kp})
		if err != nil {
			return nil, err
		}

		blobsCore, err := store.Get(corestore.GetOptions{Name: "blobs-" + cleanKey[:8]})
		if err != nil {
			return nil, err
		}

		return hyperdrive.NewDriveWithCores(core, blobsCore)
	}

	// Local directory
	return localdrive.New(target)
}
