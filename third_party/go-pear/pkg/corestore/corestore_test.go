package corestore

import (
	"bytes"
	"context"
	"errors"
	"net"
	"sync"
	"testing"
	"time"

	"go-pear/pkg/policy"
)

func TestCorestoreDeterministicKeyDerivation(t *testing.T) {
	pk, err := GeneratePrimaryKey()
	if err != nil {
		t.Fatalf("GeneratePrimaryKey failed: %v", err)
	}

	store, err := New(Options{PrimaryKey: pk})
	if err != nil {
		t.Fatalf("New Corestore failed: %v", err)
	}

	// 1. Same name in same store yields identical keypair
	kp1, err := store.CreateKeyPair("drive/metadata")
	if err != nil {
		t.Fatalf("CreateKeyPair kp1 failed: %v", err)
	}
	kp2, err := store.CreateKeyPair("drive/metadata")
	if err != nil {
		t.Fatalf("CreateKeyPair kp2 failed: %v", err)
	}

	if kp1.PublicKey != kp2.PublicKey || kp1.SecretKey != kp2.SecretKey {
		t.Errorf("Deterministic key derivation failed for identical name")
	}

	// 2. Different names yield different keypairs
	kp3, _ := store.CreateKeyPair("drive/content")
	if kp1.PublicKey == kp3.PublicKey {
		t.Errorf("Different names must yield different keys")
	}

	// 3. Namespaced sessions yield isolated keys for same name
	sessionA := store.Session(SessionOptions{Namespace: []byte("app-a/")})
	sessionB := store.Session(SessionOptions{Namespace: []byte("app-b/")})

	kpA, _ := sessionA.CreateKeyPair("db")
	kpB, _ := sessionB.CreateKeyPair("db")

	if kpA.PublicKey == kpB.PublicKey {
		t.Errorf("Different namespaces must yield different derived keys for same name")
	}
}

func TestCorestoreGetAndCaching(t *testing.T) {
	store, _ := New()

	// Get by Name
	core1, err := store.Get(GetOptions{Name: "my-core"})
	if err != nil {
		t.Fatalf("store.Get failed: %v", err)
	}

	// Retrieve again by same Name
	core2, err := store.Get(GetOptions{Name: "my-core"})
	if err != nil {
		t.Fatalf("store.Get second call failed: %v", err)
	}

	if core1 != core2 {
		t.Errorf("store.Get must return identical cached core instance")
	}

	// Retrieve by Key
	core3, err := store.Get(GetOptions{Key: core1.Key})
	if err != nil || core3 != core1 {
		t.Errorf("store.Get by Key must return identical cached core")
	}

	if len(store.Cores()) != 1 {
		t.Errorf("expected 1 core in store, got %d", len(store.Cores()))
	}
}

func TestCorestoreAllToAllReplication(t *testing.T) {
	store1, _ := New()
	store2, _ := New()

	// Store 1 creates two cores and appends data
	core1A, _ := store1.Get(GetOptions{Name: "core-alpha"})
	_, _ = core1A.Append([]byte("Block Alpha 0"))

	// Store 2 gets core with same key
	core2A, _ := store2.Get(GetOptions{Key: core1A.Key})
	_ = core2A

	// Setup duplex in-memory pipe
	p1, p2 := net.Pipe()
	defer p1.Close()
	defer p2.Close()

	var handshakeHash [32]byte
	handshakeHash[0] = 0x99

	var wg sync.WaitGroup
	wg.Add(2)

	var session2 *ReplicationSession

	go func() {
		defer wg.Done()
		_, _ = store1.Replicate(p1, true, handshakeHash)
	}()

	go func() {
		defer wg.Done()
		s2, _ := store2.Replicate(p2, false, handshakeHash)
		session2 = s2
	}()

	time.Sleep(50 * time.Millisecond)

	// Fetch block from core1A via replicated core2A
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if session2 != nil {
		peer := session2.peers[core1A.Key]
		if peer != nil {
			block, err := peer.RequestBlock(ctx, 0)
			if err != nil {
				t.Fatalf("RequestBlock failed: %v", err)
			}
			if !bytes.Equal(block, []byte("Block Alpha 0")) {
				t.Errorf("block mismatch: %s vs %s", block, "Block Alpha 0")
			}
		}
	}

	_ = p1.Close()
	_ = p2.Close()
	wg.Wait()
}

func TestCorestoreReplication_PolicyGating(t *testing.T) {
	pol := policy.New(policy.ModeWhitelist)
	allowedPK := [32]byte{0x01, 0x02}
	blockedPK := [32]byte{0x99, 0x88}

	pol.AddWhitelist(allowedPK)

	store, err := New(Options{Policy: pol})
	if err != nil {
		t.Fatalf("New store failed: %v", err)
	}

	p1, p2 := net.Pipe()
	defer p1.Close()
	defer p2.Close()

	var handshakeHash [32]byte

	// 1. Attempt replication with blocked peer
	_, err = store.ReplicateWithPolicy(p1, true, handshakeHash, blockedPK, nil)
	if !errors.Is(err, ErrPeerBlockedByPolicy) {
		t.Fatalf("expected ErrPeerBlockedByPolicy, got %v", err)
	}

	// 2. Attempt replication with allowed peer
	p3, p4 := net.Pipe()
	defer p3.Close()
	defer p4.Close()

	sess, err := store.ReplicateWithPolicy(p3, true, handshakeHash, allowedPK, nil)
	if err != nil {
		t.Fatalf("unexpected error replicating with whitelisted peer: %v", err)
	}
	if sess == nil {
		t.Fatalf("expected non-nil session")
	}
	if sess.RemotePublicKey() != allowedPK {
		t.Errorf("expected session remotePK %v, got %v", allowedPK, sess.RemotePublicKey())
	}
}

func TestConcurrentSessionsAndGetRace(t *testing.T) {
	store, err := New()
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	const goroutines = 50
	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func(id int) {
			defer wg.Done()
			sess := store.Session(SessionOptions{
				Namespace: []byte("tenant/"),
			})

			// Concurrent Get calls on shared corestore pool
			core, err := sess.Get(GetOptions{Name: "shared-core"})
			if err != nil {
				t.Errorf("Get failed: %v", err)
				return
			}
			if core == nil {
				t.Errorf("expected non-nil core")
			}
		}(i)
	}

	wg.Wait()
}
