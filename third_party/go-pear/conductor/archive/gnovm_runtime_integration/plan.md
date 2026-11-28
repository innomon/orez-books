# Implementation Plan - GnoVM Runtime Integration (Replacing Bare JS Engine)

## Phase 1: GnoVM Engine Harness & Store Loader (`pkg/runtime/gno`)
- [x] Task: Set up GnoVM dependency and package scaffolding in `pkg/runtime/gno`.
- [x] Task: Implement `VM` harness with AST parser, typechecker, and bytecode/AST execution machine.
- [x] Task: Implement Hyperdrive virtual source loader (reading `.gno` files directly from memory).
- [x] Task: Write unit tests for GnoVM execution of basic Gno programs and stdout redirection.

## Phase 2: Native Host Package Bridge (`gno.land/p/pear`)
- [x] Task: Implement native bridge functions for Hyperdrive I/O (`ReadFile`, `WriteFile`, `ListFiles`).
- [x] Task: Implement cryptographic helpers (`Blake2b256`, `DiscoveryKey`, `KeyPair`).
- [x] Task: Register native package into GnoVM package registry.
- [x] Task: Write unit tests verifying Gno code calling native `pear` functions.

## Phase 3: CLI 'pear run' Integration & Sample Apps
- [x] Task: Update `RunCmd` in `pkg/cli/commands.go` to detect and run `.gno` applications via GnoVM.
- [x] Task: Create sample Gno Pear application (`examples/p2p-chat` or `examples/counter.gno`).
- [x] Task: Write end-to-end integration tests running sample Gno apps via `pear run`.

## Phase 4: Full Repository Build & Quality Gates
- [x] Task: Run full test suite with coverage checks across all packages (`go test -cover ./...`).
- [x] Task: Verify static release binary compilation with `CGO_ENABLED=0 go build -ldflags "-s -w" -o bin/pear ./cmd/pear`.
- [x] Task: Test CLI running Gno application on the static binary.
