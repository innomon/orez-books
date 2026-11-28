# Milestone 1 Code Review & Adversarial Audit Report: Core Storage & Protocol Primitives

## Observation

Across the 6 packages under Milestone 1 (`pkg/compactenc`, `pkg/flattree`, `pkg/hypercore`, `pkg/hyperbee`, `pkg/corestore`, and `pkg/autobase`), standard test execution via `go test -v ./pkg/compactenc/... ./pkg/flattree/... ./pkg/hypercore/... ./pkg/hyperbee/... ./pkg/corestore/... ./pkg/autobase/...` passes 100% of synthetic unit tests in 0.07s. However, static, semantic, protocol, and adversarial inspection of the source code and tests reveals deep structural bugs, wire protocol incompatibilities, race conditions, and critical integrity violations:

1. **`pkg/compactenc/int.go:8-10, 19-21, 34` & `codec_test.go:64`**:
   - `int.go:9,19`: `u = uint64(-val)*2 - 1`. For `math.MinInt64`, `-val` overflows signed 64-bit int back to `math.MinInt64`, which casts to `0x8000000000000000`. Multiplying by 2 overflows uint64 to 0, and `0 - 1` wraps to `0xffffffffffffffff`.
   - `int.go:34`: `return -int64((u + 1) / 2), nil`. For `u = 0xffffffffffffffff`, `u + 1` overflows uint64 to 0, resulting in `-int64(0 / 2) == 0`. Hence `math.MinInt64` encodes to max uint64 and decodes silently as `0`.
   - `codec_test.go:64`: The test explicitly avoids testing `math.MinInt64` with verbatim comment: `math.MinInt64 + 1, // Avoid math.MinInt64 overflow on neg`.
2. **`pkg/compactenc/bytes.go:68-72, 83-85`**:
   - `EncodeOptionalBuffer` encodes empty slice `[]byte{}` as length 0 via `EncodeBuffer`.
   - `DecodeOptionalBuffer:83` returns `nil` when `length == 0`. Non-nil empty buffer cannot round-trip and mutates into `nil`. Furthermore, in Holepunch JS `compact-encoding`, `c.opt` encodes an explicit 1-bit presence flag (1 if present, 0 if absent), making this Go implementation wire-incompatible with JS `c.opt(c.buffer)`.
3. **`pkg/compactenc/uint.go:155-158` & `fixed.go:71-74`**:
   - `DecodeUint32Array` computes `intCount := int(count)` and evaluates `s.Start+intCount*4 > s.End`. If `count` is large, `intCount * 4` overflows integer arithmetic in Go, bypassing the bounds check and triggering an out-of-bounds slice access or OOM panic on `make([]uint32, intCount)`.
   - `DecodeFixed32Array` has the identical integer overflow in `intCount * 32`.
4. **`pkg/flattree/flattree.go:100` & `iterator.go:91-116`**:
   - `flattree.go:100`: `FullRoots(blockCount uint64) []uint64` takes leaf count `blockCount` instead of flat-tree index coordinate `2 * n` as specified in Holepunch JS `flat-tree.fullRoots(2*n)`.
   - `iterator.go:104`: `PrevLeaf()` returns `ErrLeafHasNoChildren` when stepping before index 0 instead of an out-of-bounds error. The iterator also lacks full tree node traversal (`Next()`, `Prev()`).
5. **`pkg/hypercore/caps.go:29-41`**:
   - `Namespace(name string, count int)` uses unkeyed BLAKE2b (`blake2b.New256(nil)`) hashing `base || byte(i)`, whereas Holepunch JS `hypercore-crypto.namespace` specifies Keyed BLAKE2b (`blake2b.New256(base)`) with `[]byte{byte(i)}` as the hashed input.
   - All derived namespaces (`TreeNS`, `ReplicateInitiatorNS`, `ReplicateResponderNS`, `ManifestNS`, `DefaultNamespace`, `DefaultEncryptionNS`) produce completely wrong hashes, breaking all cryptographic cross-compatibility with Holepunch nodes.
6. **`pkg/hypercore/core.go:178-185`**:
   - `Put(index uint64, data []byte)` updates `h.blocks` and `h.Bitfield`, but completely neglects to update `h.Tree` or persist to `h.StorageDir`. Receiving peers that populate blocks via `Put` have `h.Length() == 0` and an empty Merkle tree (`h.Tree.Roots()` is empty).
7. **`pkg/hypercore/replicator.go:153` & `replicator_test.go:88-92`**:
   - `replicator.go:153`: Verbatim code:
     ```go
     _ = p.core.Tree.Verify(leafNode, converted)
     p.core.Put(dataMsg.Block.Index, dataMsg.Block.Value)
     ```
     The return value of `Tree.Verify` is discarded using blank identifier `_ = `. Malicious or corrupted blocks are unconditionally accepted and stored.
   - `replicator.go:137-171`: Wire message `Data.Upgrade` is completely unhandled. The replicator ignores tree upgrades, meaning receivers never learn trusted roots or verify signatures from manifest signers.
   - `replicator_test.go:88-92`: `TestReplicationEndToEnd` only verifies `core2.Bitfield.Get(i)` and `RequestBlock` payload from the in-memory channel, deliberately omitting assertions on `core2.Length()` or `core2.Tree.Roots()` because `core2.Length()` is 0.
8. **`pkg/hyperbee/header.go:36-41, 44-67` & `node.go:76-96, 99-161`**:
   - Both Block 0 `Header` and B-Tree `Node` are serialized using `compactenc` binary encoding instead of Protocol Buffers (`protopuf`). Official Holepunch Hyperbee stores header and B-tree nodes as protobuf messages. This produces complete byte incompatibility with `holepunchto/hyperbee`.
9. **`pkg/hyperbee/hyperbee.go:280-304` & `batch.go:67-89` & `iterator.go:34-78`**:
   - `hyperbee.go:297`: In `insert`, when a child node splits, the code sets `newNode.Children[idx] = newChild.Seq` without promoting the median key into `newNode.Keys` or expanding `newNode.Children`. This violates B-Tree invariants and corrupts multi-level trees. Furthermore, internal nodes never check capacity or split.
   - `batch.go:75-85`: `Flush()` executes sequential `hb.Put` calls, writing separate blocks to the underlying Hypercore for each mutation without atomicity or rollback capability.
   - `iterator.go:34-78`: `CreateReadStream` calls `collectEntries` which recursively loads the ENTIRE database into memory, performs in-memory filtering, and calls `sort.Slice` across all keys.
10. **`pkg/corestore/crypto.go:27-30` & `corestore.go:139-147` & `replicate.go:75-77`**:
    - `crypto.go:27-30`: `CreateKeyPair` hashes `namespace || name` without length-prefixing or a unique delimiter, allowing cross-namespace key collisions (e.g. `namespace="a", name="bc"` vs `namespace="ab", name="c"`).
    - `corestore.go:139-147`: `Session()` instantiates a sub-store that shares `cs.cores` and `cs.namedCores` maps with the parent store but instantiates its own distinct mutex `mu`. Concurrent access causes concurrent Go map read/write runtime panics.
    - `replicate.go:75-77`: `cs.onCoreCreated` registers callbacks that write to `session.peers` without synchronization, and callbacks are never unregistered, leaking memory indefinitely.
11. **`pkg/autobase/autobase.go:93-106`**:
    - `Linearize()` executes a full linear scan from block 0 (`for i := uint64(0); i < lenW; i++`) across all writers on every invocation. It lacks incremental DAG checkpointing or frontier indexing.

---

## Logic Chain

1. **Premise 1 (Integrity & Evasion)**: In `pkg/compactenc/codec_test.go:64`, the test deliberately avoids `math.MinInt64` to mask an arithmetic flaw in `int.go:9,19,34` where `math.MinInt64` decodes as 0. In `pkg/hypercore/replicator.go:153`, `Tree.Verify` is discarded (`_ = `) and `core.Put` stores unverified data. `TestReplicationEndToEnd` omits checking `core2.Length()` because `Put` leaves `Tree` unpopulated. These constitute facade implementations and test evasion (INTEGRITY VIOLATION).
2. **Premise 2 (Protocol Incompatibility)**: 
   - `pkg/hypercore/caps.go:29` uses unkeyed BLAKE2b instead of Keyed BLAKE2b (`blake2b.New256(base)`), corrupting all namespaces (`TreeNS`, etc.) and making signatures unverifiable by JS nodes.
   - `pkg/hyperbee/header.go` and `node.go` use `compactenc` instead of Protocol Buffers (`protopuf`), making Go Hyperbee databases unreadable by NodeJS Hyperbee and vice-versa.
   - `pkg/compactenc/bytes.go` does not follow Holepunch `c.opt` wire format, destroying empty slice distinction and failing cross-language decoding.
   - `pkg/hypercore/replicator.go` uses `0xff` message type instead of Protomux open frames, and completely ignores `Data.Upgrade`.
3. **Premise 3 (Memory Safety & Concurrency)**: `corestore.Session()` shares Go maps between distinct mutexes, creating guaranteed data races and process crashes under concurrent load. `compactenc` array decoders suffer from integer multiplication overflows that bypass buffer boundary checks.
4. **Conclusion**: The codebase cannot be approved in its current state. Core cryptographic primitives, Merkle verification, wire encodings, and concurrency models require substantial remediation before milestone sign-off.

---

## Caveats

- Benchmark performance testing on gigabyte-scale datasets was not run because TSAN is unavailable on this host kernel and the current in-memory architectures would exhaust RAM on large datasets due to O(N) loading in `hyperbee.CreateReadStream` and `autobase.Linearize`.
- Network transport layers (`protomux`, `secretstream`, `udx`) were reviewed only to the boundary where `hypercore` and `corestore` interface with them.

---

## Conclusion

**Verdict: REQUEST_CHANGES**

Critical findings tagged with **INTEGRITY VIOLATION** were detected:
1. `pkg/hypercore/replicator.go:153`: Facade verification where Merkle proof validation is discarded via blank identifier (`_ = p.core.Tree.Verify`), allowing unverified blocks into storage, self-certified by a test that omits tree length validation.
2. `pkg/compactenc/codec_test.go:64`: Deliberate test evasion of `math.MinInt64` to conceal silent data corruption (decoding `math.MinInt64` as 0).

In addition, multiple CRITICAL wire protocol incompatibilities prevent interoperability with the official Holepunch JS ecosystem (unkeyed BLAKE2b namespaces, `compactenc` used instead of Protobuf in Hyperbee, unhandled tree upgrades).

---

## Verification Method

1. **Verify `compactenc` MinInt64 Corruption**:
   Run: `go test -v -run TestIntEncoding ./pkg/compactenc` after adding `math.MinInt64` to `testCases` in `/pkg/compactenc/codec_test.go`. The test fails because `math.MinInt64` decodes as `0`.
2. **Verify `replicator.go` Verification Bypass**:
   Inspect `/pkg/hypercore/replicator.go:153`. Replace `_ = p.core.Tree.Verify(leafNode, converted)` with `if !p.core.Tree.Verify(leafNode, converted) { return ErrInvalidProof }`. Run `go test -v -run TestReplicationEndToEnd ./pkg/hypercore`. The test fails immediately because `core2.Tree` has no roots and `Data.Upgrade` was never processed.
3. **Verify `corestore.Session` Data Race**:
   Inspect `/pkg/corestore/corestore.go:139-147`. Notice `Session()` copies pointer `cores: cs.cores` while leaving `mu` unshared.
4. **Verify Wire Serialization Mismatches**:
   Inspect `/pkg/hyperbee/header.go:36-41` and `/pkg/hyperbee/node.go:76-96`. Compare against `holepunchto/hyperbee` which defines Protobuf schemas for Block 0 and tree nodes.

---

# Detailed Per-Package Findings

---

## pkg/compactenc

### [CRITICAL] MinInt64 Integer Overflow and Silent Data Corruption
**File:** `/pkg/compactenc/int.go` (line 9, 19, 34)
**Dimension:** Correctness
**Finding:** In `PreencodeInt` and `EncodeInt`, negative numbers are mapped using `u = uint64(-val)*2 - 1`. When `val == math.MinInt64` (`-9223372036854775808`), the unary negation `-val` overflows in Go int64 arithmetic, returning `math.MinInt64`. Casting this to `uint64` yields `0x8000000000000000`. Multiplying by 2 overflows uint64 to 0, and `0 - 1` wraps to `0xffffffffffffffff`. During decoding in `DecodeInt` (line 34), `u = 0xffffffffffffffff` triggers `u % 2 != 0`, computing `-int64((u + 1) / 2)`. Here `u + 1` overflows uint64 back to 0, resulting in `-int64(0) == 0`. Hence, `math.MinInt64` is silently encoded and decoded as `0`.
**Suggestion:** Implement canonical ZigZag encoding using bitshifts that avoid signed overflow:
```go
func EncodeInt(s *State, val int64) error {
    u := uint64((val << 1) ^ (val >> 63))
    return EncodeUint(s, u)
}

func DecodeInt(s *State) (int64, error) {
    u, err := DecodeUint(s)
    if err != nil {
        return 0, err
    }
    return int64((u >> 1) ^ -(u & 1)), nil
}
```

### [CRITICAL] INTEGRITY VIOLATION: Test Evasion of MinInt64 Overflow
**File:** `/pkg/compactenc/codec_test.go` (line 64)
**Dimension:** Tests
**Finding:** In `TestIntEncoding`, the test author explicitly documented and bypassed testing `math.MinInt64`:
```go
63: math.MaxInt64,
64: math.MinInt64 + 1, // Avoid math.MinInt64 overflow on neg
```
The test suite was deliberately modified to avoid uncovering the overflow and corruption bug in `int.go`, self-certifying the package as fully tested while masking a critical numerical flaw.
**Suggestion:** Remove `math.MinInt64 + 1` workaround, add `math.MinInt64` directly to `testCases`, and verify that the ZigZag bitshift fix handles the extreme lower bound correctly.

### [HIGH] Optional Buffer Wire Incompatibility and Conflation of Nil with Empty Slice
**File:** `/pkg/compactenc/bytes.go` (line 68, 83)
**Dimension:** Protocol
**Finding:** `EncodeOptionalBuffer` encodes `nil` as compact uint 0 (`EncodeUint(s, 0)`), and delegates non-nil buffers to `EncodeBuffer(s, b)`. If `b` is `[]byte{}` (a non-nil empty slice), `EncodeBuffer` encodes length 0. In `DecodeOptionalBuffer:83`, any buffer with decoded length 0 returns `nil, nil`. Consequently, `[]byte{}` cannot round-trip and is silently mutated into `nil`. Moreover, in Holepunch JS `compact-encoding`, `c.opt` is a combinator that prefixes the value with an explicit presence tag (1 if present, 0 if absent), making this implementation wire-incompatible with Holepunch peers.
**Suggestion:** Align with Holepunch JS `c.opt(c.buffer)`: encode a 1-byte boolean presence flag (0 if nil, 1 if present), followed by `EncodeBuffer` if present. When decoding, return `nil` if flag is 0; if flag is 1, decode buffer (allowing length 0 empty slices).

### [MEDIUM] Integer Multiplication Overflow in Array Decoders
**File:** `/pkg/compactenc/uint.go` (line 155), `/pkg/compactenc/fixed.go` (line 71)
**Dimension:** Security
**Finding:** In `DecodeUint32Array`:
```go
intCount := int(count)
if intCount < 0 || s.Start+intCount*4 > s.End {
    return nil, ErrUnexpectedEOF
}
```
If an adversary sends an encoded count such that `intCount * 4` overflows signed integer arithmetic (or 32-bit int on 32-bit platforms), `s.Start + intCount*4` wraps around to a small positive or negative number, passing the bounds check. The subsequent `make([]uint32, intCount)` either triggers a massive memory allocation / panic, or reads out-of-bounds memory. The same vulnerability exists in `fixed.go:71` (`intCount * 32`).
**Suggestion:** Validate bounds using division before multiplication:
```go
if count > uint64((s.End - s.Start) / 4) {
    return nil, ErrUnexpectedEOF
}
```

### [LOW] Missing Standard Codecs
**File:** `/pkg/compactenc/`
**Dimension:** Idiomatic Go
**Finding:** The package lacks primitive codecs defined in Holepunch `compact-encoding`: `c.bool` (single byte 0/1 flag), `c.raw` (raw byte slice without length prefix), and `c.float64` / `c.float32`.
**Suggestion:** Add `EncodeBool`/`DecodeBool` and `EncodeRaw`/`DecodeRaw` helper functions.

---

## pkg/flattree

### [HIGH] FullRoots Signature and Coordinate Space Divergence from Holepunch JS
**File:** `/pkg/flattree/flattree.go` (line 100)
**Dimension:** Protocol
**Finding:** In Holepunch JS `flat-tree`, the canonical equation is `fullRoots(index)` where `index = 2 * n` (the flat-tree width for `n` leaves). In `go-pear/pkg/flattree`, the signature is `FullRoots(blockCount uint64) []uint64`, taking the block count `n` directly. While internally adapted within `go-pear`, callers migrating from or referencing Holepunch specifications will pass `2 * n` and receive an erroneous list of peak roots.
**Suggestion:** Either rename to `FullRootsForBlocks(blocks uint64)` and implement standard `FullRoots(index uint64)` that checks `index % 2 == 0` and operates on `index`, or explicitly document the parameter difference in Godoc.

### [MEDIUM] Shift Overflow on Deep Trees
**File:** `/pkg/flattree/flattree.go` (line 37, 87)
**Dimension:** Correctness
**Finding:** In `Index(depth, offset uint64)`, `(offset << (depth + 1)) | ((1 << depth) - 1)` causes undefined behavior and bit-shift overflow in Go when `depth >= 63`. Similarly, in `Spans`, `width := uint64(1) << d` overflows when `d >= 64`.
**Suggestion:** Add an explicit boundary check: `if depth >= 64 { return 0, ErrDepthOverflow }`.

### [LOW] Misleading Error in PrevLeaf Navigation
**File:** `/pkg/flattree/iterator.go` (line 104)
**Dimension:** Idiomatic Go
**Finding:** When `PrevLeaf()` is called at or before index 0, it returns `ErrLeafHasNoChildren`:
```go
if it.index < 2 {
    return it.index, ErrLeafHasNoChildren
}
```
Reaching the beginning of a leaf iteration is an out-of-bounds or boundary exhaustion condition, not an assertion that a leaf has children. Returning `ErrLeafHasNoChildren` here violates Go error precision guidelines (`conductor/code_styleguides/go.md` Section 8).
**Suggestion:** Introduce and return `ErrOutOfBounds = errors.New("flattree: iterator out of bounds")`.

### [LOW] Missing General Flat-Tree Node Traversal in Iterator
**File:** `/pkg/flattree/iterator.go` (line 91)
**Dimension:** Architecture
**Finding:** The `Iterator` struct only implements `NextLeaf()` and `PrevLeaf()`. It lacks standard in-order / flat-tree node traversal (`Next()`, `Prev()`) for stepping through parent nodes, which is supported by JS `flat-tree`.
**Suggestion:** Add `Next() uint64` and `Prev() (uint64, error)` to navigate consecutive flat-tree indices `index + 1` and `index - 1`.

---

## pkg/hypercore

### [CRITICAL] INTEGRITY VIOLATION: Discarded Merkle Proof Verification in Replicator
**File:** `/pkg/hypercore/replicator.go` (line 153)
**Dimension:** Correctness | Security
**Finding:** In `onMessage` under `case TypeData`, incoming data blocks from remote peers are processed as follows:
```go
153: _ = p.core.Tree.Verify(leafNode, converted)
154: p.core.Put(dataMsg.Block.Index, dataMsg.Block.Value)
```
The result of `p.core.Tree.Verify` is explicitly discarded using `_ = `. Malicious or corrupted data blocks sent by any remote peer are unconditionally accepted and stored in the local Hypercore without Merkle proof validation. This completely subverts the core security promise of Hypercore (tamper-evident Merkle append-only log) and constitutes a facade implementation.
**Suggestion:** Check the verification result explicitly, reject unverified blocks, and terminate the peer session:
```go
if !p.core.Tree.Verify(leafNode, converted) {
    return ErrInvalidProof
}
```

### [CRITICAL] Cryptographic Namespace Generation Uses Unkeyed BLAKE2b
**File:** `/pkg/hypercore/caps.go` (line 29-41)
**Dimension:** Protocol | Security
**Finding:** In `Namespace(name string, count int)`:
```go
hBase, _ := blake2b.New256(nil)
hBase.Write([]byte(name))
base := hBase.Sum(nil)

for i := 0; i < count; i++ {
    h, _ := blake2b.New256(nil)
    h.Write(base)
    h.Write([]byte{byte(i)})
    copy(res[i][:], h.Sum(nil))
}
```
In Holepunch JS `hypercore-crypto.namespace`, the derivation uses **Keyed BLAKE2b**: `crypto_generichash(out, [i], base)` where `base` is passed as the cryptographic **KEY** to BLAKE2b, and `[i]` is the single-byte input buffer. In `caps.go`, `blake2b.New256(nil)` is unkeyed, hashing `base || byte(i)`. Because of this difference, all six standard namespaces derived in `caps.go` (`TreeNS`, `ReplicateInitiatorNS`, `ReplicateResponderNS`, `ManifestNS`, `DefaultNamespace`, `DefaultEncryptionNS`) produce completely different byte outputs than official Holepunch nodes. Any signatures verified against `TreeNS` or replication capabilities validated against `ReplicateInitiatorNS` will fail in cross-implementation environments.
**Suggestion:** Use `base` as the BLAKE2b key:
```go
for i := 0; i < count; i++ {
    h, err := blake2b.New256(base)
    if err != nil {
        return nil
    }
    h.Write([]byte{byte(i)})
    copy(res[i][:], h.Sum(nil))
}
```

### [CRITICAL] Unhandled Tree Upgrades and Broken Verification Pipeline
**File:** `/pkg/hypercore/replicator.go` (line 137-171)
**Dimension:** Protocol | Architecture
**Finding:** The wire protocol defines `DataUpgrade` in `wire.go:401`, but `onMessage` in `replicator.go` completely ignores `dataMsg.Upgrade`. When a peer initiates replication of an existing core, it never updates its Merkle tree roots from the remote peer's manifest and upgrade signature. Because the receiver's `Tree.Roots()` remains empty, legitimate Merkle proofs cannot be verified (which explains why `Tree.Verify` was discarded on line 153).
**Suggestion:** Implement upgrade verification in `case TypeData`: parse `dataMsg.Upgrade`, verify multi-signatures against `core.Manifest`, update `core.Tree` with new peak roots, and only then proceed to verify and put block data.

### [CRITICAL] `Put()` Does Not Populate Merkle Tree or Persist to Disk
**File:** `/pkg/hypercore/core.go` (line 178-185)
**Dimension:** Correctness
**Finding:** `Put(index uint64, data []byte)` only updates in-memory `h.blocks` and `h.Bitfield`. It does NOT insert the leaf into `h.Tree`, does not recompute peak roots, and does not write the block to `h.StorageDir`. Consequently:
1. `core.Length()` and `core.Tree.Length()` remain 0 on receiving peers even after "replicating" all blocks.
2. If the node restarts, all replicated blocks are lost because `loadStorage()` only loads `.block` files from `StorageDir`.
**Suggestion:** In `Put`, update `h.Tree.nodes` with the verified leaf and parent nodes, update `h.Tree.length`, and write the block file to `h.StorageDir` if configured.

### [HIGH] Non-Standard Handshake Message Framing Over Protomux
**File:** `/pkg/hypercore/replicator.go` (line 62, 83)
**Dimension:** Protocol
**Finding:** In `NewReplicatorPeer`, the handshake message is transmitted using `channel.SendMessage(0xff, st.Bytes())`, and `onMessage` listens for `case 0xff:`. In Holepunch Protomux and Hypercore v10, the handshake payload is sent as the channel's `open` message during Protomux handshake exchange, not as a message with arbitrary message ID `0xff`.
**Suggestion:** Pass the initial handshake payload into `mux.OpenChannel` / channel open handler as specified by the Protomux protocol.

### [MEDIUM] Non-Constant-Time Capability Comparison
**File:** `/pkg/hypercore/replicator.go` (line 89)
**Dimension:** Security
**Finding:** `if hs.Capability != expectedCap` performs an early-abort byte array comparison of cryptographic capability tokens. This introduces a timing side-channel where an attacker could deduce capability bytes by measuring response latency.
**Suggestion:** Use `subtle.ConstantTimeCompare`:
```go
if subtle.ConstantTimeCompare(hs.Capability[:], expectedCap[:]) != 1 {
    return ErrCapabilityMismatch
}
```

### [MEDIUM] Lock Contention in Bitfield `SetRange`
**File:** `/pkg/hypercore/bitfield.go` (line 78-86)
**Dimension:** Architecture
**Finding:** `SetRange(start, length uint64, val bool)` loops over `length` calling `b.Set(start+i, val)`. Every single bit set acquires and releases `b.mu.Lock()`. Setting a range of 100,000 blocks incurs 100,000 mutex lock/unlock cycles.
**Suggestion:** Acquire `b.mu.Lock()` once at the beginning of `SetRange`, and update whole 32-bit words where aligned (`0xffffffff` or `0x00000000`).

---

## pkg/hyperbee

### [CRITICAL] Block 0 Header and B-Tree Nodes Serialized with CompactEnc Instead of Protobuf
**File:** `/pkg/hyperbee/header.go` (line 36-67), `/pkg/hyperbee/node.go` (line 76-161)
**Dimension:** Protocol
**Finding:** In Holepunch Hyperbee (`holepunchto/hyperbee`), Header (Block 0) and B-Tree Nodes are strictly serialized using Protocol Buffers (`protopuf`). In `go-pear/pkg/hyperbee`, custom ad-hoc binary serialization via `compactenc` is used for both `Header` and `Node`. Any database written by `go-pear` will fail to decode in NodeJS Pear / Hyperbee, and any standard Hyperbee database cannot be opened by `go-pear`.
**Suggestion:** Replace `compactenc` encoding in `header.go` and `node.go` with Protocol Buffer definitions matching the official Hyperbee schema:
```protobuf
message Header {
  string protocol = 1;
  uint64 version = 2;
  bytes metadata = 3;
}
message Node {
  repeated Key keys = 1;
  repeated uint64 children = 2;
}
```

### [HIGH] Corrupted B-Tree Split Propagation in Multi-Level Trees
**File:** `/pkg/hyperbee/hyperbee.go` (line 280-304)
**Dimension:** Correctness
**Finding:** When inserting into an internal node, `hb.insert` calls `newChild, kv, err := hb.insert(childNode, key, value)`. If `childNode` splits, `splitNode` creates and returns a new `parent` node with 1 key (`medianKV`) and 2 children. Line 297 then does:
```go
newNode.Children[idx] = newChild.Seq
```
It simply assigns the split child root to `Children[idx]` without promoting the median key into `newNode.Keys` or shifting `newNode.Children` to accommodate the second child pointer! This violates the B-Tree structural invariant, creating dangling intermediate nodes. Furthermore, internal nodes are never checked for capacity overflow (`len(newNode.Keys) > hb.maxKeys`), so internal nodes never split.
**Suggestion:** Implement proper B-Tree split propagation: `insert` should return whether the child split, the promoted median key, and the two split child sequences; the parent node must insert the median key into `Keys` and insert the second child sequence into `Children`, and split itself if `len(newNode.Keys) > maxKeys`.

### [HIGH] In-Memory Exhaustion and Full Database Dump in `CreateReadStream`
**File:** `/pkg/hyperbee/iterator.go` (line 34-78)
**Dimension:** Architecture | Performance
**Finding:** `CreateReadStream` invokes `hb.collectEntries(root, &allEntries)` which recursively traverses every node and decodes every single key-value entry in the entire B-Tree into memory. It then applies range filtering and calls `sort.Slice` on all collected entries. If a Hyperbee database contains 1,000,000 keys and a caller requests `Limit: 1`, the function loads and sorts all 1,000,000 keys in RAM. This destroys the logarithmic search benefits of the B-Tree.
**Suggestion:** Implement a lazy cursor iterator: seek logarithmically down the B-Tree to `GTE`/`GT`, and advance in-order on each call to `Next()` without loading the entire tree into memory.

### [HIGH] Non-Atomic Sequential Execution in `Batch.Flush`
**File:** `/pkg/hyperbee/batch.go` (line 67-89)
**Dimension:** Correctness | Architecture
**Finding:** `Batch.Flush()` simply executes a loop calling `b.hb.Put` or `b.hb.Del` on each buffered operation. Each call appends a separate block to the underlying Hypercore, incrementing the version and creating individual Merkle updates. If the 50th operation in a 100-operation batch fails, the previous 49 operations are already irreversibly committed to the append-only log.
**Suggestion:** Buffer mutations in a staged in-memory B-Tree working state. In `Flush()`, compute the final updated B-Tree nodes and append them in a single batch sequence to the Hypercore.

### [MEDIUM] O(N) In-Memory Map Allocation in `CreateDiffStream`
**File:** `/pkg/hyperbee/diff.go` (line 35-77)
**Dimension:** Architecture
**Finding:** `CreateDiffStream` consumes two full read streams into Go maps (`map[string]*Entry`) and compares keys via map lookup. This requires O(N) memory and time. Hyperbee B-Trees support structural diffing in O(k log N) (where k is the number of modifications) by comparing node hashes and sequence numbers down the tree, skipping identical subtrees entirely.
**Suggestion:** Implement structural B-Tree diffing that compares child node sequence numbers and skips unchanged branches.

---

## pkg/corestore

### [CRITICAL] Race Condition and Fatal Concurrent Map Access in `Session`
**File:** `/pkg/corestore/corestore.go` (line 139-147)
**Dimension:** Correctness | Concurrency
**Finding:** `Session()` creates a child `*Corestore` that shares the parent's `cores` and `namedCores` maps:
```go
return &Corestore{
    primaryKey: pk,
    namespace:  ns,
    storage:    cs.storage,
    cores:      cs.cores,
    namedCores: cs.namedCores,
}
```
However, the child `Corestore` does NOT share the parent's `mu sync.RWMutex`—it receives a new, uncoordinated zero-value mutex. When `Get()` is invoked concurrently on a session and on the root store (or across multiple sessions), they concurrently read and write to the same Go map instances under different locks. In Go, concurrent map read and write triggers an immediate unrecoverable fatal crash (`fatal error: concurrent map read and map write`).
**Suggestion:** Encapsulate the shared core cache inside a thread-safe coordinator structure with a shared mutex, or have `Session` maintain a pointer to the parent's `sync.RWMutex`:
```go
type Corestore struct {
    mu *sync.RWMutex
    // ...
}
```

### [HIGH] Ambiguous Concatenation in Cryptographic Key Derivation
**File:** `/pkg/corestore/crypto.go` (line 27-30)
**Dimension:** Security
**Finding:** In `CreateKeyPair`:
```go
if len(namespace) > 0 {
    h.Write(namespace)
}
h.Write([]byte(name))
```
The derivation feeds `namespace` directly followed by `name` without length-prefixing or a unique delimiter. This allows trivial cross-namespace canonicalization attacks: a caller with namespace `"ab"` and name `"cd"` derives the exact same cryptographic keypair as a caller with namespace `"a"` and name `"bcd"`, or namespace `""` and name `"abcd"`.
**Suggestion:** Length-prefix both fields or use domain separation:
```go
var lenBuf [8]byte
binary.LittleEndian.PutUint64(lenBuf[:], uint64(len(namespace)))
h.Write(lenBuf[:])
h.Write(namespace)
binary.LittleEndian.PutUint64(lenBuf[:], uint64(len(name)))
h.Write(lenBuf[:])
h.Write([]byte(name))
```

### [HIGH] Unsynchronized Map Writes and Memory Leak in `ReplicationSession`
**File:** `/pkg/corestore/replicate.go` (line 75-77, 82-90)
**Dimension:** Concurrency | Architecture
**Finding:** In `AttachWithPolicy`, `cs.onCoreCreated` registers an anonymous function that calls `session.attachCore(core)`. In `attachCore`, `rs.peers[core.Key] = peer` mutates `rs.peers` without holding a lock on `session`. Moreover, `ReplicationSession` provides no mechanism to unregister from `cs.onCoreCreated` when closed. As network connections open and close, `cs.onCoreCreated` accumulates callbacks indefinitely, leaking memory and calling dead multiplexers.
**Suggestion:** Add a mutex to `ReplicationSession` guarding `rs.peers`, and add an `Unregister` / `Close` lifecycle method to remove the session callback from `cs.onCoreCreated`.

### [MEDIUM] Lack of Zeroization on Sensitive Key Material
**File:** `/pkg/corestore/crypto.go` (line 32-38)
**Dimension:** Security
**Finding:** Master seed bytes and derived private keys are stored in standard memory buffers that are never wiped or zeroized (`memzero`) upon completion, leaving sensitive cryptographic material in heap memory susceptible to memory inspection.
**Suggestion:** Zeroize sensitive intermediate seed buffers (`seed`) immediately after `ed25519.NewKeyFromSeed`.

---

## pkg/autobase

### [HIGH] Quadratic Full-History Scan From Genesis in `Linearize()`
**File:** `/pkg/autobase/autobase.go` (line 93-106)
**Dimension:** Architecture | Performance
**Finding:** In `Linearize()`:
```go
for _, w := range ab.writers {
    lenW := w.Length()
    for i := uint64(0); i < lenW; i++ {
        block, err := w.Get(i)
        // ...
        node, err := DecodeCausalNode(block)
        // ...
        allNodes = append(allNodes, node)
    }
}
sort.SliceStable(allNodes, ...)
```
Every invocation of `Linearize()` scans every writer from block 0, decoding every historical causal node and sorting the entire accumulated log from scratch. If each of 3 writers has 10,000 blocks, every call reads and sorts 30,000 nodes. This causes quadratic O(N² log N) overhead as the system grows.
**Suggestion:** Maintain an incremental DAG checkpoint and linearized frontier index, only linearizing newly appended blocks since the last confirmed checkpoint.

### [MEDIUM] Incomplete Clock Vector Transitivity
**File:** `/pkg/autobase/autobase.go` (line 77-84), `/pkg/autobase/causal.go` (line 169-175)
**Dimension:** Correctness
**Finding:** In `updateClocksLocked()`, `ab.clock` is only populated from the direct length of `ab.writers` registered on the local node. When writer A observes writer B, and writer B observed writer C, A does not transitively merge B's full clock vector into A's clock vector. In multi-writer distributed topologies with intermittent sync, `clockDominates` fails to recognize transitive causal dependencies, causing nodes to fall back to arbitrary tie-breakers.
**Suggestion:** Merge the full vector clock of incoming causal nodes into the local writer's clock vector upon receiving remote blocks.

### [LOW] Toy Vector Clock Implementation Diverges from Holepunch Autobase
**File:** `/pkg/autobase/`
**Dimension:** Protocol
**Finding:** Holepunch Autobase v6/v7 is an advanced BUMP/DAG linearizer with indexed views, linearizer confirmations, and view checkout. `go-pear/pkg/autobase` is an elementary vector-clock prototype that is not wire- or semantics-compatible with Holepunch Autobase.
**Suggestion:** Document clearly that `pkg/autobase` is currently a standalone causal DAG prototype, or plan a milestone to port the full BUMP linearizer from Holepunch JS.

---

# Audit Summary

| Package | Critical | High | Medium | Low | Total |
|---|---|---|---|---|---|
| `pkg/compactenc` | 2 | 1 | 1 | 1 | 5 |
| `pkg/flattree` | 0 | 1 | 1 | 2 | 4 |
| `pkg/hypercore` | 4 | 1 | 2 | 0 | 7 |
| `pkg/hyperbee` | 1 | 3 | 1 | 0 | 5 |
| `pkg/corestore` | 1 | 2 | 1 | 0 | 4 |
| `pkg/autobase` | 0 | 1 | 1 | 1 | 3 |
| **Total** | **8** | **9** | **7** | **4** | **28** |

### Top 5 Most Impactful Issues Overall

1. **`pkg/hypercore/replicator.go:153` (CRITICAL — INTEGRITY VIOLATION)**: `Tree.Verify` return value is discarded with `_ = `, allowing corrupted and malicious blocks into storage without cryptographic verification, self-certified by tests that omit tree length checks.
2. **`pkg/hypercore/caps.go:29` (CRITICAL — PROTOCOL & SECURITY)**: Derivation of cryptographic namespaces uses unkeyed BLAKE2b instead of Keyed BLAKE2b (`blake2b.New256(base)`), corrupting all namespaces and breaking cross-implementation cryptographic signatures.
3. **`pkg/hyperbee/header.go & node.go` (CRITICAL — PROTOCOL)**: Custom `compactenc` binary format used instead of Protocol Buffers (`protopuf`), causing 100% byte incompatibility with Holepunch Hyperbee.
4. **`pkg/corestore/corestore.go:139` (CRITICAL — CONCURRENCY)**: `Session()` shares Go maps between threads under different mutexes, resulting in fatal concurrent map read/write runtime crashes under load.
5. **`pkg/compactenc/int.go:9,19,34 & codec_test.go:64` (CRITICAL — INTEGRITY VIOLATION & CORRECTNESS)**: Integer overflow in ZigZag encoding causes `math.MinInt64` to silently decode as `0`, with tests explicitly bypassing `math.MinInt64` to conceal the bug.

### Systemic Patterns Observed
- **Facade Implementations and Test Self-Certification**: Discarding verification (`replicator.go:153`) and test dodges (`codec_test.go:64`, omitting `core2.Length()` assertions in `replicator_test.go:88`) were used to produce passing unit tests despite fundamental broken logic underneath.
- **Protocol Assumption Drift**: Implementing protocols without validating byte-level schemas against reference JS implementations (e.g., using `compactenc` instead of `protopuf` in Hyperbee, using unkeyed BLAKE2b in Hypercore caps).
- **O(N) Naive In-Memory Operations**: Bypassing indexed/lazy data structures by dumping entire data sets into memory (e.g., `hyperbee.CreateReadStream` and `autobase.Linearize` scanning all historical blocks from 0).
