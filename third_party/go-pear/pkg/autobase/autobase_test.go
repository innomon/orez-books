package autobase

import (
	"bytes"
	"testing"

	"go-pear/pkg/compactenc"
	"go-pear/pkg/hypercore"
)

func TestCausalNodeEncodingAndDecoding(t *testing.T) {
	kp, _ := hypercore.GenerateKeyPair()
	w1, _ := hypercore.GenerateKeyPair()
	w2, _ := hypercore.GenerateKeyPair()

	clock := ClockVector{
		w1.PublicKey: 5,
		w2.PublicKey: 12,
	}

	node := &CausalNode{
		Writer: kp.PublicKey,
		Seq:    3,
		Clock:  clock,
		Value:  []byte("Causal message payload with state updates"),
	}

	sz := PreencodeCausalNode(node)
	st := compactenc.NewAllocatedState(sz)
	EncodeCausalNode(st, node)

	decoded, err := DecodeCausalNode(st.Buffer)
	if err != nil {
		t.Fatalf("DecodeCausalNode failed: %v", err)
	}

	if decoded.Writer != node.Writer {
		t.Errorf("Writer mismatch: %x vs %x", decoded.Writer, node.Writer)
	}
	if decoded.Seq != node.Seq {
		t.Errorf("Seq mismatch: %d vs %d", decoded.Seq, node.Seq)
	}
	if len(decoded.Clock) != len(node.Clock) {
		t.Fatalf("Clock length mismatch: %d vs %d", len(decoded.Clock), len(node.Clock))
	}
	for k, v := range node.Clock {
		if decoded.Clock[k] != v {
			t.Errorf("clock[%x] mismatch: %d vs %d", k, decoded.Clock[k], v)
		}
	}
	if !bytes.Equal(decoded.Value, node.Value) {
		t.Errorf("Value mismatch: %s vs %s", decoded.Value, node.Value)
	}
}

func TestAutobaseMultiWriterLinearization(t *testing.T) {
	// Writer 1 (Alice)
	kp1, _ := hypercore.GenerateKeyPair()
	core1 := hypercore.New(kp1, nil)

	// Writer 2 (Bob)
	kp2, _ := hypercore.GenerateKeyPair()
	core2 := hypercore.New(kp2, nil)

	// Autobase instance for Alice
	abAlice := New()
	abAlice.AddWriter(core1, true)
	abAlice.AddWriter(core2, false)

	// Autobase instance for Bob
	abBob := New()
	abBob.AddWriter(core1, false)
	abBob.AddWriter(core2, true)

	// 1. Alice writes block 0
	_, err := abAlice.Append([]byte("Alice: Init document"))
	if err != nil {
		t.Fatalf("Alice append failed: %v", err)
	}

	// 2. Bob syncs Alice's core and replies
	_, err = abBob.Append([]byte("Bob: Add paragraph 1"))
	if err != nil {
		t.Fatalf("Bob append failed: %v", err)
	}

	// 3. Alice syncs Bob's core and writes concurrent block
	_, err = abAlice.Append([]byte("Alice: Edit title"))
	if err != nil {
		t.Fatalf("Alice append 2 failed: %v", err)
	}

	// Linearize from Alice's view
	aliceOrder, err := abAlice.LinearizedValues()
	if err != nil {
		t.Fatalf("Alice linearization failed: %v", err)
	}

	// Linearize from Bob's view
	bobOrder, err := abBob.LinearizedValues()
	if err != nil {
		t.Fatalf("Bob linearization failed: %v", err)
	}

	if len(aliceOrder) != 3 || len(bobOrder) != 3 {
		t.Fatalf("Expected 3 entries each, got alice=%d, bob=%d", len(aliceOrder), len(bobOrder))
	}

	// Verify both nodes arrive at the EXACT same deterministic ordering
	for i := 0; i < 3; i++ {
		if !bytes.Equal(aliceOrder[i], bobOrder[i]) {
			t.Errorf("Linearization divergence at index %d: Alice=[%s] vs Bob=[%s]",
				i, aliceOrder[i], bobOrder[i])
		}
	}

	// Alice's initial message must come first due to causal clock dependency
	if !bytes.Equal(aliceOrder[0], []byte("Alice: Init document")) {
		t.Errorf("First causal entry must be Alice: Init document, got %s", aliceOrder[0])
	}
}

func TestIncrementalCheckpointFrontier(t *testing.T) {
	kp, _ := hypercore.GenerateKeyPair()
	core := hypercore.New(kp, nil)

	ab := New()
	ab.AddWriter(core, true)

	for i := 0; i < 10; i++ {
		_, err := ab.Append([]byte("msg"))
		if err != nil {
			t.Fatalf("append %d failed: %v", i, err)
		}
	}

	nodes, err := ab.Linearize()
	if err != nil {
		t.Fatalf("first linearize failed: %v", err)
	}
	if len(nodes) != 10 {
		t.Fatalf("expected 10 nodes, got %d", len(nodes))
	}

	// Append 5 more
	for i := 10; i < 15; i++ {
		_, err := ab.Append([]byte("msg"))
		if err != nil {
			t.Fatalf("append %d failed: %v", i, err)
		}
	}

	nodes2, err := ab.Linearize()
	if err != nil {
		t.Fatalf("second linearize failed: %v", err)
	}
	if len(nodes2) != 15 {
		t.Fatalf("expected 15 nodes, got %d", len(nodes2))
	}
}
