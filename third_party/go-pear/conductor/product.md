# Initial Concept

Build `go-pear`: A pure Go (CGO-free, minimal dependencies) implementation of the **Pear CLI and Protocol Engine** (originally created by Holepunch). The primary objective is to provide a single, statically linked binary capable of resolving `pear://` URLs, interacting with the Holepunch peer-to-peer network (Hypercore, Hyperdrive, HyperDHT), managing application bundles, and acting as a native seed/run runtime.

# Product Guide - go-pear

## Executive Summary
`go-pear` is a pure Go (CGO-free, minimal dependencies) implementation of the **Pear CLI and Protocol Engine** (originally created by Holepunch). It provides a single, statically linked binary capable of resolving `pear://` URLs, interacting with the Holepunch peer-to-peer network (Hypercore, Hyperdrive, HyperDHT), managing application bundles, and acting as a native seed/run runtime.

## Core Value Proposition
- **Lightweight & Portable:** Single statically compiled binary with zero CGO dependencies across all target platforms (`linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, `windows/amd64`).
- **Standard Library First:** Built strictly with standard Go primitives and essential low-level crypto extensions (`golang.org/x/crypto`, `golang.org/x/net`), avoiding bloated frameworks like Cobra, pflag, or heavy logging libraries.
- **Protocol Interoperability:** Full wire and data structure compatibility with the standard Holepunch / Pear JavaScript ecosystem (`compact-encoding`, `flat-tree`, `hypercore`, `hyperdrive`, `protomux`, `secretstream`).

## Target Users & Use Cases
- **P2P Application Developers:** Developers building or distributing decentralized applications via `pear://` protocols.
- **DevOps & Node Operators:** Running lightweight, long-running seed daemons in minimal container environments (Alpine / Scratch).
- **Embedded & Cross-Platform Environments:** Environments where Node.js / Electron / CGO runtimes are too heavy or unsupported.

## Key Features & Capabilities
1. **Handcrafted CLI Engine:** Zero-dependency, deterministic sub-command router supporting `stage`, `info`, `release`, `seed`, `run`, `contract`, `mirror`, `beam`, and `track` with global flag support (`--json`, `--verbose`, `--config`).
2. **Compact Encoding Subsystem:** High-performance variable-width binary codec matching Holepunch wire specifications (`pkg/compactenc`).
3. **Flat-Tree & Merkle Tree Engine:** Mathematical binary tree mapping and cryptographic tree verification with BLAKE2b (`pkg/flattree`, `pkg/hypercore`).
4. **Transport & Multiplexing:** Secure encrypted transport (Noise XX with ChaCha20-Poly1305 + BLAKE2b) and channel multiplexing via Protomux (`pkg/secretstream`, `pkg/protomux`, `pkg/udx`).
5. **Hyperdrive Virtual File System:** Staging and reading P2P application directories backed by Metadata (Hyperbee/B-Tree) and Content cores (`pkg/hyperdrive`).
6. **Deterministic GnoVM Runtime & Smart Contracts:** Embedded pure Go interpreted execution environment (`github.com/gnolang/gno/gnovm`) replacing Bare JS, with native `gno.land/p/pear` host bridges and smart contract deployment/calling (`pkg/runtime/gno`, `pear contract`).
7. **Pure Go Terminal UI (TUI) Framework:** Reactive terminal UI engine (`pkg/tui`) with VT100/ANSI rendering, keyboard input tokenization, double-buffered screen grid, declarative widgets (`Box`, `Text`, `List`, `Input`, `Table`, `ProgressBar`), and GnoVM native host bindings `gno.land/p/pear/tui` (`pear run --tui`).
8. **LocalDrive & MirrorDrive Engine:** High-performance differential synchronization and live bidirectional/unidirectional mirroring between local filesystem directories and `pear://` Hyperdrives (`pkg/localdrive`, `pkg/mirrordrive`, `pear mirror`).
9. **HyperBeam P2P Streaming Tunnel:** 1-to-1 end-to-end encrypted ephemeral streaming pipe over HyperDHT using memorable passphrase wordlists (`pkg/hyperbeam`, `pear beam`).
10. **HyperTracker Observability & Telemetry:** Real-time bandwidth tracking, rolling throughput calculators, peer telemetry, and swarm health metrics engine (`pkg/hypertracker`, `pear track`).
11. **Replication Gating & Access Control:** Dual-stage configurable peer access control across Hyperswarm transport and Corestore channels supporting all, whitelist, and blacklist modes (`pkg/policy`, `--replication-mode`, `--allow-node`, `--deny-node`).




