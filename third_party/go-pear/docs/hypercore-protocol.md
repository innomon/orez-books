# Hypercore Protocol v10 Specification & Architecture

This document provides a comprehensive technical overview of the **Hypercore Protocol (v10)**, its architectural design, cryptographic specifications, wire protocol messages, and the exact functionality mapping between the reference JavaScript implementation ([holepunchto/hypercore](https://github.com/holepunchto/hypercore)) and this pure Go implementation ([go-pear](/pkg/hypercore/)).

---

## 1. What is Hypercore and Why is it Needed?

### 1.1 Overview
**Hypercore** is a secure, distributed, append-only log designed for peer-to-peer data replication. Every Hypercore log is identified by a 32-byte public key and is cryptographically verified using Merkle trees and BLAKE2b-256 hashes.

Hypercore serves as the fundamental storage and transport primitive for the entire Holepunch peer-to-peer ecosystem, powering:
- **Hyperdrive:** Distributed POSIX-like virtual file system with metadata and content cores.
- **Hyperbee:** Distributed B-Tree indexing engine for key-value databases.
- **Autobase:** Multi-writer conflict-free distributed data structures (CRDTs).
- **Pear Runtime:** Decentralized application distribution and live synchronization runtime.

### 1.2 Why Hypercore is Needed
1. **Decentralized Data Distribution:** Replicates large datasets directly between peers over encrypted transports without requiring centralized hosting, CDN infrastructure, or central authority.
2. **Cryptographic Verifiability & Tamper Resistance:** Data is append-only; historical blocks cannot be modified or reordered without invalidating the Merkle tree root and Ed25519 signatures.
3. **Sparse Replication on Demand:** Peers do not need to download entire datasets. They can sparsely fetch specific single blocks or ranges while cryptographically verifying their authenticity using compact Merkle inclusion proofs.
4. **Real-time Live Synchronization:** Connected peers are notified of log appends and updates immediately through efficient bitfield and range announcements.

---

## 2. Core Features

- **Append-Only Merkle Tree:** Binary Merkle tree structured using flat-tree 1D coordinate indexing.
- **BLAKE2b-256 Hashing:** Domain-separated cryptographic hashes preventing second-preimage attacks.
- **Compact Encoding:** Variable-width binary serialization for minimal wire overhead.
- **Manifest-Based Multi-Signatures:** Granular authorization schema supporting signer quorums, prologue anchoring, and key rotation.
- **Protomux Channel Multiplexing:** Multiple Hypercores replicated simultaneously over a single encrypted Noise stream (`/pkg/secretstream/`).
- **Paged Bitfield Tracking:** 3328-byte page allocation tracking local and remote block availability with contiguous length calculations.
- **Zero CGO Pure Go:** 100% CGO-free, statically linkable, and fully interoperable with Holepunch JS.

---

## 3. Protocol v10 Architecture & Specifications

### 3.1 Protocol Layering

```
┌─────────────────────────────────────────────────────────────┐
│                      Application Layer                      │
│            (Pear CLI, Hyperdrive, GnoVM Runtime)            │
├─────────────────────────────────────────────────────────────┤
│                 Hypercore Core & Replicator                 │
│         (/pkg/hypercore/core.go, replicator.go)             │
├─────────────────────────────────────────────────────────────┤
│         Manifest & Multisig      │     Bitfield Engine      │
│     (/pkg/hypercore/manifest.go) │ (/pkg/hypercore/bitfield)│
├─────────────────────────────────────────────────────────────┤
│                Wire Protocol Codecs (0-9)                   │
│                (/pkg/hypercore/wire.go)                     │
├─────────────────────────────────────────────────────────────┤
│                 Protomux Channel ("hypercore/alpha")        │
│                 (/pkg/protomux/mux.go)                      │
├─────────────────────────────────────────────────────────────┤
│           Encrypted Transport (SecretStream / Noise XX)     │
│           (/pkg/secretstream/noise.go)                      │
└─────────────────────────────────────────────────────────────┘
```

---

### 3.2 Cryptographic Specification

Hypercore v10 uses BLAKE2b-256 with 1-byte domain separation prefixes and fixed 8-byte Little-Endian integer encoding.

#### 1. Leaf Hash
Calculates the hash of a raw data block:
$$\text{LeafHash}(\text{data}) = \text{BLAKE2b-256}(0\text{x}00 \mathbin{\Vert} \text{uint64\_le}(\text{len}(\text{data})) \mathbin{\Vert} \text{data})$$

#### 2. Parent Hash
Calculates the parent Merkle node hash combining two sibling nodes:
$$\text{ParentHash}(\text{size}, \text{left}, \text{right}) = \text{BLAKE2b-256}(0\text{x}01 \mathbin{\Vert} \text{uint64\_le}(\text{size}) \mathbin{\Vert} \text{left.hash} \mathbin{\Vert} \text{right.hash})$$

#### 3. Peak Roots Hash (`TreeHash`)
Calculates the combined hash over all peak Merkle tree roots:
$$\text{TreeHash}(\text{roots}) = \text{BLAKE2b-256}\left(0\text{x}02 \mathbin{\Vert} \bigoplus_{r \in \text{roots}} [r.\text{hash} \mathbin{\Vert} \text{uint64\_le}(r.\text{index}) \mathbin{\Vert} \text{uint64\_le}(r.\text{size})]\right)$$

#### 4. Discovery Key Derivation
Derives the 32-byte public discovery key from the log public key using a keyed BLAKE2b hash:
$$\text{DiscoveryKey}(\text{publicKey}) = \text{BLAKE2b-256}(\text{key}=\texttt{"hypercore"}, \text{input}=\text{publicKey})$$

#### 5. Namespace Derivation
Namespaces derive 32-byte domain tags:
$$\text{ns}_{\text{base}} = \text{BLAKE2b-256}(\text{name}), \quad \text{Namespace}(i) = \text{BLAKE2b-256}(\text{ns}_{\text{base}} \mathbin{\Vert} \text{byte}(i))$$
The 6 standard namespaces for `"hypercore"` are:
- `TreeNS` ($i=0$): Tree root signing domain.
- `ReplicateInitiatorNS` ($i=1$): Initiator replication capability domain.
- `ReplicateResponderNS` ($i=2$): Responder replication capability domain.
- `ManifestNS` ($i=3$): Manifest hash domain.
- `DefaultNamespace` ($i=4$): Default signer namespace.
- `DefaultEncryptionNS` ($i=5$): Stream encryption namespace.

#### 6. Replication Capability
$$\text{Capability}(\text{isInitiator}, \text{coreKey}, \text{handshakeHash}) = \text{BLAKE2b-256}(\text{key}=\text{handshakeHash}, \text{input}=[\text{NS} \mathbin{\Vert} \text{coreKey}])$$

#### 7. TreeSignable Buffer
The 112-byte canonical buffer signed by log owners/signers:
$$\text{TreeSignable} = \text{TreeNS}(32\text{B}) \mathbin{\Vert} \text{ManifestHash}(32\text{B}) \mathbin{\Vert} \text{TreeHash}(32\text{B}) \mathbin{\Vert} \text{uint64\_le}(\text{length})(8\text{B}) \mathbin{\Vert} \text{uint64\_le}(\text{fork})(8\text{B})$$

---

### 3.3 Manifest & Multi-Signature Subsystem

In Hypercore v10, authorization is defined by the **Manifest** structure (`/pkg/hypercore/manifest.go`).

```go
type Manifest struct {
    Version    uint64       // 0 or 1
    Hash       string       // "blake2b" (encoded as uint 0)
    AllowPatch bool         // Allows quorum/signer modification
    Quorum     uint64       // Required number of valid signatures
    Signers    []Signer     // Authorized signing keys
    Prologue   *Prologue    // Upstream parent state pointer
    Linked     [][32]byte   // Linked core roots
    UserData   []byte       // Arbitrary application metadata
}

type Signer struct {
    Signature string   // "ed25519" (encoded as uint 0)
    Namespace [32]byte // Domain separator namespace
    PublicKey [32]byte // 32-byte Ed25519 public key
}
```

- **Manifest Hash:** $\text{BLAKE2b-256}(\text{ManifestNS} \mathbin{\Vert} \text{compact\_encode}(\text{manifest}))$.
- **Quorum Verification:** When receiving tree updates, proofs must provide at least `Quorum` valid Ed25519 signatures matching public keys in the `Signers` list.

---

### 3.4 Wire Protocol Messages

Hypercore replicates over **Protomux** on protocol `"hypercore/alpha"` (alias `"hypercore"`). Channel IDs correspond to the log’s 32-byte `DiscoveryKey`.

| Message | Type ID | Structure | Purpose |
| :--- | :---: | :--- | :--- |
| **Handshake** | `0xff` | `{ seeks: bool, capability: [32]byte }` | Initial channel capability and feature exchange. |
| **Sync** | `0` | `{ fork, length, remoteLength, canUpgrade, uploading, downloading, hasManifest, allowPush }` | Synchronizes current fork, tree length, and operational modes. |
| **Request** | `1` | `{ id, fork, block: {index, nodes}, hash, seek, upgrade: {start, length}, manifest, priority }` | Requests specific blocks, Merkle proofs, seeks, or tree upgrades. |
| **Cancel** | `2` | `{ request: uint }` | Cancels an inflight block request. |
| **Data** | `3` | `{ request, fork, block: {index, value, nodes}, hash, seek, upgrade: {start, length, nodes, additionalNodes, signature}, manifest }` | Transmits block payload data and Merkle verification nodes. |
| **NoData** | `4` | `{ request, reason }` | Informs peer that requested data is unavailable. |
| **Want** | `5` | `{ start, length, any: bool }` | Requests an entire range of blocks from a peer. |
| **Unwant** | `6` | `{ start, length, any: bool }` | Cancels a previously wanted range. |
| **Bitfield** | `7` | `{ start, bitfield: []uint32 }` | Advertises local bitfield words of available blocks. |
| **Range** | `8` | `{ drop: bool, start, length }` | Announces contiguous blocks added or dropped. |
| **Extension** | `9` | `{ name: string, message: []byte }` | Carries arbitrary application extension payloads. |

---

### 3.5 Bitfield Paging & Sparse Replication

- **Bitfield Pages:** Bitfields are partitioned into pages of **3328 bytes** (832 32-bit `uint32` words, totaling 26,624 blocks per page).
- **Contiguous Length:** The `ContiguousLength()` algorithm scans 32-bit words (`0xffffffff`) to rapidly find the continuous range of verified blocks starting from index 0.
- **Remote Bitfield Tracking:** The `RemoteBitfield` tracker ingests incoming `Bitfield` (Type 7) and `Range` (Type 8) messages to know which peer possesses which blocks before issuing `Request` (Type 1) messages.

---

### 3.6 Replication Lifecycle

```mermaid
sequenceDiagram
    autonumber
    participant PeerA as Peer A (Initiator)
    participant PeerB as Peer B (Responder)

    Note over PeerA,PeerB: Protomux Channel Opened ("hypercore/alpha", ID = DiscoveryKey)
    
    PeerA->>PeerB: Handshake { seeks: true, capability: Cap(Initiator) }
    PeerB->>PeerA: Handshake { seeks: true, capability: Cap(Responder) }

    PeerA->>PeerB: Sync (Type 0) { Fork: 0, Length: 10, Uploading: true }
    PeerB->>PeerA: Sync (Type 0) { Fork: 0, Length: 0, Downloading: true }

    PeerA->>PeerB: Range (Type 8) { Start: 0, Length: 10, Drop: false }

    PeerB->>PeerA: Request (Type 1) { ID: 1, Block: { Index: 0 } }
    PeerA->>PeerB: Data (Type 3) { Request: 1, Block: { Index: 0, Value: bytes, Nodes: proof } }

    Note over PeerB: Verify Merkle Proof against Tree Peak Roots -> Save to Core
```

---

## 4. Go (`go-pear`) vs. JavaScript Reference Mapping

Below is the complete architectural mapping between Holepunch JavaScript reference packages and the pure Go implementations in `go-pear`.

| Feature / Subsystem | Reference JS Implementation | `go-pear` Implementation | Description |
| :--- | :--- | :--- | :--- |
| **Merkle Tree Indexing** | [`flat-tree`](https://github.com/holepunchto/flat-tree) | [`/pkg/flattree/flattree.go`](/pkg/flattree/flattree.go) | 1D binary tree coordinate equations (`Depth`, `Parent`, `Sibling`, `Children`, `FullRoots`). |
| **Tree Traversal** | `flat-tree/iterator.js` | [`/pkg/flattree/iterator.go`](/pkg/flattree/iterator.go) | Stateful tree iterator for tree navigation. |
| **Binary Serialization** | [`compact-encoding`](https://github.com/holepunchto/compact-encoding) | [`/pkg/compactenc/`](/pkg/compactenc/) | Compact uint, uint64-le, buffers, strings, fixed32/64, uint32array, optionalBuffer codecs. |
| **Cryptographic Hashing** | [`hypercore-crypto`](https://github.com/holepunchto/hypercore-crypto) | [`/pkg/hypercore/hash.go`](/pkg/hypercore/hash.go) | `LeafHash`, `ParentHash`, `TreeHash`, `DiscoveryKey` with BLAKE2b-256. |
| **Capabilities & Domains** | `hypercore/lib/caps.js` | [`/pkg/hypercore/caps.go`](/pkg/hypercore/caps.go) | `Namespace`, `ReplicateCapability`, `TreeSignable` buffer construction. |
| **Manifest & Multisig** | `hypercore/lib/messages.js` + `verifier.js` | [`/pkg/hypercore/manifest.go`](/pkg/hypercore/manifest.go) | Manifest v0/v1 serialization, `Signer` structures, and Ed25519 quorum verification. |
| **Wire Protocol Codecs** | `hypercore/lib/messages.js` (`wire.*`) | [`/pkg/hypercore/wire.go`](/pkg/hypercore/wire.go) | Binary encoders & decoders for wire messages 0–9 and channel handshake. |
| **Bitfield Management** | `hypercore/lib/bitfield.js` | [`/pkg/hypercore/bitfield.go`](/pkg/hypercore/bitfield.go) | Paged 3328-byte bitfields, `ContiguousLength`, and `RemoteBitfield` tracking. |
| **Replication State Machine** | `hypercore/lib/replicator.js` | [`/pkg/hypercore/replicator.go`](/pkg/hypercore/replicator.go) | Protomux channel binding, message dispatching, block request queue, and serving. |
| **Core Log Instance** | `hypercore/index.js` + `core.js` | [`/pkg/hypercore/core.go`](/pkg/hypercore/core.go) | High-level `Hypercore` struct with `Append`, `Get`, `Put`, and `AttachReplicator`. |
| **Stream Multiplexing** | [`protomux`](https://github.com/holepunchto/protomux) | [`/pkg/protomux/`](/pkg/protomux/) | Handcrafted multi-channel protocol multiplexer. |
| **Encrypted Transport** | `hypercore-protocol/secretstream` | [`/pkg/secretstream/`](/pkg/secretstream/) | Noise XX 25519 ChaCha20-Poly1305 encrypted session transport. |
| **Virtual File System** | [`hyperdrive`](https://github.com/holepunchto/hyperdrive) | [`/pkg/hyperdrive/`](/pkg/hyperdrive/) | Dual-core virtual file system (Metadata B-Tree + Content blobs). |

---

## 5. Verification & Testing

All cryptographic and wire protocol implementations in `go-pear` are validated using automated unit and integration tests:

```bash
# Run all hypercore and compact encoding tests
go test -v ./pkg/hypercore/... ./pkg/compactenc/...

# Run end-to-end peer replication test
go test -v -run TestReplicationEndToEnd ./pkg/hypercore/

# Verify zero CGO static compilation
CGO_ENABLED=0 go build -o bin/pear ./cmd/pear
```
