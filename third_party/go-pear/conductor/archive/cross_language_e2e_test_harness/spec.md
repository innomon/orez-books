# Specification: Cross-Language E2E Test Harness & Wire Conformance Suite

## 1. Overview
This track delivers a cross-language end-to-end integration and wire-conformance testing harness. It exercises live interoperability between `go-pear` pure Go implementations and official Node.js Holepunch peer libraries (`hypercore` v10, `hyperbee` v2, `hyperdrive` v11, `hyperswarm` v4, `hyperdht`, `udx-native`).

---

## 2. Functional Requirements

### 2.1 Test Harness Architecture (`tests/interop/`)
1. **Node.js Reference Peers Runner**:
   - Lightweight script runner spawning isolated Node.js child processes configured with reference npm packages.
   - IPC coordination (stdout JSON-RPC or UNIX sockets) for test setup and verification assertions.
2. **Matrix of Interoperability Scenarios**:
   - **Hypercore Replication**: Go writer $\to$ JS reader, JS writer $\to$ Go reader over encrypted SecretStream + Protomux.
   - **Hyperbee Synchronization**: Go inserts B-Tree entries $\to$ JS reads, iterates, diffs; JS inserts $\to$ Go verifies.
   - **Hyperdrive VFS Synchronization**: JS stages directory $\to$ Go reads and downloads files via Hyperblobs; Go stages directory $\to$ JS extracts.
   - **Hyperswarm & DHT Peer Discovery**: Go client discovers JS peer listening on shared 32-byte topic, completes encrypted Noise handshake, and transfers payload.
   - **UDX Datagram Streaming**: Reliable high-throughput packet transfer between Go UDX and Node.js UDX.

### 2.2 Automation & CI Runner
1. **Go Integration Test Runner (`go test ./tests/interop/...`)**:
   - Standalone Go test files using `exec.Command("node", ...)` with automatic prerequisite checks (skip gracefully if `node` is absent or runs when available).
   - Temporary directory fixture cleanups.

---

## 3. Architecture & Constraints
- **Zero CGO in Go code**: Test harness in pure Go.
- **Node.js Environment**: Standard ESM scripts located under `tests/interop/fixtures/`.
- **Determinism**: Isolated mock DHT / local network sockets to eliminate flaky external network dependencies.
