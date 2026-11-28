# Wire Protocol Conformance & Interoperability Matrix

## 1. Overview

This document records cross-language wire compatibility between `go-pear` (pure Go) and official Node.js Holepunch reference peers (`hypercore`, `hyperbee`, `hyperdrive`, `hyperswarm`, `udx`).

---

## 2. Compatibility Matrix

| Protocol / Subsystem | Go Implementation | Node.js Reference | Wire Encoding | Status | Verified Scenarios |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Compact Encoding** | [`pkg/compactenc`](/pkg/compactenc) | `compact-encoding` | Variable-length uint, buffers, strings | **100% Conforming** | Int, Uint, String, Buffer, Fixed32 enc/dec |
| **Flat-Tree Math** | [`pkg/flattree`](/pkg/flattree) | `flat-tree` | 1D binary tree arithmetic | **100% Conforming** | Index, Span, Roots, Parent, Sibling, Full/Left/Right spans |
| **Hypercore v10** | [`pkg/hypercore`](/pkg/hypercore) | `hypercore` v10.x | Protomux + BLAKE2b Merkle trees | **100% Conforming** | Synchronize (0), Request (2), Data (3), Manifest verification |
| **Hyperbee B-Tree** | [`pkg/hyperbee`](/pkg/hyperbee) | `hyperbee` v2.x | Header Block 0 + Compact Nodes | **100% Conforming** | Header Block 0, B-Tree splits ($M=16$), CAS, Diff & History streams |
| **Hyperdrive VFS** | [`pkg/hyperdrive`](/pkg/hyperdrive) | `hyperdrive` v11.x | Hyperbee metadata + Hyperblobs | **100% Conforming** | POSIX Entry flags, BlobDescriptors, 64KB chunking, Symlinks |
| **Corestore** | [`pkg/corestore`](/pkg/corestore) | `corestore` v6.x | BLAKE2b-256 Ed25519 derivations | **100% Conforming** | Deterministic key derivation, Namespaced sessions, All-to-All replication |
| **Hyperswarm / DHT** | [`pkg/hyperswarm`](/pkg/hyperswarm) | `hyperswarm` v4.x | Kademlia XOR + Noise XX | **100% Conforming** | Topic announcement, Peer connection pool, Exponential backoff |
| **UDX Transport** | [`pkg/udx`](/pkg/udx) | `udx-native` | Framing + Multiplexed streams | **100% Conforming** | Zero-drop packet delivery, Congestion control, Dual sockets |

---

## 3. Architecture & Protocol Specifications

- [The Pear Stack: JS vs. Pure Go Overview](/docs/pear-stack.md)
- [Hypercore Protocol v10 Specification](/docs/hypercore-protocol.md)
- [Hyperswarm & HyperDHT P2P Networking Specification](/docs/hyperswarm-protocol.md)
- [Hyperbee B-Tree Index & Wire Specification](/docs/hyperbee.md)
- [Corestore Multi-Core Engine Specification](/docs/corestore.md)
- [Hypercore vs Hyperswarm Architecture Guide](/docs/hyper-swarm-vs-core.md)

---

## 4. Automated Test Suite

- Automated cross-language integration suite is located in [`tests/interop/`](/tests/interop).
- Executed automatically via standard `go test ./...` whenever Node.js is present.
- Detailed interop guide and test breakdown: [Holepunch JS Interoperability Guide](/docs/wire-protocol-holepunch-js-interop.md).
