package gno

import (
	"crypto/ed25519"
	"crypto/rand"
	"strings"
	"testing"

	"go-pear/pkg/autobase"
	"go-pear/pkg/hyperbee"
	"go-pear/pkg/hypercore"
)

func newTestContractEngine(t *testing.T) (*ContractEngine, *autobase.Autobase, *hypercore.Hypercore) {
	pub1, priv1, _ := ed25519.GenerateKey(rand.Reader)
	stateCore := hypercore.New(&hypercore.KeyPair{PublicKey: [32]byte(pub1), SecretKey: [64]byte(priv1)}, nil)
	hb, _ := hyperbee.New(stateCore, hyperbee.Options{})
	state := NewStateStore(hb)

	pub2, priv2, _ := ed25519.GenerateKey(rand.Reader)
	autoCore := hypercore.New(&hypercore.KeyPair{PublicKey: [32]byte(pub2), SecretKey: [64]byte(priv2)}, nil)
	auto := autobase.New()
	auto.AddWriter(autoCore, true)

	engine, err := NewContractEngine(state, auto)
	if err != nil {
		t.Fatalf("NewContractEngine failed: %v", err)
	}
	return engine, auto, autoCore
}

func TestContractDeployAndCall(t *testing.T) {
	engine, _, _ := newTestContractEngine(t)

	contractCode := `package main

import "gno.land/p/pear"

func main() {
	println("Token Contract Initialized on", pear.RuntimeName())
}
`
	// 1. Deploy
	if err := engine.Deploy("token", contractCode); err != nil {
		t.Fatalf("Deploy failed: %v", err)
	}

	// 2. Call state-modifying transaction
	tx := &Transaction{
		Caller:   "alice",
		Contract: "token",
		Method:   "transfer",
		Args:     []string{"bob", "50"},
	}

	res, err := engine.Call(tx)
	if err != nil {
		t.Fatalf("Call failed: %v", err)
	}
	if !res.Success {
		t.Fatalf("Call reported failure: %s", res.Error)
	}

	// 3. Query state
	stateVal, err := engine.Query("token", "transfer")
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}
	if !strings.Contains(stateVal, "caller=alice") || !strings.Contains(stateVal, "args=bob,50") {
		t.Errorf("unexpected query state value: %q", stateVal)
	}
}

func TestAutobaseMultiWriterConvergence(t *testing.T) {
	engine1, auto1, autoCore1 := newTestContractEngine(t)
	engine2, auto2, autoCore2 := newTestContractEngine(t)

	// Cross-register peer Autobase writer cores
	auto1.AddWriter(autoCore2, false)
	auto2.AddWriter(autoCore1, false)

	contractCode := `package main

func main() {
	println("Voting contract")
}
`
	_ = engine1.Deploy("vote", contractCode)
	_ = engine2.Deploy("vote", contractCode)

	// Peer 1 casts vote
	tx1 := &Transaction{
		ID:       "tx-1",
		Caller:   "peer1",
		Contract: "vote",
		Method:   "voteOptionA",
		Args:     []string{"alice"},
	}
	_, _ = engine1.Call(tx1)

	// Peer 2 casts vote
	tx2 := &Transaction{
		ID:       "tx-2",
		Caller:   "peer2",
		Contract: "vote",
		Method:   "voteOptionB",
		Args:     []string{"bob"},
	}
	_, _ = engine2.Call(tx2)

	// Apply linearized consensus
	applied1, err1 := engine1.ApplyLinearizedAutobase()
	applied2, err2 := engine2.ApplyLinearizedAutobase()

	if err1 != nil || err2 != nil {
		t.Fatalf("ApplyLinearizedAutobase error: %v, %v", err1, err2)
	}
	if applied1 == 0 || applied2 == 0 {
		t.Errorf("expected transactions applied from Autobase: %d, %d", applied1, applied2)
	}
}

func TestContractMethodDispatchAndStateBridge(t *testing.T) {
	engine, _, _ := newTestContractEngine(t)

	contractCode := `package main

import "gno.land/p/pear"

func main() {
	println("Initialized")
}

func Transfer(to string, amount string) {
	println("DISPATCH_OK: to=" + to + " amount=" + amount)
	pear.StateSet("balance:"+to, amount)
}
`
	if err := engine.Deploy("wallet", contractCode); err != nil {
		t.Fatalf("Deploy failed: %v", err)
	}

	tx := &Transaction{
		Caller:   "alice",
		Contract: "wallet",
		Method:   "Transfer",
		Args:     []string{"charlie", "100"},
	}

	res, err := engine.Call(tx)
	if err != nil {
		t.Fatalf("Call failed: %v", err)
	}
	if !res.Success {
		t.Fatalf("Call failed with error: %s", res.Error)
	}
	if !strings.Contains(res.Output, "DISPATCH_OK: to=charlie amount=100") {
		t.Fatalf("expected genuine method dispatch output, got: %s", res.Output)
	}
}
