# Implementation Plan: Replication Gating & Access Control Subsystem

## Phase 1: Policy Engine Core (`pkg/policy/`)
- [x] Task: Implement `policy.go` defining `Mode`, `ReplicationPolicy`, and thread-safe evaluation methods (`IsAllowed`, `SetMode`, `AddWhitelist`, `AddBlacklist`).
- [x] Task: Implement `config.go` with JSON loader (`Config` struct) and hex key normalizer/validator.
- [x] Task: Write comprehensive unit tests in `policy_test.go` covering mode transitions, hex validation, conflict precedence, and concurrent access.

## Phase 2: Hyperswarm Transport Authorizer Hook (`pkg/hyperswarm/`)
- [x] Task: Extend `SwarmOptions` in `swarm.go` to include `Authorizer func(remotePK [32]byte) bool`.
- [x] Task: Implement early connection termination in `handleInbound()` after `secretstream.Upgrade()`.
- [x] Task: Implement outbound dial gating in `maybeConnect()` and `ConnectDirect()`.
- [x] Task: Implement `Disconnect(remotePK [32]byte) error` on `Swarm` for dynamic eviction.
- [x] Task: Write unit and integration tests in `swarm_test.go` verifying blocked inbound conns and dial suppression.

## Phase 3: Corestore & Replicator Access Control (`pkg/corestore/`, `pkg/hypercore/`)
- [x] Task: Extend `Corestore` replication attachment API to support policy-guarded channel negotiation.
- [x] Task: Ensure replication sessions reject unauthorized peer public keys.
- [x] Task: Write unit tests in `corestore_test.go` verifying policy rejection on replication channels.

## Phase 4: CLI Flags & Subcommands Wiring (`pkg/cli/`)
- [x] Task: Add handcrafted replication flags (`--replication-mode`, `--allow-node`, `--deny-node`) to `SeedCmd` and `RunCmd`.
- [x] Task: Add configuration file loading logic connecting `--config` / `pear.json` to `ReplicationPolicy`.
- [x] Task: Pass policy authorizer to `hyperswarm.New()` in `SeedCmd.Run()` and `RunCmd.Run()`.
- [x] Task: Write CLI routing and argument tests in `commands_test.go`.

## Phase 5: End-to-End Verification & Validation
- [x] Task: Write end-to-end integration test (`tests/`) demonstrating two nodes replicating under `all` and `whitelist`, and failing under `blacklist`.
- [x] Task: Verify static binary compilation with `CGO_ENABLED=0 go build -o bin/pear ./cmd/pear`.
