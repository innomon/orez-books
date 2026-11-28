# Specification: LocalDrive & MirrorDrive Synchronization Engine

## 1. Overview
This track implements the missing file management primitives from the Holepunch Pear Stack ([docs/pear-stack.md](/docs/pear-stack.md)):
1. **LocalDrive** ([holepunchto/localdrive](https://github.com/holepunchto/localdrive)): A POSIX local filesystem adapter implementing the universal `Drive` interface with directory normalization, symlink handling, metadata attributes, and file change watching.
2. **MirrorDrive** ([holepunchto/mirror-drive](https://github.com/holepunchto/mirror-drive)): A high-performance differential synchronization engine that mirrors datasets bidirectionally or unidirectionally between any pair of drives (`LocalDrive <-> Hyperdrive`, `Hyperdrive <-> Hyperdrive`, `LocalDrive <-> LocalDrive`).
3. **CLI Command**: `pear mirror <src> <dest>` for syncing drives with live file watching, pruning, and dry-run capabilities.

---

## 2. Functional Requirements

### 2.1 LocalDrive Subsystem (`pkg/localdrive/`)
- Universal `Drive` interface implementation matching `pkg/hyperdrive/hyperdrive.go`:
  - `Get(path string) ([]byte, *Entry, error)`
  - `Put(path string, buf []byte, opts *FileOptions) (*Entry, error)`
  - `Del(path string) error`
  - `Stat(path string) (*Entry, error)`
  - `ReadDir(dir string) ([]*Entry, error)`
  - `Symlink(linkPath, targetPath string) error`
  - `CreateReadStream(path string) (io.ReadCloser, error)`
  - `CreateWriteStream(path string, opts *FileOptions) (io.WriteCloser, error)`
  - `Watch(path string) (*Watcher, error)` for live filesystem change detection.

### 2.2 MirrorDrive Subsystem (`pkg/mirrordrive/`)
- Efficient diff calculation comparing source and destination entries without reading file bodies when sizes/mtimes match.
- Configurable mirror options:
  - `Prune`: Delete files in destination not present in source.
  - `DryRun`: Calculate change plan without modifying destination.
  - `Filter`: Function/glob filtering included or excluded paths.
  - `Prefix`: Namespace prefix for mirroring subtrees.
  - `Live`: Continuous streaming synchronization on change notifications.
- Emits structured progress events (`Add`, `Update`, `Delete`, `Skip`, `Error`).

### 2.3 CLI Integration (`pkg/cli/mirror.go`)
- Handcrafted command router registration:
  - `pear mirror <src> <dest> [--live] [--prune] [--dry-run] [--prefix <path>] [--filter <glob>]`
  - Supports local directory paths and `pear://<key>` URLs.

---

## 3. Architecture & Constraints
- **Zero CGO**: Pure Go compiling with `CGO_ENABLED=0`.
- **Zero External CLI Libs**: Handcrafted argument parsing conforming to `pkg/cli/router.go`.
- **Holepunch Wire Interoperability**: Compatible with Node.js `localdrive` and `mirror-drive`.
