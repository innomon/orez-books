# Implementation Plan - CLI Framework & Compact Encoding Engine

## Phase 1: Go Module & Workspace Foundation
- [x] Initialize `go.mod` for `go-pear` (Go 1.23+).
- [x] Setup module directory layout (`cmd/pear`, `pkg/cli`, `pkg/compactenc`).

## Phase 2: Handcrafted CLI Router (`pkg/cli`)
- [x] Define `Command` interface and `Router` struct.
- [x] Implement flag parsing (`--json`, `--verbose`, `--config`, `-h/--help`, `-v/--version`).
- [x] Implement sub-command registration and dispatching.
- [x] Write unit tests for `Router`, subcommands, flag delegation, and help/version text.

## Phase 3: Compact Encoding Subsystem (`pkg/compactenc`)
- [x] Implement `State` struct for offset/cursor management.
- [x] Implement variable-width integer encoding (`EncodeUint`, `DecodeUint`, `EncodeInt`, `DecodeInt`).
- [x] Implement binary buffer and string codecs (`EncodeString`, `DecodeString`, `EncodeBuffer`, `DecodeBuffer`).
- [x] Implement fixed-size byte codecs (`Fixed32`, `Fixed64`).
- [x] Write table-driven unit tests against Holepunch JS compact-encoding test vectors.

## Phase 4: CLI Entrypoint Skeleton (`cmd/pear`)
- [x] Create `cmd/pear/main.go` wiring the CLI router with placeholder subcommands.
- [x] Verify build with `CGO_ENABLED=0 go build -o bin/pear ./cmd/pear`.
