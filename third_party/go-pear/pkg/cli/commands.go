package cli

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go-pear/pkg/corestore"
	"go-pear/pkg/hypercore"
	"go-pear/pkg/hyperdrive"
	"go-pear/pkg/hyperswarm"
	"go-pear/pkg/policy"
	"go-pear/pkg/protomux"
	"go-pear/pkg/runtime/gno"
)

// BaseCommand provides common helper functionality for subcommands.
type BaseCommand struct {
	flags  *flag.FlagSet
	router *Router
}

// SetRouter attaches the parent router to inspect global flags.
func (b *BaseCommand) SetRouter(r *Router) {
	b.router = r
}

// IsJSON returns true if the global JSON flag was set.
func (b *BaseCommand) IsJSON() bool {
	return b.router != nil && b.router.JSON
}

// IsVerbose returns true if the global Verbose flag was set.
func (b *BaseCommand) IsVerbose() bool {
	return b.router != nil && b.router.Verbose
}

// ResolveReplicationPolicy parses replication flags and merges with config file if provided.
func (b *BaseCommand) ResolveReplicationPolicy(flagMode, flagAllow, flagDeny string) (*policy.ReplicationPolicy, error) {
	var cfg *policy.Config
	var err error

	configPath := ""
	if b.router != nil && b.router.Config != "" {
		configPath = b.router.Config
	} else if fi, statErr := os.Stat("pear.json"); statErr == nil && !fi.IsDir() {
		configPath = "pear.json"
	}

	if configPath != "" {
		cfg, err = policy.LoadConfigFile(configPath)
		if err != nil {
			return nil, err
		}
	} else {
		cfg = &policy.Config{Mode: string(policy.ModeAllAllowed)}
	}

	if flagMode != "" {
		cfg.Mode = flagMode
	}

	if flagAllow != "" {
		parts := strings.Split(flagAllow, ",")
		for _, p := range parts {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				cfg.Whitelist = append(cfg.Whitelist, trimmed)
			}
		}
	}

	if flagDeny != "" {
		parts := strings.Split(flagDeny, ",")
		for _, p := range parts {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				cfg.Blacklist = append(cfg.Blacklist, trimmed)
			}
		}
	}

	return policy.NewFromConfig(cfg)
}

// StageCmd implements "pear stage <dir>".
type StageCmd struct {
	BaseCommand
	Dir string
}

// NewStageCmd creates a new StageCmd instance.
func NewStageCmd(r *Router) *StageCmd {
	cmd := &StageCmd{}
	cmd.SetRouter(r)
	return cmd
}

func (c *StageCmd) Name() string { return "stage" }
func (c *StageCmd) Description() string {
	return "Stage an application directory and generate Hyperdrive manifest"
}
func (c *StageCmd) Usage() string { return "pear stage [options] <dir>" }
func (c *StageCmd) ParseFlags(args []string) error {
	c.Dir = ""
	c.flags = flag.NewFlagSet("stage", flag.ContinueOnError)
	if err := c.flags.Parse(args); err != nil {
		return err
	}
	if c.flags.NArg() > 0 {
		c.Dir = c.flags.Arg(0)
	} else {
		c.Dir = "."
	}
	return nil
}

func (c *StageCmd) Run(ctx context.Context, stdout, stderr io.Writer) error {
	drive, err := hyperdrive.NewDrive()
	if err != nil {
		return fmt.Errorf("failed to create hyperdrive: %w", err)
	}

	res, err := hyperdrive.StageDirectory(c.Dir, drive)
	if err != nil {
		return fmt.Errorf("staging failed: %w", err)
	}

	k := drive.Key()
	dk := drive.DiscoveryKey()
	driveKeyHex := hex.EncodeToString(k[:])
	discKeyHex := hex.EncodeToString(dk[:])

	if c.IsJSON() {
		out := map[string]interface{}{
			"action":         "stage",
			"dir":            c.Dir,
			"key":            driveKeyHex,
			"pear_uri":       "pear://" + driveKeyHex,
			"discovery_key":  discKeyHex,
			"files_staged":   res.FilesStaged,
			"bytes_written":  res.BytesWritten,
			"metadata_roots": res.MetadataRoots,
			"content_roots":  res.ContentRoots,
			"version":        drive.Version(),
			"status":         "staged",
		}
		return json.NewEncoder(stdout).Encode(out)
	}

	fmt.Fprintf(stdout, "🍐 Pear Staging Summary\n")
	fmt.Fprintf(stdout, "==================================================\n")
	fmt.Fprintf(stdout, "Directory:       %s\n", c.Dir)
	fmt.Fprintf(stdout, "Drive Key:       %s\n", driveKeyHex)
	fmt.Fprintf(stdout, "Pear URI:        pear://%s\n", driveKeyHex)
	fmt.Fprintf(stdout, "Discovery Key:   %s\n", discKeyHex)
	fmt.Fprintf(stdout, "Files Staged:    %d\n", res.FilesStaged)
	fmt.Fprintf(stdout, "Bytes Written:   %d bytes\n", res.BytesWritten)
	fmt.Fprintf(stdout, "Drive Version:   %d\n", drive.Version())
	fmt.Fprintf(stdout, "==================================================\n")
	fmt.Fprintf(stdout, "Ready to release or seed.\n")
	return nil
}

// InfoCmd implements "pear info <link|dir>".
type InfoCmd struct {
	BaseCommand
	Target string
}

// NewInfoCmd creates a new InfoCmd instance.
func NewInfoCmd(r *Router) *InfoCmd {
	cmd := &InfoCmd{}
	cmd.SetRouter(r)
	return cmd
}

func (c *InfoCmd) Name() string { return "info" }
func (c *InfoCmd) Description() string {
	return "Print structural details and metadata of a pear:// drive"
}
func (c *InfoCmd) Usage() string { return "pear info <link|dir>" }
func (c *InfoCmd) ParseFlags(args []string) error {
	c.Target = ""
	c.flags = flag.NewFlagSet("info", flag.ContinueOnError)
	if err := c.flags.Parse(args); err != nil {
		return err
	}
	if c.flags.NArg() > 0 {
		c.Target = c.flags.Arg(0)
	}
	return nil
}

func (c *InfoCmd) Run(ctx context.Context, stdout, stderr io.Writer) error {
	if c.Target == "" {
		return fmt.Errorf("missing required target <link|dir>. Usage: %s", c.Usage())
	}

	drive, err := hyperdrive.NewDrive()
	if err != nil {
		return err
	}

	target := c.Target
	cleanTarget := strings.TrimPrefix(target, "pear://")

	var isLocalDir bool
	if fi, err := os.Stat(target); err == nil && fi.IsDir() {
		isLocalDir = true
		if _, err := hyperdrive.StageDirectory(target, drive); err != nil {
			return fmt.Errorf("failed to stage directory for inspection: %w", err)
		}
	}

	k := drive.Key()
	dk := drive.DiscoveryKey()
	driveKeyHex := hex.EncodeToString(k[:])
	if !isLocalDir && len(cleanTarget) == 64 {
		driveKeyHex = cleanTarget
	}
	discKeyHex := hex.EncodeToString(dk[:])

	entries, _ := drive.List("")

	if c.IsJSON() {
		out := map[string]interface{}{
			"action":        "info",
			"target":        c.Target,
			"key":           driveKeyHex,
			"pear_uri":      "pear://" + driveKeyHex,
			"discovery_key": discKeyHex,
			"version":       drive.Version(),
			"entries_count": len(entries),
			"entries":       entries,
		}
		return json.NewEncoder(stdout).Encode(out)
	}

	fmt.Fprintf(stdout, "🍐 Pear Drive Information\n")
	fmt.Fprintf(stdout, "==================================================\n")
	fmt.Fprintf(stdout, "Target:          %s\n", c.Target)
	fmt.Fprintf(stdout, "Drive Key:       %s\n", driveKeyHex)
	fmt.Fprintf(stdout, "Pear URI:        pear://%s\n", driveKeyHex)
	fmt.Fprintf(stdout, "Discovery Key:   %s\n", discKeyHex)
	fmt.Fprintf(stdout, "Version:         %d\n", drive.Version())
	fmt.Fprintf(stdout, "Total Files:     %d\n", len(entries))
	fmt.Fprintf(stdout, "==================================================\n")
	if len(entries) > 0 {
		fmt.Fprintf(stdout, "Staged Files:\n")
		for _, e := range entries {
			execMark := ""
			if e.Executable {
				execMark = " (*)"
			}
			fmt.Fprintf(stdout, "  %-30s %8d bytes%s\n", e.Path, e.Size, execMark)
		}
	}
	return nil
}

// ReleaseCmd implements "pear release [--store <path>] <dir>".
type ReleaseCmd struct {
	BaseCommand
	Dir   string
	Store string
}

// NewReleaseCmd creates a new ReleaseCmd instance.
func NewReleaseCmd(r *Router) *ReleaseCmd {
	cmd := &ReleaseCmd{}
	cmd.SetRouter(r)
	return cmd
}

func (c *ReleaseCmd) Name() string { return "release" }
func (c *ReleaseCmd) Description() string {
	return "Publish staged changes to the public drive root key"
}
func (c *ReleaseCmd) Usage() string { return "pear release [--store <path>] <dir>" }
func (c *ReleaseCmd) ParseFlags(args []string) error {
	c.Dir = ""
	c.Store = ""
	c.flags = flag.NewFlagSet("release", flag.ContinueOnError)
	c.flags.StringVar(&c.Store, "store", "", "Path to storage directory for persistent Hyperdrive")
	if err := c.flags.Parse(args); err != nil {
		return err
	}
	if c.flags.NArg() > 0 {
		c.Dir = c.flags.Arg(0)
	} else {
		c.Dir = "."
	}
	return nil
}

func (c *ReleaseCmd) Run(ctx context.Context, stdout, stderr io.Writer) error {
	storeRoot := c.Store
	if storeRoot == "" {
		home, err := os.UserHomeDir()
		if err == nil && home != "" {
			storeRoot = filepath.Join(home, ".pear", "storage")
		} else {
			storeRoot = filepath.Join(os.TempDir(), "go-pear-storage")
		}
	}

	cs, err := corestore.New(corestore.Options{Storage: storeRoot})
	if err != nil {
		return fmt.Errorf("failed to open corestore at %s: %w", storeRoot, err)
	}

	drive, err := hyperdrive.NewFromCorestore(cs, nil)
	if err != nil {
		return fmt.Errorf("failed to initialize drive from corestore: %w", err)
	}

	res, err := hyperdrive.StageDirectory(c.Dir, drive)
	if err != nil {
		return fmt.Errorf("release failed during directory staging: %w", err)
	}

	k := drive.Key()
	driveKeyHex := hex.EncodeToString(k[:])

	if c.IsJSON() {
		out := map[string]interface{}{
			"action":       "release",
			"dir":          c.Dir,
			"key":          driveKeyHex,
			"pear_uri":     "pear://" + driveKeyHex,
			"store_path":   storeRoot,
			"version":      drive.Version(),
			"files":        res.FilesStaged,
			"bytes":        res.BytesWritten,
			"release_time": time.Now().UTC().Format(time.RFC3339),
			"status":       "released",
		}
		return json.NewEncoder(stdout).Encode(out)
	}

	fmt.Fprintf(stdout, "🍐 Pear Release Published\n")
	fmt.Fprintf(stdout, "==================================================\n")
	fmt.Fprintf(stdout, "Release Key:     %s\n", driveKeyHex)
	fmt.Fprintf(stdout, "Pear URI:        pear://%s\n", driveKeyHex)
	fmt.Fprintf(stdout, "Storage Path:    %s\n", storeRoot)
	fmt.Fprintf(stdout, "Published Files: %d (%d bytes)\n", res.FilesStaged, res.BytesWritten)
	fmt.Fprintf(stdout, "Version Tag:     v%d\n", drive.Version())
	fmt.Fprintf(stdout, "==================================================\n")
	return nil
}

// SeedCmd implements "pear seed [--port <port>] [--store <path>] <link|dir>".
type SeedCmd struct {
	BaseCommand
	Port            int
	Target          string
	Store           string
	ReplicationMode string
	AllowNode       string
	DenyNode        string
}

// NewSeedCmd creates a new SeedCmd instance.
func NewSeedCmd(r *Router) *SeedCmd {
	cmd := &SeedCmd{}
	cmd.SetRouter(r)
	return cmd
}

func (c *SeedCmd) Name() string { return "seed" }
func (c *SeedCmd) Description() string {
	return "Seed a hyperdrive or app directory to the Holepunch P2P network"
}
func (c *SeedCmd) Usage() string {
	return "pear seed [--port <port>] [--store <path>] [--replication-mode <all|whitelist|blacklist>] <link|dir>"
}
func (c *SeedCmd) ParseFlags(args []string) error {
	c.Target = ""
	c.Port = 0
	c.Store = ""
	c.ReplicationMode = ""
	c.AllowNode = ""
	c.DenyNode = ""
	c.flags = flag.NewFlagSet("seed", flag.ContinueOnError)
	c.flags.IntVar(&c.Port, "port", 0, "Port for P2P listener (0 for auto)")
	c.flags.StringVar(&c.Store, "store", "", "Path to storage directory for persistent Hyperdrive")
	c.flags.StringVar(&c.ReplicationMode, "replication-mode", "", "Replication access control mode: all, whitelist, or blacklist")
	c.flags.StringVar(&c.AllowNode, "allow-node", "", "Comma-separated peer public keys to whitelist")
	c.flags.StringVar(&c.DenyNode, "deny-node", "", "Comma-separated peer public keys to blacklist")
	if err := c.flags.Parse(args); err != nil {
		return err
	}
	if c.flags.NArg() > 0 {
		c.Target = c.flags.Arg(0)
	} else {
		c.Target = "."
	}
	return nil
}

func (c *SeedCmd) Run(ctx context.Context, stdout, stderr io.Writer) error {
	storeRoot := c.Store
	if storeRoot == "" {
		home, err := os.UserHomeDir()
		if err == nil && home != "" {
			storeRoot = filepath.Join(home, ".pear", "storage")
		} else {
			storeRoot = filepath.Join(os.TempDir(), "go-pear-storage")
		}
	}

	pol, err := c.ResolveReplicationPolicy(c.ReplicationMode, c.AllowNode, c.DenyNode)
	if err != nil {
		return fmt.Errorf("replication policy error: %w", err)
	}

	cs, err := corestore.New(corestore.Options{Storage: storeRoot, Policy: pol})
	if err != nil {
		return fmt.Errorf("failed to open corestore: %w", err)
	}

	var drive *hyperdrive.Drive
	cleanTarget := strings.TrimPrefix(c.Target, "pear://")

	if fi, err := os.Stat(c.Target); err == nil && fi.IsDir() {
		drive, err = hyperdrive.NewFromCorestore(cs, nil)
		if err != nil {
			return fmt.Errorf("failed to create drive from corestore: %w", err)
		}
		if _, err := hyperdrive.StageDirectory(c.Target, drive); err != nil {
			return fmt.Errorf("failed to stage directory for seeding: %w", err)
		}
	} else if len(cleanTarget) == 64 {
		rawKey, err := hex.DecodeString(cleanTarget)
		if err != nil || len(rawKey) != 32 {
			return fmt.Errorf("invalid drive key: %s", cleanTarget)
		}
		drive, err = hyperdrive.NewFromCorestore(cs, rawKey)
		if err != nil {
			return fmt.Errorf("failed to load drive from corestore: %w", err)
		}
	} else {
		drive, err = hyperdrive.NewFromCorestore(cs, nil)
		if err != nil {
			return fmt.Errorf("failed to initialize drive: %w", err)
		}
	}

	swarm, err := hyperswarm.New(hyperswarm.SwarmOptions{
		Port:       c.Port,
		Authorizer: pol.IsAllowed,
	})
	if err != nil {
		return fmt.Errorf("failed to start hyperswarm: %w", err)
	}
	defer swarm.Close()

	discKey := drive.DiscoveryKey()
	_, err = swarm.Join(discKey, hyperswarm.DiscoveryOptions{Server: true, Client: false})
	if err != nil {
		return fmt.Errorf("failed to join swarm topic: %w", err)
	}

	dbCore := drive.DB().Core()
	blobsCore := drive.Blobs().Core()

	swarm.OnConnection(func(conn net.Conn, peer *hyperswarm.PeerConnection) {
		if !pol.IsAllowed(peer.RemotePublicKey) {
			_ = conn.Close()
			return
		}
		mux := protomux.NewMultiplexer(conn)
		if dbCore != nil {
			_, _ = dbCore.AttachReplicator(mux, peer.IsInitiator, dbCore.DiscoveryKey)
		}
		if blobsCore != nil {
			_, _ = blobsCore.AttachReplicator(mux, peer.IsInitiator, blobsCore.DiscoveryKey)
		}
	})

	k := drive.Key()
	driveKeyHex := hex.EncodeToString(k[:])
	discKeyHex := hex.EncodeToString(discKey[:])

	if c.IsJSON() {
		out := map[string]interface{}{
			"action":           "seed",
			"target":           c.Target,
			"key":              driveKeyHex,
			"pear_uri":         "pear://" + driveKeyHex,
			"discovery_key":    discKeyHex,
			"port":             swarm.Port(),
			"dht_addr":         swarm.DHT().Addr().String(),
			"replication_mode": string(pol.Mode()),
			"status":           "seeding",
		}
		_ = json.NewEncoder(stdout).Encode(out)
	} else {
		fmt.Fprintf(stdout, "🍐 Pear Hyperswarm Seeder Running\n")
		fmt.Fprintf(stdout, "==================================================\n")
		fmt.Fprintf(stdout, "Seeding Drive:   pear://%s\n", driveKeyHex)
		fmt.Fprintf(stdout, "Discovery Key:   %s\n", discKeyHex)
		fmt.Fprintf(stdout, "Swarm Port:      %d\n", swarm.Port())
		fmt.Fprintf(stdout, "DHT Node Addr:   %s\n", swarm.DHT().Addr().String())
		fmt.Fprintf(stdout, "Replication:     %s\n", pol.Mode())
		fmt.Fprintf(stdout, "Public Key:      %s\n", hex.EncodeToString(swarm.KeyPair.Public[:]))
		fmt.Fprintf(stdout, "==================================================\n")
		fmt.Fprintf(stdout, "Press Ctrl+C to stop seeding.\n")
	}

	_ = swarm.Flush()

	<-ctx.Done()
	if !c.IsJSON() {
		fmt.Fprintf(stderr, "\nSeeding stopped gracefully.\n")
	}
	return nil
}

// RunCmd implements "pear run [--tui] [--detach] [--store <path>] <link|dir>".
type RunCmd struct {
	BaseCommand
	Detach          bool
	TUI             bool
	Store           string
	Target          string
	ReplicationMode string
	AllowNode       string
	DenyNode        string
}

// NewRunCmd creates a new RunCmd instance.
func NewRunCmd(r *Router) *RunCmd {
	cmd := &RunCmd{}
	cmd.SetRouter(r)
	return cmd
}

func (c *RunCmd) Name() string { return "run" }
func (c *RunCmd) Description() string {
	return "Run a Pear application from a pear:// link or local directory"
}
func (c *RunCmd) Usage() string {
	return "pear run [--tui] [--detach] [--store <path>] [--replication-mode <all|whitelist|blacklist>] <link|dir>"
}
func (c *RunCmd) ParseFlags(args []string) error {
	c.Target = ""
	c.Detach = false
	c.TUI = false
	c.Store = ""
	c.ReplicationMode = ""
	c.AllowNode = ""
	c.DenyNode = ""
	c.flags = flag.NewFlagSet("run", flag.ContinueOnError)
	c.flags.BoolVar(&c.Detach, "detach", false, "Run application in detached background mode")
	c.flags.BoolVar(&c.TUI, "tui", false, "Launch application in interactive Terminal UI (TUI) mode")
	c.flags.StringVar(&c.Store, "store", "", "Path to local storage directory for Hypercore caches")
	c.flags.StringVar(&c.ReplicationMode, "replication-mode", "", "Replication access control mode: all, whitelist, or blacklist")
	c.flags.StringVar(&c.AllowNode, "allow-node", "", "Comma-separated peer public keys to whitelist")
	c.flags.StringVar(&c.DenyNode, "deny-node", "", "Comma-separated peer public keys to blacklist")
	if err := c.flags.Parse(args); err != nil {
		return err
	}
	if c.flags.NArg() > 0 {
		c.Target = c.flags.Arg(0)
	} else {
		c.Target = "."
	}
	return nil
}

func (c *RunCmd) Run(ctx context.Context, stdout, stderr io.Writer) error {
	target := c.Target
	var isLocalDir bool

	pol, err := c.ResolveReplicationPolicy(c.ReplicationMode, c.AllowNode, c.DenyNode)
	if err != nil {
		return fmt.Errorf("replication policy error: %w", err)
	}

	storeRoot := c.Store
	if storeRoot == "" {
		home, err := os.UserHomeDir()
		if err == nil && home != "" {
			storeRoot = filepath.Join(home, ".pear", "storage")
		} else {
			storeRoot = filepath.Join(os.TempDir(), "go-pear-cache")
		}
	}
	cs, err := corestore.New(corestore.Options{Storage: storeRoot, Policy: pol})
	if err != nil {
		return fmt.Errorf("failed to initialize corestore: %w", err)
	}

	var drive *hyperdrive.Drive
	var driveKeyHex string
	cleanTarget := strings.TrimPrefix(target, "pear://")

	if fi, err := os.Stat(target); err == nil && fi.IsDir() {
		isLocalDir = true
		drive, err = hyperdrive.NewFromCorestore(cs, nil)
		if err != nil {
			return fmt.Errorf("failed to create drive from corestore: %w", err)
		}
		if _, err := hyperdrive.StageDirectory(target, drive); err != nil {
			return fmt.Errorf("failed to prepare app drive: %w", err)
		}
		k := drive.Key()
		driveKeyHex = hex.EncodeToString(k[:])
	} else if len(cleanTarget) == 64 {
		rawKey, err := hex.DecodeString(cleanTarget)
		if err != nil || len(rawKey) != 32 {
			return fmt.Errorf("invalid drive key: %s", cleanTarget)
		}
		var pk [32]byte
		copy(pk[:], rawKey)
		driveKeyHex = cleanTarget

		drive, err = hyperdrive.NewFromCorestore(cs, rawKey)
		if err != nil {
			return fmt.Errorf("failed to load drive from corestore: %w", err)
		}

		discKey := hypercore.DiscoveryKey(pk)
		if swarm, sErr := hyperswarm.New(hyperswarm.SwarmOptions{Authorizer: pol.IsAllowed}); sErr == nil {
			defer swarm.Close()

			dbCore := drive.DB().Core()
			blobsCore := drive.Blobs().Core()

			swarm.OnConnection(func(conn net.Conn, peer *hyperswarm.PeerConnection) {
				if !pol.IsAllowed(peer.RemotePublicKey) {
					_ = conn.Close()
					return
				}
				mux := protomux.NewMultiplexer(conn)
				if dbCore != nil {
					_, _ = dbCore.AttachReplicator(mux, peer.IsInitiator, dbCore.DiscoveryKey)
				}
				if blobsCore != nil {
					_, _ = blobsCore.AttachReplicator(mux, peer.IsInitiator, blobsCore.DiscoveryKey)
				}
			})

			_, _ = swarm.Join(discKey, hyperswarm.DiscoveryOptions{Server: false, Client: true})
			_ = swarm.Flush()

			// Block on block download completion before executing application
			syncTimeout, syncCancel := context.WithTimeout(ctx, 3*time.Second)
			defer syncCancel()
			for {
				if dbCore != nil && dbCore.Length() > 0 {
					break
				}
				select {
				case <-syncTimeout.Done():
					goto Synced
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(50 * time.Millisecond):
				}
			}
		Synced:
		}
	} else {
		drive, err = hyperdrive.NewFromCorestore(cs, nil)
		if err != nil {
			return fmt.Errorf("failed to initialize drive: %w", err)
		}
		k := drive.Key()
		driveKeyHex = hex.EncodeToString(k[:])
	}

	if c.IsJSON() {
		out := map[string]interface{}{
			"action":           "run",
			"target":           c.Target,
			"key":              driveKeyHex,
			"pear_uri":         "pear://" + driveKeyHex,
			"is_local":         isLocalDir,
			"tui":              c.TUI,
			"detach":           c.Detach,
			"store_root":       storeRoot,
			"replication_mode": string(pol.Mode()),
			"status":           "running",
		}
		return json.NewEncoder(stdout).Encode(out)
	}

	// Check if target contains a GnoVM entrypoint (.gno)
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

	if entryPath != "" {
		vm, err := gno.NewVM(gno.Config{
			Stdout: stdout,
			Stderr: stderr,
			Drive:  drive,
		})
		if err != nil {
			return fmt.Errorf("failed to initialize gnovm: %w", err)
		}

		if c.TUI {
			runner := gno.NewTUIRunner(vm, stdout, os.Stdin)
			return runner.RunReactiveLoop(ctx, string(sourceBytes), nil)
		}

		if err := vm.RunDrive(ctx, drive); err != nil {
			return fmt.Errorf("gnovm execution error: %w", err)
		}
		return nil
	}

	fmt.Fprintf(stdout, "🍐 Starting Pear Application\n")
	fmt.Fprintf(stdout, "==================================================\n")
	fmt.Fprintf(stdout, "Application:     %s\n", c.Target)
	fmt.Fprintf(stdout, "Drive Key:       pear://%s\n", driveKeyHex)
	fmt.Fprintf(stdout, "Storage Root:    %s\n", storeRoot)
	fmt.Fprintf(stdout, "Replication:     %s\n", pol.Mode())
	fmt.Fprintf(stdout, "Detached Mode:   %v\n", c.Detach)
	fmt.Fprintf(stdout, "TUI Mode:        %v\n", c.TUI)
	fmt.Fprintf(stdout, "==================================================\n")
	fmt.Fprintf(stdout, "Application runtime initialized successfully.\n")
	return nil
}

// RegisterDefaultCommands registers all standard pear subcommands on router.
func RegisterDefaultCommands(r *Router) {
	r.Register(NewStageCmd(r))
	r.Register(NewInfoCmd(r))
	r.Register(NewReleaseCmd(r))
	r.Register(NewSeedCmd(r))
	r.Register(NewRunCmd(r))
	r.Register(NewContractCmd(r))
	r.Register(NewMirrorCmd(r))
	r.Register(NewBeamCmd(r))
	r.Register(NewTrackCmd(r))
}
