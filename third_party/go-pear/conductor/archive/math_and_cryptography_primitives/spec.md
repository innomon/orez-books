# Specification: Math & Cryptography Primitives (Flat-Tree & Merkle Tree Engine)

## 1. Overview
Implement the mathematical foundation and cryptographic Merkle tree engine for `go-pear`:
1. `pkg/flattree`: 1D array mapping of full binary trees adhering to the Holepunch `flat-tree` specification.
2. `pkg/hypercore`: Hypercore Merkle tree generation, block hashing (BLAKE2b-256), parent hash calculation, and root verification with append-only tree state management.

## 2. Functional Requirements

### 2.1 Flat-Tree Arithmetic (`pkg/flattree`)
- **Index Properties:**
  - `IsLeaf(index uint64) bool`: `index % 2 == 0`
  - `IsParent(index uint64) bool`: `index % 2 != 0`
  - `Depth(index uint64) uint64`: trailing ones count of index
  - `Index(depth, offset uint64) uint64`: compute flat index from depth and offset
  - `Offset(index uint64) uint64`: compute offset at depth
- **Tree Traversal:**
  - `Parent(index uint64) uint64`: `(index | (1 << D)) + (1 << D)`
  - `LeftChild(index uint64) (uint64, error)`: `index - (1 << (D - 1))`
  - `RightChild(index uint64) (uint64, error)`: `index + (1 << (D - 1))`
  - `Sibling(index uint64) uint64`: find sibling index
  - `Children(index uint64) (uint64, uint64, error)`: left and right children
  - `Spans(index uint64) (uint64, uint64)`: leftmost and rightmost leaf indices
  - `FullRoots(length uint64) []uint64`: compute full root peaks for a given leaf count
- **Tree Iterator:**
  - `Iterator` struct to navigate parent, left child, right child, sibling, and next/prev leaf.

### 2.2 Merkle Tree & Hypercore Core (`pkg/hypercore`)
- **Cryptographic Hashes (BLAKE2b-256):**
  - Leaf Hash: `BLAKE2b(0x00 || data)`
  - Parent Hash: `BLAKE2b(0x01 || compact_uint(size) || left_hash[32] || right_hash[32])`
- **Node & Block Structures:**
  - `Node`: Represents an index in the flat tree with `Index`, `Size`, `Hash [32]byte`.
  - `Tree`: Append-only Merkle tree maintaining roots, block hashes, and verifying cryptographic inclusion.

## 3. Non-Functional Requirements & Constraints
- **Zero CGO:** Uses standard library and `golang.org/x/crypto/blake2b`.
- **Test Vectors:** Validated against official Holepunch JavaScript `flat-tree` and `hypercore` test vectors.
- **Coverage:** >= 85% statement coverage on both packages.
