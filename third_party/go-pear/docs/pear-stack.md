# The Pear Stack: JavaScript (Holepunch) vs. Pure Go (`go-pear`) Architecture

This document presents a comprehensive feature and architectural comparison between the original Node.js/Bare JavaScript **Pear Stack** developed by [Holepunch](https://github.com/holepunchto) and the pure Go implementation in [go-pear](/).

---

## 1. Stack Implementation & Mapping Overview

| Category | Holepunch JavaScript Reference | `go-pear` (Pure Go) | Status | Architecture & Wire Protocol Spec |
| :--- | :--- | :--- | :--- | :--- |
| **CLI Application** | [`holepunchto/pear`](https://github.com/holepunchto/pear) | [`pkg/cli/`](/pkg/cli/) | **Implemented** | [`go-pear-spec.md`](/go-pear-spec.md) |
| **TUI Runtime** | [`hello-pear-qvac-tui`](https://github.com/holepunchto/hello-pear-qvac-tui) | [`pkg/tui/`](/pkg/tui/) + [`pkg/runtime/gno/`](/pkg/runtime/gno/) | **Implemented** | [TUI Engine & GnoVM Bridge](/docs/pear-stack.md#21-cli-applications--runtime) |
| **Observability** | [`holepunchto/hypertracker`](https://github.com/holepunchto/hypertracker) | [`pkg/hypertracker/`](/pkg/hypertracker/) | **Implemented** | [Swarm & Core Telemetry](/docs/pear-stack.md#21-cli-applications--runtime) |
| **P2P Swarm** | [`holepunchto/hyperswarm`](https://github.com/holepunchto/hyperswarm) | [`pkg/hyperswarm/`](/pkg/hyperswarm/) | **Implemented** | [`docs/hyperswarm-protocol.md`](/docs/hyperswarm-protocol.md) |
| **Distributed DHT** | [`holepunchto/hyperdht`](https://github.com/holepunchto/hyperdht) | [`pkg/hyperdht/`](/pkg/hyperdht/) | **Implemented** | [`docs/hyperswarm-protocol.md`](/docs/hyperswarm-protocol.md) |
| **P2P Tunnel** | [`holepunchto/hyperbeam`](https://github.com/holepunchto/hyperbeam) | [`pkg/hyperbeam/`](/pkg/hyperbeam/) | **Implemented** | [Ephemeral P2P Tunnel](/docs/pear-stack.md#22-networking--p2p-protocols) |
| **Append-Only Log** | [`holepunchto/hypercore`](https://github.com/holepunchto/hypercore) | [`pkg/hypercore/`](/pkg/hypercore/) | **Implemented** | [`docs/hypercore-protocol.md`](/docs/hypercore-protocol.md) |
| **Multi-Core Mgr** | [`holepunchto/corestore`](https://github.com/holepunchto/corestore) | [`pkg/corestore/`](/pkg/corestore/) | **Implemented** | [`docs/corestore.md`](/docs/corestore.md) |
| **B-Tree Database** | [`holepunchto/hyperbee`](https://github.com/holepunchto/hyperbee) | [`pkg/hyperbee/`](/pkg/hyperbee/) | **Implemented** | [`docs/hyperbee.md`](/docs/hyperbee.md) |
| **Distributed VFS** | [`holepunchto/hyperdrive`](https://github.com/holepunchto/hyperdrive) | [`pkg/hyperdrive/`](/pkg/hyperdrive/) | **Implemented** | [`docs/hypercore-protocol.md`](/docs/hypercore-protocol.md) |
| **Local Filesystem**| [`holepunchto/localdrive`](https://github.com/holepunchto/localdrive) | [`pkg/localdrive/`](/pkg/localdrive/) | **Implemented** | [POSIX Drive Abstraction](/docs/pear-stack.md#24-file-management--mirroring) |
| **Drive Mirroring** | [`holepunchto/mirror-drive`](https://github.com/holepunchto/mirror-drive) | [`pkg/mirrordrive/`](/pkg/mirrordrive/) | **Implemented** | [Differential Drive Sync](/docs/pear-stack.md#24-file-management--mirroring) |
| **CRDT Consensus** | [`holepunchto/autobase`](https://github.com/holepunchto/autobase) | [`pkg/autobase/`](/pkg/autobase/) | **Implemented** | [Causal Linearization Log](/docs/pear-stack.md#25-collaboration--deterministic-state-machine) |
| **Binary Codecs** | [`holepunchto/compact-encoding`](https://github.com/holepunchto/compact-encoding) | [`pkg/compactenc/`](/pkg/compactenc/) | **Implemented** | [`pkg/compactenc/`](/pkg/compactenc/) |
| **UDP Transport** | [`holepunchto/udx-native`](https://github.com/holepunchto/udx-native) | [`pkg/udx/`](/pkg/udx/) | **Implemented** | [Reliable UDP Multiplexer](/docs/hyperswarm-protocol.md) |

---

## 2. Deep-Dive Subsystem Feature Analysis

### 2.1 CLI Applications & Runtime
1. **Pear CLI (`pkg/cli`)**:
   - **JavaScript:** `pear` uses Bare JS runtime with dynamic IPC sockets (`/run/user/.../pear.sock`).
   - **Go Pear:** A single, statically compiled executable (`CGO_ENABLED=0`) with a handcrafted command dispatcher (zero external CLI dependencies like Cobra/Pflag). Subcommands: `stage`, `info`, `release`, `seed`, `run`, `contract`, `mirror`, `beam`, `track`.
2. **TUI Application Runtime (`pkg/tui` & `pkg/runtime/gno`)**:
   - **JavaScript:** `hello-pear-qvac-tui` runs under Bare JS using the `qvac` terminal library.
   - **Go Pear:** Replaces the entire JavaScript runtime with **GnoVM**, enabling terminal applications to execute deterministic Gno contracts/scripts with pure Go VT100/ANSI rendering, raw keyboard/mouse events, and reactive state bindings (`pkg/tui`, `gno.land/p/pear/tui`).
3. **Observability & Health (`pkg/hypertracker`)**:
   - **JavaScript:** `hypertracker` monitors active swarms and Hypercores.
   - **Go Pear:** Pure Go atomic sliding-window counters tracking bytes transferred, peer latencies, Bitfield sparse coverage, and holepunch success rates (`pkg/hypertracker`).

---

### 2.2 Networking & P2P Protocols
1. **HyperSwarm & HyperDHT (`pkg/hyperswarm`, `pkg/hyperdht`, `pkg/udx`)**:
   - 100% interoperable Kademlia XOR routing table, dual IPv4/IPv6 UDP sockets, STUN candidate probing, and UDX reliable packet transport.
   - Wire specification details: [`docs/hyperswarm-protocol.md`](/docs/hyperswarm-protocol.md) and [`docs/hyper-swarm-vs-core.md`](/docs/hyper-swarm-vs-core.md).
2. **HyperBeam (`pkg/hyperbeam`)**:
   - End-to-end encrypted ephemeral 1-to-1 duplex pipe over HyperDHT using memorable BIP39/EFF wordlist passphrases (`/conductor/tracks/hyperbeam_p2p_streaming_tunnel/`).

---

### 2.3 Core Data Structures & Storage
1. **Hypercore v10 (`pkg/hypercore`)**:
   - BLAKE2b Merkle tree validation, 1D flat-tree arithmetic, 3328-byte paged bitfields, manifest multi-signatures, and Protomux wire messages (0–9).
   - Wire specification details: [`docs/hypercore-protocol.md`](/docs/hypercore-protocol.md).
2. **Corestore (`pkg/corestore`)**:
   - Deterministic Ed25519 key derivation from master 32-byte `primaryKey`, session namespace scoping, transparent on-disk persistence, and all-to-all Protomux replication.
   - Architecture details: [`docs/corestore.md`](/docs/corestore.md).
3. **Hyperbee (`pkg/hyperbee`)**:
   - Sorted append-only B-Tree index ($M=16$), Header Block 0 layout, Compare-and-Swap (CAS), atomic batch transactions, range iterators, and diff/history streams.
   - Architecture details: [`docs/hyperbee.md`](/docs/hyperbee.md).

---

### 2.4 File Management & Mirroring
1. **Hyperdrive (`pkg/hyperdrive`)**:
   - POSIX virtual file system over dual cores (metadata Hyperbee + content Hyperblobs).
2. **LocalDrive & MirrorDrive (`pkg/localdrive`, `pkg/mirrordrive`)**:
   - Local filesystem adapter implementing the universal Drive interface and differential sync engine for bidirectional/unidirectional dataset mirroring (`/conductor/tracks/localdrive_and_mirror_drive_engine/`).

---

### 2.5 Collaboration & Deterministic State Machine
1. **Autobase (`pkg/autobase`)**:
   - Multi-writer causal vector clock linearization engine constructing deterministic unified views from multiple peer Hypercore feeds.
2. **GnoVM Smart Contract State Engine (`pkg/runtime/gno`)**:
   - Integrates GnoVM deterministic virtual machine with Hyperbee state feeds and Autobase multi-peer consensus commit logs.

---

## 3. Wire Protocol Conformance & Cross-Language Validation

All implemented protocols undergo continuous cross-language interoperability testing against official Holepunch Node.js peers:
- Detailed results and test scenarios: [`docs/wire-conformance-matrix.md`](/docs/wire-conformance-matrix.md).
- Automated test harness: [`tests/interop/`](/tests/interop/).
