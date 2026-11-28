# Implementation Plan: GnoVM Hyperbee State Integration & Smart Contract Engine

## Phase 1: Hyperbee Persistent Storage Adapter (`pkg/runtime/gno/state.go`)
- [x] Task: Implement key-value persistent storage backend for GnoVM backed by `hyperbee.Hyperbee`.
- [x] Task: Implement transactional execution buffering using `hyperbee.Batch` with commit/rollback semantics.
- [x] Task: Implement state versioning, snapshot rollbacks, and historical queries.
- [x] Task: Write unit tests for GnoVM state persistence and batch transaction rollbacks.

## Phase 2: Autobase Causal Execution Pipeline (`pkg/runtime/gno/consensus.go`)
- [x] Task: Implement transaction serialization and Autobase multi-writer causal log feeder.
- [x] Task: Implement deterministic transaction execution loop consuming linearized Autobase events.
- [x] Task: Write integration tests verifying multi-writer contract state convergence across replicated peers.

## Phase 3: CLI Contract Subcommands & Developer Workflow
- [x] Task: Implement handcrafted CLI subcommands `deploy`, `call`, and `query` in `pkg/cli/commands.go`.
- [x] Task: Wire contract execution pipeline with Corestore multi-core session management.
- [x] Task: Write end-to-end integration tests for contract deployment and multi-peer state replication.
- [x] Task: Verify static binary compilation with `CGO_ENABLED=0 go build -o bin/pear ./cmd/pear`.

