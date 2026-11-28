# Implementation Plan: Hyperdrive Wire Interoperability & Hyperblobs Engine

## Phase 1: Hyperblobs Chunking & Stream Engine (`pkg/hyperdrive/blobs.go`)
- [x] Task: Implement `Hyperblobs` struct wrapping a content Hypercore with chunk allocation and indexing.
- [x] Task: Implement `BlobDescriptor` Compact-Encoding codecs (`Preencode`, `Encode`, `Decode`).
- [x] Task: Implement `Put`, `Get`, `CreateReadStream`, and `CreateWriteStream` for streaming arbitrary-sized blob payloads.
- [x] Task: Write unit tests verifying blob chunking, boundary alignment, and zero-byte/large-payload edge cases.

## Phase 2: Hyperdrive File System & POSIX Metadata Engine (`pkg/hyperdrive/`)
- [x] Task: Implement `FileEntry` struct matching Holepunch reference schema (`pkg/hyperdrive/entry.go`).
- [x] Task: Implement `Hyperdrive` struct wrapping metadata `Hyperbee` and content `Hyperblobs`.
- [x] Task: Implement VFS operations: `Put`, `Get`, `Del`, `Stat`, `Symlink`, and `ReadDir`.
- [x] Task: Implement `CreateReadStream` and `CreateWriteStream` streaming interfaces.
- [x] Task: Implement `Mirror` utility to sync local filesystem directories into Hyperdrive.

## Phase 3: Corestore Integration & Session Scoping
- [x] Task: Implement `NewFromCorestore(store *corestore.Corestore, key ed25519.PublicKey)` to automatically load/create `"db"` and `"blobs"` cores.
- [x] Task: Implement `Checkout(version uint64)` for snapshot checkout over Hyperbee.
- [x] Task: Wire Hyperdrive into CLI `pear stage`, `pear release`, and `pear info` commands.

## Phase 4: Verification & Conformance Testing
- [x] Task: Write comprehensive unit and integration tests (`pkg/hyperdrive/hyperdrive_test.go`).
- [x] Task: Validate static compilation (`CGO_ENABLED=0 go build -o bin/pear ./cmd/pear`).
