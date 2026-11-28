# Implementation Plan: Cross-Language E2E Test Harness & Wire Conformance Suite

## Phase 1: Test Fixtures & Node.js Bridge Setup (`tests/interop/`)
- [x] Task: Create Node.js reference scripts for Hypercore replication (`tests/interop/fixtures/hypercore_peer.js`).
- [x] Task: Create Node.js reference scripts for Hyperbee B-Tree queries and diffs (`tests/interop/fixtures/hyperbee_peer.js`).
- [x] Task: Create Node.js reference scripts for Hyperdrive file upload/download (`tests/interop/fixtures/hyperdrive_peer.js`).
- [x] Task: Create Node.js reference scripts for Hyperswarm & UDX connection exchange (`tests/interop/fixtures/hyperswarm_peer.js`).

## Phase 2: Go Harness Orchestrator (`tests/interop/`)
- [x] Task: Implement `harness.go` helper to spawn and coordinate Node.js peer processes with timeout and lifecycle management.
- [x] Task: Implement `hypercore_interop_test.go` verifying dual-direction block replication.
- [x] Task: Implement `hyperbee_interop_test.go` verifying B-Tree entry parsing and range iterators.
- [x] Task: Implement `hyperdrive_interop_test.go` verifying VFS file tree extraction and blob decoding.
- [x] Task: Implement `hyperswarm_interop_test.go` verifying topic discovery and Noise handshakes.

## Phase 3: CI & Conformance Reporting
- [x] Task: Integrate `go test -v ./tests/interop/...` into standard test workflows.
- [x] Task: Generate a Conformance Compatibility Matrix documenting protocol edge cases and verified versions.
