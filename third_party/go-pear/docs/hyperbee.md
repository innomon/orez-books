# Hyperbee Protocol & Architecture Specification

This document provides a comprehensive technical overview of **Hyperbee**, its architectural design, binary serialization formats, B-Tree indexing algorithms, streaming iterators, and the exact functionality mapping between the reference JavaScript implementation ([holepunchto/hyperbee](https://github.com/holepunchto/hyperbee)) and the pure Go implementation in `go-pear` ([pkg/hyperbee](/pkg/hyperbee/)).

---

## 1. Overview & Motivation

### 1.1 What is Hyperbee?
**Hyperbee** is a distributed, sorted, append-only B-Tree index built directly on top of a **Hypercore** log. It transforms an append-only sequence of binary blocks into an embedded key-value database providing:
- Logarithmic-time point lookups ($O(\log_M N)$ where $M$ is branching factor, default $16$).
- Ordered range scans (`CreateReadStream`) with prefix matching, bounds (`GTE`, `GT`, `LTE`, `LT`), and reverse ordering.
- Point-in-time snapshot checkouts (`Checkout(version uint64)` and `Snapshot()`).
- Historic mutation streams (`CreateHistoryStream`) and version delta diffing (`CreateDiffStream`).
- Atomic multi-key batch transactions (`Batch()`).
- Conditional Compare-and-Swap mutations (`PutCAS`).

### 1.2 Motivation in the Holepunch Stack
Traditional key-value stores (e.g., LevelDB, RocksDB, SQLite) use mutable disk files or LSM compaction trees that cannot be replicated directly over peer-to-peer networks without transmitting whole database snapshots or complex write-ahead logs.

Hyperbee resolves this by structuring every B-Tree page mutation as an **immutable block appended to an underlying Hypercore**:
1. **P2P Verifiable Key-Value State:** Every update appends one or more immutable B-Tree nodes. Peers replicate only the necessary blocks on-demand over Protomux channels (`/pkg/protomux/`).
2. **Deterministic App State & File Indexing:** 
   - **Hyperdrive** (`/pkg/hyperdrive/`) uses Hyperbee as its metadata index core, mapping POSIX file paths to file sizes, block offsets, and content blob hashes.
   - **GnoVM Smart Contracts** (`/pkg/runtime/gno/state.go`) use Hyperbee for deterministic persistent state storage, atomic transaction rollbacks, and historical queries.
3. **Zero-Overhead Time Travel:** Because historical blocks are never overwritten, querying any past version $V$ requires zero data copying—the database simply reads the B-Tree root at block $V-1$.

---

## 2. Binary Wire Formats & Node Encoding

Hyperbee uses **Compact-Encoding** (`/pkg/compactenc/`) to serialize all header metadata and B-Tree nodes with variable-width integer encodings for minimal wire overhead.

### 2.1 Header Block 0
The first block (index `0`) of any Hyperbee Hypercore is reserved for the metadata **Header**:

```
┌─────────────────────────────────────────────────────────────┐
│                    Hyperbee Block 0 (Header)                │
├─────────────────┬───────────────────┬───────────────────────┤
│ Protocol (str)  │   Version (uint)  │   Metadata (buffer)   │
│  "hyperbee"     │         1         │    (optional bytes)   │
└─────────────────┴───────────────────┴───────────────────────┘
```

#### Binary Encoding Schema:
```go
// PreencodeHeader calculates the required buffer size
size = PreencodeString("hyperbee") + PreencodeUint(version) + PreencodeBuffer(metadata)
```

| Field | Compact-Encoding Type | Description |
| :--- | :--- | :--- |
| `Protocol` | `String` | Constant protocol identifier string `HeaderProtocolID = "hyperbee"`. |
| `Version` | `Uint` (Varint) | Header format version (currently `1`). |
| `Metadata` | `Buffer` (Length-prefixed) | Optional arbitrary application-level metadata payload. |

---

### 2.2 B-Tree Node Binary Encoding
All blocks from index `1` upwards represent B-Tree **Node** records (`/pkg/hyperbee/node.go`).

```
┌────────────────────────────────────────────────────────────────────────┐
│                        Hyperbee B-Tree Node Block                      │
├────────────────┬─────────────────┬─────────────────┬───────────────────┤
│   Seq (uint64) │ KeyCount (uint) │ KeyVal Entries  │ ChildCount (uint) │
│                │                 │  [KeyVal ... ]  │  [ChildSeq ... ]  │
└────────────────┴─────────────────┴─────────────────┴───────────────────┘
```

#### Node Fields:
- `Seq` (`uint64`): The Hypercore block sequence number where this node is stored.
- `Keys` (`[]*KeyVal`): Sorted slice of key-value pairs stored in this node.
- `Children` (`[]uint64`): Slice of block sequence numbers pointing to child B-Tree nodes. If `len(Children) == 0`, the node is a **leaf node**.

#### KeyVal Binary Serialization:
Each `KeyVal` inside a node is encoded as:
1. `Seq` (`uint64`): The block sequence number when this specific key-value pair was created or updated.
2. `Key` (`Buffer`): The raw byte slice of the database key.
3. `HasValue` (`Uint`): `1` if a value exists, `0` if deleted (tombstone).
4. `Value` (`Buffer`, conditional): The raw byte slice of the value (only present if `HasValue == 1`).

```go
type KeyVal struct {
    Seq   uint64
    Key   []byte
    Value []byte // nil represents a deletion tombstone
}

type Node struct {
    Seq      uint64
    Keys     []*KeyVal
    Children []uint64
}
```

---

## 3. B-Tree Algorithms & Mutation Semantics

### 3.1 Point Query & Binary Search
When querying a key $K$ (`Get(key)`):
1. Load the current root node from `core.Length() - 1` (or `version - 1` if querying a historic checkout).
2. On each node, execute binary search (`FindKeyIndex(key)`):
   - If exact match is found and `Value != nil`: return `Entry{Seq, Key, Value}`.
   - If exact match is found and `Value == nil`: return `ErrKeyNotFound` (key deleted via tombstone).
   - If no exact match:
     - If leaf node (`len(Children) == 0`): return `ErrKeyNotFound`.
     - Otherwise, follow child pointer `Children[index]` and repeat search.

```
                    Root Node [Seq: 5]
                  Keys: ["m"] | Children: [3, 4]
                             /   \
                            /     \
             Left Child [Seq: 3]   Right Child [Seq: 4]
           Keys: ["a", "g"]        Keys: ["p", "z"]
           Children: [] (Leaf)     Children: [] (Leaf)
```

---

### 3.2 Insertion & Page Splits ($M=16$)
Hyperbee maintains sorted B-Tree invariants with a configurable branching limit `DefaultMaxKeys = 16`.

```mermaid
flowchart TD
    A[Start Insert Key, Value] --> B{Tree Empty?}
    B -- Yes --> C[Append Block 0 Header if missing]
    C --> D[Append Block 1 Root Node with KeyVal]
    B -- No --> E[Traverse tree down to target leaf]
    E --> F[Insert KeyVal in sorted position]
    F --> G{Len Keys > MaxKeys?}
    G -- No --> H[Append new Node to Hypercore]
    G -- Yes --> I[Split Node at median index M/2]
    I --> J[Save Left Child Node]
    J --> K[Save Right Child Node]
    K --> L[Append Parent Node with Median Key and Child Pointers]
```

1. **Leaf Insertion:** When a new key is added, a new leaf node is constructed containing the inserted key and appended to the Hypercore.
2. **Page Split:** When `len(node.Keys) > maxKeys`:
   - Calculate median index: $\text{mid} = \lfloor \text{len} / 2 \rfloor$.
   - Create and append **Left Child Node** with keys `keys[:mid]`.
   - Create and append **Right Child Node** with keys `keys[mid+1:]`.
   - Create and append **Parent Root Node** containing the median key `keys[mid]` with `Children = [leftSeq, rightSeq]`.

---

### 3.3 Atomic Batch Transactions (`Batch`)
Atomic transactions buffer multiple mutations in memory before committing:
- `b := hb.Batch()`
- `b.Put(key, value)`
- `b.Del(key)`
- `b.Flush()`: Commits all buffered operations sequentially to the underlying Hypercore.

```go
type Batch struct {
    mu        sync.Mutex
    hb        *Hyperbee
    ops       []batchOp
    committed bool
}
```

---

### 3.4 Compare-and-Swap (CAS)
Hyperbee supports optimistic concurrency control via `PutCAS`:

```go
entry, err := hb.PutCAS(key, newValue, func(prev, next *hyperbee.Entry) bool {
    // Only update if key does not exist or previous value matches expectation
    return prev == nil || bytes.Equal(prev.Value, expectedValue)
})
```

---

## 4. Streaming Iterators & Version Delta Streams

### 4.1 Range Scans (`CreateReadStream`)
`CreateReadStream(opts ...RangeOptions)` performs an in-order tree traversal, applying filtering and ordering:
- `GTE`: Greater than or equal to key.
- `GT`: Strictly greater than key.
- `LTE`: Less than or equal to key.
- `LT`: Strictly less than key.
- `Reverse`: Descending sort order.
- `Limit`: Maximum number of entries returned.

```go
it := hb.CreateReadStream(hyperbee.RangeOptions{
    GTE:   []byte("users/a"),
    LT:    []byte("users/z"),
    Limit: 50,
})

for it.HasNext() {
    entry := it.Next()
    fmt.Printf("Key: %s, Value: %s (seq=%d)\n", entry.Key, entry.Value, entry.Seq)
}
```

---

### 4.2 Version Diff Stream (`CreateDiffStream`)
`CreateDiffStream(other *Hyperbee)` computes key-level deltas between two checkouts:

```go
diffIt := currentDB.CreateDiffStream(oldCheckout)
for diffIt.HasNext() {
    diff := diffIt.Next()
    if diff.Left != nil && diff.Right == nil {
        fmt.Printf("Deleted key: %s\n", diff.Left.Key)
    } else if diff.Left == nil && diff.Right != nil {
        fmt.Printf("Added key: %s\n", diff.Right.Key)
    } else {
        fmt.Printf("Updated key: %s\n", diff.Left.Key)
    }
}
```

---

### 4.3 History Stream (`CreateHistoryStream`)
`CreateHistoryStream()` sequentially inspects all blocks appended from block `1` to `core.Length()-1`, reconstructing the exact sequence of historical mutations:

```go
histIt := hb.CreateHistoryStream()
for histIt.HasNext() {
    item := histIt.Next()
    fmt.Printf("Seq %d: %s (deleted=%v)\n", item.Seq, item.Entry.Key, item.IsDel)
}
```

---

## 5. Go vs. Node.js Reference Mapping

Below is the complete API and structural mapping between `holepunchto/hyperbee` (JavaScript) and `go-pear/pkg/hyperbee` (Pure Go).

| JavaScript (`holepunchto/hyperbee`) | Go (`go-pear/pkg/hyperbee`) | Status / Notes |
| :--- | :--- | :--- |
| `new Hyperbee(core, options)` | [`New(core, ...Options)`](/pkg/hyperbee/hyperbee.go) | Fully supported; initializes with configurable `maxKeys`, `prefix`, and `version`. |
| `db.version` | [`hb.Version() uint64`](/pkg/hyperbee/hyperbee.go) | Returns current block length or historic version. |
| `db.getHeader()` | [`hb.GetHeader() (*Header, error)`](/pkg/hyperbee/header.go) | Reads and decodes Block 0 metadata. |
| `db.get(key)` | [`hb.Get(key []byte) (*Entry, error)`](/pkg/hyperbee/hyperbee.go) | Point lookup with binary search; handles tombstones. |
| `db.put(key, value, [options])` | [`hb.Put(key, value []byte) (*Entry, error)`](/pkg/hyperbee/hyperbee.go) | Appends new B-Tree root node with split logic. |
| `db.del(key)` | [`hb.Del(key []byte) (*Entry, error)`](/pkg/hyperbee/hyperbee.go) | Writes tombstone entry (`Value: nil`). |
| `db.put(key, val, { cas })` | [`hb.PutCAS(key, val, casFunc)`](/pkg/hyperbee/hyperbee.go) | Atomic conditional CAS predicate evaluation. |
| `db.batch()` | [`hb.Batch() *Batch`](/pkg/hyperbee/batch.go) | In-memory atomic mutation buffer with `Flush()`. |
| `db.checkout(version)` | [`hb.Checkout(version uint64)`](/pkg/hyperbee/hyperbee.go) | Read-only historic view at block `version`. |
| `db.snapshot()` | [`hb.Snapshot()`](/pkg/hyperbee/hyperbee.go) | Read-only point-in-time snapshot. |
| `db.sub(prefix)` | [`hb.Sub(prefix string)`](/pkg/hyperbee/hyperbee.go) | Transparent prefix-scoped sub-database. |
| `db.createReadStream([options])` | [`hb.CreateReadStream(...RangeOptions)`](/pkg/hyperbee/iterator.go) | Ordered in-order range scanner with filtering. |
| `db.createDiffStream(other)` | [`hb.CreateDiffStream(other, ...)`](/pkg/hyperbee/diff.go) | Compares two checkouts and yields key differences. |
| `db.createHistoryStream()` | [`hb.CreateHistoryStream(...)`](/pkg/hyperbee/diff.go) | Traverses historical blocks and yields mutations. |
| `messages.Header` | [`PreencodeHeader` / `DecodeHeader`](/pkg/hyperbee/header.go) | Binary wire format matching Holepunch JS. |
| `messages.Node` | [`PreencodeNode` / `DecodeNode`](/pkg/hyperbee/node.go) | Binary B-Tree node format matching Holepunch JS. |

---

## 6. Verification & Automated Testing

All Hyperbee features are verified with automated unit and integration tests:

```bash
# Run unit tests covering Header Block 0, B-Tree splits, CAS, Batch, and Range/Diff streams
go test -v ./pkg/hyperbee/...

# Run GnoVM smart contract state engine tests backed by Hyperbee
go test -v ./pkg/runtime/gno/...
```
