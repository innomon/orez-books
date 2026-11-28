package corestore

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"go-pear/pkg/hypercore"
	"go-pear/pkg/policy"
)

var (
	ErrCorestoreClosed = errors.New("corestore: store closed")
	ErrInvalidGetOpts  = errors.New("corestore: must specify either Name, Key, or KeyPair")
)

// Options configures a root Corestore instance.
type Options struct {
	PrimaryKey [32]byte
	Namespace  []byte
	Storage    string
	Policy     *policy.ReplicationPolicy
}

// SessionOptions configures an isolated Corestore session.
type SessionOptions struct {
	PrimaryKey [32]byte
	Namespace  []byte
}

// GetOptions specifies lookup criteria for retrieving or creating a Hypercore.
type GetOptions struct {
	Name      string
	Key       [32]byte
	KeyPair   *hypercore.KeyPair
	Manifest  *hypercore.Manifest
	Overwrite bool
}

// Corestore manages multiple Hypercores, deterministic key derivations, and replication.
type Corestore struct {
	mu         *sync.RWMutex
	primaryKey [32]byte
	namespace  []byte
	storage    string
	closed     bool

	cores      map[[32]byte]*hypercore.Hypercore
	namedCores map[string]*hypercore.Hypercore
	policy     *policy.ReplicationPolicy

	onCoreCreated []func(core *hypercore.Hypercore)
}

// New creates a new Corestore instance with a master primaryKey.
func New(opts ...Options) (*Corestore, error) {
	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
	}

	pk := opt.PrimaryKey
	if pk == [32]byte{} {
		if opt.Storage != "" {
			keyPath := filepath.Join(opt.Storage, "primary.key")
			if data, err := os.ReadFile(keyPath); err == nil && len(data) == 32 {
				copy(pk[:], data)
			} else {
				var err error
				pk, err = GeneratePrimaryKey()
				if err != nil {
					return nil, fmt.Errorf("failed to generate primary key: %w", err)
				}
				_ = os.MkdirAll(opt.Storage, 0755)
				_ = os.WriteFile(keyPath, pk[:], 0600)
			}
		} else {
			var err error
			pk, err = GeneratePrimaryKey()
			if err != nil {
				return nil, fmt.Errorf("failed to generate primary key: %w", err)
			}
		}
	}

	return &Corestore{
		mu:         &sync.RWMutex{},
		primaryKey: pk,
		namespace:  opt.Namespace,
		storage:    opt.Storage,
		policy:     opt.Policy,
		cores:      make(map[[32]byte]*hypercore.Hypercore),
		namedCores: make(map[string]*hypercore.Hypercore),
	}, nil
}

// SetPolicy sets the replication policy for this Corestore.
func (cs *Corestore) SetPolicy(p *policy.ReplicationPolicy) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.policy = p
}

// Policy returns the active replication policy.
func (cs *Corestore) Policy() *policy.ReplicationPolicy {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	return cs.policy
}

// PrimaryKey returns the master root seed.
func (cs *Corestore) PrimaryKey() [32]byte {
	return cs.primaryKey
}

// Namespace returns the current session namespace prefix.
func (cs *Corestore) Namespace() []byte {
	return cs.namespace
}

// Session creates an isolated namespaced sub-store sharing the parent core pool.
func (cs *Corestore) Session(opts ...SessionOptions) *Corestore {
	var opt SessionOptions
	if len(opts) > 0 {
		opt = opts[0]
	}

	pk := cs.primaryKey
	if opt.PrimaryKey != [32]byte{} {
		pk = opt.PrimaryKey
	}

	ns := cs.namespace
	if len(opt.Namespace) > 0 {
		ns = append(append([]byte(nil), cs.namespace...), opt.Namespace...)
	}

	return &Corestore{
		mu:            cs.mu,
		primaryKey:    pk,
		namespace:     ns,
		storage:       cs.storage,
		policy:        cs.policy,
		cores:         cs.cores,
		namedCores:    cs.namedCores,
		onCoreCreated: cs.onCoreCreated,
	}
}

// CreateKeyPair derives an Ed25519 keypair for a specific name under the store's namespace.
func (cs *Corestore) CreateKeyPair(name string) (*hypercore.KeyPair, error) {
	return CreateKeyPair(cs.primaryKey, cs.namespace, name)
}

// Get retrieves an existing Hypercore or creates a new one based on the supplied options.
func (cs *Corestore) Get(opts GetOptions) (*hypercore.Hypercore, error) {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	if cs.closed {
		return nil, ErrCorestoreClosed
	}

	// 1. By Name lookup in cache
	if opts.Name != "" {
		cacheKey := string(cs.namespace) + ":" + opts.Name
		if existing, ok := cs.namedCores[cacheKey]; ok && !opts.Overwrite {
			return existing, nil
		}

		kp := opts.KeyPair
		if kp == nil {
			var err error
			kp, err = CreateKeyPair(cs.primaryKey, cs.namespace, opts.Name)
			if err != nil {
				return nil, err
			}
		}

		storageDir := cs.storageDirForCore(kp.PublicKey)
		core := hypercore.NewWithStorage(kp, opts.Manifest, storageDir)
		cs.cores[core.Key] = core
		cs.namedCores[cacheKey] = core
		cs.notifyCoreCreated(core)
		return core, nil
	}

	// 2. By Key lookup in cache
	if opts.Key != [32]byte{} {
		if existing, ok := cs.cores[opts.Key]; ok && !opts.Overwrite {
			return existing, nil
		}

		kp := opts.KeyPair
		if kp == nil {
			kp = &hypercore.KeyPair{PublicKey: opts.Key}
		}
		storageDir := cs.storageDirForCore(kp.PublicKey)
		core := hypercore.NewWithStorage(kp, opts.Manifest, storageDir)
		cs.cores[core.Key] = core
		cs.notifyCoreCreated(core)
		return core, nil
	}

	// 3. By KeyPair
	if opts.KeyPair != nil {
		if existing, ok := cs.cores[opts.KeyPair.PublicKey]; ok && !opts.Overwrite {
			return existing, nil
		}
		storageDir := cs.storageDirForCore(opts.KeyPair.PublicKey)
		core := hypercore.NewWithStorage(opts.KeyPair, opts.Manifest, storageDir)
		cs.cores[core.Key] = core
		cs.notifyCoreCreated(core)
		return core, nil
	}

	// 4. Default: generate random core
	core := hypercore.New(nil, opts.Manifest)
	cs.cores[core.Key] = core
	cs.notifyCoreCreated(core)
	return core, nil
}

func (cs *Corestore) storageDirForCore(key [32]byte) string {
	if cs.storage == "" {
		return ""
	}
	return filepath.Join(cs.storage, "cores", hex.EncodeToString(key[:]))
}

func (cs *Corestore) notifyCoreCreated(core *hypercore.Hypercore) {
	for _, fn := range cs.onCoreCreated {
		fn(core)
	}
}

// Cores returns a slice of all active Hypercores loaded in this store.
func (cs *Corestore) Cores() []*hypercore.Hypercore {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	result := make([]*hypercore.Hypercore, 0, len(cs.cores))
	for _, c := range cs.cores {
		result = append(result, c)
	}
	return result
}

// Close closes the corestore.
func (cs *Corestore) Close() error {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.closed = true
	return nil
}
