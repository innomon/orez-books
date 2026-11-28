package hypercore

import (
	"bytes"
	"context"
	"net"
	"testing"
	"time"

	"go-pear/pkg/protomux"
)

func TestReplicationEndToEnd(t *testing.T) {
	// Generate shared keypair for the core
	kp, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	core1 := New(kp, nil)
	core2 := New(kp, nil)

	// Append blocks to core1
	data0 := []byte("block 0: Pear protocol v10")
	data1 := []byte("block 1: Pure Go Hypercore replication")
	data2 := []byte("block 2: Distributed Merkle append-only log")

	_, _ = core1.Append(data0)
	_, _ = core1.Append(data1)
	_, _ = core1.Append(data2)

	// Create in-memory duplex stream
	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	mux1 := protomux.NewMultiplexer(c1)
	mux2 := protomux.NewMultiplexer(c2)
	defer mux1.Close()
	defer mux2.Close()

	var handshakeHash [32]byte
	handshakeHash[0] = 0x55

	peer1, err := core1.AttachReplicator(mux1, true, handshakeHash)
	if err != nil {
		t.Fatalf("core1 AttachReplicator failed: %v", err)
	}
	defer peer1.Close()

	peer2, err := core2.AttachReplicator(mux2, false, handshakeHash)
	if err != nil {
		t.Fatalf("core2 AttachReplicator failed: %v", err)
	}
	defer peer2.Close()

	// Allow handshakes and sync to exchange
	time.Sleep(50 * time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Request blocks 0, 1, 2 from peer2 -> peer1
	b0, err := peer2.RequestBlock(ctx, 0)
	if err != nil {
		t.Fatalf("RequestBlock(0) failed: %v", err)
	}
	if !bytes.Equal(b0, data0) {
		t.Errorf("block 0 mismatch: %s vs %s", b0, data0)
	}

	b1, err := peer2.RequestBlock(ctx, 1)
	if err != nil {
		t.Fatalf("RequestBlock(1) failed: %v", err)
	}
	if !bytes.Equal(b1, data1) {
		t.Errorf("block 1 mismatch: %s vs %s", b1, data1)
	}

	b2, err := peer2.RequestBlock(ctx, 2)
	if err != nil {
		t.Fatalf("RequestBlock(2) failed: %v", err)
	}
	if !bytes.Equal(b2, data2) {
		t.Errorf("block 2 mismatch: %s vs %s", b2, data2)
	}

	// Verify core2 local bitfield has all 3 blocks
	if !core2.Bitfield.Get(0) || !core2.Bitfield.Get(1) || !core2.Bitfield.Get(2) {
		t.Fatalf("expected core2 to have bits 0, 1, 2 set in bitfield")
	}
}

func TestReplicationRejectsCorruptedBlock(t *testing.T) {
	kp, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	core1 := New(kp, nil)
	core2 := New(kp, nil)

	_, _ = core1.Append([]byte("valid block 0"))

	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	mux1 := protomux.NewMultiplexer(c1)
	mux2 := protomux.NewMultiplexer(c2)
	defer mux1.Close()
	defer mux2.Close()

	var handshakeHash [32]byte
	handshakeHash[0] = 0xAA

	peer1, err := core1.AttachReplicator(mux1, true, handshakeHash)
	if err != nil {
		t.Fatalf("core1 AttachReplicator failed: %v", err)
	}
	defer peer1.Close()

	peer2, err := core2.AttachReplicator(mux2, false, handshakeHash)
	if err != nil {
		t.Fatalf("core2 AttachReplicator failed: %v", err)
	}
	defer peer2.Close()

	time.Sleep(50 * time.Millisecond)

	// Corrupt block 0 in core1 storage right before request
	core1.mu.Lock()
	core1.blocks[0] = []byte("corrupted data! tampering attempt")
	core1.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	_, err = peer2.RequestBlock(ctx, 0)
	if err == nil {
		t.Fatalf("expected error requesting corrupted block, but got success")
	}

	// Verify core2 did NOT store the corrupted block
	if core2.Bitfield.Get(0) {
		t.Fatalf("expected core2 bitfield to NOT have bit 0 set for corrupted block")
	}
}
