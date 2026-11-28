# Specification: Hypercore v10 Protocol Interoperability & Wire Engine

## 1. Overview
The goal of this track is to achieve full cryptographic compatibility and wire protocol interoperability between `go-pear` and the official Holepunch Hypercore v10 reference implementation ([holepunchto/hypercore/tree/main/lib](https://github.com/holepunchto/hypercore/tree/main/lib)).

Currently, `go-pear` implements a standalone append-only Merkle tree, flat-tree arithmetic, and Protomux channel multiplexing. However, critical cryptographic mismatches and protocol gaps prevent it from communicating with or validating data produced by Hypercore v10 peers.

---

## 2. Gap Analysis & Deviations Against Reference JS

### 2.1 Cryptographic Primitives & Hashing
| Primitive | Reference JS (`hypercore-crypto` & `lib/caps.js`) | Current `go-pear` Implementation | Deviation / Impact |
| :--- | :--- | :--- | :--- |
| **Leaf Hash** | `BLAKE2b(0x00 \|\| uint64_le(len(data)) \|\| data)` | `BLAKE2b(0x00 \|\| data)` | **Critical Mismatch:** Reference JS encodes 8-byte LE byteLength before block bytes. Hashes do not match. |
| **Parent Hash** | `BLAKE2b(0x01 \|\| uint64_le(left.size + right.size) \|\| left.hash \|\| right.hash)` | `BLAKE2b(0x01 \|\| compact_uint(size) \|\| left.hash \|\| right.hash)` | **Critical Mismatch:** Reference JS uses fixed 8-byte LE `uint64`, not variable compact-encoding `uint`. Hashes do not match. |
| **Tree Root Hash** | `BLAKE2b(0x02 \|\| [root.hash \|\| uint64_le(root.index) \|\| uint64_le(root.size)...])` | Not implemented | Tree peak roots cannot be hashed into signable state. |
| **Discovery Key** | `BLAKE2b-256(key="hypercore", input=publicKey)` | Not implemented | Protomux channel IDs and swarm topic discovery keys cannot be derived. |
| **Capabilities & Namespaces** | `caps.replicate(isInitiator, key, handshakeHash)`, `caps.treeSignable(...)`, `crypto.namespace(...)` | Not implemented | Cannot verify peer channel capabilities or sign tree roots. |

### 2.2 Compact Encoding Extensions (`pkg/compactenc`)
- **Missing Codecs:**
  - `Uint64` / `FixedUint64LE` (fixed 8 bytes Little-Endian for crypto hashes and headers).
  - `Uint32Array` (used in `wire.bitfield`).
  - `Fixed32Array` (used in `manifest.linked`).
  - `OptionalBuffer` (used in `dataUpgrade.signature`).
  - Codec arrays / slices for dynamic message structures.

### 2.3 Manifest & Multisig Subsystem (`lib/messages.js`, `lib/verifier.js`)
- Hypercore v10 introduces the **Manifest** format:
  - Manifest v0 and v1 schemas with `hash`, `allowPatch`, `quorum`, `signers` (`signature`, `namespace`, `publicKey`), `prologue` (`hash`, `length`), `linked`, and `userData`.
  - Multi-signature verification rules: validating signer quorums, verifying Ed25519 signatures against `treeSignable` buffers, and patch handling.
- `go-pear` currently lacks Manifest structures, codecs, and verifiers.

### 2.4 Wire Protocol Messages (`lib/messages.js` `exports.wire`)
Replication over Protomux requires 10 message types encoded using `compact-encoding`:
1. `wire.handshake`: `{ seeks: bool, capability: [32]byte }`
2. `wire.sync` (Type 0): `{ fork, length, remoteLength, canUpgrade, uploading, downloading, hasManifest, allowPush }`
3. `wire.request` (Type 1): `{ id, fork, block: {index, nodes}, hash: {index, nodes}, seek: {bytes, padding}, upgrade: {start, length}, manifest: bool, priority: uint }`
4. `wire.cancel` (Type 2): `{ request: uint }`
5. `wire.data` (Type 3): `{ request, fork, block: {index, value, nodes}, hash: {index, nodes}, seek: {bytes, nodes}, upgrade: {start, length, nodes, additionalNodes, signature}, manifest }`
6. `wire.noData` (Type 4): `{ request, reason }`
7. `wire.want` (Type 5): `{ start, length, any: bool }`
8. `wire.unwant` (Type 6): `{ start, length, any: bool }`
9. `wire.bitfield` (Type 7): `{ start, bitfield: []uint32 }`
10. `wire.range` (Type 8): `{ drop: bool, start, length }`
11. `wire.extension` (Type 9): `{ name, message }`

### 2.5 Replication Engine & State Machine (`lib/replicator.js`)
- Protomux channel management:
  - Protocol name: `"hypercore/alpha"` (alias `"hypercore"`).
  - Channel ID: `DiscoveryKey` (32 bytes).
  - Open handshake exchange with `caps.replicate(...)` validation.
- Peer state machine:
  - Bitfield exchange and remote bitfield tracking.
  - Active request tracking, timeouts, inflight queue.
  - Tree upgrade requests and responses.
  - Block data transfers with Merkle proof node verification.

---

## 3. Architecture & Functional Requirements

```
┌────────────────────────────────────────────────────────┐
│                   CLI / Pear Runtime                   │
└───────────────────────────┬────────────────────────────┘
                            │
┌───────────────────────────▼────────────────────────────┐
│              Hypercore Protocol Subsystem              │
│  ┌──────────────────────────────────────────────────┐  │
│  │ Replicator & Session State Machine               │  │
│  │ (Peer sessions, want/unwant, inflight, download) │  │
│  ├──────────────────────────────────────────────────┤  │
│  │ Wire Protocol Codecs (Messages 0-9 & Handshake)  │  │
│  ├──────────────────────────────────────────────────┤  │
│  │ Manifest & Verifier Engine (v0/v1, Multisig)     │  │
│  ├──────────────────────────────────────────────────┤  │
│  │ Core Merkle Engine & Bitfield Storage            │  │
│  │ (Correct BLAKE2b LE-length, TreeHash, Bitfields) │  │
│  └──────────────────────────────────────────────────┘  │
└───────────────────────────┬────────────────────────────┘
                            │
┌───────────────────────────▼────────────────────────────┐
│      Transport (Protomux Multiplexer & SecretStream)   │
└────────────────────────────────────────────────────────┘
```

### 3.1 Corrected Cryptographic Module (`pkg/hypercore/crypto.go` & `pkg/hypercore/caps.go`)
- `LeafHash(data []byte) [32]byte` -> `BLAKE2b(0x00 || uint64_le(len(data)) || data)`
- `ParentHash(size uint64, leftHash, rightHash [32]byte) [32]byte` -> `BLAKE2b(0x01 || uint64_le(size) || leftHash || rightHash)`
- `TreeHash(roots []*Node) [32]byte` -> `BLAKE2b(0x02 || (for each root: root.Hash || uint64_le(root.Index) || uint64_le(root.Size)))`
- `DiscoveryKey(key [32]byte) [32]byte` -> `BLAKE2b-256(key="hypercore", input=key)`
- `Namespace(name string, count int) [][32]byte`
- `ReplicateCapability(isInitiator bool, key [32]byte, handshakeHash [32]byte) [32]byte`
- `TreeSignable(manifestHash, treeHash [32]byte, length, fork uint64) []byte` (112 bytes)

### 3.2 Compact Encoding Additions (`pkg/compactenc`)
- Add `EncodeFixedUint64LE`, `DecodeFixedUint64LE`, `EncodeUint32Array`, `DecodeUint32Array`, `EncodeFixed32Array`, `DecodeFixed32Array`.

### 3.3 Wire Protocol Codecs (`pkg/hypercore/wire`)
- Implement strict binary round-trip encoders and decoders for all wire protocol messages (`Handshake`, `Sync`, `Request`, `Cancel`, `Data`, `NoData`, `Want`, `Unwant`, `Bitfield`, `Range`, `Extension`).

### 3.4 Manifest Engine (`pkg/hypercore/manifest`)
- `Manifest` struct with support for v0 and v1.
- Ed25519 signer verification and quorum checking against `TreeSignable`.

### 3.5 Replicator Engine (`pkg/hypercore/replicator`)
- Channel attachment on Protomux for `"hypercore/alpha"`.
- Bidirectional handshake validation.
- Message router and handler dispatch for sync, request, data, bitfield, and range.
- Sparse block fetching and serving.

---

## 4. Non-Functional Requirements & Constraints
1. **Zero CGO:** Statically compilable across Linux, macOS, and Windows.
2. **Deterministic Interoperability:** Byte-for-byte serialization compatibility with `holepunchto/hypercore` v10 and `holepunchto/compact-encoding`.
3. **High Test Coverage:** Minimum 90% statement coverage for cryptographic routines, wire message serialization, and replication protocols with cross-language test vectors.
