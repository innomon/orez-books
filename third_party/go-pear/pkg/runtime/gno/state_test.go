package gno

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"testing"

	"go-pear/pkg/hyperbee"
	"go-pear/pkg/hypercore"
)

func newTestStateStore(t *testing.T) *StateStore {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	core := hypercore.New(&hypercore.KeyPair{PublicKey: [32]byte(pub), SecretKey: [64]byte(priv)}, nil)
	hb, err := hyperbee.New(core, hyperbee.Options{})
	if err != nil {
		t.Fatalf("hyperbee.New failed: %v", err)
	}
	return NewStateStore(hb)
}

func TestStateStoreBasicOperations(t *testing.T) {
	store := newTestStateStore(t)

	// 1. Set and Get
	key := []byte("counter:val")
	val := []byte("100")
	if err := store.Set(key, val); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	got, err := store.Get(key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if !bytes.Equal(got, val) {
		t.Errorf("value mismatch: %q vs %q", got, val)
	}

	// 2. Del
	if err := store.Del(key); err != nil {
		t.Fatalf("Del failed: %v", err)
	}
	_, err = store.Get(key)
	if err != hyperbee.ErrKeyNotFound {
		t.Errorf("expected ErrKeyNotFound after Del, got %v", err)
	}
}

func TestStateStoreTransactionCommitAndRollback(t *testing.T) {
	store := newTestStateStore(t)

	_ = store.Set([]byte("balance:alice"), []byte("500"))
	_ = store.Set([]byte("balance:bob"), []byte("200"))

	// 1. Successful Transaction
	if err := store.BeginTx(); err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}

	_ = store.Set([]byte("balance:alice"), []byte("400"))
	_ = store.Set([]byte("balance:bob"), []byte("300"))

	// Verify uncommitted reads within tx
	aliceInTx, _ := store.Get([]byte("balance:alice"))
	if string(aliceInTx) != "400" {
		t.Errorf("expected 400 within tx, got %s", string(aliceInTx))
	}

	if err := store.CommitTx(); err != nil {
		t.Fatalf("CommitTx failed: %v", err)
	}

	aliceAfterCommit, _ := store.Get([]byte("balance:alice"))
	bobAfterCommit, _ := store.Get([]byte("balance:bob"))
	if string(aliceAfterCommit) != "400" || string(bobAfterCommit) != "300" {
		t.Errorf("state after commit mismatch: alice=%s, bob=%s", aliceAfterCommit, bobAfterCommit)
	}

	// 2. Rolled back Transaction
	if err := store.BeginTx(); err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}
	_ = store.Set([]byte("balance:alice"), []byte("0"))
	_ = store.Set([]byte("balance:bob"), []byte("9999"))

	if err := store.RollbackTx(); err != nil {
		t.Fatalf("RollbackTx failed: %v", err)
	}

	aliceAfterRollback, _ := store.Get([]byte("balance:alice"))
	if string(aliceAfterRollback) != "400" {
		t.Errorf("expected 400 preserved after rollback, got %s", string(aliceAfterRollback))
	}
}

func TestStateStoreVersioningAndSnapshotCheckout(t *testing.T) {
	store := newTestStateStore(t)

	_ = store.Set([]byte("state:epoch"), []byte("1"))
	v1 := store.Version()

	_ = store.Set([]byte("state:epoch"), []byte("2"))
	v2 := store.Version()

	if v2 <= v1 {
		t.Errorf("expected version to increment: v1=%d, v2=%d", v1, v2)
	}

	// Historic snapshot checkout at v1
	snap1, err := store.Checkout(v1)
	if err != nil {
		t.Fatalf("Checkout failed: %v", err)
	}

	valSnap1, err := snap1.Get([]byte("state:epoch"))
	if err != nil || string(valSnap1) != "1" {
		t.Errorf("snapshot v1 value mismatch: %s, %v", valSnap1, err)
	}
}
