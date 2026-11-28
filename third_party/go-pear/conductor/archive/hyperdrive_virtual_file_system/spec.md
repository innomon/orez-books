# Specification: Hyperdrive Virtual File System (Metadata & Content Engine)

## 1. Overview
Implement the Holepunch `Hyperdrive` virtual file system and directory staging engine for `go-pear`:
1. `pkg/hyperdrive`: Virtual file system constructed over two Hypercores:
   - **Metadata Core:** Stores hierarchical directory indexes and `Entry` metadata (size, executable, block offset, content hash, mtime) using a B-Tree structure.
   - **Content Core:** Stores raw byte blobs of staged files chunked across blocks with Merkle integrity validation.
2. File operations: `Put(path, content)`, `Get(path)`, `List(prefix)`, `Del(path)`, `Stat(path)`.
3. Local file system interoperability: `Stage(srcDir)` to index a local directory into a Hyperdrive, and `Extract(destDir)` to unpack a drive onto disk.

## 2. Functional Requirements

### 2.1 Hyperdrive Core Data Structures (`pkg/hyperdrive`)
- **`Entry` Structure:**
  - `Path string`: Canonical workspace-relative path (e.g. `/index.html`, `/src/app.js`).
  - `Size uint64`: Byte length of file.
  - `Executable bool`: Executable permission bit.
  - `Blocks uint64`: Number of blocks occupied in Content core.
  - `BlockOffset uint64`: Starting block index in Content core.
  - `Hash [32]byte`: Merkle hash of file content.
  - `Mtime int64`: Unix timestamp of last modification.
- **`Drive` Interface & Implementation:**
  - `Put(path string, content []byte, executable bool) (*Entry, error)`
  - `Get(path string) ([]byte, *Entry, error)`
  - `Stat(path string) (*Entry, error)`
  - `List(prefix string) ([]*Entry, error)`
  - `Del(path string) error`
  - `DiscoveryKey() [32]byte`: Cryptographic discovery key derived from drive metadata public key.
  - `Version() uint64`: Monotonically increasing revision number.

### 2.2 Directory Staging & Extraction (`pkg/hyperdrive`)
- **`StageDirectory(srcDir string, drive *Drive) (*StageResult, error)`:**
  - Recursively walks `srcDir` (ignoring `.git` and common artifact folders).
  - Encodes and writes blobs into Content core and generates metadata `Entry` records.
  - Returns statistics (files staged, bytes written, content core root hash).
- **`ExtractDrive(drive *Drive, destDir string) error`:**
  - Recursively exports all drive entries to `destDir` preserving directories and executable permissions.

## 3. Non-Functional Requirements & Constraints
- **Zero CGO:** Pure Go implementation.
- **Determinism:** Consistent binary serialization of `Entry` metadata using `pkg/compactenc`.
- **Test Coverage:** >= 85% statement coverage with full virtual and filesystem staging tests.
