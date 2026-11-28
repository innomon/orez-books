# Specification: Hyperdrive Wire Interoperability & Hyperblobs Engine

## 1. Overview
This track delivers full protocol interoperability with **Hyperdrive** ([holepunchto/hyperdrive](https://github.com/holepunchto/hyperdrive)) and **Hyperblobs** ([holepunchto/hyperblobs](https://github.com/holepunchto/hyperblobs)) in pure Go. Hyperdrive is a POSIX-like virtual file system built on top of a metadata **Hyperbee** and a content **Hypercore** (managed via Hyperblobs).

---

## 2. Functional Requirements

### 2.1 Hyperblobs Storage Layer (`pkg/hyperdrive/blobs.go`)
1. **Blob Chunking & Stream Encoding**:
   - Store arbitrarily sized files as indexed sequences of chunks in a dedicated content Hypercore.
   - Support `Put(data []byte) (*BlobDescriptor, error)` returning `{BlockOffset, BlockLength, ByteOffset, ByteLength}`.
   - Support `Get(desc *BlobDescriptor) ([]byte, error)` and `CreateReadStream(desc *BlobDescriptor) io.Reader`.
   - Support streaming write pipeline `CreateWriteStream() io.WriteCloser`.

### 2.2 Metadata Hyperbee File Indexing (`pkg/hyperdrive/entry.go`, `pkg/hyperdrive/hyperdrive.go`)
1. **File Entry Schema**:
   - Compact-Encoding compatible serialized Node metadata:
     - `Path` (string, normalized POSIX relative path)
     - `Executable` (bool)
     - `LinkName` (string, for symlinks)
     - `Size` (uint64)
     - `Mtime` / `Ctime` (int64 unix epoch timestamp)
     - `Blob` (*BlobDescriptor: block index, length, offset)
     - `Metadata` (map[string][]byte or raw bytes)
2. **File System Operations**:
   - `Put(path string, buf []byte, opts *FileOptions) (*FileEntry, error)`
   - `Get(path string) ([]byte, *FileEntry, error)`
   - `Del(path string) error`
   - `Symlink(linkPath string, targetPath string) error`
   - `ReadDir(dirPath string) ([]*FileEntry, error)`
   - `Stat(path string) (*FileEntry, error)`
   - `CreateReadStream(path string) (io.ReadCloser, error)`
   - `CreateWriteStream(path string, opts *FileOptions) (io.WriteCloser, error)`

### 2.3 Corestore Integration & Mirroring
1. **Corestore Initialization**:
   - Initialize Hyperdrive instance from a `corestore.Corestore` session with deterministic namespaces (`"db"` Hypercore for metadata Hyperbee, and `"blobs"` Hypercore for Hyperblobs content).
2. **Batch Mirroring**:
   - `Mirror(srcDir string, destPrefix string) (*MirrorStats, error)`: Efficiently sync a local filesystem directory tree into Hyperdrive.
   - `Checkout(version uint64) *Hyperdrive`: Read-only historic snapshot view of the file system.

---

## 3. Architecture & Constraints
- **Zero CGO**: Pure Go compiling with `CGO_ENABLED=0`.
- **Holepunch Compatibility**: Binary compatibility with Node.js `hyperdrive` v11+ and `hyperblobs`.
- **Workspace Paths**: Use workspace-relative paths in all documentation.
