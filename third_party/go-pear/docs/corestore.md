# Corestore Multi-Core Engine Architecture & Specification

This document provides a comprehensive technical overview of **Corestore**, its multi-core management architecture, deterministic cryptographic key derivation mathematics, session namespacing lifecycles, and all-to-all Protomux replication protocol flows in `go-pear` ([pkg/corestore](/pkg/corestore/)), comparing it with the reference JavaScript implementation ([holepunchto/corestore](https://github.com/holepunchto/corestore)).

---

## 1. Corestore Overview & Storage Topology

### 1.1 What is Corestore?

**Corestore** is a unified multi-Hypercore collection manager that provides:

1. **Deterministic Key Derivation:** Derives thousands of distinct cryptographic Ed25519 keypairs from a single 32-byte master `primaryKey` root seed.
2. **Session Namespacing:** Creates lightweight, namespaced sub-stores (`store.Session(...)`) that partition core identifiers without duplicating in-memory allocations or underlying storage.
3. **Transparent On-Disk Persistence:** Organizes block files and keypairs deterministically under a root storage directory (`storage/cores/<hexPublicKey>/blocks`).
4. **All-to-All Channel Replication:** Binds an entire collection of current and dynamically created Hypercores to a single multiplexed Protomux transport (`/pkg/protomux/`).

### 1.2 Multi-Core Architecture in Pear

```
                               ┌────────────────────────┐
                               │   Master PrimaryKey    │
                               │        (32 Bytes)      │
                               └───────────┬────────────┘
                                           │
                    ┌──────────────────────┴──────────────────────┐
                    ▼                                             ▼
          Namespace: "hyperdrive"                       Namespace: "gnovm"
          ┌──────────────────────┐                     ┌──────────────────────┐
          │   Corestore Session  │                     │   Corestore Session  │
          └──────────┬───────────┘                     └──────────┬───────────┘
                     │                                            │
        ┌────────────┴────────────┐                  ┌────────────┴────────────┐
        ▼                         ▼                  ▼                         ▼
  Metadata Core             Content Core       State DB Core             Autobase Core
  Name: "metadata"          Name: "blobs"      Name: "gno-state-db"      Name: "gno-autobase-log"
  (B-Tree Directory Index)  (Blob Chunks)      (Hyperbee State Store)    (Consensus Audit Log)
```

In the Holepunch ecosystem:

- **Hyperdrive** (`/pkg/hyperdrive/`) uses Corestore to co-locate and deterministically derive its metadata and content cores.
- **GnoVM Runtime** (`/pkg/runtime/gno/`) uses Corestore to maintain isolated state feeds and causal consensus logs.
- **Pear CLI** (`/pkg/cli/`) uses Corestore to persist all application feeds under `~/.pear` or custom storage paths.

---

## 2. Deterministic Key Derivation Mathematics & Namespacing

### 2.1 Cryptographic Seed Derivation Formula

Corestore eliminates the need to manage individual private key files for each Hypercore. Given a 32-byte master seed `primaryKey`, an optional byte sequence `namespace`, and a string `name`:

$$\text{Seed} = \text{BLAKE2b-256}\left(\text{key}=\text{primaryKey}, \text{input}=[\text{namespace} \mathbin{\Vert} \text{name}]\right)$$

$$\text{PrivateKey} = \text{Ed25519-Expand}(\text{Seed}), \quad \text{PublicKey} = \text{Ed25519-PublicKey}(\text{PrivateKey})$$

```go
func CreateKeyPair(primaryKey [32]byte, namespace []byte, name string) (*hypercore.KeyPair, error) {
    h, err := blake2b.New256(primaryKey[:])
    if err != nil {
        return nil, err
    }

    if len(namespace) > 0 {
        h.Write(namespace)
    }
    h.Write([]byte(name))

    seed := h.Sum(nil)
    privKey := ed25519.NewKeyFromSeed(seed)
    pubKey := privKey.Public().(ed25519.PublicKey)

    var kp hypercore.KeyPair
    copy(kp.PublicKey[:], pubKey)
    copy(kp.SecretKey[:], privKey)

    return &kp, nil
}
```

### 2.2 Namespace Scoping & Sub-Stores

A session extends the namespace of its parent:

$$\text{SessionNamespace} = \text{ParentNamespace} \mathbin{\Vert} \text{ChildNamespace}$$

This guarantees mathematical collision resistance: cores derived within different session namespaces will generate completely unique Ed25519 keys even if they share the same human-readable `name` (e.g., `"metadata"`).

---

## 3. In-Memory Lifecycle, Session Scoping & Deduplication

### 3.1 Corestore Struct & Caching

`Corestore` maintains thread-safe internal lookup tables:

- `cores map[[32]byte]*hypercore.Hypercore`: Primary lookup table indexed by 32-byte public key.
- `namedCores map[string]*hypercore.Hypercore`: Cache indexed by `namespace + ":" + name`.
- `onCoreCreated []func(core *hypercore.Hypercore)`: Observers notified when new cores are instantiated during active replication.

```go
type Corestore struct {
    mu         sync.RWMutex
    primaryKey [32]byte
    namespace  []byte
    storage    string
    closed     bool

    cores      map[[32]byte]*hypercore.Hypercore
    namedCores map[string]*hypercore.Hypercore

    onCoreCreated []func(core *hypercore.Hypercore)
}
```

### 3.2 Thread-Safe Retrieval Flow (`Get`)

When `cs.Get(opts)` is invoked:

1. **Name Lookup:** If `opts.Name` is provided, compute `cacheKey = namespace + ":" + opts.Name`. If already cached, return existing instance.
2. **Key Lookup:** If `opts.Key` is provided and exists in `cs.cores`, return existing instance.
3. **Core Creation:** If not found:
   - Derive keypair using `CreateKeyPair(primaryKey, namespace, name)` if `opts.KeyPair` is nil.
   - Resolve on-disk storage directory `storage/cores/<hexPublicKey>/`.
   - Instantiate `hypercore.NewWithStorage(keyPair, manifest, storageDir)`.
   - Save to `cores` and `namedCores` cache maps.
   - Notify active replication listeners via `onCoreCreated`.

---

## 4. All-to-All Protomux Replication Protocol Flow

When two peers connect over an encrypted Noise stream (`/pkg/secretstream/`), Corestore replicates all contained cores across a single multiplexer.

```mermaid
sequenceDiagram
    autonumber
    participant PeerA as Peer A (Corestore Initiator)
    participant PeerB as Peer B (Corestore Responder)

    Note over PeerA,PeerB: Protomux Multiplexer Initialized over Noise XX Stream

    PeerA->>PeerA: Attach all loaded cores
    PeerB->>PeerB: Attach all loaded cores

    Note over PeerA,PeerB: Channel: "hypercore/alpha", ID: DiscoveryKey(Core1)
    PeerA->>PeerB: Handshake { Capability: Cap(Core1, Initiator) }
    PeerB->>PeerA: Handshake { Capability: Cap(Core1, Responder) }
    PeerA->>PeerB: Sync (Type 0) & Range (Type 8)

    Note over PeerA,PeerB: Dynamic Core Instantiation: PeerA creates Core2
    PeerA->>PeerA: onCoreCreated callback triggered -> attachCore(Core2)
    Note over PeerA,PeerB: Channel: "hypercore/alpha", ID: DiscoveryKey(Core2)
    PeerA->>PeerB: Handshake { Capability: Cap(Core2, Initiator) }
    PeerB->>PeerA: Handshake { Capability: Cap(Core2, Responder) }
```

### 4.1 Dynamic Replication Handlers

`cs.Replicate(conn, isInitiator, handshakeHash)` sets up a `ReplicationSession`:

1. Binds all currently active Hypercores to Protomux channels using their individual `DiscoveryKey`s.
2. Registers a lifecycle hook on `cs.onCoreCreated` so any Hypercore instantiated *after* replication has started is automatically bound and announced to the remote peer without restarting the connection.

```go
type ReplicationSession struct {
    store         *Corestore
    mux           *protomux.Multiplexer
    isInitiator   bool
    handshakeHash [32]byte
    peers         map[[32]byte]*hypercore.ReplicatorPeer
}
```

---

## 5. Go vs. Node.js Reference Mapping & Usage Examples

### 5.1 Functionality Mapping Table

| JavaScript (`holepunchto/corestore`) | Go (`go-pear/pkg/corestore`) | Description |
| :--- | :--- | :--- |
| `new Corestore(storage, [options])` | [`New(...Options)`](/pkg/corestore/corestore.go) | Initializes store with master `primaryKey` and storage directory. |
| `store.primaryKey` | [`cs.PrimaryKey() [32]byte`](/pkg/corestore/corestore.go) | 32-byte root cryptographic seed. |
| `store.namespace` | [`cs.Namespace() []byte`](/pkg/corestore/corestore.go) | Current session namespace prefix. |
| `store.session([options])` | [`cs.Session(...SessionOptions)`](/pkg/corestore/corestore.go) | Creates isolated namespaced sub-store sharing core pool. |
| `store.createKeyPair(name)` | [`cs.CreateKeyPair(name)`](/pkg/corestore/crypto.go) | Deterministic Ed25519 key derivation from name + namespace. |
| `store.get(options)` | [`cs.Get(opts GetOptions)`](/pkg/corestore/corestore.go) | Retrieves or creates a Hypercore by name, key, or keypair. |
| `store.replicate(stream, [options])` | [`cs.Replicate(conn, isInit, hash)`](/pkg/corestore/replicate.go) | Attaches all cores to Protomux multiplexer for all-to-all replication. |
| `store.cores` | [`cs.Cores() []*Hypercore`](/pkg/corestore/corestore.go) | Returns slice of all active Hypercores loaded in memory. |
| `store.close()` | [`cs.Close() error`](/pkg/corestore/corestore.go) | Closes store and releases resources. |

---

### 5.2 Pure Go Usage Example

```go
package main

import (
    "fmt"
    "log"

    "go-pear/pkg/corestore"
    "go-pear/pkg/hyperbee"
)

func main() {
    // 1. Initialize Corestore with persistent on-disk storage
    store, err := corestore.New(corestore.Options{
        Storage: "./my-app-storage",
    })
    if err != nil {
        log.Fatal(err)
    }
    defer store.Close()

    // 2. Create an isolated session for database state
    dbSession := store.Session(corestore.SessionOptions{
        Namespace: []byte("db/v1"),
    })

    // 3. Get or deterministically derive a named Hypercore
    stateCore, err := dbSession.Get(corestore.GetOptions{
        Name: "user-accounts",
    })
    if err != nil {
        log.Fatal(err)
    }

    // 4. Wrap the Hypercore with a Hyperbee B-Tree index
    db, err := hyperbee.New(stateCore)
    if err != nil {
        log.Fatal(err)
    }

    // 5. Perform persistent key-value operations
    _, _ = db.Put([]byte("alice"), []byte("developer"))
    entry, _ := db.Get([]byte("alice"))

    fmt.Printf("User: %s -> %s (Core Key: %x)\n", 
        entry.Key, entry.Value, stateCore.Key[:8])
}
```

---

## 6. Verification & Automated Testing

All Corestore operations and replication mechanics are verified via automated tests:

```bash
# Run Corestore unit and key derivation tests
go test -v ./pkg/corestore/...

# Run all-to-all Protomux replication and multi-core synchronization tests
go test -v -run TestCorestoreReplication ./pkg/corestore/
```
