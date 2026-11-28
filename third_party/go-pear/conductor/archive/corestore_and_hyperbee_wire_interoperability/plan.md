# Implementation Plan: Corestore Engine & Hyperbee Wire Interoperability

## Phase 1: Corestore Multi-Core Factory & Key Derivation (`pkg/corestore`)
- [x] Task: Implement deterministic primaryKey keypair derivation (`pkg/corestore/crypto.go`).
- [x] Task: Implement `Corestore` struct with multi-core caching, deduplication, and lifecycle management (`pkg/corestore/corestore.go`).
- [x] Task: Implement `Session` with namespaced scoping and sub-store isolation.
- [x] Task: Implement all-to-all Protomux replication dispatcher (`pkg/corestore/replicate.go`).
- [x] Task: Write table-driven unit and integration tests for Corestore key derivations, sessions, and multi-core replication.

## Phase 2: Hyperbee Header Block 0 & Wire Alignment (`pkg/hyperbee`)
- [x] Task: Implement Header Block 0 schema, binary serializer/deserializer, and `GetHeader()` (`pkg/hyperbee/header.go`).
- [x] Task: Update `Hyperbee.Put` to initialize Header Block 0 on first write and offset B-Tree root appropriately.
- [x] Task: Implement Compare-And-Swap (`PutCAS`) conditional write logic.
- [x] Task: Implement `CreateHistoryStream` and `CreateDiffStream` (`pkg/hyperbee/diff.go`).
- [x] Task: Write unit and integration tests for Header Block 0, CAS, diff streams, and history tracking.

## Phase 3: Integration & Verification Sweep
- [x] Task: Wire `pkg/corestore` into `pkg/hyperswarm` and CLI `pear run` cache loader.
- [x] Task: Run full test suite with coverage (`go test -v -cover ./...`).
- [x] Task: Verify static compilation with `CGO_ENABLED=0 go build -o bin/pear ./cmd/pear`.
