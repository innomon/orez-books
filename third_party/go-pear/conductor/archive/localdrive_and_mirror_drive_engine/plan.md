# Implementation Plan: LocalDrive & MirrorDrive Synchronization Engine

## Phase 1: LocalDrive Filesystem Adapter (`pkg/localdrive/`)
- [x] Task: Define common `Drive` interface abstraction in `pkg/drive/` or unified interface package.
- [x] Task: Implement `LocalDrive` struct wrapping local POSIX disk operations.
- [x] Task: Implement file streams (`CreateReadStream`, `CreateWriteStream`) and metadata attributes.
- [x] Task: Write comprehensive unit tests for `LocalDrive` operations (Get, Put, Del, Stat, Symlink, ReadDir).

## Phase 2: MirrorDrive Differential Engine (`pkg/mirrordrive/`)
- [x] Task: Implement diffing algorithm comparing entry lists and metadata (hash/mtime/size).
- [x] Task: Implement batch mirror execution loop with concurrent file copy workers.
- [x] Task: Implement prune, filter, and progress event emission pipelines.
- [x] Task: Implement live continuous sync watching filesystem events.
- [x] Task: Write unit and integration tests for `LocalDrive <-> Hyperdrive` bidirectional mirroring.

## Phase 3: CLI Subcommand & Integration
- [x] Task: Handcraft `pear mirror` subcommand in `pkg/cli/commands.go` and `pkg/cli/mirror.go`.
- [x] Task: Support `pear://` drive resolution via Corestore and Hyperswarm.
- [x] Task: Write CLI end-to-end integration tests.
- [x] Task: Verify static compilation with `CGO_ENABLED=0 go build -o bin/pear ./cmd/pear`.

