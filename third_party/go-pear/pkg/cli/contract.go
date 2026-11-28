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

	"go-pear/pkg/autobase"
	"go-pear/pkg/corestore"
	"go-pear/pkg/hyperbee"
	"go-pear/pkg/runtime/gno"
)

// ContractCmd implements "pear contract <deploy|call|query> [args...]".
type ContractCmd struct {
	BaseCommand
	Action   string
	Contract string
	Method   string
	Args     []string
	Store    string
}

// NewContractCmd creates a new ContractCmd instance.
func NewContractCmd(r *Router) *ContractCmd {
	cmd := &ContractCmd{}
	cmd.SetRouter(r)
	return cmd
}

func (c *ContractCmd) Name() string { return "contract" }
func (c *ContractCmd) Description() string {
	return "Deploy, call, or query GnoVM deterministic smart contracts on Hyperbee/Autobase"
}
func (c *ContractCmd) Usage() string {
	return "pear contract <deploy <file.gno> | call <contract> <method> [args...] | query <contract> <method>>"
}

func (c *ContractCmd) ParseFlags(args []string) error {
	c.Action = ""
	c.Contract = ""
	c.Method = ""
	c.Args = nil
	c.Store = ""

	c.flags = flag.NewFlagSet("contract", flag.ContinueOnError)
	c.flags.StringVar(&c.Store, "store", "", "Storage directory for Corestore and Hyperbee contracts")

	if err := c.flags.Parse(args); err != nil {
		return err
	}

	if c.flags.NArg() > 0 {
		c.Action = c.flags.Arg(0)
	}
	if c.flags.NArg() > 1 {
		c.Contract = c.flags.Arg(1)
	}
	if c.flags.NArg() > 2 {
		c.Method = c.flags.Arg(2)
	}
	if c.flags.NArg() > 3 {
		c.Args = c.flags.Args()[3:]
	}

	return nil
}

func (c *ContractCmd) Run(ctx context.Context, stdout, stderr io.Writer) error {
	if c.Action == "" {
		return fmt.Errorf("missing action. Usage: %s", c.Usage())
	}

	storageRoot := c.Store
	if storageRoot == "" {
		storageRoot = filepath.Join(os.TempDir(), "go-pear-contracts")
	}

	store, err := corestore.New(corestore.Options{Storage: storageRoot})
	if err != nil {
		return fmt.Errorf("failed to init corestore: %w", err)
	}
	defer store.Close()

	stateCore, err := store.Get(corestore.GetOptions{Name: "gno-state-db"})
	if err != nil {
		return fmt.Errorf("failed to load contract state core: %w", err)
	}

	hb, err := hyperbee.New(stateCore, hyperbee.Options{})
	if err != nil {
		return fmt.Errorf("failed to load contract hyperbee: %w", err)
	}

	autoCore, err := store.Get(corestore.GetOptions{Name: "gno-autobase-log"})
	if err != nil {
		return fmt.Errorf("failed to load contract autobase core: %w", err)
	}

	stateStore := gno.NewStateStore(hb)
	auto := autobase.New()
	auto.AddWriter(autoCore, true)
	engine, err := gno.NewContractEngine(stateStore, auto)
	if err != nil {
		return fmt.Errorf("failed to initialize contract engine: %w", err)
	}

	switch strings.ToLower(c.Action) {
	case "deploy":
		if c.Contract == "" {
			return fmt.Errorf("missing contract file path. Usage: pear contract deploy <file.gno>")
		}
		data, err := os.ReadFile(c.Contract)
		if err != nil {
			return fmt.Errorf("failed to read contract file: %w", err)
		}

		baseName := strings.TrimSuffix(filepath.Base(c.Contract), filepath.Ext(c.Contract))
		if err := engine.Deploy(baseName, string(data)); err != nil {
			return fmt.Errorf("contract deployment failed: %w", err)
		}

		if c.IsJSON() {
			out := map[string]interface{}{
				"action":   "deploy",
				"contract": baseName,
				"file":     c.Contract,
				"bytes":    len(data),
				"version":  stateStore.Version(),
				"status":   "deployed",
			}
			return json.NewEncoder(stdout).Encode(out)
		}

		fmt.Fprintf(stdout, "📜 Contract Deployed Successfully\n")
		fmt.Fprintf(stdout, "==================================================\n")
		fmt.Fprintf(stdout, "Contract:        %s\n", baseName)
		fmt.Fprintf(stdout, "Source File:     %s (%d bytes)\n", c.Contract, len(data))
		fmt.Fprintf(stdout, "State Version:   v%d\n", stateStore.Version())
		fmt.Fprintf(stdout, "DB Key:          %s\n", hex.EncodeToString(stateCore.Key[:]))
		fmt.Fprintf(stdout, "==================================================\n")
		return nil

	case "call":
		if c.Contract == "" || c.Method == "" {
			return fmt.Errorf("missing arguments. Usage: pear contract call <contract> <method> [args...]")
		}

		tx := &gno.Transaction{
			Caller:   "pear-user",
			Contract: c.Contract,
			Method:   c.Method,
			Args:     c.Args,
		}

		res, err := engine.Call(tx)
		if err != nil {
			return fmt.Errorf("contract call error: %w", err)
		}

		if c.IsJSON() {
			return json.NewEncoder(stdout).Encode(res)
		}

		fmt.Fprintf(stdout, "⚡ Contract Transaction Executed\n")
		fmt.Fprintf(stdout, "==================================================\n")
		fmt.Fprintf(stdout, "Tx ID:           %s\n", res.TxID)
		fmt.Fprintf(stdout, "Contract:        %s::%s\n", c.Contract, c.Method)
		fmt.Fprintf(stdout, "Success:         %v\n", res.Success)
		if res.Output != "" {
			fmt.Fprintf(stdout, "Output:\n%s\n", res.Output)
		}
		if res.Error != "" {
			fmt.Fprintf(stdout, "Error:           %s\n", res.Error)
		}
		fmt.Fprintf(stdout, "State Version:   v%d\n", res.Version)
		fmt.Fprintf(stdout, "==================================================\n")
		return nil

	case "query":
		if c.Contract == "" || c.Method == "" {
			return fmt.Errorf("missing arguments. Usage: pear contract query <contract> <method>")
		}

		val, err := engine.Query(c.Contract, c.Method, c.Args...)
		if err != nil {
			return fmt.Errorf("contract query error: %w", err)
		}

		if c.IsJSON() {
			out := map[string]interface{}{
				"contract": c.Contract,
				"method":   c.Method,
				"result":   val,
			}
			return json.NewEncoder(stdout).Encode(out)
		}

		fmt.Fprintf(stdout, "🔍 Contract State Query Result\n")
		fmt.Fprintf(stdout, "==================================================\n")
		fmt.Fprintf(stdout, "Contract:        %s::%s\n", c.Contract, c.Method)
		fmt.Fprintf(stdout, "Value:           %s\n", val)
		fmt.Fprintf(stdout, "==================================================\n")
		return nil

	default:
		return fmt.Errorf("unknown action %q. Usage: %s", c.Action, c.Usage())
	}
}
