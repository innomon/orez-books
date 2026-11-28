package hypercore

import (
	"bytes"
	"testing"
)

func TestDiscoveryKey(t *testing.T) {
	var pubKey [32]byte
	for i := range pubKey {
		pubKey[i] = byte(i + 1)
	}
	dk1 := DiscoveryKey(pubKey)
	dk2 := DiscoveryKey(pubKey)
	if dk1 != dk2 {
		t.Fatalf("expected deterministic discovery key")
	}
	if dk1 == pubKey {
		t.Fatalf("discovery key should not equal public key")
	}
}

func TestNamespacesAndCapabilities(t *testing.T) {
	ns := Namespace("hypercore", 6)
	if len(ns) != 6 {
		t.Fatalf("expected 6 namespaces, got %d", len(ns))
	}
	for i := 0; i < len(ns); i++ {
		for j := i + 1; j < len(ns); j++ {
			if ns[i] == ns[j] {
				t.Errorf("namespaces %d and %d should not collide", i, j)
			}
		}
	}

	var coreKey [32]byte
	var handshakeHash [32]byte
	coreKey[0] = 0x42
	handshakeHash[0] = 0x99

	capInit := ReplicateCapability(true, coreKey, handshakeHash)
	capResp := ReplicateCapability(false, coreKey, handshakeHash)

	if capInit == capResp {
		t.Fatalf("initiator and responder capabilities must differ")
	}

	// Verify determinism
	if capInit != ReplicateCapability(true, coreKey, handshakeHash) {
		t.Fatalf("ReplicateCapability must be deterministic")
	}
}

func TestTreeSignable(t *testing.T) {
	var manifestHash [32]byte
	var treeHash [32]byte
	manifestHash[0] = 0x01
	treeHash[0] = 0x02

	signable := TreeSignable(manifestHash, treeHash, 100, 0)
	if len(signable) != 112 {
		t.Fatalf("expected 112 bytes for TreeSignable, got %d", len(signable))
	}
	if !bytes.Equal(signable[0:32], TreeNS[:]) {
		t.Errorf("expected TreeNS prefix in TreeSignable")
	}
	if !bytes.Equal(signable[32:64], manifestHash[:]) {
		t.Errorf("expected manifestHash in TreeSignable")
	}
	if !bytes.Equal(signable[64:96], treeHash[:]) {
		t.Errorf("expected treeHash in TreeSignable")
	}
}

func TestTreeHash(t *testing.T) {
	tree := NewTree()
	_, _ = tree.Append([]byte("hello 1"))
	_, _ = tree.Append([]byte("hello 2"))
	_, _ = tree.Append([]byte("hello 3"))

	roots := tree.Roots()
	th1 := TreeHash(roots)
	th2 := TreeHash(roots)

	if th1 != th2 {
		t.Fatalf("TreeHash must be deterministic")
	}
	if th1 == [32]byte{} {
		t.Fatalf("TreeHash should not be empty")
	}
}
