# Implementation Plan - CLI Sub-commands Wiring & Runtime Integration

## Phase 1: Hyperdrive Command Wiring (`stage`, `info`, `release`)
- [x] Task: Connect `pear stage` to `hyperdrive.StageDirectory` and implement human/JSON output formats.
- [x] Task: Connect `pear info` to `hyperdrive.Drive` inspection (key, discovery key, version, file table).
- [x] Task: Connect `pear release` to directory staging, sealing, and release manifest generation.
- [x] Task: Write unit tests verifying CLI execution of `stage`, `info`, and `release`.

## Phase 2: Network Daemon & P2P Seeder (`seed`)
- [x] Task: Implement P2P seed server binding `net.Listen`, `secretstream.Upgrade`, and `protomux.Multiplexer`.
- [x] Task: Wire `pear seed` with context cancellation and signal handling for daemon operation.
- [x] Task: Write unit tests verifying `seed` command listener startup, client connection, and shutdown.

## Phase 3: Application Runtime & Resolver (`run`)
- [x] Task: Implement local app launcher and virtual drive executor in `pear run`.
- [x] Task: Wire storage cache directory configuration (`--store`).
- [x] Task: Write unit tests verifying `run` command execution with mock and sample application directories.

## Phase 4: Full Repository Build Verification & Cross-Platform Packaging
- [x] Task: Run full test suite with coverage checks across all packages (`go test -cover ./...`).
- [x] Task: Build pure Go release binary with `CGO_ENABLED=0 go build -ldflags "-s -w" -o bin/pear ./cmd/pear`.
- [x] Task: Verify static binary functionality with sample CLI commands.
