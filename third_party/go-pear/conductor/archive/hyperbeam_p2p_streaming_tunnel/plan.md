# Implementation Plan: HyperBeam P2P Streaming Tunnel Subsystem

## Phase 1: Passphrase & Wordlist Subsystem (`pkg/hyperbeam/words.go`, `crypto.go`)
- [x] Task: Implement BIP39/EFF standard wordlist generator and passphrase tokenizer.
- [x] Task: Implement cryptographic key and topic derivation using BLAKE2b-256.
- [x] Task: Write unit tests verifying deterministic topic derivation and passphrase parsing.

## Phase 2: HyperBeam P2P Stream Tunnel (`pkg/hyperbeam/beam.go`)
- [x] Task: Implement `Beam` struct orchestrating HyperDHT/Hyperswarm rendezvous.
- [x] Task: Implement encrypted duplex streaming over SecretStream transport.
- [x] Task: Implement connection lifecycle, buffer flushing, and graceful teardown on EOF.
- [x] Task: Write integration tests testing duplex streaming between two in-memory/socket peers.

## Phase 3: CLI Subcommand & E2E Validation
- [x] Task: Implement handcrafted CLI subcommand `pear beam` in `pkg/cli/commands.go` and `pkg/cli/beam.go`.
- [x] Task: Write end-to-end pipeline test piping files through `pear beam`.
- [x] Task: Verify static binary compilation with `CGO_ENABLED=0 go build -o bin/pear ./cmd/pear`.

