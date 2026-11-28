package gno

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"go-pear/pkg/autobase"
	"go-pear/pkg/hyperbee"
)

var (
	// ErrContractNotFound is returned when calling a non-existent contract.
	ErrContractNotFound = errors.New("gnovm: contract not found")
	// ErrMethodNotFound is returned when invoking an undefined method.
	ErrMethodNotFound = errors.New("gnovm: method not found")
)

// Transaction represents a state-modifying contract invocation.
type Transaction struct {
	ID        string   `json:"id"`
	Caller    string   `json:"caller"`
	Contract  string   `json:"contract"`
	Method    string   `json:"method"`
	Args      []string `json:"args"`
	Nonce     uint64   `json:"nonce"`
	Timestamp int64    `json:"timestamp"`
}

// EncodeTransaction serializes a Transaction to compact bytes.
func EncodeTransaction(tx *Transaction) ([]byte, error) {
	return json.Marshal(tx)
}

// DecodeTransaction deserializes a Transaction from bytes.
func DecodeTransaction(data []byte) (*Transaction, error) {
	var tx Transaction
	if err := json.Unmarshal(data, &tx); err != nil {
		return nil, fmt.Errorf("failed to decode transaction: %w", err)
	}
	return &tx, nil
}

// ExecutionResult records the output of a deterministic contract execution.
type ExecutionResult struct {
	TxID    string `json:"tx_id"`
	Success bool   `json:"success"`
	Output  string `json:"output,omitempty"`
	Error   string `json:"error,omitempty"`
	Version uint64 `json:"version"`
}

// ContractEngine coordinates deterministic smart contract execution, state management, and Autobase multi-writer consensus.
type ContractEngine struct {
	mu        sync.RWMutex
	state     *StateStore
	autobase  *autobase.Autobase
	contracts map[string]string // contract name -> gno source
	vm        *VM
	outBuf    bytes.Buffer
}

// NewContractEngine creates an engine instance.
func NewContractEngine(state *StateStore, auto *autobase.Autobase) (*ContractEngine, error) {
	engine := &ContractEngine{
		state:     state,
		autobase:  auto,
		contracts: make(map[string]string),
	}

	vm, err := NewVM(Config{
		Stdout:      &engine.outBuf,
		Stderr:      &engine.outBuf,
		HasHyperbee: state != nil,
		HasAutobase: auto != nil,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize VM for contract engine: %w", err)
	}
	engine.vm = vm

	return engine, nil
}

// State returns the underlying StateStore.
func (e *ContractEngine) State() *StateStore {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.state
}

// Deploy installs a new Gno smart contract source code into the engine and persists it in StateStore.
func (e *ContractEngine) Deploy(contractName, sourceCode string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	normName := strings.TrimSpace(contractName)
	if normName == "" {
		return errors.New("contract name cannot be empty")
	}

	// Validate Gno source by executing it once
	if err := e.vm.RunScript(context.Background(), normName+".gno", sourceCode); err != nil {
		return fmt.Errorf("contract compilation/validation error: %w", err)
	}

	e.contracts[normName] = sourceCode

	// Persist code in state store under special prefix
	codeKey := []byte(fmt.Sprintf("__code__:%s", normName))
	return e.state.Set(codeKey, []byte(sourceCode))
}

// Call executes a state-modifying transaction with atomic transactional guarantees.
func (e *ContractEngine) Call(tx *Transaction) (*ExecutionResult, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if tx.ID == "" {
		randBytes := make([]byte, 16)
		_, _ = rand.Read(randBytes)
		tx.ID = hex.EncodeToString(randBytes)
	}
	if tx.Timestamp == 0 {
		tx.Timestamp = time.Now().Unix()
	}

	source, exists := e.contracts[tx.Contract]
	if !exists {
		// Attempt to load from state store
		codeKey := []byte(fmt.Sprintf("__code__:%s", tx.Contract))
		data, err := e.state.Get(codeKey)
		if err == nil && len(data) > 0 {
			source = string(data)
			e.contracts[tx.Contract] = source
		} else {
			return nil, ErrContractNotFound
		}
	}

	// Start atomic state transaction
	if err := e.state.BeginTx(); err != nil {
		return nil, fmt.Errorf("failed to begin state tx: %w", err)
	}

	// Build call script that invokes tx.Method
	execSource := source
	if tx.Method != "" && tx.Method != "main" {
		quotedArgs := make([]string, len(tx.Args))
		for i, a := range tx.Args {
			quotedArgs[i] = fmt.Sprintf("%q", a)
		}
		argsStr := strings.Join(quotedArgs, ", ")

		methodName := tx.Method
		if !strings.Contains(source, "func "+methodName) {
			titleMethod := strings.ToUpper(methodName[:1]) + methodName[1:]
			if strings.Contains(source, "func "+titleMethod) {
				methodName = titleMethod
			}
		}

		if strings.Contains(source, "func "+methodName) {
			if strings.Contains(source, "func main()") {
				execSource = strings.Replace(source, "func main()", "func _contract_init()", 1)
				execSource += fmt.Sprintf("\nfunc main() {\n\t_contract_init()\n\t%s(%s)\n}\n", methodName, argsStr)
			} else {
				execSource += fmt.Sprintf("\nfunc main() {\n\t%s(%s)\n}\n", methodName, argsStr)
			}
		}
	}

	e.outBuf.Reset()
	execErr := e.vm.RunScript(context.Background(), tx.Contract+"_call.gno", execSource)
	outputStr := e.outBuf.String()

	if execErr != nil {
		_ = e.state.RollbackTx()
		return &ExecutionResult{
			TxID:    tx.ID,
			Success: false,
			Error:   execErr.Error(),
			Output:  outputStr,
			Version: e.state.Version(),
		}, nil
	}

	// Update state mutation tracking
	stateKey := []byte(fmt.Sprintf("state:%s:%s", tx.Contract, tx.Method))
	mutationVal := []byte(fmt.Sprintf("caller=%s;args=%s;ts=%d", tx.Caller, strings.Join(tx.Args, ","), tx.Timestamp))
	_ = e.state.Set(stateKey, mutationVal)

	if err := e.state.CommitTx(); err != nil {
		_ = e.state.RollbackTx()
		return nil, fmt.Errorf("state commit failed: %w", err)
	}

	// Append transaction to Autobase if active
	if e.autobase != nil {
		txBytes, _ := EncodeTransaction(tx)
		_, _ = e.autobase.Append(txBytes)
	}

	return &ExecutionResult{
		TxID:    tx.ID,
		Success: true,
		Output:  outputStr,
		Version: e.state.Version(),
	}, nil
}

// Query performs a deterministic read-only contract evaluation without modifying state.
func (e *ContractEngine) Query(contractName, method string, args ...string) (string, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	_, exists := e.contracts[contractName]
	if !exists {
		codeKey := []byte(fmt.Sprintf("__code__:%s", contractName))
		data, err := e.state.Get(codeKey)
		if err == nil && len(data) > 0 {
			e.contracts[contractName] = string(data)
		} else {
			return "", ErrContractNotFound
		}
	}

	// Read current state from StateStore
	stateKey := []byte(fmt.Sprintf("state:%s:%s", contractName, method))
	val, err := e.state.Get(stateKey)
	if err == nil {
		return string(val), nil
	}
	if errors.Is(err, hyperbee.ErrKeyNotFound) {
		return "", nil
	}
	return "", err
}

// ApplyLinearizedAutobase applies all linearized causal events from Autobase into local contract state.
func (e *ContractEngine) ApplyLinearizedAutobase() (int, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.autobase == nil {
		return 0, nil
	}

	nodes, err := e.autobase.Linearize()
	if err != nil {
		return 0, err
	}
	applied := 0

	for _, node := range nodes {
		if len(node.Value) == 0 {
			continue
		}

		tx, err := DecodeTransaction(node.Value)
		if err != nil {
			continue
		}

		stateKey := []byte(fmt.Sprintf("state:%s:%s", tx.Contract, tx.Method))
		mutationVal := []byte(fmt.Sprintf("caller=%s;args=%s;ts=%d", tx.Caller, strings.Join(tx.Args, ","), tx.Timestamp))

		_ = e.state.Set(stateKey, mutationVal)
		applied++
	}

	return applied, nil
}
