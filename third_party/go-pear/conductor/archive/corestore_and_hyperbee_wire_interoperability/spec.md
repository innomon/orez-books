# Specification: Corestore Engine & Hyperbee Wire Interoperability

## 1. Overview
This track delivers full protocol interoperability with **Corestore** ([holepunchto/corestore](https://github.com/holepunchto/corestore)) and aligns **Hyperbee** ([holepunchto/hyperbee](https://github.com/holepunchto/hyperbee)) with the reference Holepunch JavaScript specifications.

---

## 2. Functional Requirements

### 2.1 Corestore Subsystem (`pkg/corestore`)
1. **Root Primary Key & Cryptographic Derivation**:
   - Master 32-byte seed (`primaryKey`).
   - Deterministic Ed25519 keypair generation using namespaced BLAKE2b:
     $$\text{KeyPair} = \text{DeriveKey}(\text{primaryKey}, \text{namespace}, \text{name})$$
2. **Multi-Core Lifecycle & In-Memory Pool**:
   - `store.Get(opts GetOptions) (*hypercore.Hypercore, error)`: Retrieves or creates Hypercores by name, public key, or discovery key.
   - In-memory instance caching and thread-safe deduplication.
3. **Namespaced Sessions**:
   - `store.Session(opts SessionOptions) *Corestore`: Creates isolated sub-stores inheriting root storage while scoping key derivations to a unique namespace.
4. **All-to-All Protomux Replication**:
   - `store.Replicate(conn net.Conn)` / `store.Attach(mux *protomux.Multiplexer)`: Automatically synchronizes all active Hypercores with remote peers matching capabilities.

### 2.2 Hyperbee Wire & Feature Alignment (`pkg/hyperbee`)
1. **Header Block 0 Schema**:
   - Format: `[Protocol: "hyperbee"] [Version: uint (1)] [Metadata: bytes]`
   - Automatic generation on first write; B-Tree nodes start from block `1+`.
   - `GetHeader()` inspection method.
2. **Compare-And-Swap (CAS)**:
   - `PutCAS(key, value []byte, cas func(prev, next *Entry) bool) (*Entry, error)`
3. **Diff & History Streams**:
   - `CreateHistoryStream(opts HistoryOptions) *HistoryIterator`
   - `CreateDiffStream(other *Hyperbee, opts RangeOptions) *DiffIterator`

---

## 3. Architecture & Constraints
- **Zero CGO**: Pure Go implementation compiling with `CGO_ENABLED=0`.
- **Holepunch Reference Compatibility**: Exact match with `holepunchto/corestore` and `holepunchto/hyperbee`.
