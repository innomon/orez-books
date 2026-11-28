# Specification: Hyperbee & Autobase Distributed Data Structures

## 1. Overview
This track delivers two foundational Holepunch-compatible distributed data structures in pure Go:
1. **Hyperbee (`pkg/hyperbee`)**: A self-indexing B-Tree stored on top of an append-only `Hypercore`. It provides sorted key-value storage, atomic batches, range queries, snapshots, and inclusion proofs.
2. **Autobase (`pkg/autobase`)**: A multi-writer causal linearization engine that combines multiple independent Hypercore writers into a single deterministic linearized output core using causal clocks and DAG resolution.

---

## 2. Functional Requirements

### 2.1 Hyperbee Subsystem (`pkg/hyperbee`)
- **B-Tree Node Serialization**: Binary Compact-Encoding representation of B-Tree nodes, keys, values, child offsets, and bloom filters.
- **Key-Value Operations**:
  - `Put(key []byte, value []byte) (*Entry, error)`
  - `Get(key []byte) (*Entry, error)`
  - `Del(key []byte) (*Entry, error)`
- **Range & Prefix Iterators**:
  - `CreateReadStream(opts RangeOptions) *Iterator`
  - Support `GTE`, `LTE`, `GT`, `LT`, `Reverse`, `Limit`.
- **Atomic Batches / Transactions**:
  - `Batch()` interface buffering writes in memory and atomically committing B-Tree revisions to the underlying Hypercore in a minimal number of block appends.
- **Versioning & Snapshots**:
  - `Checkout(version uint64) *Hyperbee`: Read-only point-in-time snapshot of the database at an earlier block version.
  - `Snapshot() *Hyperbee`: Clones the current view.
- **Sub-databases (Namespaces)**:
  - `Sub(prefix string) *Hyperbee`: Creates an isolated logical sub-database sharing the underlying tree.

### 2.2 Autobase Subsystem (`pkg/autobase`)
- **Multi-Writer Indexing**: Manages a set of input Hypercore writers (users/nodes).
- **Causal Graph & Vector Clocks**: Tracks clock vectors (`map[string]uint64`) per message block to establish partial causal order.
- **Deterministic Linearization**: Implements topological sort / tie-breaking on causal DAG to produce a linear sequence of operations.
- **Linearized View**: Exposes an append-only virtual Hypercore representing the deterministic merged history.

---

## 3. Architecture & Constraints
- **Zero CGO**: Pure Go implementation compiling with `CGO_ENABLED=0`.
- **Holepunch Reference Compatibility**: Exact match with `holepunchto/hyperbee` binary encoding and B-Tree structure.
- **Memory Efficiency**: Binary searches in node key arrays and efficient page caching.
