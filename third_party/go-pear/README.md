# go-pear 🍐

> Pure Go (`CGO_ENABLED=0`), zero-dependency implementation of the **Holepunch Pear Protocol Stack & CLI Runtime**.

[![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat&logo=go)](https://golang.org)
[![Build Mode](https://img.shields.io/badge/Build-Zero--CGO%20(Pure%20Go)-brightgreen)](#building)
[![CLI Architecture](https://img.shields.io/badge/CLI-Handcrafted%20Router-orange)](#cli-subcommands)
[![Holepunch Conformance](https://img.shields.io/badge/Holepunch%20Interop-100%25%20Verified-blue)](/docs/wire-conformance-matrix.md)

---

## Overview

`go-pear` is a high-performance, single-binary P2P runtime engineered in pure Go. It delivers full cryptographic and wire-level protocol interoperability with the [Holepunch](https://github.com/holepunchto) / Pear peer-to-peer ecosystem (Hypercore v10, Hyperbee, Hyperdrive, HyperDHT, Hyperswarm, Corestore, UDX, Protomux, SecretStream, HyperBeam, HyperTracker, LocalDrive, and MirrorDrive), coupled with a deterministic [GnoVM](https://github.com/gnolang/gno) virtual machine and a pure Go reactive Terminal UI (TUI) engine.

### Architectural Principles

1. **Pure Go (`CGO_ENABLED=0`):** Single statically linked binary with zero CGO dependencies across all architectures (`linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, `windows/amd64`).
2. **Standard Library First:** Built strictly using Go standard library primitives and foundational cryptographic packages (`golang.org/x/crypto`, `golang.org/x/net`).
3. **Zero Framework Bloat:** Handcrafted CLI sub-command router with global flag inheritance (`--json`, `--verbose`, `--config`)—zero Cobra/Pflag dependencies.
4. **Deterministic P2P Smart Contracts:** Replaces the Node.js/Bare JS runtime with an embedded GnoVM interpreter for deterministic distributed computation over Hyperbee B-Trees.

---

## Subsystem Architecture & Holepunch Mapping

| Subsystem | Holepunch JS Reference | `go-pear` Implementation | Status | Architecture & Wire Protocol Spec |
| :--- | :--- | :--- | :--- | :--- |
| **CLI Application** | [`holepunchto/pear`](https://github.com/holepunchto/pear) | [`pkg/cli/`](/pkg/cli/) | **Implemented** | [`go-pear-spec.md`](/go-pear-spec.md) |
| **TUI Runtime** | [`hello-pear-qvac-tui`](https://github.com/holepunchto/hello-pear-qvac-tui) | [`pkg/tui/`](/pkg/tui/) + [`pkg/runtime/gno/`](/pkg/runtime/gno/) | **Implemented** | [`docs/pear-stack.md`](/docs/pear-stack.md) |
| **Observability** | [`holepunchto/hypertracker`](https://github.com/holepunchto/hypertracker) | [`pkg/hypertracker/`](/pkg/hypertracker/) | **Implemented** | Swarm & Core Telemetry |
| **P2P Swarm** | [`holepunchto/hyperswarm`](https://github.com/holepunchto/hyperswarm) | [`pkg/hyperswarm/`](/pkg/hyperswarm/) | **Implemented** | [`docs/hyperswarm-protocol.md`](/docs/hyperswarm-protocol.md) |
| **Distributed DHT** | [`holepunchto/hyperdht`](https://github.com/holepunchto/hyperdht) | [`pkg/hyperdht/`](/pkg/hyperdht/) | **Implemented** | [`docs/hyperswarm-protocol.md`](/docs/hyperswarm-protocol.md) |
| **P2P Tunnel** | [`holepunchto/hyperbeam`](https://github.com/holepunchto/hyperbeam) | [`pkg/hyperbeam/`](/pkg/hyperbeam/) | **Implemented** | Ephemeral P2P Duplex Pipe |
| **Append-Only Log** | [`holepunchto/hypercore`](https://github.com/holepunchto/hypercore) | [`pkg/hypercore/`](/pkg/hypercore/) | **Implemented** | [`docs/hypercore-protocol.md`](/docs/hypercore-protocol.md) |
| **Multi-Core Mgr** | [`holepunchto/corestore`](https://github.com/holepunchto/corestore) | [`pkg/corestore/`](/pkg/corestore/) | **Implemented** | [`docs/corestore.md`](/docs/corestore.md) |
| **B-Tree Database** | [`holepunchto/hyperbee`](https://github.com/holepunchto/hyperbee) | [`pkg/hyperbee/`](/pkg/hyperbee/) | **Implemented** | [`docs/hyperbee.md`](/docs/hyperbee.md) |
| **Distributed VFS** | [`holepunchto/hyperdrive`](https://github.com/holepunchto/hyperdrive) | [`pkg/hyperdrive/`](/pkg/hyperdrive/) | **Implemented** | [`docs/hypercore-protocol.md`](/docs/hypercore-protocol.md) |
| **Local Filesystem** | [`holepunchto/localdrive`](https://github.com/holepunchto/localdrive) | [`pkg/localdrive/`](/pkg/localdrive/) | **Implemented** | POSIX Drive Abstraction |
| **Drive Mirroring** | [`holepunchto/mirror-drive`](https://github.com/holepunchto/mirror-drive) | [`pkg/mirrordrive/`](/pkg/mirrordrive/) | **Implemented** | Differential Drive Sync |
| **CRDT Consensus** | [`holepunchto/autobase`](https://github.com/holepunchto/autobase) | [`pkg/autobase/`](/pkg/autobase/) | **Implemented** | Multi-writer Causal Log |
| **Binary Codecs** | [`holepunchto/compact-encoding`](https://github.com/holepunchto/compact-encoding) | [`pkg/compactenc/`](/pkg/compactenc/) | **Implemented** | [`pkg/compactenc/`](/pkg/compactenc/) |
| **UDP Transport** | [`holepunchto/udx-native`](https://github.com/holepunchto/udx-native) | [`pkg/udx/`](/pkg/udx/) | **Implemented** | Reliable Datagram Multiplexing |

---

## CLI Subcommands

```
🍐 Pear CLI (Go-Pear Pure Go Runtime) - 0.1.0-dev

Usage: pear [global-flags] <command> [command-options] [arguments...]

Global Flags:
  --config <path>   Path to custom configuration file
  --json            Emit machine-readable JSON output
  --verbose         Enable detailed debug logging

Commands:
  stage     Stage an application directory and generate Hyperdrive manifest
  info      Print structural details and metadata of a pear:// drive
  release   Publish staged changes to the public drive root key
  seed      Seed a hyperdrive or app directory to the Holepunch P2P network
  run       Run a Pear application from a pear:// link or local directory
  contract  Deploy, call, or inspect GnoVM smart contracts over Hyperbee
  mirror    Mirror and synchronize datasets between LocalDrive and Hyperdrive
  beam      Establish an end-to-end encrypted 1-to-1 P2P streaming tunnel
  track     Monitor real-time peer bandwidth, transfer rates, and swarm metrics
  version   Print version information
  help      Show help for pear or a specific command
```

### Examples

#### 1. Running GnoVM Applications & Reactive TUI

```bash
# Run in CLI mode
pear run examples/hello-gno

# Run interactive reactive Terminal UI
pear run --tui examples/tui-app
```

#### 2. Mirroring Filesystem to Hyperdrive

```bash
# Live continuous synchronization with pruning
pear mirror --live --prune ./dist pear://<drive-key>
```

#### 3. Ephemeral P2P Tunneling (HyperBeam)

```bash
# Initiator
echo "Secret Payload" | pear beam

# Receiver
pear beam "apple-banana-orange-grape"
```

#### 4. Swarm Telemetry & Network Health

```bash
# Live bandwidth and peer stats
pear track --interval 1s
```

---

## Building & Verification

### Compile Static Binary

```bash
CGO_ENABLED=0 go build -v -o bin/pear ./cmd/pear
```

### Run Full Test Suite

```bash
go test -count=1 ./...
```

---

## Documentation Links

- [The Pear Stack Architecture: Holepunch JS vs. Go-Pear](/docs/pear-stack.md)
- [Hypercore Protocol v10 Specification](/docs/hypercore-protocol.md)
- [Hyperswarm & HyperDHT P2P Networking Specification](/docs/hyperswarm-protocol.md)
- [Hyperbee B-Tree Index & Wire Specification](/docs/hyperbee.md)
- [Corestore Multi-Core Engine Specification](/docs/corestore.md)
- [Cross-Language Wire Conformance Matrix](/docs/wire-conformance-matrix.md)
- [Technical Specification & CLI Design](/go-pear-spec.md)
- [Structured Logging Pattern](/structured_logging_pattern.md)
- [Conductor Tracks Registry](/conductor/tracks.md)
