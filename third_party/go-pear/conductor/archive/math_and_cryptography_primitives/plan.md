# Implementation Plan - Math & Cryptography Primitives (Flat-Tree & Merkle Tree Engine)

## Phase 1: Flat-Tree Core Arithmetic (`pkg/flattree`)
- [x] Task: Implement flat-tree index equations (`Index`, `Offset`, `Depth`, `IsLeaf`, `IsParent`).
- [x] Task: Implement tree navigation equations (`Parent`, `LeftChild`, `RightChild`, `Sibling`, `Children`, `Spans`, `FullRoots`).
- [x] Task: Implement `Iterator` struct for step-wise tree traversal.
- [x] Task: Write table-driven unit tests for `pkg/flattree` with boundary and property checks.

## Phase 2: Hypercore Merkle Tree Cryptography (`pkg/hypercore`)
- [x] Task: Implement leaf hashing (`0x00 || data`) using BLAKE2b-256.
- [x] Task: Implement parent hashing (`0x01 || compact_uint(size) || left || right`) using BLAKE2b-256 and `pkg/compactenc`.
- [x] Task: Implement `Tree` and `Node` structs with append operations and peak root calculation.
- [x] Task: Write unit tests verifying Merkle tree hashes and incremental appending against test vectors.

## Phase 3: Integration & Cross-Verification
- [x] Task: Connect `pkg/flattree` with `pkg/hypercore` and verify root calculation for multi-block sequences.
- [x] Task: Run full test suite with coverage checks (`go test -cover ./pkg/flattree/... ./pkg/hypercore/...`).
- [x] Task: Verify static compilation with `CGO_ENABLED=0 go build -o bin/pear ./cmd/pear`.
