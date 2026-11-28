# Implementation Plan - Hyperdrive Virtual File System (Metadata & Content Engine)

## Phase 1: Hyperdrive Metadata & Codec (`pkg/hyperdrive`)
- [x] Task: Implement `Entry` struct and compact binary serializer/deserializer (`EncodeEntry`, `DecodeEntry`).
- [x] Task: Implement in-memory B-Tree prefix index for fast path lookups and prefix range listing.
- [x] Task: Write unit tests for `Entry` encoding, path normalization, and index search.

## Phase 2: Dual-Core Hyperdrive Engine (`pkg/hyperdrive`)
- [x] Task: Implement `Drive` struct binding Metadata `Tree` and Content `Tree`.
- [x] Task: Implement `Put`, `Get`, `Stat`, `List`, `Del` operations with atomic revision versioning.
- [x] Task: Implement `DiscoveryKey` and drive key identity generation.
- [x] Task: Write table-driven unit tests for all drive file operations.

## Phase 3: Directory Staging & Extraction (`pkg/hyperdrive`)
- [x] Task: Implement `StageDirectory` walking local directories, chunking files, and indexing entries.
- [x] Task: Implement `ExtractDrive` writing files, subdirectories, and executable bits to disk.
- [x] Task: Write end-to-end unit tests staging a test directory and verifying round-trip extraction.

## Phase 4: Integration & Test Coverage
- [x] Task: Run full test suite with coverage checks across all packages (`go test -cover ./...`).
- [x] Task: Verify static compilation with `CGO_ENABLED=0 go build -o bin/pear ./cmd/pear`.
