# Implementation Plan - Structured Logging & Log Rotation Subsystem

## Phase 1: Log Rotator & MultiHandler (`pkg/logger`)
- [x] Task: Implement `LogRotator` with size checking, file rotation, and backup pruning (`pkg/logger/rotator.go`).
- [x] Task: Implement `MultiHandler` implementing `slog.Handler` multiplexing (`pkg/logger/logger.go`).
- [x] Task: Write unit tests for log rotation, concurrency, and file pruning (`pkg/logger/rotator_test.go`).

## Phase 2: Caller-Preserving Wrapper & Configuration (`pkg/logger`)
- [x] Task: Implement `CustomLogger` using `runtime.Callers` to preserve accurate file/line metadata (`pkg/logger/custom.go`).
- [x] Task: Implement global `Init(cfg Config)` and module-scoped logger factories.
- [x] Task: Write unit tests verifying caller location accuracy and formatting (`pkg/logger/logger_test.go`).

## Phase 3: CLI Integration & Full Verification
- [x] Task: Wire logger initialization in `cmd/pear/main.go` and `pkg/cli/router.go`.
- [x] Task: Run full test suite with coverage checks across all packages (`go test -cover ./...`).
- [x] Task: Verify static binary compilation with `CGO_ENABLED=0 go build -o bin/pear ./cmd/pear`.
