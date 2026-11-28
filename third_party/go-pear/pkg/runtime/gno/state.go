package gno

import (
	"bytes"
	"errors"
	"fmt"
	"sync"

	"go-pear/pkg/hyperbee"
)

var (
	// ErrTxActive is returned when attempting to begin a transaction while one is already active.
	ErrTxActive = errors.New("gnovm: transaction already active")
	// ErrNoActiveTx is returned when committing or rolling back without an active transaction.
	ErrNoActiveTx = errors.New("gnovm: no active transaction")
)

// StateStore provides persistent, transactional key-value state management for GnoVM contracts over Hyperbee.
type StateStore struct {
	mu    sync.RWMutex
	hb    *hyperbee.Hyperbee
	batch *hyperbee.Batch
	txBuf map[string][]byte
	inTx  bool
	txMu  sync.Mutex
}

// NewStateStore creates a StateStore wrapping a Hyperbee instance.
func NewStateStore(hb *hyperbee.Hyperbee) *StateStore {
	return &StateStore{
		hb: hb,
	}
}

// Hyperbee returns the underlying Hyperbee instance.
func (s *StateStore) Hyperbee() *hyperbee.Hyperbee {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.hb
}

// Version returns the current state version sequence number.
func (s *StateStore) Version() uint64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.hb == nil {
		return 0
	}
	return s.hb.Version()
}

// Get retrieves a key from the state store (or active transaction batch buffer).
func (s *StateStore) Get(key []byte) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.inTx && s.txBuf != nil {
		if val, exists := s.txBuf[string(key)]; exists {
			if val == nil {
				return nil, hyperbee.ErrKeyNotFound
			}
			return val, nil
		}
	}

	e, err := s.hb.Get(key)
	if err != nil {
		return nil, err
	}
	if e == nil || e.Value == nil {
		return nil, hyperbee.ErrKeyNotFound
	}
	return e.Value, nil
}

// Set writes a key-value pair to the state store (or buffers in transaction batch).
func (s *StateStore) Set(key, value []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.inTx && s.batch != nil {
		s.txBuf[string(key)] = append([]byte(nil), value...)
		return s.batch.Put(key, value)
	}

	_, err := s.hb.Put(key, value)
	return err
}

// Del deletes a key from the state store (or records tombstone in transaction batch).
func (s *StateStore) Del(key []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.inTx && s.batch != nil {
		s.txBuf[string(key)] = nil
		return s.batch.Del(key)
	}

	_, err := s.hb.Del(key)
	return err
}

// BeginTx starts an atomic transaction batch for contract execution.
func (s *StateStore) BeginTx() error {
	s.txMu.Lock()
	defer s.txMu.Unlock()

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.inTx {
		return ErrTxActive
	}

	s.batch = s.hb.Batch()
	s.txBuf = make(map[string][]byte)
	s.inTx = true
	return nil
}

// CommitTx commits all buffered mutations in the active transaction to Hyperbee.
func (s *StateStore) CommitTx() error {
	s.txMu.Lock()
	defer s.txMu.Unlock()

	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.inTx || s.batch == nil {
		return ErrNoActiveTx
	}

	err := s.batch.Flush()
	s.batch = nil
	s.txBuf = nil
	s.inTx = false
	return err
}

// RollbackTx discards all pending mutations in the active transaction.
func (s *StateStore) RollbackTx() error {
	s.txMu.Lock()
	defer s.txMu.Unlock()

	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.inTx {
		return ErrNoActiveTx
	}

	s.batch = nil
	s.txBuf = nil
	s.inTx = false
	return nil
}

// Checkout returns a historic read-only view of the StateStore at the given version.
func (s *StateStore) Checkout(version uint64) (*StateStore, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	subHB, err := s.hb.Checkout(version)
	if err != nil {
		return nil, fmt.Errorf("failed to checkout hyperbee version %d: %w", version, err)
	}

	return &StateStore{
		hb: subHB,
	}, nil
}

// ListPrefix returns all key-value entries with the given prefix.
func (s *StateStore) ListPrefix(prefix []byte) (map[string][]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make(map[string][]byte)
	it := s.hb.CreateReadStream(hyperbee.RangeOptions{
		GTE: prefix,
	})

	for it.HasNext() {
		entry := it.Next()
		if entry == nil || len(entry.Value) == 0 {
			continue
		}
		if len(prefix) > 0 && !bytes.HasPrefix(entry.Key, prefix) {
			break
		}
		result[string(entry.Key)] = entry.Value
	}

	// Merge uncommitted writes from active transaction
	if s.inTx && s.txBuf != nil {
		for k, v := range s.txBuf {
			if bytes.HasPrefix([]byte(k), prefix) {
				if v == nil {
					delete(result, k)
				} else {
					result[k] = v
				}
			}
		}
	}

	return result, nil
}
