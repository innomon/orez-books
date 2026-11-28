# Specification: CLI Framework & Compact Encoding Engine

## Overview
Establish the foundational runtime and core serialization codec for `go-pear`:
1. Initialize Go module (`go.mod`) with zero external CLI dependencies.
2. Build handcrafted CLI parser engine (`pkg/cli`) with deterministic command routing, global flags (`--json`, `--verbose`, `--config`, `-h/--help`, `-v/--version`), and standard sub-command interfaces (`run`, `seed`, `stage`, `release`, `info`).
3. Build the Holepunch Compact Encoding codec (`pkg/compactenc`) with `State`, `Uint`, `Int`, `String`, `Buffer`, and `Fixed` encoders/decoders with 100% test vector compliance.

## Success Criteria
- `go mod tidy` and `go test ./...` pass with comprehensive test coverage on `pkg/cli` and `pkg/compactenc`.
- Pure Go compilation with `CGO_ENABLED=0`.
- Zero forbidden third-party CLI dependencies (`cobra`, `pflag`).
- Compliant with Effective Go and Conductor product guidelines.
